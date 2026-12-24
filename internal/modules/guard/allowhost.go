package guard

import (
	"context"
	"errors"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/banlist"
	"github.com/wangwanjie/gately/internal/hostname"
	"github.com/wangwanjie/gately/internal/resolver"
)

// 白名单中的域名：公网地址会变化的来源（如家宽）用 DDNS 域名加入白名单，由这里定时解析为地址。
// 解析在单独的协程中进行，不持有 m.mu；结果随设置快照（Settings.resolved）一起交给封禁表与防火墙。

const (
	// maxAllowHosts 为白名单中域名的数量上限，maxHostAddrs 为单个域名最多采用的地址数
	maxAllowHosts = 64
	maxHostAddrs  = 32
	// hostGrace 为解析成功但结果里不再包含某个地址时继续保留它的时长：
	// 轮换返回部分地址的域名、A 与 AAAA 只查到一种时，白名单不会来回变化
	hostGrace = 10 * time.Minute
	// hostStale 为解析一直失败时沿用旧地址的最长时间：短暂的 DNS 故障不影响白名单，又不会无限期信任可能已换给别人的地址
	hostStale = 24 * time.Hour
	// hostFastRetries 为连续失败多少次之内按较短的间隔重试（开机时网络往往尚未就绪）
	hostFastRetries = 6
)

// 解析间隔与单次超时，可在测试中替换
var (
	hostInterval = time.Minute
	hostRetry    = 10 * time.Second
	hostTimeout  = 10 * time.Second
)

// lookupAllowHost 解析域名的 IPv4 与 IPv6 地址，可在测试中替换
var lookupAllowHost = func(ctx context.Context, host string) ([]netip.Addr, error) {
	return resolver.Current().LookupNetIP(ctx, "ip", host)
}

// AllowHostStatus 是白名单中一个域名的解析状态。
type AllowHostStatus struct {
	Host string `json:"host"`
	// Addresses 为当前按白名单处理的地址，尚未解析成功时为空
	Addresses []string `json:"addresses"`
	// UpdatedAt 为最近一次解析成功的时间
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
	// Error 为最近一次解析失败的原因，成功后清空
	Error string `json:"error,omitempty"`
}

// allowHost 是一个域名的解析结果，seen 记录各地址最近一次出现在解析结果中的时间。
type allowHost struct {
	seen    map[netip.Addr]time.Time
	updated time.Time
	err     string
	fails   int
}

// addrs 返回当前采用的地址，已排序。
func (h *allowHost) addrs() []netip.Addr {
	out := make([]netip.Addr, 0, len(h.seen))
	for a := range h.seen {
		out = append(out, a)
	}
	slices.SortFunc(out, netip.Addr.Compare)
	return out
}

// update 合并一次解析结果；err 不为空表示解析失败，沿用旧地址直到超过 hostStale。
func (h *allowHost) update(addrs []netip.Addr, err error, now time.Time) {
	keep := hostGrace
	if err != nil {
		h.err = err.Error()
		h.fails++
		keep = hostStale
	} else {
		h.err, h.fails, h.updated = "", 0, now
		if h.seen == nil {
			h.seen = map[netip.Addr]time.Time{}
		}
		for _, a := range addrs {
			h.seen[a] = now
		}
	}
	for a, t := range h.seen {
		if now.Sub(t) > keep {
			delete(h.seen, a)
		}
	}
}

// parseAllowHost 校验并规范化白名单中的域名。必须至少有两段且顶级域不是纯数字，
// 否则写错的 IP（如 203.0.113 或 1.2.3.999）会被当成域名保存，永远不生效。
func parseAllowHost(s string) (string, bool) {
	host, ok := hostname.Normalize(s, false)
	if !ok || host == "" {
		return "", false
	}
	if _, err := netip.ParseAddr(host); err == nil {
		return "", false
	}
	i := strings.LastIndexByte(host, '.')
	if i < 0 || strings.Trim(host[i+1:], "0123456789") == "" {
		return "", false
	}
	return host, true
}

// allowHosts 返回白名单中的域名（已去重）。
func (s Settings) allowHosts() []string {
	var out []string
	for _, v := range s.IgnoreList {
		if _, err := parsePrefix(v); err == nil {
			continue
		}
		if h, ok := parseAllowHost(v); ok && !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	return out
}

// cleanHostAddrs 整理解析结果：去掉区域标识与重复项，忽略不可能是访客来源的地址，数量不超过 maxHostAddrs。
func cleanHostAddrs(in []netip.Addr) []netip.Addr {
	var out []netip.Addr
	for _, a := range in {
		a = a.Unmap().WithZone("")
		if !a.IsValid() || a.IsUnspecified() || a.IsLoopback() || a.IsMulticast() || slices.Contains(out, a) {
			continue
		}
		out = append(out, a)
	}
	slices.SortFunc(out, netip.Addr.Compare)
	if len(out) > maxHostAddrs {
		out = out[:maxHostAddrs]
	}
	return out
}

// allowHostLoop 定时解析白名单中的域名，设置保存后由 hostWake 立即触发一次。
// 模块停止时退出并关闭 done。
func (m *Module) allowHostLoop(ctx context.Context, done chan<- struct{}) {
	defer close(done)
	for {
		t := time.NewTimer(m.refreshAllowHosts(ctx))
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-m.hostWake:
			t.Stop()
		case <-t.C:
		}
	}
}

// wakeAllowHosts 通知解析协程立即刷新，多次通知合并为一次。
func (m *Module) wakeAllowHosts() {
	select {
	case m.hostWake <- struct{}{}:
	default:
	}
}

// refreshAllowHosts 解析全部域名并应用结果，返回到下一次解析的间隔。
func (m *Module) refreshAllowHosts(ctx context.Context) time.Duration {
	hosts := m.cur().allowHosts()
	if len(hosts) == 0 {
		return hostInterval
	}
	type result struct {
		addrs []netip.Addr
		err   error
	}
	results := make([]result, len(hosts))
	var wg sync.WaitGroup
	// 限制同时进行的查询数，避免域名较多时对 DNS 服务器造成突发
	slots := make(chan struct{}, 8)
	for i, h := range hosts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			c, cancel := context.WithTimeout(ctx, hostTimeout)
			defer cancel()
			addrs, err := lookupAllowHost(c, h)
			if addrs = cleanHostAddrs(addrs); err == nil && len(addrs) == 0 {
				err = errors.New("没有可用的地址")
			}
			results[i] = result{addrs, err}
		}()
	}
	wg.Wait()

	m.mu.Lock()
	// 模块在解析期间停止（或停止后重新启动）时丢弃结果
	if !m.started || ctx.Err() != nil {
		m.mu.Unlock()
		return hostInterval
	}
	now, next := time.Now(), hostInterval
	// 解析期间设置可能已改变，只更新仍在白名单中的域名
	current := m.cfg.Settings.allowHosts()
	log := m.logs.Logger("")
	for i, h := range hosts {
		if !slices.Contains(current, h) {
			continue
		}
		e := m.hosts[h]
		if e == nil {
			e = &allowHost{}
			m.hosts[h] = e
		}
		before, failed := e.addrs(), e.err != ""
		e.update(results[i].addrs, results[i].err, now)
		after := e.addrs()
		// 只在状态变化时写日志，持续失败不会每分钟重复
		if e.err != "" && !failed {
			log.Warnf("白名单域名 %s 解析失败，已有地址最多沿用 %d 小时: %s", h, int(hostStale/time.Hour), e.err)
		}
		if !slices.Equal(before, after) {
			log.Infof("白名单域名 %s 当前地址: %s", h, addrText(after))
		}
		if e.fails > 0 && e.fails < hostFastRetries {
			next = hostRetry
		}
	}
	changed := m.applyHostsLocked()
	s := m.cur()
	if changed {
		// 与保存设置一样在 m.mu 内更新防火墙，避免与它交错时用旧结果覆盖新的白名单
		m.fw.setResolved(ctx, s.resolved)
	}
	m.mu.Unlock()
	m.liftHostBans(s.resolved)
	return next
}

// addrText 把地址列表连接为日志文本。
func addrText(list []netip.Addr) string {
	if len(list) == 0 {
		return "-"
	}
	out := make([]string, 0, len(list))
	for _, a := range list {
		out = append(out, a.String())
	}
	return strings.Join(out, "、")
}

// applyHostsLocked 清除已不在白名单中的域名，把解析结果写入设置快照与封禁表，返回地址是否有变化。
// 不更新防火墙，由调用方处理。调用方持有 m.mu。
func (m *Module) applyHostsLocked() bool {
	hosts := m.cfg.Settings.allowHosts()
	for h := range m.hosts {
		if !slices.Contains(hosts, h) {
			delete(m.hosts, h)
		}
	}
	var resolved []netip.Prefix
	for _, h := range hosts {
		if e := m.hosts[h]; e != nil {
			for _, a := range e.addrs() {
				resolved = append(resolved, netip.PrefixFrom(a, a.BitLen()))
			}
		}
	}
	s := m.cfg.Settings
	s.resolved = resolved
	changed := !slices.Equal(resolved, m.cur().resolved)
	m.settings.Store(&s)
	if m.started {
		banlist.Default.SetIgnore(s.ignoreSet(m.local).overlaps)
	}
	return changed
}

// liftHostBans 解除域名当前地址上的自动封禁：地址变化后到下一次解析之前，新地址还不在白名单中，
// 期间可能已被封禁，不解除的话要等封禁到期才能访问。手动封禁不受白名单限制，保持不变。
func (m *Module) liftHostBans(resolved []netip.Prefix) {
	if len(resolved) == 0 {
		return
	}
	keys := map[string]bool{}
	for _, p := range resolved {
		keys[banlist.KeyFor(p.Addr())] = true
	}
	for _, e := range banlist.Default.List() {
		if keys[e.Key] && e.Source != banlist.SourceManual && banlist.Default.Unban(e.Key) {
			m.logs.Logger("").Infof("%s 是白名单域名的当前地址，已解除自动封禁（%s）", e.Key, e.Reason)
		}
	}
}

// allowHostStatusLocked 返回各域名的解析状态，顺序与白名单一致。调用方持有 m.mu。
func (m *Module) allowHostStatusLocked() []AllowHostStatus {
	out := []AllowHostStatus{}
	for _, h := range m.cfg.Settings.allowHosts() {
		st := AllowHostStatus{Host: h, Addresses: []string{}}
		if e := m.hosts[h]; e != nil {
			st.UpdatedAt, st.Error = e.updated, e.err
			for _, a := range e.addrs() {
				st.Addresses = append(st.Addresses, a.String())
			}
		}
		out = append(out, st)
	}
	return out
}

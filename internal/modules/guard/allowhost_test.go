package guard

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/banlist"
)

// fakeDNS 是测试用的解析结果表，未登记的域名返回错误。
type fakeDNS struct {
	mu    sync.Mutex
	hosts map[string][]string
	calls int
}

func (d *fakeDNS) set(host string, addrs ...string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.hosts[host] = addrs
}

func (d *fakeDNS) remove(host string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.hosts, host)
}

// stubDNS 替换域名解析；间隔调长，测试中由保存设置或直接调用触发刷新。
func stubDNS(t *testing.T) *fakeDNS {
	t.Helper()
	d := &fakeDNS{hosts: map[string][]string{}}
	oldLookup, oldInterval, oldRetry := lookupAllowHost, hostInterval, hostRetry
	hostInterval, hostRetry = time.Hour, time.Hour
	lookupAllowHost = func(_ context.Context, host string) ([]netip.Addr, error) {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.calls++
		list, ok := d.hosts[host]
		if !ok {
			return nil, errors.New("no such host")
		}
		var out []netip.Addr
		for _, s := range list {
			out = append(out, netip.MustParseAddr(s))
		}
		return out, nil
	}
	// 清理按后进先出执行：先由模块的清理停止解析协程，再恢复这里的变量
	t.Cleanup(func() { lookupAllowHost, hostInterval, hostRetry = oldLookup, oldInterval, oldRetry })
	return d
}

func addrsOf(list ...string) []netip.Addr {
	var out []netip.Addr
	for _, s := range list {
		out = append(out, netip.MustParseAddr(s))
	}
	return out
}

// putSettings 经接口保存设置，返回状态码。
func putSettings(t *testing.T, m *Module, s Settings) int {
	t.Helper()
	body, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPut, "/settings", strings.NewReader(string(body)))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	m.handlePutSettings(w, r)
	return w.Code
}

func waitCond(t *testing.T, what string, f func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !f() {
		if time.Now().After(deadline) {
			t.Fatalf("等待超时: %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestParseAllowHost(t *testing.T) {
	for in, want := range map[string]string{
		"home.example.com":   "home.example.com",
		" Home.Example.COM.": "home.example.com",
		"nas_1.example.com":  "nas_1.example.com",
		"例子.example.com":     "xn--fsqu00a.example.com",
	} {
		if got, ok := parseAllowHost(in); !ok || got != want {
			t.Errorf("parseAllowHost(%q) = %q, %v", in, got, ok)
		}
	}
	// 写错的 IP、带端口或路径的地址、通配域名、单段主机名都不接受
	for _, bad := range []string{"", "*", "*.example.com", "203.0.113", "1.2.3.999", "1.2.3.4/33", "example.com:443",
		"https://example.com", "example.com/a", "localhost", "a b.com", "-a.com"} {
		if got, ok := parseAllowHost(bad); ok {
			t.Errorf("parseAllowHost(%q) 应无效，实际 %q", bad, got)
		}
	}
}

func TestSettingsValidateHosts(t *testing.T) {
	s := defaultSettings()
	s.IgnoreList = []string{"203.0.113.0/24", "Home.Example.com."}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.IgnoreList, []string{"203.0.113.0/24", "home.example.com"}) {
		t.Fatalf("规范化结果不符: %v", s.IgnoreList)
	}
	many := defaultSettings()
	for i := range maxAllowHosts + 1 {
		many.IgnoreList = append(many.IgnoreList, "h"+strings.Repeat("a", i%50)+string(rune('a'+i/50))+".example.com")
	}
	if many.Validate() == nil {
		t.Fatal("域名数量超过上限应报错")
	}
	many.IgnoreList = many.IgnoreList[:maxAllowHosts]
	if err := many.Validate(); err != nil {
		t.Fatalf("达到上限应合法: %v", err)
	}
}

func TestAllowHostUpdate(t *testing.T) {
	h := &allowHost{}
	t0 := time.Now()
	h.update(addrsOf("203.0.113.1"), nil, t0)
	// 结果里暂时缺少的地址在宽限期内保留，过后去掉
	h.update(addrsOf("203.0.113.2"), nil, t0.Add(time.Minute))
	if got := h.addrs(); !slices.Equal(got, addrsOf("203.0.113.1", "203.0.113.2")) {
		t.Fatalf("宽限期内应保留旧地址: %v", got)
	}
	h.update(addrsOf("203.0.113.2"), nil, t0.Add(hostGrace+time.Second))
	if got := h.addrs(); !slices.Equal(got, addrsOf("203.0.113.2")) {
		t.Fatalf("宽限期过后应去掉旧地址: %v", got)
	}
	// 解析失败时沿用，超过 hostStale 后清空
	last := t0.Add(hostGrace + time.Second)
	h.update(nil, errors.New("timeout"), last.Add(hostStale-time.Minute))
	if len(h.addrs()) != 1 || h.err == "" || h.fails != 1 {
		t.Fatalf("解析失败应沿用旧地址: %+v", h)
	}
	h.update(nil, errors.New("timeout"), last.Add(hostStale+time.Minute))
	if len(h.addrs()) != 0 || h.fails != 2 {
		t.Fatalf("长时间失败应清空: %+v", h)
	}
	h.update(addrsOf("203.0.113.3"), nil, last.Add(hostStale+2*time.Minute))
	if h.err != "" || h.fails != 0 || len(h.addrs()) != 1 {
		t.Fatalf("恢复后应清除错误: %+v", h)
	}
}

func TestCleanHostAddrs(t *testing.T) {
	got := cleanHostAddrs(addrsOf("::ffff:203.0.113.1", "203.0.113.1", "0.0.0.0", "127.0.0.1", "::1", "224.0.0.1", "2001:db8::1"))
	if !slices.Equal(got, addrsOf("203.0.113.1", "2001:db8::1")) {
		t.Fatalf("整理结果不符: %v", got)
	}
	var many []netip.Addr
	a := netip.MustParseAddr("198.51.100.0")
	for range maxHostAddrs + 5 {
		many = append(many, a)
		a = a.Next()
	}
	if n := len(cleanHostAddrs(many)); n != maxHostAddrs {
		t.Fatalf("地址数应限制为 %d，实际 %d", maxHostAddrs, n)
	}
}

// 保存含域名的白名单后立即解析生效；地址变化后新地址上的自动封禁被解除，手动封禁保留；删除域名后不再放行。
func TestAllowHostModule(t *testing.T) {
	d := stubDNS(t)
	d.set("home.example.com", "203.0.113.10", "2001:db8:1:2::9")
	m := newTestModule(t)
	home := netip.MustParseAddr("203.0.113.10")
	v6 := netip.MustParseAddr("2001:db8:1:2::9")

	// 加入白名单之前已被自动封禁
	m.ban(home, 0, "测试", "jail:x", "x", "", "")
	if !banlist.Default.Banned(home) {
		t.Fatal("加入白名单前应能封禁")
	}
	s := m.cur()
	s.IgnoreList = []string{"home.example.com"}
	if code := putSettings(t, m, s); code != http.StatusOK {
		t.Fatalf("保存失败: %d", code)
	}
	waitCond(t, "域名解析后解除封禁", func() bool { return banlist.Default.Ignored(home) && !banlist.Default.Banned(home) })
	m.ban(home, 0, "测试", "jail:x", "x", "", "")
	// 单个 IPv6 地址保护所在的 /64
	m.ban(netip.MustParseAddr("2001:db8:1:2::77"), 0, "测试", "jail:x", "x", "", "")
	if banlist.Default.Banned(home) || banlist.Default.Banned(v6) {
		t.Fatal("白名单域名的地址不应被封禁")
	}

	// 地址变化：解析之前新地址被封，刷新后解除；另一个来源的封禁不受影响
	next, other := netip.MustParseAddr("203.0.113.20"), netip.MustParseAddr("198.51.100.7")
	m.ban(next, -1, "测试", "jail:x", "x", "", "")
	m.ban(other, 0, "测试", "jail:x", "x", "", "")
	d.set("home.example.com", next.String())
	m.refreshAllowHosts(m.ctx)
	if banlist.Default.Banned(next) || !banlist.Default.Banned(other) {
		t.Fatal("只应解除域名新地址的封禁")
	}

	// 手动封禁不受白名单限制，刷新时也不解除
	if _, err := ManualBan(next.String(), 0, "", "192.0.2.1", m.cur()); err != nil {
		t.Fatal(err)
	}
	m.refreshAllowHosts(m.ctx)
	if !banlist.Default.Banned(next) {
		t.Fatal("手动封禁应保留")
	}
	banlist.Default.Unban(next.String())

	// 解析失败时沿用旧地址，状态带错误
	d.remove("home.example.com")
	m.refreshAllowHosts(m.ctx)
	m.mu.Lock()
	st := m.allowHostStatusLocked()
	m.mu.Unlock()
	if len(st) != 1 || st[0].Error == "" || len(st[0].Addresses) == 0 || st[0].UpdatedAt.IsZero() || !banlist.Default.Ignored(next) {
		t.Fatalf("解析失败应沿用旧地址并报告错误: %+v", st)
	}

	// 解析结果只在运行时使用，不写入配置
	data, err := json.Marshal(m.cur())
	if err != nil || strings.Contains(string(data), "203.0.113") {
		t.Fatalf("解析结果不应输出: %s %v", data, err)
	}

	// 改动其他设置时保留已有解析结果，去掉域名后立即失效
	s = m.cur()
	s.resolved = nil
	s.BanSeconds = 7200
	putSettings(t, m, s)
	if !banlist.Default.Ignored(next) {
		t.Fatal("保存其他设置不应丢失解析结果")
	}
	s.IgnoreList = []string{}
	putSettings(t, m, s)
	if banlist.Default.Ignored(next) {
		t.Fatal("删除域名后不应再放行")
	}
}

// 连续失败时先用较短间隔重试，之后恢复正常间隔；没有域名时不解析。
func TestAllowHostRetryInterval(t *testing.T) {
	d := stubDNS(t)
	hostRetry = time.Minute
	m := newTestModule(t)
	// 停掉后台解析协程，由测试逐次调用，避免多计一次失败
	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.started, m.ctx = true, context.Background()
	m.mu.Unlock()
	if next := m.refreshAllowHosts(m.ctx); next != hostInterval || d.calls != 0 {
		t.Fatalf("没有域名时不应解析: %v %d", next, d.calls)
	}
	m.mu.Lock()
	m.cfg.Settings.IgnoreList = []string{"bad.example.com"}
	m.applyHostsLocked()
	m.mu.Unlock()
	for i := 1; i < hostFastRetries; i++ {
		if next := m.refreshAllowHosts(m.ctx); next != hostRetry {
			t.Fatalf("第 %d 次失败应快速重试: %v", i, next)
		}
	}
	if next := m.refreshAllowHosts(m.ctx); next != hostInterval {
		t.Fatalf("多次失败后应恢复正常间隔: %v", next)
	}
	// 已取消的上下文（模块停止）丢弃结果
	d.set("bad.example.com", "203.0.113.30")
	ctx, cancel := context.WithCancel(m.ctx)
	cancel()
	m.refreshAllowHosts(ctx)
	if banlist.Default.Ignored(netip.MustParseAddr("203.0.113.30")) {
		t.Fatal("模块停止后不应应用结果")
	}
}

// 域名地址变化时重写防火墙的放行集合；写入失败后由轮询重试，成功后不再重写。
func TestFirewallSetResolved(t *testing.T) {
	cleanDefault(t)
	stubPeers(t, map[int]map[netip.Addr]bool{})
	fake := &fakeNFT{}
	fw := activeFirewall(t, fake)
	ctx := context.Background()
	fake.fail = func(string, []string) error { return errors.New("busy") }
	fw.setResolved(ctx, []netip.Prefix{netip.MustParsePrefix("203.0.113.10/32"), netip.MustParsePrefix("2001:db8:1:2::9/128")})
	if !fw.allowRetry {
		t.Fatal("写入失败应记录重试")
	}
	fake.fail = nil
	fw.refreshTrust(ctx)
	got := fake.last()
	if fw.allowRetry || !strings.Contains(got, "203.0.113.10") || !strings.Contains(got, "2001:db8:1:2::/64") {
		t.Fatalf("轮询应重试写入放行集合:\n%s", got)
	}
	n := len(fake.calls)
	fw.refreshTrust(ctx)
	if len(fake.calls) != n {
		t.Fatal("写入成功后不应重复写入")
	}
}

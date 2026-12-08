package frp

import (
	"net/netip"
	"sort"
	"strings"
	"sync"
	"time"
)

// 用户连接统计的容量上限：只保存在内存中，全部有界，异常客户端或扫描流量不会让占用无限增长。
const (
	// connMinutes 为按分钟统计连接数的时长（最近 60 分钟）
	connMinutes = 60
	// maxConnProxies 为单个 frps 实例统计的代理数上限，超出时淘汰最久没有连接的代理
	maxConnProxies = 512
	// maxConnSources 为单个代理记住的来源地址数上限，超出时淘汰最久没有连接的地址
	maxConnSources = 64
	// connProxyTTL 为代理在 frps 中已不存在时，其统计仍随状态一起返回的时长
	connProxyTTL = time.Hour
)

// userConnMarker 是 frps 接受 tcp 类代理用户连接时打印的日志（info 级别）：
// [I] [proxy/proxy.go:260] [<run id>] [<代理名>] get a user connection [<来源地址:端口>]
const userConnMarker = "] get a user connection ["

// parseUserConn 从 frps 的一行日志中取出代理名与来源地址；不是用户连接日志时 ok 为 false。
// 代理名取紧挨日志内容之前的方括号；地址可能是 [IPv6]:端口，取到最后一个 ] 为止。
func parseUserConn(line string) (name string, addr netip.Addr, ok bool) {
	i := strings.Index(line, userConnMarker)
	if i < 0 {
		return "", netip.Addr{}, false
	}
	prefix := line[:i]
	j := strings.LastIndexByte(prefix, '[')
	if j < 0 {
		return "", netip.Addr{}, false
	}
	name = prefix[j+1:]
	rest := line[i+len(userConnMarker):]
	k := strings.LastIndexByte(rest, ']')
	if name == "" || k < 0 {
		return "", netip.Addr{}, false
	}
	raw := rest[:k]
	if ap, err := netip.ParseAddrPort(raw); err == nil {
		return name, ap.Addr().Unmap(), true
	}
	if a, err := netip.ParseAddr(raw); err == nil {
		return name, a.Unmap(), true
	}
	return "", netip.Addr{}, false
}

// connTracker 统计一个 frps 实例各代理的用户连接：总数、最近 60 分钟每分钟的连接数与来源地址。
// 数据来自 frps 的日志输出（见 userConnMarker），不额外拦截连接，不影响转发性能；只覆盖 tcp 类代理，
// frps 的日志级别调到 warn 以上时没有数据。
type connTracker struct {
	mu      sync.Mutex
	proxies map[string]*proxyConns
	now     func() time.Time
}

type proxyConns struct {
	total   uint64
	last    time.Time
	minutes [connMinutes]minuteCount
	sources map[netip.Addr]*connSource
}

// minuteCount 为环形缓冲中的一格：minute 为 Unix 分钟数，格子被新的一分钟复用时计数清零。
type minuteCount struct {
	minute int64
	count  uint32
}

type connSource struct {
	count       uint64
	first, last time.Time
}

func newConnTracker() *connTracker {
	return &connTracker{proxies: map[string]*proxyConns{}, now: time.Now}
}

// onLine 是 frps 进程每行输出的回调；不是用户连接日志时只做一次子串查找。
func (t *connTracker) onLine(line string) {
	if !strings.Contains(line, userConnMarker) {
		return
	}
	if name, addr, ok := parseUserConn(line); ok {
		t.record(name, addr)
	}
}

// record 记录代理 name 收到来自 addr 的一个连接。
func (t *connTracker) record(name string, addr netip.Addr) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	p := t.proxies[name]
	if p == nil {
		if len(t.proxies) >= maxConnProxies {
			t.evictProxyLocked()
		}
		p = &proxyConns{sources: map[netip.Addr]*connSource{}}
		t.proxies[name] = p
	}
	p.total++
	p.last = now
	minute := now.Unix() / 60
	b := &p.minutes[minute%connMinutes]
	if b.minute != minute {
		b.minute, b.count = minute, 0
	}
	b.count++
	s := p.sources[addr]
	if s == nil {
		if len(p.sources) >= maxConnSources {
			evictSource(p.sources)
		}
		s = &connSource{first: now}
		p.sources[addr] = s
	}
	s.count++
	s.last = now
}

// evictProxyLocked 淘汰最久没有连接的代理。只在新增代理且已满时调用，代理数有上限，线性查找即可。
func (t *connTracker) evictProxyLocked() {
	var oldest string
	var at time.Time
	for name, p := range t.proxies {
		if oldest == "" || p.last.Before(at) {
			oldest, at = name, p.last
		}
	}
	delete(t.proxies, oldest)
}

func evictSource(m map[netip.Addr]*connSource) {
	var oldest netip.Addr
	var at time.Time
	first := true
	for a, s := range m {
		if first || s.last.Before(at) {
			oldest, at, first = a, s.last, false
		}
	}
	delete(m, oldest)
}

// ConnSource 是一个来源地址的连接统计。
type ConnSource struct {
	IP    string    `json:"ip"`
	Count uint64    `json:"count"`
	First time.Time `json:"first"`
	Last  time.Time `json:"last"`
}

// ProxyConnStats 是一个代理的用户连接统计。
type ProxyConnStats struct {
	// Total 为 Gately 启动（或开始统计该代理）以来的连接总数
	Total uint64 `json:"total"`
	// LastMinute 为当前这一分钟的连接数
	LastMinute uint32 `json:"lastMinute"`
	// Recent 为最近 60 分钟的连接总数
	Recent uint64    `json:"recent"`
	Last   time.Time `json:"last"`
	// Minutes 为最近 60 分钟每分钟的连接数，按时间先后排列，最后一个是当前分钟
	Minutes []uint32 `json:"minutes"`
	// Sources 为最近连接过的来源地址（最多 64 个），按最近连接时间倒序
	Sources []ConnSource `json:"sources"`
}

// snapshot 返回各代理的统计，以及时间轴起点（最早一分钟的 Unix 秒）。
// 超过 connProxyTTL 没有连接的代理一并清理，已删除的代理不会一直留在内存里。
func (t *connTracker) snapshot() (map[string]ProxyConnStats, int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	cur := now.Unix() / 60
	start := (cur - connMinutes + 1) * 60
	out := make(map[string]ProxyConnStats, len(t.proxies))
	for name, p := range t.proxies {
		if now.Sub(p.last) > 24*time.Hour {
			delete(t.proxies, name)
			continue
		}
		st := ProxyConnStats{Total: p.total, Last: p.last, Minutes: make([]uint32, connMinutes)}
		for i := 0; i < connMinutes; i++ {
			minute := cur - connMinutes + 1 + int64(i)
			if b := p.minutes[minute%connMinutes]; b.minute == minute {
				st.Minutes[i] = b.count
				st.Recent += uint64(b.count)
			}
		}
		st.LastMinute = st.Minutes[connMinutes-1]
		st.Sources = make([]ConnSource, 0, len(p.sources))
		for a, s := range p.sources {
			st.Sources = append(st.Sources, ConnSource{IP: a.String(), Count: s.count, First: s.first, Last: s.last})
		}
		sort.Slice(st.Sources, func(i, j int) bool {
			if !st.Sources[i].Last.Equal(st.Sources[j].Last) {
				return st.Sources[i].Last.After(st.Sources[j].Last)
			}
			return st.Sources[i].IP < st.Sources[j].IP
		})
		out[name] = st
	}
	return out, start
}

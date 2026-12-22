package protoroute

import (
	"context"
	"errors"
	"fmt"
	"github.com/wangwanjie/gately/internal/fwopen"
	"net"
	"slices"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/wangwanjie/gately/internal/hops"
	"github.com/wangwanjie/gately/internal/inproc"
	"github.com/wangwanjie/gately/internal/iplist"
	"github.com/wangwanjie/gately/internal/knockgate"
	"github.com/wangwanjie/gately/internal/l4proxy"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/netpipe"
	"github.com/wangwanjie/gately/internal/spa"
)

// StatsSnapshot 是规则统计的快照，用于 API 输出。
type StatsSnapshot struct {
	ActiveConns int64 `json:"activeConns"`
	TotalConns  int64 `json:"totalConns"`
	BytesIn     int64 `json:"bytesIn"`
	BytesOut    int64 `json:"bytesOut"`
	// RouteConns 与规则的 routes 一一对应，为各路由累计连接数
	RouteConns   []int64 `json:"routeConns"`
	DefaultConns int64   `json:"defaultConns"`
	// Rejected 是未命中路由且没有默认目标而被断开的连接数
	Rejected int64 `json:"rejected"`
	// Denied 是不满足来源 IP 访问控制而被断开的连接数
	Denied int64 `json:"denied"`
	// KnockDenied 是没有有效敲门授权（规则或路由要求敲门）而被断开的连接数
	KnockDenied int64 `json:"knockDenied"`
}

// runtime 是规则运行时可热替换的部分：路由表、默认目标、识别超时、来源 IP 访问控制、日志名与全局参数。
// 每个新连接开始时读取一次当前 runtime，替换后新连接立即使用新配置，已建立的连接不受影响。
type runtime struct {
	rule     Rule
	settings Settings
	log      *logbuf.Logger
	router   *router
	// filter 为编译后的来源 IP 访问控制，nil 表示不限制
	filter *iplist.Filter
}

// newRuntime 构建规则的 runtime；prev 为热更新前的 runtime，非 nil 时各路由与默认目标沿用其命中计数（规则见 router.inheritCounts）。
func newRuntime(rule Rule, settings Settings, log *logbuf.Logger, prev *runtime) *runtime {
	rt := newRouter(rule)
	if prev != nil {
		rt.inheritCounts(prev.router)
	}
	return &runtime{rule: rule, settings: settings, log: log, router: rt, filter: rule.Access.Compile()}
}

// sniffTimeout 返回规则的识别超时，未设置时使用默认值。
func (rt *runtime) sniffTimeout() time.Duration {
	if rt.rule.SniffTimeout > 0 {
		return time.Duration(rt.rule.SniffTimeout * float64(time.Second))
	}
	return defaultSniffTimeout
}

// runner 负责一条规则的全部监听器。
type runner struct {
	// rule、settings 为启动监听时的配置，决定监听的协议、端口映射与连接上限；运行中只读
	rule     Rule
	settings Settings
	stats    l4proxy.Stats
	rejected atomic.Int64
	// denied 为不满足来源 IP 访问控制而被断开的连接数
	denied atomic.Int64
	// knockDenied 为没有有效敲门授权而被断开的连接数
	knockDenied atomic.Int64
	cur         atomic.Pointer[runtime]
	srv         l4proxy.Server
	// listenErrors 记录启动失败的监听项，供界面展示
	listenErrors []string
	// listening 为监听成功的端口（协议 -> 端口），自动放行防火墙只放行这些端口
	listening map[string][]int
	// noWebWarnAt 为上一次以 Warn 记录「目标 Web 监听未运行」的时间（UnixNano），
	// 引用的监听被停用或删除后每个访客连接都会遇到，限频避免扫描流量刷屏
	noWebWarnAt atomic.Int64
}

// noWebWarnInterval 为「目标 Web 监听未运行」以 Warn 记录的最小间隔，其余记为 Debug。
const noWebWarnInterval = time.Minute

// warnNoWeb 判断本次「目标 Web 监听未运行」是否应以 Warn 记录（每个规则每分钟至多一次）。
func (r *runner) warnNoWeb(now time.Time) bool {
	last := r.noWebWarnAt.Load()
	if last != 0 && now.UnixNano()-last < int64(noWebWarnInterval) {
		return false
	}
	return r.noWebWarnAt.CompareAndSwap(last, now.UnixNano())
}

func newRunner(rule Rule, settings Settings, log *logbuf.Logger) *runner {
	r := &runner{rule: rule, settings: settings}
	r.cur.Store(newRuntime(rule, settings, log, nil))
	return r
}

// current 返回当前生效的 runtime。
func (r *runner) current() *runtime {
	return r.cur.Load()
}

// snapshot 输出规则统计与各路由的命中数。
func (r *runner) snapshot() StatsSnapshot {
	rt := r.current().router
	snap := StatsSnapshot{
		ActiveConns: r.stats.ActiveConns.Load(),
		TotalConns:  r.stats.TotalConns.Load(),
		BytesIn:     r.stats.BytesIn.Load(),
		BytesOut:    r.stats.BytesOut.Load(),
		RouteConns:  make([]int64, len(rt.targets)),
		Rejected:    r.rejected.Load(),
		Denied:      r.denied.Load(),
		KnockDenied: r.knockDenied.Load(),
	}
	for i, t := range rt.targets {
		snap.RouteConns[i] = t.conns.Load()
	}
	if rt.fallback != nil {
		snap.DefaultConns = rt.fallback.conns.Load()
	}
	return snap
}

// effectiveLimits 返回规则实际使用的每端口连接上限（规则未设置时取全局默认值）。
func effectiveLimits(rule Rule, settings Settings) l4proxy.Limits {
	limits := l4proxy.Limits{Max: settings.DefaultMaxConnections}
	if rule.MaxConnections > 0 {
		limits.Max = rule.MaxConnections
	}
	limits.PerSource = l4proxy.PerSourceLimit(rule.MaxConnsPerSource, settings.DefaultMaxConnsPerSource, limits.Max)
	// 保存时已校验，配置文件中手工写错的项在这里整体忽略
	limits.Exempt, _ = l4proxy.ParseExempt(settings.PerSourceExempt)
	return limits
}

// canUpdate 判断新配置能否在不重新监听的情况下生效：监听协议、地址、端口映射与连接上限都不变，
// 且当前所有端口都在正常监听（有端口监听失败时需要重启以便重试）。
func (r *runner) canUpdate(rule Rule, settings Settings) bool {
	if len(r.listenErrors) > 0 {
		return false
	}
	old := r.rule
	if !slices.Equal(old.Protocols, rule.Protocols) || old.ListenAddress != rule.ListenAddress ||
		old.ListenPorts != rule.ListenPorts || old.TargetPorts != rule.TargetPorts {
		return false
	}
	return effectiveLimits(old, r.settings).Equal(effectiveLimits(rule, settings))
}

// update 热替换路由表、默认目标与识别超时，监听器与已建立的连接保持不断，各路由与默认目标的命中计数沿用旧值。
// 调用前需用 canUpdate 确认；update 只在模块锁内调用，不会并发执行。
func (r *runner) update(rule Rule, settings Settings, log *logbuf.Logger) {
	// 沿用同一个日志写入器只更新来源名称：已建立的连接沿用旧配置，规则改名后它们的日志同样使用新名称
	if prev := r.current(); prev != nil && prev.log != nil {
		prev.log.SetSource(log.Source())
		log = prev.log
	}
	r.cur.Store(newRuntime(rule, settings, log, r.current()))
	log.Infof("配置已更新，监听未中断")
}

// start 为每个 协议×端口 建立监听。部分端口失败时其余端口照常工作。
func (r *runner) start(parent context.Context) error {
	pairs, err := l4proxy.MapPorts(r.rule.ListenPorts, r.rule.TargetPorts)
	if err != nil {
		return err
	}
	ctx := r.srv.Context(parent)
	log := r.current().log
	limits := effectiveLimits(r.rule, r.settings)

	okCount := 0
	for _, proto := range r.rule.Protocols {
		for _, pair := range pairs {
			addr := net.JoinHostPort(r.rule.ListenAddress, strconv.Itoa(pair.Listen))
			err := r.srv.ServeTCP(ctx, proto, addr, limits, func(format string, args ...any) {
				r.current().log.Warnf(format, args...)
			}, func(conn net.Conn) {
				// 每个连接固定使用建立时的配置，热更新只影响之后的新连接
				r.handle(ctx, r.current(), conn, pair)
			})
			if err != nil {
				msg := fmt.Sprintf("%s %s 监听失败: %v", proto, addr, err)
				r.listenErrors = append(r.listenErrors, msg)
				log.Errorf("%s", msg)
				continue
			}
			okCount++
			if r.listening == nil {
				r.listening = map[string][]int{}
			}
			r.listening[proto] = append(r.listening[proto], pair.Listen)
			if disabled := disabledRoutes(r.rule.Routes); disabled > 0 {
				log.Infof("%s %s 已启动（协议分流，%d 条路由，%d 条已停用）", proto, addr, len(r.rule.Routes), disabled)
			} else {
				log.Infof("%s %s 已启动（协议分流，%d 条路由）", proto, addr, len(r.rule.Routes))
			}
		}
	}
	if okCount == 0 {
		r.stop()
		return errors.New("所有端口监听失败")
	}
	return nil
}

// stop 关闭全部监听器与连接，并等待协程退出。
func (r *runner) stop() {
	r.srv.Stop()
}

// handle 预读客户端最先发送的数据，识别协议（TLS 再取 SNI 与 ALPN，HTTP 再取 Host）选择目标后透传整个连接，不解密、不终止任何协议。
// 与 haproxy 的 inspect-delay + req_ssl_sni 行为一致：无法识别、未命中路由时交给默认目标；
// 超时未收到任何数据的连接交给「等待超时」路由，没有该路由时同样交给默认目标。
func (r *runner) handle(ctx context.Context, rt *runtime, client net.Conn, pair l4proxy.PortPair) {
	defer client.Close()
	// 封禁地址已在 Accept 时拒绝，这里再按名单与敲门判断：不满足时不预读数据、不连接任何目标。
	// 规则要求敲门且有敲门路由时，还没敲门的来源仍可以发送敲门报文：继续识别，但只允许交给敲门路由
	spa := rt.rule.hasSPARoute()
	knockOnly := false
	switch rt.filter.Reason(client.RemoteAddr()) {
	case iplist.DenyList:
		r.denied.Add(1)
		rt.log.Debugf("%s 不满足来源 IP 访问控制，已断开", client.RemoteAddr())
		return
	case iplist.DenyKnock:
		if !spa {
			r.knockDenied.Add(1)
			rt.log.Debugf("%s 没有有效的敲门授权，已断开", client.RemoteAddr())
			return
		}
		knockOnly = true
	}
	// 规则停止时立即关闭仍在识别或连接目标的客户端，不必等识别超时（最长 60 秒），停止与重启不会被拖住
	stopClose := context.AfterFunc(ctx, func() { _ = client.Close() })
	defer stopClose()
	r.stats.ActiveConns.Add(1)
	r.stats.TotalConns.Add(1)
	defer r.stats.ActiveConns.Add(-1)

	peeked, res, err := sniffConnHeaders(client, rt.sniffTimeout(), spa, rt.router.wantHeaders)
	if err != nil {
		// 客户端在识别完成前断开
		return
	}

	t := rt.router.match(res)
	if t == nil {
		r.rejected.Add(1)
		rt.log.Debugf("%s %s 未命中路由且未设置默认目标，已断开", client.RemoteAddr(), describeSniff(res))
		return
	}
	if (knockOnly && !t.spa) || (t.knock != "" && !knockAllowed(client.RemoteAddr(), t.knock)) {
		r.knockDenied.Add(1)
		rt.log.Debugf("%s %s 没有有效的敲门授权，已断开", client.RemoteAddr(), describeSniff(res))
		return
	}
	t.conns.Add(1)
	if t.spa {
		r.handleSPA(rt, client, peeked)
		return
	}
	port := t.port
	if t == rt.router.fallback {
		port = pair.Target
	} else if port == 0 {
		port = pair.Listen
	}
	dialTimeout := time.Duration(rt.settings.DialTimeout) * time.Second
	var conn net.Conn
	if t.web != "" {
		// 本机 Web 监听：经进程内通道直接交付，Web 服务看到的对端就是访客地址
		dctx, cancel := context.WithTimeout(ctx, dialTimeout)
		conn, err = inproc.Dial(dctx, t.web, client.RemoteAddr(), client.LocalAddr())
		cancel()
	} else {
		conn, err = t.picker.DialContext(ctx, "tcp", port, dialTimeout)
	}
	if err != nil {
		if t.web != "" && errors.Is(err, inproc.ErrNoListener) && !r.warnNoWeb(time.Now()) {
			rt.log.Debugf("%s %s 连接目标失败: %v", client.RemoteAddr(), describeSniff(res), err)
			return
		}
		rt.log.Warnf("%s %s 连接目标失败: %v", client.RemoteAddr(), describeSniff(res), err)
		return
	}
	defer conn.Close()
	// 目标在本机（含本机 Web 监听的进程内连接）时登记这一跳，管理界面经此规则访问时能识别出访问路径
	defer hops.Track(client, conn, hops.Hop{Module: "protoroute", Rule: rt.rule.Key, Route: t.name})()
	if t.web != "" {
		// 内存连接是同步的：Web 监听迟迟不读时写入预读数据会一直阻塞，限定在连接超时内
		_ = conn.SetWriteDeadline(time.Now().Add(dialTimeout))
	}
	if err := l4proxy.WritePrefix(conn, client, t.proxyProtocol, peeked); err != nil {
		rt.log.Warnf("%s 写入目标失败: %v", client.RemoteAddr(), err)
		return
	}
	rt.log.Debugf("%s %s -> %s", client.RemoteAddr(), describeSniff(res), conn.RemoteAddr())

	if t.web != "" {
		_ = conn.SetWriteDeadline(time.Time{})
	}
	// 预读的数据已直接写给目标，这里传入原始连接，Linux 上 io.Copy 可走 splice 零拷贝
	in, out := netpipe.Join(ctx, client, conn)
	r.stats.BytesIn.Add(in + int64(len(peeked)))
	r.stats.BytesOut.Add(out)
}

// knockAllowed 判断来源地址是否持有敲门规则的有效授权。
func knockAllowed(addr net.Addr, rule string) bool {
	a, ok := iplist.AddrOf(addr)
	return ok && knockgate.Default.Allowed(a, rule)
}

// spaReadTimeout 为读取敲门报文剩余部分的最长时间：fwknop 客户端连接后一次发完报文就关闭连接
var spaReadTimeout = 2 * time.Second

// handleSPA 读完客户端发来的敲门报文（直到对方关闭连接，最多 spa.MaxPacketLen 字节）交给端口敲门模块，不回复任何数据。
func (r *runner) handleSPA(rt *runtime, client net.Conn, peeked []byte) {
	buf := append([]byte{}, peeked...)
	_ = client.SetReadDeadline(time.Now().Add(spaReadTimeout))
	tmp := make([]byte, 2048)
	for len(buf) <= spa.MaxPacketLen {
		n, err := client.Read(tmp)
		buf = append(buf, tmp[:n]...)
		if err != nil {
			break
		}
	}
	if len(buf) > spa.MaxPacketLen {
		rt.log.Debugf("%s 敲门报文超过 %d 字节，已丢弃", client.RemoteAddr(), spa.MaxPacketLen)
		return
	}
	a, ok := iplist.AddrOf(client.RemoteAddr())
	if !ok {
		return
	}
	// 认证结果由端口敲门模块记录日志，这里只在模块未运行时提示
	if err := knockgate.Default.Submit(buf, a, "TCP "+rt.log.Source()); errors.Is(err, knockgate.ErrUnavailable) {
		rt.log.Warnf("%s 发来敲门报文，但端口敲门模块未运行", client.RemoteAddr())
	}
}

// describeSniff 生成识别结果的日志描述，例如 "tls SNI \"a.example.com\" ALPN [h2]"。
func describeSniff(res sniffResult) string {
	proto := res.Proto
	if proto == "" {
		proto = "unknown"
	}
	switch res.Proto {
	case ProtoTLS:
		return fmt.Sprintf("%s SNI %q ALPN %v", proto, res.Host, res.ALPN)
	case ProtoHTTP:
		if ua := res.Headers["user-agent"]; len(ua) > 0 {
			return fmt.Sprintf("%s Host %q User-Agent %q", proto, res.Host, ua[0])
		}
		return fmt.Sprintf("%s Host %q", proto, res.Host)
	case ProtoMinecraft:
		return fmt.Sprintf("%s Host %q", proto, res.Host)
	}
	return proto
}

// disabledRoutes 返回停用的路由数量，用于启动日志。
func disabledRoutes(routes []Route) int {
	n := 0
	for _, rt := range routes {
		if rt.Disabled {
			n++
		}
	}
	return n
}

// firewallPorts 返回自动放行防火墙需要放行的端口：只包含监听成功的端口，连续端口合并为区间。
func (r *runner) firewallPorts() []fwopen.Port {
	var out []fwopen.Port
	for _, proto := range r.rule.Protocols {
		out = append(out, fwopen.ForListen(proto, r.rule.ListenAddress, r.listening[proto])...)
	}
	return out
}

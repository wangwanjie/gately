package webservice

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	proxyproto "github.com/pires/go-proxyproto"

	"github.com/wangwanjie/gately/internal/acmehttp"
)

// listenerGeo 是编译后的监听级国家过滤（#221），修改时整体替换，不需要重启监听。
type listenerGeo struct {
	mode      string
	countries map[string]bool
	// codes 为按配置顺序的国家代码，供试匹配展示
	codes []string
}

// newListenerGeo 按监听配置编译国家过滤，未开启时返回 nil。
func newListenerGeo(cfg Listener) *listenerGeo {
	if cfg.CountryMode == CountryOff || len(cfg.Countries) == 0 {
		return nil
	}
	g := &listenerGeo{mode: cfg.CountryMode, countries: map[string]bool{}}
	for _, c := range cfg.Countries {
		c = strings.ToUpper(c)
		g.countries[c] = true
		g.codes = append(g.codes, c)
	}
	return g
}

// allowed 判断地址是否允许访问。地址无效（拿不到来源）时放行，交给站点自己的访问控制。
func (g *listenerGeo) allowed(a netip.Addr) bool {
	if g == nil || !a.IsValid() {
		return true
	}
	return countryPermits(g.mode, g.countries, a.Unmap())
}

// countryDenied 判断访客地址是否被监听级国家过滤拒绝，用于请求阶段与握手失败上报。
func (l *listenerRunner) countryDenied(a netip.Addr) bool {
	return !l.geo.Load().allowed(a)
}

// rejectConn 判断刚接入的连接能否在 TLS 握手之前直接断开。
// 对端是可信代理（CDN 回源节点）时它的地址不是访客地址，放行到请求阶段按真实地址判断；
// 可能收到明文 HTTP 的入口在 HTTP-01 验证进行期间同样放行到请求阶段：CA 的验证服务器可能来自任何国家，
// 验证请求要先于国家过滤应答（见 ServeHTTP）。
func (l *listenerRunner) rejectConn(a netip.Addr, tlsOnly bool) bool {
	if !l.countryDenied(a) {
		return false
	}
	if l.realIP.trustsPeer(a.Unmap()) {
		return false
	}
	if !tlsOnly && acmehttp.Pending() {
		return false
	}
	return true
}

// countryBlocked 登记一次被监听级国家过滤拒绝的连接或请求。扫描流量下数量很大，日志只记调试级别。
func (l *listenerRunner) countryBlocked(a netip.Addr, stage string) {
	now := time.Now().Unix()
	act := &l.acts.country
	act.total.Add(1)
	act.rate.add(now, 1, 0)
	act.recent.touch(a, now)
	l.log.Debugf("拒绝 %s 连接（监听级国家过滤，%s）", a, stage)
}

// geoListener 在连接建立时执行监听级国家过滤，包在 PROXY 协议解析之外、TLS 之内。
// 被拒绝的连接直接关闭后继续接受下一个，不会到达 TLS 握手与站点，入侵防护也看不到它们。
type geoListener struct {
	net.Listener
	l *listenerRunner
	// tlsOnly 表示这个入口只接受 TLS（不会收到 HTTP-01 验证请求）
	tlsOnly bool
}

// wrapGeo 为接入的监听加上监听级国家过滤。过滤设置可热更新，所以总是包装，未开启时每个连接只多一次原子读取。
func (l *listenerRunner) wrapGeo(ln net.Listener, tlsOnly bool) net.Listener {
	return &geoListener{Listener: ln, l: l, tlsOnly: tlsOnly}
}

func (g *geoListener) Accept() (net.Conn, error) {
	for {
		c, err := g.Listener.Accept()
		if err != nil {
			return nil, err
		}
		// 带 PROXY 头的连接要读到头才知道访客地址，在 accept 循环里读会被慢客户端卡住，
		// 交给请求阶段与握手失败上报按真实地址判断
		if _, ok := c.(*proxyproto.Conn); ok {
			return c, nil
		}
		if g.l.geo.Load() == nil {
			return c, nil
		}
		a := addrOf(c.RemoteAddr())
		if g.l.rejectConn(a, g.tlsOnly) {
			g.l.countryBlocked(a, "connect")
			_ = c.Close()
			continue
		}
		return c, nil
	}
}

// addrOf 取出网络地址中的 IP，取不到时返回无效地址。
func addrOf(addr net.Addr) netip.Addr {
	switch v := addr.(type) {
	case *net.TCPAddr:
		a, _ := netip.AddrFromSlice(v.IP)
		return a.Unmap()
	case nil:
		return netip.Addr{}
	}
	ap, err := netip.ParseAddrPort(addr.String())
	if err != nil {
		return netip.Addr{}
	}
	return ap.Addr().Unmap()
}

// serveCountryDenied 在请求阶段执行监听级国家过滤：拒绝时返回 403 并返回 true。
// 经可信代理与 PROXY 协议接入的连接、HTTP-01 验证期间放行的明文连接和 HTTP/3 在这里判断。
func (l *listenerRunner) serveCountryDenied(w http.ResponseWriter, r *http.Request) bool {
	if l.geo.Load() == nil {
		return false
	}
	a := clientAddr(r).Addr()
	if !l.countryDenied(a) {
		return false
	}
	l.countryBlocked(a, "request")
	http.Error(w, "403 Forbidden", http.StatusForbidden)
	return true
}

package webservice

import (
	"errors"
	"io"
	"net"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	proxyproto "github.com/pires/go-proxyproto"

	"github.com/wangwanjie/gately/internal/acmehttp"
	"github.com/wangwanjie/gately/internal/webprobe"
)

// fakeConn 是带指定对端地址的连接，记录是否被关闭。
type fakeConn struct {
	net.Conn
	remote net.Addr
	closed bool
}

func (c *fakeConn) RemoteAddr() net.Addr { return c.remote }
func (c *fakeConn) Close() error         { c.closed = true; return nil }

// fakeListener 依次返回预置的连接，用完后返回错误。
type fakeListener struct {
	conns []net.Conn
}

func (l *fakeListener) Accept() (net.Conn, error) {
	if len(l.conns) == 0 {
		return nil, errors.New("done")
	}
	c := l.conns[0]
	l.conns = l.conns[1:]
	return c, nil
}
func (l *fakeListener) Close() error   { return nil }
func (l *fakeListener) Addr() net.Addr { return &net.TCPAddr{} }

func tcpAddr(s string) net.Addr { return &net.TCPAddr{IP: net.ParseIP(s), Port: 5000} }

func geoRunner(t *testing.T, mode string, codes ...string) *listenerRunner {
	t.Helper()
	cfg := Listener{Port: 1, CountryMode: mode, Countries: codes}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	l := &listenerRunner{key: "web1", log: testLogs().Logger("t"), realIP: &realIPSource{}}
	l.acts.country.recent = newRecentIPs()
	l.geo.Store(newListenerGeo(cfg))
	return l
}

// TestGeoListenerAccept 验证连接阶段的国家过滤：名单外国家的连接被关闭并计数，名单内国家、内网与未开启时放行；
// 可信代理的连接放行到请求阶段；HTTP-01 验证进行期间可能收到明文的入口同样放行，只接受 TLS 的入口照常断开。
func TestGeoListenerAccept(t *testing.T) {
	testCountryDB(t)
	l := geoRunner(t, CountryAllow, "cn")
	au, cn, lan := &fakeConn{remote: tcpAddr("1.0.0.1")}, &fakeConn{remote: tcpAddr("114.114.114.114")}, &fakeConn{remote: tcpAddr("192.168.1.2")}
	ln := l.wrapGeo(&fakeListener{conns: []net.Conn{au, cn, lan}}, true)
	if c, err := ln.Accept(); err != nil || c != cn {
		t.Fatalf("第一个可接受的连接应为 CN: %v %v", c, err)
	}
	if !au.closed || l.acts.country.total.Load() != 1 {
		t.Fatalf("AU 的连接应被关闭并计数一次: closed=%v total=%d", au.closed, l.acts.country.total.Load())
	}
	if c, err := ln.Accept(); err != nil || c != lan {
		t.Fatalf("内网地址应放行: %v %v", c, err)
	}

	// 可信代理（CDN 回源）不在连接阶段断开
	l.realIP.set([]string{"1.0.0.0/24"}, []string{"X-Forwarded-For"}, "")
	proxied := &fakeConn{remote: tcpAddr("1.0.0.9")}
	if c, err := l.wrapGeo(&fakeListener{conns: []net.Conn{proxied}}, true).Accept(); err != nil || c != proxied {
		t.Fatalf("可信代理的连接应放行到请求阶段: %v %v", c, err)
	}
	l.realIP.set(nil, nil, "")

	// HTTP-01 验证进行期间：明文入口放行，只接受 TLS 的入口照常断开
	acmehttp.Put("geo-tok", "x")
	defer acmehttp.Delete("geo-tok")
	plain := &fakeConn{remote: tcpAddr("1.0.0.2")}
	if c, err := l.wrapGeo(&fakeListener{conns: []net.Conn{plain}}, false).Accept(); err != nil || c != plain {
		t.Fatalf("验证期间明文入口应放行: %v %v", c, err)
	}
	tlsc := &fakeConn{remote: tcpAddr("1.0.0.3")}
	if _, err := l.wrapGeo(&fakeListener{conns: []net.Conn{tlsc}}, true).Accept(); err == nil || !tlsc.closed {
		t.Fatalf("只接受 TLS 的入口在验证期间仍应断开: closed=%v", tlsc.closed)
	}

	// 未开启时全部放行
	l.geo.Store(nil)
	other := &fakeConn{remote: tcpAddr("1.0.0.4")}
	if c, _ := l.wrapGeo(&fakeListener{conns: []net.Conn{other}}, true).Accept(); c != other {
		t.Fatal("未开启时应放行")
	}
}

// TestListenerCountryEndToEnd 端到端：经 PROXY 协议接入的连接在请求阶段按真实地址判断，名单外国家返回 403、
// 不经过站点，也不交给入侵防护的路径探测；名单内国家正常访问；改设置热更新，不重启监听。
func TestListenerCountryEndToEnd(t *testing.T) {
	testCountryDB(t)
	var mu sync.Mutex
	var hits []webprobe.Hit
	webprobe.SetHandler(func(h webprobe.Hit) { mu.Lock(); hits = append(hits, h); mu.Unlock() })
	defer webprobe.SetHandler(nil)

	l := Listener{AcceptProxyProtocol: true, CountryMode: CountryAllow, Countries: []string{"CN"},
		Sites: []Site{{Enable: true, Domains: []string{"geo.test"}, Type: TypeText, Text: "ok"}}}
	addr, run := startRunner(t, l, nil, []string{"127.0.0.1"})
	sendVia := func(src, host string) string {
		c, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		_ = c.SetDeadline(time.Now().Add(5 * time.Second))
		h := proxyproto.HeaderProxyFromAddrs(2, &net.TCPAddr{IP: net.ParseIP(src), Port: 4321}, c.RemoteAddr())
		_, _ = h.WriteTo(c)
		_, _ = io.WriteString(c, "GET /.env HTTP/1.1\r\nHost: "+host+"\r\nConnection: close\r\n\r\n")
		b, _ := io.ReadAll(c)
		return string(b)
	}
	if out := sendVia("1.0.0.1", "unknown.test"); !strings.HasPrefix(out, "HTTP/1.1 403") {
		t.Fatalf("名单外国家应返回 403: %q", out)
	}
	if out := sendVia("114.114.114.114", "geo.test"); !strings.Contains(out, "ok") {
		t.Fatalf("名单内国家应正常访问: %q", out)
	}
	mu.Lock()
	for _, h := range hits {
		if h.Addr == netip.MustParseAddr("1.0.0.1") {
			t.Fatalf("被国家过滤拒绝的请求不应交给路径探测: %+v", h)
		}
	}
	mu.Unlock()
	if run.acts.country.total.Load() != 1 {
		t.Fatalf("应计数一次拒绝: %d", run.acts.country.total.Load())
	}

	// 热更新：改为拒绝 CN 后 CN 被拒、AU 放行
	l2 := l
	l2.Port, l2.ListenIP, l2.Network = run.cfg.Port, run.cfg.ListenIP, run.cfg.Network
	l2.CountryMode = CountryDeny
	if err := l2.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := run.reload(l2, nil); err != nil {
		t.Fatal(err)
	}
	if out := sendVia("114.114.114.114", "geo.test"); !strings.HasPrefix(out, "HTTP/1.1 403") {
		t.Fatalf("改为拒绝 CN 后应返回 403: %q", out)
	}
	if out := sendVia("1.0.0.1", "geo.test"); !strings.Contains(out, "ok") {
		t.Fatalf("改为拒绝 CN 后 AU 应放行: %q", out)
	}
}

// TestListenerCountrySkipsTLSReport 验证被监听级国家过滤拒绝的地址握手失败不再交给入侵防护。
func TestListenerCountrySkipsTLSReport(t *testing.T) {
	testCountryDB(t)
	rec := &tlsFailRecorder{}
	webprobe.SetTLSHandler(rec.add)
	defer webprobe.SetTLSHandler(nil)
	l := geoRunner(t, CountryDeny, "AU")
	l.reportTLSFail("1.0.0.1:4433", "EOF")
	l.reportTLSFail("114.114.114.114:4433", "EOF")
	if len(rec.got) != 1 || rec.got[0].Addr.String() != "114.114.114.114" {
		t.Fatalf("只应上报未被拒绝的地址: %+v", rec.got)
	}
}

// TestListenerCountryValidate 验证监听级国家过滤的校验与规范化。
func TestListenerCountryValidate(t *testing.T) {
	l := Listener{Port: 80, CountryMode: CountryAllow, Countries: []string{" cn", "CN", "us"}}
	if err := l.Validate(); err != nil || strings.Join(l.Countries, ",") != "CN,US" {
		t.Fatalf("应规范化为大写并去重: %v %v", l.Countries, err)
	}
	for name, l := range map[string]Listener{
		"缺代码":  {Port: 80, CountryMode: CountryDeny},
		"代码无效": {Port: 80, CountryMode: CountryAllow, Countries: []string{"CHN"}},
		"模式未知": {Port: 80, CountryMode: "block", Countries: []string{"CN"}},
	} {
		if err := l.Validate(); err == nil {
			t.Errorf("%s: 应报错", name)
		}
	}
	if newListenerGeo(Listener{CountryMode: CountryOff, Countries: []string{"CN"}}) != nil {
		t.Fatal("关闭时不应生成过滤")
	}
}

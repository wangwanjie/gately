package webservice

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/quic-go/quic-go/http3"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/hops"
	"github.com/wangwanjie/gately/internal/inproc"
)

// 发往本实例管理后台的请求附带签名的访问路径（监听与站点 key、访客连接的地址），访客伪造的同名请求头一律去掉
func TestAdminHopHeader(t *testing.T) {
	got := make(chan string, 4)
	echo := func() *httptest.Server {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got <- r.Header.Get(hops.Header)
		}))
		t.Cleanup(srv.Close)
		return srv
	}
	admin, other := echo(), echo()
	_, adminPort, _ := net.SplitHostPort(admin.Listener.Addr().String())
	withAdminListen(t, "127.0.0.1:"+adminPort)
	l := Listener{Key: "lk", Sites: []Site{
		{Enable: true, Key: "sa", Domains: []string{"admin.test"}, Targets: []string{admin.URL}},
		{Enable: true, Key: "so", Domains: []string{"other.test"}, Targets: []string{other.URL}},
	}}
	addr, _ := startRunner(t, l, nil, nil)
	forged := hops.Encode(hops.Hop{Module: "webservice", Rule: "evil"})

	get(t, noRedirect(), addr, "admin.test", "/api/session", hdr("Cookie", auth.CookieName+"=x", hops.Header, "forged"))
	h, ok := hops.Decode(<-got)
	if !ok || h.Rule != "lk" || h.Site != "sa" || h.Listen != hops.Normalize(addr) || h.Peer == "" {
		t.Fatalf("发往后台的请求应带本监听与站点的路径: %+v %v", h, ok)
	}
	// 没有后台 Cookie（不是管理员在访问）时不附带
	get(t, noRedirect(), addr, "admin.test", "/", hdr(hops.Header, forged))
	if v := <-got; v != "" {
		t.Fatalf("不带后台 Cookie 时不应附带路径，且应去掉访客自带的头: %q", v)
	}
	get(t, noRedirect(), addr, "other.test", "/", hdr("Cookie", auth.CookieName+"=x", hops.Header, forged))
	if v := <-got; v != "" {
		t.Fatalf("发往其他后端时不应附带路径: %q", v)
	}
}

// 本实例两层站点（外层站点 → 本机内层监听器 → 管理后台）：外层发往内层时也附带路径，内层把外层这一跳串在 Prev 中，
// 管理界面才能看到外层监听器；访客自己带来的（伪造的）路径头不会被串进去
func TestAdminHopHeaderChained(t *testing.T) {
	got := make(chan string, 4)
	admin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.Header.Get(hops.Header)
	}))
	t.Cleanup(admin.Close)
	_, adminPort, _ := net.SplitHostPort(admin.Listener.Addr().String())
	withAdminListen(t, "127.0.0.1:"+adminPort)

	inner, _ := startRunner(t, Listener{Key: "in", Sites: []Site{
		{Enable: true, Key: "si", Domains: []string{"admin.test"}, Targets: []string{admin.URL}},
	}}, nil, nil)
	outer, _ := startRunner(t, Listener{Key: "out", Sites: []Site{
		{Enable: true, Key: "so", Domains: []string{"admin.test"}, Targets: []string{"http://" + inner}},
	}}, nil, nil)

	forged := hops.Encode(hops.Hop{Module: "webservice", Rule: "evil"})
	// 访客经外层访问：外层收到的伪造头被丢弃，内层看到的是外层签发的头
	get(t, noRedirect(), outer, "admin.test", "/api/session", hdr("Cookie", auth.CookieName+"=x", hops.Header, "forged"))
	h, ok := hops.Decode(<-got)
	chain := h.Chain()
	if !ok || len(chain) != 2 || chain[0].Rule != "in" || chain[0].Site != "si" || chain[0].Listen != hops.Normalize(inner) ||
		chain[1].Rule != "out" || chain[1].Site != "so" || chain[1].Listen != hops.Normalize(outer) || chain[1].Peer == "" {
		t.Fatalf("内层应把外层这一跳串在 Prev 中: %+v %v", h, ok)
	}
	// 访客带着签名有效的请求头（模拟签名外泄）访问外层：它没有写明发给外层的端口（ToPort），外层不采信，
	// 去掉后重新签发，访客无法把任意跳塞进 Prev
	get(t, noRedirect(), outer, "admin.test", "/api/session", hdr("Cookie", auth.CookieName+"=x", hops.Header, forged))
	h, _ = hops.Decode(<-got)
	for _, x := range h.Chain() {
		if x.Rule == "evil" {
			t.Fatalf("访客带来的路径头不应被串入: %+v", h)
		}
	}
}

// 协议分流把连接经进程内通道交给本监听（targetWeb）再反代到管理后台：Web 一侧看到的对端是访客地址，
// 记录的 Peer 是进程内连接的标识，管理界面按它查到协议分流登记的那一跳，修改或停用该分流规则时才会提醒
func TestAdminHopHeaderInproc(t *testing.T) {
	got := make(chan string, 2)
	admin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.Header.Get(hops.Header)
	}))
	t.Cleanup(admin.Close)
	_, adminPort, _ := net.SplitHostPort(admin.Listener.Addr().String())
	withAdminListen(t, "127.0.0.1:"+adminPort)
	key := "hop-inproc-" + t.Name()
	startRunner(t, Listener{Key: key, Sites: []Site{
		{Enable: true, Key: "sa", Domains: []string{"admin.test"}, Targets: []string{admin.URL}},
	}}, nil, nil)

	// 模拟协议分流：接入连接是真实 TCP，转出连接是进程内连接，按 hops.Track 登记
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	visitorConn, err := net.Dial("tcp4", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer visitorConn.Close()
	in, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := inproc.Dial(context.Background(), key, in.RemoteAddr(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	defer hops.Track(in, out, hops.Hop{Module: "protoroute", Rule: "pr", Route: "web"})()

	req := "GET /api/session HTTP/1.1\r\nHost: admin.test\r\nCookie: " + auth.CookieName + "=x\r\nConnection: close\r\n\r\n"
	if _, err := out.Write([]byte(req)); err != nil {
		t.Fatal(err)
	}
	go func() {
		_, _ = io.Copy(io.Discard, out)
	}()
	var raw string
	select {
	case raw = <-got:
	case <-time.After(5 * time.Second):
		t.Fatal("后台没有收到请求")
	}
	h, ok := hops.Decode(raw)
	if !ok || h.Rule != key || !strings.HasPrefix(h.Peer, "inproc#") {
		t.Fatalf("Web 这一跳的 Peer 应是进程内连接标识: %+v %v", h, ok)
	}
	if h.Client != hops.Normalize(in.RemoteAddr().String()) {
		t.Fatalf("Web 识别的访客地址应是真实访客: %q", h.Client)
	}
	prev, ok := hops.Lookup(h.Peer)
	if !ok || prev.Module != "protoroute" || prev.Rule != "pr" || prev.Route != "web" || prev.Peer != hops.Normalize(in.RemoteAddr().String()) {
		t.Fatalf("应按标识追溯到协议分流这一跳: %+v %v", prev, ok)
	}
}

// HTTP/3 请求附带的路径与 TCP 一致：监听、站点、接入的本地地址与访客地址齐全；
// QUIC 连接上带来的路径头即使签名有效、端口相符也不采信
func TestAdminHopHeaderHTTP3(t *testing.T) {
	got := make(chan string, 4)
	admin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.Header.Get(hops.Header)
	}))
	t.Cleanup(admin.Close)
	_, adminPort, _ := net.SplitHostPort(admin.Listener.Addr().String())
	withAdminListen(t, "127.0.0.1:"+adminPort)
	addr, _ := startRunner(t, Listener{Key: "lk", TLS: true, HTTP3: true, Sites: []Site{
		{Enable: true, Key: "sa", Domains: []string{"secure.test"}, Targets: []string{admin.URL}},
	}}, fakeCerts{selfSigned(t, "secure.test")}, nil)
	_, port, _ := net.SplitHostPort(addr)
	toPort, _ := strconv.Atoi(port)

	tr := &http3.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: "secure.test"}}
	defer tr.Close()
	req, _ := http.NewRequest("GET", "https://"+addr+"/api/session", nil)
	req.Host = "secure.test"
	req.Header.Set("Cookie", auth.CookieName+"=x")
	req.Header.Set(hops.Header, hops.Encode(hops.Hop{Module: "webservice", Rule: "evil", ToPort: uint16(toPort)}))
	resp, err := (&http.Client{Transport: tr, Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	h, ok := hops.Decode(<-got)
	if !ok || h.Rule != "lk" || h.Site != "sa" || h.Listen != addr || !strings.HasPrefix(h.Peer, "127.0.0.1:") || h.Client != h.Peer {
		t.Fatalf("HTTP/3 请求应带本监听与站点的路径: %+v %v", h, ok)
	}
	if len(h.Prev) != 0 {
		t.Fatalf("QUIC 连接上带来的路径头不应被串入: %+v", h)
	}
}

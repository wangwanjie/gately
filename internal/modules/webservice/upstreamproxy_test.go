package webservice

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/outbound"
)

// startConnectProxy 启动一个 HTTP CONNECT 代理：把隧道目标统一改接到 realAddr（模拟只有代理能到达的后端），
// wantAuth 非空时要求 Proxy-Authorization 为 Basic 对应值。hits 统计成功建立的隧道数，targets 记录请求的隧道目标。
func startConnectProxy(t *testing.T, realAddr, wantAuth string, hits *atomic.Int32, targets chan<- string) string {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				br := bufio.NewReader(c)
				req, err := http.ReadRequest(br)
				if err != nil || req.Method != http.MethodConnect {
					return
				}
				if wantAuth != "" && req.Header.Get("Proxy-Authorization") != "Basic "+base64.StdEncoding.EncodeToString([]byte(wantAuth)) {
					_, _ = io.WriteString(c, "HTTP/1.1 407 Proxy Authentication Required\r\nContent-Length: 0\r\n\r\n")
					return
				}
				if targets != nil {
					select {
					case targets <- req.Host:
					default:
					}
				}
				up, err := net.Dial("tcp", realAddr)
				if err != nil {
					_, _ = io.WriteString(c, "HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\n\r\n")
					return
				}
				defer up.Close()
				_, _ = io.WriteString(c, "HTTP/1.1 200 Connection Established\r\n\r\n")
				if hits != nil {
					hits.Add(1)
				}
				done := make(chan struct{}, 2)
				go func() { _, _ = io.Copy(up, br); done <- struct{}{} }()
				go func() { _, _ = io.Copy(c, up); done <- struct{}{} }()
				<-done
			}()
		}
	}()
	return ln.Addr().String()
}

// startSocks5Proxy 启动一个无认证的 SOCKS5 代理，同样把目标改接到 realAddr，记录请求的目标（域名或 IP）。
func startSocks5Proxy(t *testing.T, realAddr string, hits *atomic.Int32, targets chan<- string) string {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				hdr := make([]byte, 2)
				if _, err := io.ReadFull(c, hdr); err != nil || hdr[0] != 5 {
					return
				}
				if _, err := io.ReadFull(c, make([]byte, int(hdr[1]))); err != nil {
					return
				}
				_, _ = c.Write([]byte{5, 0})
				req := make([]byte, 4)
				if _, err := io.ReadFull(c, req); err != nil || req[1] != 1 {
					return
				}
				var host string
				switch req[3] {
				case 1:
					ip := make([]byte, 4)
					_, _ = io.ReadFull(c, ip)
					host = net.IP(ip).String()
				case 3:
					l := make([]byte, 1)
					_, _ = io.ReadFull(c, l)
					name := make([]byte, int(l[0]))
					_, _ = io.ReadFull(c, name)
					host = string(name)
				default:
					return
				}
				port := make([]byte, 2)
				_, _ = io.ReadFull(c, port)
				if targets != nil {
					select {
					case targets <- fmt.Sprintf("%s:%d", host, int(port[0])<<8|int(port[1])):
					default:
					}
				}
				up, err := net.Dial("tcp", realAddr)
				if err != nil {
					_, _ = c.Write([]byte{5, 5, 0, 1, 0, 0, 0, 0, 0, 0})
					return
				}
				defer up.Close()
				_, _ = c.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
				if hits != nil {
					hits.Add(1)
				}
				done := make(chan struct{}, 2)
				go func() { _, _ = io.Copy(up, c); done <- struct{}{} }()
				go func() { _, _ = io.Copy(c, up); done <- struct{}{} }()
				<-done
			}()
		}
	}()
	return ln.Addr().String()
}

func proxyBackend(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			w.WriteHeader(200)
			return
		}
		_, _ = io.WriteString(w, "via-proxy host="+r.Host)
	}))
	t.Cleanup(srv.Close)
	return srv, strings.TrimPrefix(srv.URL, "http://")
}

// 后端地址只有代理能解析与到达：HTTP CONNECT 代理（含账号密码）转发成功，目标原样交给代理。
func TestUpstreamProxyHTTPConnect(t *testing.T) {
	_, real := proxyBackend(t)
	var hits atomic.Int32
	targets := make(chan string, 4)
	proxy := startConnectProxy(t, real, "u:p w", &hits, targets)
	l := Listener{Sites: []Site{
		{Enable: true, Domains: []string{"p.test"}, Targets: []string{"http://only-behind-proxy.invalid:8080"}, UpstreamProxy: "http://u:p%20w@" + proxy},
		{Enable: true, Domains: []string{"bad.test"}, Targets: []string{"http://only-behind-proxy.invalid:8080"}, UpstreamProxy: "http://u:wrong@" + proxy},
		{Enable: true, Domains: []string{"direct.test"}, Targets: []string{"http://only-behind-proxy.invalid:8080"}},
	}}
	addr, _ := startRunner(t, l, nil, nil)
	resp, body := get(t, http.DefaultClient, addr, "p.test", "/x", nil)
	if resp.StatusCode != 200 || !strings.HasPrefix(body, "via-proxy") {
		t.Fatalf("经代理应访问成功: %d %q", resp.StatusCode, body)
	}
	if hits.Load() != 1 {
		t.Fatalf("应建立 1 条隧道，实际 %d", hits.Load())
	}
	select {
	case got := <-targets:
		if got != "only-behind-proxy.invalid:8080" {
			t.Fatalf("交给代理的目标应是后端配置地址（由代理解析域名），实际 %q", got)
		}
	default:
		t.Fatal("代理没有收到隧道请求")
	}
	// 认证失败：代理返回 407，访客得到 502，且不能泄露代理密码
	resp, body = get(t, http.DefaultClient, addr, "bad.test", "/x", nil)
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("代理认证失败应返回 502，实际 %d", resp.StatusCode)
	}
	if strings.Contains(body, "wrong") {
		t.Fatalf("响应不应包含代理密码: %q", body)
	}
	// 未设置代理仍然直连，后端域名无法解析 → 502
	if resp, _ = get(t, http.DefaultClient, addr, "direct.test", "/x", nil); resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("未设置代理时应直连失败返回 502，实际 %d", resp.StatusCode)
	}
}

// SOCKS5 代理：域名交给代理解析。
func TestUpstreamProxySocks5(t *testing.T) {
	_, real := proxyBackend(t)
	var hits atomic.Int32
	targets := make(chan string, 4)
	proxy := startSocks5Proxy(t, real, &hits, targets)
	l := Listener{Sites: []Site{
		{Enable: true, Domains: []string{"s.test"}, Targets: []string{"http://only-behind-proxy.invalid:8080"}, UpstreamProxy: "socks5://" + proxy},
	}}
	addr, _ := startRunner(t, l, nil, nil)
	resp, body := get(t, http.DefaultClient, addr, "s.test", "/x", nil)
	if resp.StatusCode != 200 || !strings.HasPrefix(body, "via-proxy") {
		t.Fatalf("经 SOCKS5 应访问成功: %d %q", resp.StatusCode, body)
	}
	if got := <-targets; got != "only-behind-proxy.invalid:8080" {
		t.Fatalf("SOCKS5 目标应为域名，实际 %q", got)
	}
}

// 「限制出站访问内网」开关不影响反代后端：经代理连接内网后端、只有代理能解析的域名都照常工作。
func TestUpstreamProxyIgnoresOutboundRestriction(t *testing.T) {
	outbound.SetRestricted(true)
	defer outbound.SetRestricted(false)
	_, real := proxyBackend(t)
	var hits atomic.Int32
	proxy := startConnectProxy(t, real, "", &hits, make(chan string, 4))
	l := Listener{Sites: []Site{
		{Enable: true, Domains: []string{"p.test"}, Targets: []string{"http://only-behind-proxy.invalid:8080"}, UpstreamProxy: "http://" + proxy},
		{Enable: true, Domains: []string{"ip.test"}, Targets: []string{"http://127.0.0.1:9"}, UpstreamProxy: "http://" + proxy},
	}}
	addr, _ := startRunner(t, l, nil, nil)
	for _, h := range []string{"p.test", "ip.test"} {
		resp, body := get(t, http.DefaultClient, addr, h, "/x", nil)
		if resp.StatusCode != 200 || !strings.HasPrefix(body, "via-proxy") {
			t.Fatalf("%s 开启出站限制后经代理仍应访问成功: %d %q", h, resp.StatusCode, body)
		}
	}
}

// 分路径与健康检查沿用站点的后端代理。
func TestUpstreamProxyLocationAndHealth(t *testing.T) {
	_, real := proxyBackend(t)
	var hits atomic.Int32
	proxy := startConnectProxy(t, real, "", &hits, nil)
	l := Listener{Sites: []Site{{
		Enable: true, Domains: []string{"loc.test"}, Targets: []string{"http://main-behind.invalid:80"}, UpstreamProxy: "http://" + proxy,
		Locations: []Location{{Prefix: "/api", Targets: []string{"http://api-behind.invalid:80"}}},
		Health:    HealthCheck{Enable: true, Mode: "http", Path: "/healthz", Interval: 1, Timeout: 2, Fails: 1, Passes: 1},
	}}}
	addr, _ := startRunner(t, l, nil, nil)
	if resp, _ := get(t, http.DefaultClient, addr, "loc.test", "/api/v1", nil); resp.StatusCode != 200 {
		t.Fatalf("分路径后端应经代理: %d", resp.StatusCode)
	}
	deadline := time.Now().Add(5 * time.Second)
	for hits.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
	// 1 次分路径请求 + 至少 2 次健康检查（站点后端与分路径后端各一次）
	if hits.Load() < 3 {
		t.Fatalf("健康检查应经代理，隧道数仅 %d", hits.Load())
	}
	// 健康检查成功意味着后端没有被标记为故障：站点后端请求正常
	if resp, _ := get(t, http.DefaultClient, addr, "loc.test", "/", nil); resp.StatusCode != 200 {
		t.Fatalf("站点后端应经代理: %d", resp.StatusCode)
	}
}

// 保存时校验代理地址；direct 与留空等价；update 在更新代理为空时按直连处理。
func TestUpstreamProxyValidate(t *testing.T) {
	mk := func(p string) Site {
		return Site{Enable: true, Domains: []string{"v.test"}, Targets: []string{"http://127.0.0.1:1"}, UpstreamProxy: p}
	}
	for _, bad := range []string{"ftp://x:1", "127.0.0.1:7890", "http://", "http://h:99999", "http://h:1/path", "socks4://h:1"} {
		s := mk(bad)
		if err := s.validate(false); err == nil {
			t.Errorf("代理 %q 应被拒绝", bad)
		}
	}
	for _, ok := range []string{"", "update", "http://127.0.0.1:7890", "https://u:p@h:443", "socks5://h:1080", "socks5h://u:p@h:1080"} {
		s := mk(ok)
		if err := s.validate(false); err != nil {
			t.Errorf("代理 %q 应通过: %v", ok, err)
		}
	}
	s := mk(" DIRECT ")
	if err := s.validate(false); err != nil || s.UpstreamProxy != "" {
		t.Errorf("direct 应存为空: %v %q", err, s.UpstreamProxy)
	}
	s = mk(" UPDATE ")
	if err := s.validate(false); err != nil || s.UpstreamProxy != "update" {
		t.Errorf("update 应规范化: %v %q", err, s.UpstreamProxy)
	}
}

// 连接池按代理设置区分：两个站点后端地址相同、代理不同，不能共用连接池串用连接。
func TestUpstreamProxyTransportKey(t *testing.T) {
	a := Site{Targets: []string{"http://x:80"}, UpstreamProxy: "http://p1:1"}
	b := a
	b.UpstreamProxy = "http://p2:1"
	u, _ := url.Parse("http://x:80")
	up := &upstream{url: u}
	if newTransportKey(a, up) == newTransportKey(b, up) {
		t.Fatal("代理不同的站点不应共用连接池")
	}
}

// 视图中代理地址的密码显示为掩码，原配置不受影响；没有密码的地址原样返回。
func TestUpstreamProxyPasswordMasked(t *testing.T) {
	l := Listener{
		Sites:   []Site{{Key: "a", UpstreamProxy: "socks5://u:s3cret@127.0.0.1:1080"}, {Key: "b", UpstreamProxy: "http://127.0.0.1:7890"}, {Key: "c"}},
		Default: Site{UpstreamProxy: "http://d:dpw@h:1"},
	}
	v := maskListenerUsers(l)
	if got := v.Sites[0].UpstreamProxy; got != "socks5://u:********@127.0.0.1:1080" {
		t.Fatalf("密码应显示为掩码: %q", got)
	}
	if v.Sites[1].UpstreamProxy != "http://127.0.0.1:7890" || v.Sites[2].UpstreamProxy != "" {
		t.Fatalf("无密码的地址应原样返回: %q %q", v.Sites[1].UpstreamProxy, v.Sites[2].UpstreamProxy)
	}
	if strings.Contains(v.Default.UpstreamProxy, "dpw") {
		t.Fatalf("默认站点的代理密码也应掩码: %q", v.Default.UpstreamProxy)
	}
	if l.Sites[0].UpstreamProxy != "socks5://u:s3cret@127.0.0.1:1080" {
		t.Fatal("不应修改原配置")
	}
}

// 提交仍为掩码的代理地址沿用已保存的密码：同站点同账号（可改主机）、复制出的新站点按 协议+账号+主机 查找；
// 找不到原密码或有歧义时报错，不会把掩码当作真实密码保存。
func TestUpstreamProxyPasswordRestored(t *testing.T) {
	m := &Module{cfg: fileConfig{Listeners: []Listener{{Key: "l1", Sites: []Site{
		{Key: "a", UpstreamProxy: "socks5://u:s3cret@127.0.0.1:1080"},
		{Key: "x1", UpstreamProxy: "http://amb:one@h:1"},
		{Key: "x2", UpstreamProxy: "http://amb:two@h:1"},
	}}}}}
	old := &m.cfg.Listeners[0]

	// 原样提交视图：保存后密码不变
	cur := Listener{Key: "l1", Sites: []Site{{Key: "a", UpstreamProxy: "socks5://u:********@127.0.0.1:1080"}}}
	if err := m.restoreListenerProxies(old, &cur); err != nil || cur.Sites[0].UpstreamProxy != "socks5://u:s3cret@127.0.0.1:1080" {
		t.Fatalf("应沿用原密码: %v %q", err, cur.Sites[0].UpstreamProxy)
	}
	// 同账号改主机与协议：仍沿用密码
	cur = Listener{Key: "l1", Sites: []Site{{Key: "a", UpstreamProxy: "http://u:********@10.0.0.1:8080"}}}
	if err := m.restoreListenerProxies(old, &cur); err != nil || cur.Sites[0].UpstreamProxy != "http://u:s3cret@10.0.0.1:8080" {
		t.Fatalf("改主机应沿用密码: %v %q", err, cur.Sites[0].UpstreamProxy)
	}
	// 改了账号：不能把别人的密码带过去
	cur = Listener{Key: "l1", Sites: []Site{{Key: "a", UpstreamProxy: "socks5://other:********@127.0.0.1:1080"}}}
	if err := m.restoreListenerProxies(old, &cur); err == nil {
		t.Fatalf("改了账号后掩码密码应报错: %q", cur.Sites[0].UpstreamProxy)
	}
	// 复制出的新站点（无 key）：按 协议+账号+主机 找到唯一密码
	cur = Listener{Key: "l2", Sites: []Site{{UpstreamProxy: "socks5://u:********@127.0.0.1:1080"}}}
	if err := m.restoreListenerProxies(nil, &cur); err != nil || cur.Sites[0].UpstreamProxy != "socks5://u:s3cret@127.0.0.1:1080" {
		t.Fatalf("复制的站点应查找到原密码: %v %q", err, cur.Sites[0].UpstreamProxy)
	}
	// 同账号有两个不同密码：有歧义，报错
	cur = Listener{Key: "l2", Sites: []Site{{UpstreamProxy: "http://amb:********@h:1"}}}
	if err := m.restoreListenerProxies(nil, &cur); err == nil {
		t.Fatal("密码有歧义时应报错")
	}
	// 完全找不到：报错
	cur = Listener{Key: "l2", Sites: []Site{{UpstreamProxy: "http://nobody:********@h:2"}}}
	if err := m.restoreListenerProxies(nil, &cur); err == nil {
		t.Fatal("找不到原密码时应报错")
	}
	// 明文新密码与无密码地址不受影响
	cur = Listener{Key: "l1", Sites: []Site{{Key: "a", UpstreamProxy: "socks5://u:new@127.0.0.1:1080"}, {UpstreamProxy: "http://127.0.0.1:7890"}}}
	if err := m.restoreListenerProxies(old, &cur); err != nil || cur.Sites[0].UpstreamProxy != "socks5://u:new@127.0.0.1:1080" || cur.Sites[1].UpstreamProxy != "http://127.0.0.1:7890" {
		t.Fatalf("新密码与无密码地址应原样保留: %v %q %q", err, cur.Sites[0].UpstreamProxy, cur.Sites[1].UpstreamProxy)
	}
	// 特殊字符密码：掩码再还原后仍可被解析
	m.cfg.Listeners[0].Sites[0].UpstreamProxy = "http://u:p%40ss%3Aw@h:1"
	masked := maskUpstreamProxy(m.cfg.Listeners[0].Sites[0].UpstreamProxy)
	cur = Listener{Key: "l1", Sites: []Site{{Key: "a", UpstreamProxy: masked}}}
	if err := m.restoreListenerProxies(old, &cur); err != nil || cur.Sites[0].UpstreamProxy != "http://u:p%40ss%3Aw@h:1" {
		t.Fatalf("含特殊字符的密码应原样还原: %v %q", err, cur.Sites[0].UpstreamProxy)
	}
}

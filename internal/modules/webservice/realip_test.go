package webservice

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	proxyproto "github.com/pires/go-proxyproto"
)

func TestNormalizeRealIP(t *testing.T) {
	for _, bad := range [][]string{{"0.0.0.0/0"}, {"::/0"}, {"198.51.100.0/24", "0.0.0.0/0"}, {"not-an-ip"}} {
		if _, _, err := normalizeRealIP(bad, nil); err == nil {
			t.Fatalf("%v 应被拒绝", bad)
		}
	}
	if _, _, err := normalizeRealIP([]string{"198.51.100.0/24"}, []string{"Bad Header"}); err == nil {
		t.Fatal("非法头名应被拒绝")
	}
	from, headers, err := normalizeRealIP([]string{" 198.51.100.0/24 ", ""}, nil)
	if err != nil || len(from) != 1 || len(headers) != 1 || headers[0] != "X-Forwarded-For" {
		t.Fatalf("未指定头名时应默认 X-Forwarded-For: %v %v %v", from, headers, err)
	}
	_, headers, _ = normalizeRealIP([]string{"198.51.100.1"}, []string{"cf-connecting-ip", "CF-Connecting-IP", "x-real-ip"})
	if strings.Join(headers, ",") != "cf-connecting-ip,x-real-ip" {
		t.Fatalf("头名应不区分大小写去重: %v", headers)
	}
	from, headers, _ = normalizeRealIP(nil, []string{"X-Real-IP"})
	if from != nil || headers != nil {
		t.Fatal("未配置可信代理时应清空头名")
	}
}

func TestRealIPResolve(t *testing.T) {
	p := &realIPPolicy{from: []netip.Prefix{netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("10.0.0.0/8")},
		headers: []string{"Cf-Connecting-Ip", "X-Forwarded-For"}}
	for _, tc := range []struct {
		name string
		hdr  map[string][]string
		want string
	}{
		{"CF 头优先", map[string][]string{"Cf-Connecting-Ip": {"203.0.113.9"}, "X-Forwarded-For": {"203.0.113.1"}}, "203.0.113.9"},
		{"没有 CF 头时读 XFF", map[string][]string{"X-Forwarded-For": {"203.0.113.1"}}, "203.0.113.1"},
		{"XFF 左侧伪造被忽略", map[string][]string{"X-Forwarded-For": {"1.1.1.1, 203.0.113.9"}}, "203.0.113.9"},
		{"XFF 跳过可信的多级代理", map[string][]string{"X-Forwarded-For": {"1.1.1.1, 203.0.113.9, 10.1.2.3", "198.51.100.7"}}, "203.0.113.9"},
		{"全是可信代理时取最左", map[string][]string{"X-Forwarded-For": {"10.0.0.5, 198.51.100.7"}}, "10.0.0.5"},
		{"带端口与 IPv6", map[string][]string{"X-Forwarded-For": {"[2001:db8::1]:443"}}, "2001:db8::1"},
		{"CF 头无效时改看 XFF", map[string][]string{"Cf-Connecting-Ip": {"garbage"}, "X-Forwarded-For": {"203.0.113.1"}}, "203.0.113.1"},
		{"XFF 右侧无法解析时不采信", map[string][]string{"X-Forwarded-For": {"203.0.113.1, garbage"}}, ""},
		{"没有头", nil, ""},
	} {
		h := http.Header{}
		for k, vs := range tc.hdr {
			for _, v := range vs {
				h.Add(k, v)
			}
		}
		a, ok := p.resolve(h)
		got := ""
		if ok {
			got = a.String()
		}
		if got != tc.want {
			t.Fatalf("%s: 得到 %q，应为 %q", tc.name, got, tc.want)
		}
	}
}

// echoBackend 返回后端收到的 X-Real-Ip，即 Gately 认定的客户端地址。
func echoBackend(t *testing.T) string {
	t.Helper()
	b := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Header.Get("X-Real-Ip")+"|"+r.Header.Get("X-Forwarded-For"))
	}))
	t.Cleanup(b.Close)
	return b.URL
}

// sendRaw 直接（不带 PROXY 头）发送请求，读回响应正文。
func sendRaw(t *testing.T, addr string, req *http.Request) (int, string) {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	req.Header.Set("Connection", "close")
	if err := req.Write(c); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(c), req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// sendViaProxyBody 与 sendViaProxy 相同，额外读回响应正文。
func sendViaProxyBody(t *testing.T, addr, src string, req *http.Request) (int, string) {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	writeProxyHeader(t, c, src)
	req.Header.Set("Connection", "close")
	if err := req.Write(c); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(c), req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// 端到端：只在原始对端（PROXY 处理后的地址）是可信代理时采信真实 IP 头，改写后的地址同时用于转发给后端与 IP 名单。
func TestRealIPEndToEnd(t *testing.T) {
	backend := echoBackend(t)
	sites := []Site{
		{Enable: true, Key: "p", Domains: []string{"app.test"}, Type: TypeProxy, Targets: []string{backend}, ForwardedHeaders: true},
		{Enable: true, Key: "b", Domains: []string{"deny.test"}, Type: TypeText, Text: "ok", IPMode: IPModeBlacklist, IPList: []string{"203.0.113.66"}},
	}
	// 127.0.0.1 作为可信 PROXY 来源（模拟协议分流经回环转来），可信代理只有 CDN 段 198.51.100.0/24
	addr, r := startRunner(t, Listener{AcceptProxyProtocol: true, Sites: sites}, nil, []string{"127.0.0.1"})
	r.realIP = &realIPSource{}
	r.realIP.set([]string{"198.51.100.0/24"}, []string{"Cf-Connecting-Ip", "X-Forwarded-For"}, "")

	req := func(host string, hdr map[string]string) *http.Request {
		q, _ := http.NewRequest("GET", "http://"+host+"/", nil)
		for k, v := range hdr {
			q.Header.Set(k, v)
		}
		return q
	}
	ipOf := func(body string) string { return strings.SplitN(body, "|", 2)[0] }

	// 1. 经 CDN 访问：取 CF-Connecting-IP，后端收到的 X-Forwarded-For 也只有访客地址
	if _, body := sendViaProxyBody(t, addr, "198.51.100.7", req("app.test", map[string]string{"CF-Connecting-IP": "203.0.113.9"})); body != "203.0.113.9|203.0.113.9" {
		t.Fatalf("经可信代理应得到访客地址: %q", body)
	}
	// 2. 直接访问（PROXY 头中是访客自己的地址）：伪造的 CF-Connecting-IP 被忽略
	if _, body := sendViaProxyBody(t, addr, "203.0.113.5", req("app.test", map[string]string{"CF-Connecting-IP": "1.2.3.4"})); ipOf(body) != "203.0.113.5" {
		t.Fatalf("直接访问时伪造的头不应被采信: %q", body)
	}
	// 3. 回环陷阱：TCP 对端是回环，但没有 PROXY 头时原始对端就是 127.0.0.1，不在可信代理中，头不被采信
	if _, body := sendRaw(t, addr, req("app.test", map[string]string{"CF-Connecting-IP": "1.2.3.4"})); ipOf(body) != "127.0.0.1" {
		t.Fatalf("回环直连不应采信请求头: %q", body)
	}
	// 4. 经 CDN 时 XFF 左侧伪造，取右侧由 CDN 追加的值
	if _, body := sendViaProxyBody(t, addr, "198.51.100.7", req("app.test", map[string]string{"X-Forwarded-For": "1.2.3.4, 203.0.113.9"})); ipOf(body) != "203.0.113.9" {
		t.Fatalf("应取 XFF 右侧的访客地址: %q", body)
	}
	// IP 黑名单按真实地址生效：经 CDN 来的被封访客被拒，同一 CDN 的其他访客正常
	if code, _ := sendViaProxyBody(t, addr, "198.51.100.7", req("deny.test", map[string]string{"CF-Connecting-IP": "203.0.113.66"})); code != http.StatusForbidden {
		t.Fatalf("黑名单应按真实地址拦截: %d", code)
	}
	if code, _ := sendViaProxyBody(t, addr, "198.51.100.7", req("deny.test", map[string]string{"CF-Connecting-IP": "203.0.113.67"})); code != http.StatusOK {
		t.Fatalf("其他访客应放行: %d", code)
	}
	// 未启用时保持原行为
	r.realIP.set(nil, nil, "")
	if _, body := sendViaProxyBody(t, addr, "198.51.100.7", req("app.test", map[string]string{"CF-Connecting-IP": "203.0.113.9"})); ipOf(body) != "198.51.100.7" {
		t.Fatalf("未启用时应使用对端地址: %q", body)
	}
}

// 可信代理以明文转发并标明 X-Forwarded-Proto: https 时按 HTTPS 处理，即使客户端地址已改写为公网访客。
func TestRealIPForwardedProto(t *testing.T) {
	src := &realIPSource{}
	src.set([]string{"198.51.100.0/24"}, []string{"X-Forwarded-For"}, "")
	r := httptest.NewRequest("GET", "http://app.test/", nil)
	r.RemoteAddr = "198.51.100.7:1234"
	r.Header.Set("X-Forwarded-For", "203.0.113.9")
	r.Header.Set("X-Forwarded-Proto", "https")
	r = src.apply(r)
	if r.RemoteAddr != "203.0.113.9:0" || !requestIsHTTPS(r) {
		t.Fatalf("可信代理的 X-Forwarded-Proto 应被采信: %s %v", r.RemoteAddr, requestIsHTTPS(r))
	}
}

// writeProxyHeader 写入声明访客地址为 src 的 PROXY v2 头。
func writeProxyHeader(t *testing.T, c net.Conn, src string) {
	t.Helper()
	h := proxyproto.HeaderProxyFromAddrs(2, &net.TCPAddr{IP: net.ParseIP(src), Port: 4321}, c.RemoteAddr())
	if _, err := h.WriteTo(c); err != nil {
		t.Fatal(err)
	}
}

// 多层反向代理：只有可信代理转来的 X-Forwarded-Host 才传给后端，其余情况仍是本层的 Host。
func TestTrustedForwardedHost(t *testing.T) {
	src := &realIPSource{}
	src.set([]string{"198.51.100.0/24"}, []string{"X-Forwarded-For"}, "")
	build := func(remote, xfh string) *http.Request {
		r := httptest.NewRequest("GET", "http://a.com/", nil)
		r.RemoteAddr = remote
		if xfh != "" {
			r.Header.Set("X-Forwarded-Host", xfh)
		}
		return src.apply(r)
	}
	for _, tc := range []struct {
		name, remote, xfh, want string
	}{
		{"可信代理带域名", "198.51.100.7:1", "b.com", "b.com"},
		{"带端口", "198.51.100.7:1", "b.com:8443", "b.com:8443"},
		{"多项取最右", "198.51.100.7:1", "evil.com, b.com", "b.com"},
		{"不可信来源伪造", "203.0.113.5:1", "b.com", ""},
		{"可信代理未带头", "198.51.100.7:1", "", ""},
		{"含路径的值无效", "198.51.100.7:1", "b.com/x", ""},
		{"含空白的值无效", "198.51.100.7:1", "b com", ""},
		{"含用户信息的值无效", "198.51.100.7:1", "u@b.com", ""},
	} {
		if got := trustedForwardedHost(build(tc.remote, tc.xfh)); got != tc.want {
			t.Fatalf("%s: 得到 %q，期望 %q", tc.name, got, tc.want)
		}
	}
	// 未启用可信代理时一律不采信
	src.set(nil, nil, "")
	if got := trustedForwardedHost(build("198.51.100.7:1", "b.com")); got != "" {
		t.Fatalf("未启用可信代理不应采信: %q", got)
	}
}

// 端到端：后端收到的 X-Forwarded-Host 对可信代理是访客最初访问的域名，对其他访客仍是本层的 Host。
func TestForwardedHostEndToEnd(t *testing.T) {
	b := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Header.Get("X-Forwarded-Host")+"|"+r.Host)
	}))
	t.Cleanup(b.Close)
	site := Site{Enable: true, Key: "p", Domains: []string{"a.com"}, Type: TypeProxy, Targets: []string{b.URL}, ForwardedHeaders: true}
	addr, r := startRunner(t, Listener{AcceptProxyProtocol: true, Sites: []Site{site}}, nil, []string{"127.0.0.1"})
	r.realIP = &realIPSource{}
	r.realIP.set([]string{"198.51.100.0/24"}, []string{"X-Forwarded-For"}, "")
	req := func(xfh string) *http.Request {
		q, _ := http.NewRequest("GET", "http://a.com/", nil)
		q.Header.Set("X-Forwarded-For", "203.0.113.9")
		if xfh != "" {
			q.Header.Set("X-Forwarded-Host", xfh)
		}
		return q
	}
	if _, body := sendViaProxyBody(t, addr, "198.51.100.7", req("b.com")); !strings.HasPrefix(body, "b.com|") {
		t.Fatalf("可信代理的 X-Forwarded-Host 应传给后端: %q", body)
	}
	if _, body := sendViaProxyBody(t, addr, "203.0.113.5", req("b.com")); !strings.HasPrefix(body, "a.com|") {
		t.Fatalf("不可信来源的 X-Forwarded-Host 不应采信: %q", body)
	}
	if _, body := sendViaProxyBody(t, addr, "198.51.100.7", req("")); !strings.HasPrefix(body, "a.com|") {
		t.Fatalf("可信代理未带头时应是本层 Host: %q", body)
	}
}

// 采信可信代理的 X-Forwarded-Host 时，X-Forwarded-Port 取访客最初访问的端口，与域名对应同一个地址。
func TestTrustedForwardedPort(t *testing.T) {
	src := &realIPSource{}
	src.set([]string{"198.51.100.0/24"}, []string{"X-Forwarded-For"}, "")
	build := func(remote, xfh string, xfp []string, proto string) *http.Request {
		r := httptest.NewRequest("GET", "http://b.com:8080/", nil)
		r.RemoteAddr = remote
		if xfh != "" {
			r.Header.Set("X-Forwarded-Host", xfh)
		}
		for _, v := range xfp {
			r.Header.Add("X-Forwarded-Port", v)
		}
		if proto != "" {
			r.Header.Set("X-Forwarded-Proto", proto)
		}
		return src.apply(r)
	}
	for _, tc := range []struct {
		name, remote, xfh string
		xfp               []string
		proto, want       string
	}{
		{"域名带端口优先", "198.51.100.7:1", "a.com:4433", []string{"9999"}, "https", "4433"},
		{"IPv6 地址带端口", "198.51.100.7:1", "[2001:db8::1]:8443", nil, "", "8443"},
		{"域名无端口用上层端口头", "198.51.100.7:1", "a.com", []string{"8443"}, "https", "8443"},
		{"上层端口头多项取最右", "198.51.100.7:1", "a.com", []string{"1111, 8443"}, "", "8443"},
		{"上层端口头多行取最右", "198.51.100.7:1", "a.com", []string{"8443", "80"}, "", "80"},
		{"无端口信息按 https 默认", "198.51.100.7:1", "a.com", nil, "https", "443"},
		{"无端口信息按 http 默认", "198.51.100.7:1", "a.com", nil, "", "80"},
		{"上层端口头无效按默认", "198.51.100.7:1", "a.com", []string{"0"}, "https", "443"},
		{"上层端口头超范围按默认", "198.51.100.7:1", "a.com", []string{"70000"}, "", "80"},
		{"上层端口头非数字按默认", "198.51.100.7:1", "a.com", []string{"+443"}, "https", "443"},
		{"不可信来源不改端口", "203.0.113.5:1", "a.com:4433", []string{"4433"}, "https", ""},
		{"可信代理未带域名不改端口", "198.51.100.7:1", "", []string{"4433"}, "https", ""},
	} {
		r := build(tc.remote, tc.xfh, tc.xfp, tc.proto)
		if got := trustedForwardedPort(r, trustedForwardedHost(r)); got != tc.want {
			t.Fatalf("%s: 得到 %q，期望 %q", tc.name, got, tc.want)
		}
	}
}

// 两层反向代理端到端：外层 a.com 勾选「Host 使用后端地址」转给内层 b.com，内层信任外层，
// 应用收到的 X-Forwarded-Host 与 X-Forwarded-Port 都是访客访问外层的地址；内层不信任外层时都是内层自己的。
func TestForwardedHostPortTwoLayers(t *testing.T) {
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Header.Get("X-Forwarded-Host")+"|"+r.Header.Get("X-Forwarded-Port")+"|"+r.Header.Get("X-Forwarded-Proto"))
	}))
	t.Cleanup(app.Close)
	// 内层站点的域名用 127.0.0.1，外层「Host 使用后端地址」时以它作为 Host 访问内层，无需解析域名
	inner := Site{Enable: true, Key: "in", Domains: []string{"127.0.0.1"}, Type: TypeProxy, Targets: []string{app.URL}, ForwardedHeaders: true}
	iaddr, ir := startRunner(t, Listener{Sites: []Site{inner}}, nil, nil)
	_, iport, _ := net.SplitHostPort(iaddr)
	ir.realIP = &realIPSource{}
	outer := Site{Enable: true, Key: "out", Domains: []string{"a.com"}, Type: TypeProxy, Targets: []string{"http://" + iaddr}, ForwardedHeaders: true, UseTargetHost: true}
	oaddr, _ := startRunner(t, Listener{Sites: []Site{outer}}, nil, nil)
	_, oport, _ := net.SplitHostPort(oaddr)
	get := func(host string) string {
		t.Helper()
		c, err := net.Dial("tcp", oaddr)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		q, _ := http.NewRequest("GET", "http://"+host+"/", nil)
		q.Header.Set("Connection", "close")
		if err := q.Write(c); err != nil {
			t.Fatal(err)
		}
		resp, err := http.ReadResponse(bufio.NewReader(c), q)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return string(b)
	}
	ir.realIP.set([]string{"127.0.0.1"}, []string{"X-Forwarded-For"}, "")
	if got, want := get("a.com:"+oport), "a.com:"+oport+"|"+oport+"|http"; got != want {
		t.Fatalf("内层信任外层：得到 %q，期望 %q", got, want)
	}
	// 访客访问的地址不带端口（如经 443/80 的上层）时，端口取上层写入的 X-Forwarded-Port，即外层监听端口
	if got, want := get("a.com"), "a.com|"+oport+"|http"; got != want {
		t.Fatalf("访客地址不带端口：得到 %q，期望 %q", got, want)
	}
	ir.realIP.set([]string{"198.51.100.0/24"}, []string{"X-Forwarded-For"}, "")
	if got, want := get("a.com:"+oport), iaddr+"|"+iport+"|http"; got != want {
		t.Fatalf("内层不信任外层：得到 %q，期望 %q", got, want)
	}
}

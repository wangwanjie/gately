package protoroute

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGlobMatch(t *testing.T) {
	cases := []struct {
		pat, s string
		want   bool
	}{
		{"curl/8.0", "curl/8.0", true},
		{"curl/8.0", "curl/8.1", false},
		{"*", "", true},
		{"*", "anything", true},
		{"*curl*", "mozilla curl/8", true},
		{"*curl*", "wget", false},
		{"curl/*", "curl/8.0", true},
		{"curl/*", "xcurl/8.0", false},
		{"*/8.0", "curl/8.0", true},
		{"*/8.0", "curl/8.01", false},
		{"a*b*c", "aXXbYYc", true},
		{"a*b*c", "aXXbYY", false},
		{"a*b*c", "abc", true},
		{"**", "x", true},
		{"", "", true},
		{"", "x", false},
		{"a*", "", false},
	}
	for _, c := range cases {
		if got := globMatch(c.pat, c.s); got != c.want {
			t.Errorf("globMatch(%q,%q)=%v，期望 %v", c.pat, c.s, got, c.want)
		}
	}
}

// 最坏情况（多个 * 与几乎匹配的长值）耗时有界
func TestGlobMatchBounded(t *testing.T) {
	pat := strings.Repeat("a*", 4) + "b"
	val := strings.Repeat("a", maxHeaderValueKept)
	start := time.Now()
	for i := 0; i < 2000; i++ {
		if globMatch(pat, val) {
			t.Fatal("不应匹配")
		}
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("匹配耗时过长: %v", d)
	}
}

func BenchmarkGlobMatchWorst(b *testing.B) {
	pat := strings.Repeat("a*", 4) + "b"
	val := strings.Repeat("a", maxHeaderValueKept)
	for i := 0; i < b.N; i++ {
		globMatch(pat, val)
	}
}

func headersRule(routes ...Route) Rule {
	for i := range routes {
		if routes[i].Protocol == "" {
			routes[i].Protocol = "http"
		}
		if len(routes[i].TargetAddresses) == 0 {
			routes[i].TargetAddresses = []string{"127.0.0.1"}
		}
	}
	return Rule{Protocols: []string{"tcp"}, ListenPorts: "80", TargetAddresses: []string{"127.0.0.9"}, Routes: routes}
}

func TestHeaderRouteMatch(t *testing.T) {
	rule := headersRule(
		Route{Name: "curl", Headers: []HeaderMatch{{Name: "user-agent", Value: "curl/*"}}},
		Route{Name: "mobile-a", Domains: []string{"a.example.com"}, Headers: []HeaderMatch{{Name: "User-Agent", Value: "*Mobile*"}}},
		Route{Name: "a-all", Domains: []string{"a.example.com"}},
		Route{Name: "bot-v2", Headers: []HeaderMatch{{Name: "User-Agent", Value: "*bot*"}, {Name: "X-Token", Value: "*"}}},
		Route{Name: "off", Disabled: true, Headers: []HeaderMatch{{Name: "User-Agent", Value: "wget*"}}},
	)
	if err := rule.Validate(); err != nil {
		t.Fatal(err)
	}
	rt := newRouter(rule)
	if _, ok := rt.wantHeaders["user-agent"]; !ok {
		t.Fatalf("wantHeaders=%v", rt.wantHeaders)
	}
	h := func(kv ...string) map[string][]string {
		m := map[string][]string{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = append(m[kv[i]], kv[i+1])
		}
		return m
	}
	cases := []struct {
		name string
		host string
		hdrs map[string][]string
		want string
	}{
		{"精确域名下的头条件", "a.example.com", h("user-agent", "Mozilla Mobile Safari"), "mobile-a"},
		{"精确域名下头不符落到同域名通用路由", "a.example.com", h("user-agent", "curl/8.0"), "a-all"},
		{"其他域名按 curl 头条件", "b.example.com", h("user-agent", "CURL/8.4.0"), "curl"},
		{"头条件不区分大小写", "", h("user-agent", "Curl/7"), "curl"},
		{"多个条件必须全部满足", "", h("user-agent", "Googlebot"), ""},
		{"多个条件全部满足", "", h("user-agent", "my-bot/1", "x-token", "t"), "bot-v2"},
		{"同名头出现多次任一匹配", "", h("user-agent", "x", "user-agent", "curl/8"), "curl"},
		{"没有请求头走默认目标", "", nil, ""},
		{"停用的路由不参与匹配", "", h("user-agent", "wget/1.2"), ""},
		{"curl 路由先于 bot 路由（按顺序）", "", h("user-agent", "curl/8 bot", "x-token", "1"), "curl"},
	}
	for _, c := range cases {
		got := rt.match(sniffResult{Proto: ProtoHTTP, Host: c.host, Headers: c.hdrs})
		name := ""
		if got != rt.fallback && got != nil {
			name = got.name
		}
		if name != c.want {
			t.Errorf("%s: 命中 %q，期望 %q", c.name, name, c.want)
		}
	}
	// TLS 连接不受 HTTP 请求头路由影响
	if rt.match(sniffResult{Proto: ProtoTLS, Headers: h("user-agent", "curl/8")}) != rt.fallback {
		t.Error("TLS 连接不应命中 HTTP 头路由")
	}
}

func TestHeaderRouteValidate(t *testing.T) {
	ok := Route{Name: "r", Headers: []HeaderMatch{{Name: " user-agent ", Value: " *curl* "}, {Name: "USER-AGENT", Value: "*CURL*"}, {Name: "", Value: ""}}}
	rule := headersRule(ok)
	if err := rule.Validate(); err != nil {
		t.Fatal(err)
	}
	got := rule.Routes[0].Headers
	if len(got) != 1 || got[0].Name != "User-Agent" || got[0].Value != "*curl*" {
		t.Fatalf("规范化结果 %+v", got)
	}

	bad := map[string]Route{
		"TLS 不能填请求头":  {Protocol: "tls", Headers: []HeaderMatch{{Name: "A", Value: "b"}}},
		"SSH 不能填请求头":  {Protocol: "ssh", Headers: []HeaderMatch{{Name: "A", Value: "b"}}},
		"Host 不能作为条件": {Headers: []HeaderMatch{{Name: "host", Value: "x"}}},
		"名称含空格":       {Headers: []HeaderMatch{{Name: "User Agent", Value: "x"}}},
		"名称含冒号":       {Headers: []HeaderMatch{{Name: "A:B", Value: "x"}}},
		"名称过长":        {Headers: []HeaderMatch{{Name: strings.Repeat("a", 65), Value: "x"}}},
		"值为空":         {Headers: []HeaderMatch{{Name: "A", Value: " "}}},
		"值过长":         {Headers: []HeaderMatch{{Name: "A", Value: strings.Repeat("a", maxHeaderPatternLen+1)}}},
		"星号过多":        {Headers: []HeaderMatch{{Name: "A", Value: "*a*b*c*d*e*"}}},
		"值含控制字符":      {Headers: []HeaderMatch{{Name: "A", Value: "a\r\nb"}}},
		"条件过多": {Headers: []HeaderMatch{{Name: "A", Value: "1"}, {Name: "B", Value: "1"}, {Name: "C", Value: "1"},
			{Name: "D", Value: "1"}, {Name: "E", Value: "1"}}},
	}
	for name, r := range bad {
		rule := headersRule(r)
		if err := rule.Validate(); err == nil {
			t.Errorf("%s：应保存失败", name)
		}
	}
}

func TestHeaderRouteConflicts(t *testing.T) {
	ua := func(v string) []HeaderMatch { return []HeaderMatch{{Name: "User-Agent", Value: v}} }
	valid := [][]Route{
		// 同域名：通用路由与若干不同头条件的路由并存
		{{Name: "g"}, {Name: "a", Headers: ua("*a*")}, {Name: "b", Headers: ua("*b*")}},
		// 不同域名可以有相同的头条件
		{{Name: "x", Domains: []string{"x.com"}, Headers: ua("*a*")}, {Name: "y", Domains: []string{"y.com"}, Headers: ua("*a*")}},
		// 条件集合不同
		{{Name: "a", Headers: ua("*a*")}, {Name: "ab", Headers: []HeaderMatch{{Name: "User-Agent", Value: "*a*"}, {Name: "X", Value: "1"}}}},
		// 相同条件但其中一条停用
		{{Name: "a", Headers: ua("*a*")}, {Name: "a2", Disabled: true, Headers: ua("*A*")}},
	}
	for i, routes := range valid {
		rule := headersRule(routes...)
		if err := rule.Validate(); err != nil {
			t.Errorf("用例 %d 应通过: %v", i, err)
		}
	}
	invalid := [][]Route{
		{{Name: "a", Headers: ua("*a*")}, {Name: "a2", Headers: ua("*A*")}},
		{{Name: "a", Domains: []string{"x.com"}, Headers: ua("*a*")}, {Name: "a2", Domains: []string{"x.com", "y.com"}, Headers: ua("*a*")}},
		{{Name: "g"}, {Name: "g2"}},
		{{Name: "a", Headers: []HeaderMatch{{Name: "A", Value: "1"}, {Name: "B", Value: "2"}}}, {Name: "b", Headers: []HeaderMatch{{Name: "b", Value: "2"}, {Name: "a", Value: "1"}}}},
	}
	for i, routes := range invalid {
		rule := headersRule(routes...)
		if err := rule.Validate(); err == nil {
			t.Errorf("冲突用例 %d 应保存失败", i)
		}
	}
}

// 没有请求头条件的路由标识保持不变，升级后命中计数继续累计
func TestRouteMatchKeyCompat(t *testing.T) {
	r := Route{Protocol: "http", Domains: []string{"A.com"}}
	if got := routeMatchKey(r); got != "http|a.com|" {
		t.Fatalf("旧路由标识变化: %q", got)
	}
	a := Route{Protocol: "http", Headers: []HeaderMatch{{Name: "B", Value: "2"}, {Name: "A", Value: "1"}}}
	b := Route{Protocol: "http", Headers: []HeaderMatch{{Name: "a", Value: "1"}, {Name: "b", Value: "2"}}}
	if routeMatchKey(a) != routeMatchKey(b) {
		t.Fatal("条件顺序不应影响标识")
	}
	if routeMatchKey(a) == routeMatchKey(Route{Protocol: "http"}) {
		t.Fatal("带条件与不带条件应是不同路由")
	}
}

func TestHTTPHead(t *testing.T) {
	want := map[string]struct{}{"user-agent": {}, "x-a": {}}
	req := "GET / HTTP/1.1\r\nHost: A.Example.com:8080\r\nUser-Agent: curl/8.0\r\nAccept: */*\r\nX-A: 1\r\nx-a:  2 \r\n\r\nbody"
	host, hdrs, done := httpHead([]byte(req), want)
	if !done || host != "a.example.com" || len(hdrs) != 2 || hdrs["user-agent"][0] != "curl/8.0" || strings.Join(hdrs["x-a"], ",") != "1,2" {
		t.Fatalf("host=%q hdrs=%v done=%v", host, hdrs, done)
	}
	if _, ok := hdrs["accept"]; ok {
		t.Fatal("没有被路由使用的请求头不应保留")
	}
	// 请求头不完整：返回已解析部分，done 为 false
	host, hdrs, done = httpHead([]byte("GET / HTTP/1.1\r\nHost: a.com\r\nUser-Agent: cu"), want)
	if done || host != "a.com" || hdrs != nil {
		t.Fatalf("不完整: host=%q hdrs=%v done=%v", host, hdrs, done)
	}
	// 只有 \n 作行结束
	_, hdrs, done = httpHead([]byte("GET / HTTP/1.0\nUser-Agent: z\n\n"), want)
	if !done || hdrs["user-agent"][0] != "z" {
		t.Fatalf("LF 行结束: %v %v", hdrs, done)
	}
	// 折叠续行与无冒号的行被忽略，不影响后面的头
	_, hdrs, done = httpHead([]byte("GET / HTTP/1.1\r\nX-B: 1\r\n  folded\r\ngarbage\r\nUser-Agent: ok\r\n\r\n"), want)
	if !done || hdrs["user-agent"][0] != "ok" {
		t.Fatalf("折叠行: %v %v", hdrs, done)
	}
	// 值过长截断，同名头出现次数有上限
	long := strings.Repeat("x", 1000)
	var sb strings.Builder
	sb.WriteString("GET / HTTP/1.1\r\n")
	for i := 0; i < 20; i++ {
		sb.WriteString("User-Agent: " + long + "\r\n")
	}
	sb.WriteString("\r\n")
	_, hdrs, _ = httpHead([]byte(sb.String()), want)
	if len(hdrs["user-agent"]) != maxHeaderValuesPerName || len(hdrs["user-agent"][0]) != maxHeaderValueKept {
		t.Fatalf("上限: n=%d len=%d", len(hdrs["user-agent"]), len(hdrs["user-agent"][0]))
	}
	// 只取第一个 Host，伪造的后续 Host 不覆盖
	host, _, _ = httpHead([]byte("GET / HTTP/1.1\r\nHost: a.com\r\nHost: b.com\r\n\r\n"), want)
	if host != "a.com" {
		t.Fatalf("host=%q", host)
	}
	// HTTP/2 明文直连没有请求头
	if _, hdrs, done := httpHead([]byte("PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"), want); !done || hdrs != nil {
		t.Fatal("PRI 前言应直接结束")
	}
}

func FuzzHTTPHead(f *testing.F) {
	f.Add([]byte("GET / HTTP/1.1\r\nHost: a\r\nUser-Agent: x\r\n\r\n"))
	f.Add([]byte("GET / HTTP/1.1\r\n\r\n"))
	f.Add([]byte("\n\n:\n: \n"))
	want := map[string]struct{}{"user-agent": {}}
	f.Fuzz(func(t *testing.T, b []byte) {
		host, hdrs, done := httpHead(b, want)
		// 与只取 Host 的解析一致：已读到 Host 时两者结果相同
		if h2, done2 := httpHost(b); done2 && h2 != "" && done && host != h2 {
			t.Fatalf("Host 不一致: %q %q", host, h2)
		}
		for _, v := range hdrs["user-agent"] {
			if len(v) > maxHeaderValueKept {
				t.Fatalf("值超出上限 %d", len(v))
			}
		}
		if len(hdrs["user-agent"]) > maxHeaderValuesPerName {
			t.Fatal("出现次数超出上限")
		}
	})
}

// 请求头分多次到达（先发 Host，隔一会儿再发 User-Agent）时仍能正确分流；
// 请求头只发了一半并卡住时，在识别超时内按已读到的部分处理，不会无限等待
func TestSniffHeadersSlowClient(t *testing.T) {
	want := map[string]struct{}{"user-agent": {}}
	run := func(chunks []string, gap time.Duration, timeout time.Duration) (sniffResult, time.Duration) {
		c1, c2 := net.Pipe()
		defer c1.Close()
		go func() {
			for _, c := range chunks {
				if _, err := c2.Write([]byte(c)); err != nil {
					return
				}
				time.Sleep(gap)
			}
			// 保持连接不关闭，模拟卡住的客户端
			time.Sleep(timeout + time.Second)
			c2.Close()
		}()
		start := time.Now()
		_, res, err := sniffConnHeaders(c1, timeout, false, want)
		if err != nil {
			t.Fatal(err)
		}
		return res, time.Since(start)
	}
	res, _ := run([]string{"GET / HTTP/1.1\r\nHost: a.com\r\n", "User-Agent: slow/1\r\n", "\r\n"}, 50*time.Millisecond, 3*time.Second)
	if res.Proto != ProtoHTTP || res.Host != "a.com" || len(res.Headers["user-agent"]) != 1 || res.Headers["user-agent"][0] != "slow/1" {
		t.Fatalf("分段到达: %+v", res)
	}
	res, d := run([]string{"GET / HTTP/1.1\r\nHost: a.com\r\nUser-Agent: half"}, 10*time.Millisecond, 400*time.Millisecond)
	if res.Proto != ProtoHTTP || res.Host != "a.com" || len(res.Headers["user-agent"]) != 0 {
		t.Fatalf("卡住的请求头: %+v", res)
	}
	if d > 2*time.Second {
		t.Fatalf("等待了 %v，应在识别超时内结束", d)
	}
}

// 超大请求头（超过读取上限）有界结束
func TestSniffHeadersOversize(t *testing.T) {
	want := map[string]struct{}{"user-agent": {}}
	c1, c2 := net.Pipe()
	defer c1.Close()
	go func() {
		defer c2.Close()
		_, _ = c2.Write([]byte("GET / HTTP/1.1\r\nHost: a.com\r\n"))
		line := "X-Pad: " + strings.Repeat("p", 1000) + "\r\n"
		for i := 0; i < 100; i++ {
			if _, err := c2.Write([]byte(line)); err != nil {
				return
			}
		}
	}()
	raw, res, err := sniffConnHeaders(c1, 3*time.Second, false, want)
	if err != nil || res.Proto != ProtoHTTP || res.Host != "a.com" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if len(raw) > maxHTTPHeaderSize+sniffReadChunk {
		t.Fatalf("预读了 %d 字节，超出上限", len(raw))
	}
}

// 端到端：真实 HTTP 客户端按 User-Agent 分到不同后端，请求原样透传
func TestHeaderRouteForward(t *testing.T) {
	curl := httpServer(t, "curl-backend")
	app := httpServer(t, "app-backend")
	other := httpServer(t, "other-backend")
	def := httpServer(t, "default-backend")
	listenPort := freePort(t)
	r := func(name string, port int, domains []string, h ...HeaderMatch) Route {
		return Route{Name: name, Protocol: "http", Domains: domains, Headers: h, TargetAddresses: []string{"127.0.0.1"}, TargetPort: port}
	}
	rule := Rule{
		Protocols: []string{"tcp4"}, ListenAddress: "127.0.0.1", ListenPorts: strconv.Itoa(listenPort),
		TargetAddresses: []string{"127.0.0.1"}, TargetPorts: strconv.Itoa(def),
		SniffTimeout: 1,
		Routes: []Route{
			r("curl", curl, nil, HeaderMatch{Name: "User-Agent", Value: "curl/*"}),
			r("app", app, []string{"api.example.com"}, HeaderMatch{Name: "User-Agent", Value: "MyApp/*"}, HeaderMatch{Name: "X-Client", Value: "*"}),
			r("other", other, []string{"api.example.com"}),
		},
	}
	if err := rule.Validate(); err != nil {
		t.Fatal(err)
	}
	run := testRunner(rule)
	if err := run.start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer run.stop()
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(listenPort))
	get := func(host string, hdr map[string]string) string {
		t.Helper()
		req, _ := http.NewRequest("GET", "http://"+addr+"/", nil)
		req.Host = host
		req.Header["User-Agent"] = nil // 不带默认 UA
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		cl := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
		resp, err := cl.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return string(b)
	}
	cases := []struct {
		host string
		hdr  map[string]string
		want string
	}{
		{"x.com", map[string]string{"User-Agent": "curl/8.4.0"}, "curl-backend x.com"},
		{"x.com", map[string]string{"User-Agent": "Mozilla/5.0"}, "default-backend x.com"},
		{"x.com", nil, "default-backend x.com"},
		{"api.example.com", map[string]string{"User-Agent": "MyApp/2", "X-Client": "ios"}, "app-backend api.example.com"},
		{"api.example.com", map[string]string{"User-Agent": "MyApp/2"}, "other-backend api.example.com"},
		{"api.example.com", map[string]string{"User-Agent": "curl/8"}, "other-backend api.example.com"},
	}
	for _, c := range cases {
		if got := get(c.host, c.hdr); got != c.want {
			t.Errorf("Host=%s %v: 得到 %q，期望 %q", c.host, c.hdr, got, c.want)
		}
	}
	// 请求带请求体与同一连接上的第二个请求也正常透传（只在首个请求上分流）
	conn, err := net.Dial("tcp4", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: x.com\r\nUser-Agent: curl/8\r\n\r\nGET / HTTP/1.1\r\nHost: x.com\r\nUser-Agent: Mozilla\r\nConnection: close\r\n\r\n")
	b, _ := io.ReadAll(conn)
	if n := strings.Count(string(b), "curl-backend x.com"); n != 2 {
		t.Fatalf("同一连接的两个请求应都到 curl 后端: %q", b)
	}
}

// 没有请求头路由的规则不改变原有行为：Host 到手即分流，不等待请求头结束
func TestHTTPHostOnlyStillEarly(t *testing.T) {
	rule := headersRule(Route{Name: "h", Domains: []string{"a.com"}})
	if err := rule.Validate(); err != nil {
		t.Fatal(err)
	}
	if rt := newRouter(rule); len(rt.wantHeaders) != 0 {
		t.Fatalf("不应读取请求头: %v", rt.wantHeaders)
	}
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()
	go func() { _, _ = c2.Write([]byte("GET / HTTP/1.1\r\nHost: a.com\r\n")) }()
	start := time.Now()
	_, res, err := sniffConnHeaders(c1, 2*time.Second, false, nil)
	if err != nil || res.Host != "a.com" || time.Since(start) > time.Second {
		t.Fatalf("res=%+v err=%v 用时 %v", res, err, time.Since(start))
	}
}

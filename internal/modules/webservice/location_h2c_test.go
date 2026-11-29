package webservice

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// protoBackend 回显 名称|后端收到的协议主版本|请求路径，用于判断请求走了 HTTP/1.1 还是 h2c。
// h1/h2 控制后端接受的协议：只开 h1 相当于 NetBird 的 Dashboard（nginx），只开 h2 相当于只讲 h2c 的 gRPC 服务，两个都开相当于 NetBird 合并镜像的单端口。
func protoBackend(t *testing.T, name string, h1, h2 bool) string {
	t.Helper()
	var protos http.Protocols
	protos.SetHTTP1(h1)
	protos.SetUnencryptedHTTP2(h2)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "%s|%d|%s", name, r.ProtoMajor, r.URL.Path)
	}))
	srv.Config.Protocols = &protos
	srv.Start()
	t.Cleanup(srv.Close)
	return srv.URL
}

// expectBody 请求 host 的 path 并检查状态码与响应体前缀。
func expectBody(t *testing.T, addr, host, path string, code int, want string) {
	t.Helper()
	resp, body := get(t, http.DefaultClient, addr, host, path, nil)
	if resp.StatusCode != code || !strings.HasPrefix(body, want) {
		t.Fatalf("%s%s 得到 %d %q，期望 %d %q", host, path, resp.StatusCode, body, code, want)
	}
}

func boolPtr(v bool) *bool {
	return &v
}

// NetBird 场景：站点后端是只讲 HTTP/1.1 的 Dashboard，gRPC 路径自带只讲 h2c 的后端并在路径上开启 h2c；
// 站点本身不开 h2c，网页与 gRPC 同时可用。去掉路径上的 h2c 设置后 gRPC 路径返回 502。
func TestLocationH2COwnTargets(t *testing.T) {
	dash := protoBackend(t, "dash", true, false)
	grpc := protoBackend(t, "grpc", false, true)
	mk := func(h2c *bool) Listener {
		return Listener{Sites: []Site{{
			Enable: true, Domains: []string{"nb.test"}, Targets: []string{dash},
			Locations: []Location{{Prefix: "/management.ManagementService/", Targets: []string{grpc}, UpstreamH2C: h2c}},
		}}}
	}
	addr, _ := startRunner(t, mk(boolPtr(true)), nil, nil)
	expectBody(t, addr, "nb.test", "/", 200, "dash|1|/")
	expectBody(t, addr, "nb.test", "/assets/app.js", 200, "dash|1|/assets/app.js")
	expectBody(t, addr, "nb.test", "/management.ManagementService/GetServerKey", 200, "grpc|2|")

	// 没有路径级设置时沿用站点（关闭），只讲 h2c 的后端拒绝 HTTP/1.1
	addr2, _ := startRunner(t, mk(nil), nil, nil)
	expectBody(t, addr2, "nb.test", "/management.ManagementService/GetServerKey", 502, "")
	// 显式写 false 与沿用站点（关闭）效果相同
	addr3, _ := startRunner(t, mk(boolPtr(false)), nil, nil)
	expectBody(t, addr3, "nb.test", "/management.ManagementService/GetServerKey", 502, "")
}

// 站点开启 h2c（后端是只讲 h2c 的 gRPC 服务），个别路径指向只讲 HTTP/1.1 的网页后端并在路径上关闭 h2c。
func TestLocationH2CDisableForPath(t *testing.T) {
	grpc := protoBackend(t, "grpc", false, true)
	dash := protoBackend(t, "dash", true, false)
	l := Listener{Sites: []Site{{
		Enable: true, Domains: []string{"nb.test"}, Targets: []string{grpc}, UpstreamH2C: true,
		Locations: []Location{{Prefix: "/web/", Targets: []string{dash}, UpstreamH2C: boolPtr(false)}, {Prefix: "/bad/", Targets: []string{dash}}},
	}}}
	addr, _ := startRunner(t, l, nil, nil)
	expectBody(t, addr, "nb.test", "/x", 200, "grpc|2|/x")
	expectBody(t, addr, "nb.test", "/web/index.html", 200, "dash|1|/web/index.html")
	// 沿用站点的 h2c，HTTP/1.1 后端拒绝
	expectBody(t, addr, "nb.test", "/bad/x", 502, "")
}

// 路径沿用站点后端、只改 h2c：同一个同时接受两种协议的后端（NetBird 合并镜像的单端口），
// 站点默认走 HTTP/1.1，gRPC 路径走 h2c；反过来站点开启 h2c，个别路径改回 HTTP/1.1。
func TestLocationH2CInheritTargets(t *testing.T) {
	both := protoBackend(t, "both", true, true)
	offSite := Site{Enable: true, Domains: []string{"off.test"}, Targets: []string{both}, Locations: []Location{
		{Prefix: "/grpc/", UpstreamH2C: boolPtr(true)},
		{Prefix: "/same/", UpstreamH2C: boolPtr(false)},
	}}
	onSite := Site{Enable: true, Domains: []string{"on.test"}, Targets: []string{both}, UpstreamH2C: true, Locations: []Location{
		{Prefix: "/web/", UpstreamH2C: boolPtr(false)},
		{Prefix: "/same/", UpstreamH2C: boolPtr(true)},
	}}
	addr, run := startRunner(t, Listener{Sites: []Site{offSite, onSite}}, nil, nil)
	expectBody(t, addr, "off.test", "/x", 200, "both|1|/x")
	expectBody(t, addr, "off.test", "/grpc/x", 200, "both|2|/grpc/x")
	expectBody(t, addr, "off.test", "/same/x", 200, "both|1|/same/x")
	expectBody(t, addr, "on.test", "/x", 200, "both|2|/x")
	expectBody(t, addr, "on.test", "/web/x", 200, "both|1|/web/x")
	expectBody(t, addr, "on.test", "/same/x", 200, "both|2|/same/x")

	// 与站点设置相同的路径共用站点的后端组；设置不同的路径有自己的后端组（连接方式不同），状态里按分路径列出
	offH := siteOf(run)
	st := offH.upstreamStatus()
	if len(st) != 2 || st[0].Scope != "" || st[1].Scope != scopeLocation || st[1].Match != "/grpc/" {
		t.Fatalf("应只有站点与 /grpc/ 两个后端组: %+v", st)
	}
	if st[0].Requests != 2 || st[1].Requests != 1 {
		t.Fatalf("请求数应分别计入各自的后端组: %+v", st)
	}
	for _, lh := range offH.locations {
		if lh.prefix == "/same/" && lh.pool != nil {
			t.Fatal("与站点 h2c 设置相同的路径应共用站点的后端组")
		}
		if lh.prefix == "/grpc/" && (lh.pool == nil || lh.ownTargets) {
			t.Fatalf("改了 h2c 的路径应有自己的后端组且沿用站点后端: pool=%v own=%v", lh.pool != nil, lh.ownTargets)
		}
	}
}

// 去前缀、请求头与 h2c 覆盖可以同时使用。
func TestLocationH2CWithStripAndHeaders(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "%d|%s|%s", r.ProtoMajor, r.URL.RequestURI(), r.Header.Get("X-Loc"))
	}))
	var protos http.Protocols
	protos.SetHTTP1(true)
	protos.SetUnencryptedHTTP2(true)
	srv.Config.Protocols = &protos
	srv.Start()
	defer srv.Close()
	l := Listener{Sites: []Site{{
		Enable: true, Domains: []string{"s.test"}, Targets: []string{srv.URL},
		Locations: []Location{{Prefix: "/rpc/", StripPrefix: true, RequestHeaders: []string{"X-Loc: 1"}, UpstreamH2C: boolPtr(true)}},
	}}}
	addr, _ := startRunner(t, l, nil, nil)
	expectBody(t, addr, "s.test", "/rpc/a/b?x=1", 200, "2|/a/b?x=1|1")
	expectBody(t, addr, "s.test", "/other?y=2", 200, "1|/other?y=2|")
}

// 按用户分流：沿用站点后端的路径换成规则的后端后仍保留自己的 h2c 设置；自带后端的路径不受影响。
func TestLocationH2CUserRoutes(t *testing.T) {
	main := protoBackend(t, "main", true, true)
	vip := protoBackend(t, "vip", true, true)
	own := protoBackend(t, "own", false, true)
	l := Listener{Sites: []Site{{
		Enable: true, Domains: []string{"app.test"}, Targets: []string{main},
		BasicAuth: true, Users: []string{"vip:pw", "bob:pw"},
		Locations: []Location{
			{Prefix: "/grpc/", UpstreamH2C: boolPtr(true)},
			{Prefix: "/own/", Targets: []string{own}, UpstreamH2C: boolPtr(true)},
		},
		UserRoutes: []UserRoute{{Users: []string{"vip"}, Targets: []string{vip}}},
	}}}
	addr, _ := startRunner(t, l, nil, nil)
	do := func(user, path, want string) {
		t.Helper()
		_, body := get(t, http.DefaultClient, addr, "app.test", path, basicHeader(user, "pw"))
		if !strings.HasPrefix(body, want) {
			t.Fatalf("%s 访问 %s 得到 %q，期望 %q", user, path, body, want)
		}
	}
	do("vip", "/x", "vip|1|")
	do("vip", "/grpc/x", "vip|2|")
	do("vip", "/own/x", "own|2|")
	do("bob", "/x", "main|1|")
	do("bob", "/grpc/x", "main|2|")
	do("bob", "/own/x", "own|2|")
}

// 路径级 h2c 下协议升级请求（WebSocket）改用 HTTP/1.1 连接，与站点级 h2c 一致；NetBird 的 Relay 走 WebSocket。
func TestLocationH2CWebSocketUpgrade(t *testing.T) {
	var protos http.Protocols
	protos.SetHTTP1(true)
	protos.SetUnencryptedHTTP2(true)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") != "websocket" {
			_, _ = fmt.Fprintf(w, "proto=%d", r.ProtoMajor)
			return
		}
		conn, brw, err := http.NewResponseController(w).Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = brw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n")
		_ = brw.Flush()
		line, _ := brw.ReadString('\n')
		_, _ = brw.WriteString("echo:" + line)
		_ = brw.Flush()
	}))
	srv.Config.Protocols = &protos
	srv.Start()
	defer srv.Close()
	l := Listener{Sites: []Site{{Enable: true, Domains: []string{"ws.test"}, Targets: []string{srv.URL},
		Locations: []Location{{Prefix: "/relay", UpstreamH2C: boolPtr(true)}}}}}
	addr, _ := startRunner(t, l, nil, nil)
	expectBody(t, addr, "ws.test", "/relay/info", 200, "proto=2")
	expectBody(t, addr, "ws.test", "/other", 200, "proto=1")

	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = c.Write([]byte("GET /relay HTTP/1.1\r\nHost: ws.test\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n"))
	br := bufio.NewReader(c)
	resp, err := http.ReadResponse(br, nil)
	if err != nil || resp.StatusCode != 101 {
		t.Fatalf("协议升级应改走 HTTP/1.1: %v %v", resp, err)
	}
	_, _ = c.Write([]byte("hi\n"))
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	if line, _ := br.ReadString('\n'); line != "echo:hi\n" {
		t.Fatalf("升级后数据转发失败: %q", line)
	}
}

// gRPC 双向流经路径级 h2c 转发：HTTPS 入口、路径指向只讲 h2c 的后端，网页路径仍走 HTTP/1.1。
func TestLocationH2CGRPCStreaming(t *testing.T) {
	url, _ := h2cBackend(t, grpcLikeHandler(t))
	dash := protoBackend(t, "dash", true, false)
	l := Listener{TLS: true, MinTLS: "1.2", Sites: []Site{{
		Enable: true, Domains: []string{"secure.test"}, Targets: []string{dash}, ForwardedHeaders: true,
		Locations: []Location{{Prefix: "/signalexchange.SignalExchange/", Targets: []string{url}, UpstreamH2C: boolPtr(true)}},
	}}}
	addr, _ := startRunner(t, l, fakeCerts{selfSigned(t, "secure.test")}, nil)
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: "secure.test"}, ForceAttemptHTTP2: true}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr}

	pr, pw := io.Pipe()
	req, _ := http.NewRequest("POST", "https://"+addr+"/signalexchange.SignalExchange/ConnectStream", pr)
	req.Host = "secure.test"
	req.Header.Set("Content-Type", "application/grpc")
	req.Header.Set("Te", "trailers")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("X-Backend-Proto") != "2" {
		t.Fatalf("gRPC 路径应经 h2c 转发: %d %s", resp.StatusCode, resp.Header.Get("X-Backend-Proto"))
	}
	br := bufio.NewReader(resp.Body)
	for i := 0; i < 3; i++ {
		msg := fmt.Sprintf("m%d\n", i)
		_, _ = io.WriteString(pw, msg)
		done := make(chan string, 1)
		go func() {
			s, _ := br.ReadString('\n')
			done <- s
		}()
		select {
		case got := <-done:
			if got != "echo:"+msg {
				t.Fatalf("第 %d 条回显错误: %q", i, got)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("第 %d 条回显超时，双向流被缓冲", i)
		}
	}
	_ = pw.Close()
	if rest, _ := io.ReadAll(br); len(rest) != 0 {
		t.Fatalf("多余数据: %q", rest)
	}
	if resp.Trailer.Get("Grpc-Status") != "0" {
		t.Fatalf("尾部 Grpc-Status 丢失: %v", resp.Trailer)
	}
	// 同一个入口的网页路径走 HTTP/1.1 后端
	r2, _ := http.NewRequest("GET", "https://"+addr+"/", nil)
	r2.Host = "secure.test"
	resp2, err := client.Do(r2)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()
	if resp2.StatusCode != 200 || !strings.HasPrefix(string(body), "dash|1|") {
		t.Fatalf("网页路径应走 HTTP/1.1: %d %q", resp2.StatusCode, body)
	}
}

// 路径只设置 h2c（没有后端、请求头与去前缀）也是有效规则；未设置时仍提示需要填写内容；
// nil 与 false 在 JSON 中有区别：false 保存为 "upstreamH2c":false，nil 省略。
func TestLocationH2CValidateAndJSON(t *testing.T) {
	mk := func(l Location) Site {
		s := Site{Enable: true, Type: TypeProxy, Domains: []string{"a.test"}, Targets: []string{"http://127.0.0.1:1"}, Locations: []Location{l}}
		s.fillDefaults()
		return s
	}
	for _, v := range []*bool{boolPtr(true), boolPtr(false)} {
		s := mk(Location{Prefix: "/grpc/", UpstreamH2C: v})
		if err := s.validate(false); err != nil {
			t.Fatalf("只设置 h2c 的路径应通过校验: %v", err)
		}
	}
	s := mk(Location{Prefix: "/grpc/"})
	if err := s.validate(false); err == nil || !strings.Contains(err.Error(), "/grpc/") {
		t.Fatalf("空规则应被拒绝: %v", err)
	}

	b, _ := json.Marshal(Location{Prefix: "/a"})
	if strings.Contains(string(b), "upstreamH2c") {
		t.Fatalf("未设置时不输出 upstreamH2c: %s", b)
	}
	b, _ = json.Marshal(Location{Prefix: "/a", UpstreamH2C: boolPtr(false)})
	if !strings.Contains(string(b), `"upstreamH2c":false`) {
		t.Fatalf("false 要保留: %s", b)
	}
	var back Location
	for in, want := range map[string]*bool{`{"prefix":"/a"}`: nil, `{"prefix":"/a","upstreamH2c":true}`: boolPtr(true), `{"prefix":"/a","upstreamH2c":false}`: boolPtr(false), `{"prefix":"/a","upstreamH2c":null}`: nil} {
		back = Location{}
		if err := json.Unmarshal([]byte(in), &back); err != nil {
			t.Fatal(err)
		}
		if (back.UpstreamH2C == nil) != (want == nil) || (want != nil && *back.UpstreamH2C != *want) {
			t.Fatalf("%s 解析为 %v", in, back.UpstreamH2C)
		}
	}
}

// 路径后端组的 HTTP 健康检查按路径的 h2c 设置发送：只讲 h2c 的后端在路径上开启后检查通过。
func TestLocationH2CHealthProbe(t *testing.T) {
	url, _ := h2cBackend(t, grpcLikeHandler(t))
	dash := protoBackend(t, "dash", true, false)
	site := Site{Enable: true, Key: "s", Domains: []string{"s.test"}, Targets: []string{dash},
		Health:    HealthCheck{Enable: true, Mode: "http", Path: "/healthz", Timeout: 2},
		Locations: []Location{{Prefix: "/g/", Targets: []string{url}, UpstreamH2C: boolPtr(true)}}}
	_, run := startRunner(t, Listener{Sites: []Site{site}}, nil, nil)
	h := siteOf(run)
	var gp *pool
	for _, p := range h.pools() {
		if p.scope == scopeLocation {
			gp = p
		}
	}
	if gp == nil {
		t.Fatal("找不到分路径后端组")
	}
	if err := gp.probe(context.Background(), gp.ups[0]); err != nil {
		t.Fatalf("路径开启 h2c 后健康检查应通过: %v", err)
	}
}

package frp

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// TestParseUserConn 验证从 frps 日志行中取出代理名与来源地址，IPv6 地址带方括号。
func TestParseUserConn(t *testing.T) {
	cases := []struct {
		line, name, addr string
		ok               bool
	}{
		{"[I] [proxy/proxy.go:260] [a1b2c3d4] [ssh] get a user connection [1.2.3.4:5678]", "ssh", "1.2.3.4", true},
		{"[I] [proxy/proxy.go:260] [a1b2c3d4] [user.nas-web] get a user connection [[2001:db8::1]:443]", "user.nas-web", "2001:db8::1", true},
		{"[I] [a1] [x] get a user connection [[::ffff:10.0.0.1]:80]", "x", "10.0.0.1", true},
		{"[I] [proxy/proxy.go:260] [a1b2c3d4] [ssh] get a user connection [bad]", "", "", false},
		{"[I] [a1] [] get a user connection [1.2.3.4:5]", "", "", false},
		{"[I] [control.go:1] new proxy [ssh] type [tcp] success", "", "", false},
	}
	for _, c := range cases {
		name, addr, ok := parseUserConn(c.line)
		if ok != c.ok || name != c.name || (ok && addr.String() != c.addr) {
			t.Errorf("%q => %q %v %v", c.line, name, addr, ok)
		}
	}
}

// TestConnTracker 验证连接计数、按分钟的环形统计（跨过一小时后旧格子清零）与来源排序。
func TestConnTracker(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 30, 0, time.UTC)
	tr := newConnTracker()
	tr.now = func() time.Time { return now }
	a, b := netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr("2.2.2.2")
	tr.record("ssh", a)
	tr.record("ssh", a)
	now = now.Add(2 * time.Minute)
	tr.record("ssh", b)
	stats, start := tr.snapshot()
	st := stats["ssh"]
	if st.Total != 3 || st.Recent != 3 || st.LastMinute != 1 || len(st.Minutes) != connMinutes {
		t.Fatalf("统计不对: %+v", st)
	}
	if st.Minutes[connMinutes-3] != 2 || st.Minutes[connMinutes-1] != 1 {
		t.Errorf("每分钟计数不对: %v", st.Minutes)
	}
	if want := (now.Unix()/60 - connMinutes + 1) * 60; start != want {
		t.Errorf("时间轴起点 %d，应为 %d", start, want)
	}
	if len(st.Sources) != 2 || st.Sources[0].IP != "2.2.2.2" || st.Sources[1].Count != 2 {
		t.Errorf("来源应按最近连接倒序: %+v", st.Sources)
	}
	// 一小时后同一格被复用，旧计数不能叠加
	now = now.Add(time.Hour)
	tr.record("ssh", a)
	st = mustSnap(tr)["ssh"]
	if st.Recent != 1 || st.Total != 4 || st.LastMinute != 1 {
		t.Errorf("一小时前的计数应移出窗口: %+v", st)
	}
	// 超过 24 小时没有连接的代理被清理
	now = now.Add(25 * time.Hour)
	if _, ok := mustSnap(tr)["ssh"]; ok {
		t.Error("长时间没有连接的代理应被清理")
	}
}

func mustSnap(tr *connTracker) map[string]ProxyConnStats {
	s, _ := tr.snapshot()
	return s
}

// TestConnTrackerBounds 验证代理数与来源数都有上限，淘汰最久没有连接的项。
func TestConnTrackerBounds(t *testing.T) {
	now := time.Now()
	tr := newConnTracker()
	tr.now = func() time.Time { return now }
	for i := 0; i < maxConnProxies+10; i++ {
		now = now.Add(time.Millisecond)
		tr.record(fmt.Sprintf("p%d", i), netip.MustParseAddr("1.1.1.1"))
	}
	if len(tr.proxies) != maxConnProxies {
		t.Fatalf("代理数 %d 超过上限", len(tr.proxies))
	}
	if _, ok := tr.proxies["p0"]; ok {
		t.Error("最久没有连接的代理应被淘汰")
	}
	for i := 0; i < maxConnSources+20; i++ {
		now = now.Add(time.Millisecond)
		tr.record("big", netip.AddrFrom4([4]byte{10, 0, byte(i >> 8), byte(i)}))
	}
	if n := len(tr.proxies["big"].sources); n != maxConnSources {
		t.Fatalf("来源数 %d 超过上限", n)
	}
	if _, ok := tr.proxies["big"].sources[netip.AddrFrom4([4]byte{10, 0, 0, 0})]; ok {
		t.Error("最久没有连接的来源应被淘汰")
	}
	// 非用户连接日志只做子串判断，不产生记录
	tr.onLine("[I] [control.go] something else")
	tr.onLine("[I] [proxy/proxy.go:260] [r] [web] get a user connection [3.3.3.3:1]")
	if tr.proxies["web"] == nil {
		t.Error("onLine 应记录用户连接")
	}
}

// TestStatusAPIInjection 验证生成配置时插入的 webServer：位于顶层、多次生成内容不变（不会反复重启实例），
// 用户自己设置了控制台或附加配置时使用用户的设置。
func TestStatusAPIInjection(t *testing.T) {
	m, _, _ := newTestModule(t, t.TempDir())
	m.started = true
	c := &Client{Key: "c1", Name: "c1", Enable: true, ClientSettings: ClientSettings{ServerAddr: "1.2.3.4", ServerPort: 7000}}
	m.cfg.Clients = []Client{*c}
	m.cfg.Proxies = []Proxy{{Key: "p", Client: "c1", Name: "ssh", Type: TypeTCP, Enable: true, LocalIP: "127.0.0.1", LocalPort: 22, RemotePort: 6022}}
	first := m.clientContent(c)
	if first != m.clientContent(c) {
		t.Fatal("多次生成的 frpc 配置应相同")
	}
	var parsed struct {
		WebServer struct {
			Addr     string `toml:"addr"`
			Port     int    `toml:"port"`
			User     string `toml:"user"`
			Password string `toml:"password"`
		} `toml:"webServer"`
		Proxies []map[string]any `toml:"proxies"`
	}
	if err := toml.Unmarshal([]byte(first), &parsed); err != nil {
		t.Fatal(err)
	}
	ws := parsed.WebServer
	if ws.Addr != "127.0.0.1" || ws.Port == 0 || ws.User != generatedAPIUser || len(ws.Password) != 32 || len(parsed.Proxies) != 1 {
		t.Fatalf("webServer 未正确插入: %+v\n%s", ws, first)
	}
	api := clientAPI(c, m.apis[apiID(binClient, "c1")])
	if api.addr != fmt.Sprintf("127.0.0.1:%d", ws.Port) || api.pass != ws.Password {
		t.Errorf("读取接口与配置不一致: %+v", api)
	}
	// 附加配置里写了 webServer.port：不插入，读取时使用附加配置
	c.ExtraConfig = "webServer.addr = \"0.0.0.0\"\nwebServer.port = 7400\nwebServer.password = \"pw\"\n"
	if content := m.clientContent(c); strings.Count(content, "7400") != 1 || strings.Contains(content, generatedAPIUser) {
		t.Errorf("附加配置设置了端口时不应插入生成的 webServer:\n%s", content)
	}
	if a := clientAPI(c, m.apis[apiID(binClient, "c1")]); a.addr != "127.0.0.1:7400" || a.pass != "pw" || a.user != "" {
		t.Errorf("应使用附加配置的 webServer: %+v", a)
	}
	// 附加配置只改了密码：合并后以附加配置为准
	c.ExtraConfig = "webServer.password = \"mine\"\n"
	if a := clientAPI(c, m.apis[apiID(binClient, "c1")]); a.pass != "mine" || a.user != generatedAPIUser {
		t.Errorf("附加配置的密码应覆盖生成的密码: %+v", a)
	}

	// frps：没有控制台时插入，填写了控制台时用控制台设置（监听所有地址时连回环地址）
	s := &Server{Key: "s1", Name: "s1", Enable: true, ServerSettings: ServerSettings{BindPort: 7000}}
	m.cfg.Servers = []Server{*s}
	content, err := m.serverContent(s)
	if err != nil || !strings.Contains(content, "webServer.user = \"gately\"") {
		t.Fatalf("frps 应开启本机控制台: %v\n%s", err, content)
	}
	if idx, plug := strings.Index(content, "webServer.port"), strings.Index(content, "[[httpPlugins]]"); plug >= 0 && idx > plug {
		t.Error("webServer 必须写在插件表格之前")
	}
	s.DashboardAddr, s.DashboardPort, s.DashboardUser, s.DashboardPwd = "0.0.0.0", 7500, "admin", "secret"
	content, _ = m.serverContent(s)
	if strings.Contains(content, generatedAPIUser) {
		t.Error("填写了控制台时不应再插入生成的 webServer")
	}
	if a := serverAPI(s, nil); a.addr != "127.0.0.1:7500" || a.user != "admin" || a.pass != "secret" {
		t.Errorf("应使用控制台设置: %+v", a)
	}
	// 删除实例后清除生成的接口
	m.forgetStatusLocked(binClient, "c1")
	if m.apis[apiID(binClient, "c1")] != nil {
		t.Error("删除实例后应清除生成的接口")
	}
}

// TestGeneratedAPIPortTaken 验证生成端口被其他程序占用且实例未运行时会换端口。
func TestGeneratedAPIPortTaken(t *testing.T) {
	m, _, _ := newTestModule(t, t.TempDir())
	a := m.generatedAPILocked(binServer, "s1", "s1")
	ln, err := net.Listen("tcp", a.addr)
	if err != nil {
		t.Skip("端口已被占用")
	}
	defer ln.Close()
	b := m.generatedAPILocked(binServer, "s1", "s1")
	if b.addr == a.addr || b.pass == a.pass {
		t.Errorf("端口被占用时应换新端口与密码: %v -> %v", a.addr, b.addr)
	}
}

// fakeFrps 模拟 frps 控制台：校验基本认证，提供 serverinfo、按类型的代理列表，clients 接口按 withClients 决定是否存在。
func fakeFrps(t *testing.T, user, pass string, withClients bool) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			u, p, ok := r.BasicAuth()
			if !ok || u != user || p != pass {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("/api/serverinfo", auth(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"version": "0.72.0", "curConns": 3, "clientCounts": 1,
			"proxyTypeCount": map[string]int{"tcp": 2, "http": 1}, "totalTrafficIn": 10, "totalTrafficOut": 20})
	}))
	mux.HandleFunc("/api/proxy/{type}", auth(func(w http.ResponseWriter, r *http.Request) {
		var list []map[string]any
		switch r.PathValue("type") {
		case "tcp":
			list = []map[string]any{
				{"name": "ssh", "status": "online", "curConns": 2, "conf": map[string]any{"remotePort": 6022}, "lastStartTime": "12-08 10:49:17"},
				{"name": "old", "status": "offline", "conf": map[string]any{"remotePort": 6023}},
			}
		case "http":
			list = []map[string]any{{"name": "web", "status": "online", "conf": map[string]any{"customDomains": []string{"a.example.com"}, "subdomain": "nas"}}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"proxies": list})
	}))
	mux.HandleFunc("/api/clients", auth(func(w http.ResponseWriter, r *http.Request) {
		if !withClients {
			// 旧版 frps 没有该接口，请求落到控制台首页
			_, _ = w.Write([]byte("<!doctype html><html></html>"))
			return
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"hostname": "old", "online": false, "lastConnectedAt": 1},
			{"hostname": "nas", "clientIP": "203.0.113.5", "version": "0.72.0", "online": true, "lastConnectedAt": 2},
		})
	}))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// TestServerStatus 验证 frps 状态的汇总：代理按在线优先排序、合并 Gately 统计的连接来源、
// 旧版 frps 没有客户端列表时标记不支持，认证失败给出明确提示。
func TestServerStatus(t *testing.T) {
	srv := fakeFrps(t, "gately", "pw", true)
	tr := newConnTracker()
	tr.record("ssh", netip.MustParseAddr("198.51.100.7"))
	tr.record("gone", netip.MustParseAddr("198.51.100.8"))
	target := statusTarget{key: "s1", running: true, api: &statsAPI{addr: strings.TrimPrefix(srv.URL, "http://"), user: "gately", pass: "pw"}, tracker: tr}
	st := serverStatus(context.Background(), target)
	if st.Error != "" || st.Version != "0.72.0" || st.Proxies == nil || st.Clients == nil {
		t.Fatalf("状态读取失败: %+v", st)
	}
	if st.ServerSummary.Proxies != 3 || st.ServerSummary.Clients != 1 || st.CurConns != 3 {
		t.Errorf("概要不对: %+v", st.ServerSummary)
	}
	names := []string{}
	for _, p := range st.Proxies {
		names = append(names, p.Name+":"+p.Status)
	}
	if got := strings.Join(names, ","); got != "ssh:online,web:online,gone:,old:offline" && got != "ssh:online,web:online,old:offline,gone:" {
		t.Errorf("代理顺序不对: %s", got)
	}
	ssh := st.Proxies[0]
	if ssh.RemotePort != 6022 || ssh.Conns == nil || ssh.Conns.Total != 1 || ssh.Conns.Sources[0].IP != "198.51.100.7" {
		t.Errorf("ssh 代理状态不对: %+v", ssh)
	}
	if web := st.Proxies[1]; strings.Join(web.Domains, ",") != "a.example.com,nas.*" {
		t.Errorf("http 代理域名不对: %+v", web.Domains)
	}
	if !st.ClientsSupported || len(st.Clients) != 2 || !st.Clients[0].Online || st.Clients[0].ClientIP != "203.0.113.5" {
		t.Errorf("客户端列表应在线优先: %+v", st.Clients)
	}

	old := fakeFrps(t, "gately", "pw", false)
	target.api.addr = strings.TrimPrefix(old.URL, "http://")
	if st := serverStatus(context.Background(), target); st.ClientsSupported || len(st.Clients) != 0 || st.Error != "" {
		t.Errorf("旧版 frps 应标记不支持客户端列表: %+v", st)
	}
	target.api.pass = "wrong"
	if st := serverStatus(context.Background(), target); !strings.Contains(st.Error, "用户名或密码") {
		t.Errorf("认证失败应提示: %q", st.Error)
	}
	// 未运行时不请求 frps，仍返回统计到的连接
	target.running, target.err = false, "启动失败"
	if st := serverStatus(context.Background(), target); st.Running || st.Error != "启动失败" || len(st.Proxies) != 2 {
		t.Errorf("未运行时的状态不对: %+v", st)
	}
}

// TestClientStatus 验证 frpc /api/status 的解析。
func TestClientStatus(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tcp":[{"name":"ssh","type":"tcp","status":"running","err":"","local_addr":"127.0.0.1:22","remote_addr":"1.2.3.4:6022"},
			{"name":"bad","type":"tcp","status":"start error","err":"port already used"}],"http":[{"name":"web","type":"http","status":"running"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	st := clientStatus(context.Background(), statusTarget{running: true, api: &statsAPI{addr: strings.TrimPrefix(srv.URL, "http://")}})
	if st.Error != "" || len(st.Proxies) != 3 || st.Proxies[0].Name != "bad" || st.Proxies[0].Err != "port already used" || st.Proxies[1].RemoteAddr != "1.2.3.4:6022" {
		t.Errorf("frpc 状态解析不对: %+v", st)
	}
	if st := clientStatus(context.Background(), statusTarget{running: true}); st.Error == "" {
		t.Error("没有接口时应返回原因")
	}
}

// TestRealFrpStatus 用真实 frps / frpc 验证整条链路：模块为未填写控制台的 frps 与 frpc 开启本机接口，
// 经 frps 的 tcp 代理建立连接后，状态接口能读到在线代理、客户端、frpc 各代理的运行状态与来源地址。
// 设置 GATELY_TEST_FRPS 与 GATELY_TEST_FRPC 时运行。
func TestRealFrpStatus(t *testing.T) {
	frps, frpc := os.Getenv("GATELY_TEST_FRPS"), os.Getenv("GATELY_TEST_FRPC")
	if frps == "" || frpc == "" {
		t.Skip("未设置 GATELY_TEST_FRPS / GATELY_TEST_FRPC")
	}
	freeTCP := func() int {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		return ln.Addr().(*net.TCPAddr).Port
	}
	echo, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echo.Close()
	go func() {
		for {
			c, err := echo.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				_, _ = io.Copy(c, c)
			}()
		}
	}()
	dir := t.TempDir()
	m, srv, _ := newTestModule(t, dir)
	api := srv.URL + "/api/frp"
	if code := doJSON(t, "PUT", api+"/settings", Settings{FrpcPath: frpc, FrpsPath: frps}, nil); code != 200 {
		t.Fatalf("保存设置失败 %d", code)
	}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer m.Stop()
	bind, remote := freeTCP(), freeTCP()
	var s ServerView
	if code := doJSON(t, "POST", api+"/servers", Server{Name: "s", Enable: true, ServerSettings: ServerSettings{BindAddr: "127.0.0.1", BindPort: bind, Token: "tk", AllowPorts: strconv.Itoa(remote)}}, &s); code != 200 {
		t.Fatalf("新增 frps 失败 %d", code)
	}
	var c ClientView
	if code := doJSON(t, "POST", api+"/clients", Client{Name: "c", Enable: true, ClientSettings: ClientSettings{ServerAddr: "127.0.0.1", ServerPort: bind, Token: "tk"}}, &c); code != 200 {
		t.Fatalf("新增 frpc 失败 %d", code)
	}
	doJSON(t, "POST", api+"/proxies", Proxy{Client: c.Key, Name: "echo", Type: TypeTCP, Enable: true, LocalIP: "127.0.0.1", LocalPort: echo.Addr().(*net.TCPAddr).Port, RemotePort: remote}, nil)
	// 不在 allowPorts 内的代理会被 frps 拒绝，frpc 报告启动错误
	doJSON(t, "POST", api+"/proxies", Proxy{Client: c.Key, Name: "clash", Type: TypeTCP, Enable: true, LocalIP: "127.0.0.1", LocalPort: 1, RemotePort: freeTCP()}, nil)

	// 经代理连接两次
	deadline := time.Now().Add(15 * time.Second)
	ok := 0
	for ok < 2 && time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(remote)), time.Second)
		if err == nil {
			_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
			buf := make([]byte, 4)
			if _, err := conn.Write([]byte("ping")); err == nil {
				if _, err := io.ReadFull(conn, buf); err == nil && string(buf) == "ping" {
					ok++
				}
			}
			conn.Close()
		}
		if ok < 2 {
			time.Sleep(200 * time.Millisecond)
		}
	}
	if ok < 2 {
		t.Fatal("经 frps 代理连接失败")
	}
	var st ServerStatus
	waitFor(t, "frps 状态", func() bool {
		doJSON(t, "GET", api+"/servers/"+s.Key+"/status", nil, &st)
		for _, p := range st.Proxies {
			if p.Name == "echo" && p.Conns != nil && p.Conns.Total >= 2 {
				return true
			}
		}
		return false
	})
	if st.Error != "" || !st.Running || st.ServerSummary.Clients != 1 || st.Version == "" {
		t.Fatalf("frps 概要不对: %+v", st.ServerSummary)
	}
	var echoSt ServerProxyStatus
	for _, p := range st.Proxies {
		if p.Name == "echo" {
			echoSt = p
		}
	}
	if echoSt.Status != "online" || echoSt.RemotePort != remote || echoSt.Conns.Sources[0].IP != "127.0.0.1" {
		t.Errorf("echo 代理状态不对: %+v %+v", echoSt, echoSt.Conns)
	}
	if st.ClientsSupported && (len(st.Clients) != 1 || !st.Clients[0].Online) {
		t.Errorf("客户端列表不对: %+v", st.Clients)
	}
	var all StatusView
	waitFor(t, "frpc 状态", func() bool {
		doJSON(t, "GET", api+"/status", nil, &all)
		return len(all.Clients[c.Key].Proxies) == 2
	})
	byName := map[string]ClientProxyStatus{}
	for _, p := range all.Clients[c.Key].Proxies {
		byName[p.Name] = p
	}
	if byName["echo"].Status != "running" || byName["clash"].Status == "running" || byName["clash"].Err == "" {
		t.Errorf("frpc 代理状态不对: %+v", byName)
	}
	if sum := all.Servers[s.Key]; sum.Error != "" || sum.Proxies != 1 {
		t.Errorf("frps 概要不对: %+v", sum)
	}
}

// TestStartErrors 验证自检报告 frpc 当前启动失败的代理：已作为冲突报告的不重复，多个实例时带实例名。
func TestStartErrors(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tcp":[{"name":"rdp","type":"tcp","status":"start error","err":"port not allowed"},
			{"name":"ai","type":"tcp","status":"start error","err":"proxy [ai] already exists"},
			{"name":"ok","type":"tcp","status":"running"},{"name":"hc","type":"tcp","status":"check failed"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	api := &statsAPI{addr: strings.TrimPrefix(srv.URL, "http://")}
	got := startErrors(context.Background(), []statusTarget{{name: "home", running: true, api: api}}, map[string]bool{"ai": true})
	// 按代理名排序：hc 在 rdp 之前
	if len(got) != 2 || got[0].ID != "frp.startError" || got[0].Params["reason"] != "check failed" || got[1].Params["proxy"] != "rdp" || got[1].Params["reason"] != "port not allowed" {
		t.Fatalf("启动失败报告不对: %+v", got)
	}
	got = startErrors(context.Background(), []statusTarget{{name: "home", running: true, api: api}, {name: "office"}}, nil)
	if len(got) != 3 || got[2].Params["proxy"] != "home / rdp" {
		t.Fatalf("多个实例时应带实例名: %+v", got)
	}
}

// TestStatusSelfSignedTLS 验证控制台开启 HTTPS（自签名证书）时的状态读取：
// 回环地址与本机网卡地址上是本机 frp 自己的 webServer，跳过证书校验；其他地址照常校验，失败时错误信息说明是证书校验未通过。
func TestStatusSelfSignedTLS(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "admin" || p != "pw" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"tcp":[{"name":"ssh","type":"tcp","status":"running"}]}`))
	})
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "https://"))
	read := func(host string) ClientStatus {
		api := &statsAPI{addr: net.JoinHostPort(host, port), user: "admin", pass: "pw", tls: true}
		ctx, cancel := context.WithTimeout(context.Background(), statusTimeout)
		defer cancel()
		return clientStatus(ctx, statusTarget{running: true, api: api})
	}
	if st := read("127.0.0.1"); st.Error != "" || len(st.Proxies) != 1 {
		t.Fatalf("回环地址上的自签名控制台应能读取: %+v", st)
	}

	// 控制台填写本机网卡地址（局域网 IP）：同样是本机 frp 自己的证书，跳过校验
	old := isLocalIP
	t.Cleanup(func() { isLocalIP = old })
	isLocalIP = func(ip net.IP) bool { return ip.Equal(net.ParseIP("127.0.0.1")) }
	if trustFrpCert("192.0.2.1") {
		t.Fatal("非本机地址不应跳过证书校验")
	}
	if !trustFrpCert("::1") || !trustFrpCert("127.0.0.1") {
		t.Fatal("回环地址应跳过证书校验")
	}
	if ip := firstLocalIPv4(); ip != "" {
		isLocalIP = old
		ln, err := net.Listen("tcp", net.JoinHostPort(ip, "0"))
		if err == nil {
			lan := httptest.NewUnstartedServer(mux)
			lan.Listener.Close()
			lan.Listener = ln
			lan.StartTLS()
			defer lan.Close()
			// 本机开了代理的 TUN 时，连本机网卡地址的流量也可能被接管而握手不通；先直接握手一次，不通就跳过这一段
			if c, err := tls.DialWithDialer(&net.Dialer{Timeout: 2 * time.Second}, "tcp", ln.Addr().String(), &tls.Config{InsecureSkipVerify: true}); err != nil { // #nosec G402 -- 测试环境探测
				t.Logf("当前网络连不通本机网卡地址 %s，跳过这一段: %v", ip, err)
			} else {
				c.Close()
				api := &statsAPI{addr: ln.Addr().String(), user: "admin", pass: "pw", tls: true}
				ctx, cancel := context.WithTimeout(context.Background(), statusTimeout)
				defer cancel()
				if st := clientStatus(ctx, statusTarget{running: true, api: api}); st.Error != "" || len(st.Proxies) != 1 {
					t.Fatalf("本机网卡地址上的自签名控制台应能读取: %+v", st)
				}
			}
		}
	}

	// 其他地址（这里用域名 localhost，不按本机地址处理）照常校验证书，错误信息带上原因
	isLocalIP = func(net.IP) bool { return false }
	st := read("localhost")
	if !strings.Contains(st.Error, "证书校验未通过") {
		t.Fatalf("证书校验失败应说明原因: %q", st.Error)
	}
}

// firstLocalIPv4 返回本机第一个已启用的普通网卡（非回环、非点对点）上的 IPv4 地址，没有时为空。
// 点对点网卡多为代理或 VPN 的 TUN，连接其自身地址的流量会被代理接管，可能一直没有应答
func firstLocalIPv4() string {
	ifs, _ := net.Interfaces()
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() && !n.IP.IsLinkLocalUnicast() {
				return n.IP.String()
			}
		}
	}
	return ""
}

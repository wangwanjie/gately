package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/modules/webservice"
	"github.com/wangwanjie/gately/internal/modules/webterminal"
)

// 本文件覆盖群里反馈的场景：浏览器 → 本实例 Web 服务站点 → fnOS 管理端口 → 统一网关 → 同一实例的 Unix Socket。

const fnosPrefix = "/app/gately"

// seenRequest 是假 fnOS 或无关后端收到的一次请求。
type seenRequest struct {
	path, cookie string
}

// recorder 记录后端收到的请求。
type recorder struct {
	mu   sync.Mutex
	list []seenRequest
}

func (r *recorder) add(req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.list = append(r.list, seenRequest{path: req.URL.Path, cookie: req.Header.Get("Cookie")})
}

// take 返回并清空已记录的请求。
func (r *recorder) take() []seenRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.list
	r.list = nil
	return out
}

// fnosChain 是搭好的完整链路。
type fnosChain struct {
	a    *App
	dir  string
	sock string
	// fnos 为假 fnOS 管理端口，other 为与它同机的无关后端
	fnos, other       *httptest.Server
	fnosSeen, othSeen *recorder
	// site 为站点监听地址，term 为本机 Shell 连接的 key
	site, term string
	stop       func()
}

// startFnosChain 搭出完整链路。站点：nas.test → fnOS，app.test 与 nas.test 的 /other 分路径 → 无关后端，fwd.test → fnOS 且开启转发后台 Cookie。
func startFnosChain(t *testing.T) *fnosChain {
	t.Helper()
	// Socket 路径过长会超出系统上限，配置目录也一并放在短目录里
	dir, err := os.MkdirTemp("", "gwp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	c := &fnosChain{dir: dir, sock: filepath.Join(dir, "g.sock"), fnosSeen: &recorder{}, othSeen: &recorder{}}

	// 假 fnOS：/app/gately 下校验飞牛登录态后按 trim_http_cgi 的方式转发到 Socket（Host 去掉端口、XFF 为回环地址），其余路径是 fnOS 自己的页面
	rp := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.Out.URL.Scheme, pr.Out.URL.Host = "http", "gateway"
			pr.Out.Host = hostOnly(pr.In.Host)
			pr.Out.Header.Set("X-Forwarded-For", "127.0.0.1")
			pr.Out.Header.Set("X-Trim-Isadmin", "true")
			pr.Out.Header.Set("X-Trim-Username", "alice")
		},
		Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", c.sock)
		}},
		ErrorLog: log.New(io.Discard, "", 0),
	}
	c.fnos = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.fnosSeen.add(r)
		if !strings.HasPrefix(r.URL.Path, fnosPrefix+"/") {
			_, _ = w.Write([]byte("fnOS"))
			return
		}
		if ck, err := r.Cookie("fnos-token"); err != nil || ck.Value != "ok" {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		rp.ServeHTTP(w, r)
	}))
	t.Cleanup(c.fnos.Close)
	c.other = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.othSeen.add(r)
		// 无关后端给自己写一个伪造的同名 Cookie，试图让站点把后台会话交给它
		http.SetCookie(w, &http.Cookie{Name: auth.CookieName, Value: "forged", Path: "/"})
		_, _ = w.Write([]byte("other"))
	}))
	t.Cleanup(c.other.Close)

	c.start(t)
	jar, _ := cookiejar.New(nil)
	direct := httptest.NewServer(c.a.Handler())
	t.Cleanup(direct.Close)
	adm := &http.Client{Jar: jar}
	if code, body := doJSON(t, adm, "POST", direct.URL+"/api/login", map[string]string{"username": "admin", "password": "test-password"}); code != 200 {
		t.Fatalf("登录失败 %d %s", code, body)
	}
	port := freeTCPPort(t)
	c.site = fmt.Sprintf("127.0.0.1:%d", port)
	site := func(key, domain, target string) map[string]any {
		return map[string]any{"enable": true, "key": key, "domains": []string{domain}, "type": "proxy", "targets": []string{target}}
	}
	nas := site("nas", "nas.test", c.fnos.URL)
	nas["locations"] = []map[string]any{{"prefix": "/other", "targets": []string{c.other.URL}}}
	fwd := site("fwd", "fwd.test", c.fnos.URL)
	fwd["forwardAdminCookies"] = true
	l := map[string]any{"name": "in", "enable": true, "network": "tcp4", "listenIp": "127.0.0.1", "port": port,
		"sites": []any{nas, site("app", "app.test", c.other.URL), fwd}}
	if code, body := doJSON(t, adm, "POST", direct.URL+"/api/webservice/listeners", l); code != 200 && code != 201 {
		t.Fatalf("创建监听失败 %d %s", code, body)
	}
	for _, step := range []struct {
		method, path string
		body         any
	}{
		{"POST", "/api/webterminal/security/agreement", nil},
		{"PUT", "/api/webterminal/settings", map[string]any{"allowLocalShell": true, "bufferSize": 64, "heartbeatInterval": 30, "maxSessions": 5}},
	} {
		if code, body := doJSON(t, adm, step.method, direct.URL+step.path, step.body); code != 200 {
			t.Fatalf("%s %s 失败 %d %s", step.method, step.path, code, body)
		}
	}
	_, body := doJSON(t, adm, "POST", direct.URL+"/api/webterminal/connections", map[string]any{"name": "local", "type": "local", "enable": true, "local": map[string]any{"shell": "/bin/sh"}})
	var created struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(body, &created); err != nil || created.Key == "" {
		t.Fatalf("创建终端连接失败: %s", body)
	}
	c.term = created.Key
	return c
}

// start 用同一配置目录启动实例与网关 Socket；再次调用模拟重启。
func (c *fnosChain) start(t *testing.T) {
	t.Helper()
	web := fstest.MapFS{"index.html": {Data: []byte(`<!doctype html><html><head></head><body></body></html>`)}}
	a, err := New(Options{ConfigDir: c.dir, Web: web, Modules: []module.Module{webservice.New(nil, nil), webterminal.New()}})
	if err != nil {
		t.Fatal(err)
	}
	a.logger = log.New(io.Discard, "", 0)
	if c.a == nil {
		// 首次启动：mustInitialPassword 会换掉认证对象，要在创建处理器之前完成
		if err := a.auth.ChangeCredentials(mustInitialPassword(t, a), "admin", "test-password"); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	for _, e := range a.modules {
		if err := e.mod.Start(ctx); err != nil {
			t.Fatal(err)
		}
	}
	ln, err := listenUnix(c.sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: a.gatewayHandler(fnosPrefix, a.Handler())}
	go func() { _ = srv.Serve(ln) }()
	var once sync.Once
	stop := func() {
		once.Do(func() {
			_ = srv.Close()
			cancel()
			a.stopModules()
			a.closeLogs()
		})
	}
	c.a, c.stop = a, stop
	t.Cleanup(stop)
}

// browser 是经站点访问的浏览器：任意域名都连到站点监听，已带飞牛登录态。
type browser struct {
	*http.Client
	t   *testing.T
	jar *cookiejar.Jar
}

// fnosOrigin 为浏览器地址栏中的来源；对外端口与站点监听端口不同，和经路由器端口映射访问时一样。
const fnosOrigin = "http://nas.test:4433"

func (c *fnosChain) browser(t *testing.T) *browser {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	for _, o := range []string{fnosOrigin, "http://fwd.test:4433"} {
		u, _ := url.Parse(o)
		jar.SetCookies(u, []*http.Cookie{{Name: "fnos-token", Value: "ok", Path: "/"}})
	}
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "tcp", c.site)
	}}
	t.Cleanup(tr.CloseIdleConnections)
	return &browser{t: t, jar: jar, Client: &http.Client{Jar: jar, Transport: tr}}
}

// call 按管理界面的方式发请求：带 Origin 与 X-Gately-Page，没有 Sec-Fetch-Site（HTTP 地址）。返回状态码、正文与响应。
func (b *browser) call(method, rawURL string, body any) (int, string, *http.Response) {
	b.t.Helper()
	var rd io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		rd = strings.NewReader(string(data))
	}
	req, err := http.NewRequest(method, rawURL, rd)
	if err != nil {
		b.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", req.URL.Scheme+"://"+req.URL.Host)
	req.Header.Set("X-Gately-Page", "1")
	resp, err := b.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(data), resp
}

// cookies 返回浏览器在 rawURL 下会带上的 Cookie（名称 → 值）。
func (b *browser) cookies(rawURL string) map[string]string {
	u, _ := url.Parse(rawURL)
	out := map[string]string{}
	for _, c := range b.jar.Cookies(u) {
		out[c.Name] = c.Value
	}
	return out
}

func (b *browser) login(base string) {
	b.t.Helper()
	if code, body, _ := b.call("POST", base+"/api/login", map[string]string{"username": "admin", "password": "test-password"}); code != 200 {
		b.t.Fatalf("登录失败 %d %s", code, body)
	}
}

const gwBase = fnosOrigin + fnosPrefix

// 群反馈的场景：经站点打开 fnOS 里的 Gately，登录后会话要生效，刷新、重启实例、退出登录都正常。
func TestFnosProxiedLogin(t *testing.T) {
	c := startFnosChain(t)
	b := c.browser(t)
	if code, _, _ := b.call("GET", gwBase+"/api/session", nil); code != http.StatusUnauthorized {
		t.Fatalf("登录前应为 401，实际 %d", code)
	}
	b.login(gwBase)
	token := b.cookies(gwBase + "/")[auth.CookieName]
	if token == "" {
		t.Fatal("登录后浏览器没有会话 Cookie")
	}
	if code, body, _ := b.call("GET", gwBase+"/api/session", nil); code != 200 {
		t.Fatalf("经站点登录后会话应生效，实际 %d %s", code, body)
	}
	// 修改类请求
	if code, body, _ := b.call("PUT", gwBase+"/api/account/ui-language", map[string]string{"language": "zh-CN"}); code != 200 {
		t.Fatalf("修改类请求应成功，实际 %d %s", code, body)
	}

	// 实例重启后，已打开页面的第一个请求仍然有效
	c.stop()
	c.start(t)
	if code, body, _ := b.call("GET", gwBase+"/api/session", nil); code != 200 {
		t.Fatalf("重启后已登录的页面应保持登录，实际 %d %s", code, body)
	}

	// 退出登录：会话 Cookie 与配套的归还凭证一并清除
	if code, body, _ := b.call("POST", gwBase+"/api/logout", nil); code != 200 {
		t.Fatalf("退出登录失败 %d %s", code, body)
	}
	for name := range b.cookies(gwBase + "/") {
		if strings.Contains(name, auth.CookieName) {
			t.Errorf("退出登录后仍留有 Cookie %s", name)
		}
	}
	if code, _, _ := b.call("GET", gwBase+"/api/session", nil); code != http.StatusUnauthorized {
		t.Fatalf("退出登录后应为 401，实际 %d", code)
	}
}

// 会话只还给签发它时经过的后端，并且只在它自己的路径下：fnOS 的其他页面、同主机的其他后端、换了域名的站点都收不到，
// 把浏览器里的全部 Cookie（含归还凭证）原样搬过去重放也一样。
func TestFnosProxiedSessionStaysWithBackend(t *testing.T) {
	c := startFnosChain(t)
	b := c.browser(t)
	b.login(gwBase)
	token := b.cookies(gwBase + "/")[auth.CookieName]
	var all []string
	for name, value := range b.cookies(gwBase + "/") {
		all = append(all, name+"="+value)
	}
	replay := func(host, path string) {
		t.Helper()
		req, _ := http.NewRequest("GET", "http://"+c.site+path, nil)
		req.Host = host
		req.Header.Set("Cookie", strings.Join(all, "; "))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	c.fnosSeen.take()
	c.othSeen.take()
	for _, tc := range []struct {
		host, path string
		seen       *recorder
	}{
		{"nas.test:4433", "/", c.fnosSeen},
		{"nas.test:4433", "/app/gately2/", c.fnosSeen},
		{"nas.test:4433", "/app/other/", c.fnosSeen},
		{"nas.test:4433", "/other/app/gately/", c.othSeen},
		{"app.test:4433", "/app/gately/", c.othSeen},
		{"app.test:4433", "/app/gately/api/session", c.othSeen},
	} {
		replay(tc.host, tc.path)
		list := tc.seen.take()
		if len(list) != 1 {
			t.Fatalf("%s%s: 后端应收到 1 个请求，实际 %d", tc.host, tc.path, len(list))
		}
		if strings.Contains(list[0].cookie, token) || strings.Contains(list[0].cookie, "gately_") {
			t.Errorf("%s%s: 后端不应收到后台 Cookie: %q", tc.host, tc.path, list[0].cookie)
		}
		if !strings.Contains(list[0].cookie, "fnos-token=ok") {
			t.Errorf("%s%s: 普通 Cookie 应保留: %q", tc.host, tc.path, list[0].cookie)
		}
	}
	// 对照：自己的路径下 fnOS 收得到会话，但收不到归还凭证
	replay("nas.test:4433", "/app/gately/api/session")
	if list := c.fnosSeen.take(); len(list) != 1 || !strings.Contains(list[0].cookie, auth.CookieName+"="+token) || strings.Count(list[0].cookie, "gately_") != 1 {
		t.Fatalf("自己的路径下应只收到会话: %+v", list)
	}
}

// 直接访问管理端口得到的会话没有经过 fnOS，经站点访问同主机名时不能交给它，哪怕路径是网关前缀。
func TestFnosProxiedForeignSessionStripped(t *testing.T) {
	c := startFnosChain(t)
	token, _ := c.a.auth.Issue()
	req, _ := http.NewRequest("GET", "http://"+c.site+fnosPrefix+"/api/session", nil)
	req.Host = "nas.test:4433"
	req.Header.Set("Cookie", "fnos-token=ok; "+auth.CookieName+"="+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if list := c.fnosSeen.take(); len(list) != 1 || strings.Contains(list[0].cookie, token) {
		t.Fatalf("未经该后端签发的会话不应交给它: %+v", list)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("应为 401，实际 %d", resp.StatusCode)
	}
}

// 飞牛登录态自动登录：打开首页时签发的会话对紧接着的第一个接口请求就有效。
func TestFnosProxiedAutoLogin(t *testing.T) {
	c := startFnosChain(t)
	c.a.settingsMu.Lock()
	c.a.settings.GatewaySSO = true
	c.a.settingsMu.Unlock()
	b := c.browser(t)
	if code, _, _ := b.call("GET", gwBase+"/", nil); code != 200 {
		t.Fatalf("打开首页 %d", code)
	}
	if code, body, _ := b.call("GET", gwBase+"/api/session", nil); code != 200 {
		t.Fatalf("自动登录后会话应生效，实际 %d %s", code, body)
	}
	// 会话有效时再次打开首页不重复签发
	if _, _, resp := b.call("GET", gwBase+"/", nil); resp.Header.Get("Set-Cookie") != "" {
		t.Fatal("已有有效会话时不应重复签发")
	}
	// 登录页的“使用飞牛账号登录”
	b2 := c.browser(t)
	if code, body, _ := b2.call("POST", gwBase+"/api/login/fnos", map[string]any{}); code != 200 {
		t.Fatalf("飞牛账号登录 %d %s", code, body)
	}
	if code, _, _ := b2.call("GET", gwBase+"/api/session", nil); code != 200 {
		t.Fatalf("飞牛账号登录后会话应生效，实际 %d", code)
	}
}

// 受信任设备：经站点信任设备后，退出再登录不要求验证码。
func TestFnosProxiedTrustDevice(t *testing.T) {
	c := startFnosChain(t)
	secret := auth.NewTOTPSecret()
	if err := c.a.auth.SetTOTP("test-password", "", secret); err != nil {
		t.Fatal(err)
	}
	b := c.browser(t)
	body := map[string]any{"username": "admin", "password": "test-password"}
	if code, _, _ := b.call("POST", gwBase+"/api/login", body); code != http.StatusUnauthorized {
		t.Fatalf("应要求验证码，实际 %d", code)
	}
	with := map[string]any{"username": "admin", "password": "test-password", "code": testTOTP(t, secret), "trustDevice": true}
	if code, out, _ := b.call("POST", gwBase+"/api/login", with); code != 200 {
		t.Fatalf("验证码登录失败 %d %s", code, out)
	}
	if code, _, _ := b.call("POST", gwBase+"/api/logout", nil); code != 200 {
		t.Fatal("退出登录失败")
	}
	if code, out, _ := b.call("POST", gwBase+"/api/login", body); code != 200 {
		t.Fatalf("受信任设备应免验证码 %d %s", code, out)
	}
	if code, _, _ := b.call("GET", gwBase+"/api/session", nil); code != 200 {
		t.Fatalf("会话应生效，实际 %d", code)
	}
}

// 站点开启「转发后台 Cookie」时行为不变：Cookie 原样交给后端，不另外写入归还凭证。
func TestFnosProxiedForwardOption(t *testing.T) {
	c := startFnosChain(t)
	b := c.browser(t)
	base := "http://fwd.test:4433" + fnosPrefix
	b.login(base)
	if code, body, _ := b.call("GET", base+"/api/session", nil); code != 200 {
		t.Fatalf("开启转发后台 Cookie 时会话应生效，实际 %d %s", code, body)
	}
	for name := range b.cookies(base + "/") {
		if name != auth.CookieName && name != "fnos-token" {
			t.Errorf("不应写入其他 Cookie: %s", name)
		}
	}
}

// 终端 WebSocket 经完整链路建立并收发数据。
func TestFnosProxiedTerminal(t *testing.T) {
	c := startFnosChain(t)
	b := c.browser(t)
	b.login(gwBase)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	h := http.Header{}
	h.Set("Origin", fnosOrigin)
	ws, _, err := websocket.Dial(ctx, "ws://nas.test:4433"+fnosPrefix+"/api/webterminal/connections/"+c.term+"/ws?cols=80&rows=24",
		&websocket.DialOptions{HTTPClient: b.Client, HTTPHeader: h})
	if err != nil {
		t.Fatalf("建立终端 WebSocket 失败: %v", err)
	}
	defer ws.CloseNow()
	if typ, msg, err := ws.Read(ctx); err != nil || typ != websocket.MessageText || !strings.Contains(string(msg), `"t":"s"`) {
		t.Fatalf("应先收到会话 ID: %v %v %s", typ, err, msg)
	}
	if err := ws.Write(ctx, websocket.MessageText, []byte(`{"t":"i","d":"echo ga$((40+2))te\n"}`)); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for !strings.Contains(out.String(), "ga42te") {
		_, msg, err := ws.Read(ctx)
		if err != nil {
			t.Fatalf("读取终端输出失败: %v，已收到 %q", err, out.String())
		}
		out.Write(msg)
	}
}

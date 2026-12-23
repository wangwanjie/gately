package webservice

import (
	"bufio"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

// spaRoot 建一个单页应用的构建目录：index.html 与一个静态资源。
func spaRoot(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<!doctype html>spa"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestStaticSiteLocations 覆盖 issue #216 的典型部署：静态文件站点返回前端构建目录（单页应用回退），
// 接口路径按分路径后端转发，含去前缀、最长前缀优先、追加请求头，以及 SSE 响应逐条送达。
func TestStaticSiteLocations(t *testing.T) {
	root := spaRoot(t)
	api, mapB := pathEcho(t, "api"), pathEcho(t, "map")
	var gotHeader string
	sse := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("Cache-Control")
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "data: first\n\n")
		w.(http.Flusher).Flush()
		// 第二条故意晚到：代理若缓冲整个响应，第一条要等到这里才送达
		time.Sleep(1500 * time.Millisecond)
		_, _ = io.WriteString(w, "data: second\n\n")
	}))
	t.Cleanup(sse.Close)

	l := Listener{Sites: []Site{{
		Enable: true, Domains: []string{"app.test"}, Type: TypeStatic, Root: root, SPAFallback: true,
		Locations: []Location{
			{Prefix: "/prod-api/", Targets: []string{api.URL + "/"}, StripPrefix: true},
			{Prefix: "/prod-api/resource/sse", Targets: []string{sse.URL + "/resource/sse"}, StripPrefix: true, RequestHeaders: []string{"Cache-Control: no-cache"}},
			{Prefix: "/_map/", Targets: []string{mapB.URL}},
		},
	}}}
	if err := l.Sites[0].validate(false); err != nil {
		t.Fatal(err)
	}
	addr, _ := startRunner(t, l, nil, nil)
	cases := []struct {
		path, want string
		code       int
	}{
		{"/", "<!doctype html>spa", 200},
		{"/assets/app.js", "console.log(1)", 200},
		// 前端路由：找不到文件且不带扩展名，回退到 index.html
		{"/user/profile", "<!doctype html>spa", 200},
		{"/prod-api/system/user?id=1", "api|/system/user?id=1", 200},
		{"/prod-api", "api|/", 200},
		// 与前缀只差在段内的路径仍按静态文件处理
		{"/prod-apix/a", "<!doctype html>spa", 200},
		{"/_map/tiles/1.png", "map|/_map/tiles/1.png", 200},
		{"/missing.js", "", 404},
	}
	for _, c := range cases {
		resp, body := get(t, http.DefaultClient, addr, "app.test", c.path, nil)
		if resp.StatusCode != c.code || (c.want != "" && body != c.want) {
			t.Errorf("%s 得到 %d %q，期望 %d %q", c.path, resp.StatusCode, body, c.code, c.want)
		}
	}

	// SSE：第一条事件应在后端发出第二条之前送达
	req, _ := http.NewRequest("GET", "http://"+addr+"/prod-api/resource/sse", nil)
	req.Host = "app.test"
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	line, err := bufio.NewReader(resp.Body).ReadString('\n')
	if err != nil || line != "data: first\n" {
		t.Fatalf("SSE 首条事件 %q %v", line, err)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("SSE 首条事件延迟 %v，响应被缓冲", d)
	}
	if gotHeader != "no-cache" {
		t.Errorf("分路径追加的请求头未送达后端: %q", gotHeader)
	}
}

// TestStaticSiteLocationsUserRoutes 覆盖静态文件站点同时配置按用户分流：命中规则的用户整站转发到规则的后端，
// 分路径后端仍按分路径转发；其余用户的非接口路径返回文件。
func TestStaticSiteLocationsUserRoutes(t *testing.T) {
	root := spaRoot(t)
	api, admin := pathEcho(t, "api"), pathEcho(t, "admin")
	l := Listener{Sites: []Site{{
		Enable: true, Domains: []string{"app.test"}, Type: TypeStatic, Root: root, SPAFallback: true,
		BasicAuth: true, Users: []string{"admin:pw", "bob:pw"},
		Locations:  []Location{{Prefix: "/api/", Targets: []string{api.URL}}},
		UserRoutes: []UserRoute{{Users: []string{"admin"}, Targets: []string{admin.URL}}},
	}}}
	if err := l.Sites[0].validate(false); err != nil {
		t.Fatal(err)
	}
	addr, _ := startRunner(t, l, nil, nil)
	cases := []struct{ user, path, want string }{
		{"bob", "/", "<!doctype html>spa"},
		{"bob", "/api/x", "api|/api/x"},
		{"admin", "/", "admin|/"},
		{"admin", "/api/x", "api|/api/x"},
	}
	for _, c := range cases {
		if _, body := get(t, http.DefaultClient, addr, "app.test", c.path, basicHeader(c.user, "pw")); body != c.want {
			t.Errorf("%s 访问 %s 得到 %q，期望 %q", c.user, c.path, body, c.want)
		}
	}
}

// TestStaticSiteLocationsValidate 覆盖保存校验：静态文件站点的规则必须自带后端；其他非反向代理类型仍不能配置分路径后端；
// 静态文件站点有分路径后端时可以传递身份信息。
func TestStaticSiteLocationsValidate(t *testing.T) {
	root := t.TempDir()
	base := func() Site {
		return Site{Enable: true, Domains: []string{"a.test"}, Type: TypeStatic, Root: root}
	}
	s := base()
	s.Locations = []Location{{Prefix: "/api/", StripPrefix: true}}
	if err := s.validate(false); err == nil || !strings.Contains(err.Error(), "/api/") {
		t.Errorf("静态文件站点的规则未填后端应被拒绝: %v", err)
	}
	s = base()
	s.Locations = []Location{{Prefix: "/api/", Targets: []string{"http://127.0.0.1:8080"}}}
	if err := s.validate(false); err != nil {
		t.Errorf("静态文件站点自带后端的规则应合法: %v", err)
	}
	text := Site{Enable: true, Domains: []string{"a.test"}, Type: TypeText, StatusCode: 200, Locations: []Location{{Prefix: "/api/", Targets: []string{"http://127.0.0.1:8080"}}}}
	if err := text.validate(false); err == nil {
		t.Error("固定文本站点不应允许分路径后端")
	}
	s = base()
	s.BasicAuth, s.Users = true, []string{"u:p"}
	s.IdentityHeaders = []IdentityHeader{{Field: "user", Header: "X-User"}}
	if err := s.validate(false); err == nil {
		t.Error("没有分路径后端的静态文件站点不应允许传递身份信息")
	}
	s.Locations = []Location{{Prefix: "/api/", Targets: []string{"http://127.0.0.1:8080"}}}
	if err := s.validate(false); err != nil {
		t.Errorf("有分路径后端的静态文件站点应允许传递身份信息: %v", err)
	}
}

// TestStaticSiteLocationsRouteMatch 覆盖请求路由试匹配：接口路径显示分路径后端，其余路径显示静态目录；拓扑列出分路径后端。
func TestStaticSiteLocationsRouteMatch(t *testing.T) {
	root := spaRoot(t)
	api := pathEcho(t, "api")
	st, _ := config.Open(t.TempDir())
	m := New(nil, nil)
	if err := m.Init(module.Env{Store: st, Logs: logbuf.New(50, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	port := freePort(t)
	site := Site{Enable: true, Key: "spa", Name: "spa", Domains: []string{"spa.test"}, Type: TypeStatic, Root: root, SPAFallback: true,
		Locations: []Location{{Prefix: "/api/", Targets: []string{api.URL}}}}
	l := Listener{Key: "plain", Name: "plain", Enable: true, ListenIP: "127.0.0.1", Network: "tcp4", Port: port, Sites: []Site{site}}
	if err := l.Validate(); err != nil {
		t.Fatal(err)
	}
	m.cfg.Listeners = []Listener{l}
	if err := m.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Stop() })
	base := "http://spa.test:" + strconv.Itoa(port)
	res, err := m.routeMatch(routeMatchQuery{URL: base + "/api/users", Method: http.MethodGet})
	if err != nil || len(res.Candidates) != 1 {
		t.Fatalf("试匹配失败: %v %+v", err, res)
	}
	if c := res.Candidates[0]; c.Location != "/api/" || !hasStep(c, "location") || hasStep(c, "static") {
		t.Errorf("接口路径应命中分路径后端: %+v", c)
	}
	res, err = m.routeMatch(routeMatchQuery{URL: base + "/dashboard", Method: http.MethodGet})
	if err != nil || len(res.Candidates) != 1 {
		t.Fatalf("试匹配失败: %v %+v", err, res)
	}
	if c := res.Candidates[0]; c.Location != "" || !hasStep(c, "static") {
		t.Errorf("其余路径应按静态文件处理: %+v", c)
	}
	ups := configUpstreams(site)
	if len(ups) != 1 || ups[0].Scope != scopeLocation || ups[0].Match != "/api/" {
		t.Errorf("拓扑应列出静态文件站点的分路径后端: %+v", ups)
	}
	if res := diagBackends(t.Context(), site); len(res) != 1 || res[0].err != nil {
		t.Errorf("站点体检应探测静态文件站点的分路径后端: %+v", res)
	}
}

func hasStep(c RouteMatchListener, code string) bool {
	for _, s := range c.Steps {
		if s.Code == code {
			return true
		}
	}
	return false
}

// TestImportNginxStaticWithProxyLocations 覆盖 issue #216 截图中的写法：location / 为 root + try_files 的单页应用，
// 其余 location 反代接口，导入为带分路径后端的静态文件站点，server 级的超时与 gzip 一并导入。
func TestImportNginxStaticWithProxyLocations(t *testing.T) {
	conf := `server {
	listen 80;
	server_name vue.example.com;
	proxy_connect_timeout 300s;
	proxy_read_timeout 300s;
	client_max_body_size 1024m;
	gzip on;
	location /prod-api/resource/sse {
		proxy_pass http://10.0.0.1:8080/resource/sse;
		proxy_buffering off;
		proxy_set_header Cache-Control 'no-cache';
		proxy_set_header Connection 'keep-alive';
	}
	location /prod-api/ { proxy_pass http://10.0.0.2:6080/; }
	location /_map/ { proxy_pass http://10.0.0.3:8080/; }
	location / {
		root /data/web/dist;
		try_files $uri $uri/ /index.html;
	}
}`
	rep, err := importNginx(conf, nil, nameCerts{})
	if err != nil {
		t.Fatal(err)
	}
	_, pl, s := findSite(rep, "vue.example.com")
	if s == nil || s.Type != TypeStatic || s.Root != "/data/web/dist" || !s.SPAFallback {
		t.Fatalf("应导入为单页应用静态站点: %+v", s)
	}
	got := map[string]Location{}
	for _, l := range s.Locations {
		got[l.Prefix] = l
	}
	if l := got["/prod-api/resource/sse"]; len(l.Targets) != 1 || l.Targets[0] != "http://10.0.0.1:8080/resource/sse/" || !l.StripPrefix {
		t.Errorf("SSE 路径导入错误: %+v", l)
	}
	if l := got["/prod-api/"]; len(l.Targets) != 1 || l.Targets[0] != "http://10.0.0.2:6080" || !l.StripPrefix {
		t.Errorf("/prod-api/ 导入错误: %+v", l)
	}
	if l := got["/_map/"]; len(l.Targets) != 1 || !l.StripPrefix {
		t.Errorf("/_map/ 导入错误: %+v", l)
	}
	if s.Timeouts.Connect != 300 || s.Timeouts.ResponseHeader != 300 {
		t.Errorf("server 级后端超时未导入: %+v", s.Timeouts)
	}
	if !s.Compress {
		t.Errorf("gzip 未导入")
	}
	for _, w := range pl.Warnings {
		if strings.Contains(w, "proxy_pass 未导入") {
			t.Errorf("不应再提示 proxy_pass 未导入: %v", pl.Warnings)
		}
	}
	// 导入结果能通过保存校验（静态目录在本机不存在时只校验分路径部分）
	if err := s.validateLocations(); err != nil {
		t.Errorf("导入结果校验失败: %v", err)
	}
}

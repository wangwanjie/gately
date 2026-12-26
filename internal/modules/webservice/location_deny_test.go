package webservice

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/webprobe"
)

// denySite 建一个带三种拒绝方式的反向代理站点，hits 统计到达后端的请求数。
func denySite(t *testing.T, hits *atomic.Int64) Site {
	t.Helper()
	b := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte("backend|" + r.URL.Path))
	}))
	t.Cleanup(b.Close)
	return Site{
		Key: "s1", Enable: true, Domains: []string{"app.test"}, Type: TypeProxy, Targets: []string{b.URL},
		Locations: []Location{
			{Prefix: "/login", Deny: "404"},
			{Prefix: "/admin/", Deny: "403"},
			{Prefix: "/admin/public", Targets: []string{b.URL}},
			{Prefix: "/drop", Deny: "close"},
		},
	}
}

// expectClosed 断言请求没有得到任何响应。
func expectClosed(t *testing.T, addr, path string, hdr map[string]string) {
	t.Helper()
	req, _ := http.NewRequest("GET", "http://"+addr+path, nil)
	req.Host = "app.test"
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err == nil {
		resp.Body.Close()
		t.Fatalf("%s 应断开连接，实际得到 %d", path, resp.StatusCode)
	}
}

// TestLocationDeny 覆盖 issue #222：命中拒绝规则的路径返回错误页或断开连接，不连接后端、不累积后端错误；
// 路径按段匹配并先规范化，更长前缀的后端规则仍然优先。缓存与压缩开启时行为相同。
func TestLocationDeny(t *testing.T) {
	for _, extra := range []bool{false, true} {
		var hits atomic.Int64
		s := denySite(t, &hits)
		s.Compress = extra
		s.Cache = CacheConfig{Enable: extra, TTL: 60}
		l := Listener{Key: "l1", Sites: []Site{s}}
		if err := l.Sites[0].validate(false); err != nil {
			t.Fatal(err)
		}
		addr, run := startRunner(t, l, nil, nil)
		for _, c := range []struct {
			path string
			code int
		}{
			{"/login", 404}, {"/login/", 404}, {"/login/x?a=1", 404}, {"//login", 404}, {"/x/../login", 404}, {"/%6cogin", 404},
			{"/admin", 403}, {"/admin/users", 403},
		} {
			resp, body := get(t, http.DefaultClient, addr, "app.test", c.path, map[string]string{"Accept": "text/html"})
			if resp.StatusCode != c.code || !strings.Contains(body, "<html") {
				t.Errorf("%s 得到 %d %.60q，期望 %d 的错误页", c.path, resp.StatusCode, body, c.code)
			}
		}
		expectClosed(t, addr, "/drop/x", nil)
		if n := hits.Load(); n != 0 {
			t.Errorf("被拒绝的请求到达了后端 %d 次", n)
		}
		for _, p := range []string{"/", "/loginx", "/admin/public/a", "/dropx"} {
			if resp, body := get(t, http.DefaultClient, addr, "app.test", p, nil); resp.StatusCode != 200 || body != "backend|"+p {
				t.Errorf("%s 得到 %d %q，应转发到后端", p, resp.StatusCode, body)
			}
		}
		for _, u := range siteOf(run).upstreamStatus() {
			if !u.Healthy {
				t.Errorf("后端状态受拒绝规则影响: %+v", u)
			}
		}
	}
}

// TestLocationDenyRewriteAndUserRoutes 覆盖：重写到被拒绝路径的请求同样被拒绝；按用户分流的用户也不例外；
// 静态文件站点只有拒绝规则时无需后端。
func TestLocationDenyRewriteAndUserRoutes(t *testing.T) {
	var hits atomic.Int64
	s := denySite(t, &hits)
	user := pathEcho(t, "user")
	s.Rewrites = []Rewrite{{Pattern: "^/signin$", To: "/login"}}
	s.BasicAuth, s.Users = true, []string{"bob:pw"}
	s.UserRoutes = []UserRoute{{Users: []string{"bob"}, Targets: []string{user.URL}}}
	if err := s.validate(false); err != nil {
		t.Fatal(err)
	}
	addr, _ := startRunner(t, Listener{Sites: []Site{s}}, nil, nil)
	for path, code := range map[string]int{"/login": 404, "/signin": 404, "/admin/x": 403, "/ok": 200} {
		if resp, body := get(t, http.DefaultClient, addr, "app.test", path, basicHeader("bob", "pw")); resp.StatusCode != code {
			t.Errorf("%s 得到 %d %q，期望 %d", path, resp.StatusCode, body, code)
		}
	}
	expectClosed(t, addr, "/drop", basicHeader("bob", "pw"))

	st := Site{Enable: true, Domains: []string{"app.test"}, Type: TypeStatic, Root: spaRoot(t), SPAFallback: true,
		Locations: []Location{{Prefix: "/login", Deny: "404"}}}
	if err := st.validate(false); err != nil {
		t.Fatal(err)
	}
	addr, _ = startRunner(t, Listener{Sites: []Site{st}}, nil, nil)
	if resp, _ := get(t, http.DefaultClient, addr, "app.test", "/login", nil); resp.StatusCode != 404 {
		t.Errorf("静态站点 /login 得到 %d", resp.StatusCode)
	}
	if resp, _ := get(t, http.DefaultClient, addr, "app.test", "/user", nil); resp.StatusCode != 200 {
		t.Errorf("静态站点 /user 得到 %d", resp.StatusCode)
	}
}

// TestLocationDenyProbeReport 验证拒绝的请求按 403 上报入侵防护，普通访客不会因此被按 404 扫描计数。
func TestLocationDenyProbeReport(t *testing.T) {
	var mu sync.Mutex
	got := map[string]int{}
	webprobe.SetHandler(func(h webprobe.Hit) {
		mu.Lock()
		got[h.Path] = h.Status
		mu.Unlock()
	})
	t.Cleanup(func() { webprobe.SetHandler(nil) })
	var hits atomic.Int64
	addr, _ := startRunner(t, Listener{Sites: []Site{denySite(t, &hits)}}, nil, nil)
	get(t, http.DefaultClient, addr, "app.test", "/login", nil)
	expectClosed(t, addr, "/drop", nil)
	for i := 0; i < 200; i++ {
		mu.Lock()
		n := len(got)
		mu.Unlock()
		if n >= 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if got["/login"] != 403 || got["/drop"] != 403 {
		t.Fatalf("上报的状态码不符: %v", got)
	}
}

// TestLocationDenyValidate 覆盖保存校验：无效的拒绝方式被拒；设置拒绝后清空其余字段；未设置时不写入配置。
func TestLocationDenyValidate(t *testing.T) {
	h2c := true
	s := Site{Enable: true, Domains: []string{"app.test"}, Type: TypeProxy, Targets: []string{"http://127.0.0.1:1"},
		Locations: []Location{{Prefix: " /login ", Deny: "404", Targets: []string{"http://127.0.0.1:2"}, StripPrefix: true, RequestHeaders: []string{"X-A: 1"}, UpstreamH2C: &h2c}}}
	if err := s.validate(false); err != nil {
		t.Fatal(err)
	}
	l := s.Locations[0]
	if l.Prefix != "/login" || l.Deny != "404" || len(l.Targets) != 0 || len(l.RequestHeaders) != 0 || l.StripPrefix || l.UpstreamH2C != nil {
		t.Errorf("拒绝规则应清空其余字段: %+v", l)
	}
	s.Locations = []Location{{Prefix: "/login", Deny: "500"}}
	if err := s.validate(false); err == nil {
		t.Error("无效的拒绝方式应被拒绝")
	}
	if b, _ := json.Marshal(Location{Prefix: "/a"}); strings.Contains(string(b), "deny") {
		t.Errorf("未设置时不应写入 deny: %s", b)
	}
}

// 后端忽略 ; 参数或把 \ 当作 / 时会到达的被拒绝路径同样拒绝；其他带分号的路径不受影响。
func TestLocationDenyLoosePath(t *testing.T) {
	locs := []*locationHandler{{prefix: "/admin/public"}, {prefix: "/admin", deny: "403"}, {prefix: "/api"}}
	for p, want := range map[string]string{
		"/admin;x": "/admin", "/x/..;/admin": "/admin", "/admin\\x": "/admin", "/;a/admin/b": "/admin",
		"/admin/public;x": "/admin", "/admin/public/a;b": "/admin/public", "/api;v=1/x": "", "/api/a;b": "/api", "/other;admin": "",
	} {
		got := ""
		if l := matchLocation(locs, p); l != nil {
			got = l.prefix
		}
		if got != want {
			t.Errorf("%s 命中 %q，应为 %q", p, got, want)
		}
	}
}

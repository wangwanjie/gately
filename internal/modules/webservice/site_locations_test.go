package webservice

import (
	"net/http"
	"strings"
	"testing"
)

// navPanelSite 返回以导航面板为主体、/calibre 转到后端的站点（#237 的典型配置）。
func navPanelSite(target string) Site {
	return Site{Enable: true, Key: "nav", Name: "nav", Domains: []string{"nav.test"}, Type: TypePanel, Panel: "p1",
		Locations: []Location{{Prefix: "/calibre", Targets: []string{target}}, {Prefix: "/secret", Deny: "403"}}}
}

// TestPanelSiteLocations 覆盖 #237：导航面板站点的根路径显示面板，分路径规则命中的路径转到各自的后端或拒绝，其余路径仍为 404。
func TestPanelSiteLocations(t *testing.T) {
	app := pathEcho(t, "calibre")
	addr, r := startRunner(t, Listener{Sites: []Site{navPanelSite(app.URL)}}, nil, nil)
	r.auth.panels.set([]Panel{{Key: "p1", Name: "家里", Title: "家里的导航", Enable: true, Links: []PanelLink{{Name: "书库", URL: "https://{host}/calibre"}}}})
	cases := []struct {
		path, want string
		code       int
	}{
		{"/", "家里的导航", 200},
		{"/calibre", "calibre|/calibre", 200},
		{"/calibre/book/1?x=1", "calibre|/calibre/book/1?x=1", 200},
		{"/calibrex", "", 404},
		{"/secret/a", "", 403},
		{panelHomePath + homeManifest, "start_url", 200},
	}
	for _, c := range cases {
		resp, body := get(t, http.DefaultClient, addr, "nav.test", c.path, nil)
		if resp.StatusCode != c.code || !strings.Contains(body, c.want) {
			t.Errorf("%s 得到 %d %.80q，期望 %d %q", c.path, resp.StatusCode, body, c.code, c.want)
		}
	}
}

// TestPanelSiteLocationsAuth 覆盖站点认证同时保护面板与分路径后端，按用户分流的用户仍走分路径规则。
func TestPanelSiteLocationsAuth(t *testing.T) {
	app, admin := pathEcho(t, "calibre"), pathEcho(t, "admin")
	s := navPanelSite(app.URL)
	s.BasicAuth, s.Users = true, []string{"admin:pw", "bob:pw"}
	s.UserRoutes = []UserRoute{{Users: []string{"admin"}, Targets: []string{admin.URL}}}
	addr, r := startRunner(t, Listener{Sites: []Site{s}}, nil, nil)
	r.auth.panels.set([]Panel{{Key: "p1", Name: "家里", Title: "家里的导航", Enable: true}})
	for _, p := range []string{"/", "/calibre", "/secret"} {
		if resp, _ := get(t, http.DefaultClient, addr, "nav.test", p, nil); resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("未登录访问 %s 得到 %d，应要求认证", p, resp.StatusCode)
		}
	}
	for _, c := range []struct{ user, path, want string }{
		{"bob", "/", "家里的导航"},
		{"bob", "/calibre", "calibre|/calibre"},
		{"admin", "/", "admin|/"},
		{"admin", "/calibre", "calibre|/calibre"},
	} {
		if _, body := get(t, http.DefaultClient, addr, "nav.test", c.path, basicHeader(c.user, "pw")); !strings.Contains(body, c.want) {
			t.Errorf("%s 访问 %s 得到 %.80q，期望 %q", c.user, c.path, body, c.want)
		}
	}
}

// TestContentSiteLocations 覆盖重定向与固定文本站点的分路径后端：命中规则的路径转发，其余路径按站点类型处理。
func TestContentSiteLocations(t *testing.T) {
	app := pathEcho(t, "app")
	locs := []Location{{Prefix: "/api/", Targets: []string{app.URL}, StripPrefix: true}}
	addr, _ := startRunner(t, Listener{Sites: []Site{
		{Enable: true, Domains: []string{"r.test"}, Type: TypeRedirect, RedirectTo: "https://new.test", RedirectCode: 302, Compress: true, Locations: locs},
		{Enable: true, Domains: []string{"t.test"}, Type: TypeText, Text: "hello", Locations: locs},
	}}, nil, nil)
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if resp, _ := get(t, noFollow, addr, "r.test", "/x", nil); resp.StatusCode != 302 || resp.Header.Get("Location") != "https://new.test" {
		t.Errorf("重定向站点的其余路径应跳转: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
	if _, body := get(t, http.DefaultClient, addr, "t.test", "/x", nil); body != "hello" {
		t.Errorf("固定文本站点的其余路径应返回文本: %q", body)
	}
	for _, host := range []string{"r.test", "t.test"} {
		if _, body := get(t, noFollow, addr, host, "/api/x", nil); body != "app|/x" {
			t.Errorf("%s 的 /api/x 应转发到后端: %q", host, body)
		}
	}
}

// TestSiteLocationsTypes 覆盖保存校验：断开连接以外的类型都可配置分路径规则，非反向代理站点的转发规则必须自带后端；
// 体检、维护计划与拓扑都把这些后端计入。
func TestSiteLocationsTypes(t *testing.T) {
	root := t.TempDir()
	mk := func(typ string) Site {
		return Site{Enable: true, Domains: []string{"a.test"}, Type: typ, Root: root, Panel: "p1", RedirectTo: "https://b.test", Text: "x",
			Locations: []Location{{Prefix: "/api/", Targets: []string{"http://127.0.0.1:1"}}}}
	}
	for _, typ := range []string{TypeStatic, TypePanel, TypeRedirect, TypeText} {
		s := mk(typ)
		if err := s.validate(false); err != nil {
			t.Errorf("%s 站点应允许分路径后端: %v", typ, err)
		}
		if b := siteBackends(&s); len(b) != 1 {
			t.Errorf("%s 站点的维护计划应计入分路径后端: %v", typ, b)
		}
		if ups := configUpstreams(s); len(ups) != 1 || ups[0].Match != "/api/" {
			t.Errorf("%s 站点的拓扑应列出分路径后端: %+v", typ, ups)
		}
		if res := diagBackends(t.Context(), s, ""); len(res) != 1 {
			t.Errorf("%s 站点的体检应探测分路径后端: %+v", typ, res)
		}
		s.Locations = []Location{{Prefix: "/api/", StripPrefix: true}}
		if err := s.validate(false); err == nil || !strings.Contains(err.Error(), "/api/") {
			t.Errorf("%s 站点的规则未填后端应被拒绝: %v", typ, err)
		}
	}
	s := mk(TypeClose)
	if err := s.validateLocations(); err == nil {
		t.Error("断开连接站点不应允许分路径规则")
	}
}

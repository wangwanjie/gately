package webservice

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

var noFollowClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// contentSite 返回反向代理站点，各种直接输出内容的处理方式都挂在自己的路径下（#237）。
func contentSite(t *testing.T, target string) Site {
	t.Helper()
	root := spaRoot(t)
	if err := os.WriteFile(filepath.Join(root, "assets", "a b.txt"), []byte("space"), 0o644); err != nil {
		t.Fatal(err)
	}
	return Site{Enable: true, Key: "s", Name: "s", Domains: []string{"mix.test"}, Type: TypeProxy, Targets: []string{target},
		ResponseHeaders: []string{"X-Extra: 1"},
		Locations: []Location{
			{Prefix: "/nav", LocationContent: LocationContent{Action: TypePanel, Panel: "p1"}},
			{Prefix: "/old/", LocationContent: LocationContent{Action: TypeRedirect, RedirectTo: "https://new.test/home"}},
			{Prefix: "/blog", StripPrefix: true, LocationContent: LocationContent{Action: TypeRedirect, RedirectTo: "https://blog.test", RedirectCode: 301, KeepPath: true}},
			{Prefix: "/files", LocationContent: LocationContent{Action: TypeStatic, Root: root}},
			{Prefix: "/app/", LocationContent: LocationContent{Action: TypeStatic, Root: root, SPAFallback: true}},
			{Prefix: "/ping", LocationContent: LocationContent{Action: TypeText, Text: "pong {path}", StatusCode: 202}},
			{Prefix: "/gone", Deny: "close"},
		}}
}

func contentPanels() []Panel {
	return []Panel{{Key: "p1", Name: "家里", Title: "家里的导航", Enable: true, Background: pngIcon,
		Links: []PanelLink{{Name: "NAS", URL: "https://nas.example.com"}, {Name: "私有", URL: "https://private.example.com", AuthOnly: true}}}}
}

// TestLocationContent 覆盖反向代理站点的各种分路径内容：面板、重定向、静态文件、固定文本，其余路径仍转发到后端。
func TestLocationContent(t *testing.T) {
	app := pathEcho(t, "app")
	addr, r := startRunner(t, Listener{Sites: []Site{contentSite(t, app.URL)}}, nil, nil)
	r.auth.panels.set(contentPanels())
	cases := []struct {
		path, want, location string
		code                 int
	}{
		{"/", "app|/", "", 200},
		{"/navx", "app|/navx", "", 200},
		{"/nav", "家里的导航", "", 200},
		{"/nav/", "家里的导航", "", 200},
		{"/nav/index.html", "家里的导航", "", 200},
		{"/nav/other", "", "", 404},
		{"/nav?net=lan", "", "/nav", 303},
		// 双斜杠开头不输出面板，否则切换内外网时会跳到别的主机
		{"//nav?net=lan", "", "", 404},
		{"/old/x/y?q=1", "", "https://new.test/home", 302},
		{"/blog/post/1?q=1", "", "https://blog.test/post/1?q=1", 301},
		{"/blog", "", "https://blog.test/", 301},
		// 不带斜杠时补上，页面中的相对地址才会落在该路径下；查询串保留
		{"/files?x=1", "", "./files/?x=1", 301},
		{"/files/", "<!doctype html>spa", "", 200},
		{"/files/assets/app.js", "console.log(1)", "", 200},
		{"/files/assets/a%20b.txt", "space", "", 200},
		{"/files/assets", "", "assets/", 301},
		{"/files/assets/", "", "", 404},
		{"/files/missing", "", "", 404},
		{"/files/../../../../etc/passwd", "app|", "", 200},
		{"/files/..%2f..%2f..%2fetc%2fpasswd", "app|", "", 200},
		{"/app/user/1", "<!doctype html>spa", "", 200},
		{"/ping/a", "pong /ping/a", "", 202},
	}
	for _, c := range cases {
		resp, body := get(t, noFollowClient, addr, "mix.test", c.path, map[string]string{"Accept": "*/*"})
		if resp.StatusCode != c.code || !strings.Contains(body, c.want) || (c.location != "" && resp.Header.Get("Location") != c.location) {
			t.Errorf("%s 得到 %d %q %.80q，期望 %d %q %q", c.path, resp.StatusCode, resp.Header.Get("Location"), body, c.code, c.location, c.want)
		}
		if c.code < 300 && resp.Header.Get("X-Extra") != "1" {
			t.Errorf("%s 应带站点的响应头", c.path)
		}
	}
	req, _ := http.NewRequest("GET", "http://"+addr+"/gone", nil)
	req.Host = "mix.test"
	if resp, err := noFollowClient.Do(req); err == nil {
		resp.Body.Close()
		t.Errorf("/gone 应断开连接，得到 %d", resp.StatusCode)
	}
}

// TestLocationPanelAssets 覆盖面板不在根路径时的背景图片、主屏幕图标与 manifest：地址都在该路径之下且能取到。
func TestLocationPanelAssets(t *testing.T) {
	app := pathEcho(t, "app")
	addr, r := startRunner(t, Listener{Sites: []Site{contentSite(t, app.URL)}}, nil, nil)
	r.auth.panels.set(contentPanels())
	_, page := get(t, http.DefaultClient, addr, "mix.test", "/nav", nil)
	urls := regexp.MustCompile(`"(/[^"]*__gately_panel/[^"]*)"`).FindAllStringSubmatch(page, -1)
	if len(urls) < 3 {
		t.Fatalf("页面应引用背景、图标与 manifest: %v", urls)
	}
	for _, u := range urls {
		if !strings.HasPrefix(u[1], "/nav/__gately_panel/") {
			t.Errorf("资源地址应在 /nav 之下: %s", u[1])
			continue
		}
		if resp, _ := get(t, http.DefaultClient, addr, "mix.test", u[1], nil); resp.StatusCode != 200 {
			t.Errorf("%s 得到 %d", u[1], resp.StatusCode)
		}
	}
	_, mf := get(t, http.DefaultClient, addr, "mix.test", "/nav"+panelHomePath+homeManifest, nil)
	if !strings.Contains(mf, `"start_url":"/nav/"`) || !strings.Contains(mf, `"/nav/__gately_panel/`) {
		t.Errorf("manifest 应以 /nav/ 为起始地址: %s", mf)
	}
	// 根路径不是面板，保留路径照常交给后端
	if _, body := get(t, http.DefaultClient, addr, "mix.test", panelHomePath+homeManifest, nil); !strings.HasPrefix(body, "app|") {
		t.Errorf("根路径下的保留路径应转发到后端: %q", body)
	}
}

// TestLocationContentAuth 覆盖站点认证对分路径内容生效：未登录要求认证，按用户分流的用户同样看到这些内容，
// 免认证的面板只对已登录访客显示“登录后可见”的链接，登录入口带回面板所在路径。
func TestLocationContentAuth(t *testing.T) {
	app, admin := pathEcho(t, "app"), pathEcho(t, "admin")
	s := contentSite(t, app.URL)
	s.BasicAuth, s.Users = true, []string{"admin:pw", "bob:pw"}
	s.UserRoutes = []UserRoute{{Users: []string{"admin"}, Targets: []string{admin.URL}}}
	addr, r := startRunner(t, Listener{Sites: []Site{s}}, nil, nil)
	r.auth.panels.set(contentPanels())
	for _, p := range []string{"/nav", "/old/", "/files/", "/ping", "/nav/__gately_panel/bg"} {
		if resp, _ := get(t, noFollowClient, addr, "mix.test", p, nil); resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("未登录访问 %s 得到 %d，应要求认证", p, resp.StatusCode)
		}
	}
	for _, c := range []struct{ user, path, want string }{
		{"bob", "/nav", "private.example.com"},
		{"admin", "/nav", "private.example.com"},
		{"admin", "/ping", "pong /ping"},
		{"admin", "/x", "admin|/x"},
	} {
		if _, body := get(t, http.DefaultClient, addr, "mix.test", c.path, basicHeader(c.user, "pw")); !strings.Contains(body, c.want) {
			t.Errorf("%s 访问 %s 应包含 %q: %.80q", c.user, c.path, c.want, body)
		}
	}

	s = contentSite(t, app.URL)
	s.WebAuth, s.Users = true, []string{"bob:pw"}
	s.Rules = []PathRule{{Prefix: "/nav", Auth: "off"}}
	addr, r = startRunner(t, Listener{Sites: []Site{s}}, nil, nil)
	r.auth.panels.set(contentPanels())
	_, body := get(t, noFollowClient, addr, "mix.test", "/nav", nil)
	if strings.Contains(body, "private.example.com") || !strings.Contains(body, "login?next=%2Fnav%2F") {
		t.Error("未登录访客不应看到私有链接，登录后应回到 /nav/")
	}
}

// TestLocationContentCache 覆盖开启响应缓存的站点：分路径内容不进缓存，静态文件改动后立即生效；后端响应照常缓存。
func TestLocationContentCache(t *testing.T) {
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "app")
	}))
	t.Cleanup(app.Close)
	s := contentSite(t, app.URL)
	s.Cache = CacheConfig{Enable: true, TTL: 60}
	file := filepath.Join(s.Locations[3].Root, "assets", "app.js")
	addr, _ := startRunner(t, Listener{Sites: []Site{s}}, nil, nil)
	for _, want := range []string{"one", "two"} {
		if err := os.WriteFile(file, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		resp, body := get(t, http.DefaultClient, addr, "mix.test", "/files/assets/app.js", nil)
		if body != want || resp.Header.Get("X-Cache") != "" {
			t.Errorf("静态文件应为 %q 且不经缓存: %q %q", want, body, resp.Header.Get("X-Cache"))
		}
	}
	get(t, http.DefaultClient, addr, "mix.test", "/x", nil)
	if resp, _ := get(t, http.DefaultClient, addr, "mix.test", "/x", nil); resp.Header.Get("X-Cache") != "HIT" {
		t.Errorf("后端响应应照常缓存: %q", resp.Header.Get("X-Cache"))
	}
}

// TestLocationContentValidate 覆盖保存校验：各处理方式按同类型站点的规则校验并补默认值，只保留用到的字段。
func TestLocationContentValidate(t *testing.T) {
	mk := func(l Location) (Location, error) {
		l.Prefix = "/p"
		s := Site{Enable: true, Domains: []string{"a.test"}, Type: TypeProxy, Targets: []string{"http://127.0.0.1:1"}, Locations: []Location{l}}
		err := s.validate(false)
		return s.Locations[0], err
	}
	bad := map[string]LocationContent{
		"未知方式":      {Action: "proxy"},
		"断开连接写在方式里": {Action: TypeClose},
		"没选面板":      {Action: TypePanel},
		"地址不完整":     {Action: TypeRedirect, RedirectTo: "/x"},
		"跳转状态码":     {Action: TypeRedirect, RedirectTo: "https://b.test", RedirectCode: 200},
		"相对目录":      {Action: TypeStatic, Root: "www"},
		"404 页面越界":  {Action: TypeStatic, Root: t.TempDir(), NotFoundPage: "../x"},
		"文本状态码":     {Action: TypeText, StatusCode: 99},
	}
	for name, c := range bad {
		if _, err := mk(Location{LocationContent: c}); err == nil || !strings.Contains(err.Error(), "/p") {
			t.Errorf("%s 应被拒绝并指出路径: %v", name, err)
		}
	}
	got, err := mk(Location{Targets: []string{"http://127.0.0.1:2"}, RequestHeaders: []string{"A: 1"}, StripPrefix: true,
		LocationContent: LocationContent{Action: TypeText, Text: "x", Panel: "p1", Root: "/x", RedirectTo: "https://b.test"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.StatusCode != 200 || got.ContentType == "" || got.Panel != "" || got.Root != "" || got.RedirectTo != "" || len(got.Targets) != 0 || len(got.RequestHeaders) != 0 || got.StripPrefix {
		t.Errorf("应补默认值并清空不用的字段: %+v", got)
	}
	// 转发与拒绝的规则清空内容字段
	got, err = mk(Location{Targets: []string{"http://127.0.0.1:2"}, LocationContent: LocationContent{Panel: "p1", Text: "x"}})
	if err != nil || got.LocationContent != (LocationContent{}) {
		t.Errorf("转发规则不应保留内容字段: %+v %v", got, err)
	}
	got, err = mk(Location{Deny: "404", LocationContent: LocationContent{Action: TypePanel, Panel: "p1"}})
	if err != nil || got.LocationContent != (LocationContent{}) {
		t.Errorf("拒绝规则不应保留内容字段: %+v %v", got, err)
	}
}

// TestLocationPanelRefs 覆盖分路径规则引用的面板：不存在时拒绝保存，仍被引用时不能删除。
func TestLocationPanelRefs(t *testing.T) {
	m := newDiagModule(t, nil)
	m.cfg.Panels = contentPanels()
	s := contentSite(t, "http://127.0.0.1:1")
	l := Listener{Key: "l1", Name: "l1", Sites: []Site{s}}
	if err := m.checkPanelRefsLocked(&l); err != nil {
		t.Fatal(err)
	}
	m.cfg.Listeners = []Listener{l}
	if u := m.panelUsersLocked("p1"); len(u) != 1 {
		t.Errorf("面板的引用应包含分路径规则所在的站点: %v", u)
	}
	l.Sites[0].Locations[0].Panel = "missing"
	if err := m.checkPanelRefsLocked(&l); err == nil {
		t.Error("分路径规则引用不存在的面板应被拒绝")
	}
	l.Sites[0].Type = TypeClose
	if err := m.checkPanelRefsLocked(&l); err != nil {
		t.Errorf("断开连接站点残留的规则不生效，不应检查: %v", err)
	}
}

// TestLocationContentTopology 覆盖拓扑、试匹配与体检：每条直接处理的路径是一个节点，带去向、请求数、流量与访客地址，热更新后沿用计数。
func TestLocationContentTopology(t *testing.T) {
	app := pathEcho(t, "app")
	m := newDiagModule(t, nil)
	m.cfg.Panels = contentPanels()
	m.auth.panels.set(m.cfg.Panels)
	s := contentSite(t, app.URL)
	l := Listener{Key: "l1", Enable: true, ListenIP: "127.0.0.1", Network: "tcp4", Port: freePort(t), Sites: []Site{s}}
	if err := l.Validate(); err != nil {
		t.Fatal(err)
	}
	paths := func() map[string]TopoPath {
		out := map[string]TopoPath{}
		for _, p := range m.topology(time.Now().Unix()+1, "", netip.Addr{}, rateAvgWindow).Listeners[0].Sites[0].Paths {
			out[p.Prefix] = p
		}
		return out
	}
	// 未运行时按配置列出
	m.cfg.Listeners = []Listener{l}
	if p := paths(); len(p) != 7 || p["/nav"].Target != "家里" || p["/nav"].Kind != TypePanel || p["/gone"].Kind != "close" || p["/ping"].Target != "202" || p["/old/"].Target != "https://new.test/home" {
		t.Fatalf("应列出全部直接处理的路径: %+v", p)
	}
	if err := m.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Stop() })
	h := m.runners["l1"].current().sites[0]
	for range 3 {
		if w := panelGetHost(h, "mix.test", "/nav"); w.Code != 200 {
			t.Fatalf("面板 %d", w.Code)
		}
	}
	p := paths()["/nav"]
	if p.Requests != 3 || p.Bytes == 0 || p.Rate.QPS60 == 0 || p.ID != "p:l1/s/0" {
		t.Errorf("面板路径的统计不对: %+v", p)
	}
	v := m.topology(time.Now().Unix()+1, p.ID, netip.Addr{}, rateAvgWindow)
	if len(v.Series) != rateSeriesSeconds || len(v.IPs) != 1 || !strings.Contains(strings.Join(v.IPs[0].Nodes, ","), p.ID) {
		t.Errorf("应返回该路径的曲线与访客地址: %d %+v", len(v.Series), v.IPs)
	}
	if n, _, ok := topoNodeStat(&v, p.ID); !ok || n != 3 {
		t.Errorf("回放曲线应能取到路径节点: %d %v", n, ok)
	}
	nh, err := buildSiteHandler(h.site, testLogs().Logger("t"), m.auth, nil, h)
	if err != nil {
		t.Fatal(err)
	}
	nh.inherit(h)
	if st := matchLocation(nh.locations, "/nav").stats; st.requests.Load() != 3 {
		t.Errorf("热更新后应沿用计数: %d", st.requests.Load())
	}

	base := "http://mix.test:" + strconv.Itoa(l.Port)
	for path, steps := range map[string][]string{
		"/nav":    {"locationContent", "panel"},
		"/ping":   {"locationContent", "text"},
		"/files/": {"locationContent", "static"},
		"/blog/x": {"locationContent", "redirect"},
	} {
		res, err := m.routeMatch(routeMatchQuery{URL: base + path, Method: http.MethodGet})
		if err != nil || len(res.Candidates) != 1 {
			t.Fatalf("试匹配 %s 失败: %v", path, err)
		}
		for _, st := range steps {
			if !hasStep(res.Candidates[0], st) {
				t.Errorf("%s 缺少步骤 %s: %+v", path, st, res.Candidates[0].Steps)
			}
		}
		if path == "/blog/x" && res.Candidates[0].RedirectTo != "https://blog.test/x" {
			t.Errorf("试匹配的跳转地址应与运行时一致: %s", res.Candidates[0].RedirectTo)
		}
	}

	bad := s
	bad.Locations = []Location{{Prefix: "/f", LocationContent: LocationContent{Action: TypeStatic, Root: "/nonexistent-i237"}}}
	c := diagBackend(diagTarget{site: bad}, nil, siteReply{})
	found := false
	for _, e := range c.Evidence {
		found = found || e.Code == "backend.staticMissing"
	}
	if !found {
		t.Errorf("体检应指出分路径的静态目录不存在: %+v", c.Evidence)
	}
}

func panelGetHost(h http.Handler, host, path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", "http://"+host+path, nil)
	r.Host, r.RemoteAddr = host, "203.0.113.9:1"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

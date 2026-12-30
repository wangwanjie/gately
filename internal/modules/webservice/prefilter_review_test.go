package webservice

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/webprobe"
)

// preFilterSite 返回启用了请求快筛的测试站点处理器。
func preFilterSite(t *testing.T, p PreFilter, mod func(*Site)) *siteHandler {
	t.Helper()
	p.Enable = true
	if err := p.normalizeAndValidate(); err != nil {
		t.Fatal(err)
	}
	return filesTestSite(func(s *Site) {
		s.PreFilter = p
		if mod != nil {
			mod(s)
		}
	})
}

// preFilterDo 发出一次请求并返回状态码。
func preFilterDo(h *siteHandler, method, target string, hdr map[string]string) int {
	r := httptest.NewRequest(method, "http://a.test"+target, nil)
	r.RemoteAddr = "203.0.113.9:1000"
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}

func requireHeader(path string, names ...string) PreFilter {
	return PreFilter{HeaderRules: []HeaderCheckRule{{Path: path, RequiredHeaders: names}}}
}

// TestPreFilterCORSPreflight 验证浏览器的跨域预检不受必带请求头规则限制：预检不会带自定义请求头，
// 拦下后跨域页面即使正确设置了请求头也无法访问接口。普通 OPTIONS 与其余规则仍照常生效。
func TestPreFilterCORSPreflight(t *testing.T) {
	p := requireHeader("/api", "X-Client-Id")
	p.DenyPaths = []string{"/api/secret"}
	h := preFilterSite(t, p, func(s *Site) { s.CORS = true })
	pre := map[string]string{"Origin": "https://b.test", "Access-Control-Request-Method": "POST", "Access-Control-Request-Headers": "x-client-id"}
	if code := preFilterDo(h, http.MethodOptions, "/api/ping", pre); code != http.StatusNoContent {
		t.Errorf("跨域预检应放行并返回 204，得到 %d", code)
	}
	if code := preFilterDo(h, http.MethodOptions, "/api/ping", nil); code != http.StatusForbidden {
		t.Errorf("普通 OPTIONS 缺少请求头应 403，得到 %d", code)
	}
	if code := preFilterDo(h, http.MethodPost, "/api/ping", pre); code != http.StatusForbidden {
		t.Errorf("非 OPTIONS 不能冒充预检，得到 %d", code)
	}
	if code := preFilterDo(h, http.MethodOptions, "/api/secret", pre); code != http.StatusForbidden {
		t.Errorf("预检仍受禁止路径限制，得到 %d", code)
	}
}

// TestPreFilterLoginPath 验证网页认证的登录路径不受必带请求头规则限制，否则规则写在 / 时登录页打不开。
func TestPreFilterLoginPath(t *testing.T) {
	h := preFilterSite(t, requireHeader("/", "X-Client-Id"), func(s *Site) { s.WebAuth = true })
	if code := preFilterDo(h, http.MethodGet, authPath+"/login", nil); code == http.StatusForbidden {
		t.Error("登录页不应被必带请求头规则拦截")
	}
	if code := preFilterDo(h, http.MethodGet, "/x", nil); code != http.StatusForbidden {
		t.Errorf("其余路径仍应校验，得到 %d", code)
	}
	// 没有启用网页认证的站点上，这个路径会转发到后端，不能成为绕过入口
	h = preFilterSite(t, requireHeader("/", "X-Client-Id"), nil)
	if code := preFilterDo(h, http.MethodGet, authPath+"/login", nil); code != http.StatusForbidden {
		t.Errorf("未启用网页认证时应照常校验，得到 %d", code)
	}
}

// TestPreFilterHostHeader 验证必带 Host 时按请求的 Host 判断：net/http 会把它从 Header 中移走，直接读取恒为空。
func TestPreFilterHostHeader(t *testing.T) {
	h := preFilterSite(t, requireHeader("/api", "Host"), nil)
	if code := preFilterDo(h, http.MethodGet, "/api/ping", nil); code == http.StatusForbidden {
		t.Error("请求带有 Host，不应拦截")
	}
	for _, name := range []string{"Transfer-Encoding", "trailer"} {
		p := requireHeader("/api", name)
		p.Enable = true
		if p.normalizeAndValidate() == nil {
			t.Errorf("%s 由服务端处理、规则中读不到，应拒绝保存", name)
		}
	}
}

// TestPreFilterDisabledDraft 验证停用时保留的草稿不阻止保存站点，启用时才校验。
func TestPreFilterDisabledDraft(t *testing.T) {
	p := PreFilter{DenyPaths: []string{"env"}, HeaderRules: []HeaderCheckRule{{Path: "/api"}}}
	if err := p.normalizeAndValidate(); err != nil {
		t.Errorf("停用时不应校验草稿: %v", err)
	}
	p.Enable = true
	if p.normalizeAndValidate() == nil {
		t.Error("启用时应校验")
	}
}

// TestPreFilterExemptMethodsAlone 验证只填豁免方法、没有豁免路径时报错：这样的设置不会生效。
func TestPreFilterExemptMethodsAlone(t *testing.T) {
	p := requireHeader("/api", "X-Client-Id")
	p.Enable = true
	p.HeaderRules[0].ExemptMethods = []string{"GET"}
	if p.normalizeAndValidate() == nil {
		t.Error("豁免方法没有配合豁免路径，应报错")
	}
}

// TestPreFilterAccounting 验证请求快筛单独计数，并区分是否交给入侵防护：
// 探测特征发布 waf.blocked 事件；缺少请求头多半是客户端没有配置好，不发布，避免把正常访客封禁。
// 按 404 拒绝时，路径探测规则收到的仍是 403，与其他访问控制一致。
func TestPreFilterAccounting(t *testing.T) {
	evs := make(chan events.Event, 8)
	t.Cleanup(events.Subscribe(func(e events.Event) {
		if e.Type == events.WAFBlocked {
			evs <- e
		}
	}))
	var hits []webprobe.Hit
	webprobe.SetHandler(func(x webprobe.Hit) { hits = append(hits, x) })
	t.Cleanup(func() { webprobe.SetHandler(nil) })
	p := requireHeader("/api", "X-Client-Id")
	p.DenyPaths, p.Action = []string{"/.env"}, "404"
	h := preFilterSite(t, p, nil)
	if code := preFilterDo(h, http.MethodGet, "/api/ping", nil); code != http.StatusNotFound {
		t.Fatalf("应按设置返回 404，得到 %d", code)
	}
	preFilterDo(h, http.MethodGet, "/.env", nil)
	// 事件按发布顺序送达：第一个就是探测路径，说明缺少请求头没有发布
	select {
	case e := <-evs:
		if e.Fields["reason"] != "path:/.env" {
			t.Errorf("缺少请求头不应发布事件: %+v", e)
		}
	case <-time.After(5 * time.Second):
		t.Error("探测路径应发布事件")
	}
	if bl := h.stats.blocked(); bl["preFilter"] != 2 || bl["ip"] != 0 {
		t.Errorf("应单独计入 preFilter: %v", bl)
	}
	for _, x := range hits {
		if x.Status != http.StatusForbidden {
			t.Errorf("路径探测应收到 403: %+v", x)
		}
	}
	if len(hits) != 2 {
		t.Errorf("应上报 2 次，得到 %d", len(hits))
	}
}

// TestRouteMatchPreFilter 验证试匹配按同一套规则给出请求快筛的判断。
func TestRouteMatchPreFilter(t *testing.T) {
	f := newRouteFixture(t)
	f.m.mu.Lock()
	for i := range f.m.cfg.Listeners[0].Sites {
		if s := &f.m.cfg.Listeners[0].Sites[i]; s.Key == "exact" {
			s.PreFilter = requireHeader("/api", "X-Client-Id")
			s.PreFilter.Enable, s.PreFilter.DenyPaths = true, []string{"/.env"}
			if g := siteGuards(*s); !strings.Contains(strings.Join(g, ","), "preFilter") {
				t.Errorf("拓扑应标出请求快筛: %v", g)
			}
		}
	}
	l := f.m.cfg.Listeners[0]
	f.m.mu.Unlock()
	if err := f.m.runners["plain"].reload(l, nil); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"/": "allow", "/.env": "deny", "/api/x": ""} {
		res, err := f.m.routeMatch(routeMatchQuery{URL: "http://app.example.test:" + strconv.Itoa(f.plain) + path})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, st := range res.Candidates[0].Steps {
			if st.Code == "preFilter" {
				found = true
				if st.Verdict != want || !st.Runtime {
					t.Errorf("%s 的步骤不符: %+v", path, st)
				}
			}
		}
		if !found {
			t.Errorf("%s 缺少请求快筛步骤", path)
		}
	}
}

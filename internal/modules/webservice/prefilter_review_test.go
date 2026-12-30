package webservice

import (
	"net/http"
	"net/http/httptest"
	"testing"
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

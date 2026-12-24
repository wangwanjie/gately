package webservice

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/hops"
)

// 域名站点 → 雷池（其他程序）→ 本实例管理后台：后端不是后台地址，默认剥离后台 Cookie，
// 站点开启「转发后台 Cookie」后原样交给后端，后台才认得登录会话与安全入口标记；普通后端的站点不受影响。
func TestForwardAdminCookies(t *testing.T) {
	mid, midGot := cookieEcho(t, "tcp4", "127.0.0.1:0")
	l := Listener{Sites: []Site{
		{Enable: true, Key: "fwd", Domains: []string{"fwd.test"}, Targets: []string{mid.URL}, ForwardAdminCookies: true},
		{Enable: true, Key: "plain", Domains: []string{"plain.test"}, Targets: []string{mid.URL}},
		// 分路径规则继承站点设置
		{Enable: true, Key: "loc", Domains: []string{"loc.test"}, Targets: []string{mid.URL}, ForwardAdminCookies: true,
			Locations: []Location{{Prefix: "/sub", Targets: []string{mid.URL}}}},
	}}
	addr, _ := startRunner(t, l, nil, nil)
	for _, tc := range []struct {
		host, path string
		keep       bool
	}{
		{"fwd.test", "/", true},
		{"plain.test", "/", false},
		{"loc.test", "/sub/x", true},
	} {
		resp, body := get(t, noRedirect(), addr, tc.host, tc.path, hdr("Cookie", adminCookieHeader))
		v := <-midGot
		for _, name := range []string{auth.CookieName, auth.TOTPTrustCookie, "gately_entry", "gately_login_nonce"} {
			if strings.Contains(v, name+"=") != tc.keep {
				t.Errorf("%s%s: Cookie %s 转发情况应为 %v: %q", tc.host, tc.path, name, tc.keep, v)
			}
		}
		if !strings.Contains(v, "other=1") {
			t.Errorf("%s: 普通 Cookie 应保留: %q", tc.host, v)
		}
		if (resp.StatusCode == http.StatusOK && body == "logged-in") != tc.keep {
			t.Errorf("%s: 登录状态应为 %v: %d %q", tc.host, tc.keep, resp.StatusCode, body)
		}
	}
}

// 转发后台 Cookie 时不附访问路径请求头（经过其他程序后无法被后台正确追溯），访客自带的同名请求头也被去掉。
func TestForwardAdminCookiesNoHopHeader(t *testing.T) {
	got := make(chan string, 2)
	srv := newHeaderEcho(t, got)
	l := Listener{Sites: []Site{{Enable: true, Key: "fwd", Domains: []string{"fwd.test"}, Targets: []string{srv.URL}, ForwardAdminCookies: true}}}
	addr, _ := startRunner(t, l, nil, nil)
	get(t, noRedirect(), addr, "fwd.test", "/", hdr("Cookie", adminCookieHeader, hops.Header, "forged"))
	if v := <-got; v != "" {
		t.Fatalf("不应带访问路径请求头: %q", v)
	}
}

// newHeaderEcho 启动一个把收到的访问路径请求头写入通道的后端。
func newHeaderEcho(t *testing.T, got chan string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.Header.Get(hops.Header)
	}))
	t.Cleanup(srv.Close)
	return srv
}

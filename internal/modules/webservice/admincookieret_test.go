package webservice

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/hops"
	"github.com/wangwanjie/gately/internal/httpx"
)

// ownToken 是本实例签发的会话；innerToken 由另一台 Gately 签发。
const (
	ownToken   = "own-session"
	innerToken = "inner-session"
)

// withReturnSigner 注册归属判定与凭证签名，测试结束时取消。
func withReturnSigner(t *testing.T) {
	t.Helper()
	httpx.SetOwnAdminCookieCheck(func(_, v string) bool { return strings.HasPrefix(v, "own-") })
	httpx.SetAdminReturnSigner(func(p string) string {
		sum := sha256.Sum256([]byte("test-key|" + p))
		return hex.EncodeToString(sum[:])
	})
	t.Cleanup(func() {
		httpx.SetOwnAdminCookieCheck(nil)
		httpx.SetAdminReturnSigner(nil)
	})
}

// issuer 是把请求转到后台的中间程序：/app/gw/login 签发会话与受信任设备 Cookie，/app/gw/logout 清除，其余路径回显收到的 Cookie。
func issuer(t *testing.T, token string) (*httptest.Server, *string) {
	t.Helper()
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Cookie")
		if r.Header.Get(hops.Header) != "" {
			t.Errorf("不应附带访问路径请求头")
		}
		switch r.URL.Path {
		case "/app/gw/login":
			http.SetCookie(w, &http.Cookie{Name: auth.CookieName, Value: token, Path: "/app/gw", MaxAge: 3600, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
			http.SetCookie(w, &http.Cookie{Name: "plain", Value: "1", Path: "/"})
		case "/app/gw/nopath":
			w.Header().Add("Set-Cookie", auth.CookieName+"="+token)
		case "/app/gw/logout":
			http.SetCookie(w, &http.Cookie{Name: auth.CookieName, Path: "/app/gw", MaxAge: -1})
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

// setCookies 按名称返回响应写入的 Cookie。
func setCookies(resp *http.Response) map[string]*http.Cookie {
	out := map[string]*http.Cookie{}
	for _, c := range resp.Cookies() {
		out[c.Name] = c
	}
	return out
}

const retName = adminReturnPrefix + auth.CookieName

// 凭证与原 Cookie 属性相同，只对签发它时经过的后端、主机名与路径有效；伪造、改动与搬到别处重放都无效。
func TestAdminReturnBinding(t *testing.T) {
	withReturnSigner(t)
	up, got := issuer(t, ownToken)
	other, otherGot := issuer(t, "x")
	addr, _ := startRunner(t, Listener{Sites: []Site{
		{Enable: true, Key: "a", Domains: []string{"a.test", "a2.test"}, Targets: []string{up.URL}, Locations: []Location{{Prefix: "/app/gw/sub", Targets: []string{other.URL}}}},
		{Enable: true, Key: "b", Domains: []string{"b.test"}, Targets: []string{other.URL}},
	}}, nil, nil)
	resp, _ := get(t, noRedirect(), addr, "a.test", "/app/gw/login", nil)
	cs := setCookies(resp)
	ret := cs[retName]
	if ret == nil || len(cs) != 3 {
		t.Fatalf("应只为后台 Cookie 写入归还凭证: %v", resp.Header.Values("Set-Cookie"))
	}
	if ret.Path != "/app/gw" || ret.MaxAge != 3600 || !ret.HttpOnly || !ret.Secure || ret.SameSite != http.SameSiteStrictMode {
		t.Fatalf("归还凭证的属性应与原 Cookie 相同: %v", ret)
	}
	if strings.Contains(ret.Value, ownToken) {
		t.Fatal("归还凭证不应包含会话")
	}
	session := auth.CookieName + "=" + ownToken
	for _, tc := range []struct {
		name, host, path, cookie string
		got                      *string
		keep                     bool
	}{
		{"同一后端与路径", "a.test", "/app/gw/x", session + "; " + retName + "=" + ret.Value, got, true},
		{"端口不同", "a.test:4433", "/app/gw", session + "; " + retName + "=" + ret.Value, got, true},
		{"没有凭证", "a.test", "/app/gw/x", session, got, false},
		{"伪造凭证", "a.test", "/app/gw/x", session + "; " + retName + "=e30.forged", got, false},
		{"改动凭证", "a.test", "/app/gw/x", session + "; " + retName + "=A" + ret.Value, got, false},
		{"凭证属于另一个会话", "a.test", "/app/gw/x", auth.CookieName + "=own-other; " + retName + "=" + ret.Value, got, false},
		{"凭证属于另一个名称", "a.test", "/app/gw/x", auth.TOTPTrustCookie + "=" + ownToken + "; " + retName + "=" + ret.Value, got, false},
		{"路径之外", "a.test", "/app/gw2", session + "; " + retName + "=" + ret.Value, got, false},
		{"另一个主机名", "a2.test", "/app/gw/x", session + "; " + retName + "=" + ret.Value, got, false},
		{"分路径的另一个后端", "a.test", "/app/gw/sub/x", session + "; " + retName + "=" + ret.Value, otherGot, false},
		{"另一个站点的后端", "b.test", "/app/gw/x", session + "; " + retName + "=" + ret.Value, otherGot, false},
	} {
		get(t, noRedirect(), addr, tc.host, tc.path, hdr("Cookie", tc.cookie+"; other=1"))
		if strings.Contains(*tc.got, "own-") != tc.keep {
			t.Errorf("%s: 会话转发情况应为 %v: %q", tc.name, tc.keep, *tc.got)
		}
		if strings.Contains(*tc.got, "="+ret.Value) || !strings.Contains(*tc.got, "other=1") {
			t.Errorf("%s: 有效的归还凭证不应转发，普通 Cookie 应保留: %q", tc.name, *tc.got)
		}
	}
	// 同名会话有两个时（直接访问管理端口的与经这个后端签发的）只归还后者
	get(t, noRedirect(), addr, "a.test", "/app/gw/x", hdr("Cookie", auth.CookieName+"=own-direct; "+session+"; "+retName+"="+ret.Value))
	if *got != session {
		t.Errorf("只应归还经该后端签发的会话: %q", *got)
	}
	// 退出登录时一并清除
	resp, _ = get(t, noRedirect(), addr, "a.test", "/app/gw/logout", hdr("Cookie", session+"; "+retName+"="+ret.Value))
	if c := setCookies(resp)[retName]; c == nil || c.MaxAge >= 0 || c.Path != "/app/gw" {
		t.Errorf("退出登录应清除归还凭证: %v", resp.Header.Values("Set-Cookie"))
	}
	// 没有写明路径的不签发
	resp, _ = get(t, noRedirect(), addr, "a.test", "/app/gw/nopath", nil)
	if setCookies(resp)[retName] != nil {
		t.Error("没有路径的 Cookie 不应签发凭证")
	}
}

// 后端是另一台 Gately 时：它签发的会话不写入凭证，它自己写的同名凭证（内层站点反代 fnOS）原样往返。
func TestAdminReturnTwoInstances(t *testing.T) {
	withReturnSigner(t)
	up, got := issuer(t, innerToken)
	addr, _ := startRunner(t, Listener{Sites: []Site{{Enable: true, Key: "a", Domains: []string{"a.test"}, Targets: []string{up.URL}}}}, nil, nil)
	resp, _ := get(t, noRedirect(), addr, "a.test", "/app/gw/login", nil)
	if setCookies(resp)[retName] != nil {
		t.Fatal("其他实例签发的会话不应写入凭证")
	}
	cookie := auth.CookieName + "=" + innerToken + "; " + retName + "=inner.sig"
	get(t, noRedirect(), addr, "a.test", "/app/gw/x", hdr("Cookie", cookie))
	if *got != cookie {
		t.Fatalf("其他实例的会话与凭证应原样转发: %q", *got)
	}
}

// 本实例两层站点（443 站点 → 本机 444 监听器 → fnOS）：凭证由最后一跳签发与校验，外层原样传递。
func TestAdminReturnChainedListener(t *testing.T) {
	withReturnSigner(t)
	up, got := issuer(t, ownToken)
	inner, _ := startRunner(t, Listener{Sites: []Site{{Enable: true, Key: "in", Domains: []string{"a.test"}, Targets: []string{up.URL}}}}, nil, nil)
	outer, _ := startRunner(t, Listener{Sites: []Site{{Enable: true, Key: "out", Domains: []string{"a.test"}, Targets: []string{"http://" + inner}}}}, nil, nil)
	resp, _ := get(t, noRedirect(), outer, "a.test", "/app/gw/login", nil)
	n := 0
	for _, c := range resp.Cookies() {
		if strings.HasPrefix(c.Name, adminReturnPrefix) {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("应只有一个归还凭证: %v", resp.Header.Values("Set-Cookie"))
	}
	session := auth.CookieName + "=" + ownToken
	get(t, noRedirect(), outer, "a.test", "/app/gw/x", hdr("Cookie", session+"; "+retName+"="+setCookies(resp)[retName].Value))
	if *got != session {
		t.Fatalf("经两层站点应归还会话: %q", *got)
	}
}

// 后端地址或后端代理变化后，凭证不再匹配。
func TestReturnScope(t *testing.T) {
	r := httptest.NewRequest("GET", "http://a.test:4433/", nil)
	u, _ := url.Parse("http://127.0.0.1:5666")
	u2, _ := url.Parse("http://127.0.0.1:5667")
	base := returnScope(r, u, "")
	if returnScope(r, u2, "") == base || returnScope(r, u, "socks5://192.0.2.1:1080") == base {
		t.Fatal("后端或代理变化后范围应不同")
	}
	r.Host = "A.test"
	if returnScope(r, u, "") != base {
		t.Fatal("主机名应忽略大小写与端口")
	}
}

func TestCookiePathMatch(t *testing.T) {
	for _, tc := range []struct {
		req, cookie string
		want        bool
	}{
		{"/app/gately", "/app/gately", true},
		{"/app/gately/", "/app/gately", true},
		{"/app/gately/api", "/app/gately/", true},
		{"/app/gately2", "/app/gately", false},
		{"/app", "/app/gately", false},
		{"/", "/app/gately", false},
		{"/x", "/", true},
		{"", "/", false},
	} {
		if got := cookiePathMatch(tc.req, tc.cookie); got != tc.want {
			t.Errorf("cookiePathMatch(%q, %q) = %v", tc.req, tc.cookie, got)
		}
	}
}

// 同一个后端地址后面有多个应用（fnOS、nginx 按路径分流）时，会话只能到达签发它的应用：
// 后端解码后会跳到别的应用的路径、分路径去掉前缀后指向别的应用的请求都不归还。
func TestAdminReturnSharedBackend(t *testing.T) {
	withReturnSigner(t)
	up, got := issuer(t, ownToken)
	addr, _ := startRunner(t, Listener{Sites: []Site{
		{Enable: true, Key: "a", Domains: []string{"a.test"}, Targets: []string{up.URL}, Locations: []Location{{Prefix: "/app/gw/s", Targets: []string{up.URL}, StripPrefix: true}}},
		{Enable: true, Key: "base", Domains: []string{"base.test"}, Targets: []string{up.URL + "/nas/"}},
	}}, nil, nil)
	resp, _ := get(t, noRedirect(), addr, "a.test", "/app/gw/login", nil)
	cookie := auth.CookieName + "=" + ownToken + "; " + retName + "=" + setCookies(resp)[retName].Value
	for path, keep := range map[string]bool{
		"/app/gw/x":                       true,
		"/app/gw/images/a%2Fb..c/...":     true,
		"/app/gw/..%2fevil/x":             false,
		"/app/gw/%2e%2e%2fevil/x":         false,
		"/app/gw/%2e%2e/evil/x":           false,
		"/app/gw/..%5cevil/x":             false,
		"/app/gw/..%252fevil/x":           false,
		"/app/gw/..;/evil/x":              false,
		"/app/gw/..%3b/evil/x":            false,
		"/app/gw/x%2525252525252e/evil/x": false,
		"/app/gw/s/app/evil/x":            false,
		"/app/gw/s/app/gw/x":              true,
	} {
		*got = "未收到"
		get(t, noRedirect(), addr, "a.test", path, hdr("Cookie", cookie))
		if strings.Contains(*got, ownToken) != keep {
			t.Errorf("%s: 会话转发情况应为 %v: %q", path, keep, *got)
		}
	}
}

// 后端地址自带路径时按扣除它之后的路径判断。
func TestReturnPathOK(t *testing.T) {
	parse := func(s string) *url.URL {
		u, err := url.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	for _, tc := range []struct {
		visit, out, up string
		want           bool
	}{
		{"/app/gw/x", "http://h/app/gw/x", "http://h", true},
		{"/app/gw/x", "http://h/nas/app/gw/x", "http://h/nas/", true},
		{"/app/gw/x", "http://h/nas/app/evil/x", "http://h/nas", false},
		{"/app/gw/x", "http://h/other/x", "http://h/nas", false},
		{"/x", "http://h/app/gw/x", "http://h", false},
	} {
		if got := returnPathOK(parse(tc.visit), parse(tc.out), parse(tc.up), "/app/gw"); got != tc.want {
			t.Errorf("%s → %s: %v", tc.visit, tc.out, got)
		}
	}
}

// 站点开启跨域许可时，同主机其他端口的页面发起的请求拿不到会话；管理界面自己的请求不受影响。
func TestAdminReturnCORS(t *testing.T) {
	withReturnSigner(t)
	up, got := issuer(t, ownToken)
	addr, _ := startRunner(t, Listener{Sites: []Site{{Enable: true, Key: "a", Domains: []string{"a.test"}, Targets: []string{up.URL}, CORS: true}}}, nil, nil)
	resp, _ := get(t, noRedirect(), addr, "a.test:4433", "/app/gw/login", nil)
	cookie := auth.CookieName + "=" + ownToken + "; " + retName + "=" + setCookies(resp)[retName].Value
	for _, tc := range []struct {
		origin, fetchSite string
		keep              bool
	}{
		{"", "", true},
		{"http://a.test:4433", "", true},
		// 外层代理丢掉端口时以浏览器标明的同源为准
		{"https://a.test:9443", "same-origin", true},
		{"http://a.test:8080", "", false},
		{"http://a.test:8080", "same-site", false},
		{"null", "", false},
	} {
		h := hdr("Cookie", cookie, "X-Gately-Page", "1")
		if tc.origin != "" {
			h["Origin"] = tc.origin
		}
		if tc.fetchSite != "" {
			h["Sec-Fetch-Site"] = tc.fetchSite
		}
		get(t, noRedirect(), addr, "a.test:4433", "/app/gw/x", h)
		if strings.Contains(*got, ownToken) != tc.keep {
			t.Errorf("Origin=%q Sec-Fetch-Site=%q: 会话转发情况应为 %v: %q", tc.origin, tc.fetchSite, tc.keep, *got)
		}
	}
}

// 首个后端连不上、改用签发会话的后端时，会话仍交给后者。
func TestAdminReturnSurvivesRetry(t *testing.T) {
	withReturnSigner(t)
	up, got := issuer(t, ownToken)
	down := httptest.NewServer(http.NotFoundHandler())
	downURL := down.URL
	down.Close()
	addr, run := startRunner(t, Listener{Sites: []Site{
		{Enable: true, Key: "a", Domains: []string{"a.test"}, Targets: []string{downURL, up.URL + " backup"}},
	}}, nil, nil)
	resp, _ := get(t, noRedirect(), addr, "a.test", "/app/gw/login", nil)
	ret := setCookies(resp)[retName]
	if ret == nil {
		t.Fatalf("应写入归还凭证: %v", resp.Header.Values("Set-Cookie"))
	}
	// 清除被动摘除状态，让请求重新先选中连不上的后端
	for _, p := range siteOf(run).pools() {
		for _, u := range p.ups {
			p.ok(u)
		}
	}
	*got = ""
	session := auth.CookieName + "=" + ownToken
	get(t, noRedirect(), addr, "a.test", "/app/gw/x", hdr("Cookie", session+"; "+retName+"="+ret.Value+"; other=1"))
	if *got != session+"; other=1" {
		t.Fatalf("换后端重试后应收到会话: %q", *got)
	}
}

func TestHasDotSegment(t *testing.T) {
	for p, want := range map[string]bool{
		"/app/gw/x": false, "/app/100%25": false, "/a..b/c": false,
		"/app/../x": true, "/app/..%2fx": true, "/app/%252e%252e/x": true, "/app/..;a/x": true,
		// 无效转义不影响其余部分的检查
		"/app/%252e%252e/x/%25zz": true, "/app/%25zz/x": false,
	} {
		if got := hasDotSegment(p); got != want {
			t.Errorf("%s: %v，应为 %v", p, got, want)
		}
	}
}

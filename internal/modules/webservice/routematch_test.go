package webservice

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

// routeCerts 是测试用的证书来源：按精确名称与 *.后缀 两级查找，与证书模块的选择方式一致。
type routeCerts map[string]*tls.Certificate

func (c routeCerts) GetCertificate(h *tls.ClientHelloInfo) (*tls.Certificate, error) {
	if x, ok := c[h.ServerName]; ok {
		return x, nil
	}
	if i := strings.IndexByte(h.ServerName, '.'); i > 0 {
		if x, ok := c["*."+h.ServerName[i+1:]]; ok {
			return x, nil
		}
	}
	return nil, fmt.Errorf("no cert for %q", h.ServerName)
}

// routeFixture 是试匹配的固定测试环境：一个明文监听、一个带额外 HTTP 端口的 HTTPS 监听、一个停用的监听。
type routeFixture struct {
	m                    *Module
	plain, tlsP, httpP   int
	stoppedPort          int
	backendRoot, backAPI string
}

// textSite 返回固定文本站点，正文为 site:<key>，真实请求据此识别命中的站点。
func textSite(key string, domains ...string) Site {
	return Site{Enable: true, Key: key, Name: key, Domains: domains, Type: TypeText, Text: "site:" + key, ContentType: "text/plain", StatusCode: 200}
}

func newRouteFixture(t *testing.T) *routeFixture {
	t.Helper()
	// 后端在响应头中标出自己的名字与收到的路径，真实请求据此识别命中的分路径规则
	backend := func(name string) *httptest.Server {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Backend", name)
			_, _ = io.WriteString(w, name+":"+r.URL.Path)
		}))
		t.Cleanup(s.Close)
		return s
	}
	root, api, v2 := backend("root"), backend("api"), backend("v2")

	st, _ := config.Open(t.TempDir())
	certs := routeCerts{"secure.test": selfSigned(t, "secure.test"), "*.secure.test": selfSigned(t, "*.secure.test")}
	m := New(certs, nil)
	if err := m.Init(module.Env{Store: st, Logs: logbuf.New(50, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	f := &routeFixture{m: m, plain: freePort(t), tlsP: freePort(t), httpP: freePort(t), stoppedPort: freePort(t)}
	proxy := Site{Enable: true, Key: "loc", Name: "loc", Domains: []string{"loc.test"}, Type: TypeProxy, Targets: []string{root.URL},
		Locations: []Location{{Prefix: "/api", Targets: []string{api.URL}}, {Prefix: "/api/v2", Targets: []string{v2.URL}, StripPrefix: true},
			{Prefix: "/login", Deny: "404"}, {Prefix: "/secret", Deny: "403"}, {Prefix: "/void", Deny: "close"}},
		Rewrites: []Rewrite{{Pattern: "^/old/(.*)$", To: "/new/$1", Redirect: true, Code: 301}, {Pattern: "^/legacy(/.*)?$", To: "/api$1"}}}
	auth := textSite("auth", "auth.test")
	auth.BasicAuth = true
	auth.Users = []string{"u:p"}
	auth.Rules = []PathRule{{Prefix: "/public", Auth: RuleAuthOff}}
	redirect := Site{Enable: true, Key: "jump", Name: "jump", Domains: []string{"jump.test"}, Type: TypeRedirect, RedirectTo: "https://target.test", KeepPath: true, RedirectCode: 302}
	closeSite := Site{Enable: true, Key: "drop", Name: "drop", Domains: []string{"drop.test"}, Type: TypeClose}
	plain := Listener{Key: "plain", Name: "plain", Enable: true, ListenIP: "127.0.0.1", Network: "tcp4", Port: f.plain,
		Sites: []Site{
			textSite("exact", "app.example.test"),
			textSite("wild", "*.example.test"),
			textSite("label", "media.*.home.test"),
			textSite("seg", "api-*.svc.test"),
			textSite("tail", "audiobook.*"),
			proxy, auth, redirect, closeSite,
		},
		Default: textSite("default")}
	secure := Listener{Key: "secure", Name: "secure", Enable: true, ListenIP: "127.0.0.1", Network: "tcp4", Port: f.tlsP, TLS: true, MinTLS: "1.2",
		HTTPPort: f.httpP, HTTPPortMode: PlainHTTPRedirect,
		Sites: []Site{textSite("sec", "secure.test"), textSite("secwild", "*.secure.test")}}
	stopped := Listener{Key: "stopped", Name: "stopped", Enable: false, ListenIP: "127.0.0.1", Network: "tcp4", Port: f.stoppedPort, Sites: []Site{textSite("x", "x.test")}}
	for _, l := range []*Listener{&plain, &secure, &stopped} {
		if err := l.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	m.cfg.Listeners = []Listener{plain, secure, stopped}
	if err := m.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Stop() })
	return f
}

// routeSample 是一条固定样例及其预期的试匹配结果。
type routeSample struct {
	url      string
	method   string
	outcome  string
	site     string
	kind     string
	location string
	status   int
	redirect string
	runtime  []string
}

// actualRoute 向真实监听发出与样例相同的请求，按响应识别实际的处理结果：
// 站点正文 site:<key>、后端响应头 X-Backend、跳转地址、状态码；连接被直接断开时返回 closed。
func actualRoute(t *testing.T, raw, method string) (status int, body, backend, location string, closed bool) {
	t.Helper()
	u, _ := url.Parse(raw)
	port := u.Port()
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, "127.0.0.1:"+port)
		},
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: u.Hostname()},
	}
	defer tr.CloseIdleConnections()
	c := &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, _ := http.NewRequest(method, raw, nil)
	resp, err := c.Do(req)
	if err != nil {
		return 0, "", "", "", true
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp.StatusCode, string(b), resp.Header.Get("X-Backend"), resp.Header.Get("Location"), false
}

func (f *routeFixture) samples() []routeSample {
	p := func(host, path string) string { return "http://" + host + ":" + strconv.Itoa(f.plain) + path }
	return []routeSample{
		{url: p("app.example.test", "/"), outcome: "site", site: "exact", kind: "exact", status: 200},
		{url: p("APP.Example.test.", "/x"), outcome: "site", site: "exact", kind: "exact", status: 200},
		{url: p("foo.example.test", "/"), outcome: "site", site: "wild", kind: "wildcard", status: 200},
		{url: p("a.b.example.test", "/"), outcome: "site", site: "wild", kind: "wildcard", status: 200},
		{url: p("media.nas.home.test", "/"), outcome: "site", site: "label", kind: "wildcard", status: 200},
		{url: p("api-eu.svc.test", "/"), outcome: "site", site: "seg", kind: "wildcard", status: 200},
		{url: p("audiobook.local", "/"), outcome: "site", site: "tail", kind: "wildcard", status: 200},
		{url: p("unknown.test", "/"), outcome: "site", site: "default", kind: "default", status: 200},
		{url: p("loc.test", "/"), outcome: "site", site: "loc", kind: "exact"},
		{url: p("loc.test", "/api"), outcome: "site", site: "loc", kind: "exact", location: "/api"},
		{url: p("loc.test", "/api/x"), outcome: "site", site: "loc", kind: "exact", location: "/api"},
		{url: p("loc.test", "/apix"), outcome: "site", site: "loc", kind: "exact"},
		{url: p("loc.test", "/api/v2/y"), outcome: "site", site: "loc", kind: "exact", location: "/api/v2"},
		{url: p("loc.test", "/api/../api/v2/z"), outcome: "site", site: "loc", kind: "exact", location: "/api/v2"},
		{url: p("loc.test", "/legacy/q"), outcome: "site", site: "loc", kind: "exact", location: "/api"},
		{url: p("loc.test", "/login/a"), outcome: "site", site: "loc", kind: "exact", location: "/login", status: 404},
		{url: p("loc.test", "/secret"), outcome: "site", site: "loc", kind: "exact", location: "/secret", status: 403},
		{url: p("loc.test", "/void"), outcome: "site", site: "loc", kind: "exact", location: "/void", status: statusClosed},
		{url: p("loc.test", "/old/page?a=1"), outcome: "site", site: "loc", kind: "exact", status: 301, redirect: "/new/page?a=1"},
		{url: p("auth.test", "/"), outcome: "site", site: "auth", kind: "exact", status: 200, runtime: []string{"auth"}},
		{url: p("auth.test", "/public/a"), outcome: "site", site: "auth", kind: "exact", status: 200},
		{url: p("jump.test", "/p?q=1"), outcome: "site", site: "jump", kind: "exact", status: 302, redirect: "https://target.test/p?q=1"},
		{url: p("drop.test", "/"), outcome: "site", site: "drop", kind: "exact", status: statusClosed},
		{url: p("drop.test", "/"), method: http.MethodPost, outcome: "site", site: "drop", kind: "exact", status: statusClosed},
		{url: "https://secure.test:" + strconv.Itoa(f.tlsP) + "/", outcome: "site", site: "sec", kind: "exact", status: 200},
		{url: "https://a.secure.test:" + strconv.Itoa(f.tlsP) + "/", outcome: "site", site: "secwild", kind: "wildcard", status: 200},
		{url: "https://nocert.other:" + strconv.Itoa(f.tlsP) + "/", outcome: "noCert"},
		{url: "http://secure.test:" + strconv.Itoa(f.httpP) + "/a?b=1", outcome: "redirectHTTPS", status: 301, redirect: "https://secure.test:" + strconv.Itoa(f.tlsP) + "/a?b=1"},
		{url: "http://nosite.test:" + strconv.Itoa(f.httpP) + "/", outcome: "notFound", status: 404},
		{url: "https://secure.test:" + strconv.Itoa(f.httpP) + "/", outcome: "tlsOnHTTP"},
		{url: "http://secure.test:" + strconv.Itoa(f.tlsP) + "/", outcome: "plainRejected"},
	}
}

// TestRouteMatchFixedSamples 用固定样例核对试匹配结果，并对同一请求发出真实访问，确认预览与实际处理一致。
func TestRouteMatchFixedSamples(t *testing.T) {
	f := newRouteFixture(t)
	backendOf := map[string]string{"": "root", "/api": "api", "/api/v2": "v2"}
	for _, s := range f.samples() {
		method := s.method
		if method == "" {
			method = http.MethodGet
		}
		res, err := f.m.routeMatch(routeMatchQuery{URL: s.url, Method: method})
		if err != nil {
			t.Fatalf("%s: %v", s.url, err)
		}
		if len(res.Candidates) != 1 {
			t.Fatalf("%s: 应只有一个监听候选，得到 %d", s.url, len(res.Candidates))
		}
		c := res.Candidates[0]
		if c.Outcome != s.outcome {
			t.Fatalf("%s: 去向 %s，预期 %s（%+v）", s.url, c.Outcome, s.outcome, c.Steps)
		}
		if s.site != "" && (c.Site == nil || c.Site.Key != s.site || c.Site.MatchKind != s.kind) {
			t.Fatalf("%s: 站点 %+v，预期 %s/%s", s.url, c.Site, s.site, s.kind)
		}
		if c.Location != s.location || c.Status != s.status || c.RedirectTo != s.redirect {
			t.Fatalf("%s: location=%q status=%d redirect=%q，预期 %q %d %q", s.url, c.Location, c.Status, c.RedirectTo, s.location, s.status, s.redirect)
		}
		for _, code := range s.runtime {
			if !hasRuntime(c, code) {
				t.Fatalf("%s: 步骤 %s 应标为运行时决定（%+v）", s.url, code, c.Steps)
			}
		}

		// 同一请求发往真实监听，核对实际处理
		status, body, backend, loc, closed := actualRoute(t, s.url, method)
		switch c.Outcome {
		case "noCert", "tlsOnHTTP", "plainRejected":
			if !closed && status != http.StatusBadRequest {
				t.Fatalf("%s: 预览为 %s，实际却得到 %d %q", s.url, c.Outcome, status, body)
			}
			continue
		}
		if c.Status == statusClosed {
			if !closed {
				t.Fatalf("%s: 预览为断开连接，实际得到 %d", s.url, status)
			}
			continue
		}
		if closed {
			t.Fatalf("%s: 实际连接失败", s.url)
		}
		// 需要认证的路径：预览给出的是认证通过后的结果，不带凭据的真实请求应得到 401
		if hasRuntime(c, "auth") {
			if status != http.StatusUnauthorized {
				t.Fatalf("%s: 需要认证的路径实际返回 %d", s.url, status)
			}
			continue
		}
		if c.Status != 0 && status != c.Status {
			t.Fatalf("%s: 预览状态 %d，实际 %d", s.url, c.Status, status)
		}
		if c.RedirectTo != "" && loc != c.RedirectTo {
			t.Fatalf("%s: 预览跳转 %q，实际 %q", s.url, c.RedirectTo, loc)
		}
		if c.Site == nil {
			continue
		}
		switch c.Site.Type {
		case TypeText:
			if c.Status == http.StatusOK && body != "site:"+c.Site.Key {
				t.Fatalf("%s: 预览站点 %s，实际正文 %q", s.url, c.Site.Key, body)
			}
		case TypeProxy:
			if c.RedirectTo == "" && backend != backendOf[c.Location] {
				t.Fatalf("%s: 预览分路径 %q，实际后端 %q（%s）", s.url, c.Location, backend, body)
			}
		}
	}
}

// TestRouteMatchListenerSelection 验证端口筛选、指定监听、停用监听与没有监听的端口。
func TestRouteMatchListenerSelection(t *testing.T) {
	f := newRouteFixture(t)
	res, err := f.m.routeMatch(routeMatchQuery{URL: "http://x.test:" + strconv.Itoa(f.stoppedPort) + "/"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Candidates) != 1 || res.Candidates[0].Outcome != "notRunning" || res.Candidates[0].Running {
		t.Fatalf("停用的监听应标为未运行: %+v", res.Candidates)
	}
	res, _ = f.m.routeMatch(routeMatchQuery{URL: "http://x.test:1/"})
	if len(res.Candidates) != 0 {
		t.Fatalf("没有监听的端口不应有候选: %+v", res.Candidates)
	}
	// 指定监听时不论端口，按该监听的主端口评估
	res, _ = f.m.routeMatch(routeMatchQuery{URL: "http://app.example.test:1/", Listener: "plain"})
	if len(res.Candidates) != 1 || res.Candidates[0].Site == nil || res.Candidates[0].Site.Key != "exact" {
		t.Fatalf("指定监听应命中站点: %+v", res.Candidates)
	}
	for _, bad := range []string{"", "ftp://a.test/", "app.example.test/x", "http:///x", "http://a.test:99999/"} {
		if _, err := f.m.routeMatch(routeMatchQuery{URL: bad}); err == nil {
			t.Fatalf("%q 应被拒绝", bad)
		}
	}
	if _, err := f.m.routeMatch(routeMatchQuery{URL: "http://a.test/", ClientIP: "not-ip"}); err == nil {
		t.Fatal("非法访客地址应被拒绝")
	}
	for _, m := range []string{"GE T", "G(ET", "GET\x00", "ÄGET", strings.Repeat("A", 17)} {
		if _, err := f.m.routeMatch(routeMatchQuery{URL: "http://a.test/", Method: m}); err == nil {
			t.Fatalf("非法请求方法 %q 应被拒绝", m)
		}
	}
	if res, err := f.m.routeMatch(routeMatchQuery{URL: "http://a.test/", Method: "propfind"}); err != nil || res.Method != "PROPFIND" {
		t.Fatalf("方法应转为大写: %v %+v", err, res)
	}
}

// TestRouteMatchClientIPVerdict 验证提供访客地址时按当前状态评估访问控制，未提供时标为运行时决定。
func TestRouteMatchClientIPVerdict(t *testing.T) {
	f := newRouteFixture(t)
	f.m.mu.Lock()
	for i := range f.m.cfg.Listeners[0].Sites {
		s := &f.m.cfg.Listeners[0].Sites[i]
		if s.Key == "exact" {
			s.IPMode = IPModeWhitelist
			s.IPList = []string{"10.0.0.0/8"}
		}
	}
	l := f.m.cfg.Listeners[0]
	f.m.mu.Unlock()
	if err := f.m.runners["plain"].reload(l, nil); err != nil {
		t.Fatal(err)
	}
	u := "http://app.example.test:" + strconv.Itoa(f.plain) + "/"
	step := func(ip string) RouteMatchStep {
		res, err := f.m.routeMatch(routeMatchQuery{URL: u, ClientIP: ip})
		if err != nil {
			t.Fatal(err)
		}
		for _, st := range res.Candidates[0].Steps {
			if st.Code == "ipAccess" {
				return st
			}
		}
		t.Fatalf("缺少访问控制步骤: %+v", res.Candidates[0].Steps)
		return RouteMatchStep{}
	}
	if st := step(""); !st.Runtime || st.Verdict != "" {
		t.Fatalf("未提供访客地址时应为运行时决定: %+v", st)
	}
	if st := step("10.1.2.3"); st.Verdict != "allow" {
		t.Fatalf("白名单内地址应放行: %+v", st)
	}
	if st := step("203.0.113.9"); st.Verdict != "deny" {
		t.Fatalf("白名单外地址应拒绝: %+v", st)
	}
}

// TestRouteMatchListenerCountry 验证试匹配列出监听级国家过滤，并按填写的访客地址给出判断。
func TestRouteMatchListenerCountry(t *testing.T) {
	testCountryDB(t)
	f := newRouteFixture(t)
	f.m.mu.Lock()
	l := f.m.cfg.Listeners[0]
	f.m.mu.Unlock()
	l.CountryMode, l.Countries = CountryAllow, []string{"CN"}
	if err := f.m.runners["plain"].reload(l, nil); err != nil {
		t.Fatal(err)
	}
	u := "http://app.example.test:" + strconv.Itoa(f.plain) + "/"
	step := func(ip string) RouteMatchStep {
		res, err := f.m.routeMatch(routeMatchQuery{URL: u, ClientIP: ip})
		if err != nil {
			t.Fatal(err)
		}
		for _, st := range res.Candidates[0].Steps {
			if st.Code == "listenerCountry" {
				return st
			}
		}
		t.Fatalf("缺少监听级国家过滤步骤: %+v", res.Candidates[0].Steps)
		return RouteMatchStep{}
	}
	if st := step("114.114.114.114"); st.Verdict != "allow" || st.Params["countries"] != "CN" {
		t.Fatalf("名单内国家应放行: %+v", st)
	}
	if st := step("1.0.0.1"); st.Verdict != "deny" {
		t.Fatalf("名单外国家应拒绝: %+v", st)
	}
}

// TestRouteMatchRevisionAndAPI 验证接口输出与配置摘要：配置变化后摘要不同。
func TestRouteMatchRevisionAndAPI(t *testing.T) {
	f := newRouteFixture(t)
	q := "/route-match?url=" + url.QueryEscape("http://foo.example.test:"+strconv.Itoa(f.plain)+"/")
	rec := httptest.NewRecorder()
	f.m.handleRouteMatch(rec, httptest.NewRequest(http.MethodGet, q, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("接口返回 %d: %s", rec.Code, rec.Body)
	}
	var res RouteMatchResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Revision == "" || len(res.Candidates) != 1 || res.Candidates[0].Site.Key != "wild" {
		t.Fatalf("接口结果异常: %+v", res)
	}
	rec = httptest.NewRecorder()
	f.m.handleRouteMatch(rec, httptest.NewRequest(http.MethodGet, "/route-match?url=bad", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("非法地址应返回 400，得到 %d", rec.Code)
	}
	f.m.mu.Lock()
	f.m.cfg.Listeners[0].Sites[0].Domains = []string{"changed.example.test"}
	f.m.mu.Unlock()
	res2, _ := f.m.routeMatch(routeMatchQuery{URL: "http://foo.example.test:" + strconv.Itoa(f.plain) + "/"})
	if res2.Revision == res.Revision {
		t.Fatal("配置变化后摘要应不同")
	}
}

// TestRouteMatchOddQueryNoPanic 查询串含空格、引号等字符时照常匹配，不 panic。
func TestRouteMatchOddQueryNoPanic(t *testing.T) {
	f := newRouteFixture(t)
	for _, raw := range []string{"/?a b", "/p?x=1 HTTP/1.0", "/?q=\"x\"#frag", "/%zz?a"} {
		target := "http://foo.example.test:" + strconv.Itoa(f.plain) + raw
		rec := httptest.NewRecorder()
		f.m.handleRouteMatch(rec, httptest.NewRequest(http.MethodGet, "/route-match?url="+url.QueryEscape(target), nil))
		if rec.Code != http.StatusOK && rec.Code != http.StatusBadRequest {
			t.Fatalf("%q 返回 %d: %s", raw, rec.Code, rec.Body)
		}
	}
}

// TestRouteMatchConcurrentWithReload 在站点热更新的同时并发试匹配，结果始终是新旧两种之一，不出现数据竞争。
func TestRouteMatchConcurrentWithReload(t *testing.T) {
	f := newRouteFixture(t)
	u := "http://swap.test:" + strconv.Itoa(f.plain) + "/"
	f.m.mu.Lock()
	base := f.m.cfg.Listeners[0]
	f.m.mu.Unlock()
	withSwap := base
	withSwap.Sites = append(append([]Site{}, base.Sites...), textSite("swap", "swap.test"))
	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 30; i++ {
			l := base
			if i%2 == 0 {
				l = withSwap
			}
			_ = f.m.runners["plain"].reload(l, nil)
		}
		close(stop)
	}()
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				res, err := f.m.routeMatch(routeMatchQuery{URL: u})
				if err != nil {
					t.Error(err)
					return
				}
				k := res.Candidates[0].Site.Key
				if k != "swap" && k != "default" {
					t.Errorf("意外的站点 %s", k)
					return
				}
			}
		}()
	}
	wg.Wait()
}

// hasRuntime 判断结果中是否有标为运行时决定的某类步骤。
func hasRuntime(c RouteMatchListener, code string) bool {
	for _, st := range c.Steps {
		if st.Code == code && st.Runtime {
			return true
		}
	}
	return false
}

package webservice

import (
	"encoding/base64"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/logbuf"
)

var iconPNG = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")

func iconDataURI(mime string, b []byte) string {
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)
}

func filesTestSite(mut func(*Site)) *siteHandler {
	s := Site{Enable: true, Key: "s", Domains: []string{"a.test"}, Type: TypeText, Text: "backend-body", StatusCode: 200}
	if mut != nil {
		mut(&s)
	}
	h, err := newSiteHandler(s, logbuf.New(10, log.New(io.Discard, "", 0)).Logger("t"), newAuthenticator("x"), nil)
	if err != nil {
		panic(err)
	}
	return h
}

func siteFileReq(h http.Handler, method, path string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://a.test"+path, nil)
	r.RemoteAddr = "192.0.2.1:1234"
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestSiteRobotsModes(t *testing.T) {
	// 未设置：交给站点类型原有的行为
	if w := siteFileReq(filesTestSite(nil), "GET", "/robots.txt", nil); w.Body.String() != "backend-body" {
		t.Fatalf("未设置时应由站点处理，得到 %q", w.Body.String())
	}
	h := filesTestSite(func(s *Site) { s.Robots = RobotsDisallow })
	w := siteFileReq(h, "GET", "/robots.txt", nil)
	if w.Code != 200 || w.Body.String() != "User-agent: *\nDisallow: /\n" {
		t.Fatalf("禁止爬虫: %d %q", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("缺少 nosniff")
	}
	h = filesTestSite(func(s *Site) { s.Robots = RobotsCustom; s.RobotsText = "User-agent: Googlebot\nDisallow: /private\n" })
	if w := siteFileReq(h, "GET", "/robots.txt", nil); w.Body.String() != "User-agent: Googlebot\nDisallow: /private\n" {
		t.Errorf("自定义: %q", w.Body.String())
	}
}

func TestSiteFileMethodsAndPaths(t *testing.T) {
	h := filesTestSite(func(s *Site) { s.Robots = RobotsDisallow })
	if w := siteFileReq(h, "HEAD", "/robots.txt", nil); w.Code != 200 || w.Body.Len() != 0 || w.Header().Get("Content-Length") != "26" {
		t.Errorf("HEAD: %d len=%d cl=%q", w.Code, w.Body.Len(), w.Header().Get("Content-Length"))
	}
	// 只响应 GET 与 HEAD 的精确路径
	for _, c := range []struct{ m, p string }{{"POST", "/robots.txt"}, {"GET", "/robots.txt/"}, {"GET", "/Robots.txt"}, {"GET", "/a/robots.txt"}, {"GET", "/favicon.ico"}} {
		if w := siteFileReq(h, c.m, c.p, nil); w.Body.String() != "backend-body" {
			t.Errorf("%s %s 不应被拦截: %q", c.m, c.p, w.Body.String())
		}
	}
	// 查询串不影响匹配
	if w := siteFileReq(h, "GET", "/robots.txt?x=1", nil); !strings.HasPrefix(w.Body.String(), "User-agent") {
		t.Errorf("带查询串: %q", w.Body.String())
	}
}

func TestSiteFileETag(t *testing.T) {
	h := filesTestSite(func(s *Site) { s.Robots = RobotsDisallow })
	etag := siteFileReq(h, "GET", "/robots.txt", nil).Header().Get("ETag")
	if etag == "" {
		t.Fatal("缺少 ETag")
	}
	if w := siteFileReq(h, "GET", "/robots.txt", map[string]string{"If-None-Match": etag}); w.Code != 304 || w.Body.Len() != 0 {
		t.Errorf("命中 ETag 应返回 304: %d", w.Code)
	}
	if w := siteFileReq(h, "GET", "/robots.txt", map[string]string{"If-None-Match": `"other"`}); w.Code != 200 {
		t.Errorf("ETag 不同应返回 200: %d", w.Code)
	}
}

func TestSiteFavicon(t *testing.T) {
	h := filesTestSite(func(s *Site) { s.Favicon = iconDataURI("image/png", iconPNG) })
	w := siteFileReq(h, "GET", "/favicon.ico", nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" || w.Body.String() != string(iconPNG) {
		t.Fatalf("图标: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	if w.Header().Get("Content-Security-Policy") != "" {
		t.Error("位图不需要 CSP")
	}
	// SVG 直接打开时不能执行脚本
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	h = filesTestSite(func(s *Site) { s.Favicon = iconDataURI("image/svg+xml", svg) })
	w = siteFileReq(h, "GET", "/favicon.ico", nil)
	if w.Header().Get("Content-Type") != "image/svg+xml" || !strings.HasPrefix(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("SVG 需带沙箱 CSP: %v", w.Header())
	}
}

// 需要登录的站点：robots.txt 与图标不需要认证，其余路径仍要认证；被访问控制拒绝的请求同样拿不到。
func TestSiteFilesBypassAuthButNotAccess(t *testing.T) {
	mut := func(s *Site) {
		s.WebAuth = true
		s.Users = []string{"u:p"}
		s.Robots = RobotsDisallow
		s.Favicon = iconDataURI("image/png", iconPNG)
	}
	h := filesTestSite(mut)
	if w := siteFileReq(h, "GET", "/robots.txt", nil); w.Code != 200 {
		t.Errorf("robots.txt 不应要求登录: %d", w.Code)
	}
	if w := siteFileReq(h, "GET", "/favicon.ico", nil); w.Code != 200 {
		t.Errorf("favicon 不应要求登录: %d", w.Code)
	}
	if w := siteFileReq(h, "GET", "/", nil); w.Code == 200 {
		t.Errorf("其他路径仍应要求登录: %d", w.Code)
	}
	h = filesTestSite(func(s *Site) {
		mut(s)
		s.IPMode = IPModeWhitelist
		s.IPList = []string{"198.51.100.0/24"}
	})
	if w := siteFileReq(h, "GET", "/robots.txt", nil); w.Code != 403 {
		t.Errorf("访问控制拒绝的来源不应读到 robots.txt: %d", w.Code)
	}
}

func TestSiteFilesValidate(t *testing.T) {
	good := func(mut func(*Site)) error {
		s := Site{Enable: true, Key: "s", Domains: []string{"a.test"}, Type: TypeText, Text: "x", StatusCode: 200}
		mut(&s)
		return s.validate(false)
	}
	big := strings.Repeat("a", maxFaviconBytes+1)
	cases := []struct {
		name string
		mut  func(*Site)
		ok   bool
	}{
		{"默认", func(s *Site) {}, true},
		{"禁止爬虫", func(s *Site) { s.Robots = RobotsDisallow }, true},
		{"自定义", func(s *Site) { s.Robots = RobotsCustom; s.RobotsText = "User-agent: *\nAllow: /" }, true},
		{"自定义为空", func(s *Site) { s.Robots = RobotsCustom }, false},
		{"自定义过长", func(s *Site) { s.Robots = RobotsCustom; s.RobotsText = strings.Repeat("a", maxRobotsText+1) }, false},
		{"自定义含空字符", func(s *Site) { s.Robots = RobotsCustom; s.RobotsText = "a\x00b" }, false},
		{"未知模式", func(s *Site) { s.Robots = "x" }, false},
		{"图标 PNG", func(s *Site) { s.Favicon = iconDataURI("image/png", iconPNG) }, true},
		{"图标 ICO", func(s *Site) { s.Favicon = iconDataURI("image/x-icon", []byte{0, 0, 1, 0, 1, 0, 0}) }, true},
		{"图标 非图片", func(s *Site) { s.Favicon = iconDataURI("image/png", []byte("<html><script>")) }, false},
		{"图标 声明类型不可信", func(s *Site) { s.Favicon = iconDataURI("image/png", []byte("hello world")) }, false},
		{"图标 http 地址", func(s *Site) { s.Favicon = "http://169.254.169.254/x.png" }, false},
		{"图标 非 base64", func(s *Site) { s.Favicon = "data:image/svg+xml,<svg/>" }, false},
		{"图标 过大", func(s *Site) { s.Favicon = iconDataURI("image/png", append(append([]byte{}, iconPNG...), big...)) }, false},
		{"图标 空内容", func(s *Site) { s.Favicon = "data:image/png;base64," }, false},
	}
	for _, c := range cases {
		if err := good(c.mut); (err == nil) != c.ok {
			t.Errorf("%s: err=%v，期望 ok=%v", c.name, err, c.ok)
		}
	}
	// 非自定义模式清掉文本；自定义内容补结尾换行并统一换行符
	s := Site{Enable: true, Key: "s", Domains: []string{"a.test"}, Type: TypeText, Text: "x", StatusCode: 200, Robots: RobotsDisallow, RobotsText: "stale"}
	if err := s.validate(false); err != nil || s.RobotsText != "" {
		t.Errorf("非自定义应清空文本: %v %q", err, s.RobotsText)
	}
	s = Site{Enable: true, Key: "s", Domains: []string{"a.test"}, Type: TypeText, Text: "x", StatusCode: 200, Robots: RobotsCustom, RobotsText: "a\r\nb"}
	if err := s.validate(false); err != nil || s.RobotsText != "a\nb\n" {
		t.Errorf("自定义应规范化: %v %q", err, s.RobotsText)
	}
}

func TestSniffIcon(t *testing.T) {
	for in, want := range map[string]string{
		"\x89PNG\r\n\x1a\n": "image/png", "\xff\xd8\xff\xe0": "image/jpeg", "GIF89a....": "image/gif",
		"RIFF\x00\x00\x00\x00WEBPVP8 ": "image/webp", "<svg/>": "image/svg+xml", "  <?xml version='1.0'?><svg/>": "image/svg+xml",
		"<?xml version='1.0'?><html/>": "", "<!DOCTYPE svg PUBLIC \"-//W3C//DTD SVG 1.1//EN\"><svg/>": "image/svg+xml",
		"<!-- made by x --><svg/>": "image/svg+xml", "<!-- x --><html/>": "", "<html>": "", "": "",
	} {
		if got, _ := sniffIcon([]byte(in)); got != want {
			t.Errorf("%q = %q，期望 %q", in, got, want)
		}
	}
}

func BenchmarkSiteServeHTTPWithRobots(b *testing.B) {
	h := filesTestSite(func(s *Site) { s.Robots = RobotsDisallow })
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			r := httptest.NewRequest("GET", "http://a.test/other", nil)
			r.RemoteAddr = "192.0.2.1:1234"
			h.ServeHTTP(httptest.NewRecorder(), r)
		}
	})
}

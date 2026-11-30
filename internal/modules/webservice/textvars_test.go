package webservice

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/stunaddr"
)

// 固定文本的正文与响应头支持变量；值按 Content-Type 转义，访客构造的路径/查询串不会反射出脚本
func TestTextSiteVars(t *testing.T) {
	stunaddr.Set("tv", "wz", netip.MustParseAddrPort("203.0.113.7:51234"))
	defer stunaddr.Delete("tv")
	l := Listener{
		Sites: []Site{
			{Enable: true, Domains: []string{"*.page.test"}, Type: TypeText, StatusCode: 200, ContentType: "text/plain",
				Text: "sub={1} host={host} p={path} q={args} port={STUN_wz_PORT} js=a{2} keep={unknown}", ResponseHeaders: []string{"X-Sub: {1}"}},
			{Enable: true, Domains: []string{"*.html.test"}, Type: TypeText, StatusCode: 200, ContentType: "text/html; charset=utf-8",
				Text: "<p>{Args}</p>"},
			{Enable: true, Domains: []string{"*.json.test"}, Type: TypeText, StatusCode: 200, ContentType: "application/json",
				Text: `{"q":"{Args}"}`},
			{Enable: true, Domains: []string{"gone.test"}, Type: TypeText, StatusCode: 200, ContentType: "text/plain",
				Text: "{STUN_none_PORT}"},
		},
		Default: Site{Enable: true, Type: TypeText, Text: "default", StatusCode: 404},
	}
	addr, _ := startRunner(t, l, nil, nil)
	c := noRedirect()

	resp, body := get(t, c, addr, "abc.page.test", "/x/y?k=1", nil)
	want := "sub=abc host=abc.page.test p=/x/y q=?k=1 port=51234 js=a{2} keep={unknown}"
	if body != want || resp.Header.Get("X-Sub") != "abc" {
		t.Fatalf("变量展开异常: %q hdr=%q", body, resp.Header.Get("X-Sub"))
	}
	// HTML 正文转义查询串
	_, body = get(t, c, addr, "a.html.test", "/?x=%3Cscript%3Ealert(1)%3C/script%3E&y=%22", nil)
	if strings.Contains(body, "<script>") || !strings.Contains(body, "&amp;y=") {
		t.Fatalf("HTML 正文应转义: %q", body)
	}
	// 原始查询串里直接带 < " 的请求
	req, _ := http.NewRequest("GET", "http://"+addr+"/?q=1", nil)
	req.Host = "a.html.test"
	req.URL.RawQuery = `<img src=x onerror=1>"`
	r, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	buf := make([]byte, 512)
	n, _ := r.Body.Read(buf)
	if strings.Contains(string(buf[:n]), "<img") {
		t.Fatalf("原始查询串未转义: %q", buf[:n])
	}
	// JSON 正文转义双引号
	req, _ = http.NewRequest("GET", "http://"+addr+"/", nil)
	req.Host = "a.json.test"
	req.URL.RawQuery = `a"b`
	r2, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Body.Close()
	n, _ = r2.Body.Read(buf)
	if got := string(buf[:n]); got != `{"q":"a\"b"}` {
		t.Fatalf("JSON 正文应转义: %q", got)
	}
	// STUN 规则无地址：503，不透露规则名
	resp, body = get(t, c, addr, "gone.test", "/", nil)
	if resp.StatusCode != 503 || strings.Contains(body, "none") {
		t.Fatalf("无地址应返回 503: %d %q", resp.StatusCode, body)
	}
	// 非法 Host：400
	resp, _ = get(t, c, addr, "a&b.page.test", "/", nil)
	if resp.StatusCode != 400 {
		t.Fatalf("非法 Host 应返回 400: %d", resp.StatusCode)
	}
}

// 反向代理的请求头值支持变量，后端可由此拿到通配符匹配的子域名等信息（后端地址仍固定）
func TestProxyRequestHeaderVars(t *testing.T) {
	var got http.Header
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		_, _ = w.Write([]byte("ok"))
	}))
	defer backend.Close()
	l := Listener{
		Sites: []Site{{Enable: true, Domains: []string{"*.app.test"}, Targets: []string{backend.URL},
			RequestHeaders: []string{"X-Tenant: {1}", "X-Orig: {host}{path}", "X-Bad: {STUN_none_PORT}", "X-Plain: literal"}}},
		Default: Site{Enable: true, Type: TypeText, Text: "default", StatusCode: 404},
	}
	addr, _ := startRunner(t, l, nil, nil)
	_, _ = get(t, noRedirect(), addr, "acme.app.test", "/p", nil)
	if got.Get("X-Tenant") != "acme" || got.Get("X-Orig") != "acme.app.test/p" || got.Get("X-Plain") != "literal" {
		t.Fatalf("请求头变量异常: %v", got)
	}
	if got.Get("X-Bad") != "" {
		t.Fatalf("变量无法确定时应跳过该请求头: %v", got)
	}
	// 访客自带的同名头被覆盖，不能伪造租户
	_, _ = get(t, noRedirect(), addr, "acme.app.test", "/", map[string]string{"X-Tenant": "evil"})
	if got.Get("X-Tenant") != "acme" {
		t.Fatalf("同名请求头应被覆盖: %v", got)
	}
	// 变量展开失败（Host 含 & 等非法字符、STUN 无地址）时，访客自带的同名头也必须删掉，不能透传
	_, _ = get(t, noRedirect(), addr, "x&y.app.test", "/", map[string]string{"X-Tenant": "victim", "X-Bad": "forged"})
	if got.Get("X-Tenant") != "" || got.Get("X-Bad") != "" {
		t.Fatalf("展开失败时应删除访客自带的同名头: %v", got)
	}
}

// 精确域名站点没有可捕获的 {1}，原样保留（兼容升级前写在固定文本里的 /\d{1}/）
func TestTextExactDomainKeepsOne(t *testing.T) {
	l := Listener{
		Sites:   []Site{{Enable: true, Domains: []string{"exact.test"}, Type: TypeText, StatusCode: 200, ContentType: "text/plain", Text: `re=/\d{1}/ h={host}`}},
		Default: Site{Enable: true, Type: TypeText, Text: "default", StatusCode: 404},
	}
	addr, _ := startRunner(t, l, nil, nil)
	if _, body := get(t, noRedirect(), addr, "exact.test", "/", nil); body != `re=/\d{1}/ h=exact.test` {
		t.Fatalf("精确域名站点的 {1} 应原样保留: %q", body)
	}
}

// {time} 在正文与响应头中显示空格（%20 写法只用于跳转地址）
func TestTextTimeVarPlainSpace(t *testing.T) {
	l := Listener{
		Sites: []Site{{Enable: true, Domains: []string{"*.time.test"}, Type: TypeText, StatusCode: 200, ContentType: "text/plain",
			Text: "t={time}", ResponseHeaders: []string{"X-T: {time}"}}},
		Default: Site{Enable: true, Type: TypeText, Text: "default", StatusCode: 404},
	}
	addr, _ := startRunner(t, l, nil, nil)
	resp, body := get(t, noRedirect(), addr, "a.time.test", "/", nil)
	if strings.Contains(body, "%20") || strings.Contains(resp.Header.Get("X-T"), "%20") || !strings.Contains(body, " ") {
		t.Fatalf("{time} 不应含 %%20: %q hdr=%q", body, resp.Header.Get("X-T"))
	}
}

// 保存校验：文本中的 {2}、JS 正则等字面内容原样保留，不拦保存
func TestTextValidateKeepsBraces(t *testing.T) {
	s := Site{Enable: true, Domains: []string{"a.test"}, Type: TypeText, StatusCode: 200, ContentType: "text/javascript", Text: "/a{2}/.test(x); {1} {nope}"}
	if err := s.validate(false); err != nil {
		t.Fatalf("文本含 {2} 不应拦截保存: %v", err)
	}
}

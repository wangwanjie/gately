package webservice

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// TestSiteTemplates 验证模板沿用站点设置、去掉标识与密钥字段并提示被去掉的已设置项，只列出反向代理站点。
func TestSiteTemplates(t *testing.T) {
	m := New(nil, nil)
	src := Site{Key: "s1", Name: "相册", Enable: true, Group: "家", Domains: []string{"a.test"}, Type: TypeProxy, Targets: []string{"http://10.0.0.2:2283"},
		Remark: "备注", BasicAuth: true, Users: []string{"u:$2a$10$hash"}, ShareLinks: []ShareLink{{Key: "x", Token: "tok"}},
		Locations: []Location{{Prefix: "/api", Targets: []string{"http://10.0.0.3"}}}, UpstreamProxy: "socks5://u:p@1.2.3.4:1080",
		WAF: "w1", IPMode: IPModeWhitelist, IPList: []string{"10.0.0.0/8"}, ForwardedHeaders: true,
		ClientTimeouts: ClientTimeouts{ReadIdle: 300, WriteIdle: 300}, RequestHeaders: []string{"X-A: 1"}}
	m.cfg.Listeners = []Listener{{Key: "l1", Name: "HTTPS", Sites: []Site{src,
		{Key: "s2", Type: TypeRedirect, Domains: []string{"r.test"}, RedirectTo: "https://x"}}}}
	rec := httptest.NewRecorder()
	m.handleSiteTemplates(rec, httptest.NewRequest(http.MethodGet, "/site-templates", nil))
	var out []SiteTemplateView
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].Key != "s1" || out[0].Listener != "l1" || out[0].Name != "相册" {
		t.Fatalf("应只列出反向代理站点: %+v", out)
	}
	tpl := out[0]
	for _, k := range []string{"key", "name", "domains", "targets", "users", "shareLinks", "locations", "upstreamProxy", "remark", "group", "enable", "redirectTo"} {
		if _, ok := tpl.Site[k]; ok {
			t.Fatalf("模板不应包含 %s", k)
		}
	}
	for _, k := range []string{"waf", "ipMode", "ipList", "forwardedHeaders", "clientTimeouts", "requestHeaders", "basicAuth"} {
		if _, ok := tpl.Site[k]; !ok {
			t.Fatalf("模板应沿用 %s", k)
		}
	}
	for _, k := range []string{"users", "shareLinks", "locations", "upstreamProxy"} {
		if !slices.Contains(tpl.Omitted, k) {
			t.Fatalf("应提示 %s 未带上: %v", k, tpl.Omitted)
		}
	}
	if slices.Contains(tpl.Omitted, "favicon") || slices.Contains(tpl.Omitted, "knockGrant") {
		t.Fatalf("未设置的字段不应提示: %v", tpl.Omitted)
	}
	// 密钥与凭据不出现在输出中
	body := rec.Body.String()
	for _, secret := range []string{"$2a$10$hash", "tok", "u:p@"} {
		if strings.Contains(body, secret) {
			t.Fatalf("模板输出不应包含 %q", secret)
		}
	}
	// 模板可作为站点配置的一部分反序列化（结构与站点配置相同）
	b, _ := json.Marshal(tpl.Site)
	var back Site
	if err := json.Unmarshal(b, &back); err != nil || back.WAF != "w1" || back.ClientTimeouts.ReadIdle != 300 {
		t.Fatalf("模板应能按站点结构解析: %v %+v", err, back)
	}
}

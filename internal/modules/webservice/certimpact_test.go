package webservice

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/modules/ssl"
)

// fakeMatcher 按「名称后缀 → 证书」模拟证书模块的选择，without 指定的证书视为不存在。
type fakeMatcher struct {
	certs []struct{ key, suffix string }
}

func (f fakeMatcher) CertFor(names []string, without string) map[string]ssl.CertMatch {
	out := map[string]ssl.CertMatch{}
	for _, n := range names {
		for _, c := range f.certs {
			if c.key != without && strings.HasSuffix(n, c.suffix) {
				out[n] = ssl.CertMatch{Key: c.key, Name: c.key}
				break
			}
		}
	}
	return out
}

// TestCertImpact 验证只列出当前使用该证书的 HTTPS 站点域名，给出替代证书或标明没有替代，非 HTTPS 监听与兜底域名不计入。
func TestCertImpact(t *testing.T) {
	m := New(nil, nil)
	m.cfg.Listeners = []Listener{
		{Key: "s", Name: "secure", Enable: true, TLS: true, Sites: []Site{
			{Key: "nas", Name: "NAS", Enable: true, Domains: []string{"nas.example.com", "*"}},
			{Key: "media", Enable: false, Domains: []string{"*.media.example.com"}},
			{Key: "other", Enable: true, Domains: []string{"x.other.org"}},
		}, Default: Site{Key: "default", Enable: true, Domains: []string{"fallback.example.com"}}},
		{Key: "p", Enable: true, TLS: false, Sites: []Site{{Key: "plain", Enable: true, Domains: []string{"plain.example.com"}}}},
	}
	// nas.example.com 与 fallback 由 exact 提供，去掉后 nas 由 wild 接替；media 由 wild 提供
	fm := fakeMatcher{certs: []struct{ key, suffix string }{{"exact", "nas.example.com"}, {"exact", "fallback.example.com"}, {"wild", "example.com"}}}
	imp := m.certImpact(fm, "exact")
	if len(imp.Sites) != 2 {
		t.Fatalf("应有两个域名使用 exact: %+v", imp.Sites)
	}
	for _, s := range imp.Sites {
		if s.Alternative == nil || s.Alternative.Key != "wild" {
			t.Fatalf("%s 应由 wild 接替: %+v", s.Domain, s.Alternative)
		}
	}
	if !imp.Sites[1].Default || imp.Sites[0].SiteName != "NAS" {
		t.Fatalf("站点信息异常: %+v", imp.Sites)
	}
	imp = m.certImpact(fm, "wild")
	if len(imp.Sites) != 1 || imp.Sites[0].Domain != "*.media.example.com" || imp.Sites[0].Enabled || imp.Sites[0].Alternative != nil {
		t.Fatalf("通配站点应计入且没有替代: %+v", imp.Sites)
	}
	before := imp.Revision
	m.cfg.Listeners[0].Sites[1].Enable = true
	if m.certImpact(fm, "wild").Revision == before {
		t.Fatal("配置变化后摘要应不同")
	}

	// 接口：缺少参数 400；没有证书模块时 503
	rec := httptest.NewRecorder()
	m.handleCertImpact(rec, httptest.NewRequest(http.MethodGet, "/cert-impact", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("缺少参数应返回 400，得到 %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	m.handleCertImpact(rec, httptest.NewRequest(http.MethodGet, "/cert-impact?cert=x", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("没有证书模块应返回 503，得到 %d", rec.Code)
	}
}

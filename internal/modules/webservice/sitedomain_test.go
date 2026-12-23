package webservice

import (
	"strings"
	"testing"
)

// TestNormalizeSiteDomainPathSuffix 域名后的 /* 与 / 等同只写域名，其余路径报错并提示改用分路径后端或路径规则（#220）。
func TestNormalizeSiteDomainPathSuffix(t *testing.T) {
	ok := map[string]string{
		"a.b.com/*":         "a.b.com",
		" A.B.com/ ":        "a.b.com",
		"*.example.com/*":   "*.example.com",
		"192.168.1.2/*":     "192.168.1.2",
		"[2001:db8::1]/*":   "2001:db8::1",
		"例子.测试/*":           "xn--fsqu00a.xn--0zwm56d",
		"share.example.com": "share.example.com",
	}
	for in, want := range ok {
		got, err := normalizeSiteDomain(in)
		if err != nil || got != want {
			t.Errorf("normalizeSiteDomain(%q) = %q, %v，期望 %q", in, got, err, want)
		}
	}
	pathErr := []string{"a.b.com/s/*", "a.b.com/admin", "a.b.com//*"}
	for _, in := range pathErr {
		_, err := normalizeSiteDomain(in)
		if err == nil || !strings.Contains(err.Error(), "路径规则") {
			t.Errorf("normalizeSiteDomain(%q) 应提示改用路径规则，得到 %v", in, err)
		}
	}
	bad := []string{"/*", "/", "a.b.com:8080/*", "https://a.b.com/*", "user@a.b.com/*", "a b.com/*"}
	for _, in := range bad {
		if _, err := normalizeSiteDomain(in); err == nil || !strings.Contains(err.Error(), "格式错误") {
			t.Errorf("normalizeSiteDomain(%q) 应报格式错误，得到 %v", in, err)
		}
	}
}

// TestSiteValidateDomainWildcardPath 保存站点时 a.b.com/* 存为 a.b.com，并与已有的同名域名去重。
func TestSiteValidateDomainWildcardPath(t *testing.T) {
	s := Site{Name: "share", Type: TypeProxy, Targets: []string{"http://127.0.0.1:5666"}, Domains: []string{"a.b.com/*", "a.b.com"}}
	if err := s.validate(false); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(s.Domains) != 1 || s.Domains[0] != "a.b.com" {
		t.Fatalf("Domains = %v，期望 [a.b.com]", s.Domains)
	}
	s = Site{Name: "share", Type: TypeProxy, Targets: []string{"http://127.0.0.1:5666"}, Domains: []string{"a.b.com/s/*"}}
	if err := s.validate(false); err == nil {
		t.Fatal("带路径的域名应报错")
	}
}

// TestSplitDomainsWildcardPath 导入外部配置时 a.b.com/* 按整个域名导入，带其他路径的写法列为无法使用。
func TestSplitDomainsWildcardPath(t *testing.T) {
	ok, bad := splitDomains([]string{"a.b.com/*", "c.d.com/api/*", "e.f.com"})
	if strings.Join(ok, ",") != "a.b.com,e.f.com" || strings.Join(bad, ",") != "c.d.com/api/*" {
		t.Fatalf("ok=%v bad=%v", ok, bad)
	}
	if _, err := normalizeBatchDomains([]string{"a.b.com/*"}); err != nil {
		t.Fatalf("批量设置应接受 a.b.com/*：%v", err)
	}
}

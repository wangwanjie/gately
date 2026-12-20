package ssl

import (
	"testing"
	"time"
)

// 没有可用证书时按优先级说明原因：申请中、申请失败、已过期、已停用、尚未签发；有效证书与无关证书不作解释。
func TestCertMissingReason(t *testing.T) {
	now := time.Now()
	expiredC, expiredK := selfSigned(t, []string{"old.example.com"}, now.Add(-48*time.Hour), now.Add(-time.Hour))
	validC, validK := selfSigned(t, []string{"*.ok.example.com"}, now.Add(-time.Hour), now.Add(30*24*time.Hour))
	m := New()
	m.cfg.Certs = []Cert{
		{Key: "c1", Remark: "旧证书", Enable: true, Source: SourceUpload, CertPEM: expiredC, KeyPEM: expiredK},
		{Key: "c2", Enable: false, Source: SourceUpload, CertPEM: validC, KeyPEM: validK},
		{Key: "c3", Remark: "申请中", Enable: true, Source: SourceACME, ACME: ACMEConfig{Domains: []string{"new.example.com"}}},
		{Key: "c4", Remark: "失败", Enable: true, Source: SourceACME, ACME: ACMEConfig{Domains: []string{"*.bad.example.com"}}},
		{Key: "c5", Remark: "待签发", Enable: true, Source: SourceACME, ACME: ACMEConfig{Domains: []string{"wait.example.com", "old.example.com"}}},
		{Key: "c6", Remark: "有效", Enable: true, Source: SourceUpload, CertPEM: validC, KeyPEM: validK},
	}
	m.states["c3"] = &CertState{Obtaining: true}
	m.states["c4"] = &CertState{LastError: "DNS 验证失败"}

	cases := []struct {
		name, reason, cert, detail string
	}{
		{"old.example.com", MissingExpired, "旧证书", ""},
		{"new.example.com", MissingObtaining, "申请中", ""},
		{"x.bad.example.com", MissingFailed, "失败", "DNS 验证失败"},
		{"wait.example.com", MissingPending, "待签发", ""},
		// 有效证书覆盖时不解释（停用的同名证书被忽略）
		{"a.ok.example.com", "", "", ""},
		// 通配证书只覆盖下一级子域名
		{"a.b.bad.example.com", "", "", ""},
		{"none.example.com", "", "", ""},
		{"", "", "", ""},
	}
	for _, c := range cases {
		reason, cert, detail := m.CertMissingReason(c.name)
		if reason != c.reason || cert != c.cert || (c.detail != "" && detail != c.detail) {
			t.Errorf("%q: got %q %q %q", c.name, reason, cert, detail)
		}
	}
	if _, _, d := m.CertMissingReason("OLD.example.com."); d == "" {
		t.Fatal("过期证书应给出到期时间")
	}
	// 只有停用的证书覆盖时报告已停用
	m.cfg.Certs = m.cfg.Certs[:2]
	if r, cert, _ := m.CertMissingReason("a.ok.example.com"); r != MissingDisabled || cert != "c2" {
		t.Fatalf("停用: %q %q", r, cert)
	}
}

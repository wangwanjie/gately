package ssl

import (
	"crypto/tls"
	"crypto/x509"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestCertForMatchesHandshake 验证变更影响分析选出的证书与握手实际选用的证书一致，并能计算删除某张证书后的替代证书。
func TestCertForMatchesHandshake(t *testing.T) {
	m := newTestModule(t)
	now := time.Now()
	exactC, exactK := selfSigned(t, []string{"nas.example.com"}, now, now.Add(48*time.Hour))
	wildC, wildK := selfSigned(t, []string{"*.example.com", "example.com"}, now, now.Add(24*time.Hour))
	longC, longK := selfSigned(t, []string{"*.example.com"}, now, now.Add(72*time.Hour))
	m.cfg.Certs = []Cert{
		{Key: "exact", Remark: "精确", Enable: true, Source: SourceUpload, CertPEM: exactC, KeyPEM: exactK},
		{Key: "wild", Enable: true, Source: SourceUpload, CertPEM: wildC, KeyPEM: wildK},
		{Key: "long", Remark: "长期", Enable: true, Source: SourceUpload, CertPEM: longC, KeyPEM: longK},
	}
	m.rebuildTLSLocked()
	names := []string{"nas.example.com", "NAS.example.com.", "web.example.com", "example.com", "a.b.example.com", "other.org"}
	got := m.CertFor(names, "")
	// 与握手结果逐个核对：按证书内容反查 key
	keyOf := func(c *tls.Certificate) string {
		leaf, _ := x509.ParseCertificate(c.Certificate[0])
		for _, cc := range m.cfg.Certs {
			info, _ := certInfo(cc.CertPEM)
			if info.NotAfter.Equal(leaf.NotAfter.UTC()) || info.NotAfter.Equal(leaf.NotAfter) {
				if strings.Join(info.Domains, ",") == strings.Join(leaf.DNSNames, ",") {
					return cc.Key
				}
			}
		}
		return ""
	}
	for _, n := range names {
		c, err := m.GetCertificate(&tls.ClientHelloInfo{ServerName: n})
		want := ""
		if err == nil {
			want = keyOf(c)
		}
		if got[n].Key != want {
			t.Fatalf("%s: 分析选出 %q，握手选用 %q", n, got[n].Key, want)
		}
	}
	if got["web.example.com"].Key != "long" || got["web.example.com"].Name != "长期" {
		t.Fatalf("同名覆盖时应选到期最晚的证书: %+v", got["web.example.com"])
	}
	if got["example.com"].Key != "wild" || got["example.com"].Name != "*.example.com" {
		t.Fatalf("没有备注时显示名应为第一个域名: %+v", got["example.com"])
	}
	// 去掉精确证书后 nas 由通配证书接替；去掉 wild 后 example.com 没有替代
	alt := m.CertFor(names, "exact")
	if alt["nas.example.com"].Key != "long" {
		t.Fatalf("替代证书应为 long: %+v", alt["nas.example.com"])
	}
	alt = m.CertFor(names, "wild")
	if _, ok := alt["example.com"]; ok {
		t.Fatalf("example.com 不应有替代证书: %+v", alt)
	}
	// 计算替代证书不改变握手使用的索引
	if c, _ := m.GetCertificate(&tls.ClientHelloInfo{ServerName: "example.com"}); c == nil || keyOf(c) != "wild" {
		t.Fatal("计算替代证书后握手结果不应改变")
	}
}

// TestCertForConcurrent 并发计算替代证书与握手，不出现数据竞争。
func TestCertForConcurrent(t *testing.T) {
	m := newTestModule(t)
	now := time.Now()
	c, k := selfSigned(t, []string{"*.example.com"}, now, now.Add(time.Hour))
	m.cfg.Certs = []Cert{{Key: "w", Enable: true, Source: SourceUpload, CertPEM: c, KeyPEM: k}}
	m.rebuildTLSLocked()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				if i%2 == 0 {
					_ = m.CertFor([]string{"a.example.com"}, "w")
				} else if _, err := m.GetCertificate(&tls.ClientHelloInfo{ServerName: "a.example.com"}); err != nil {
					t.Error(err)
					return
				}
			}
		}(i)
	}
	wg.Wait()
}

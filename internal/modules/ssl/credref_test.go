package ssl

import (
	"testing"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/dnscreds"
	"github.com/wangwanjie/gately/internal/dnsprovider"
)

func initCreds(t *testing.T, provider string) dnscreds.Credential {
	t.Helper()
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := dnscreds.Default.Init(st); err != nil {
		t.Fatal(err)
	}
	c, err := dnscreds.Default.Create(dnscreds.Credential{Name: "凭据", Provider: provider, Credentials: dnsprovider.Credentials{ID: "ak", Secret: "shared"}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// 证书引用已保存的凭据：保存时服务商取自凭据、不保存就地凭据；签发前解析出凭据明文；
// 改用 HTTP-01 时清掉引用；引用不存在或不支持 ACME 的凭据时拒绝保存。
func TestCertCredentialRef(t *testing.T) {
	cred := initCreds(t, "alidns")
	s := defaultSettings()
	c := Cert{Key: "c1", Source: SourceACME, ACME: ACMEConfig{
		Domains: []string{"example.com"}, Email: "a@b.c", Provider: "cloudflare",
		Credentials: dnsprovider.Credentials{Secret: "inline"}, CredentialKey: cred.Key,
	}}
	if err := c.Validate(s); err != nil {
		t.Fatal(err)
	}
	if c.ACME.Provider != "alidns" || c.ACME.Credentials.Secret != "" {
		t.Fatalf("服务商应取自凭据、不保存就地凭据: %+v", c.ACME)
	}
	cfg := c.ACME
	if err := cfg.resolveCredential(); err != nil {
		t.Fatal(err)
	}
	if cfg.Provider != "alidns" || cfg.Credentials.Secret != "shared" || c.ACME.Credentials.Secret != "" {
		t.Fatalf("签发前应解析出凭据，且不改动配置: %+v / %+v", cfg, c.ACME)
	}
	users := credentialUsers([]Cert{c, {Key: "c2", Source: SourceUpload, ACME: ACMEConfig{CredentialKey: cred.Key}}})
	if len(users[cred.Key]) != 1 || users[cred.Key][0].Name != "example.com" {
		t.Fatalf("只有 ACME DNS 证书算引用: %+v", users)
	}

	httpCert := c
	httpCert.ACME.Challenge = ChallengeHTTP
	if err := httpCert.Validate(s); err != nil {
		t.Fatal(err)
	}
	if httpCert.ACME.CredentialKey != "" {
		t.Fatal("HTTP-01 不应保留凭据引用")
	}

	missing := c
	missing.ACME.CredentialKey = "missing"
	if err := missing.Validate(s); err == nil {
		t.Fatal("引用不存在的凭据应拒绝保存")
	}
	if err := missing.ACME.resolveCredential(); err == nil {
		t.Fatal("凭据已删除时签发应失败")
	}
	noTXT := initCreds(t, "namecheap")
	unsupported := c
	unsupported.ACME.CredentialKey = noTXT.Key
	if err := unsupported.Validate(s); err == nil {
		t.Fatal("不支持 ACME DNS 验证的服务商应拒绝")
	}
}

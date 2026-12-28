package ssl

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-acme/lego/v4/challenge/dns01"
	"github.com/miekg/dns"

	"github.com/wangwanjie/gately/internal/dnsprovider"
)

// singleTXT 模拟 DuckDNS：整个域名只有一条 TXT，新值覆盖旧值，写到假 DNS 的 _acme-challenge 上。
type singleTXT struct {
	zone *cnameZone
	adds int
}

func (s *singleTXT) Upsert(context.Context, dnsprovider.Record) (string, error) { return "", nil }
func (s *singleTXT) AddTXT(_ context.Context, zone, sub, value string) error {
	s.adds++
	s.zone.setTXT(sub+"."+zone+".", value)
	return nil
}
func (s *singleTXT) DeleteTXT(_ context.Context, zone, sub, _ string) error {
	s.zone.setTXT(sub+"."+zone+".", "")
	return nil
}
func (s *singleTXT) TXTInterval() time.Duration { return time.Second }
func (s *singleTXT) TXTZone() string            { return "duckdns.org" }

// 只能保存一条 TXT 的服务商逐个验证并使用固定主域名，其他服务商仍并行验证。
func TestChallengeProviderSequential(t *testing.T) {
	duck, err := dnsprovider.New("duckdns", dnsprovider.Credentials{Secret: "tok"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	txt, err := dnsprovider.AsTXT(duck)
	if err != nil {
		t.Fatal(err)
	}
	s := &dnsSolver{txt: txt, timeout: time.Minute, targets: map[string]challengeTarget{
		"foo.duckdns.org": {fqdn: "_acme-challenge.foo.duckdns.org."},
		"example.com":     {fqdn: "_acme-challenge.example.com."},
	}}
	ch := dns01.NewChallenge(nil, nil, challengeProvider(s))
	if ok, interval := ch.Sequential(); !ok || interval != time.Minute {
		t.Fatalf("DuckDNS 应逐个验证: %v %v", ok, interval)
	}
	for _, d := range []string{"foo.duckdns.org", "*.foo.duckdns.org"} {
		if zone, sub, _, err := s.locate(d, "key"); err != nil || zone != "duckdns.org" || sub != "_acme-challenge.foo" {
			t.Fatalf("%s: %s / %s / %v", d, zone, sub, err)
		}
	}
	if _, _, _, err := s.locate("example.com", "key"); err == nil {
		t.Fatal("不属于 duckdns.org 的验证记录应报错")
	}

	cf, _ := dnsprovider.New("cloudflare", dnsprovider.Credentials{Secret: "tok"}, nil)
	txt, _ = dnsprovider.AsTXT(cf)
	s = &dnsSolver{txt: txt}
	if ok, _ := dns01.NewChallenge(nil, nil, challengeProvider(s)).Sequential(); ok || s.zone != "" {
		t.Fatal("Cloudflare 应保持并行验证且不设固定主域名")
	}
}

// TestPebbleSingleTXTWildcard 用 Pebble 为 foo.duckdns.org 与 *.foo.duckdns.org 签发同一张证书：
// 两个验证值写在同一条 TXT 上，逐个验证才能都通过。需要 GATELY_PEBBLE_BIN 与 GATELY_PEBBLE_SRC。
func TestPebbleSingleTXTWildcard(t *testing.T) {
	bin, src := os.Getenv("GATELY_PEBBLE_BIN"), os.Getenv("GATELY_PEBBLE_SRC")
	if bin == "" || src == "" {
		t.Skip("未设置 GATELY_PEBBLE_BIN / GATELY_PEBBLE_SRC")
	}
	z := &cnameZone{zone: "duckdns.org."}
	dnsAddr := startFakeDNS(t, "127.0.0.1:0", z)
	// Pebble 用 TCP 查询 DNS，在同一端口再监听 TCP
	ln, err := net.Listen("tcp", dnsAddr)
	if err != nil {
		t.Fatal(err)
	}
	tcpDNS := &dns.Server{Listener: ln, Handler: z}
	go func() {
		_ = tcpDNS.ActivateAndServe()
	}()
	t.Cleanup(func() { ln.Close() })
	single := &singleTXT{zone: z}
	dnsprovider.Register(dnsprovider.Meta{Name: "test-single-txt", Title: "test", SupportsACME: true},
		func(dnsprovider.Credentials, *http.Client) (dnsprovider.Provider, error) { return single, nil })

	acmePort, mgmtPort := freePort(t), freePort(t)
	cfgPath := filepath.Join(t.TempDir(), "pebble.json")
	cfg := fmt.Sprintf(`{"pebble":{"listenAddress":"127.0.0.1:%d","managementListenAddress":"127.0.0.1:%d",
		"certificate":"%s/test/certs/localhost/cert.pem","privateKey":"%s/test/certs/localhost/key.pem",
		"httpPort":5002,"tlsPort":5001,"ocspResponderURL":"","externalAccountBindingRequired":false,
		"profiles":{"default":{"description":"default","validityPeriod":7776000}}}}`, acmePort, mgmtPort, src, src)
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	pebble := exec.Command(filepath.Join(bin, "pebble"), "-config", cfgPath, "-dnsserver", dnsAddr)
	pebble.Env = append(os.Environ(), "PEBBLE_VA_NOSLEEP=1", "PEBBLE_WFE_NONCEREJECT=0", "PEBBLE_AUTHZREUSE=0")
	if err := pebble.Start(); err != nil {
		t.Fatal(err)
	}
	defer pebble.Process.Kill()
	waitTCP(t, fmt.Sprintf("127.0.0.1:%d", acmePort))

	acmeHTTPClient = func() *http.Client {
		// 只连接本机的 Pebble 测试实例
		return &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	}
	defer func() { acmeHTTPClient = nil }()

	m := newTestModule(t)
	m.ctx = context.Background()
	c := Cert{Key: "duck", Remark: "duck", Enable: true, Source: SourceACME, ACME: ACMEConfig{
		Domains: []string{"foo.duckdns.org", "*.foo.duckdns.org"}, Email: "test@gately.test", CA: "custom",
		DirectoryURL: fmt.Sprintf("https://127.0.0.1:%d/dir", acmePort),
		Challenge:    ChallengeDNS, Provider: "test-single-txt",
		Resolvers: []string{dnsAddr}, DisableAuthoritativeCheck: true,
	}}
	if err := c.Validate(m.cfg.Settings); err != nil {
		t.Fatal(err)
	}
	m.cfg.Certs = []Cert{c}
	m.obtainNow("duck")
	if st := m.stateLocked("duck"); st.LastError != "" {
		t.Fatalf("签发失败: %s", st.LastError)
	}
	info, err := certInfo(m.cfg.Certs[0].CertPEM)
	if err != nil || !sameDomains(info.Domains, c.ACME.Domains) {
		t.Fatalf("证书应包含两个域名: %+v %v", info, err)
	}
	if single.adds != 2 {
		t.Fatalf("应写入两次验证值: %d", single.adds)
	}
	if v := z.txt["_acme-challenge.foo.duckdns.org."]; strings.TrimSpace(v) != "" {
		t.Fatalf("验证后应清除 TXT: %q", v)
	}
}

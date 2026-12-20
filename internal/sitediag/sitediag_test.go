package sitediag

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"os"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// fakeDNS 按地址族返回固定记录；delay 大于 0 时等待（或直到上下文结束）后才返回。
type fakeDNS struct {
	v4, v6 []string
	cname  string
	err4   error
	err6   error
	delay  time.Duration
}

func (f fakeDNS) lookup(ctx context.Context, network, host string) ([]net.IP, error) {
	if f.delay > 0 {
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			return nil, &net.DNSError{Err: "timeout", Name: host, IsTimeout: true}
		}
	}
	list, err := f.v4, f.err4
	if network == "ip6" {
		list, err = f.v6, f.err6
	}
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}
	var out []net.IP
	for _, s := range list {
		out = append(out, net.ParseIP(s))
	}
	return out, nil
}

func (f fakeDNS) cnameFn(_ context.Context, host string) (string, error) {
	if f.cname == "" {
		return host + ".", nil
	}
	return f.cname + ".", nil
}

func runDNS(t *testing.T, f fakeDNS, local LocalAddrs) Check {
	t.Helper()
	return CheckDNS(context.Background(), DNSInput{Host: "a.example.com", Local: local, Lookup: f.lookup, CNAME: f.cnameFn, Timeout: 300 * time.Millisecond})
}

func addrs(list ...string) []netip.Addr {
	var out []netip.Addr
	for _, s := range list {
		out = append(out, netip.MustParseAddr(s))
	}
	return out
}

// codes 返回检查中出现的证据代码与状态。
func codes(c Check) map[string]Status {
	out := map[string]Status{}
	for _, e := range c.Evidence {
		out[e.Code] = e.Status
	}
	return out
}

func evidence(t *testing.T, c Check, code string) Evidence {
	t.Helper()
	for _, e := range c.Evidence {
		if e.Code == code {
			return e
		}
	}
	t.Fatalf("缺少证据 %s: %+v", code, c.Evidence)
	return Evidence{}
}

// A 指向本机、AAAA 指向别处：报告分歧，并指出 AAAA 的地址。
func TestDNSDivergentAAAA(t *testing.T) {
	local := LocalAddrs{Public: addrs("203.0.113.10", "2001:db8::10")}
	c := runDNS(t, fakeDNS{v4: []string{"203.0.113.10"}, v6: []string{"2001:db8::99"}}, local)
	if c.Status != StatusWarn {
		t.Fatalf("status = %s, %+v", c.Status, c.Evidence)
	}
	e := evidence(t, c, "dns.divergent")
	if e.Params["ok"] != "A" || e.Params["bad"] != "AAAA" || e.Params["addrs"] != "2001:db8::99" {
		t.Fatalf("divergent params = %+v", e.Params)
	}
	got := codes(c)
	if got["dns.local"] != StatusOK || got["dns.notLocal"] != StatusWarn {
		t.Fatalf("各地址族判断错误: %+v", got)
	}
}

// AAAA 指向本机、A 指向别处（网卡上直接有公网 IPv6）：同样报告分歧，方向相反。
func TestDNSDivergentA(t *testing.T) {
	local := LocalAddrs{Iface: addrs("2001:db8::10"), Public: addrs("198.51.100.1")}
	c := runDNS(t, fakeDNS{v4: []string{"198.51.100.200"}, v6: []string{"2001:db8::10"}}, local)
	e := evidence(t, c, "dns.divergent")
	if e.Params["ok"] != "AAAA" || e.Params["bad"] != "A" {
		t.Fatalf("divergent params = %+v", e.Params)
	}
}

// 两个地址族都指向本机时正常，没有分歧。
func TestDNSBothLocal(t *testing.T) {
	local := LocalAddrs{Public: addrs("203.0.113.10", "2001:db8::10")}
	c := runDNS(t, fakeDNS{v4: []string{"203.0.113.10"}, v6: []string{"2001:db8::10"}}, local)
	if c.Status != StatusOK {
		t.Fatalf("status = %s, %+v", c.Status, c.Evidence)
	}
	if _, ok := codes(c)["dns.divergent"]; ok {
		t.Fatal("不应报告分歧")
	}
}

// 不知道本机公网 IPv6 时 AAAA 记录无法判断，只给说明，不误报分歧。
func TestDNSUnknownFamilyNoDivergence(t *testing.T) {
	local := LocalAddrs{Public: addrs("203.0.113.10")}
	c := runDNS(t, fakeDNS{v4: []string{"203.0.113.10"}, v6: []string{"2001:db8::99"}}, local)
	got := codes(c)
	if got["dns.publicUnknown"] != StatusInfo {
		t.Fatalf("应为无法判断: %+v", got)
	}
	if _, ok := got["dns.divergent"]; ok || c.Status != StatusOK {
		t.Fatalf("不应报告分歧: %s %+v", c.Status, got)
	}
}

// CNAME 指向 CDN：两个地址族都按 CDN 判断，并给出服务商。
func TestDNSCDNByCNAME(t *testing.T) {
	local := LocalAddrs{Public: addrs("203.0.113.10")}
	c := runDNS(t, fakeDNS{cname: "a.example.com.w.kunlunca.com", v4: []string{"198.18.0.5"}, v6: []string{"2001:db8:1::5"}}, local)
	got := codes(c)
	if got["dns.viaCdn"] != StatusOK || got["dns.cname"] != StatusInfo {
		t.Fatalf("应识别为 CDN: %+v", c.Evidence)
	}
	if evidence(t, c, "dns.cdn").Params["provider"] != "Alibaba Cloud CDN" {
		t.Fatalf("服务商识别错误: %+v", c.Evidence)
	}
	if c.Status != StatusOK {
		t.Fatalf("status = %s", c.Status)
	}
}

// 开启代理的 Cloudflare 记录直接返回边缘地址，按地址段识别。
func TestDNSCDNByAddr(t *testing.T) {
	c := runDNS(t, fakeDNS{v4: []string{"104.16.1.1"}, v6: []string{"2606:4700::1"}}, LocalAddrs{Public: addrs("203.0.113.10", "2001:db8::10")})
	if evidence(t, c, "dns.cdn").Params["provider"] != "Cloudflare" {
		t.Fatalf("应识别 Cloudflare: %+v", c.Evidence)
	}
	if _, ok := codes(c)["dns.divergent"]; ok {
		t.Fatal("两个地址族都经 CDN，不应报告分歧")
	}
}

// 一个地址族经 CDN、另一个直连本机：部分访客绕过 CDN，报告警告。
func TestDNSDivergentCDN(t *testing.T) {
	local := LocalAddrs{Public: addrs("2001:db8::10")}
	c := runDNS(t, fakeDNS{v4: []string{"104.16.1.1"}, v6: []string{"2001:db8::10"}}, local)
	e := evidence(t, c, "dns.divergentCdn")
	if e.Status != StatusWarn || e.Params["direct"] != "AAAA" || e.Params["cdn"] != "A" {
		t.Fatalf("divergentCdn = %+v", e)
	}
}

// 没有任何记录：解析失败为错误。
func TestDNSNoRecords(t *testing.T) {
	c := runDNS(t, fakeDNS{}, LocalAddrs{})
	if c.Status != StatusError || codes(c)["dns.none"] != StatusError {
		t.Fatalf("status = %s %+v", c.Status, c.Evidence)
	}
}

// 解析超时：在时限内返回警告，不当作记录不存在。
func TestDNSTimeout(t *testing.T) {
	start := time.Now()
	c := runDNS(t, fakeDNS{v4: []string{"203.0.113.10"}, delay: time.Hour}, LocalAddrs{})
	if time.Since(start) > 3*time.Second {
		t.Fatal("超时没有生效")
	}
	if codes(c)["dns.timeout"] != StatusWarn {
		t.Fatalf("应为超时: %+v", c.Evidence)
	}
}

// 调用方取消时立即结束，不给出结论。
func TestDNSCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f := fakeDNS{v4: []string{"203.0.113.10"}, delay: time.Hour}
	c := CheckDNS(ctx, DNSInput{Host: "a.example.com", Lookup: f.lookup, CNAME: f.cnameFn, Timeout: time.Minute})
	if c.Status != StatusSkip || codes(c)["dns.canceled"] != StatusSkip {
		t.Fatalf("取消后应跳过: %+v", c)
	}
}

// 内网地址与 IP 字面量。
func TestDNSPrivateAndLiteral(t *testing.T) {
	c := runDNS(t, fakeDNS{v4: []string{"192.168.1.5"}}, LocalAddrs{Public: addrs("203.0.113.10")})
	got := codes(c)
	if got["dns.private"] != StatusInfo || got["dns.familyNone"] != StatusInfo {
		t.Fatalf("内网地址: %+v", got)
	}
	lit := CheckDNS(context.Background(), DNSInput{Host: "203.0.113.10"})
	if codes(lit)["dns.ipLiteral"] != StatusInfo {
		t.Fatalf("IP 字面量: %+v", lit.Evidence)
	}
	empty := CheckDNS(context.Background(), DNSInput{})
	if empty.Status != StatusSkip {
		t.Fatalf("没有域名应跳过: %+v", empty)
	}
}

func TestCDNByName(t *testing.T) {
	cases := map[string]string{
		"x.cdn.cloudflare.net.":       "Cloudflare",
		"d111.cloudfront.net":         "Amazon CloudFront",
		"a.example.com.edgekey.net":   "Akamai",
		"x.cdn.dnsv1.com":             "Tencent Cloud CDN",
		"cdn.dnsv1.com":               "",
		"example.com":                 "",
		"":                            "",
		"evil-cdn.cloudflare.net.com": "",
	}
	for name, want := range cases {
		if got := CDNByName(name); got != want {
			t.Errorf("CDNByName(%q) = %q, want %q", name, got, want)
		}
	}
	if CDNByAddr(netip.MustParseAddr("::ffff:104.16.0.1")) != "Cloudflare" || CDNByAddr(netip.MustParseAddr("8.8.8.8")) != "" {
		t.Fatal("CDNByAddr 结果错误")
	}
}

func TestClassifyErr(t *testing.T) {
	// 连接一个刚关闭的端口：拒绝连接
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	_, dialErr := net.DialTimeout("tcp4", addr, time.Second)
	cases := []struct {
		err  error
		want string
	}{
		{nil, ""},
		{dialErr, ErrRefused},
		{context.Canceled, ErrCanceled},
		{fmt.Errorf("wrap: %w", context.DeadlineExceeded), ErrTimeout},
		{os.ErrDeadlineExceeded, ErrTimeout},
		{&net.DNSError{Err: "no such host", IsNotFound: true}, ErrDNS},
		{&net.DNSError{Err: "timeout", IsTimeout: true}, ErrTimeout},
		{&net.OpError{Op: "read", Err: syscall.ECONNRESET}, ErrReset},
		{&net.OpError{Op: "dial", Err: syscall.EHOSTUNREACH}, ErrUnreachable},
		{x509.UnknownAuthorityError{}, ErrTLS},
		{errors.New("remote error: tls: handshake failure"), ErrTLS},
		{errors.New("something else"), ErrOther},
	}
	for _, c := range cases {
		if got := ClassifyErr(c.err); got != c.want {
			t.Errorf("ClassifyErr(%v) = %q, want %q", c.err, got, c.want)
		}
	}
}

// makeLeaf 生成测试证书；selfSigned 为 false 时由单独的测试 CA 签发。
func makeLeaf(t *testing.T, names []string, notBefore, notAfter time.Time, selfSigned bool) *x509.Certificate {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: names[0]}, DNSNames: names, NotBefore: notBefore, NotAfter: notAfter}
	parent, signer := tmpl, key
	if !selfSigned {
		caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		parent = &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test CA", Organization: []string{"Gately Test"}},
			NotBefore: notBefore, NotAfter: notAfter.Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
		signer = caKey
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, &key.PublicKey, signer)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return leaf
}

func TestCheckLeaf(t *testing.T) {
	now := time.Now()
	valid := makeLeaf(t, []string{"*.example.com"}, now.Add(-time.Hour), now.Add(60*24*time.Hour), false)
	expired := makeLeaf(t, []string{"a.example.com"}, now.Add(-48*time.Hour), now.Add(-time.Hour), false)
	soon := makeLeaf(t, []string{"a.example.com"}, now.Add(-time.Hour), now.Add(3*24*time.Hour), false)
	self := makeLeaf(t, []string{"a.example.com"}, now.Add(-time.Hour), now.Add(30*24*time.Hour), true)

	run := func(leaf *x509.Certificate, name string) Check {
		c := NewCheck(IDCert)
		CheckLeaf(c, leaf, name, now)
		return c.Finish()
	}
	if c := run(valid, "a.example.com"); c.Status != StatusOK || codes(c)["cert.nameOk"] != StatusOK || codes(c)["cert.valid"] != StatusOK {
		t.Fatalf("通配证书应有效: %+v", c.Evidence)
	}
	if e := evidence(t, run(valid, "a.example.com"), "cert.summary"); e.Params["issuer"] != "Gately Test Test CA" || e.Params["names"] != "*.example.com" {
		t.Fatalf("summary = %+v", e.Params)
	}
	// 通配证书不覆盖根域名与多级子域名
	if c := run(valid, "a.b.example.com"); codes(c)["cert.nameMismatch"] != StatusError {
		t.Fatalf("多级子域名应不匹配: %+v", c.Evidence)
	}
	if c := run(expired, "a.example.com"); c.Status != StatusError || codes(c)["cert.expired"] != StatusError {
		t.Fatalf("过期: %+v", c.Evidence)
	}
	if c := run(soon, "a.example.com"); c.Status != StatusWarn || codes(c)["cert.expiring"] != StatusWarn {
		t.Fatalf("即将到期: %+v", c.Evidence)
	}
	if c := run(self, "a.example.com"); codes(c)["cert.selfSigned"] != StatusWarn {
		t.Fatalf("自签: %+v", c.Evidence)
	}
	if c := run(nil, "a.example.com"); c.Status != StatusError {
		t.Fatalf("无法解析: %+v", c)
	}
	if LeafOf(&tls.Certificate{Certificate: [][]byte{valid.Raw}}).Subject.CommonName != "*.example.com" || LeafOf(nil) != nil {
		t.Fatal("LeafOf 结果错误")
	}
	if Fingerprint(valid) == Fingerprint(expired) || Fingerprint(nil) != "" {
		t.Fatal("指纹应区分不同证书")
	}
}

func TestCheckAuth(t *testing.T) {
	cases := []struct {
		name string
		kind AuthKind
		resp AuthResponse
		code string
		st   Status
	}{
		{"网页认证跳转登录页", AuthWeb, AuthResponse{Status: 302, Location: "/__gately_auth/login?next=%2F"}, "auth.loginRedirect", StatusOK},
		{"网页认证跳到别处", AuthWeb, AuthResponse{Status: 302, Location: "https://other.example.com/"}, "auth.redirectElsewhere", StatusWarn},
		{"网页认证未生效", AuthWeb, AuthResponse{Status: 200}, "auth.notEnforced", StatusWarn},
		{"网页认证对非浏览器回退 401", AuthWeb, AuthResponse{Status: 401}, "auth.unauthorized", StatusOK},
		{"基本认证要求凭据", AuthBasic, AuthResponse{Status: 401, Challenge: `Basic realm="x"`}, "auth.basicChallenge", StatusOK},
		{"基本认证未生效", AuthBasic, AuthResponse{Status: 200}, "auth.notEnforced", StatusWarn},
		{"转发认证 401", AuthForward, AuthResponse{Status: 401}, "auth.forwardChallenge", StatusOK},
		{"转发认证跳转", AuthForward, AuthResponse{Status: 302, Location: "https://auth.example.com/?rd=secret"}, "auth.forwardRedirect", StatusOK},
		{"转发认证服务不可达", AuthForward, AuthResponse{Status: 502}, "auth.forwardDown", StatusError},
		{"公开站点", AuthNone, AuthResponse{Status: 200}, "auth.public", StatusOK},
		{"后端自带认证", AuthNone, AuthResponse{Status: 401}, "auth.backendAuth", StatusInfo},
		{"后端跳转", AuthNone, AuthResponse{Status: 301, Location: "/app/"}, "auth.redirect", StatusInfo},
		{"后端错误", AuthNone, AuthResponse{Status: 500}, "auth.serverError", StatusWarn},
		{"本机来源被拒绝", AuthWeb, AuthResponse{Status: 403}, "auth.forbidden", StatusWarn},
		{"连接合并 421", AuthNone, AuthResponse{Status: 421}, "auth.misdirected", StatusWarn},
	}
	for _, tc := range cases {
		c := NewCheck(IDAuth)
		CheckAuth(c, tc.kind, tc.resp, "/__gately_auth")
		got := c.Finish()
		if len(got.Evidence) != 1 || got.Evidence[0].Code != tc.code || got.Evidence[0].Status != tc.st {
			t.Errorf("%s: %+v", tc.name, got.Evidence)
		}
	}
	// 跳转地址去掉查询串，state、令牌不进入报告
	c := NewCheck(IDAuth)
	CheckAuth(c, AuthForward, AuthResponse{Status: 302, Location: "https://u:p@auth.example.com/login?rd=secret#x"}, "")
	if loc := c.Evidence[0].Params["location"]; loc != "https://auth.example.com/login" {
		t.Fatalf("location = %q", loc)
	}
	if FromHTTP(&http.Response{StatusCode: 401, Header: http.Header{"Www-Authenticate": {"Basic"}}}).Challenge != "Basic" {
		t.Fatal("FromHTTP 未取到 WWW-Authenticate")
	}
}

// 并发不超过上限；上下文取消后尚未开始的任务不再执行。
func TestParallel(t *testing.T) {
	var cur, peak, done atomic.Int32
	tasks := make([]func(context.Context), 10)
	for i := range tasks {
		tasks[i] = func(context.Context) {
			n := cur.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(20 * time.Millisecond)
			cur.Add(-1)
			done.Add(1)
		}
	}
	Parallel(context.Background(), 3, tasks...)
	if peak.Load() > 3 || done.Load() != 10 {
		t.Fatalf("peak=%d done=%d", peak.Load(), done.Load())
	}

	ctx, cancel := context.WithCancel(context.Background())
	var ran atomic.Int32
	slow := func(ctx context.Context) {
		ran.Add(1)
		cancel()
		<-ctx.Done()
	}
	Parallel(ctx, 1, slow, slow, slow)
	if ran.Load() != 1 {
		t.Fatalf("取消后不应再执行: %d", ran.Load())
	}
}

// 汇总取最严重的状态；没有证据的检查为跳过。
func TestFinishAndSummarize(t *testing.T) {
	c := NewCheck(IDEntry)
	c.Add("a", StatusInfo)
	c.Add("b", StatusOK, "k", "v", "dangling")
	c.Link(LinkSite, "")
	c.Link(LinkSite, "")
	got := c.Finish()
	if got.Status != StatusOK || len(got.Links) != 1 || got.Evidence[1].Params["k"] != "v" || len(got.Evidence[1].Params) != 1 || got.At.IsZero() {
		t.Fatalf("finish = %+v", got)
	}
	empty := NewCheck(IDRecent).Finish()
	if empty.Status != StatusSkip {
		t.Fatalf("empty = %s", empty.Status)
	}
	r := Report{Checks: []Check{got, empty, {Status: StatusWarn}}}
	r.Summarize()
	if r.Status != StatusWarn {
		t.Fatalf("report = %s", r.Status)
	}
}

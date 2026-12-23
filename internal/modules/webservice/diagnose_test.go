package webservice

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/sitediag"
	"github.com/wangwanjie/gately/internal/webprobe"
)

// useDiagFakes 把解析换成固定结果、缩短探测超时，测试结束后还原。
func useDiagFakes(t *testing.T) {
	t.Helper()
	oldLookup, oldCNAME, oldIface, oldProbe, oldTotal := diagLookup, diagCNAME, diagIfaceAddrs, diagProbeTimeout, diagTotalTimeout
	diagLookup = func(_ context.Context, network, _ string) ([]net.IP, error) {
		if network == "ip6" {
			return nil, &net.DNSError{Err: "no such host", IsNotFound: true}
		}
		return []net.IP{net.ParseIP("203.0.113.10")}, nil
	}
	diagCNAME = func(_ context.Context, host string) (string, error) {
		return host + ".", nil
	}
	diagIfaceAddrs = func() []netip.Addr { return nil }
	diagProbeTimeout, diagTotalTimeout = 400*time.Millisecond, 10*time.Second
	t.Cleanup(func() {
		diagLookup, diagCNAME, diagIfaceAddrs, diagProbeTimeout, diagTotalTimeout = oldLookup, oldCNAME, oldIface, oldProbe, oldTotal
	})
}

// newDiagModule 以给定证书来源启动带监听的模块。
func newDiagModule(t *testing.T, certs CertSource, ls ...Listener) *Module {
	t.Helper()
	st, _ := config.Open(t.TempDir())
	m := New(certs, nil)
	if err := m.Init(module.Env{Store: st, Logs: logbuf.New(50, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	for i := range ls {
		if err := ls[i].Validate(); err != nil {
			t.Fatal(err)
		}
	}
	m.cfg.Listeners = ls
	if err := m.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Stop() })
	return m
}

// diagnose 对站点运行一次体检。
func diagnose(t *testing.T, m *Module, lk, sk, domain string) sitediag.Report {
	t.Helper()
	tgt, d, ok := m.diagSnapshot(diagnoseRequest{Listener: lk, Site: sk, Domain: domain})
	if !ok {
		t.Fatalf("站点 %s/%s 不存在", lk, sk)
	}
	ctx, cancel := context.WithTimeout(context.Background(), diagTotalTimeout)
	defer cancel()
	return runDiagnose(ctx, tgt, d, []netip.Addr{netip.MustParseAddr("203.0.113.10")})
}

func checkOf(t *testing.T, rep sitediag.Report, id string) sitediag.Check {
	t.Helper()
	for _, c := range rep.Checks {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("缺少检查 %s", id)
	return sitediag.Check{}
}

// findEv 返回检查中指定代码的证据，没有时测试失败。
func findEv(t *testing.T, c sitediag.Check, code string) sitediag.Evidence {
	t.Helper()
	for _, e := range c.Evidence {
		if e.Code == code {
			return e
		}
	}
	t.Fatalf("%s 缺少证据 %s: %+v", c.ID, code, c.Evidence)
	return sitediag.Evidence{}
}

func hasLink(c sitediag.Check, kind, query string) bool {
	for _, l := range c.Links {
		if l.Kind == kind && l.Query == query {
			return true
		}
	}
	return false
}

// captureHits 记录体检期间 Web 服务交给入侵防护的请求。
func captureHits(t *testing.T) func() []webprobe.Hit {
	t.Helper()
	var mu sync.Mutex
	var hits []webprobe.Hit
	webprobe.SetHandler(func(h webprobe.Hit) {
		mu.Lock()
		hits = append(hits, h)
		mu.Unlock()
	})
	t.Cleanup(func() { webprobe.SetHandler(nil) })
	return func() []webprobe.Hit {
		mu.Lock()
		defer mu.Unlock()
		return append([]webprobe.Hit{}, hits...)
	}
}

// HTTPS 监听：网页认证跳转登录页、证书有效且名称匹配；缺证书的站点报告未签发并可跳到新增证书。
// 体检请求与握手失败都不交给入侵防护。
func TestDiagnoseHTTPSWebAuthAndMissingCert(t *testing.T) {
	useDiagFakes(t)
	hits := captureHits(t)
	l := Listener{Key: "tls", Enable: true, Network: "tcp4", Port: freePort(t), TLS: true, MinTLS: "1.2", Sites: []Site{
		{Key: "s1", Name: "app", Enable: true, Domains: []string{"a.test"}, Type: TypeText, Text: "ok", WebAuth: true, Users: []string{"u:p"}},
		{Key: "s2", Name: "nocert", Enable: true, Domains: []string{"c.test"}, Type: TypeText, Text: "ok"},
	}}
	m := newDiagModule(t, leafCerts{"a.test": selfSigned(t, "a.test")}, l)

	rep := diagnose(t, m, "tls", "s1", "")
	if rep.Domain != "a.test" || rep.Vantage != sitediag.VantageLocal || rep.External.Configured || len(rep.Trust) == 0 || rep.Trust[0] != "local" {
		t.Fatalf("报告头部错误: %+v", rep)
	}
	if len(rep.Checks) != 6 {
		t.Fatalf("应有 6 项检查: %d", len(rep.Checks))
	}
	auth := checkOf(t, rep, sitediag.IDAuth)
	if auth.Status != sitediag.StatusOK || findEv(t, auth, "auth.loginRedirect").Params["location"] != authPath+"/login" {
		t.Fatalf("网页认证应跳转登录页: %+v", auth.Evidence)
	}
	cert := checkOf(t, rep, sitediag.IDCert)
	findEv(t, cert, "cert.nameOk")
	findEv(t, cert, "cert.served")
	if !hasLink(cert, sitediag.LinkCert, "a.test") {
		t.Fatalf("证书检查应能跳到证书: %+v", cert.Links)
	}
	entry := checkOf(t, rep, sitediag.IDEntry)
	if findEv(t, entry, "entry.portOpen").Status != sitediag.StatusOK {
		t.Fatalf("端口应连通: %+v", entry.Evidence)
	}
	if dns := checkOf(t, rep, sitediag.IDDNS); findEv(t, dns, "dns.local").Status != sitediag.StatusOK {
		t.Fatalf("解析应指向本机: %+v", dns.Evidence)
	}
	// 体检请求经登记的连接发出，不交给入侵防护计数（监听绑定本机局域网地址时来源是本机地址，计数会封掉本机）
	if got := hits(); len(got) != 0 {
		t.Fatalf("体检请求不应交给入侵防护: %+v", got)
	}

	// 证书未签发：证书模块没有覆盖域名的证书，握手失败；握手失败不交给入侵防护
	tlsFails := captureTLSFails(t)
	rep = diagnose(t, m, "tls", "s2", "")
	if got := tlsFails(); len(got) != 0 {
		t.Fatalf("体检的握手失败不应交给入侵防护: %+v", got)
	}
	cert = checkOf(t, rep, sitediag.IDCert)
	if cert.Status != sitediag.StatusError || findEv(t, cert, "cert.missing").Params["domain"] != "c.test" {
		t.Fatalf("应报告证书未签发: %+v", cert.Evidence)
	}
	if !hasLink(cert, sitediag.LinkCertAdd, "c.test") {
		t.Fatalf("应能跳到新增证书: %+v", cert.Links)
	}
	findEv(t, cert, "cert.handshakeFailed")
	// 握手失败已在证书检查中报告，认证检查跳过，不重复报错
	if a := checkOf(t, rep, sitediag.IDAuth); a.Status != sitediag.StatusSkip || findEv(t, a, "auth.tlsFailed").Status != sitediag.StatusSkip {
		t.Fatalf("认证检查应跳过: %+v", a)
	}
	if rep.Status != sitediag.StatusError {
		t.Fatalf("整体应为错误: %s", rep.Status)
	}
}

// HTTP 监听：基本认证要求凭据，公开站点正常，转发认证服务不可达时报告错误。
func TestDiagnoseAuthKinds(t *testing.T) {
	useDiagFakes(t)
	dead := closedAddr(t)
	l := Listener{Key: "web", Enable: true, Network: "tcp4", Port: freePort(t), Sites: []Site{
		{Key: "basic", Enable: true, Domains: []string{"basic.test"}, Type: TypeText, Text: "ok", BasicAuth: true, Users: []string{"u:p"}},
		{Key: "open", Enable: true, Domains: []string{"open.test"}, Type: TypeText, Text: "ok"},
		{Key: "fwd", Enable: true, Domains: []string{"fwd.test"}, Type: TypeText, Text: "ok", ForwardAuth: ForwardAuth{URL: "http://" + dead + "/auth"}},
	}}
	m := newDiagModule(t, nil, l)

	if a := checkOf(t, diagnose(t, m, "web", "basic", ""), sitediag.IDAuth); findEv(t, a, "auth.basicChallenge").Status != sitediag.StatusOK {
		t.Fatalf("基本认证: %+v", a.Evidence)
	}
	rep := diagnose(t, m, "web", "open", "")
	if a := checkOf(t, rep, sitediag.IDAuth); findEv(t, a, "auth.public").Status != sitediag.StatusOK {
		t.Fatalf("公开站点: %+v", a.Evidence)
	}
	if c := checkOf(t, rep, sitediag.IDCert); c.Status != sitediag.StatusSkip {
		t.Fatalf("HTTP 监听不检查证书: %+v", c)
	}
	if b := checkOf(t, rep, sitediag.IDBackend); b.Status != sitediag.StatusSkip {
		t.Fatalf("固定文本站点没有后端: %+v", b)
	}
	a := checkOf(t, diagnose(t, m, "web", "fwd", ""), sitediag.IDAuth)
	if a.Status != sitediag.StatusError || findEv(t, a, "auth.forwardDown").Status != sitediag.StatusError {
		t.Fatalf("转发认证不可达: %+v", a.Evidence)
	}
	if !hasLink(a, sitediag.LinkSite, "") {
		t.Fatalf("认证异常应能跳到站点编辑: %+v", a.Links)
	}
}

// captureTLSFails 记录交给入侵防护的 TLS 握手失败。
func captureTLSFails(t *testing.T) func() []webprobe.TLSFail {
	t.Helper()
	var mu sync.Mutex
	var list []webprobe.TLSFail
	webprobe.SetTLSHandler(func(f webprobe.TLSFail) {
		mu.Lock()
		list = append(list, f)
		mu.Unlock()
	})
	t.Cleanup(func() { webprobe.SetTLSHandler(nil) })
	return func() []webprobe.TLSFail {
		mu.Lock()
		defer mu.Unlock()
		return append([]webprobe.TLSFail{}, list...)
	}
}

// 后端是本实例的另一个监听（未知域名由默认站点返回 404）：后端探测同样不计入入侵防护；
// 普通访客的请求照常上报，登记的连接关闭并过了保留时间后撤销。
func TestDiagnoseProbesNotReportedToGuard(t *testing.T) {
	useDiagFakes(t)
	oldLinger := diagLinger.Swap(int64(50 * time.Millisecond))
	t.Cleanup(func() { diagLinger.Store(oldLinger) })
	hits := captureHits(t)
	innerPort := freePort(t)
	inner := Listener{Key: "inner", Enable: true, Network: "tcp4", Port: innerPort,
		Default: Site{Key: "default", Enable: true, Type: TypeText, Text: "nope", StatusCode: 404}}
	outerPort := freePort(t)
	outer := Listener{Key: "outer", Enable: true, Network: "tcp4", Port: outerPort, Sites: []Site{
		{Key: "p", Enable: true, Domains: []string{"p.test"}, Type: TypeProxy, Targets: []string{"http://127.0.0.1:" + strconv.Itoa(innerPort)}, UseTargetHost: true},
	}}
	m := newDiagModule(t, nil, inner, outer)
	for range 3 {
		diagnose(t, m, "inner", "default", "")
		diagnose(t, m, "outer", "p", "")
	}
	// 体检经 outer 访问站点时会转发到 inner：这是 Gately 自己发往后端的请求，来源为回环地址，属于正常转发
	for _, h := range hits() {
		if h.Listener == "inner" && h.Site == "" && h.Unknown && h.Path == "/" && !h.Addr.IsLoopback() {
			t.Fatalf("体检探测不应计数: %+v", h)
		}
	}
	direct := func() int {
		n := 0
		for _, h := range hits() {
			if h.Listener == "outer" || (h.Listener == "inner" && h.Status == 404) {
				n++
			}
		}
		return n
	}
	before := direct()
	// 普通访客直接访问 inner 的未知域名：照常上报
	resp, err := http.Get("http://127.0.0.1:" + strconv.Itoa(innerPort) + "/x")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	deadline := time.Now().Add(2 * time.Second)
	for direct() == before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if direct() == before {
		t.Fatal("普通访客的请求应照常交给入侵防护")
	}
	// 本用例登记的连接（连向 inner、outer 两个监听）全部撤销；其他用例的登记按默认保留时间各自撤销
	mine := func() []string {
		var left []string
		diagConns.Range(func(k, v any) bool {
			ra := v.(*diagConn).RemoteAddr().String()
			if strings.HasSuffix(ra, ":"+strconv.Itoa(innerPort)) || strings.HasSuffix(ra, ":"+strconv.Itoa(outerPort)) {
				left = append(left, fmt.Sprintf("%v->%v", k, ra))
			}
			return true
		})
		return left
	}
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(mine()) == 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	left := mine()
	t.Fatalf("体检连接关闭后登记应撤销: %v", left)
}

// closedAddr 返回一个刚关闭、无人监听的本机地址。
func closedAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return addr
}

// hangingAddr 返回一个接受连接但从不响应的本机地址。
func hangingAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var conns []net.Conn
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, c)
			mu.Unlock()
		}
	}()
	t.Cleanup(func() {
		ln.Close()
		mu.Lock()
		for _, c := range conns {
			c.Close()
		}
		mu.Unlock()
	})
	return ln.Addr().String()
}

// 后端故障：拒绝连接时报告失败原因，经 Gately 访问得到 502；一个后端可用时其余后端的故障降为警告。
func TestDiagnoseBackendDown(t *testing.T) {
	useDiagFakes(t)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(up.Close)
	dead := closedAddr(t)
	l := Listener{Key: "web", Enable: true, Network: "tcp4", Port: freePort(t), Sites: []Site{
		{Key: "down", Enable: true, Domains: []string{"down.test"}, Type: TypeProxy, Targets: []string{"http://" + dead}},
		{Key: "mixed", Enable: true, Domains: []string{"mixed.test"}, Type: TypeProxy, Targets: []string{up.URL, "http://" + dead + " backup"}},
	}}
	m := newDiagModule(t, nil, l)

	rep := diagnose(t, m, "web", "down", "")
	b := checkOf(t, rep, sitediag.IDBackend)
	if b.Status != sitediag.StatusError {
		t.Fatalf("后端故障应为错误: %+v", b.Evidence)
	}
	if e := findEv(t, b, "backend.failed"); e.Params["reason"] != sitediag.ErrRefused || e.Params["url"] != "http://"+dead {
		t.Fatalf("失败原因: %+v", e)
	}
	if findEv(t, b, "backend.viaGateway").Params["status"] != "502" {
		t.Fatalf("经 Gately 访问应为 502: %+v", b.Evidence)
	}
	// 网关错误已在后端检查中报告，认证检查跳过
	if a := checkOf(t, rep, sitediag.IDAuth); a.Status != sitediag.StatusSkip || findEv(t, a, "auth.backendFailed").Params["status"] != "502" {
		t.Fatalf("认证检查应跳过: %+v", a)
	}
	if !hasLink(b, sitediag.LinkSite, "") {
		t.Fatalf("后端异常应能跳到站点编辑: %+v", b.Links)
	}

	b = checkOf(t, diagnose(t, m, "web", "mixed", ""), sitediag.IDBackend)
	if b.Status != sitediag.StatusWarn {
		t.Fatalf("一个后端可用时应为警告: %s %+v", b.Status, b.Evidence)
	}
	findEv(t, b, "backend.ok")
	if e := findEv(t, b, "backend.failed"); e.Status != sitediag.StatusWarn || e.Params["backup"] != "1" {
		t.Fatalf("备用后端故障: %+v", e)
	}
}

// 后端超时：在探测超时内结束并报告超时，经 Gately 的请求同样不会无限等待。
func TestDiagnoseBackendTimeout(t *testing.T) {
	useDiagFakes(t)
	slow := hangingAddr(t)
	l := Listener{Key: "web", Enable: true, Network: "tcp4", Port: freePort(t), Sites: []Site{
		{Key: "slow", Enable: true, Domains: []string{"slow.test"}, Type: TypeProxy, Targets: []string{"http://" + slow}},
	}}
	m := newDiagModule(t, nil, l)
	start := time.Now()
	rep := diagnose(t, m, "web", "slow", "")
	if el := time.Since(start); el > 3*time.Second {
		t.Fatalf("体检耗时过长: %v", el)
	}
	b := checkOf(t, rep, sitediag.IDBackend)
	if e := findEv(t, b, "backend.timeout"); e.Status != sitediag.StatusError || e.Params["seconds"] != "0.4" {
		t.Fatalf("应报告超时: %+v", e)
	}
	if b.DurationMs < 300 {
		t.Fatalf("耗时应为实际探测时间: %d", b.DurationMs)
	}
	if a := checkOf(t, rep, sitediag.IDAuth); a.Status != sitediag.StatusSkip || findEv(t, a, "auth.backendFailed").Params["reason"] != sitediag.ErrTimeout {
		t.Fatalf("经 Gately 的请求超时应归因于后端: %+v", a.Evidence)
	}
}

// 调用方取消（关闭页面）时体检立即结束，未完成的项标为跳过。
func TestDiagnoseCanceled(t *testing.T) {
	useDiagFakes(t)
	slow := hangingAddr(t)
	diagProbeTimeout = time.Minute
	l := Listener{Key: "web", Enable: true, Network: "tcp4", Port: freePort(t), Sites: []Site{
		{Key: "slow", Enable: true, Domains: []string{"slow.test"}, Type: TypeProxy, Targets: []string{"http://" + slow}},
	}}
	m := newDiagModule(t, nil, l)
	tgt, d, _ := m.diagSnapshot(diagnoseRequest{Listener: "web", Site: "slow"})
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(200*time.Millisecond, cancel)
	start := time.Now()
	rep := runDiagnose(ctx, tgt, d, nil)
	if el := time.Since(start); el > 3*time.Second {
		t.Fatalf("取消后应立即结束: %v", el)
	}
	if b := checkOf(t, rep, sitediag.IDBackend); findEv(t, b, "backend.canceled").Status != sitediag.StatusSkip {
		t.Fatalf("后端探测应标为取消: %+v", b.Evidence)
	}
	if a := checkOf(t, rep, sitediag.IDAuth); a.Status != sitediag.StatusSkip {
		t.Fatalf("认证检查应跳过: %+v", a)
	}
}

// 入口：监听停用、站点停用、域名被更具体的站点抢先匹配，都给出可跳转的对象。
func TestDiagnoseEntry(t *testing.T) {
	useDiagFakes(t)
	on := Listener{Key: "on", Enable: true, Network: "tcp4", Port: freePort(t), Sites: []Site{
		{Key: "wild", Name: "wild", Enable: true, Domains: []string{"*.x.test"}, Type: TypeText, Text: "w"},
		{Key: "exact", Name: "exact", Enable: true, Domains: []string{"a.x.test"}, Type: TypeText, Text: "e"},
		{Key: "off", Enable: false, Domains: []string{"off.test"}, Type: TypeText, Text: "o"},
	}}
	stopped := Listener{Key: "stopped", Enable: false, Network: "tcp4", Port: freePort(t), Sites: []Site{
		{Key: "s", Enable: true, Domains: []string{"s.test"}, Type: TypeText, Text: "s"},
	}}
	m := newDiagModule(t, nil, on, stopped)

	e := checkOf(t, diagnose(t, m, "on", "wild", "a.x.test"), sitediag.IDEntry)
	if ev := findEv(t, e, "entry.routedElsewhere"); ev.Params["site"] != "exact" || !hasLink(e, sitediag.LinkSite, "exact") {
		t.Fatalf("应指出被抢先匹配的站点: %+v %+v", ev, e.Links)
	}
	// 通配站点默认探测换成的具体子域名，不会被精确站点抢走
	rep := diagnose(t, m, "on", "wild", "")
	if rep.Domain != "gately-check.x.test" {
		t.Fatalf("通配域名应换成具体子域名: %q", rep.Domain)
	}
	// 没有泛解析时查不到记录，报告为警告并说明是换出来的子域名
	oldLookup := diagLookup
	diagLookup = func(context.Context, string, string) ([]net.IP, error) {
		return nil, &net.DNSError{Err: "no such host", IsNotFound: true}
	}
	rep = diagnose(t, m, "on", "wild", "")
	diagLookup = oldLookup
	if d := checkOf(t, rep, sitediag.IDDNS); d.Status != sitediag.StatusWarn || findEv(t, d, "dns.wildcardNone").Params["domain"] != "gately-check.x.test" {
		t.Fatalf("通配站点没有泛解析: %+v", d)
	}
	if e := checkOf(t, rep, sitediag.IDEntry); e.Status != sitediag.StatusOK && e.Status != sitediag.StatusInfo {
		t.Fatalf("通配站点入口: %+v", e.Evidence)
	}
	if e := checkOf(t, diagnose(t, m, "on", "off", ""), sitediag.IDEntry); findEv(t, e, "entry.siteDisabled").Status != sitediag.StatusError {
		t.Fatalf("站点停用: %+v", e.Evidence)
	}
	rep = diagnose(t, m, "stopped", "s", "")
	if e := checkOf(t, rep, sitediag.IDEntry); findEv(t, e, "entry.listenerDisabled").Status != sitediag.StatusError || !hasLink(e, sitediag.LinkListener, "") {
		t.Fatalf("监听停用: %+v", e)
	}
	if a := checkOf(t, rep, sitediag.IDAuth); a.Status != sitediag.StatusSkip {
		t.Fatalf("监听停用时不请求站点: %+v", a)
	}
	if r := checkOf(t, rep, sitediag.IDRecent); r.Status != sitediag.StatusSkip {
		t.Fatalf("监听停用时没有近期统计: %+v", r)
	}
}

// 近期请求：体检之前的访问计入，体检自身的请求不计入。
func TestDiagnoseRecent(t *testing.T) {
	useDiagFakes(t)
	port := freePort(t)
	l := Listener{Key: "web", Enable: true, Network: "tcp4", Port: port, Sites: []Site{
		{Key: "s", Enable: true, Domains: []string{"s.test"}, Type: TypeText, Text: "ok", StatusCode: 503},
	}}
	m := newDiagModule(t, nil, l)
	if r := checkOf(t, diagnose(t, m, "web", "s", ""), sitediag.IDRecent); findEv(t, r, "recent.none").Status != sitediag.StatusInfo {
		t.Fatalf("没有访问时: %+v", r.Evidence)
	}
	for range 6 {
		req, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:"+strconv.Itoa(port)+"/", nil)
		req.Host = "s.test"
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	r := checkOf(t, diagnose(t, m, "web", "s", ""), sitediag.IDRecent)
	e := findEv(t, r, "recent.requests")
	// 6 次手动访问加上第一次体检的 1 次请求；第二次体检自身的请求不计入
	if e.Params["requests"] != "7" || e.Params["s5xx"] != "7" || e.Status != sitediag.StatusError {
		t.Fatalf("近期请求: %+v", e)
	}
}

// 接口：站点不存在 404，域名不属于站点 400，同时进行的体检超过上限 429。
func TestDiagnoseHandler(t *testing.T) {
	useDiagFakes(t)
	l := Listener{Key: "web", Enable: true, Network: "tcp4", Port: freePort(t), Sites: []Site{
		{Key: "s", Enable: true, Domains: []string{"s.test", "*.w.test"}, Type: TypeText, Text: "ok"},
	}}
	m := newDiagModule(t, nil, l)
	call := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/diagnose", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		m.handleDiagnose(rec, req)
		return rec
	}
	if rec := call(`{"listener":"web","site":"nope"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("不存在的站点: %d", rec.Code)
	}
	if rec := call(`{"listener":"web","site":"s","domain":"other.test"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("不属于站点的域名: %d", rec.Code)
	}
	rec := call(`{"listener":"web","site":"s","domain":"Sub.W.test.","publicIps":["203.0.113.10","bad"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("体检失败: %d %s", rec.Code, rec.Body)
	}
	var rep sitediag.Report
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil || rep.Domain != "sub.w.test" || len(rep.Domains) != 2 {
		t.Fatalf("通配覆盖的子域名应可探测: %v %+v", err, rep)
	}
	// 占满体检名额后再请求返回 429
	for range cap(diagSlots) {
		diagSlots <- struct{}{}
	}
	rec = call(`{"listener":"web","site":"s"}`)
	for range cap(diagSlots) {
		<-diagSlots
	}
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("超过并发上限: %d", rec.Code)
	}
}

func TestDiagDialHostAndTrust(t *testing.T) {
	cases := []struct {
		l    Listener
		want string
	}{
		{Listener{Network: "tcp"}, "127.0.0.1"},
		{Listener{Network: "tcp6"}, "::1"},
		{Listener{Network: "tcp", ListenIP: "::"}, "::1"},
		{Listener{Network: "tcp4", ListenIP: "0.0.0.0"}, "127.0.0.1"},
		{Listener{ListenIP: "192.168.1.2"}, "192.168.1.2"},
		{Listener{ListenIP: "[::1]"}, "::1"},
	}
	for _, c := range cases {
		if got := diagDialHost(c.l); got != c.want {
			t.Errorf("diagDialHost(%+v) = %q, want %q", c.l, got, c.want)
		}
	}
	tr := diagTrust(diagTarget{site: Site{IPMode: IPModeWhitelist, IPList: []string{"10.0.0.0/8", "127.0.0.0/8 # 本机"}, Knock: "k", WAF: "w", AdminPass: true}})
	want := []string{"local", "ipWhitelist", "knock", "waf", "authBypass"}
	if len(tr) != len(want) {
		t.Fatalf("trust = %v", tr)
	}
	for i := range want {
		if tr[i] != want[i] {
			t.Fatalf("trust = %v", tr)
		}
	}
	if listCoversLoopback([]string{"192.168.0.0/16"}) || !listCoversLoopback([]string{"::1"}) {
		t.Fatal("listCoversLoopback 判断错误")
	}
	if redactURL("https://u:p@a.test/x?token=1#f") != "https://a.test/x" {
		t.Fatalf("redactURL = %q", redactURL("https://u:p@a.test/x?token=1#f"))
	}
}

// explainCerts 在 leafCerts 之外实现证书模块的缺证书原因说明。
type explainCerts struct {
	leafCerts
	reasons map[string][3]string
}

func (e explainCerts) CertMissingReason(name string) (string, string, string) {
	r := e.reasons[name]
	return r[0], r[1], r[2]
}

// 证书模块能说明原因时区分已过期、申请失败等情况并跳到对应证书；
// 无法说明时为未签发，通配站点的新增证书预填通配域名。
func TestDiagnoseCertMissingReason(t *testing.T) {
	useDiagFakes(t)
	certs := explainCerts{leafCerts: leafCerts{}, reasons: map[string][3]string{
		"old.test": {"expired", "旧证书", "2026-12-01T00:00:00Z"},
		"bad.test": {"failed", "申请", "DNS 验证失败"},
		"new.test": {"obtaining", "申请中", ""},
	}}
	l := Listener{Key: "tls", Enable: true, Network: "tcp4", Port: freePort(t), TLS: true, Sites: []Site{
		{Key: "s", Enable: true, Domains: []string{"old.test", "bad.test", "new.test", "*.w.test"}, Type: TypeText, Text: "ok"},
	}}
	m := newDiagModule(t, certs, l)
	c := checkOf(t, diagnose(t, m, "tls", "s", "old.test"), sitediag.IDCert)
	if e := findEv(t, c, "cert.storedExpired"); e.Status != sitediag.StatusError || e.Params["cert"] != "旧证书" || e.Params["notAfter"] == "" || !hasLink(c, sitediag.LinkCert, "old.test") {
		t.Fatalf("已过期: %+v %+v", c.Evidence, c.Links)
	}
	c = checkOf(t, diagnose(t, m, "tls", "s", "bad.test"), sitediag.IDCert)
	if e := findEv(t, c, "cert.obtainFailed"); e.Params["error"] != "DNS 验证失败" {
		t.Fatalf("申请失败: %+v", e)
	}
	if e := findEv(t, checkOf(t, diagnose(t, m, "tls", "s", "new.test"), sitediag.IDCert), "cert.obtaining"); e.Status != sitediag.StatusWarn {
		t.Fatalf("申请中应为警告: %+v", e)
	}
	c = checkOf(t, diagnose(t, m, "tls", "s", "a.w.test"), sitediag.IDCert)
	findEv(t, c, "cert.missing")
	if !hasLink(c, sitediag.LinkCertAdd, "a.w.test") {
		t.Fatalf("实际子域名原样预填: %+v", c.Links)
	}
	c = checkOf(t, diagnose(t, m, "tls", "s", "gately-check.w.test"), sitediag.IDCert)
	if !hasLink(c, sitediag.LinkCertAdd, "*.w.test") {
		t.Fatalf("换出来的子域名应预填通配域名: %+v", c.Links)
	}
}

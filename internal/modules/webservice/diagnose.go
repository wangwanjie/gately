package webservice

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/fwopen"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/i18n"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/sitediag"
	"github.com/wangwanjie/gately/internal/visitors"
)

// 站点体检（按需运行，不做后台常驻）：依次检查解析、入口、证书、后端、认证跳转与近期请求。
// 全部探测从本机发起，结论标注为本机视角；外网验证只预留 sitediag.ExternalProber 接口，本轮不接入第三方服务。
//
// 安全边界：
//   - 对站点只发一个 GET /（不带任何凭据），对每个后端只发一次健康检查式的请求，不扫描路径，
//     不会命中入侵防护的路径探测规则；连接本机监听时走回环地址（或监听绑定的本机地址），入侵防护从不封禁回环地址。
//   - 每项探测有独立超时，整个体检有总时限，同时运行的探测数与体检数都有上限，管理员关闭页面时随请求一起取消。

var (
	// diagProbeTimeout 是单项网络探测（连接、TLS 握手、一次 HTTP 请求）的超时，测试中调小
	diagProbeTimeout = 5 * time.Second
	// diagTotalTimeout 是一次体检的总时限
	diagTotalTimeout = 25 * time.Second
	// diagLookup、diagCNAME 为解析函数，测试中替换
	diagLookup sitediag.LookupFunc = sitediag.SystemLookup
	diagCNAME  sitediag.CNAMEFunc  = sitediag.SystemCNAME
	// diagIfaceAddrs 返回本机网卡地址，测试中替换
	diagIfaceAddrs = sitediag.InterfaceAddrs
	// diagExternal 为外网探测，本轮恒为 nil（界面显示“未配置外部探测”）
	diagExternal sitediag.ExternalProber
)

const (
	// diagConcurrency 是一次体检中同时进行的探测数
	diagConcurrency = 4
	// diagMaxBackends 是一次体检最多探测的后端数（站点后端与分路径后端合计）
	diagMaxBackends = 8
	// diagRecentMinutes 是近期请求统计的分钟数
	diagRecentMinutes = 15
	// diagUserAgent 是体检请求的 User-Agent：带 Mozilla/ 与 text/html，网页认证会按浏览器返回登录跳转
	diagUserAgent = "Mozilla/5.0 (compatible; Gately-SiteCheck)"
)

// wildcardProbeLabel 是通配域名换成具体子域名时使用的前缀，与证书检查（certCheckName）一致。
const wildcardProbeLabel = "gately-check."

// diagSlots 限制同时运行的体检数，避免反复点击叠加大量探测。
var diagSlots = make(chan struct{}, 2)

// diagnoseRequest 是体检请求。
type diagnoseRequest struct {
	Listener string `json:"listener"`
	// Site 为站点 key，默认站点为 default
	Site string `json:"site"`
	// Domain 为要探测的域名，须是站点的域名之一；留空取第一个可探测的域名
	Domain string `json:"domain"`
	// PublicIPs 为界面已知的本机公网地址（概览查询过的结果），用于判断解析是否指向本机；体检本身不查询公网地址
	PublicIPs []string `json:"publicIps"`
}

// diagTarget 是体检开始时取得的站点快照，之后的探测不再持有模块锁。
type diagTarget struct {
	listener Listener
	site     Site
	isDeflt  bool
	siteKey  string
	enabled  bool
	running  bool
	runErr   string
	fwStatus string
	fwFailed bool
	// handler 为运行中的站点处理器（监听未运行时为 nil），用于读取统计与后端健康状态
	handler *siteHandler
	// routed 为探测域名在运行中的站点表里实际匹配到的站点（nil 表示未运行或交给默认站点）
	routed *siteHandler
	certs  CertSource
	visits *visitors.Store
}

func (m *Module) handleDiagnose(w http.ResponseWriter, r *http.Request) {
	var req diagnoseRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	select {
	case diagSlots <- struct{}{}:
		defer func() { <-diagSlots }()
	default:
		httpx.Error(w, http.StatusTooManyRequests, "已有站点体检正在进行，请稍后再试")
		return
	}
	tgt, domain, ok := m.diagSnapshot(req)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "站点不存在")
		return
	}
	if req.Domain != "" && domain == "" {
		httpx.Error(w, http.StatusBadRequest, "域名不属于该站点")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), diagTotalTimeout)
	defer cancel()
	rep := runDiagnose(ctx, tgt, domain, parseAddrs(req.PublicIPs))
	translateDiag(&rep, i18n.RequestLang(r))
	httpx.OK(w, rep)
}

// diagMessageParams 为证据参数中由程序生成的中文说明（监听启动错误、自动放行防火墙结果），按请求语言翻译；
// 其余参数是地址、域名、数字与代码，原样输出。POST 响应不经过翻译中间件，所以在这里处理。
var diagMessageParams = []string{"error", "message"}

func translateDiag(rep *sitediag.Report, lang string) {
	for i := range rep.Checks {
		for j := range rep.Checks[i].Evidence {
			params := rep.Checks[i].Evidence[j].Params
			for _, k := range diagMessageParams {
				if v, ok := params[k]; ok && v != "" {
					params[k] = i18n.Tr(lang, v)
				}
			}
		}
	}
}

// diagSnapshot 在模块锁内复制站点配置与运行状态，并确定探测域名。
func (m *Module) diagSnapshot(req diagnoseRequest) (diagTarget, string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var tgt diagTarget
	var l *Listener
	for i := range m.cfg.Listeners {
		if m.cfg.Listeners[i].Key == req.Listener {
			l = &m.cfg.Listeners[i]
			break
		}
	}
	if l == nil {
		return tgt, "", false
	}
	tgt.listener = *l
	if req.Site == "default" {
		tgt.site, tgt.isDeflt, tgt.siteKey = l.Default, true, "default"
	} else {
		found := false
		for _, s := range l.Sites {
			if s.Key == req.Site {
				tgt.site, tgt.siteKey, found = s, s.Key, true
				break
			}
		}
		if !found {
			return tgt, "", false
		}
	}
	tgt.enabled = m.cfg.Settings.Enable
	tgt.runErr = m.errors[l.Key]
	if l.AutoFirewall {
		tgt.fwStatus, tgt.fwFailed = m.fw.Status(l.Key), m.fw.Failed(l.Key)
	}
	tgt.certs, tgt.visits = m.certs, m.visits
	domain := diagDomain(tgt.site, req.Domain)
	if run, ok := m.runners[l.Key]; ok {
		tgt.running = true
		tgt.handler = m.findSiteLocked(l.Key, tgt.siteKey)
		if domain != "" {
			tgt.routed = run.route(domain)
		}
	}
	return tgt, domain, true
}

// diagDomains 返回站点可以探测的域名：精确域名原样，首段通配换成一个具体子域名；
// 末段通配（audiobook.*）、多段通配与兜底的 * 没有确定的访问域名，不参与探测。
func diagDomains(s Site) []string {
	var out []string
	for _, d := range s.Domains {
		name, ok := certCheckName(d)
		if !ok || slices.Contains(out, name) {
			continue
		}
		out = append(out, name)
	}
	return out
}

// diagDomain 确定探测域名：want 非空时须是站点域名之一（或通配域名换成的具体子域名，或被通配覆盖的子域名）。
func diagDomain(s Site, want string) string {
	list := diagDomains(s)
	want = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(want)), ".")
	if want == "" {
		if len(list) > 0 {
			return list[0]
		}
		return ""
	}
	if slices.Contains(list, want) {
		return want
	}
	// 访客实际访问的子域名（如 a.example.com 之于 *.example.com）同样可以探测
	for _, d := range s.Domains {
		if d != "*" && matchDomain(strings.ToLower(d), want) > 0 {
			return want
		}
	}
	return ""
}

func parseAddrs(list []string) []netip.Addr {
	var out []netip.Addr
	for _, s := range list {
		if a, err := netip.ParseAddr(strings.TrimSpace(s)); err == nil {
			out = append(out, a.Unmap())
		}
	}
	return out
}

// siteReply 是经 Gately 访问站点（GET /）得到的结果。
type siteReply struct {
	resp    sitediag.AuthResponse
	err     error
	elapsed time.Duration
	// leaf 为 HTTPS 监听握手时实际出示的证书
	leaf *x509.Certificate
}

// runDiagnose 执行体检。近期请求在探测之前统计，体检自身的请求不计入。
func runDiagnose(ctx context.Context, tgt diagTarget, domain string, public []netip.Addr) sitediag.Report {
	rep := sitediag.Report{
		Listener: tgt.listener.Key, Site: tgt.siteKey, Domain: domain, Domains: diagDomains(tgt.site),
		Vantage: sitediag.VantageLocal, Trust: diagTrust(tgt), StartedAt: time.Now(),
	}
	if rep.Domains == nil {
		rep.Domains = []string{}
	}
	if diagExternal != nil {
		rep.External.Configured = true
	}
	recent := diagRecent(tgt)

	var (
		dns      sitediag.Check
		dial     []dialResult
		reply    siteReply
		backends []backendResult
	)
	probeHost := diagDialHost(tgt.listener)
	sitediag.Parallel(ctx, diagConcurrency,
		func(ctx context.Context) {
			dns = sitediag.CheckDNS(ctx, sitediag.DNSInput{Host: domain, Lookup: diagLookup, CNAME: diagCNAME, Timeout: diagProbeTimeout,
				Local: sitediag.LocalAddrs{Iface: diagIfaceAddrs(), Public: public}})
		},
		func(ctx context.Context) {
			if tgt.running {
				dial = diagDialPorts(ctx, tgt.listener, probeHost)
			}
		},
		func(ctx context.Context) {
			if tgt.running && tgt.listener.Enable {
				reply = diagRequest(ctx, tgt.listener, probeHost, domain)
			}
		},
		func(ctx context.Context) {
			backends = diagBackends(ctx, tgt.site, domain)
		},
	)
	if dns.ID == "" {
		// 总时限已到或请求被取消，解析检查没有开始
		c := sitediag.NewCheck(sitediag.IDDNS)
		c.Add("common.canceled", sitediag.StatusSkip)
		dns = c.Finish()
	}
	// 通配站点默认探测的是换出来的子域名，没有泛解析时查不到记录属于正常情况，降为警告并说明
	if strings.HasPrefix(domain, wildcardProbeLabel) {
		for i := range dns.Evidence {
			if dns.Evidence[i].Code == "dns.none" {
				dns.Evidence[i] = sitediag.Evidence{Code: "dns.wildcardNone", Status: sitediag.StatusWarn, Params: map[string]string{"domain": domain}}
				dns.Status = sitediag.StatusWarn
			}
		}
	}
	entry, cert, backend, auth := diagEntry(tgt, domain, probeHost, dial), diagCert(tgt, domain, reply), diagBackend(tgt, backends, reply), diagAuth(tgt, reply)
	// 各项的探测是并行进行的，汇总只花很少时间：耗时取该项实际探测所用的时间
	var dialTime, backendTime time.Duration
	for _, d := range dial {
		dialTime += d.elapsed
	}
	for _, b := range backends {
		backendTime = max(backendTime, b.elapsed)
	}
	entry.DurationMs = max(entry.DurationMs, dialTime.Milliseconds())
	cert.DurationMs = max(cert.DurationMs, reply.elapsed.Milliseconds())
	auth.DurationMs = max(auth.DurationMs, reply.elapsed.Milliseconds())
	backend.DurationMs = max(backend.DurationMs, backendTime.Milliseconds())
	rep.Checks = []sitediag.Check{dns, entry, cert, backend, auth, recent}
	rep.FinishedAt = time.Now()
	rep.Summarize()
	return rep
}

// diagTrust 列出本机请求可能被视为可信来源的原因：始终提醒入侵防护不封禁本机地址，
// 站点或全局设置把回环、内网地址列为可信时另外说明。
func diagTrust(tgt diagTarget) []string {
	out := []string{"local"}
	s := tgt.site
	if s.IPMode == IPModeWhitelist && listCoversLoopback(s.IPList) {
		out = append(out, "ipWhitelist")
	}
	if s.Knock != "" {
		out = append(out, "knock")
	}
	if s.WAF != "" {
		out = append(out, "waf")
	}
	if s.AdminPass || s.TrustAuthUsers {
		out = append(out, "authBypass")
	}
	return out
}

// listCoversLoopback 判断 IP 列表是否包含回环地址（单个地址或网段）。
func listCoversLoopback(list []string) bool {
	loop4, loop6 := netip.MustParseAddr("127.0.0.1"), netip.IPv6Loopback()
	for _, v := range list {
		v = strings.TrimSpace(strings.SplitN(v, "#", 2)[0])
		if p, err := netip.ParsePrefix(v); err == nil {
			if p.Contains(loop4) || p.Contains(loop6) {
				return true
			}
			continue
		}
		if a, err := netip.ParseAddr(v); err == nil && a.IsLoopback() {
			return true
		}
	}
	return false
}

// diagDialHost 返回探测连接使用的地址：监听全部地址或回环地址时走回环（IPv6 专用监听用 ::1），
// 绑定具体地址时连接该地址。
func diagDialHost(l Listener) string {
	ip := strings.Trim(strings.TrimSpace(l.ListenIP), "[]")
	if a, err := netip.ParseAddr(ip); err == nil && !a.IsUnspecified() {
		return a.String()
	}
	if l.Network == "tcp6" || (ip == "::" && l.Network != "tcp4") {
		return "::1"
	}
	return "127.0.0.1"
}

// dialResult 是一个端口的连接结果。
type dialResult struct {
	port    int
	extra   bool
	err     error
	elapsed time.Duration
}

// diagDialPorts 依次测试监听的主端口与额外 HTTP 端口能否在本机连通。
func diagDialPorts(ctx context.Context, l Listener, host string) []dialResult {
	ports := []dialResult{{port: l.Port}}
	if l.HTTPPort > 0 {
		ports = append(ports, dialResult{port: l.HTTPPort, extra: true})
	}
	for i := range ports {
		dctx, cancel := context.WithTimeout(ctx, diagProbeTimeout)
		start := time.Now()
		// 连上即关：HTTPS 监听会把它记成一次中途断开的握手，经登记的拨号不交给入侵防护
		c, err := diagDial(dctx, "tcp", net.JoinHostPort(host, strconv.Itoa(ports[i].port)))
		cancel()
		ports[i].elapsed, ports[i].err = time.Since(start), err
		if c != nil {
			_ = c.Close()
		}
	}
	return ports
}

// diagRequest 不带任何凭据请求站点首页一次，不跟随跳转、不读取响应体；HTTPS 监听同时记下实际出示的证书。
func diagRequest(ctx context.Context, l Listener, host, domain string) siteReply {
	var out siteReply
	scheme := "http"
	if l.TLS {
		scheme = "https"
	}
	hostHeader := domain
	if hostHeader == "" {
		hostHeader = host
	}
	addr := net.JoinHostPort(host, strconv.Itoa(l.Port))
	tr := &http.Transport{
		Proxy: nil,
		// 经登记的拨号连接：Web 服务不把体检请求交给入侵防护（见 diagconns.go）
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return diagDial(ctx, network, addr)
		},
		// 证书是否有效由证书检查单独判断，这里只关心站点的响应
		TLSClientConfig:   &tls.Config{ServerName: domain, InsecureSkipVerify: true},
		DisableKeepAlives: true,
	}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	rctx, cancel := context.WithTimeout(ctx, diagProbeTimeout)
	defer cancel()
	// JoinHostPort 会给 IPv6 地址加上方括号
	u := scheme + "://" + net.JoinHostPort(hostHeader, strconv.Itoa(l.Port)) + "/"
	req, err := http.NewRequestWithContext(rctx, http.MethodGet, u, nil)
	if err != nil {
		out.err = err
		return out
	}
	req.Header.Set("User-Agent", diagUserAgent)
	req.Header.Set("Accept", "text/html")
	start := time.Now()
	resp, err := client.Do(req)
	out.elapsed = time.Since(start)
	if err != nil {
		out.err = err
		return out
	}
	_ = resp.Body.Close()
	out.resp = sitediag.FromHTTP(resp)
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		out.leaf = resp.TLS.PeerCertificates[0]
	}
	return out
}

// diagEntry 汇总入口：模块与监听是否启用并运行、端口能否连通、域名是否路由到本站点、防火墙与对外访问地址。
func diagEntry(tgt diagTarget, domain, host string, dial []dialResult) sitediag.Check {
	c := sitediag.NewCheck(sitediag.IDEntry)
	l := tgt.listener
	addr := net.JoinHostPort(host, strconv.Itoa(l.Port))
	switch {
	case !tgt.enabled:
		c.Add("entry.moduleDisabled", sitediag.StatusError)
		return c.Finish()
	case !l.Enable:
		c.Add("entry.listenerDisabled", sitediag.StatusError, "port", strconv.Itoa(l.Port))
		c.Link(sitediag.LinkListener, "")
		return c.Finish()
	case !tgt.running:
		c.Add("entry.notRunning", sitediag.StatusError, "port", strconv.Itoa(l.Port), "error", tgt.runErr)
		c.Link(sitediag.LinkListener, "")
		return c.Finish()
	}
	if !tgt.site.Enable {
		code := "entry.siteDisabled"
		if tgt.isDeflt {
			code = "entry.defaultDisabled"
		}
		c.Add(code, sitediag.StatusError)
		c.Link(sitediag.LinkSite, "")
	}
	for _, d := range dial {
		port := strconv.Itoa(d.port)
		a := net.JoinHostPort(host, port)
		switch {
		case d.err == nil:
			code := "entry.portOpen"
			if d.extra {
				code = "entry.httpPortOpen"
			}
			c.Add(code, sitediag.StatusOK, "addr", a, "ms", sitediag.Millis(d.elapsed))
		default:
			code := "entry.portClosed"
			if d.extra {
				code = "entry.httpPortClosed"
			}
			c.Add(code, sitediag.StatusError, "addr", a, "reason", sitediag.ClassifyErr(d.err))
			c.Link(sitediag.LinkListener, "")
		}
	}
	if len(dial) == 0 {
		c.Add("common.canceled", sitediag.StatusSkip, "addr", addr)
	}
	// 域名在运行中的站点表里匹配到的站点：被另一个站点（如更长的通配）抢先匹配时，访客看到的是那个站点
	if domain != "" && !tgt.isDeflt && tgt.routed != nil && tgt.routed.site.Key != tgt.site.Key {
		if tgt.routed.deflt {
			c.Add("entry.routedDefault", sitediag.StatusError, "domain", domain)
		} else {
			c.Add("entry.routedElsewhere", sitediag.StatusError, "domain", domain, "site", siteLabel(tgt.routed.site))
			c.Link(sitediag.LinkSite, tgt.routed.site.Key)
		}
	}
	if fwopen.IsLoopback(l.ListenIP) {
		// 只监听回环：外部只能经本机的端口转发、协议分流、frp 等进入，界面会补充识别到的转发入口
		c.Add("entry.loopbackOnly", sitediag.StatusWarn, "addr", addr)
	} else if l.AutoFirewall {
		if tgt.fwFailed {
			c.Add("entry.firewallFailed", sitediag.StatusWarn, "message", tgt.fwStatus)
			c.Link(sitediag.LinkListener, "")
		} else if tgt.fwStatus != "" {
			c.Add("entry.firewall", sitediag.StatusOK, "message", tgt.fwStatus)
		}
	} else {
		c.Add("entry.firewallManual", sitediag.StatusInfo, "port", strconv.Itoa(l.Port))
	}
	if l.AccessScheme != "" || l.AccessPort > 0 {
		c.Add("entry.accessOverride", sitediag.StatusInfo, "scheme", l.AccessScheme, "port", strconv.Itoa(l.AccessPort))
	}
	if l.AcceptProxyProtocol {
		c.Add("entry.proxyProtocol", sitediag.StatusInfo)
	}
	return c.Finish()
}

// diagCert 检查证书：证书模块中有没有覆盖域名的证书（未签发）、实际握手出示的证书是否过期、名称是否匹配。
func diagCert(tgt diagTarget, domain string, reply siteReply) sitediag.Check {
	c := sitediag.NewCheck(sitediag.IDCert)
	if !tgt.listener.TLS {
		c.Add("cert.notTLS", sitediag.StatusSkip)
		return c.Finish()
	}
	if domain == "" {
		c.Add("cert.noDomain", sitediag.StatusSkip)
		return c.Finish()
	}
	var stored *x509.Certificate
	if tgt.certs == nil {
		c.Add("cert.noSource", sitediag.StatusError)
		return c.Finish()
	}
	cert, err := tgt.certs.GetCertificate(&tls.ClientHelloInfo{ServerName: domain})
	if err != nil || cert == nil {
		diagMissingCert(c, tgt.certs, domain)
	} else {
		stored = sitediag.LeafOf(cert)
	}
	leaf := reply.leaf
	switch {
	case leaf != nil:
		if stored != nil && sitediag.Fingerprint(stored) != sitediag.Fingerprint(leaf) {
			// 证书已续期但监听仍在出示旧证书，或站点单独指定了证书
			c.Add("cert.servedDiffers", sitediag.StatusInfo)
		}
		c.Add("cert.served", sitediag.StatusInfo, "ms", sitediag.Millis(reply.elapsed))
	case reply.err != nil && tgt.running:
		c.Add("cert.handshakeFailed", sitediag.StatusError, "reason", sitediag.ClassifyErr(reply.err))
		leaf = stored
	default:
		leaf = stored
	}
	if leaf != nil {
		sitediag.CheckLeaf(c, leaf, domain, time.Now())
		c.Link(sitediag.LinkCert, domain)
	}
	return c.Finish()
}

// certExplainer 由证书模块实现：没有可用证书时说明原因（已过期、已停用、申请中、申请失败、尚未签发）。
type certExplainer interface {
	CertMissingReason(name string) (reason, cert, detail string)
}

// diagMissingCert 报告没有可用证书覆盖域名：证书模块能说明原因时给出原因并跳到对应证书，
// 否则为未签发，跳到新增证书并预填域名（通配站点预填通配域名）。
func diagMissingCert(c *sitediag.Check, certs CertSource, domain string) {
	if ex, ok := certs.(certExplainer); ok {
		reason, name, detail := ex.CertMissingReason(domain)
		code := map[string]string{
			"expired": "cert.storedExpired", "disabled": "cert.disabled", "obtaining": "cert.obtaining",
			"failed": "cert.obtainFailed", "pending": "cert.pending",
		}[reason]
		if code != "" {
			st := sitediag.StatusError
			if reason == "obtaining" {
				st = sitediag.StatusWarn
			}
			kv := []string{"domain", domain, "cert", name}
			switch reason {
			case "expired":
				kv = append(kv, "notAfter", detail)
			case "failed":
				kv = append(kv, "error", detail)
			}
			c.Add(code, st, kv...)
			c.Link(sitediag.LinkCert, domain)
			return
		}
	}
	c.Add("cert.missing", sitediag.StatusError, "domain", domain)
	add := domain
	if rest, ok := strings.CutPrefix(domain, wildcardProbeLabel); ok {
		add = "*." + rest
	}
	c.Link(sitediag.LinkCertAdd, add)
}

// backendResult 是一个后端的探测结果。
type backendResult struct {
	url     string
	scope   string
	backup  bool
	status  int
	err     error
	elapsed time.Duration
}

// diagBackends 探测反向代理站点的后端（站点后端与分路径后端，最多 diagMaxBackends 个）与其他类型站点的分路径后端：
// 与主动健康检查走同一条路径（同样的代理、TLS 与 h2c 设置），超时取 diagProbeTimeout。
// domain 为本次体检的域名，站点开启 upstreamSniFromHost 时用它作 SNI，与访客经该域名访问时一致。
func diagBackends(ctx context.Context, s Site, domain string) []backendResult {
	if s.Type == TypeClose || (s.Type != TypeProxy && len(s.Locations) == 0) {
		return nil
	}
	type job struct {
		p      *pool
		u      *upstream
		scope  string
		backup bool
	}
	var jobs []job
	add := func(scope string, targets []string) {
		if len(targets) == 0 {
			return
		}
		cp := s
		cp.Targets = targets
		// 与健康检查相同的请求；超时由下面的上下文控制，这里给足够大的值
		cp.Health = HealthCheck{Mode: "http", Path: "/", Timeout: 3600}
		p, err := newPool(cp, nil)
		if err != nil {
			return
		}
		// 后端可能就是本实例的另一个监听，探测连接同样登记，不计入入侵防护
		p.dial = diagDial
		if name := upstreamSNIName(domain); s.UpstreamSNIFromHost && name != "" {
			p.sni = name
		}
		for _, u := range p.ups {
			if len(jobs) >= diagMaxBackends {
				return
			}
			jobs = append(jobs, job{p: p, u: u, scope: scope, backup: u.backup})
		}
	}
	if s.Type == TypeProxy {
		add("", s.Targets)
	}
	for _, loc := range s.Locations {
		add(scopeLocation, loc.Targets)
	}
	out := make([]backendResult, len(jobs))
	tasks := make([]func(context.Context), len(jobs))
	for i, j := range jobs {
		tasks[i] = func(ctx context.Context) {
			pctx, cancel := context.WithTimeout(ctx, diagProbeTimeout)
			defer cancel()
			start := time.Now()
			err := j.p.probe(pctx, j.u)
			res := backendResult{url: j.u.displayURL(), scope: j.scope, backup: j.backup, elapsed: time.Since(start)}
			var se *statusError
			if errors.As(err, &se) {
				res.status = se.code
			} else {
				res.err = err
			}
			out[i] = res
		}
	}
	sitediag.Parallel(ctx, diagConcurrency, tasks...)
	for i := range out {
		if out[i].url == "" {
			// 总时限已到，任务没有开始
			out[i] = backendResult{url: jobs[i].u.displayURL(), scope: jobs[i].scope, backup: jobs[i].backup, err: context.Canceled}
		}
	}
	return out
}

// diagBackend 汇总后端：逐个后端的连通性、耗时与状态码，运行中的健康状态，以及经 Gately 访问时的网关错误。
func diagBackend(tgt diagTarget, results []backendResult, reply siteReply) sitediag.Check {
	c := sitediag.NewCheck(sitediag.IDBackend)
	s := tgt.site
	// 非反向代理站点有分路径后端时接着检查这些后端（#216、#237），只有拒绝访问的规则时没有后端可查
	pathBackends := s.Type != TypeClose && slices.ContainsFunc(s.Locations, func(l Location) bool { return len(l.Targets) > 0 })
	switch s.Type {
	case TypeProxy:
	case TypeStatic:
		if st, err := os.Stat(s.Root); err != nil || !st.IsDir() {
			c.Add("backend.staticMissing", sitediag.StatusError, "root", s.Root)
			c.Link(sitediag.LinkSite, "")
		} else {
			c.Add("backend.staticOk", sitediag.StatusOK, "root", s.Root)
		}
	case TypeRedirect:
		c.Add("backend.redirect", sitediag.StatusInfo, "to", redactURL(s.RedirectTo))
	default:
		if !pathBackends {
			c.Add("backend.none", sitediag.StatusSkip, "type", s.Type)
		}
	}
	// 分路径规则中的静态文件目录同样检查是否存在（#237）
	if s.Type != TypeClose {
		for _, l := range s.Locations {
			if l.Deny != "" || l.Action != TypeStatic {
				continue
			}
			if st, err := os.Stat(l.Root); err != nil || !st.IsDir() {
				c.Add("backend.staticMissing", sitediag.StatusError, "root", l.Root)
				c.Link(sitediag.LinkSite, "")
			} else {
				c.Add("backend.staticOk", sitediag.StatusOK, "root", l.Root)
			}
		}
	}
	if s.Type != TypeProxy && !pathBackends {
		return c.Finish()
	}
	if len(results) == 0 {
		c.Add("backend.noTargets", sitediag.StatusError)
		c.Link(sitediag.LinkSite, "")
		return c.Finish()
	}
	// 至少一个后端可用时，其余后端的故障只影响负载均衡与故障转移，降为警告
	anyOK := false
	for _, r := range results {
		if r.err == nil && r.status < 500 {
			anyOK = true
			break
		}
	}
	failStatus := sitediag.StatusError
	if anyOK {
		failStatus = sitediag.StatusWarn
	}
	timeout := sitediag.FormatSeconds(diagProbeTimeout)
	for _, r := range results {
		kv := []string{"url", r.url, "ms", sitediag.Millis(r.elapsed), "scope", r.scope}
		if r.backup {
			kv = append(kv, "backup", "1")
		}
		switch {
		case r.err == nil && r.status == 0:
			c.Add("backend.ok", sitediag.StatusOK, kv...)
		case r.err == nil && r.status < 500:
			c.Add("backend.status4xx", sitediag.StatusOK, append(kv, "status", strconv.Itoa(r.status))...)
		case r.err == nil:
			c.Add("backend.status5xx", failStatus, append(kv, "status", strconv.Itoa(r.status))...)
		default:
			kind := sitediag.ClassifyErr(r.err)
			switch kind {
			case sitediag.ErrTimeout:
				c.Add("backend.timeout", failStatus, append(kv, "seconds", timeout)...)
			case sitediag.ErrCanceled:
				c.Add("backend.canceled", sitediag.StatusSkip, kv...)
			default:
				c.Add("backend.failed", failStatus, append(kv, "reason", kind)...)
			}
		}
	}
	if len(results) == diagMaxBackends {
		c.Add("backend.truncated", sitediag.StatusInfo, "count", strconv.Itoa(diagMaxBackends))
	}
	// 运行中的健康状态：主动检查或被动摘除标记为不可用的后端
	if tgt.handler != nil {
		for _, u := range tgt.handler.upstreamStatus() {
			if !u.Healthy {
				c.Add("backend.markedDown", sitediag.StatusWarn, "url", u.URL)
			}
		}
	}
	// 经 Gately 访问站点时的网关错误：后端全部不可用（502）或超时（504）
	if reply.err == nil && (reply.resp.Status == http.StatusBadGateway || reply.resp.Status == http.StatusGatewayTimeout ||
		reply.resp.Status == http.StatusServiceUnavailable) {
		c.Add("backend.viaGateway", sitediag.StatusError, "status", strconv.Itoa(reply.resp.Status))
	}
	if st := c.Worst(); st == sitediag.StatusWarn || st == sitediag.StatusError {
		c.Link(sitediag.LinkSite, "")
	}
	return c.Finish()
}

// redactURL 去掉地址中的用户信息与查询串。
func redactURL(s string) string {
	if i := strings.IndexAny(s, "?#"); i >= 0 {
		s = s[:i]
	}
	if i := strings.Index(s, "://"); i >= 0 {
		rest := s[i+3:]
		if at := strings.LastIndex(strings.SplitN(rest, "/", 2)[0], "@"); at >= 0 {
			s = s[:i+3] + rest[at+1:]
		}
	}
	return s
}

// diagAuthKind 返回站点配置的认证方式（访问首页时生效的那一种）。
func diagAuthKind(s Site) sitediag.AuthKind {
	switch {
	case s.ForwardAuth.URL != "":
		return sitediag.AuthForward
	case s.WebAuth:
		return sitediag.AuthWeb
	case s.BasicAuth:
		return sitediag.AuthBasic
	}
	return sitediag.AuthNone
}

// diagAuth 不带凭据访问站点首页，判断认证是否按配置生效（网页认证跳转登录页、基本认证要求凭据、转发认证可达）。
func diagAuth(tgt diagTarget, reply siteReply) sitediag.Check {
	c := sitediag.NewCheck(sitediag.IDAuth)
	s := tgt.site
	if s.Type == TypeClose {
		c.Add("auth.closeSite", sitediag.StatusSkip)
		return c.Finish()
	}
	if !tgt.running || !tgt.listener.Enable {
		c.Add("auth.notRunning", sitediag.StatusSkip)
		return c.Finish()
	}
	if reply.err != nil {
		kind := sitediag.ClassifyErr(reply.err)
		if kind == sitediag.ErrCanceled {
			c.Add("common.canceled", sitediag.StatusSkip)
			return c.Finish()
		}
		if kind == sitediag.ErrTimeout && s.Type == TypeProxy && diagAuthKind(s) == sitediag.AuthNone {
			// 无需认证的反代站点首页超时，原因在后端（见后端检查），认证没有可验证的内容
			c.Add("auth.backendFailed", sitediag.StatusSkip, "reason", kind)
			return c.Finish()
		}
		if kind == sitediag.ErrTLS && tgt.listener.TLS {
			// TLS 握手失败（多为缺少证书）已在证书检查中报告，认证跳转无法验证
			c.Add("auth.tlsFailed", sitediag.StatusSkip)
			return c.Finish()
		}
		c.Add("auth.requestFailed", sitediag.StatusError, "reason", kind)
		return c.Finish()
	}
	if reply.resp.Status == 0 {
		c.Add("common.canceled", sitediag.StatusSkip)
		return c.Finish()
	}
	kind := diagAuthKind(s)
	if st := reply.resp.Status; kind == sitediag.AuthNone && s.Type == TypeProxy &&
		(st == http.StatusBadGateway || st == http.StatusServiceUnavailable || st == http.StatusGatewayTimeout) {
		// 网关错误由后端不可用引起，已在后端检查中报告
		c.Add("auth.backendFailed", sitediag.StatusSkip, "status", strconv.Itoa(st))
		return c.Finish()
	}
	if s.AuthOptional && kind != sitediag.AuthNone {
		// 认证只作用于标记为必须认证的路径，首页按公开访问判断
		c.Add("auth.optional", sitediag.StatusInfo)
		kind = sitediag.AuthNone
	}
	c.Add("auth.configured", sitediag.StatusInfo, "kind", string(kind), "ms", sitediag.Millis(reply.elapsed))
	prefix := authPath
	if tgt.handler != nil {
		prefix = tgt.handler.site.authPrefix()
	}
	sitediag.CheckAuth(c, kind, reply.resp, prefix)
	if st := c.Worst(); st == sitediag.StatusWarn || st == sitediag.StatusError {
		c.Link(sitediag.LinkSite, "")
	}
	return c.Finish()
}

// diagRecent 汇总近期请求：近 15 分钟的请求数、4xx/5xx、首字节延迟与拦截次数，以及访客审计中今天的访客数。
func diagRecent(tgt diagTarget) sitediag.Check {
	c := sitediag.NewCheck(sitediag.IDRecent)
	h := tgt.handler
	if h == nil {
		c.Add("recent.notRunning", sitediag.StatusSkip)
		return c.Finish()
	}
	v := h.metrics.view(diagRecentMinutes, time.Now())
	var req, s4, s5 int64
	var p95 float64
	for _, p := range v.Series {
		req += p.Requests
		s4 += p.S4xx
		s5 += p.S5xx
		if p.P95 > p95 {
			p95 = p.P95
		}
	}
	mins := strconv.Itoa(diagRecentMinutes)
	switch {
	case req == 0:
		c.Add("recent.none", sitediag.StatusInfo, "minutes", mins)
	default:
		ratio := float64(s5) / float64(req)
		st := sitediag.StatusOK
		switch {
		case s5 >= 5 && ratio >= 0.2:
			st = sitediag.StatusError
		case s5 > 0 && ratio >= 0.05:
			st = sitediag.StatusWarn
		}
		c.Add("recent.requests", st, "minutes", mins, "requests", strconv.FormatInt(req, 10),
			"s4xx", strconv.FormatInt(s4, 10), "s5xx", strconv.FormatInt(s5, 10),
			"p95", strconv.FormatFloat(p95, 'f', 0, 64))
	}
	var blocked int64
	bl := h.stats.blocked()
	for _, n := range bl {
		blocked += n
	}
	if blocked > 0 {
		c.Add("recent.blocked", sitediag.StatusInfo, "total", strconv.FormatInt(blocked, 10),
			"ban", strconv.FormatInt(bl["ban"], 10), "ip", strconv.FormatInt(bl["ip"], 10),
			"country", strconv.FormatInt(bl["country"], 10), "asn", strconv.FormatInt(bl["asn"], 10), "preFilter", strconv.FormatInt(bl["preFilter"], 10), "rateLimit", strconv.FormatInt(bl["rateLimit"], 10),
			"waf", strconv.FormatInt(bl["waf"], 10))
	}
	if tgt.visits != nil {
		site := tgt.listener.Key + "/" + tgt.siteKey
		if tgt.isDeflt {
			site = "-"
		}
		res := tgt.visits.Query(visitors.Query{Days: 1, Site: site, Limit: 1})
		c.Add("recent.visitors", sitediag.StatusInfo, "visitors", strconv.Itoa(res.Summary.Visitors),
			"requests", strconv.FormatUint(res.Summary.Requests, 10), "denied", strconv.FormatUint(res.Summary.Denied, 10))
		c.Link(sitediag.LinkVisitors, site)
	}
	return c.Finish()
}

// registerDiagnose 注册站点体检接口。
func (m *Module) registerDiagnose(r module.Router) {
	r.HandleFunc("POST /diagnose", m.handleDiagnose)
	module.DocOf(r, "POST /diagnose", module.Doc{Summary: "站点体检：从本机依次检查解析、入口、证书、后端、认证跳转与近期请求", Req: &diagnoseRequest{}, Resp: &sitediag.Report{}})
}

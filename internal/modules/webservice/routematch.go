package webservice

// 请求路由试匹配（管理体验第 5 阶段 5B）：给定一个访问地址，说明它会进入哪个监听、命中哪个站点与路径规则，以及原因。
//
// 结果直接取自运行中的监听：监听层的去向由 listenerRunner.dispatch 决定（与 ServeHTTP 共用），站点内依次调用
// 运行时同样使用的 firstRewrite、matchRule、needAuth、matchLocation 与证书模块的 GetCertificate，不另写一套匹配规则，
// 预览与实际处理一致（routematch_test.go 用固定样例同时发出真实请求核对）。
// 依赖访客地址、登录状态、限流计数、分享链接等只能在请求到达时确定的环节，结果中明确标注为运行时决定。
// 本文件只读取运行状态，不写配置、不计数、不发起任何网络请求。

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/wangwanjie/gately/internal/geoip"
	"github.com/wangwanjie/gately/internal/httpx"
)

// 试匹配结果中监听层的去向（RouteMatchListener.Outcome）。
const (
	routeOutcomeSite          = "site"          // 交给站点处理
	routeOutcomeRedirect      = "redirectHTTPS" // 明文请求跳转到 HTTPS
	routeOutcomeOAuth         = "oauthCallback" // 第三方登录回调
	routeOutcomeOIDC          = "oidc"          // 内置 OIDC 身份提供方的协议路径
	routeOutcomeMisdirected   = "misdirected"   // 连接合并误投，应答 421
	routeOutcomeNotFound      = "notFound"      // 没有站点匹配且没有默认站点，应答 404
	routeOutcomeNotRunning    = "notRunning"    // 监听停用或未能启动
	routeOutcomePlainRejected = "plainRejected" // HTTPS 端口不接受明文 HTTP
	routeOutcomeTLSOnHTTP     = "tlsOnHTTP"     // 以 https 访问明文 HTTP 端口，握手失败
	routeOutcomeNoCert        = "noCert"        // 没有覆盖该域名的证书，握手失败
)

// RouteMatchStep 是试匹配说明中的一步。Code 为步骤类型，管理界面按它显示说明；Params 为说明中的取值（域名、规则、地址等，原样展示）。
// Runtime 为 true 表示这一步的结果要到请求到达时才能确定（取决于访客地址、登录状态、限流计数等）；
// Verdict 为提供了访客地址时按当前运行状态评估的结果：allow、deny 或空（未评估）。
type RouteMatchStep struct {
	Code    string            `json:"code"`
	Params  map[string]string `json:"params,omitempty"`
	Runtime bool              `json:"runtime,omitempty"`
	Verdict string            `json:"verdict,omitempty"`
}

// RouteMatchSite 是命中的站点。
type RouteMatchSite struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Default bool   `json:"default,omitempty"`
	// Domain 为命中的域名规则，MatchKind 为 exact（精确）、wildcard（通配）、any（*）或 default（没有站点匹配，交给默认站点）
	Domain    string `json:"domain,omitempty"`
	MatchKind string `json:"matchKind"`
}

// RouteMatchListener 是一个可能接收该请求的监听上的试匹配结果。
type RouteMatchListener struct {
	Listener     string `json:"listener"`
	ListenerName string `json:"listenerName"`
	Port         int    `json:"port"`
	// Entry 为请求进入监听的端口：main（主端口）或 httpPort（额外 HTTP 端口）
	Entry   string `json:"entry"`
	Running bool   `json:"running"`
	// Error 为监听启动失败的原因（原样展示）
	Error   string          `json:"error,omitempty"`
	Outcome string          `json:"outcome"`
	Site    *RouteMatchSite `json:"site,omitempty"`
	// Location 为命中的分路径规则前缀，Rule 为命中的路径规则前缀
	Location string `json:"location,omitempty"`
	Rule     string `json:"rule,omitempty"`
	// Status 为可以确定时的响应状态码（跳转、404、421、444、固定文本等）：标为运行时决定的步骤（访问控制、WAF、认证）
	// 都通过时的结果；0 表示取决于后端
	Status int `json:"status,omitempty"`
	// RedirectTo 为跳转地址（跳转到 HTTPS、重写跳转与重定向站点）
	RedirectTo string `json:"redirectTo,omitempty"`
	// Cert 为 HTTPS 握手时会选用的证书
	Cert  *SiteCert        `json:"cert,omitempty"`
	Steps []RouteMatchStep `json:"steps"`
}

// RouteMatchResult 是一次试匹配的结果。
type RouteMatchResult struct {
	URL    string `json:"url"`
	Method string `json:"method"`
	Scheme string `json:"scheme"`
	Host   string `json:"host"`
	Port   int    `json:"port"`
	Path   string `json:"path"`
	// ClientIP 为参与评估的访客地址，未提供时为空，访问控制标为运行时决定
	ClientIP string `json:"clientIp,omitempty"`
	// Candidates 为端口相符（或指定）的监听上的结果；为空表示本机没有监听这个端口
	Candidates []RouteMatchListener `json:"candidates"`
	// Revision 为 Web 服务配置与监听运行状态的摘要，配置变化后不同，管理界面据此重新核对
	Revision string `json:"revision"`
}

// routeMatchQuery 是试匹配的输入。
type routeMatchQuery struct {
	URL      string
	Method   string
	Listener string
	ClientIP string
}

// errRouteMatchURL 表示访问地址无法解析。
var errRouteMatchURL = errors.New("访问地址需以 http:// 或 https:// 开头并包含域名")

// handleRouteMatch 处理 GET /route-match?url=&method=&listener=&ip=。只读，只读账号也可使用。
func (m *Module) handleRouteMatch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := m.routeMatch(routeMatchQuery{URL: q.Get("url"), Method: q.Get("method"), Listener: q.Get("listener"), ClientIP: q.Get("ip")})
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	httpx.OK(w, res)
}

// parseRouteURL 解析访问地址，补全默认端口。
func parseRouteURL(raw string) (*url.URL, int, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return nil, 0, errRouteMatchURL
	}
	port := 80
	if u.Scheme == "https" {
		port = 443
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n <= 0 || n > 65535 {
			return nil, 0, errRouteMatchURL
		}
		port = n
	}
	if u.Path == "" {
		u.Path = "/"
	}
	return u, port, nil
}

// routeMatch 计算试匹配结果。
func (m *Module) routeMatch(q routeMatchQuery) (*RouteMatchResult, error) {
	u, port, err := parseRouteURL(q.URL)
	if err != nil {
		return nil, err
	}
	method := strings.ToUpper(strings.TrimSpace(q.Method))
	if method == "" {
		method = http.MethodGet
	}
	// 只接受大写字母组成的方法名：构造请求的 httptest.NewRequest 遇到非法方法会 panic
	if len(method) > 16 || strings.TrimFunc(method, func(r rune) bool { return r >= 'A' && r <= 'Z' }) != "" {
		return nil, errors.New("请求方法无效")
	}
	var client netip.Addr
	if s := strings.TrimSpace(q.ClientIP); s != "" {
		a, err := netip.ParseAddr(s)
		if err != nil {
			return nil, errors.New("访客地址无效")
		}
		client = a.Unmap()
	}
	res := &RouteMatchResult{URL: u.String(), Method: method, Scheme: u.Scheme, Host: hostOnly(u.Host), Port: port, Path: u.EscapedPath(), Candidates: []RouteMatchListener{}}
	if client.IsValid() {
		res.ClientIP = client.String()
	}

	// 在锁内取得监听配置与运行器的快照，之后的匹配只读取不可变的站点表
	type target struct {
		cfg    Listener
		runner *listenerRunner
		err    string
		entry  string
	}
	var targets []target
	m.mu.Lock()
	sum := sha256.New()
	_ = json.NewEncoder(sum).Encode(m.cfg.Listeners)
	for _, l := range m.cfg.Listeners {
		entry := ""
		switch {
		case l.Port == port:
			entry = "main"
		case l.HTTPPort > 0 && l.HTTPPort == port:
			entry = "httpPort"
		}
		if q.Listener != "" {
			if l.Key != q.Listener {
				continue
			}
			if entry == "" {
				entry = "main"
			}
		} else if entry == "" {
			continue
		}
		run := m.runners[l.Key]
		if run != nil && run.ln == nil {
			run = nil
		}
		if entry == "httpPort" && run != nil && run.httpLn == nil {
			run = nil
		}
		targets = append(targets, target{cfg: l, runner: run, err: m.errors[l.Key], entry: entry})
		sum.Write([]byte(l.Key + "|" + strconv.FormatBool(run != nil) + "|" + m.errors[l.Key] + "\n"))
	}
	certs := m.certs
	m.mu.Unlock()
	res.Revision = hex.EncodeToString(sum.Sum(nil)[:12])

	for _, t := range targets {
		res.Candidates = append(res.Candidates, matchOnListener(t.cfg, t.runner, t.err, t.entry, u, method, client, certs))
	}
	// 运行中的监听排在前面，其余按配置顺序
	sort.SliceStable(res.Candidates, func(i, j int) bool {
		return res.Candidates[i].Running && !res.Candidates[j].Running
	})
	return res, nil
}

// routeRequest 构造与真实请求等价的请求对象：Host、路径、查询串、方法，经 HTTPS 时带 TLS 状态与 SNI，
// 经额外 HTTP 端口时带上与 start 中相同的上下文标记。对端地址为访客地址（未提供时用文档地址，不参与判断）。
func routeRequest(u *url.URL, method string, entry string, tlsOn bool, client netip.Addr) *http.Request {
	// 直接构造请求对象：httptest.NewRequest 会把 RequestURI 重新按请求行解析，查询串含空格等字符时直接 panic
	uu := *u
	uu.Scheme, uu.Host, uu.User, uu.Fragment, uu.RawFragment = "", "", nil, "", ""
	r := (&http.Request{
		Method: method, URL: &uu, Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1,
		Header: http.Header{}, Body: http.NoBody, Host: u.Host, RequestURI: uu.RequestURI(),
	}).WithContext(context.Background())
	if tlsOn {
		r.TLS = &tls.ConnectionState{ServerName: hostOnly(u.Host), HandshakeComplete: true}
	}
	addr := netip.MustParseAddr("192.0.2.1")
	if client.IsValid() {
		addr = client
	}
	r.RemoteAddr = net.JoinHostPort(addr.String(), "50000")
	if entry == "httpPort" {
		r = r.WithContext(context.WithValue(r.Context(), ctxKeyHTTPPort{}, true))
	}
	return r
}

// matchOnListener 计算请求在一个监听上的去向。
func matchOnListener(cfg Listener, run *listenerRunner, startErr, entry string, u *url.URL, method string, client netip.Addr, certs CertSource) RouteMatchListener {
	out := RouteMatchListener{Listener: cfg.Key, ListenerName: cfg.Name, Port: cfg.Port, Entry: entry, Steps: []RouteMatchStep{}}
	if entry == "httpPort" {
		out.Port = cfg.HTTPPort
	}
	out.Steps = append(out.Steps, RouteMatchStep{Code: "listener", Params: map[string]string{"port": strconv.Itoa(out.Port), "entry": entry, "tls": strconv.FormatBool(cfg.TLS && entry == "main")}})
	if run == nil {
		out.Outcome = routeOutcomeNotRunning
		out.Error = startErr
		return out
	}
	out.Running = true
	// 监听级国家过滤先于握手与站点匹配（见 listengeo.go）
	if g := run.geo.Load(); g != nil {
		st := RouteMatchStep{Code: "listenerCountry", Params: map[string]string{"mode": g.mode, "countries": strings.Join(g.codes, ",")}, Runtime: true}
		if client.IsValid() {
			st.Verdict = "allow"
			if !g.allowed(client) {
				st.Verdict = "deny"
			}
		}
		out.Steps = append(out.Steps, st)
	}
	https := u.Scheme == "https"
	tlsPort := cfg.TLS && entry == "main"
	switch {
	case https && !tlsPort:
		out.Outcome = routeOutcomeTLSOnHTTP
		return out
	case !https && tlsPort && cfg.PlainHTTP == "":
		out.Outcome = routeOutcomePlainRejected
		return out
	}
	if https {
		// 与握手时相同：证书模块的 GetCertificate 按 SNI 选择证书
		sni := hostOnly(u.Host)
		var c *tls.Certificate
		var err error
		if certs != nil {
			c, err = certs.GetCertificate(&tls.ClientHelloInfo{ServerName: sni})
		}
		if certs == nil || err != nil || c == nil {
			out.Outcome = routeOutcomeNoCert
			out.Steps = append(out.Steps, RouteMatchStep{Code: "noCert", Params: map[string]string{"sni": sni}})
			return out
		}
		name, notAfter := certSummary(c, sni)
		out.Cert = &SiteCert{Domain: sni, Name: name, NotAfter: notAfter}
		out.Steps = append(out.Steps, RouteMatchStep{Code: "cert", Params: map[string]string{"sni": sni, "cert": name}})
	}
	r := routeRequest(u, method, entry, https, client)
	d := run.dispatch(r)
	switch d.step {
	case stepRedirectHTTPS, stepRedirectHTTPSPort:
		// 跳转地址由运行时的同一个函数写出，从录制的响应中取得
		rec := httptest.NewRecorder()
		if d.step == stepRedirectHTTPS {
			redirectToHTTPS(rec, r)
		} else {
			redirectToHTTPSPort(rec, r, run.current().httpsPort)
		}
		out.Outcome, out.Status, out.RedirectTo = routeOutcomeRedirect, rec.Code, rec.Header().Get("Location")
		out.Steps = append(out.Steps, RouteMatchStep{Code: "redirectHTTPS", Params: map[string]string{"to": out.RedirectTo}})
		return out
	case stepOAuthCallback:
		out.Outcome = routeOutcomeOAuth
		out.Steps = append(out.Steps, RouteMatchStep{Code: "oauthCallback"})
		return out
	case stepOIDC:
		out.Outcome = routeOutcomeOIDC
		out.Steps = append(out.Steps, RouteMatchStep{Code: "oidc"})
		if d.site != nil {
			out.Site = routeSiteOf(run, d.site, r.Host)
			out.Steps = append(out.Steps, accessSteps(d.site, r, client, true)...)
		}
		return out
	case stepMisdirected:
		out.Outcome, out.Status = routeOutcomeMisdirected, http.StatusMisdirectedRequest
		return out
	case stepNotFound:
		out.Outcome, out.Status = routeOutcomeNotFound, http.StatusNotFound
		out.Steps = append(out.Steps, RouteMatchStep{Code: "notFound", Params: map[string]string{"host": hostOnly(r.Host)}})
		return out
	}
	out.Outcome = routeOutcomeSite
	out.Site = routeSiteOf(run, d.site, r.Host)
	params := map[string]string{"kind": out.Site.MatchKind}
	if out.Site.Domain != "" {
		params["domain"] = out.Site.Domain
	}
	out.Steps = append(out.Steps, RouteMatchStep{Code: "site", Params: params})
	explainSite(&out, d.site, r, client)
	return out
}

// routeSiteOf 返回命中站点的说明：命中的域名规则与匹配方式。
func routeSiteOf(run *listenerRunner, h *siteHandler, host string) *RouteMatchSite {
	s := &RouteMatchSite{Key: h.site.Key, Name: siteLabel(h.site), Type: h.site.Type, Default: h.deflt}
	if h.deflt {
		s.MatchKind = "default"
		return s
	}
	if hit, domain := run.current().matchWithDomain(hostOnly(host)); hit == h {
		s.Domain = domain
	}
	switch matchDomain(s.Domain, hostOnly(host)) {
	case 3:
		s.MatchKind = "exact"
	case 1:
		s.MatchKind = "any"
	default:
		s.MatchKind = "wildcard"
	}
	return s
}

// accessSteps 说明站点的访问控制：封禁、IP 名单、敲门准入、国家过滤、ASN 过滤、限流。
// 提供了访客地址时调用运行时同样的判断函数按当前状态评估；否则标为运行时决定。限流计数始终为运行时决定。
func accessSteps(h *siteHandler, r *http.Request, client netip.Addr, reserved bool) []RouteMatchStep {
	var out []RouteMatchStep
	verdict := func(ok bool) string {
		if ok {
			return "allow"
		}
		return "deny"
	}
	// 封禁对所有站点生效（入侵防护、手动封禁）
	ban := RouteMatchStep{Code: "ban", Runtime: true}
	if client.IsValid() {
		ban.Verdict = verdict(!h.auth.banned(client))
	}
	out = append(out, ban)
	match := h.matchRule(r.URL.Path)
	rule := match.first()
	ipMode := h.site.IPMode
	if rule != nil && rule.ipMode != IPModeOff {
		ipMode = rule.ipMode
	}
	if (ipMode != "" && ipMode != IPModeOff) || len(h.ipDenyList) > 0 || len(h.site.IPDenySets) > 0 {
		st := RouteMatchStep{Code: "ipAccess", Params: map[string]string{"mode": ipMode}, Runtime: true}
		if rule != nil && rule.ipMode != IPModeOff {
			st.Params["rule"] = rule.prefix
		}
		if client.IsValid() {
			st.Verdict = verdict(h.allowedIP(client, match))
		}
		out = append(out, st)
	}
	if h.site.Knock != "" {
		st := RouteMatchStep{Code: "knock", Params: map[string]string{"rule": h.site.Knock}, Runtime: true}
		if client.IsValid() {
			st.Verdict = verdict(h.knockAdmitted(client))
		}
		out = append(out, st)
	}
	if h.site.CountryMode != "" && len(h.countries) > 0 {
		st := RouteMatchStep{Code: "country", Params: map[string]string{"mode": h.site.CountryMode, "countries": strings.Join(h.site.Countries, ",")}, Runtime: true}
		if client.IsValid() {
			st.Verdict = verdict(h.countryAllowed(client))
		}
		out = append(out, st)
	}
	if h.site.ASNMode != CountryOff && len(h.asns) > 0 {
		list := make([]string, 0, len(h.site.ASNs))
		for _, n := range h.site.ASNs {
			list = append(list, geoip.ASNResult{Number: n}.Label())
		}
		st := RouteMatchStep{Code: "asn", Params: map[string]string{"mode": h.site.ASNMode, "asns": strings.Join(list, ",")}, Runtime: true}
		if client.IsValid() {
			st.Verdict = verdict(h.asnAllowed(client))
		}
		out = append(out, st)
	}
	if h.preFilter != nil {
		// 路径与 URI 特征只看请求地址，命中即可判定拒绝；User-Agent 与必带请求头取决于访客，留待运行时决定
		st := RouteMatchStep{Code: "preFilter", Runtime: true}
		if reason, probe := h.preFilter.match(r, !reserved); probe {
			st.Verdict = verdict(false)
		} else if reason == "" && len(h.preFilter.denyUserAgents) == 0 {
			st.Verdict = verdict(true)
		}
		out = append(out, st)
	}
	if h.limiter != nil && h.limiter.applies(r) {
		out = append(out, RouteMatchStep{Code: "rateLimit", Runtime: true})
	}
	return out
}

// explainSite 按 siteHandler.ServeHTTP 与 serveInner 的顺序说明站点内的处理。
func explainSite(out *RouteMatchListener, h *siteHandler, r *http.Request, client netip.Addr) {
	add := func(st RouteMatchStep) {
		out.Steps = append(out.Steps, st)
	}
	if h.site.Type == TypeClose {
		out.Status = statusClosed
		add(RouteMatchStep{Code: "close"})
		return
	}
	out.Steps = append(out.Steps, accessSteps(h, r, client, h.exemptReserved(r))...)
	if h.site.WAF != "" {
		// 带管理员登录态、或开启信任已认证用户时带本站点有效凭据的请求不经过 WAF，见 ServeHTTP
		add(RouteMatchStep{Code: "waf", Params: map[string]string{"instance": h.site.WAF}, Runtime: true})
	}
	if h.site.CORS && r.Method == http.MethodOptions {
		add(RouteMatchStep{Code: "corsPreflight", Runtime: true})
	}
	p := r.URL.Path
	if h.site.KnockGrant.Rule != "" && (p == knockProbePath || p == knockPagePath) {
		add(RouteMatchStep{Code: "knockPage", Params: map[string]string{"path": p}})
		return
	}
	if (p == "/robots.txt" && h.robotsFile != nil) || (p == "/favicon.ico" && h.faviconFile != nil) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			out.Status = http.StatusOK
			add(RouteMatchStep{Code: "siteFile", Params: map[string]string{"path": p}})
			return
		}
	}
	if _, base, ok := h.panelAt(p); ok && strings.HasPrefix(p, base+panelHomePath) {
		add(RouteMatchStep{Code: "panelHome", Params: map[string]string{"path": p}, Runtime: true})
	}
	if h.site.WebAuth && strings.HasPrefix(p, authPath) {
		add(RouteMatchStep{Code: "authPath"})
		return
	}
	// 跳转类重写先于认证执行：用运行时的 applyRewrite 写出跳转，从录制的响应中取得地址
	if rw := h.firstRewrite(p); rw != nil && rw.redirect {
		rec := httptest.NewRecorder()
		h.applyRewrite(rec, r.Clone(r.Context()))
		out.Status, out.RedirectTo = rec.Code, rec.Header().Get("Location")
		add(RouteMatchStep{Code: "rewriteRedirect", Params: map[string]string{"pattern": rw.re.String(), "to": out.RedirectTo}})
		return
	}
	rule, needAuth := h.authRule(h.matchRule(p))
	if rule != nil {
		out.Rule = rule.prefix
	}
	if needAuth {
		mode := "basic"
		switch {
		case h.fwd != nil:
			mode = "forward"
		case h.site.WebAuth:
			mode = "web"
		}
		st := RouteMatchStep{Code: "auth", Params: map[string]string{"mode": mode}, Runtime: true}
		if rule != nil {
			st.Params["rule"] = rule.prefix
		}
		add(st)
	} else if h.site.BasicAuth || h.site.WebAuth || h.fwd != nil {
		st := RouteMatchStep{Code: "authSkipped"}
		if rule != nil {
			st.Params = map[string]string{"rule": rule.prefix}
		}
		add(st)
	}
	if len(h.userRoutes) > 0 {
		add(RouteMatchStep{Code: "userRoutes", Params: map[string]string{"count": strconv.Itoa(len(h.userRoutes))}, Runtime: true})
	}
	// 路径重写在认证之后就地改写路径，分路径规则按改写后的路径匹配
	if rw := h.firstRewrite(p); rw != nil {
		np := rw.re.ReplaceAllString(p, rw.to)
		add(RouteMatchStep{Code: "rewrite", Params: map[string]string{"pattern": rw.re.String(), "from": p, "to": np}})
		p = np
	}
	// 一律显示维护页的计划在拒绝规则之后、其余处理之前生效
	if h.auth != nil && h.auth.maint != nil {
		l := matchLocation(h.locations, p)
		if l == nil || l.deny == "" {
			if h.auth.maint.match(h.site.scope, "", "", true) != nil {
				out.Status = http.StatusServiceUnavailable
				add(RouteMatchStep{Code: "maintenance"})
				return
			}
			// 只有部分后端在计划中时，取决于请求实际选中的后端
			for _, pl := range h.pools() {
				if slices.ContainsFunc(pl.ups, func(u *upstream) bool { return pl.forced(u) != nil }) {
					add(RouteMatchStep{Code: "maintenance", Runtime: true})
					break
				}
			}
		}
	}
	// 分路径规则先于站点自身的处理方式（#216、#237）
	if l := matchLocation(h.locations, p); l != nil {
		out.Location = l.prefix
		if l.deny != "" {
			out.Status = denyStatus(l.deny)
			code := "locationDeny"
			if l.deny == locationDenyClose {
				code = "locationClose"
			}
			add(RouteMatchStep{Code: code, Params: map[string]string{"prefix": l.prefix, "status": strconv.Itoa(out.Status)}})
			return
		}
		if l.action != "" {
			add(RouteMatchStep{Code: "locationContent", Params: map[string]string{"prefix": l.prefix}})
			for _, loc := range h.site.Locations {
				if loc.Prefix == l.prefix {
					s := loc.apply(h.site)
					s.fillDefaults()
					rr := r.Clone(r.Context())
					rr.URL.Path = p
					if s.Type == TypeRedirect {
						stripLocationPrefix(rr.URL, stripPrefixOf(loc))
					}
					explainContent(out, &s, rr)
				}
			}
			return
		}
		targets := h.site.Targets
		for _, loc := range h.site.Locations {
			if loc.Prefix == l.prefix && len(loc.Targets) > 0 {
				targets = loc.Targets
			}
		}
		add(RouteMatchStep{Code: "location", Params: map[string]string{"prefix": l.prefix, "strip": strconv.FormatBool(l.stripPrefix), "targets": strings.Join(targets, ", ")}})
		return
	}
	if h.site.Type == TypeProxy {
		add(RouteMatchStep{Code: "upstream", Params: map[string]string{"targets": strings.Join(h.site.Targets, ", "), "policy": h.site.LBPolicy}})
		return
	}
	rr := r.Clone(r.Context())
	rr.URL.Path = p
	explainContent(out, &h.site, rr)
}

// explainContent 说明由 Gately 直接输出内容的处理方式，站点类型与分路径规则（#237）共用。
func explainContent(out *RouteMatchListener, s *Site, r *http.Request) {
	add := func(st RouteMatchStep) {
		out.Steps = append(out.Steps, st)
	}
	switch s.Type {
	case TypeStatic:
		add(RouteMatchStep{Code: "static", Params: map[string]string{"root": s.Root}})
	case TypeRedirect:
		to, err := redirectTarget(s, r)
		if err != nil {
			add(RouteMatchStep{Code: "redirectPending", Runtime: true})
			return
		}
		out.Status, out.RedirectTo = s.RedirectCode, to
		add(RouteMatchStep{Code: "redirect", Params: map[string]string{"to": to, "code": strconv.Itoa(s.RedirectCode)}})
	case TypeText:
		out.Status = s.StatusCode
		add(RouteMatchStep{Code: "text", Params: map[string]string{"status": strconv.Itoa(s.StatusCode)}})
	case TypePanel:
		add(RouteMatchStep{Code: "panel", Params: map[string]string{"panel": s.Panel}})
	}
}

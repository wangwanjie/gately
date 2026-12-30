package webservice

import (
	"errors"
	"fmt"
	"net/http"
	"net/textproto"
	"strconv"
	"strings"
	"unicode"

	"github.com/wangwanjie/gately/internal/events"
)

// 请求快筛动作（PreFilter.Action）
const (
	preFilterActionDefault = ""
	preFilterAction403     = "403"
	preFilterAction404     = "404"
	preFilterActionClose   = "close"
)

// PreFilter 是站点在限流与 WAF 之前执行的确定性快筛规则（零正则引擎开销）。
// 命中后直接按 Action（留空跟随站点 DenyClose）拒绝请求，单独计入请求快筛的拦截次数（blockPreFilter）。
// 命中禁止路径、URI 特征与 User-Agent 时发布 waf.blocked 事件（Fields 附带 reason 字段）供入侵防护（guard）联动；
// 缺少必带请求头多半是客户端没有配置好，不发布事件，避免把正常访客封禁。
type PreFilter struct {
	Enable bool `json:"enable"`
	// DenyPaths 为禁止访问的路径前缀（大小写不敏感），例如 "/.env"、"/.git/"、"/wp-login.php"
	DenyPaths []string `json:"denyPaths,omitempty"`
	// DenySubstrings 为原始 URI（含查询串，大小写不敏感）禁止包含的字面特征，例如 "..;"、"%2eenv"、"169.254.169.254"
	DenySubstrings []string `json:"denySubstrings,omitempty"`
	// DenyUserAgents 为 User-Agent（大小写不敏感）禁止包含的关键字，例如 "sqlmap"、"nikto"、"nuclei"
	DenyUserAgents []string `json:"denyUserAgents,omitempty"`
	// HeaderRules 为按路径与 HTTP 方法校验必带请求头的规则
	HeaderRules []HeaderCheckRule `json:"headerRules,omitempty"`
	// Action 为命中时的处理方式：""（跟随站点 DenyClose）、"403"、"404"、"close"
	Action string `json:"action,omitempty"`
}

// HeaderCheckRule 是一条按路径前缀与 HTTP 方法校验必带请求头的规则。
type HeaderCheckRule struct {
	// Path 为路径前缀，按路径段边界匹配（/api 匹配 /api 与 /api/x，不匹配 /apix）
	Path string `json:"path"`
	// Methods 为限定的 HTTP 方法（大写，如 POST）；为空时匹配全部方法
	Methods []string `json:"methods,omitempty"`
	// ExemptPaths 为豁免校验的路径前缀（按路径段边界匹配）
	ExemptPaths []string `json:"exemptPaths,omitempty"`
	// ExemptMethods 为 ExemptPaths 生效的 HTTP 方法（大写，如 GET）；为空时对所有方法豁免
	ExemptMethods []string `json:"exemptMethods,omitempty"`
	// RequiredHeaders 为必须存在且去空后非空的请求头名称列表（大小写不敏感）
	RequiredHeaders []string `json:"requiredHeaders"`
}

// 规则数量与事件文本长度上限，防止误配拖慢热路径或日志注入
const (
	maxPreFilterEntries = 500
	maxHeaderRules      = 100
	maxPreFilterTextLen = 200
)

func (p *PreFilter) normalizeAndValidate() error {
	switch strings.TrimSpace(p.Action) {
	case preFilterActionDefault, preFilterAction403, preFilterAction404, preFilterActionClose:
		p.Action = strings.TrimSpace(p.Action)
	default:
		return fmt.Errorf("未知的请求快筛动作 %q（支持 403、404、close 或留空）", p.Action)
	}
	// 停用时保留的规则只是草稿，界面上也不显示，不能因为它没填完整而无法保存站点；重新启用时再校验
	if !p.Enable {
		return nil
	}
	var err error
	if p.DenyPaths, err = cleanPreFilterList(p.DenyPaths, "禁止路径", true); err != nil {
		return err
	}
	for _, s := range p.DenyPaths {
		if s == "/" || cleanReqPath(loosePath(s)) == "/" {
			return errors.New("禁止路径不能为根路径 /")
		}
	}
	if p.DenySubstrings, err = cleanPreFilterList(p.DenySubstrings, "禁止特征", false); err != nil {
		return err
	}
	if p.DenyUserAgents, err = cleanPreFilterList(p.DenyUserAgents, "禁止 User-Agent", false); err != nil {
		return err
	}
	if len(p.HeaderRules) > maxHeaderRules {
		return fmt.Errorf("请求头校验规则最多 %d 条", maxHeaderRules)
	}
	for i := range p.HeaderRules {
		if err := p.HeaderRules[i].normalizeAndValidate(); err != nil {
			return fmt.Errorf("第 %d 条请求头规则无效: %w", i+1, err)
		}
	}
	return nil
}

func cleanPreFilterList(items []string, label string, requireSlash bool) ([]string, error) {
	if len(items) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, raw := range items {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if requireSlash && !strings.HasPrefix(s, "/") {
			return nil, fmt.Errorf("%s %q 需以 / 开头", label, s)
		}
		if len(out) >= maxPreFilterEntries {
			return nil, fmt.Errorf("%s最多 %d 条", label, maxPreFilterEntries)
		}
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// validatePreFilterRulePath 校验请求头规则中的路径与豁免路径，拒绝未解码的 %、脏路径段以及 \、;。
func validatePreFilterRulePath(p, label string) error {
	if !strings.HasPrefix(p, "/") || strings.ContainsAny(p, " \t?#") {
		return fmt.Errorf("%s %q 需以 / 开头且不含空格、? 或 #", label, p)
	}
	if strings.Contains(p, "%") {
		return fmt.Errorf("%s %q 不能含 %%，请直接填写解码后的路径", label, p)
	}
	if strings.ContainsAny(p, `\;`) {
		return fmt.Errorf("%s %q 不能含 \\ 或 ;", label, p)
	}
	if strings.Contains(p, "//") || strings.Contains(p+"/", "/./") || strings.Contains(p+"/", "/../") {
		return fmt.Errorf("%s %q 不能含 .、.. 路径段或连续的 /", label, p)
	}
	return nil
}

func (r *HeaderCheckRule) normalizeAndValidate() error {
	r.Path = strings.TrimSpace(r.Path)
	if err := validatePreFilterRulePath(r.Path, "路径"); err != nil {
		return err
	}
	var err error
	if r.Methods, err = normalizeHTTPMethods(r.Methods); err != nil {
		return err
	}
	if r.ExemptMethods, err = normalizeHTTPMethods(r.ExemptMethods); err != nil {
		return err
	}
	if r.ExemptPaths, err = cleanPreFilterList(r.ExemptPaths, "豁免路径", true); err != nil {
		return err
	}
	for _, ep := range r.ExemptPaths {
		if err := validatePreFilterRulePath(ep, "豁免路径"); err != nil {
			return err
		}
	}
	if len(r.ExemptMethods) > 0 && len(r.ExemptPaths) == 0 {
		return errors.New("豁免方法需与豁免路径一起填写")
	}
	hdrs := make([]string, 0, len(r.RequiredHeaders))
	seen := make(map[string]bool, len(r.RequiredHeaders))
	for _, h := range r.RequiredHeaders {
		raw := strings.TrimSpace(h)
		if !validKeyFieldName(raw) {
			return fmt.Errorf("请求头名称 %q 无效", raw)
		}
		h = textproto.CanonicalMIMEHeaderKey(raw)
		// net/http 读取请求时已把这两个头移走，规则中永远读不到，填写后会拦下全部请求
		if h == "Transfer-Encoding" || h == "Trailer" {
			return fmt.Errorf("请求头 %s 由服务器处理，不能作为必带请求头", h)
		}
		if !seen[h] {
			seen[h] = true
			hdrs = append(hdrs, h)
		}
	}
	if len(hdrs) == 0 {
		return errors.New("至少填写一个必带请求头")
	}
	r.RequiredHeaders = hdrs
	return nil
}

func normalizeHTTPMethods(methods []string) ([]string, error) {
	if len(methods) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(methods))
	seen := make(map[string]bool, len(methods))
	for _, m := range methods {
		m = strings.ToUpper(strings.TrimSpace(m))
		if m == "" {
			continue
		}
		if !isASCIIAlpha(m) {
			return nil, fmt.Errorf("HTTP 方法 %q 无效", m)
		}
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

type compiledHeaderRule struct {
	path            string
	pathLower       string
	methods         map[string]bool
	exemptPaths     []string
	exemptMethods   map[string]bool
	requiredHeaders []string
}

type compiledPreFilter struct {
	denyPaths      []string
	denySubstrings []string
	denyUserAgents []string
	headerRules    []compiledHeaderRule
	action         string
}

func normalizeDenyPathPrefix(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	hasTrailing := strings.HasSuffix(s, "/")
	cleaned := cleanReqPath(loosePath(s))
	if cleaned == "/" {
		return ""
	}
	if hasTrailing && !strings.HasSuffix(cleaned, "/") {
		cleaned += "/"
	}
	return strings.ToLower(cleaned)
}

func compilePreFilter(p PreFilter) *compiledPreFilter {
	if !p.Enable {
		return nil
	}
	c := &compiledPreFilter{action: p.Action}
	for _, s := range p.DenyPaths {
		if norm := normalizeDenyPathPrefix(s); norm != "" {
			c.denyPaths = append(c.denyPaths, norm)
		}
	}
	for _, s := range p.DenySubstrings {
		if s = strings.ToLower(strings.TrimSpace(s)); s != "" {
			c.denySubstrings = append(c.denySubstrings, s)
		}
	}
	for _, s := range p.DenyUserAgents {
		if s = strings.ToLower(strings.TrimSpace(s)); s != "" {
			c.denyUserAgents = append(c.denyUserAgents, s)
		}
	}
	for _, hr := range p.HeaderRules {
		path := cleanReqPath(strings.TrimSpace(hr.Path))
		chr := compiledHeaderRule{
			path:      path,
			pathLower: strings.ToLower(path),
		}
		for _, ep := range hr.ExemptPaths {
			if cep := cleanReqPath(strings.TrimSpace(ep)); cep != "" {
				chr.exemptPaths = append(chr.exemptPaths, cep)
			}
		}
		if len(hr.Methods) > 0 {
			chr.methods = make(map[string]bool, len(hr.Methods))
			for _, m := range hr.Methods {
				chr.methods[strings.ToUpper(m)] = true
			}
		}
		if len(hr.ExemptMethods) > 0 {
			chr.exemptMethods = make(map[string]bool, len(hr.ExemptMethods))
			for _, m := range hr.ExemptMethods {
				chr.exemptMethods[strings.ToUpper(m)] = true
			}
		}
		for _, h := range hr.RequiredHeaders {
			if h = textproto.CanonicalMIMEHeaderKey(strings.TrimSpace(h)); h != "" {
				chr.requiredHeaders = append(chr.requiredHeaders, h)
			}
		}
		if chr.path != "" && len(chr.requiredHeaders) > 0 {
			c.headerRules = append(c.headerRules, chr)
		}
	}
	if len(c.denyPaths) == 0 && len(c.denySubstrings) == 0 && len(c.denyUserAgents) == 0 && len(c.headerRules) == 0 {
		return nil
	}
	return c
}

// cleanPreFilterPath 在 cleanReqPath 基础上保留目录尾斜杠（含 /.），避免 /.git/ 类前缀被 /public/../.git/ 绕过。
func cleanPreFilterPath(p string) string {
	c := cleanReqPath(p)
	if c != "/" && (strings.HasSuffix(p, "/") || strings.HasSuffix(p, "/.")) {
		c += "/"
	}
	return c
}

// exemptReserved 判断请求是否为本站点由 Gately 自己应答的登录与放行页面。这些页面由浏览器直接打开，
// 不会带自定义请求头，必带请求头规则写在 / 时不能把它们拦下。只在对应功能启用时豁免：
// 未启用时这些路径会转发到后端。
func (h *siteHandler) exemptReserved(r *http.Request) bool {
	p := r.URL.Path
	if h.site.WebAuth && strings.HasPrefix(p, authPath) {
		return true
	}
	return h.site.KnockGrant.Rule != "" && (p == knockProbePath || p == knockPagePath)
}

// isPreflight 判断是否为浏览器的跨域预检请求。预检由浏览器自动发出，不带自定义请求头。
func isPreflight(r *http.Request) bool {
	return r.Method == http.MethodOptions && r.Header.Get("Origin") != "" && r.Header.Get("Access-Control-Request-Method") != ""
}

// requestHeader 返回请求头的值；net/http 把 Host 从 Header 移到了 r.Host，单独处理。
func requestHeader(r *http.Request, name string) string {
	if name == "Host" {
		return r.Host
	}
	return r.Header.Get(name)
}

// match 返回命中的拦截原因，空串表示放行。checkHeaders 为 false 时跳过必带请求头规则；
// probe 表示命中的是探测特征（路径、URI、User-Agent），而非缺少请求头。
// 路径类规则同时做标准 cleanReqPath 与兼容 Tomcat/Windows 的 loosePath 归一化：拦截取宽，豁免取严。
func (c *compiledPreFilter) match(r *http.Request, checkHeaders bool) (reason string, probe bool) {
	rawPath := r.URL.Path
	var cleanPath, looseCleanPath string
	ensurePaths := func() {
		if cleanPath == "" {
			cleanPath = cleanPreFilterPath(rawPath)
			looseCleanPath = cleanPreFilterPath(loosePath(rawPath))
		}
	}

	if len(c.denyPaths) > 0 {
		ensurePaths()
		lRaw := strings.ToLower(rawPath)
		lClean := strings.ToLower(cleanPath)
		lLoose := strings.ToLower(looseCleanPath)
		for _, p := range c.denyPaths {
			if strings.HasPrefix(lClean, p) || strings.HasPrefix(lLoose, p) || strings.HasPrefix(lRaw, p) {
				return "path:" + p, true
			}
		}
	}
	if len(c.denySubstrings) > 0 {
		rawURI := r.RequestURI
		if rawURI == "" {
			rawURI = r.URL.RequestURI()
		}
		lu := strings.ToLower(rawURI)
		lp := strings.ToLower(rawPath)
		for _, sub := range c.denySubstrings {
			if strings.Contains(lu, sub) || (lp != lu && strings.Contains(lp, sub)) {
				return "uri:" + sub, true
			}
		}
	}
	if len(c.denyUserAgents) > 0 {
		lua := strings.ToLower(r.UserAgent())
		if lua != "" {
			for _, kw := range c.denyUserAgents {
				if strings.Contains(lua, kw) {
					return "ua:" + kw, true
				}
			}
		}
	}
	if checkHeaders && len(c.headerRules) > 0 && !isPreflight(r) {
		ensurePaths()
		hasDirty := strings.ContainsAny(rawPath, `;\`)
		lowerClean := strings.ToLower(cleanPath)
		lowerLoose := strings.ToLower(looseCleanPath)
		method := r.Method
		for i := range c.headerRules {
			hr := &c.headerRules[i]
			if !segmentPrefixMatch(cleanPath, hr.path) &&
				!segmentPrefixMatch(looseCleanPath, hr.path) &&
				!segmentPrefixMatch(lowerClean, hr.pathLower) &&
				!segmentPrefixMatch(lowerLoose, hr.pathLower) {
				continue
			}
			if hr.methods != nil && !hr.methods[method] {
				continue
			}
			if !hasDirty && hr.isExempt(cleanPath, looseCleanPath, method) {
				continue
			}
			for _, name := range hr.requiredHeaders {
				if strings.TrimSpace(requestHeader(r, name)) == "" {
					return "missing-header:" + name, false
				}
			}
		}
	}
	return "", false
}

// isExempt 仅当两种归一化路径同时精确命中豁免前缀时才放行，防止 /exempt/..;/secret 借豁免穿越。
func (hr *compiledHeaderRule) isExempt(cleanPath, looseCleanPath, method string) bool {
	if len(hr.exemptPaths) == 0 {
		return false
	}
	if hr.exemptMethods != nil && !hr.exemptMethods[method] {
		return false
	}
	for _, p := range hr.exemptPaths {
		if segmentPrefixMatch(cleanPath, p) && segmentPrefixMatch(looseCleanPath, p) {
			return true
		}
	}
	return false
}

// segmentPrefixMatch 按路径段边界匹配：/api 匹配 /api 与 /api/x，不匹配 /apix。
func segmentPrefixMatch(path, prefix string) bool {
	if prefix == "/" {
		return strings.HasPrefix(path, "/")
	}
	p := strings.TrimSuffix(prefix, "/")
	if path == p {
		return true
	}
	return strings.HasPrefix(path, p) && len(path) > len(p) && path[len(p)] == '/'
}

// rejectPreFilter 按请求快筛的 Action（留空跟随站点 DenyClose）拒绝请求；probe 为 true 时发布事件供入侵防护计数。
func (h *siteHandler) rejectPreFilter(w http.ResponseWriter, r *http.Request, reason string, probe bool) {
	client := clientAddr(r)
	h.block(w, blockPreFilter)
	host := safeEventText(r.Host)
	path := safeEventText(r.URL.Path)
	safeReason := safeEventText(reason)
	h.reqLog(r).Warnf("拒绝 %s 访问 %s（请求快筛：%s）", client.Addr(), host, safeReason)
	if probe {
		events.Publish(events.Event{
			Type:    events.WAFBlocked,
			Source:  h.site.Name,
			Level:   events.LevelWarn,
			Title:   "请求快筛拦截了请求",
			Message: r.Method + " " + host + path + " (" + safeReason + ")",
			Fields:  map[string]string{"ip": r.RemoteAddr, "host": host, "path": path, "reason": safeReason},
		})
	}
	// 与其他访问控制一致，路径探测规则按 403 计数，见 ServeHTTP
	if rec, ok := w.(*statusRecorder); ok {
		rec.denied = true
	}
	switch h.preFilter.action {
	case preFilterAction403:
		http.Error(w, "403 Forbidden", http.StatusForbidden)
	case preFilterAction404:
		http.Error(w, "404 Not Found", http.StatusNotFound)
	case preFilterActionClose:
		if rec, ok := w.(*statusRecorder); ok {
			rec.status = statusClosed
		}
		panic(http.ErrAbortHandler)
	default:
		h.deny(w)
	}
}

// safeEventText 把访客文本中的控制字符及 Unicode 行/段分隔符换成 Go 转义形式，并截断到 maxPreFilterTextLen。
func safeEventText(s string) string {
	var b strings.Builder
	n := 0
	for _, c := range s {
		if n >= maxPreFilterTextLen {
			b.WriteString("…")
			break
		}
		n++
		if unicode.IsControl(c) || c == '\u2028' || c == '\u2029' {
			q := strconv.QuoteRune(c)
			b.WriteString(q[1 : len(q)-1])
			continue
		}
		b.WriteRune(c)
	}
	return b.String()
}

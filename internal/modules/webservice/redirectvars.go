package webservice

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/hostname"
	"github.com/wangwanjie/gately/internal/stunaddr"
)

// 重定向目标支持的变量：
//
//	{host} {port} {hostAndPort}      访客请求的域名（IPv6 地址带方括号）、访问端口、域名加端口
//	{path} {PATH} {args} {Args}      请求路径（带/不带开头的 /）、查询串（带/不带开头的 ?）
//	{ClientIP} {RemoteIP} {time}     客户端 IP、当前时间
//	{domainPartN} {pathPartN}        域名第 N 段（以 . 分隔）、路径第 N 段（以 / 分隔），N 从 1 开始
//	{1}                              站点域名 *.example.com 中 * 匹配到的部分
//	{STUN_规则名_PORT/IP/ADDR}        STUN 穿透规则当前的公网端口、IP、IP:端口
//
// 未知的 {xxx} 原样保留。

// redirectRequest 是渲染变量时用到的请求信息。
type redirectRequest struct {
	r *http.Request
	// wildcard 为 {1} 的值
	wildcard string
}

// pathVars 中的变量会带上原路径，queryVars 会带上原查询串：
// 目标里写了哪一类，「保留路径」就不再追加哪一部分，另一部分仍照常追加。
var (
	pathVars  = []string{"{path}", "{PATH}", "{pathPart"}
	queryVars = []string{"{args}", "{Args}"}
)

func usesAny(tmpl string, vars []string) bool {
	for _, v := range vars {
		if strings.Contains(tmpl, v) {
			return true
		}
	}
	return false
}

// errBadHost 表示访客的 Host 为空或含有域名中不该出现的字符，不能代入跳转地址。
var errBadHost = errors.New("请求的域名不合法")

// safeHost 检查由 Host 派生的变量值只含域名、IP 与端口会用到的字符。
// HTTP/1 的 Host 允许 & = 等字符，HTTP/3 的 :authority 甚至可以带 / ? #，
// 原样代入会改变跳转地址的主机或查询参数。
func safeHost(v string) (string, bool, error) {
	for i := 0; i < len(v); i++ {
		c := v[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
			continue
		}
		switch c {
		case '.', '-', '_', ':', '[', ']':
			continue
		}
		return "", false, errBadHost
	}
	return v, true, nil
}

// expandVars 把 tmpl 中的 {name} 替换为 lookup 的结果；lookup 返回 ok=false 时保留原样，返回错误时中止。
func expandVars(tmpl string, lookup func(name string) (string, bool, error)) (string, error) {
	if !strings.Contains(tmpl, "{") {
		return tmpl, nil
	}
	var b strings.Builder
	s := tmpl
	for {
		start := strings.IndexByte(s, '{')
		if start < 0 {
			b.WriteString(s)
			break
		}
		end := strings.IndexByte(s[start:], '}')
		if end < 0 {
			b.WriteString(s)
			break
		}
		end += start
		// 取离 } 最近的 { 作为变量起点，例如 {{host}
		if inner := strings.LastIndexByte(s[start:end], '{'); inner > 0 {
			b.WriteString(s[:start+inner])
			s = s[start+inner:]
			continue
		}
		b.WriteString(s[:start])
		v, ok, err := lookup(s[start+1 : end])
		if err != nil {
			return "", err
		}
		if ok {
			b.WriteString(v)
		} else {
			b.WriteString(s[start : end+1])
		}
		s = s[end+1:]
	}
	return b.String(), nil
}

// partIndex 解析 domainPartN / pathPartN 末尾的序号（从 1 开始）。
func partIndex(name, prefix string) (int, bool) {
	rest, found := strings.CutPrefix(name, prefix)
	if !found {
		return 0, false
	}
	n, err := strconv.Atoi(rest)
	if err != nil || n < 1 || strconv.Itoa(n) != rest {
		return 0, false
	}
	return n, true
}

// nthPart 返回以 sep 分隔、去掉空段后的第 n 段，不存在时为空。
func nthPart(s, sep string, n int) string {
	var parts []string
	for _, p := range strings.Split(s, sep) {
		if p != "" {
			parts = append(parts, p)
		}
	}
	if n > len(parts) {
		return ""
	}
	return parts[n-1]
}

// requestPort 返回访问端口：优先取 Host 中的端口，没有时取连接的本地端口。
func requestPort(r *http.Request) string {
	if _, p, err := net.SplitHostPort(r.Host); err == nil && p != "" {
		return p
	}
	if a, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
		if _, p, err := net.SplitHostPort(a.String()); err == nil {
			return p
		}
	}
	if r.TLS != nil {
		return "443"
	}
	return "80"
}

// timeVar 返回 {time} 的值。格式为 2006-01-02 15:04:05，中间的空格写成 %20：
// 原样写入 Location 时地址中含空格，不是合法的 URL，部分客户端会拒绝跳转或截断。
// %20 在路径与查询串中都表示空格，接收方解码后得到原来的时间
func timeVar(t time.Time) string {
	return strings.ReplaceAll(t.Format("2006-01-02 15:04:05"), " ", "%20")
}

// lookup 返回请求变量的值。
func (q redirectRequest) lookup(name string) (string, bool, error) {
	r := q.r
	switch name {
	case "host", "hostAndPort", "1":
		// 不带 Host 的请求（HTTP/1.0、PRI * 等，多为扫描器）没有可代入的域名，按非法请求拒绝，
		// 不当作跳转目标暂不可用（那是配置或 STUN 状态问题，会记警告日志）
		if hostOnly(r.Host) == "" {
			return "", false, errBadHost
		}
	}
	if _, ok := partIndex(name, "domainPart"); ok && hostOnly(r.Host) == "" {
		return "", false, errBadHost
	}
	switch name {
	case "host":
		// hostOnly 去掉了 IPv6 字面地址的方括号，代入 URL 时需要补回，否则 https://{host}:8443 会变成无法使用的地址
		h := hostOnly(r.Host)
		if strings.Contains(h, ":") {
			h = "[" + h + "]"
		}
		return safeHost(h)
	case "port":
		return requestPort(r), true, nil
	case "hostAndPort":
		return safeHost(strings.ToLower(r.Host))
	case "path":
		return r.URL.EscapedPath(), true, nil
	case "PATH":
		return strings.TrimPrefix(r.URL.EscapedPath(), "/"), true, nil
	case "args":
		if r.URL.RawQuery == "" {
			return "", true, nil
		}
		return "?" + r.URL.RawQuery, true, nil
	case "Args":
		return r.URL.RawQuery, true, nil
	case "ClientIP", "RemoteIP":
		// 两者都取 PROXY 协议与可信代理处理后的客户端地址
		if a := clientAddr(r).Addr(); a.IsValid() {
			return a.String(), true, nil
		}
		return "", true, nil
	case "time":
		return timeVar(time.Now()), true, nil
	case "1":
		return safeHost(q.wildcard)
	}
	if n, ok := partIndex(name, "domainPart"); ok {
		return safeHost(nthPart(hostOnly(r.Host), ".", n))
	}
	if n, ok := partIndex(name, "pathPart"); ok {
		return nthPart(r.URL.EscapedPath(), "/", n), true, nil
	}
	if v, isVar, found := stunaddr.Resolve(name); isVar {
		if !found {
			// 规则不存在、未启用或还没有穿透成功
			rule, _, _ := stunaddr.ParseVar(name)
			return "", false, fmt.Errorf("STUN 规则“%s”暂无公网地址", rule)
		}
		return v, true, nil
	}
	return "", false, nil
}

// sampleVar 为保存时校验提供示例值：替换后的地址应能解析为完整 URL。
func sampleVar(name string) (string, bool, error) {
	switch name {
	case "host":
		return "example.com", true, nil
	case "port":
		return "443", true, nil
	case "hostAndPort":
		return "example.com:443", true, nil
	case "path":
		return "/a", true, nil
	case "PATH":
		return "a", true, nil
	case "args":
		return "?b=1", true, nil
	case "Args":
		return "b=1", true, nil
	case "ClientIP", "RemoteIP":
		return "192.0.2.1", true, nil
	case "time":
		return timeVar(time.Date(2006, 1, 2, 15, 4, 5, 0, time.UTC)), true, nil
	case "1":
		return "a", true, nil
	}
	if _, ok := partIndex(name, "domainPart"); ok {
		return "a", true, nil
	}
	if _, ok := partIndex(name, "pathPart"); ok {
		return "a", true, nil
	}
	if _, part, ok := stunaddr.ParseVar(name); ok {
		return stunaddr.Format(netip.MustParseAddrPort("192.0.2.1:40000"), part), true, nil
	}
	// 只支持一个通配符，{2} 及以后的序号没有对应的值
	if n, err := strconv.Atoi(name); err == nil && n > 1 {
		return "", false, fmt.Errorf("站点域名只支持一个通配符，不能使用 {%d}", n)
	}
	return "", false, nil
}

// wildcardPart 返回访客域名在站点域名规则中被 * 匹配到的部分：
// 命中 *.example.com 时为前面的子域名，首段内通配时为该段中 * 捕获的字符，
// 命中 * 或默认站点时为完整域名，精确匹配时为空。
func wildcardPart(domains []string, host string) string {
	best, bestLen := "", -1
	for _, d := range domains {
		if d == host {
			return ""
		}
		if capture, ok := hostname.CapturePattern(d, host); ok && d != "*" && len(d) > bestLen {
			best, bestLen = capture, len(d)
		}
	}
	if bestLen >= 0 {
		return best
	}
	return host
}

// redirectTarget 计算重定向站点的跳转地址。
func redirectTarget(s *Site, r *http.Request) (string, error) {
	q := redirectRequest{r: r, wildcard: wildcardPart(s.Domains, hostOnly(r.Host))}
	to, err := expandVars(s.RedirectTo, q.lookup)
	if err != nil {
		return "", err
	}
	// 变量展开为空时（如精确域名命中时的 {1}、越界的 {domainPartN}）主机可能变空，
	// 此时再拼上访客路径 //evil.com 会把访客带到别的站点，必须拒绝
	u, err := url.Parse(to)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("跳转地址缺少协议或主机：%s", to)
	}
	if !s.KeepPath {
		return to, nil
	}
	keepPath := !usesAny(s.RedirectTo, pathVars)
	keepQuery := !usesAny(s.RedirectTo, queryVars) && u.RawQuery == "" && !u.ForceQuery
	if keepPath && keepQuery && u.Fragment == "" {
		// 最常见的情形，与此前的拼接结果保持一致
		return strings.TrimRight(to, "/") + r.URL.RequestURI(), nil
	}
	if keepPath {
		p := strings.TrimRight(u.EscapedPath(), "/") + r.URL.EscapedPath()
		if dec, err := url.PathUnescape(p); err == nil {
			u.Path, u.RawPath = dec, p
		}
	}
	if keepQuery {
		u.RawQuery = r.URL.RawQuery
	}
	return u.String(), nil
}

// textEscaper 按 Content-Type 返回变量值的转义函数：HTML/XML 转义 < > & " '，
// JSON 转义为字符串字面量内可用的形式，其余原样。变量值可能来自访客请求（路径、查询串、域名），
// 不转义会让固定文本页面反射出脚本。
func textEscaper(contentType string) func(string) string {
	ct := strings.ToLower(contentType)
	switch {
	case strings.Contains(ct, "html"), strings.Contains(ct, "xml"), strings.Contains(ct, "svg"):
		return html.EscapeString
	case strings.Contains(ct, "json"):
		return func(v string) string {
			b, err := json.Marshal(v)
			if err != nil || len(b) < 2 {
				return ""
			}
			return string(b[1 : len(b)-1])
		}
	}
	return func(v string) string {
		return v
	}
}

// hasWildcardDomain 判断站点是否有带 * 的域名规则；没有域名的站点（默认站点）按完整域名捕获，视为有。
func hasWildcardDomain(domains []string) bool {
	if len(domains) == 0 {
		return true
	}
	for _, d := range domains {
		if strings.Contains(d, "*") {
			return true
		}
	}
	return false
}

// expandRequestVars 按本次请求展开文本中的变量。escape 为空时原样代入。
func expandRequestVars(s *Site, r *http.Request, tmpl string, escape func(string) string) (string, error) {
	if !strings.Contains(tmpl, "{") {
		return tmpl, nil
	}
	q := redirectRequest{r: r, wildcard: wildcardPart(s.Domains, hostOnly(r.Host))}
	keepOne := !hasWildcardDomain(s.Domains)
	return expandVars(tmpl, func(name string) (string, bool, error) {
		switch name {
		case "1":
			// 站点只有精确域名时没有可捕获的部分：{1} 原样保留，
			// 避免升级前已写在固定文本里的 {1}（如脚本正则 /\d{1}/）被替换成空串
			if keepOne {
				return "", false, nil
			}
		case "time":
			// 正文与请求头中直接显示空格；跳转地址里的 %20 写法只用于 URL
			v := time.Now().Format("2006-01-02 15:04:05")
			if escape != nil {
				v = escape(v)
			}
			return v, true, nil
		}
		v, ok, err := q.lookup(name)
		if ok && escape != nil {
			v = escape(v)
		}
		return v, ok, err
	})
}

// applyHeadersVars 与 applyHeaders 相同，值中的变量按本次请求展开。
// 变量无法确定时（如引用的 STUN 规则暂无地址、访客 Host 不合法）删除该头：避免把半成品值发给对方，
// 也避免访客自带的同名请求头原样透传到后端（例如伪造 X-Tenant）。
func applyHeadersVars(h http.Header, list []string, s *Site, r *http.Request) {
	for _, line := range list {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if v == "" {
			h.Del(k)
			continue
		}
		nv, err := expandRequestVars(s, r, v, nil)
		if err != nil {
			h.Del(k)
			continue
		}
		h.Set(k, nv)
	}
}

package logbuf

import (
	"net/netip"
	"strconv"
	"strings"
	"time"
)

// 常用的结构化字段名。写日志时附带这些字段，前端可以按字段精确过滤。
const (
	FieldIP = "ip"
	// FieldCountry 为客户端 IP 所属国家代码（ISO 3166-1 alpha-2；内网地址、未加载 GeoIP 库或未收录时留空）
	FieldCountry = "country"
	// FieldASN 为客户端 IP 所属自治系统编号（如 AS15169；内网地址、未加载 ASN 库或未收录时留空）
	FieldASN    = "asn"
	FieldHost   = "host"
	FieldSite   = "site"
	FieldStatus = "status"
	FieldMethod = "method"
	FieldPath   = "path"
	FieldRule   = "rule"
	FieldUser   = "user"
	// FieldDeny 为访问被拦截的原因（ban、ip、country、rateLimit、waf），只出现在被拦截请求的访问日志中
	FieldDeny = "deny"
	// FieldAdmin 为请求所带管理后台登录态的用户名，用于识别管理员经站点反代访问后台产生的访问日志
	FieldAdmin = "admin"
	// FieldListener 为写入日志的 Web 服务监听器 key。同一端口分 IPv4、IPv6 两个监听器、里面放同名站点时，
	// 只按来源名称或站点名称无法区分，需要按它过滤
	FieldListener = "listener"
	// FieldDur 为请求耗时（毫秒，整数），访问日志据此筛选慢请求
	FieldDur = "dur"
	// FieldUpstream 为本次请求实际使用的后端地址（主机与端口，不含账号与路径）
	FieldUpstream = "upstream"
	// FieldRID 为请求或执行的关联 ID：同一个 Web 请求的访问日志、WAF 命中与入侵防护记录使用同一个值，
	// 计划任务、证书签发的一次执行与它触发的通知使用同一个值
	FieldRID = "rid"
	// FieldObj 为写日志的对象的稳定 ID（配置里的 key），对象改名后仍能精确找到它的日志；旧日志没有该字段
	FieldObj = "obj"
	// FieldReqPrefix 为访问日志附加请求头的字段前缀，完整字段名为 req.<小写头名>；值由访客控制
	FieldReqPrefix = "req."
)

// DenyBan 是来源地址已被封禁时 FieldDeny 的取值。
const DenyBan = "ban"

// FieldCond 是按字段隐藏日志的条件：Value 为空表示字段存在（值非空）即命中，否则要求值完全相等。
type FieldCond struct {
	Key, Value string
}

// hit 判断日志是否命中条件。
func (c FieldCond) hit(e *Entry) bool {
	v := e.Fields[c.Key]
	if c.Value == "" {
		return v != ""
	}
	return v == c.Value
}

// Fields 是一条日志附带的结构化字段，例如访问日志的客户端 IP、域名与状态码。
type Fields map[string]string

// Filter 是日志过滤条件，零值表示不过滤。各条件之间为“且”的关系。
type Filter struct {
	// MinLevel 为最低级别，例如 warn 只保留警告与错误
	MinLevel string
	// Source 为来源标签，不区分大小写精确匹配
	Source string
	// Terms 为关键词（已转小写），消息、来源与字段值中必须全部包含；Excludes 为排除词，包含任意一个即不匹配
	Terms    []string
	Excludes []string
	// IP 为客户端地址条件，命中任意一项即匹配
	IP *IPMatcher
	// Host 为站点或域名（已转小写）的子串
	Host string
	// Site 为站点名称，不区分大小写完整匹配 site 字段；只匹配带该字段的日志（访问日志）
	Site string
	// Listener 为监听器 key，完整匹配 listener 字段；只匹配带该字段的日志
	Listener string
	// Status 为状态码区间，命中任意一个即匹配；只匹配带 status 字段的日志
	Status []StatusRange
	// Hide 为要隐藏的日志：命中其中任意一项即不匹配，例如被封禁来源的访问日志、管理员自己的请求
	Hide []FieldCond
	// HideIP 不为 nil 时，ip 字段使其返回 true 的日志不匹配，例如隐藏当前已被封禁来源的全部访问日志
	HideIP func(ip string) bool
	// From、To 为时间范围（含两端），零值表示不限
	From, To time.Time
	// MinDur 大于 0 时只保留 dur 字段（毫秒）不小于它的日志，用于筛选慢请求；没有该字段的日志不匹配
	MinDur int64
	// Rule 为规则 ID，完整匹配 rule 字段（WAF 命中、入侵防护规则）
	Rule string
	// RID 为关联 ID，完整匹配 rid 字段
	RID string
	// Need 为必须命中的字段条件（全部满足），例如 stage=issue 只看证书签发阶段的日志
	Need []FieldCond
	// Obj 为对象条件：带 obj 字段的日志按稳定 ID 精确匹配；没有该字段的旧日志按名称关联
	// （来源等于名称或以「:名称」结尾；ObjText 为 true 时消息里出现名称也算，用于没有按对象区分来源的模块）
	Obj *ObjectCond
	// After 大于 0 时只保留序号大于它的日志：日志页「从现在看」建立的查看边界，
	// 查询、加载更早的日志与导出共用同一个严格大于的语义
	After uint64
	// Translate 不为 nil 时，关键词与来源也和译文比较：接口按请求语言翻译日志后返回，
	// 用户输入的是界面上看到的译文，日志里保存的则是服务端语言的原文
	Translate func(string) string
	// TranslateMessage 不为 nil 时用它翻译日志内容（取代 Translate）：内存里的日志带有格式串，
	// 调用方可以据此直接查到译文模板，不必整句匹配
	TranslateMessage func(e *Entry) string
}

// Empty 判断是否没有任何过滤条件。
func (f *Filter) Empty() bool {
	return f == nil || (f.MinLevel == "" && f.Source == "" && len(f.Terms) == 0 && len(f.Excludes) == 0 &&
		f.IP == nil && f.Host == "" && f.Site == "" && f.Listener == "" && len(f.Status) == 0 && len(f.Hide) == 0 && f.HideIP == nil && f.From.IsZero() && f.To.IsZero() && f.After == 0 && f.MinDur == 0 && f.Rule == "" && f.RID == "" && f.Obj == nil && len(f.Need) == 0)
}

var levelOrder = map[string]int{LevelDebug: 0, LevelInfo: 1, LevelWarn: 2, LevelError: 3}

// ValidLevel 判断是否为已知的日志级别。
func ValidLevel(level string) bool {
	_, ok := levelOrder[level]
	return ok
}

// Match 判断一条日志是否满足全部条件。
func (f *Filter) Match(e *Entry) bool {
	if f.Empty() {
		return true
	}
	if f.After > 0 && e.Seq <= f.After {
		return false
	}
	if f.MinLevel != "" && levelOrder[e.Level] < levelOrder[f.MinLevel] {
		return false
	}
	if f.Source != "" && !strings.EqualFold(e.Source, f.Source) && (f.Translate == nil || !strings.EqualFold(f.Translate(e.Source), f.Source)) {
		return false
	}
	if !f.From.IsZero() && e.Time.Before(f.From) {
		return false
	}
	if !f.To.IsZero() && e.Time.After(f.To) {
		return false
	}
	for _, c := range f.Hide {
		if c.hit(e) {
			return false
		}
	}
	if f.HideIP != nil {
		if ip := e.Fields[FieldIP]; ip != "" && f.HideIP(ip) {
			return false
		}
	}
	if len(f.Status) > 0 && !f.matchStatus(e) {
		return false
	}
	if f.MinDur > 0 {
		d, err := strconv.ParseInt(e.Fields[FieldDur], 10, 64)
		if err != nil || d < f.MinDur {
			return false
		}
	}
	if f.Rule != "" && !strings.EqualFold(e.Fields[FieldRule], f.Rule) {
		return false
	}
	if f.RID != "" && e.Fields[FieldRID] != f.RID {
		return false
	}
	if f.Obj != nil && !f.Obj.match(e) {
		return false
	}
	for _, c := range f.Need {
		if !c.hit(e) {
			return false
		}
	}
	if f.Host != "" && !f.matchHost(e) {
		return false
	}
	if f.Site != "" && !strings.EqualFold(e.Fields[FieldSite], f.Site) {
		return false
	}
	if f.Listener != "" && e.Fields[FieldListener] != f.Listener {
		return false
	}
	if f.IP != nil && !f.IP.matchEntry(e) {
		return false
	}
	if len(f.Terms) > 0 || len(f.Excludes) > 0 {
		text := f.searchText(e)
		for _, t := range f.Terms {
			if !strings.Contains(text, t) {
				return false
			}
		}
		for _, t := range f.Excludes {
			if strings.Contains(text, t) {
				return false
			}
		}
	}
	return true
}

// searchText 返回关键词检索的文本：来源、消息与字段值（需要时附上来源与消息的译文），统一转小写。
func (f *Filter) searchText(e *Entry) string {
	var b strings.Builder
	b.Grow(len(e.Source) + len(e.Message) + 32)
	b.WriteString(e.Source)
	b.WriteByte('\n')
	b.WriteString(e.Message)
	if f.Translate != nil {
		// 译文与原文相同时（例如纯英文的访问日志）不重复拼接
		if tr := f.Translate(e.Source); tr != e.Source {
			b.WriteByte('\n')
			b.WriteString(tr)
		}
		tr := ""
		if f.TranslateMessage != nil {
			tr = f.TranslateMessage(e)
		} else {
			tr = f.Translate(e.Message)
		}
		if tr != e.Message {
			b.WriteByte('\n')
			b.WriteString(tr)
		}
	}
	for k, v := range e.Fields {
		if k == FieldListener {
			// 监听器 key 是内部随机串，界面上看不到，不参与关键词匹配，免得搜十六进制片段时误中
			continue
		}
		b.WriteByte('\n')
		b.WriteString(v)
	}
	return strings.ToLower(b.String())
}

func (f *Filter) matchStatus(e *Entry) bool {
	code, err := strconv.Atoi(e.Fields[FieldStatus])
	if err != nil {
		return false
	}
	for _, r := range f.Status {
		if code >= r.Min && code <= r.Max {
			return true
		}
	}
	return false
}

// matchHost 优先匹配 host 与 site 字段；日志没有这两个字段时退回到在消息中查找。
func (f *Filter) matchHost(e *Entry) bool {
	host, hasHost := e.Fields[FieldHost]
	site, hasSite := e.Fields[FieldSite]
	if !hasHost && !hasSite {
		return strings.Contains(strings.ToLower(e.Message), f.Host)
	}
	return (hasHost && strings.Contains(strings.ToLower(host), f.Host)) || (hasSite && strings.Contains(strings.ToLower(site), f.Host))
}

// StatusRange 是闭区间 [Min, Max] 的状态码范围。
type StatusRange struct {
	Min, Max int
}

// ParseStatus 解析状态码条件，多项以逗号或空格分隔，每项可以是 404、4xx 或 500-599。
func ParseStatus(s string) ([]StatusRange, bool) {
	var out []StatusRange
	for _, item := range splitList(s) {
		item = strings.ToLower(item)
		var r StatusRange
		switch {
		case len(item) == 3 && item[1:] == "xx" && item[0] >= '1' && item[0] <= '5':
			r.Min = int(item[0]-'0') * 100
			r.Max = r.Min + 99
		case strings.Contains(item, "-"):
			lo, hi, _ := strings.Cut(item, "-")
			a, err1 := strconv.Atoi(lo)
			b, err2 := strconv.Atoi(hi)
			if err1 != nil || err2 != nil || a > b {
				return nil, false
			}
			r = StatusRange{a, b}
		default:
			n, err := strconv.Atoi(item)
			if err != nil {
				return nil, false
			}
			r = StatusRange{n, n}
		}
		if r.Min < 100 || r.Max > 599 {
			return nil, false
		}
		out = append(out, r)
	}
	return out, true
}

// IPMatcher 匹配客户端地址：可以是完整地址、CIDR 网段，或尚未输完整的地址片段（按子串匹配）。
// 前缀 ! 或 - 的项为排除项：日志的地址命中任意排除项即不匹配。
type IPMatcher struct {
	include ipSet
	exclude ipSet
}

// ipSet 是一组地址条件，命中任意一项即算命中。
type ipSet struct {
	prefixes []netip.Prefix
	texts    []string
}

func (s *ipSet) empty() bool {
	return len(s.prefixes) == 0 && len(s.texts) == 0
}

// add 加入一项：完整地址按单个地址的网段处理，无法解析的按地址片段处理。
func (s *ipSet) add(item string) {
	if p, err := netip.ParsePrefix(item); err == nil {
		s.prefixes = append(s.prefixes, unmapPrefix(p).Masked())
	} else if a, err := netip.ParseAddr(item); err == nil {
		a = a.Unmap()
		s.prefixes = append(s.prefixes, netip.PrefixFrom(a, a.BitLen()))
	} else {
		s.texts = append(s.texts, strings.ToLower(item))
	}
}

// ParseIP 解析地址条件，多项以逗号或空格分隔，前缀 ! 或 - 表示排除，例如 "!1.2.3.4, -10.0.0.0/8"。
// 没有任何有效项时返回 nil。
func ParseIP(s string) *IPMatcher {
	m := &IPMatcher{}
	for _, item := range splitList(s) {
		// 地址本身不会以 ! 或 - 开头；单独一个 ! 或 - 不构成条件
		if rest, neg := strings.CutPrefix(item, "!"); neg || strings.HasPrefix(item, "-") {
			if !neg {
				rest = item[1:]
			}
			if rest != "" {
				m.exclude.add(rest)
			}
			continue
		}
		m.include.add(item)
	}
	if m.include.empty() && m.exclude.empty() {
		return nil
	}
	return m
}

// unmapPrefix 把 ::ffff:1.2.3.0/120 这类 IPv4 映射网段转换成等价的 IPv4 网段（1.2.3.0/24）。
// 日志中的地址比较前都会 Unmap，网段不转换就永远匹配不上；位数不足 96 的网段超出了映射范围，保持原样。
func unmapPrefix(p netip.Prefix) netip.Prefix {
	if !p.Addr().Is4In6() || p.Bits() < 96 {
		return p
	}
	return netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96)
}

// matchEntry 优先使用 ip 字段；日志没有该字段时，从消息中提取所有像地址的片段逐个比较。
// 只有排除项时，不含任何地址的日志照常显示；有包含项时须至少命中一项。
func (m *IPMatcher) matchEntry(e *Entry) bool {
	var addrs []string
	if ip, ok := e.Fields[FieldIP]; ok {
		addrs = []string{ip}
	} else {
		addrs = addrTokens(e.Message)
	}
	if !m.exclude.empty() {
		for _, s := range addrs {
			if m.exclude.match(s) {
				return false
			}
		}
	}
	if m.include.empty() {
		return true
	}
	for _, s := range addrs {
		if m.include.match(s) {
			return true
		}
	}
	return false
}

// match 判断单个地址字符串是否满足条件：不命中任何排除项，且没有包含项或命中其中一项。
func (m *IPMatcher) match(s string) bool {
	if m.exclude.match(s) {
		return false
	}
	return m.include.empty() || m.include.match(s)
}

// match 判断一个地址字符串（可带端口）是否命中。
func (m *ipSet) match(s string) bool {
	a, ok := parseAddr(s)
	if ok {
		for _, p := range m.prefixes {
			if p.Contains(a) {
				return true
			}
		}
		s = a.String()
	}
	s = strings.ToLower(s)
	for _, t := range m.texts {
		if strings.Contains(s, t) {
			return true
		}
	}
	return false
}

// parseAddr 解析地址，兼容 1.2.3.4:80、[::1]:80 这类带端口的写法。
func parseAddr(s string) (netip.Addr, bool) {
	if a, err := netip.ParseAddr(s); err == nil {
		return a.Unmap(), true
	}
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap(), true
	}
	return netip.Addr{}, false
}

// addrTokens 从消息中切出可能是地址的片段：由十六进制字符、点、冒号、方括号组成且至少含一个点或冒号。
func addrTokens(msg string) []string {
	var out []string
	start := -1
	flush := func(end int) {
		if start >= 0 {
			// 去掉句末的点、冒号；保留方括号，[v6]:端口 交给 parseAddr 解析
			tok := strings.Trim(msg[start:end], ".:")
			if strings.HasPrefix(tok, "[") && strings.HasSuffix(tok, "]") {
				tok = tok[1 : len(tok)-1]
			}
			if strings.ContainsAny(tok, ".:") {
				out = append(out, tok)
			}
			start = -1
		}
	}
	for i := 0; i < len(msg); i++ {
		c := msg[i]
		isAddr := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') || c == '.' || c == ':' || c == '[' || c == ']'
		if isAddr {
			if start < 0 {
				start = i
			}
			continue
		}
		flush(i)
	}
	flush(len(msg))
	return out
}

// ParseKeywords 把关键词拆成包含词与排除词：以空格分隔，双引号包住的短语视为一个词，前缀 - 表示排除。
func ParseKeywords(s string) (terms, excludes []string) {
	var cur strings.Builder
	quoted, neg, has := false, false, false
	emit := func() {
		if has && cur.Len() > 0 {
			w := strings.ToLower(cur.String())
			if neg {
				excludes = append(excludes, w)
			} else {
				terms = append(terms, w)
			}
		}
		cur.Reset()
		quoted, neg, has = false, false, false
	}
	for _, r := range s {
		switch {
		case r == '"':
			if quoted {
				emit()
			} else {
				quoted, has = true, true
			}
		case !quoted && (r == ' ' || r == '\t' || r == '　'):
			emit()
		case r == '-' && !quoted && !has:
			// 词首的 - 表示排除；单独一个 - 不构成词
			neg, has = true, true
		default:
			cur.WriteRune(r)
			has = true
		}
	}
	emit()
	return terms, excludes
}

// splitList 按逗号、中文逗号与空白拆分并去掉空项。
func splitList(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == '，' || r == ' ' || r == '\t' || r == ';'
	})
}

// ObjectCond 是按对象查看日志的条件，见 Filter.Obj。
type ObjectCond struct {
	// Key 为对象的稳定 ID，为空时只按名称关联
	Key string
	// Name 为对象名称（按名称关联旧日志）
	Name string
	// Text 为 true 时消息里出现名称也算关联（来源不区分对象的模块）
	Text bool
}

// match 判断日志是否属于该对象：有 obj 字段时只看 ID；没有时按名称关联。
func (c *ObjectCond) match(e *Entry) bool {
	if id := e.Fields[FieldObj]; id != "" && c.Key != "" {
		return id == c.Key
	}
	if c.Name == "" {
		return false
	}
	src := e.Source
	if strings.EqualFold(src, c.Name) || strings.HasSuffix(strings.ToLower(src), ":"+strings.ToLower(c.Name)) {
		return true
	}
	return c.Text && strings.Contains(e.Message, c.Name)
}

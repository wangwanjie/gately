package webservice

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/proxyx"
)

// 负载均衡策略
const (
	LBRoundRobin = ""
	LBRandom     = "random"
	LBIPHash     = "ip_hash"
	LBLeastConn  = "least_conn"
)

// HealthCheck 是后端健康检查设置。未启用时仍会做被动检查（连续连接失败后暂时摘除）。
type HealthCheck struct {
	Enable bool `json:"enable"`
	// Mode 为 http（请求 Path，状态码 < 400 视为健康）或 tcp（只测试连接）
	Mode string `json:"mode"`
	Path string `json:"path"`
	// Interval / Timeout 单位为秒
	Interval int `json:"interval"`
	Timeout  int `json:"timeout"`
	// Fails 连续失败多少次判为不健康，Passes 连续成功多少次恢复
	Fails  int `json:"fails"`
	Passes int `json:"passes"`
}

// BackendTimeouts 是反向代理连接后端的超时设置，单位为秒，0 表示使用默认值。
type BackendTimeouts struct {
	// Connect 为与后端建立 TCP 连接的超时，默认 10 秒
	Connect int `json:"connect"`
	// TLSHandshake 为与 HTTPS 后端完成 TLS 握手的超时，默认 10 秒
	TLSHandshake int `json:"tlsHandshake"`
	// ResponseHeader 为请求（含请求体）发完后等待后端返回响应头的超时，默认不限；
	// 只限制响应头到达前的等待，不影响之后的响应体传输与 WebSocket、SSE 等长连接
	ResponseHeader int `json:"responseHeader"`
}

// 后端超时的默认值与上限
const (
	defaultConnectTimeout      = 10 * time.Second
	defaultTLSHandshakeTimeout = 10 * time.Second
	maxConnectTimeout          = 300
	maxTLSHandshakeTimeout     = 300
	maxResponseHeaderTimeout   = 86400
)

// validate 校验超时范围。0 为默认值，不做改写，以便日后调整默认值时旧配置自动跟随。
func (t BackendTimeouts) validate() error {
	if t.Connect < 0 || t.Connect > maxConnectTimeout {
		return fmt.Errorf("后端连接超时需在 1 到 %d 秒之间（0 为默认 10 秒）", maxConnectTimeout)
	}
	if t.TLSHandshake < 0 || t.TLSHandshake > maxTLSHandshakeTimeout {
		return fmt.Errorf("后端 TLS 握手超时需在 1 到 %d 秒之间（0 为默认 10 秒）", maxTLSHandshakeTimeout)
	}
	if t.ResponseHeader < 0 || t.ResponseHeader > maxResponseHeaderTimeout {
		return fmt.Errorf("等待后端响应头超时需在 1 到 %d 秒之间（0 为不限）", maxResponseHeaderTimeout)
	}
	return nil
}

// connect 返回生效的建连超时。
func (t BackendTimeouts) connect() time.Duration {
	if t.Connect > 0 {
		return time.Duration(t.Connect) * time.Second
	}
	return defaultConnectTimeout
}

// tlsHandshake 返回生效的 TLS 握手超时。
func (t BackendTimeouts) tlsHandshake() time.Duration {
	if t.TLSHandshake > 0 {
		return time.Duration(t.TLSHandshake) * time.Second
	}
	return defaultTLSHandshakeTimeout
}

// responseHeader 返回生效的等待响应头超时，0 表示不限。
func (t BackendTimeouts) responseHeader() time.Duration {
	return time.Duration(t.ResponseHeader) * time.Second
}

// RateLimit 按客户端维度或按路径规则限流。
type RateLimit struct {
	Enable bool `json:"enable"`
	// Rate 为站点默认每秒允许的请求数，Burst 为突发容量；配置了 Rules 时允许留空（0）只按路径规则限流
	Rate  float64 `json:"rate"`
	Burst int     `json:"burst"`
	// MaxConns 为站点默认单个 IP 的并发请求上限，0 表示不限
	MaxConns int `json:"maxConns"`
	// Rules 为按路径的细粒度限流规则；所有命中的规则会叠加校验，任一不通过即返回 429。
	// 校验按维度范围从小到大（ip、header、cookie → subnet → global）进行，与书写顺序无关
	Rules []RateLimitRule `json:"rules,omitempty"`
	// SiteOff 停用站点默认限流，RulesOff 停用按路径规则；停用的部分保留设置但不生效，只在 Enable 时有意义
	SiteOff  bool `json:"siteOff,omitempty"`
	RulesOff bool `json:"rulesOff,omitempty"`
}

// siteActive 判断站点默认限流是否生效。
func (rl *RateLimit) siteActive() bool {
	return rl.Enable && !rl.SiteOff && (rl.Rate > 0 || rl.MaxConns > 0)
}

// rulesActive 判断按路径规则是否生效。
func (rl *RateLimit) rulesActive() bool {
	return rl.Enable && !rl.RulesOff && len(rl.Rules) > 0
}

// RateLimitRule 是一条按路径与维度生效的限流规则。
type RateLimitRule struct {
	// Path 为匹配的路径：不含 * 时按路径段边界做前缀匹配（/api 匹配 /api 与 /api/x，不匹配 /apix）；
	// 含 * 时整条路径按通配匹配，* 匹配任意字符（包括 /），如 /api/admin/auth/login-entry/*
	Path string `json:"path"`
	// Methods 为限定的 HTTP 方法（大写，如 POST）；为空时匹配全部方法
	Methods []string `json:"methods,omitempty"`
	// KeyBy 为限流维度：""/"ip"（默认 IPv4 /32、IPv6 /64）、"subnet"（IPv4 /24、IPv6 /48）、
	// "global"（整条规则共享单桶）、"header:<名称>" 或 "cookie:<名称>"
	KeyBy string `json:"keyBy,omitempty"`
	// Rate 为每秒允许的请求数，Burst 为突发容量，MaxConns 为单桶并发请求上限（0 表示不限）
	Rate     float64 `json:"rate"`
	Burst    int     `json:"burst"`
	MaxConns int     `json:"maxConns"`
}

// 限流规则的上限
const maxRateLimitRules = 200

// validateRateLimitPath 校验限流规则使用的路径。
func validateRateLimitPath(p string) error {
	if !strings.HasPrefix(p, "/") || strings.ContainsAny(p, " \t?#") {
		return fmt.Errorf("限流路径 %q 需以 / 开头且不含空格、? 或 #", p)
	}
	if strings.Contains(p, "%") {
		return fmt.Errorf("限流路径 %q 不能含 %%，请直接填写解码后的路径", p)
	}
	if strings.Contains(p, "//") || strings.Contains(p+"/", "/./") || strings.Contains(p+"/", "/../") {
		return fmt.Errorf("限流路径 %q 不能含 .、.. 路径段或连续的 /", p)
	}
	return nil
}

// parseRateLimitKeyBy 解析并规范化限流维度配置，返回维度类型（ip/subnet/global/header/cookie）、
// header/cookie 名称以及规范化后的字符串。
func parseRateLimitKeyBy(raw string) (kind, name, normalized string, err error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "ip", "", "", nil
	}
	lower := strings.ToLower(s)
	switch {
	case lower == "ip":
		return "ip", "", "ip", nil
	case lower == "subnet":
		return "subnet", "", "subnet", nil
	case lower == "global":
		return "global", "", "global", nil
	case strings.HasPrefix(lower, "header:"):
		name = strings.TrimSpace(s[len("header:"):])
		if !validKeyFieldName(name) {
			return "", "", "", fmt.Errorf("限流维度 %q 中的请求头名称无效", s)
		}
		return "header", name, "header:" + name, nil
	case strings.HasPrefix(lower, "cookie:"):
		name = strings.TrimSpace(s[len("cookie:"):])
		if !validKeyFieldName(name) {
			return "", "", "", fmt.Errorf("限流维度 %q 中的 Cookie 名称无效", s)
		}
		return "cookie", name, "cookie:" + name, nil
	default:
		return "", "", "", fmt.Errorf("未知的限流维度 %q（支持 ip、subnet、global、header:名称、cookie:名称）", s)
	}
}

// validKeyFieldName 判断请求头或 Cookie 名称是否非空且仅含可见 ASCII token 字符。
func validKeyFieldName(name string) bool {
	if name == "" || len(name) > 128 {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c <= 0x20 || c >= 0x7f || strings.ContainsRune("()<>@,;:\\\"/[]?={}", rune(c)) {
			return false
		}
	}
	return true
}

// validateRateLimitRules 校验并规范化按路径的限流规则。
func (rl *RateLimit) validateRateLimitRules() error {
	if len(rl.Rules) > maxRateLimitRules {
		return fmt.Errorf("限流规则不能超过 %d 条", maxRateLimitRules)
	}
	for i := range rl.Rules {
		r := &rl.Rules[i]
		r.Path = strings.TrimSpace(r.Path)
		if err := validateRateLimitPath(r.Path); err != nil {
			return err
		}
		_, _, normKey, err := parseRateLimitKeyBy(r.KeyBy)
		if err != nil {
			return err
		}
		r.KeyBy = normKey
		if len(r.Methods) > 0 {
			seen := make(map[string]bool, len(r.Methods))
			methods := make([]string, 0, len(r.Methods))
			for _, m := range r.Methods {
				u := strings.ToUpper(strings.TrimSpace(m))
				if u == "" || !isASCIIAlpha(u) {
					return fmt.Errorf("路径 %s 的限流方法 %q 无效", r.Path, m)
				}
				if !seen[u] {
					seen[u] = true
					methods = append(methods, u)
				}
			}
			r.Methods = methods
		}
		if r.Rate < 0 || r.MaxConns < 0 || r.Burst < 0 {
			return errors.New("限流参数不能为负数")
		}
		if r.Rate <= 0 && r.MaxConns <= 0 {
			return fmt.Errorf("路径 %s 的限流规则需要设置每秒请求数或并发上限", r.Path)
		}
	}
	return nil
}

// isASCIIAlpha 判断字符串是否全由英文字母组成。
func isASCIIAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')) {
			return false
		}
	}
	return true
}

// CacheConfig 是反向代理的响应缓存（内存）。
type CacheConfig struct {
	Enable bool `json:"enable"`
	// TTL 为上游未给出缓存指令时 200 响应的缓存秒数，0 表示只遵循上游的 Cache-Control
	TTL int `json:"ttl"`
	// MaxMB 为缓存总容量，默认 64
	MaxMB int `json:"maxMb"`
	// Rules 为按路径的缓存规则，更具体（去掉 * 后字符更多）的规则优先，未命中任何规则的路径使用上面的站点默认设置
	Rules []CacheRule `json:"rules"`
}

// CacheRule 是某个路径的缓存规则。
type CacheRule struct {
	// Path 为匹配的路径：不含 * 时按路径段边界做前缀匹配（/api 匹配 /api 与 /api/x，不匹配 /apix）；
	// 含 * 时整条路径按通配匹配，* 匹配任意字符（包括 /），如 /api/products/* 与 /static/*.js
	Path string `json:"path"`
	// NoCache 为 true 时该路径不读也不写缓存
	NoCache bool `json:"noCache"`
	// TTL 为后端未给出缓存指令时的缓存秒数，0 表示沿用站点默认
	TTL int `json:"ttl"`
	// Override 为 true 时忽略后端 Cache-Control 中的 no-store、no-cache 与 max-age，固定按缓存时间缓存 200 响应，
	// 只用于与访客身份无关的内容（例如静态资源）；后端声明 private、带 Set-Cookie 或 Vary: * 的响应，
	// 以及带 Cookie、Authorization、X-Api-Key 等凭据的请求仍然不缓存
	Override bool `json:"override"`
}

// 缓存规则的上限
const (
	maxCacheTTL   = 86400 * 30
	maxCacheRules = 200
)

// validateCachePath 校验缓存规则或清空缓存时使用的路径。
func validateCachePath(p string) error {
	if !strings.HasPrefix(p, "/") || strings.ContainsAny(p, " \t?#") {
		return fmt.Errorf("缓存路径 %q 需以 / 开头且不含空格、? 或 #", p)
	}
	// 含 ;、%2F 等编码字符的请求不走缓存，规则按解码后的路径匹配，写成编码形式永远匹配不到，直接提示
	if strings.Contains(p, "%") {
		return fmt.Errorf("缓存路径 %q 不能含 %%，请直接填写解码后的路径", p)
	}
	// 请求路径会先规范化再匹配，含 . / .. 段或连续斜杠的写法永远匹配不到，直接提示
	if strings.Contains(p, "//") || strings.Contains(p+"/", "/./") || strings.Contains(p+"/", "/../") {
		return fmt.Errorf("缓存路径 %q 不能含 .、.. 路径段或连续的 /", p)
	}
	return nil
}

// validateCacheRules 校验并规范化缓存规则。
func (c *CacheConfig) validateCacheRules() error {
	if len(c.Rules) > maxCacheRules {
		return fmt.Errorf("缓存规则不能超过 %d 条", maxCacheRules)
	}
	seen := map[string]bool{}
	for i := range c.Rules {
		r := &c.Rules[i]
		r.Path = strings.TrimSpace(r.Path)
		if err := validateCachePath(r.Path); err != nil {
			return err
		}
		if seen[r.Path] {
			return fmt.Errorf("缓存路径 %s 重复", r.Path)
		}
		seen[r.Path] = true
		if r.NoCache {
			// 不缓存的路径没有缓存时间，清掉无用字段，避免界面与配置文件出现误导性的值
			r.TTL, r.Override = 0, false
			continue
		}
		if r.TTL < 0 || r.TTL > maxCacheTTL {
			return fmt.Errorf("路径 %s 的缓存时间需在 0 到 30 天之间", r.Path)
		}
		if r.Override && r.TTL == 0 && c.TTL == 0 {
			return fmt.Errorf("路径 %s 忽略后端缓存指令时需要设置缓存时间", r.Path)
		}
	}
	return nil
}

// Rewrite 是路径重写或重定向规则，按顺序匹配，命中第一条即停止。
type Rewrite struct {
	// Pattern 为匹配请求路径的正则表达式
	Pattern string `json:"pattern"`
	// To 为替换结果，可使用 $1 引用分组；Redirect 时为跳转目标，可用 {host} 代表访客请求的域名
	To       string `json:"to"`
	Redirect bool   `json:"redirect"`
	// Code 为重定向状态码，默认 302
	Code int `json:"code"`
}

// upstreamSpec 是解析后的后端地址：URL 后可跟 weight=N 与 backup。
type upstreamSpec struct {
	URL    *url.URL
	Weight int
	Backup bool
}

// parseUpstream 解析形如 "http://10.0.0.1:8080 weight=3 backup" 的后端。
func parseUpstream(s string) (upstreamSpec, error) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return upstreamSpec{}, errors.New("后端地址为空")
	}
	u, err := url.Parse(fields[0])
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return upstreamSpec{}, fmt.Errorf("后端地址 %q 需为 http(s)://主机:端口", fields[0])
	}
	spec := upstreamSpec{URL: u, Weight: 1}
	for _, f := range fields[1:] {
		switch {
		case f == "backup":
			spec.Backup = true
		case strings.HasPrefix(f, "weight="):
			w, err := strconv.Atoi(strings.TrimPrefix(f, "weight="))
			if err != nil || w < 1 || w > 100 {
				return upstreamSpec{}, fmt.Errorf("权重 %q 需为 1-100 的整数", f)
			}
			spec.Weight = w
		default:
			return upstreamSpec{}, fmt.Errorf("无法识别的后端参数 %q（支持 weight=N、backup）", f)
		}
	}
	return spec, nil
}

// fillProxyDefaults 为健康检查、限流与缓存中留空（零值）的参数补默认值，不做校验、不会失败。
// 保存时由 validateProxyExtras 开头调用；从配置文件加载时也调用，手工编辑或外部生成的配置缺这些字段时
// 不会以零值运行（健康检查间隔 0 忙循环、限流突发 0 全部 429、缓存容量 0 不缓存）。
func (s *Site) fillProxyDefaults() {
	h := &s.Health
	if h.Enable {
		if h.Mode == "" {
			h.Mode = "http"
		}
		if h.Mode == "http" && h.Path == "" {
			h.Path = "/"
		}
		if h.Interval == 0 {
			h.Interval = 10
		}
		if h.Timeout == 0 {
			h.Timeout = 3
		}
		if h.Fails == 0 {
			h.Fails = 3
		}
		if h.Passes == 0 {
			h.Passes = 2
		}
	}
	rl := &s.RateLimit
	if rl.Enable {
		if rl.Rate > 0 && rl.Burst == 0 {
			rl.Burst = int(rl.Rate) + 1
		}
		for i := range rl.Rules {
			r := &rl.Rules[i]
			if r.Rate > 0 && r.Burst == 0 {
				r.Burst = int(r.Rate) + 1
			}
		}
	}
	if s.Cache.Enable && s.Cache.MaxMB == 0 {
		s.Cache.MaxMB = 64
	}
}

// validateProxyExtras 校验并规范化负载均衡、健康检查、限流、缓存与重写设置。
func (s *Site) validateProxyExtras() error {
	// 补默认值是幂等的，validate 已调用过时重复执行无影响；单独调用本函数时也保持原有行为
	s.fillProxyDefaults()
	switch s.LBPolicy {
	case LBRoundRobin, LBRandom, LBIPHash, LBLeastConn:
	default:
		return fmt.Errorf("未知的负载均衡策略 %q", s.LBPolicy)
	}
	if err := s.Timeouts.validate(); err != nil {
		return err
	}
	// 后端代理：direct 与留空等价，统一存为空
	s.UpstreamProxy = proxyx.Normalize(s.UpstreamProxy)
	if s.UpstreamProxy == proxyx.Direct {
		s.UpstreamProxy = ""
	}
	if err := proxyx.Validate(s.UpstreamProxy); err != nil {
		return err
	}
	h := &s.Health
	if h.Enable {
		switch h.Mode {
		case "http", "tcp":
		default:
			return fmt.Errorf("未知的健康检查方式 %q", h.Mode)
		}
		if h.Mode == "http" && !strings.HasPrefix(h.Path, "/") {
			return errors.New("健康检查路径需以 / 开头")
		}
		if h.Interval < 1 || h.Interval > 3600 || h.Timeout < 1 || h.Timeout > 60 || h.Fails < 1 || h.Fails > 20 || h.Passes < 1 || h.Passes > 20 {
			return errors.New("健康检查参数超出范围（间隔 1-3600 秒、超时 1-60 秒、次数 1-20）")
		}
	}
	rl := &s.RateLimit
	if rl.Enable {
		if rl.Rate < 0 || rl.MaxConns < 0 || rl.Burst < 0 {
			return errors.New("限流参数不能为负数")
		}
		if !rl.siteActive() && !rl.rulesActive() {
			return errors.New("限流需要设置每秒请求数、并发上限或路径规则")
		}
		// 停用的规则不生效，也不因其中未填完的内容阻止保存；重新启用时再校验
		if rl.rulesActive() {
			if err := rl.validateRateLimitRules(); err != nil {
				return err
			}
		}
	}
	c := &s.Cache
	if c.Enable {
		if c.TTL < 0 || c.TTL > maxCacheTTL {
			return errors.New("缓存时间需在 0 到 30 天之间")
		}
		if c.MaxMB < 1 || c.MaxMB > 4096 {
			return errors.New("缓存容量需在 1 到 4096 MB 之间")
		}
		if err := c.validateCacheRules(); err != nil {
			return err
		}
	}
	for i := range s.Rewrites {
		r := &s.Rewrites[i]
		r.Pattern = strings.TrimSpace(r.Pattern)
		if _, err := regexp.Compile(r.Pattern); err != nil || r.Pattern == "" {
			return fmt.Errorf("重写规则 %q 不是有效的正则表达式", r.Pattern)
		}
		if r.To == "" {
			return fmt.Errorf("重写规则 %q 缺少目标", r.Pattern)
		}
		if r.Redirect {
			switch r.Code {
			case 0:
				r.Code = 302
			case 301, 302, 307, 308:
			default:
				return errors.New("重定向状态码只能是 301/302/307/308")
			}
		} else if !strings.HasPrefix(r.To, "/") {
			return fmt.Errorf("重写目标 %q 需以 / 开头", r.To)
		}
	}
	return nil
}

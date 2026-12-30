package webservice

import (
	"fmt"
	"net/http"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// ---- 限流 ----

// bucket 是单个客户端的令牌桶与并发计数。
type bucket struct {
	tokens float64
	last   time.Time
	conns  int
}

// 限流桶与键的上限
const (
	maxLimiterBuckets  = 50000
	maxRateLimitKeyLen = 128
	// evictSamples 为桶数达到上限时每次抽查的桶数
	evictSamples    = 8
	globalBucketKey = "g:"
)

// limiter 按给定键限制请求速率与并发数。
type limiter struct {
	mu         sync.Mutex
	rate       float64
	burst      float64
	maxConns   int
	maxBuckets int
	buckets    map[string]*bucket
	// lastSweep 为最近一次清理过期桶的时间
	lastSweep time.Time
	now       func() time.Time
}

func newLimiter(c RateLimit) *limiter {
	return &limiter{
		rate:       c.Rate,
		burst:      float64(c.Burst),
		maxConns:   c.MaxConns,
		maxBuckets: maxLimiterBuckets,
		buckets:    map[string]*bucket{},
		now:        time.Now,
	}
}

// tokensAt 返回桶到 now 为止补充后的令牌数，不超过突发容量。
func (l *limiter) tokensAt(b *bucket, now time.Time) float64 {
	return min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
}

// sweepLocked 清理没有进行中请求且令牌已补满的桶：这样的桶与新建的桶状态相同，删除不会放宽限制。
func (l *limiter) sweepLocked(now time.Time) {
	l.lastSweep = now
	for k, b := range l.buckets {
		if b.conns == 0 && (l.rate <= 0 || l.tokensAt(b, now) >= l.burst) {
			delete(l.buckets, k)
		}
	}
}

// evictLocked 在桶数达到上限时腾出一个位置：抽查几个桶，淘汰没有进行中请求且剩余令牌最多的一个。
// 新来源始终使用自己的桶，海量来源（如一个 IPv6 /48 内的大量 /64）占满表时不会连累其他访客；
// 抽到的桶都有进行中的请求时不淘汰，此时桶数受实际并发请求数约束。
func (l *limiter) evictLocked(now time.Time) {
	var victim string
	best, seen := -1.0, 0
	for k, b := range l.buckets {
		if b.conns == 0 {
			if left := l.tokensAt(b, now); left > best {
				victim, best = k, left
			}
		}
		seen++
		if seen >= evictSamples {
			break
		}
	}
	if best >= 0 {
		delete(l.buckets, victim)
	}
}

// acquire 申请处理一个请求。成功时返回 release，调用方必须在请求结束后调用；
// 失败时返回建议的重试等待时间。
func (l *limiter) acquire(key string) (release func(), retry time.Duration, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	// 来源很多时清理过期桶，但最多每秒一次：分布式扫描或攻击时表里有上万个近期来源，
	// 每个请求都遍历整张表会在限流器的全局锁内花掉几百微秒
	if len(l.buckets) > 10000 && now.Sub(l.lastSweep) >= time.Second {
		l.sweepLocked(now)
	}
	b := l.buckets[key]
	if b == nil {
		if len(l.buckets) >= l.maxBuckets {
			l.evictLocked(now)
		}
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	if l.rate > 0 {
		b.tokens = l.tokensAt(b, now)
		b.last = now
		if b.tokens < 1 {
			return nil, time.Duration((1 - b.tokens) / l.rate * float64(time.Second)), false
		}
	}
	if l.maxConns > 0 && b.conns >= l.maxConns {
		return nil, time.Second, false
	}
	if l.rate > 0 {
		b.tokens--
	}
	b.conns++
	return func() {
		l.mu.Lock()
		b.conns--
		l.mu.Unlock()
	}, 0, true
}

// rateLimitRule 是编译后的按路径限流规则。
type rateLimitRule struct {
	// path 为小写的规则路径
	path    string
	methods map[string]bool
	keyKind string
	keyName string
	lim     *limiter
}

// key 计算当前请求在规则下对应的限流键。
// 当维度为 header 或 cookie 且请求未携带或取值超过 128 字节时，回退按客户端 IP 入桶，防止伪造空值或超长串绕过。
func (rule *rateLimitRule) key(r *http.Request, addr netip.Addr) string {
	switch rule.keyKind {
	case "global":
		return globalBucketKey
	case "subnet":
		return "s:" + subnetLimitKeyAddr(addr)
	case "header":
		if r != nil {
			v := strings.TrimSpace(r.Header.Get(rule.keyName))
			if v != "" && len(v) <= maxRateLimitKeyLen {
				return "v:" + v
			}
		}
		return "ip:" + limitKeyAddr(addr)
	case "cookie":
		if r != nil {
			if c, err := r.Cookie(rule.keyName); err == nil && c.Value != "" && len(c.Value) <= maxRateLimitKeyLen {
				return "v:" + c.Value
			}
		}
		return "ip:" + limitKeyAddr(addr)
	default:
		return "ip:" + limitKeyAddr(addr)
	}
}

// limitPath 是用于匹配限流规则的请求路径。后端可能不区分大小写、忽略 ; 参数或把 \ 当作 /，
// 只按原样匹配时，/api/LOGIN、/api/login;x 就能绕过登录接口的限流。
type limitPath struct {
	path string
	// loose 为按忽略 ; 参数、\ 当作 / 理解的路径，与 path 相同时为空
	loose string
}

func newLimitPath(reqPath string) limitPath {
	p := limitPath{path: strings.ToLower(cleanReqPath(reqPath))}
	if hasLooseChars(reqPath) {
		p.loose = strings.ToLower(cleanReqPath(loosePath(reqPath)))
	}
	return p
}

func (rule *rateLimitRule) matches(method string, p limitPath) bool {
	if len(rule.methods) > 0 && !rule.methods[method] {
		return false
	}
	return cachePathMatch(rule.path, p.path) || (p.loose != "" && cachePathMatch(rule.path, p.loose))
}

// keyScope 返回限流维度的范围大小，数值越大由越多访客共享。
func keyScope(kind string) int {
	switch kind {
	case "global":
		return 2
	case "subnet":
		return 1
	default:
		return 0
	}
}

// rateLimiter 组合站点默认单 IP 限流器与按路径规则限流器（每条规则独立限流器，避免桶键冲突）。
type rateLimiter struct {
	site  *limiter
	rules []rateLimitRule
}

func newRateLimiter(c RateLimit) *rateLimiter {
	rl := &rateLimiter{}
	if c.siteActive() {
		rl.site = newLimiter(c)
	}
	if c.rulesActive() {
		rl.rules = make([]rateLimitRule, 0, len(c.Rules))
		for _, r := range c.Rules {
			kind, name, _, _ := parseRateLimitKeyBy(r.KeyBy)
			lim := newLimiter(RateLimit{Rate: r.Rate, Burst: r.Burst, MaxConns: r.MaxConns})
			var methods map[string]bool
			if len(r.Methods) > 0 {
				methods = make(map[string]bool, len(r.Methods))
				for _, m := range r.Methods {
					methods[strings.ToUpper(strings.TrimSpace(m))] = true
				}
			}
			rl.rules = append(rl.rules, rateLimitRule{
				path:    strings.ToLower(r.Path),
				methods: methods,
				keyKind: kind,
				keyName: name,
				lim:     lim,
			})
		}
		// 先校验范围小的维度：单个来源被自己的额度拒绝时，不会继续消耗网段或全局额度而影响其他访客
		slices.SortStableFunc(rl.rules, func(a, b rateLimitRule) int {
			return keyScope(a.keyKind) - keyScope(b.keyKind)
		})
	}
	return rl
}

// applies 判断给定请求是否会命中站点默认限流或任一路径规则。
func (rl *rateLimiter) applies(r *http.Request) bool {
	if rl.site != nil {
		return true
	}
	if r == nil || len(rl.rules) == 0 {
		return false
	}
	p := newLimitPath(r.URL.Path)
	for i := range rl.rules {
		if rl.rules[i].matches(r.Method, p) {
			return true
		}
	}
	return false
}

// acquire 依次校验站点默认限流与所有命中的路径规则；任一拒绝时逆序释放已占用的并发槽位。
func (rl *rateLimiter) acquire(r *http.Request, addr netip.Addr) (release func(), retry time.Duration, ok bool) {
	// 只有整站默认限流时直接返回，不为每个请求额外分配
	if rl.site != nil && len(rl.rules) == 0 {
		return rl.site.acquire(limitKeyAddr(addr))
	}
	rels := make([]func(), 0, 1+len(rl.rules))
	releaseAll := func() {
		for i := len(rels) - 1; i >= 0; i-- {
			rels[i]()
		}
	}
	if rl.site != nil {
		rel, wait, pass := rl.site.acquire(limitKeyAddr(addr))
		if !pass {
			return nil, wait, false
		}
		rels = append(rels, rel)
	}
	if len(rl.rules) > 0 && r != nil {
		p := newLimitPath(r.URL.Path)
		for i := range rl.rules {
			rule := &rl.rules[i]
			if !rule.matches(r.Method, p) {
				continue
			}
			rel, wait, pass := rule.lim.acquire(rule.key(r, addr))
			if !pass {
				releaseAll()
				return nil, wait, false
			}
			rels = append(rels, rel)
		}
	}
	if len(rels) == 0 {
		return func() {}, 0, true
	}
	return releaseAll, 0, true
}

// ---- 重写 ----

type compiledRewrite struct {
	re       *regexp.Regexp
	to       string
	redirect bool
	code     int
}

func compileRewrites(rs []Rewrite) ([]compiledRewrite, error) {
	out := make([]compiledRewrite, 0, len(rs))
	for _, r := range rs {
		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return nil, err
		}
		out = append(out, compiledRewrite{re: re, to: r.To, redirect: r.Redirect, code: r.Code})
	}
	return out, nil
}

// redirectBeforeAuth 找到第一条匹配的重写规则，是跳转时直接写出跳转并返回 true；
// 是路径重写时不处理，留给认证之后的 applyRewrite，保持“命中第一条即停止”的顺序语义。
func (h *siteHandler) redirectBeforeAuth(w http.ResponseWriter, r *http.Request) bool {
	if rw := h.firstRewrite(r.URL.Path); rw != nil && rw.redirect {
		return h.applyRewrite(w, r)
	}
	return false
}

// firstRewrite 返回第一条匹配请求路径的重写规则，没有时为 nil。运行时与请求路由试匹配共用。
func (h *siteHandler) firstRewrite(p string) *compiledRewrite {
	for i := range h.rewrites {
		if h.rewrites[i].re.MatchString(p) {
			return &h.rewrites[i]
		}
	}
	return nil
}

// applyRewrite 按顺序匹配重写规则。命中重定向时直接写出响应并返回 true；
// 命中重写时就地修改请求路径。
func (h *siteHandler) applyRewrite(w http.ResponseWriter, r *http.Request) bool {
	if rw := h.firstRewrite(r.URL.Path); rw != nil {
		out := rw.re.ReplaceAllString(r.URL.Path, rw.to)
		if rw.redirect {
			// 跳转目标中的 {host} 替换为访客请求的域名，便于多个域名共用一条规则跳到各自的 HTTPS。
			// 与重定向变量同样处理：IPv6 字面地址补回方括号，含域名以外字符的 Host 按非法请求拒绝
			if strings.Contains(out, hostPlaceholder) {
				host, ok := rewriteHost(r.Host)
				if !ok {
					http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
					return true
				}
				out = strings.ReplaceAll(out, hostPlaceholder, host)
			}
			if !strings.Contains(out, "?") && r.URL.RawQuery != "" {
				out += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, out, rw.code)
			return true
		}
		r.URL.Path = out
		r.URL.RawPath = ""
		return false
	}
	return false
}

// rewriteHost 返回可代入跳转地址的访客域名：IPv6 字面地址带方括号，空值或含非法字符时返回 false。
func rewriteHost(hostport string) (string, bool) {
	h := hostOnly(hostport)
	if h == "" {
		return "", false
	}
	if strings.Contains(h, ":") {
		h = "[" + h + "]"
	}
	v, ok, err := safeHost(h)
	return v, ok && err == nil
}

// retryAfterSeconds 把等待时间向上取整为秒。
func retryAfterSeconds(d time.Duration) string {
	s := int((d + time.Second - 1) / time.Second)
	if s < 1 {
		s = 1
	}
	return fmt.Sprint(s)
}

// limitKeyAddr 返回限流键。
func limitKeyAddr(a netip.Addr) string { return limitKey(a.String()) }

// subnetLimitKeyAddr 返回按网段聚合的限流键：IPv4 按 /24、IPv6 按 /48。
func subnetLimitKeyAddr(a netip.Addr) string {
	if !a.IsValid() {
		return ""
	}
	a = a.Unmap()
	if a.Is4() {
		p, _ := a.Prefix(24)
		return p.String()
	}
	if a.Is6() {
		p, _ := a.Prefix(48)
		return p.String()
	}
	return a.String()
}

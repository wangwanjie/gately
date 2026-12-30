package webservice

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestRateLimitRulesValidation(t *testing.T) {
	base := func() Site {
		return Site{Domains: []string{"a.test"}, Targets: []string{"http://127.0.0.1:1"}}
	}

	// 允许顶层速率与并发都为 0，仅通过路径规则限流
	s := base()
	s.RateLimit = RateLimit{
		Enable: true,
		Rules: []RateLimitRule{
			{Path: " /api/admin/auth/login ", Methods: []string{"post", "POST", "get"}, KeyBy: " HEADER:X-Client-Id ", Rate: 5},
			{Path: "/api/admin/auth/login-entry/*", KeyBy: "GLOBAL", Rate: 20, Burst: 40},
		},
	}
	if err := s.validate(false); err != nil {
		t.Fatalf("应校验通过: %v", err)
	}
	r0 := s.RateLimit.Rules[0]
	if r0.Path != "/api/admin/auth/login" || r0.KeyBy != "header:X-Client-Id" || r0.Burst != 6 {
		t.Fatalf("规则规范化或默认突发值不符: %+v", r0)
	}
	if len(r0.Methods) != 2 || r0.Methods[0] != "POST" || r0.Methods[1] != "GET" {
		t.Fatalf("方法规范化与去重不符: %+v", r0.Methods)
	}
	if s.RateLimit.Rules[1].KeyBy != "global" {
		t.Fatalf("global 维度应转为小写: %+v", s.RateLimit.Rules[1])
	}

	bad := map[string]RateLimitRule{
		"空路径":       {Path: "", Rate: 1},
		"无前导斜杠":     {Path: "api/login", Rate: 1},
		"含查询参数":     {Path: "/api?a=1", Rate: 1},
		"含百分号":      {Path: "/api/%2f", Rate: 1},
		"含点段":       {Path: "/api/../x", Rate: 1},
		"含双斜杠":      {Path: "/api//x", Rate: 1},
		"未知维度":      {Path: "/api", KeyBy: "ja4", Rate: 1},
		"空请求头名":     {Path: "/api", KeyBy: "header: ", Rate: 1},
		"非法Cookie名": {Path: "/api", KeyBy: "cookie:a;b", Rate: 1},
		"非法方法":      {Path: "/api", Methods: []string{"PO ST"}, Rate: 1},
		"未设速率与并发":   {Path: "/api"},
		"负数速率":      {Path: "/api", Rate: -1},
		"负数并发":      {Path: "/api", MaxConns: -1},
		"负数突发":      {Path: "/api", Rate: 1, Burst: -1},
	}
	for name, rule := range bad {
		site := base()
		site.RateLimit = RateLimit{Enable: true, Rules: []RateLimitRule{rule}}
		if err := site.validate(false); err == nil {
			t.Errorf("%s: 应校验失败", name)
		}
	}
}

func TestRateLimitRulesPathOnlyAndGlobalStack(t *testing.T) {
	b := okBackend(t)
	l := Listener{Sites: []Site{{
		Enable:  true,
		Domains: []string{"rl.test"},
		Targets: []string{b.URL},
		RateLimit: RateLimit{
			Enable: true,
			Rules: []RateLimitRule{
				// 同一路径叠加单 IP 与全局两道限制
				{Path: "/api/admin/auth/login", KeyBy: "ip", Rate: 0.01, Burst: 2},
				{Path: "/api/admin/auth/login", KeyBy: "global", Rate: 0.01, Burst: 3},
			},
		},
	}}}
	addr, _ := startRunner(t, l, nil, nil)

	// 静态资源不命中路径规则，连续请求均应放行
	for i := 0; i < 6; i++ {
		resp, _ := get(t, http.DefaultClient, addr, "rl.test", "/assets/app.js", nil)
		if resp.StatusCode != 200 {
			t.Fatalf("未命中规则的路径不应被限流，第 %d 次返回 %d", i+1, resp.StatusCode)
		}
	}

	// 同源单 IP 最多放行 2 次
	for i := 0; i < 3; i++ {
		resp, _ := get(t, http.DefaultClient, addr, "rl.test", "/api/admin/auth/login", nil)
		want := 200
		if i == 2 {
			want = 429
		}
		if resp.StatusCode != want {
			t.Fatalf("第 %d 次登录请求返回 %d，期望 %d", i+1, resp.StatusCode, want)
		}
		if resp.StatusCode == 429 && resp.Header.Get("Retry-After") == "" {
			t.Fatal("429 应携带 Retry-After")
		}
	}

	// 直接验证换 IP 轮换场景下，全局桶仍会把总流量卡死在 burst=3
	rl := newRateLimiter(RateLimit{
		Enable: true,
		Rules: []RateLimitRule{
			{Path: "/api/admin/auth/login", KeyBy: "ip", Rate: 0.01, Burst: 5},
			{Path: "/api/admin/auth/login", KeyBy: "global", Rate: 0.01, Burst: 3},
		},
	})
	for i := 1; i <= 4; i++ {
		req := httptest.NewRequest(http.MethodPost, "http://rl.test/api/admin/auth/login", nil)
		ip := netip.MustParseAddr(fmt.Sprintf("203.0.113.%d", i))
		rel, retry, ok := rl.acquire(req, ip)
		if i <= 3 {
			if !ok {
				t.Fatalf("第 %d 个不同 IP 应通过", i)
			}
			rel()
		} else {
			if ok || retry <= 0 {
				t.Fatalf("第 %d 个不同 IP 应被全局桶拒绝: ok=%v retry=%v", i, ok, retry)
			}
		}
	}
}

func TestRateLimitRulesWildcardMethodAndCleanPath(t *testing.T) {
	rl := newRateLimiter(RateLimit{
		Enable: true,
		Rules: []RateLimitRule{
			{Path: "/api/admin/auth/login-entry/*", Methods: []string{"POST"}, KeyBy: "global", Rate: 0.01, Burst: 1},
		},
	})
	ip := netip.MustParseAddr("198.51.100.1")

	// GET 不命中 Methods=["POST"]
	getReq := httptest.NewRequest(http.MethodGet, "http://rl.test/api/admin/auth/login-entry/abc", nil)
	if rel, _, ok := rl.acquire(getReq, ip); !ok {
		t.Fatal("GET 请求不应被仅限 POST 的规则拦截")
	} else {
		rel()
	}

	// 首次 POST 通过
	postReq := httptest.NewRequest(http.MethodPost, "http://rl.test/api/admin/auth/login-entry/abc", nil)
	if rel, _, ok := rl.acquire(postReq, ip); !ok {
		t.Fatal("首次 POST 应通过")
	} else {
		rel()
	}

	// 使用 .. 穿越写法仍应被规范化后拦截
	bypassReq := httptest.NewRequest(http.MethodPost, "http://rl.test/assets/../api/admin/auth/login-entry/xyz", nil)
	if _, _, ok := rl.acquire(bypassReq, ip); ok {
		t.Fatal("路径规范化后应命中通配规则并拒绝")
	}

	// 路由试匹配 applies() 与运行时一致
	if !rl.applies(postReq) || rl.applies(getReq) {
		t.Fatalf("applies 判断不符: post=%v get=%v", rl.applies(postReq), rl.applies(getReq))
	}
}

func TestRateLimitRulesSubnetHeaderCookieAndFallback(t *testing.T) {
	t.Run("subnet", func(t *testing.T) {
		rl := newRateLimiter(RateLimit{
			Enable: true,
			Rules:  []RateLimitRule{{Path: "/api", KeyBy: "subnet", Rate: 0.01, Burst: 1}},
		})
		req := httptest.NewRequest(http.MethodGet, "http://rl.test/api/test", nil)
		// 同一 IPv4 /24 共享桶
		if rel, _, ok := rl.acquire(req, netip.MustParseAddr("198.51.100.10")); !ok {
			t.Fatal("网段首个 IP 应通过")
		} else {
			rel()
		}
		if _, _, ok := rl.acquire(req, netip.MustParseAddr("198.51.100.200")); ok {
			t.Fatal("同一 /24 第二个 IP 应被拒绝")
		}
		// 不同 /24 独立桶
		if rel, _, ok := rl.acquire(req, netip.MustParseAddr("198.51.101.10")); !ok {
			t.Fatal("不同 /24 应通过")
		} else {
			rel()
		}
		// 同一 IPv6 /48 共享桶
		if rel, _, ok := rl.acquire(req, netip.MustParseAddr("2001:db8:abcd:1::1")); !ok {
			t.Fatal("IPv6 /48 首个地址应通过")
		} else {
			rel()
		}
		if _, _, ok := rl.acquire(req, netip.MustParseAddr("2001:db8:abcd:2::9")); ok {
			t.Fatal("同一 IPv6 /48 不同 /64 应被拒绝")
		}
	})

	t.Run("header_and_fallback", func(t *testing.T) {
		rl := newRateLimiter(RateLimit{
			Enable: true,
			Rules:  []RateLimitRule{{Path: "/api", KeyBy: "header:X-Client-Id", Rate: 0.01, Burst: 1}},
		})
		ip := netip.MustParseAddr("203.0.113.5")
		r1 := httptest.NewRequest(http.MethodGet, "http://rl.test/api/a", nil)
		r1.Header.Set("X-Client-Id", "cid-1")
		r2 := httptest.NewRequest(http.MethodGet, "http://rl.test/api/a", nil)
		r2.Header.Set("X-Client-Id", "cid-2")
		if rel, _, ok := rl.acquire(r1, ip); !ok {
			t.Fatal("cid-1 应通过")
		} else {
			rel()
		}
		if rel, _, ok := rl.acquire(r2, ip); !ok {
			t.Fatal("cid-2 应通过（不同客户端头独立分桶）")
		} else {
			rel()
		}
		// 缺失与超长取值均回退到同一 IP 桶，不能绕过
		missing := httptest.NewRequest(http.MethodGet, "http://rl.test/api/a", nil)
		tooLong := httptest.NewRequest(http.MethodGet, "http://rl.test/api/a", nil)
		tooLong.Header.Set("X-Client-Id", strings.Repeat("x", maxRateLimitKeyLen+1))
		if rel, _, ok := rl.acquire(missing, ip); !ok {
			t.Fatal("缺失请求头回退 IP 首次应通过")
		} else {
			rel()
		}
		if _, _, ok := rl.acquire(tooLong, ip); ok {
			t.Fatal("超长请求头回退同一 IP 桶应被拒绝")
		}
	})

	t.Run("cookie", func(t *testing.T) {
		rl := newRateLimiter(RateLimit{
			Enable: true,
			Rules:  []RateLimitRule{{Path: "/api", KeyBy: "cookie:sid", Rate: 0.01, Burst: 1}},
		})
		ip := netip.MustParseAddr("203.0.113.6")
		r1 := httptest.NewRequest(http.MethodGet, "http://rl.test/api/a", nil)
		r1.AddCookie(&http.Cookie{Name: "sid", Value: "u1"})
		r2 := httptest.NewRequest(http.MethodGet, "http://rl.test/api/a", nil)
		r2.AddCookie(&http.Cookie{Name: "sid", Value: "u2"})
		if rel, _, ok := rl.acquire(r1, ip); !ok {
			t.Fatal("sid=u1 应通过")
		} else {
			rel()
		}
		if _, _, ok := rl.acquire(r1, ip); ok {
			t.Fatal("同一 sid=u1 第二次应被拒绝")
		}
		if rel, _, ok := rl.acquire(r2, ip); !ok {
			t.Fatal("sid=u2 应通过")
		} else {
			rel()
		}
	})
}

func TestRateLimitRulesBucketCapAndRollback(t *testing.T) {
	// 满容后桶数不再增长
	l := newLimiter(RateLimit{Rate: 10, Burst: 1})
	l.maxBuckets = 5
	now := time.Now()
	l.now = func() time.Time { return now }
	for i := 0; i < 20; i++ {
		if rel, _, ok := l.acquire(fmt.Sprintf("v:%d", i)); ok {
			rel()
		}
	}
	l.mu.Lock()
	n := len(l.buckets)
	l.mu.Unlock()
	if n > l.maxBuckets {
		t.Fatalf("桶数超过上限: got=%d max=%d", n, l.maxBuckets)
	}

	// 后置规则拒绝时必须回滚前置规则已占用的并发槽位
	rl := newRateLimiter(RateLimit{
		Enable: true,
		Rules: []RateLimitRule{
			{Path: "/api", KeyBy: "ip", MaxConns: 1},
			{Path: "/api/blocked", KeyBy: "global", Rate: 0.01, Burst: 1},
		},
	})
	ip := netip.MustParseAddr("198.51.100.7")
	rBlocked := httptest.NewRequest(http.MethodGet, "http://rl.test/api/blocked", nil)
	if rel, _, ok := rl.acquire(rBlocked, ip); !ok {
		t.Fatal("首次请求 /api/blocked 应通过")
	} else {
		rel()
	}
	if _, _, ok := rl.acquire(rBlocked, ip); ok {
		t.Fatal("第二次 /api/blocked 应被第二条规则拒绝")
	}
	rOther := httptest.NewRequest(http.MethodGet, "http://rl.test/api/other", nil)
	if rel, _, ok := rl.acquire(rOther, ip); !ok {
		t.Fatal("第二条规则拒绝后，第一条规则的并发槽位应已回滚释放")
	} else {
		rel()
	}
}

// TestLimiterFullKeepsNewVisitors 验证海量来源占满桶表后，新访客仍各有自己的桶，不会被连累拒绝。
func TestLimiterFullKeepsNewVisitors(t *testing.T) {
	rl := newRateLimiter(RateLimit{Enable: true, Rate: 10, Burst: 20, MaxConns: 5})
	now := time.Now()
	rl.site.now = func() time.Time { return now }
	req := httptest.NewRequest(http.MethodGet, "http://a.test/", nil)
	for i := 0; i < maxLimiterBuckets; i++ {
		rel, _, ok := rl.acquire(req, netip.MustParseAddr(fmt.Sprintf("2001:db8:1:%x::1", i)))
		if !ok {
			t.Fatal("首次请求应通过")
		}
		rel()
	}
	for i := 0; i < 200; i++ {
		rel, _, ok := rl.acquire(req, netip.AddrFrom4([4]byte{198, 51, byte(i), 1}))
		if !ok {
			t.Fatalf("第 %d 个新访客不应被限流", i+1)
		}
		rel()
	}
	if n := len(rl.site.buckets); n > maxLimiterBuckets {
		t.Fatalf("桶数超过上限: %d", n)
	}
}

// TestLimiterEvictPrefersRefilled 验证淘汰时保留令牌已耗尽或有进行中请求的桶，清理只删除已补满的桶。
func TestLimiterEvictPrefersRefilled(t *testing.T) {
	l := newLimiter(RateLimit{Rate: 0.001, Burst: 2, MaxConns: 5})
	l.maxBuckets = 3
	now := time.Now()
	l.now = func() time.Time { return now }
	take := func(key string) func() {
		rel, _, ok := l.acquire(key)
		if !ok {
			t.Fatalf("%s 应通过", key)
		}
		return rel
	}
	take("drained")()
	take("drained")()
	take("busy")
	take("light")()
	take("new")()
	if l.buckets["drained"] == nil || l.buckets["busy"] == nil || l.buckets["light"] != nil {
		t.Fatalf("应淘汰剩余令牌最多的空闲桶: %v", l.buckets)
	}
	if _, _, ok := l.acquire("drained"); ok {
		t.Fatal("令牌耗尽的来源应继续被拒绝")
	}
	// new 还差 1 个令牌（1000 秒），drained 还差 2 个
	now = now.Add(1500 * time.Second)
	l.sweepLocked(now)
	if l.buckets["new"] != nil || l.buckets["drained"] == nil || l.buckets["busy"] == nil {
		t.Fatalf("清理应只删除已补满的空闲桶: %v", l.buckets)
	}
}

// TestRateLimitRulesNarrowFirst 验证无论书写顺序如何，单个来源被自己的额度拒绝后不会耗尽网段与全局额度。
func TestRateLimitRulesNarrowFirst(t *testing.T) {
	rules := []RateLimitRule{
		{Path: "/login", KeyBy: "global", Rate: 0.01, Burst: 20},
		{Path: "/login", KeyBy: "subnet", Rate: 0.01, Burst: 10},
		{Path: "/login", KeyBy: "ip", Rate: 0.01, Burst: 2},
	}
	req := httptest.NewRequest(http.MethodPost, "http://rl.test/login", nil)
	for _, order := range [][]int{{0, 1, 2}, {2, 1, 0}, {1, 0, 2}} {
		c := RateLimit{Enable: true}
		for _, i := range order {
			c.Rules = append(c.Rules, rules[i])
		}
		rl := newRateLimiter(c)
		for i := 0; i < 50; i++ {
			if rel, _, ok := rl.acquire(req, netip.MustParseAddr("203.0.113.1")); ok {
				rel()
			}
		}
		for _, ip := range []string{"203.0.113.2", "198.51.100.9"} {
			if _, _, ok := rl.acquire(req, netip.MustParseAddr(ip)); !ok {
				t.Errorf("顺序 %v：单个来源刷请求后 %s 不应被拒绝", order, ip)
			}
		}
	}
}

// TestRateLimitSwitches 验证站点默认限流与按路径规则可分别停用，停用的部分保留设置但不生效。
func TestRateLimitSwitches(t *testing.T) {
	base := RateLimit{Enable: true, Rate: 0.01, Burst: 1, Rules: []RateLimitRule{{Path: "/login", KeyBy: "global", Rate: 0.01, Burst: 1}}}
	ip := netip.MustParseAddr("203.0.113.1")
	limited := func(c RateLimit, path string) bool {
		rl := newRateLimiter(c)
		req := httptest.NewRequest(http.MethodGet, "http://rl.test"+path, nil)
		if rel, _, ok := rl.acquire(req, ip); ok {
			rel()
		}
		_, _, ok := rl.acquire(req, ip)
		return !ok
	}
	siteOff, rulesOff := base, base
	siteOff.SiteOff, rulesOff.RulesOff = true, true
	if limited(siteOff, "/assets/a.js") || !limited(siteOff, "/login") {
		t.Error("停用站点默认限流后应只按路径规则限流")
	}
	rulesOff.Rate, rulesOff.Burst = 100, 100
	if limited(rulesOff, "/login") {
		t.Error("停用的路径规则不应生效")
	}

	check := func(c RateLimit) (RateLimit, error) {
		s := Site{Domains: []string{"a.test"}, Targets: []string{"http://127.0.0.1:1"}, RateLimit: c}
		err := s.validate(false)
		return s.RateLimit, err
	}
	if got, err := check(siteOff); err != nil || got.Rate != 0.01 || !got.SiteOff {
		t.Errorf("停用站点默认限流应保留数值: %+v %v", got, err)
	}
	// 停用的规则没填完也能保存
	draft := base
	draft.RulesOff, draft.Rules = true, []RateLimitRule{{}}
	if got, err := check(draft); err != nil || len(got.Rules) != 1 {
		t.Errorf("停用的规则不应阻止保存: %+v %v", got, err)
	}
	both := base
	both.SiteOff, both.RulesOff = true, true
	if _, err := check(both); err == nil {
		t.Error("两部分都停用时不应允许启用限流")
	}
	noRules := base
	noRules.SiteOff, noRules.Rules = true, nil
	if _, err := check(noRules); err == nil {
		t.Error("停用站点默认限流且没有规则时应校验失败")
	}
}

// 换大小写、附加 ; 参数或反斜杠不能绕过登录接口的限流；试匹配使用同样的判断。
func TestRateLimitRulesPathVariants(t *testing.T) {
	rl := newRateLimiter(RateLimit{Enable: true, SiteOff: true, Rules: []RateLimitRule{{Path: "/api/Login", KeyBy: "ip", Rate: 1, Burst: 1}}})
	addr := netip.MustParseAddr("203.0.113.9")
	first := true
	for _, p := range []string{"/api/login", "/api/login;x=1", "/api;x/login", `/api/login\`, "/api/LOGIN", "/x/..;/api/login"} {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		r.URL.Path = p
		if !rl.applies(r) {
			t.Errorf("%s 应命中规则", p)
		}
		if _, _, ok := rl.acquire(r, addr); ok != first {
			t.Errorf("%s 放行 %v，应为 %v", p, ok, first)
		}
		first = false
	}
	r := httptest.NewRequest(http.MethodPost, "/api/other;login", nil)
	if rl.applies(r) {
		t.Error("其他路径不应命中")
	}
}

package guard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/banlist"
	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/i18n"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

func TestObserveModeCooldownAndNoBan(t *testing.T) {
	m := newTestModule(t)
	j := Jail{
		Key:      "obs1",
		Name:     "obs-admin",
		Enable:   true,
		Source:   SourceEvent,
		Target:   events.AuthFailed,
		MaxRetry: 3,
		FindTime: 10,
		Observe:  true,
	}
	if err := j.Validate(); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.cfg.Jails = append(m.cfg.Jails, j)
	m.startJailLocked(j)
	r := m.jails[j.Key]
	m.mu.Unlock()

	countObserveLogs := func() []logbuf.Entry {
		var out []logbuf.Entry
		for _, e := range m.logs.Since(0) {
			if e.Level == logbuf.LevelWarn && strings.Contains(e.Message, "观察模式") {
				out = append(out, e)
			}
		}
		return out
	}

	for i := 0; i < 3; i++ {
		m.onEvent(events.Event{Type: events.AuthFailed, Fields: map[string]string{"ip": "203.0.113.10"}})
	}
	if banlist.Default.Banned(netip.MustParseAddr("203.0.113.10")) {
		t.Fatal("观察模式不应封禁 IP")
	}
	logs := countObserveLogs()
	if len(logs) != 1 {
		t.Fatalf("达到阈值应记录 1 条观察警告日志，实际 %d 条: %+v", len(logs), logs)
	}
	if logs[0].Fields[logbuf.FieldObj] != "obs1" || logs[0].Fields[logbuf.FieldIP] != "203.0.113.10" {
		t.Fatalf("观察日志字段不符: %+v", logs[0].Fields)
	}
	v := m.jailViewLocked(&j).(JailView)
	if v.Bans != 0 || v.Active != 0 || v.Matches != 3 {
		t.Fatalf("观察模式不应污染封禁统计: %+v", v)
	}

	// 冷却期内高频触发（含并发）不应刷出第二条警告日志
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				m.onEvent(events.Event{Type: events.AuthFailed, Fields: map[string]string{"ip": "203.0.113.10"}})
			}
		}()
	}
	wg.Wait()
	if len(countObserveLogs()) != 1 {
		t.Fatalf("冷却期内不应重复记录观察日志，实际 %d 条", len(countObserveLogs()))
	}
	if banlist.Default.Banned(netip.MustParseAddr("203.0.113.10")) {
		t.Fatal("冷却期内持续触发仍不应封禁 IP")
	}

	// FindTime=10 时冷却时间至少兜底 60 秒；冷却到期后再次达到阈值会记录第二条观察日志
	r.mu.Lock()
	until := r.observed["203.0.113.10"]
	if time.Until(until) < 50*time.Second {
		r.mu.Unlock()
		t.Fatalf("冷却时间应至少兜底 60 秒，实际剩余 %v", time.Until(until))
	}
	r.observed["203.0.113.10"] = time.Now().Add(-time.Second)
	r.mu.Unlock()

	for i := 0; i < 3; i++ {
		m.onEvent(events.Event{Type: events.AuthFailed, Fields: map[string]string{"ip": "203.0.113.10"}})
	}
	if len(countObserveLogs()) != 2 {
		t.Fatalf("冷却过期后再次达到阈值应记录第 2 条观察日志，实际 %d 条", len(countObserveLogs()))
	}
	v = m.jailViewLocked(&j).(JailView)
	if v.Bans != 0 || v.Active != 0 {
		t.Fatalf("观察模式结束后 bans 仍应为 0: %+v", v)
	}
}

// eventMatchesFilter 按给定条件编译后匹配一次事件。
func eventMatchesFilter(t *testing.T, filter, ignore string, e events.Event) bool {
	t.Helper()
	m, err := newEventMatcher(Jail{Target: e.Type, Filter: filter, Ignore: ignore})
	if err != nil {
		t.Fatal(err)
	}
	return m.match(e)
}

func TestSourceEventFilterIgnoreAndValidation(t *testing.T) {
	// 1. URL 载荷防污染与精确字段匹配
	wafFilter := "host=api.example.com\n/admin"
	wafIgnore := "host=health.example.com\n/admin/health"
	if eventMatchesFilter(t, wafFilter, wafIgnore, events.Event{
		Type:    events.WAFBlocked,
		Message: "GET safe.example.com/search?q=api.example.com",
		Fields:  map[string]string{"ip": "203.0.113.20", "host": "safe.example.com", "path": "/search?q=api.example.com"},
	}) {
		t.Fatal("路径中的 host 关键字不应命中 host=api.example.com")
	}
	if eventMatchesFilter(t, "api.example.com", "", events.Event{
		Type:    events.WAFBlocked,
		Message: "GET api.example.com/login",
		Fields:  map[string]string{"ip": "203.0.113.20", "host": "api.example.com", "path": "/login"},
	}) {
		t.Fatal("存在 path 字段时纯子串不应盲扫拼了域名的 Message")
	}
	if !eventMatchesFilter(t, wafFilter, wafIgnore, events.Event{
		Type:    events.WAFBlocked,
		Message: "GET api.example.com/login",
		Fields:  map[string]string{"ip": "203.0.113.20", "host": "api.example.com", "path": "/login"},
	}) {
		t.Fatal("host=api.example.com 应命中")
	}
	if eventMatchesFilter(t, wafFilter, wafIgnore, events.Event{
		Type:    events.WAFBlocked,
		Message: "GET api.example.com/admin/health",
		Fields:  map[string]string{"ip": "203.0.113.20", "host": "api.example.com", "path": "/admin/health"},
	}) {
		t.Fatal("命中 ignore 规则时应排除")
	}

	// 2. reason 优先匹配与无 reason/path 时回退 Message
	if !eventMatchesFilter(t, "missing-header:", "X-Health", events.Event{
		Type:   events.KnockFailed,
		Fields: map[string]string{"ip": "203.0.113.21", "reason": "missing-header:X-Client-Id"},
	}) {
		t.Fatal("plain 子串应命中 reason")
	}
	if eventMatchesFilter(t, "missing-header:", "X-Health", events.Event{
		Type:   events.KnockFailed,
		Fields: map[string]string{"ip": "203.0.113.21", "reason": "missing-header:X-Health"},
	}) {
		t.Fatal("命中 ignore 子串应排除")
	}
	if !eventMatchesFilter(t, "密码错误", "", events.Event{
		Type:    events.AuthFailed,
		Message: "管理员登录密码错误",
		Fields:  map[string]string{"ip": "203.0.113.22"},
	}) {
		t.Fatal("缺少 reason 与 path 时应回退匹配 Message")
	}

	// 3. 端到端在 Module 上运行非正则 SourceEvent 过滤
	m := newTestModule(t)
	j := Jail{
		Key:      "ev1",
		Name:     "knock-header",
		Enable:   true,
		Source:   SourceEvent,
		Target:   events.KnockFailed,
		Filter:   "  missing-header: \n\n via=udp  ",
		Ignore:   "  X-Health  \n",
		MaxRetry: 2,
		FindTime: 60,
	}
	if err := j.Validate(); err != nil {
		t.Fatalf("合法事件过滤规则校验失败: %v", err)
	}
	if j.Filter != "missing-header:\nvia=udp" || j.Ignore != "X-Health" {
		t.Fatalf("规范化结果不符: filter=%q ignore=%q", j.Filter, j.Ignore)
	}
	m.mu.Lock()
	m.cfg.Jails = append(m.cfg.Jails, j)
	m.startJailLocked(j)
	m.mu.Unlock()
	if err := m.jails[j.Key].errorText(); err != "" {
		t.Fatalf("非正则事件规则不应报错: %s", err)
	}
	// 被排除与不匹配的事件不计数
	m.onEvent(events.Event{Type: events.KnockFailed, Fields: map[string]string{"ip": "203.0.113.30", "reason": "other"}})
	m.onEvent(events.Event{Type: events.KnockFailed, Fields: map[string]string{"ip": "203.0.113.30", "reason": "missing-header:X-Health"}})
	// 匹配的事件累计 2 次后封禁
	m.onEvent(events.Event{Type: events.KnockFailed, Fields: map[string]string{"ip": "203.0.113.30", "reason": "missing-header:X-Client-Id"}})
	m.onEvent(events.Event{Type: events.KnockFailed, Fields: map[string]string{"ip": "203.0.113.30", "reason": "missing-header:X-Client-Id"}})
	if !banlist.Default.Banned(netip.MustParseAddr("203.0.113.30")) {
		t.Fatal("匹配的事件达到阈值后应封禁")
	}

	// 4. Validate 容量上限校验
	lines50 := strings.TrimSuffix(strings.Repeat("a\n", 50), "\n")
	lines51 := strings.TrimSuffix(strings.Repeat("a\n", 51), "\n")
	okJail := Jail{Name: "ok", Source: SourceEvent, Target: events.WAFBlocked, Filter: lines50, Ignore: lines50}
	if err := okJail.Validate(); err != nil {
		t.Fatalf("50 行应在上限内: %v", err)
	}
	tooManyFilter := Jail{Name: "bad1", Source: SourceEvent, Target: events.WAFBlocked, Filter: lines51}
	if err := tooManyFilter.Validate(); err == nil {
		t.Fatal("Filter 超过 50 行应被拒绝")
	}
	tooManyIgnore := Jail{Name: "bad2", Source: SourceEvent, Target: events.WAFBlocked, Ignore: lines51}
	if err := tooManyIgnore.Validate(); err == nil {
		t.Fatal("Ignore 超过 50 行应被拒绝")
	}
	tooLongFilter := Jail{Name: "bad3", Source: SourceEvent, Target: events.WAFBlocked, Filter: strings.Repeat("x", 201)}
	if err := tooLongFilter.Validate(); err == nil {
		t.Fatal("Filter 单行超过 200 字符应被拒绝")
	}
	tooLongIgnore := Jail{Name: "bad4", Source: SourceEvent, Target: events.WAFBlocked, Ignore: strings.Repeat("中", 201)}
	if err := tooLongIgnore.Validate(); err == nil {
		t.Fatal("Ignore 单行超过 200 字符应被拒绝")
	}
}

func TestEventTestEndpoint(t *testing.T) {
	m := newTestModule(t)
	body, _ := json.Marshal(testRequest{
		Source: SourceEvent,
		Filter: "missing-header:\nhost=api.example.com",
		Ignore: "ignore-me\nhost=health.example.com",
		Lines:  "missing-header:X-Client-Id\nhost=api.example.com\nhost=health.example.com\nmissing-header:ignore-me\nother-reason",
	})
	rec := httptest.NewRecorder()
	m.handleTest(rec, jsonReq(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("状态码应为 200，实际 %d: %s", rec.Code, rec.Body.String())
	}
	var resp []TestResult
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("%v: %s", err, rec.Body.String())
	}
	want := []bool{true, true, false, false, false}
	if len(resp) != len(want) {
		t.Fatalf("结果条数不符: %+v", resp)
	}
	for i, w := range want {
		if resp[i].Matched != w {
			t.Fatalf("第 %d 行 Matched 应为 %v，实际 %+v", i, w, resp[i])
		}
	}

	// Filter 留空时仍可按 Ignore 测试
	emptyFilter, _ := json.Marshal(testRequest{
		Source: SourceEvent,
		Filter: "",
		Ignore: "health",
		Lines:  "normal-event\nhealth-check",
	})
	rec = httptest.NewRecorder()
	m.handleTest(rec, jsonReq(emptyFilter))
	if rec.Code != http.StatusOK {
		t.Fatalf("Filter 留空测试应返回 200，实际 %d: %s", rec.Code, rec.Body.String())
	}
	resp = nil
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp) != 2 || !resp[0].Matched || resp[1].Matched {
		t.Fatalf("Filter 留空测试结果不符: %+v", resp)
	}

	// 超限返回 400
	bad, _ := json.Marshal(testRequest{
		Source: SourceEvent,
		Filter: strings.Repeat("a\n", 51),
		Lines:  "a",
	})
	rec = httptest.NewRecorder()
	m.handleTest(rec, jsonReq(bad))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("Filter 超限应返回 400，实际 %d", rec.Code)
	}
}

// 条件中的字段名写错、缺少关键词或误填日志正则时保存与测试都应报错，否则规则看似启用却永远不命中。
func TestEventRuleRejectsUselessConditions(t *testing.T) {
	bad := []struct{ target, rule string }{
		{events.WAFBlocked, "hots=example.com"},
		{events.WAFBlocked, "service=FTP"},
		{events.WAFBlocked, "host="},
		{events.WAFBlocked, "ip=203.0.113.1"},
		{events.AuthFailed, "user=admin"},
		{events.WAFBlocked, "Failed password from <HOST>"},
	}
	for _, c := range bad {
		for _, j := range []Jail{{Filter: c.rule}, {Ignore: c.rule}} {
			j.Name, j.Source, j.Target = "x", SourceEvent, c.target
			if err := j.Validate(); err == nil {
				t.Errorf("%s 的条件 %q 应被拒绝", c.target, c.rule)
			}
		}
	}
	good := []struct{ target, rule string }{
		{events.WAFBlocked, "HOST = Example.com"},
		{events.WAFBlocked, "path=/api?id=1"},
		{events.WAFBlocked, "/search?q=1"},
		{events.FileAuthFailed, "service=ftp"},
		{events.KnockFailed, "via=tcp"},
	}
	for _, c := range good {
		j := Jail{Name: "x", Source: SourceEvent, Target: c.target, Filter: c.rule}
		if err := j.Validate(); err != nil {
			t.Errorf("%s 的条件 %q 应可保存: %v", c.target, c.rule, err)
		}
	}
	if !eventMatchesFilter(t, "HOST = Example.com", "", events.Event{Type: events.WAFBlocked, Fields: map[string]string{"host": "www.example.com"}}) {
		t.Error("字段名与关键词应不区分大小写并忽略等号两侧空白")
	}

	m := newTestModule(t)
	for _, req := range []testRequest{
		{Source: SourceEvent, Target: events.WAFBlocked, Filter: "service=FTP", Lines: "service=FTP"},
		{Source: SourceEvent, Target: "ddns.changed", Lines: "a"},
	} {
		body, _ := json.Marshal(req)
		rec := httptest.NewRecorder()
		m.handleTest(rec, jsonReq(body))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("测试 %+v 应返回 400，实际 %d", req, rec.Code)
		}
	}
}

// 旧版本的事件规则可能带着从不生效的 <HOST> 正则，升级后必须照旧统计全部事件，不能悄悄停止封禁。
func TestLegacyEventFilterStillBans(t *testing.T) {
	m := startFromConfig(t, []Jail{
		{Key: "old", Name: "old", Enable: true, Source: SourceEvent, Target: events.WAFBlocked, MaxRetry: 2, FindTime: 60, Filter: "Failed password for .* from <HOST>", Ignore: "^GET"},
		{Key: "new", Name: "new", Enable: false, Source: SourceEvent, Target: events.WAFBlocked, MaxRetry: 2, FindTime: 60, Filter: "path=/a", Ignore: "/b"},
		{Key: "file", Name: "file", Enable: false, Source: SourceFile, Target: "/x", MaxRetry: 2, FindTime: 60, Filter: "from <HOST>", Ignore: "y"},
	})
	for range 2 {
		m.onEvent(events.Event{Type: events.WAFBlocked, Message: "GET a/b", Fields: map[string]string{"ip": "203.0.113.44", "path": "/b"}})
	}
	if !banlist.Default.Banned(netip.MustParseAddr("203.0.113.44")) {
		t.Fatal("旧规则升级后应继续封禁")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if j := m.cfg.Jails[0]; j.Filter != "" || j.Ignore != "" {
		t.Fatalf("旧正则应清掉: %+v", j)
	}
	if j := m.cfg.Jails[1]; j.Filter != "path=/a" || j.Ignore != "/b" {
		t.Fatalf("新写法不应改动: %+v", j)
	}
	if j := m.cfg.Jails[2]; j.Filter != "from <HOST>" || j.Ignore != "y" {
		t.Fatalf("日志规则不应改动: %+v", j)
	}
}

// 配置文件里手工写错的条件不会让模块崩溃，规则显示错误且不计数。
func TestInvalidEventRuleFromConfig(t *testing.T) {
	m := startFromConfig(t, []Jail{{Key: "bad", Name: "bad", Enable: true, Source: SourceEvent, Target: events.WAFBlocked, MaxRetry: 1, FindTime: 60, Filter: "hots=x"}})
	m.onEvent(events.Event{Type: events.WAFBlocked, Fields: map[string]string{"ip": "203.0.113.45", "path": "/"}})
	if banlist.Default.Banned(netip.MustParseAddr("203.0.113.45")) {
		t.Fatal("条件无效的规则不应封禁")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.jails["bad"].errorText() == "" {
		t.Fatal("应显示错误")
	}
}

// 服务端语言不是中文时，照着日志中的译文填写关键词也能命中。
func TestEventKeywordMatchesTranslatedReason(t *testing.T) {
	i18n.SetServerLang("en")
	t.Cleanup(func() { i18n.SetServerLang("") })
	const reason = "没有规则的密钥能通过 HMAC 认证"
	tr := i18n.TrLines("en", reason)
	if tr == reason {
		t.Fatal("测试用的原因应有英文译文")
	}
	e := events.Event{Type: events.KnockFailed, Fields: map[string]string{"reason": reason}}
	if !eventMatchesFilter(t, tr, "", e) || !eventMatchesFilter(t, reason, "", e) {
		t.Fatal("原文与译文都应命中")
	}
}

// 冷却期内的命中仍更新最近命中时间，界面上不会显得规则已停止工作。
func TestObserveCooldownUpdatesLastSeen(t *testing.T) {
	m := newTestModule(t)
	j := Jail{Key: "o", Name: "o", Enable: true, Source: SourceEvent, Target: events.AuthFailed, MaxRetry: 1, FindTime: 60, Observe: true}
	m.mu.Lock()
	m.startJailLocked(j)
	r := m.jails["o"]
	m.mu.Unlock()
	ev := events.Event{Type: events.AuthFailed, Fields: map[string]string{"ip": "203.0.113.46"}}
	m.onEvent(ev)
	r.mu.Lock()
	r.lastSeen = time.Time{}
	r.mu.Unlock()
	m.onEvent(ev)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.lastSeen.IsZero() {
		t.Fatal("冷却期内应更新最近命中时间")
	}
}

// 旧版本允许只填排除规则（同样从未生效）：升级后不能报错停用，也不能把全部事件排除掉。新版本保存的排除条件保持不变。
func TestLegacyEventIgnoreStillBans(t *testing.T) {
	for i, ignore := range []string{"user=admin", "from <HOST>", "."} {
		m := startFromConfig(t, []Jail{{Key: "old", Name: "old", Enable: true, Source: SourceEvent, Target: events.AuthFailed, MaxRetry: 1, FindTime: 60, Ignore: ignore}})
		ip := fmt.Sprintf("203.0.113.%d", 60+i)
		m.onEvent(events.Event{Type: events.AuthFailed, Message: "登录失败 " + ip, Fields: map[string]string{"ip": ip}})
		if !banlist.Default.Banned(netip.MustParseAddr(ip)) {
			t.Errorf("排除规则为 %q 的旧规则应继续封禁", ignore)
		}
		// 保存后带上写法版本，之后填写的排除条件不再清除
		m.mu.Lock()
		m.cfg.Jails[0].Ignore = "192.168."
		err := m.saveLocked()
		store := m.store
		m.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		m2 := New(Deps{})
		if err := m2.Init(module.Env{Store: store, Logs: logbuf.New(10, nil)}); err != nil {
			t.Fatal(err)
		}
		if got := m2.cfg.Jails[0].Ignore; got != "192.168." {
			t.Errorf("新版本保存的排除条件应保留，实际 %q", got)
		}
	}
}

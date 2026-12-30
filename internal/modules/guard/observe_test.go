package guard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/banlist"
	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/logbuf"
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

func TestSourceEventFilterIgnoreAndValidation(t *testing.T) {
	// 1. URL 载荷防污染与精确字段匹配
	wafFilter := "host=api.example.com\n/admin"
	wafIgnore := "host=health.example.com\n/admin/health"
	if eventMatchesFilter(wafFilter, wafIgnore, events.Event{
		Type:    events.WAFBlocked,
		Message: "GET safe.example.com/search?q=api.example.com",
		Fields:  map[string]string{"ip": "203.0.113.20", "host": "safe.example.com", "path": "/search?q=api.example.com"},
	}) {
		t.Fatal("路径中的 host 关键字不应命中 host=api.example.com")
	}
	if eventMatchesFilter("api.example.com", "", events.Event{
		Type:    events.WAFBlocked,
		Message: "GET api.example.com/login",
		Fields:  map[string]string{"ip": "203.0.113.20", "host": "api.example.com", "path": "/login"},
	}) {
		t.Fatal("存在 path 字段时纯子串不应盲扫拼了域名的 Message")
	}
	if !eventMatchesFilter(wafFilter, wafIgnore, events.Event{
		Type:    events.WAFBlocked,
		Message: "GET api.example.com/login",
		Fields:  map[string]string{"ip": "203.0.113.20", "host": "api.example.com", "path": "/login"},
	}) {
		t.Fatal("host=api.example.com 应命中")
	}
	if eventMatchesFilter(wafFilter, wafIgnore, events.Event{
		Type:    events.WAFBlocked,
		Message: "GET api.example.com/admin/health",
		Fields:  map[string]string{"ip": "203.0.113.20", "host": "api.example.com", "path": "/admin/health"},
	}) {
		t.Fatal("命中 ignore 规则时应排除")
	}

	// 2. reason 优先匹配与无 reason/path 时回退 Message
	if !eventMatchesFilter("missing-header:", "X-Health", events.Event{
		Type:   events.KnockFailed,
		Fields: map[string]string{"ip": "203.0.113.21", "reason": "missing-header:X-Client-Id"},
	}) {
		t.Fatal("plain 子串应命中 reason")
	}
	if eventMatchesFilter("missing-header:", "X-Health", events.Event{
		Type:   events.KnockFailed,
		Fields: map[string]string{"ip": "203.0.113.21", "reason": "missing-header:X-Health"},
	}) {
		t.Fatal("命中 ignore 子串应排除")
	}
	if !eventMatchesFilter("密码错误", "", events.Event{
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
		Filter:   "  missing-header: \n\n host=api.example.com  ",
		Ignore:   "  X-Health  \n",
		MaxRetry: 2,
		FindTime: 60,
	}
	if err := j.Validate(); err != nil {
		t.Fatalf("合法事件过滤规则校验失败: %v", err)
	}
	if j.Filter != "missing-header:\nhost=api.example.com" || j.Ignore != "X-Health" {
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

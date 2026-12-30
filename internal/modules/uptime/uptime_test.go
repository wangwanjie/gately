package uptime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/jsonlstore"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/timeline"
)

// harness 是可控时钟、可控检查结果的引擎测试环境。
type harness struct {
	t      *testing.T
	e      *engine
	mu     sync.Mutex
	now    time.Time
	cfg    snapshot
	events []events.Event
	// results 为各监控下一次检查的结果
	results map[string]Result
}

func newHarness(t *testing.T, mons ...Monitor) *harness {
	t.Helper()
	h := &harness{t: t, now: time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC), results: map[string]Result{}}
	for i := range mons {
		mons[i].fillDefaults()
	}
	h.cfg = snapshot{settings: Settings{Enable: true, Concurrency: 4}, monitors: mons}
	h.e = newEngine(func() snapshot {
		h.mu.Lock()
		defer h.mu.Unlock()
		return h.cfg
	})
	h.e.now = func() time.Time {
		h.mu.Lock()
		defer h.mu.Unlock()
		return h.now
	}
	h.e.loc = func() *time.Location { return time.UTC }
	h.e.publish = func(ev events.Event) {
		h.mu.Lock()
		h.events = append(h.events, ev)
		h.mu.Unlock()
	}
	h.e.check = func(ctx context.Context, m Monitor) Result {
		h.mu.Lock()
		defer h.mu.Unlock()
		return h.results[m.Key]
	}
	dir := t.TempDir()
	h.e.samples, _ = jsonlstore.Open(dir, "samples", jsonlstore.Options{})
	h.e.incidents, _ = jsonlstore.Open(dir, "incidents", jsonlstore.Options{})
	// 首个节拍只建立状态并错开首次检查时间，之后每次前进一个间隔即到期
	h.e.tick(context.Background())
	return h
}

func (h *harness) advance(d time.Duration) {
	h.mu.Lock()
	h.now = h.now.Add(d)
	h.mu.Unlock()
}

func (h *harness) set(key string, r Result) {
	h.mu.Lock()
	h.results[key] = r
	h.mu.Unlock()
}

// step 前进到下一次检查时间并完成一轮检查。
func (h *harness) step(key string, r Result) {
	h.set(key, r)
	h.advance(61 * time.Second)
	h.e.tick(context.Background())
	h.e.wg.Wait()
}

func (h *harness) eventTypes() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, e := range h.events {
		out = append(out, e.Type)
	}
	return out
}

func mon(key string) Monitor {
	return Monitor{Key: key, Name: "svc-" + key, Enable: true, Type: TypeTCP, Target: "127.0.0.1:1", Interval: 60, Timeout: 5, Retries: 2, Notify: true}
}

func TestStateMachineRetriesAndRecovery(t *testing.T) {
	h := newHarness(t, mon("a"))
	h.step("a", Result{OK: true})
	h.step("a", Result{Err: "refused"})
	if got := h.eventTypes(); len(got) != 0 {
		t.Fatalf("single failure must not alert: %v", got)
	}
	h.step("a", Result{Err: "refused"})
	h.step("a", Result{Err: "refused"})
	if got := fmt.Sprint(h.eventTypes()); got != "[uptime.down]" {
		t.Fatalf("after retries: %s", got)
	}
	h.step("a", Result{OK: true, Code: 200})
	if got := fmt.Sprint(h.eventTypes()); got != "[uptime.down uptime.up]" {
		t.Fatalf("recovery: %s", got)
	}
	st := h.e.status(&h.cfg.monitors[0], true, nil)
	if st.State != StateUp || st.Checks24h != 5 || st.Uptime24h == nil || *st.Uptime24h != 40 {
		t.Fatalf("status %+v uptime=%v", st, st.Uptime24h)
	}
	incs := h.e.incidentsOf("a", time.Time{}, time.Time{}, 10, nil)
	if len(incs) != 2 || incs[0].State != StateUp || !incs[1].Notified {
		t.Fatalf("incidents %+v", incs)
	}
	samples, _ := h.e.samplesOf("a", h.now.Add(-time.Hour), h.now, 100)
	if len(samples) != 5 || !samples[0].OK || samples[4].Code != 200 {
		t.Fatalf("samples %+v", samples)
	}
}

func TestNotifyDisabledRecordsOnly(t *testing.T) {
	m := mon("a")
	m.Notify = false
	m.Retries = 1
	h := newHarness(t, m)
	h.step("a", Result{Err: "x"})
	if len(h.eventTypes()) != 0 {
		t.Fatal("notify=false must not publish")
	}
	if incs := h.e.incidentsOf("a", time.Time{}, time.Time{}, 10, nil); len(incs) != 1 || incs[0].Notified {
		t.Fatalf("%+v", incs)
	}
}

func TestMaintenanceSuppressesAndNotifiesAfterWindow(t *testing.T) {
	m := mon("a")
	m.Retries = 1
	h := newHarness(t, m)
	h.step("a", Result{OK: true})
	// 窗口：从现在起 10 分钟，只针对 a
	start := h.now
	h.mu.Lock()
	h.cfg.windows = []Window{{Key: "w", Name: "升级", Enable: true, Monitors: []string{"a"}, Kind: WindowOnce,
		Start: start.Format(time.RFC3339), End: start.Add(10 * time.Minute).Format(time.RFC3339)}}
	h.mu.Unlock()
	h.step("a", Result{Err: "down for upgrade"})
	if len(h.eventTypes()) != 0 {
		t.Fatalf("alert during maintenance: %v", h.eventTypes())
	}
	incs := h.e.incidentsOf("a", time.Time{}, time.Time{}, 10, nil)
	if len(incs) != 1 || !incs[0].Suppressed || incs[0].Notified {
		t.Fatalf("incident %+v", incs)
	}
	samples, _ := h.e.samplesOf("a", start.Add(-time.Hour), h.now, 10)
	if !samples[len(samples)-1].M {
		t.Fatal("sample in window must be marked")
	}
	// 窗口结束时仍故障：补发一次
	h.step("a", Result{Err: "still down"})
	for h.now.Before(start.Add(10 * time.Minute)) {
		h.step("a", Result{Err: "still down"})
	}
	h.advance(time.Second)
	h.e.tick(context.Background())
	h.e.wg.Wait()
	if got := fmt.Sprint(h.eventTypes()); got != "[uptime.down]" {
		t.Fatalf("after window: %s", got)
	}
	h.mu.Lock()
	after := h.events[0].Fields["afterMaintenance"]
	h.mu.Unlock()
	if after != "1" {
		t.Fatal("missing afterMaintenance flag")
	}
	// 不会重复补发
	h.step("a", Result{Err: "still down"})
	if len(h.eventTypes()) != 1 {
		t.Fatalf("duplicate: %v", h.eventTypes())
	}
}

func TestMaintenanceRecoveredInsideWindowNoNotify(t *testing.T) {
	m := mon("a")
	m.Retries = 1
	h := newHarness(t, m)
	h.step("a", Result{OK: true})
	start := h.now
	h.mu.Lock()
	h.cfg.windows = []Window{{Key: "w", Name: "w", Enable: true, Kind: WindowOnce,
		Start: start.Format(time.RFC3339), End: start.Add(5 * time.Minute).Format(time.RFC3339)}}
	h.mu.Unlock()
	h.step("a", Result{Err: "x"})
	h.step("a", Result{OK: true})
	h.advance(5 * time.Minute)
	h.e.tick(context.Background())
	h.e.wg.Wait()
	if len(h.eventTypes()) != 0 {
		t.Fatalf("outage fully inside window should stay silent: %v", h.eventTypes())
	}
}

func TestConcurrencyLimit(t *testing.T) {
	var mons []Monitor
	for i := 0; i < 6; i++ {
		mons = append(mons, mon(fmt.Sprintf("m%d", i)))
	}
	h := newHarness(t, mons...)
	h.e.setConcurrency(2)
	var cur, peak atomic.Int32
	release := make(chan struct{})
	h.e.check = func(ctx context.Context, m Monitor) Result {
		n := cur.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		<-release
		cur.Add(-1)
		return Result{OK: true}
	}
	h.advance(time.Minute)
	h.e.tick(context.Background())
	time.Sleep(50 * time.Millisecond)
	if peak.Load() != 2 {
		t.Fatalf("peak %d", peak.Load())
	}
	// 并发满时不推迟计划：放行后下一节拍立即派发剩下的
	close(release)
	h.e.wg.Wait()
	for i := 0; i < 3; i++ {
		h.advance(time.Second)
		h.e.tick(context.Background())
		h.e.wg.Wait()
	}
	checked := 0
	for i := range mons {
		if st := h.e.status(&mons[i], true, nil); st.LastCheck != nil {
			checked++
		}
	}
	if checked != 6 || peak.Load() > 2 {
		t.Fatalf("checked=%d peak=%d", checked, peak.Load())
	}
}

func TestNoOverlapForSlowCheck(t *testing.T) {
	h := newHarness(t, mon("a"))
	var calls atomic.Int32
	release := make(chan struct{})
	h.e.check = func(ctx context.Context, m Monitor) Result {
		calls.Add(1)
		<-release
		return Result{OK: true}
	}
	h.advance(time.Minute)
	h.e.tick(context.Background())
	for i := 0; i < 5; i++ {
		h.advance(2 * time.Minute)
		h.e.tick(context.Background())
	}
	close(release)
	h.e.wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("overlapping checks: %d", calls.Load())
	}
}

func TestResetDiscardsInflightResult(t *testing.T) {
	h := newHarness(t, mon("a"))
	release := make(chan struct{})
	h.e.check = func(ctx context.Context, m Monitor) Result {
		<-release
		return Result{Err: "stale"}
	}
	h.advance(time.Minute)
	h.e.tick(context.Background())
	h.e.reset("a")
	close(release)
	h.e.wg.Wait()
	if st := h.e.status(&h.cfg.monitors[0], true, nil); st.LastCheck != nil || len(st.Recent) != 0 {
		t.Fatalf("stale result kept: %+v", st)
	}
}

func TestDisabledSettingsNoChecks(t *testing.T) {
	h := newHarness(t, mon("a"))
	h.cfg.settings.Enable = false
	var calls atomic.Int32
	h.e.check = func(ctx context.Context, m Monitor) Result {
		calls.Add(1)
		return Result{}
	}
	for i := 0; i < 5; i++ {
		h.advance(time.Minute)
		h.e.tick(context.Background())
	}
	h.e.wg.Wait()
	if calls.Load() != 0 {
		t.Fatal("checks ran while disabled")
	}
	if st := h.e.status(&h.cfg.monitors[0], false, nil); st.State != StateDisabled {
		t.Fatalf("state %s", st.State)
	}
}

func TestStopCancelsInflightWithoutRecordingFailure(t *testing.T) {
	h := newHarness(t, mon("a"))
	h.e.check = func(ctx context.Context, m Monitor) Result {
		<-ctx.Done()
		return Result{Err: "canceled"}
	}
	ctx, cancel := context.WithCancel(context.Background())
	h.advance(time.Minute)
	h.e.tick(ctx)
	cancel()
	h.e.wg.Wait()
	if incs := h.e.incidentsOf("", time.Time{}, time.Time{}, 10, nil); len(incs) != 0 {
		t.Fatalf("stop recorded as incident: %+v", incs)
	}
}

func TestRestoreKeepsNotifiedState(t *testing.T) {
	m := mon("a")
	m.Retries = 1
	h := newHarness(t, m)
	h.step("a", Result{Err: "x"})
	if len(h.eventTypes()) != 1 {
		t.Fatal("setup")
	}
	// 模拟重启：同一份存储上新建引擎
	h2 := newHarness(t, m)
	h2.e.samples, h2.e.incidents = h.e.samples, h.e.incidents
	h2.now = h.now
	h2.e.restore(map[string]bool{"a": true})
	h2.step("a", Result{Err: "x"})
	if len(h2.eventTypes()) != 0 {
		t.Fatalf("re-alerted after restart: %v", h2.eventTypes())
	}
	if st := h2.e.status(&m, true, nil); st.State != StateDown || len(st.Recent) != 2 {
		t.Fatalf("restored %+v", st)
	}
	h2.step("a", Result{OK: true})
	if fmt.Sprint(h2.eventTypes()) != "[uptime.up]" {
		t.Fatalf("recovery after restart: %v", h2.eventTypes())
	}
}

func TestWindowActiveAt(t *testing.T) {
	sh, _ := time.LoadLocation("Asia/Shanghai")
	at := func(s string) time.Time {
		tm, err := time.ParseInLocation("2006-01-02 15:04", s, sh)
		if err != nil {
			t.Fatal(err)
		}
		return tm
	}
	// 每天 23:30 起 90 分钟，跨午夜
	daily := Window{Enable: true, Kind: WindowDaily, Start: "23:30", Duration: 90}
	cases := map[string]bool{"2026-12-20 23:29": false, "2026-12-20 23:30": true, "2026-12-21 00:59": true, "2026-12-21 01:00": false}
	for s, want := range cases {
		if got := daily.activeAt(at(s), sh); got != want {
			t.Errorf("daily %s: got %v", s, got)
		}
	}
	// 每周日（0）02:00 起 60 分钟；2026-12-20 是周日
	weekly := Window{Enable: true, Kind: WindowWeekly, Start: "02:00", Duration: 60, Days: []int{0}}
	if !weekly.activeAt(at("2026-12-20 02:30"), sh) || weekly.activeAt(at("2026-12-21 02:30"), sh) {
		t.Error("weekly")
	}
	// 同一 UTC 时刻按实例时区判断：上海 02:30 = UTC 18:30（前一天）
	if !weekly.activeAt(at("2026-12-20 02:30").UTC(), sh) {
		t.Error("weekly must use instance zone")
	}
	if next := weekly.nextStart(at("2026-12-20 03:00"), sh); !next.Equal(at("2026-12-27 02:00")) {
		t.Errorf("next %v", next)
	}
	disabled := daily
	disabled.Enable = false
	if disabled.activeAt(at("2026-12-20 23:45"), sh) {
		t.Error("disabled window active")
	}
}

func TestValidate(t *testing.T) {
	bad := []Monitor{
		{Name: "", Type: TypeTCP, Target: "a:1"},
		{Name: "x", Type: TypeTCP, Target: "nohost"},
		{Name: "x", Type: TypeHTTP, Target: "ftp://a"},
		{Name: "x", Type: TypeHTTP, Target: "http://a", ExpectStatus: "abc"},
		{Name: "x", Type: TypeHTTP, Target: "http://a", Method: "HEAD", Keyword: "ok"},
		{Name: "x", Type: TypeTCP, Target: "a:1", Interval: 10, Timeout: 10},
		{Name: "x", Type: TypeTCP, Target: "a:1", Interval: 5},
		{Name: "x", Type: "dns", Target: "a"},
		{Name: "x", Type: TypeICMP, Target: "a b"},
	}
	for i, m := range bad {
		if err := m.Validate(); err == nil {
			t.Errorf("case %d accepted: %+v", i, m)
		}
	}
	good := Monitor{Name: " web ", Type: "HTTP", Target: "https://example.com/health"}
	if err := good.Validate(); err != nil || good.Method != "GET" || good.ExpectStatus != defaultExpectStatus || good.Interval != defaultInterval {
		t.Fatalf("%v %+v", err, good)
	}
	icmp6 := Monitor{Name: "v6", Type: TypeICMP, Target: "2001:db8::1", IgnoreTLS: true}
	if err := icmp6.Validate(); err != nil || icmp6.IgnoreTLS {
		t.Fatalf("%v %+v", err, icmp6)
	}
	w := Window{Name: "w", Kind: WindowWeekly, Start: "25:00", Duration: 10, Days: []int{1}}
	if w.Validate() == nil {
		t.Error("bad clock accepted")
	}
	w = Window{Name: "w", Kind: WindowOnce, Start: "2026-12-20T10:00:00+08:00", End: "2026-12-20T09:00:00+08:00"}
	if w.Validate() == nil {
		t.Error("end before start accepted")
	}
	s := Settings{Concurrency: 99}
	if s.validate() == nil {
		t.Error("concurrency cap")
	}
}

func TestHTTPCheckStatusKeywordTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte("hello healthy world"))
		case "/err":
			w.WriteHeader(503)
		case "/slow":
			time.Sleep(3 * time.Second)
		}
	}))
	defer srv.Close()
	run := func(path, kw string, timeout int) Result {
		m := Monitor{Name: "x", Type: TypeHTTP, Target: srv.URL + path, Keyword: kw, Timeout: timeout, Interval: 60}
		if err := m.Validate(); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), m.timeout())
		defer cancel()
		return defaultCheck(ctx, m)
	}
	if r := run("/ok", "healthy", 5); !r.OK || r.Code != 200 {
		t.Fatalf("ok: %+v", r)
	}
	if r := run("/ok", "missing", 5); r.OK || !strings.Contains(r.Err, "关键词") {
		t.Fatalf("keyword: %+v", r)
	}
	if r := run("/err", "", 5); r.OK || r.Code != 503 {
		t.Fatalf("status: %+v", r)
	}
	start := time.Now()
	if r := run("/slow", "", 1); r.OK || !strings.Contains(r.Err, "超时") {
		t.Fatalf("timeout: %+v", r)
	}
	if d := time.Since(start); d > 2500*time.Millisecond {
		t.Fatalf("timeout not enforced: %v", d)
	}
}

// lateCtx 模拟截止时间已到、ctx 自己的定时器还没触发的瞬间。
type lateCtx struct{ context.Context }

func (lateCtx) Deadline() (time.Time, bool) { return time.Now().Add(-time.Millisecond), true }

// 底层先于 ctx 报告超时时，原因仍显示为超时；没到截止时间的失败保留原来的原因。
func TestCheckTimeoutReason(t *testing.T) {
	// 未知类型必定立即失败，不依赖网络时序
	if r := defaultCheck(lateCtx{context.Background()}, Monitor{Type: "x", Timeout: 3}); r.OK || r.Err != "超时（3 秒）" {
		t.Errorf("已到截止时间的失败应显示超时: %+v", r)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if r := defaultCheck(ctx, Monitor{Type: "x", Timeout: 3}); r.OK || r.Err != "unsupported type" {
		t.Errorf("没到截止时间时应保留原因: %+v", r)
	}
	if timedOut(context.Background()) {
		t.Error("没有截止时间的 ctx 不应视为超时")
	}
}

// TLS 握手与等待响应头都不会超出设定的超时，并统一显示为超时。
func TestHTTPCheckStalledServer(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	// 不 Accept：连接由内核建立，之后不会有任何响应。并行子测试在本函数返回后才运行，用 Cleanup 关闭
	t.Cleanup(func() { _ = ln.Close() })
	for _, scheme := range []string{"http", "https"} {
		t.Run(scheme, func(t *testing.T) {
			t.Parallel()
			m := Monitor{Type: TypeHTTP, Method: "GET", Target: scheme + "://" + ln.Addr().String(), Timeout: 1}
			ctx, cancel := context.WithTimeout(context.Background(), m.timeout())
			defer cancel()
			if r := defaultCheck(ctx, m); r.OK || r.Err != "超时（1 秒）" || r.Ms > 2500 {
				t.Errorf("应在 1 秒左右显示超时: %+v", r)
			}
		})
	}
}

func TestTCPCheck(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	m := Monitor{Name: "x", Type: TypeTCP, Target: addr, Timeout: 2, Interval: 60}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if r := defaultCheck(ctx, m); !r.OK {
		t.Fatalf("%+v", r)
	}
	ln.Close()
	if r := defaultCheck(ctx, m); r.OK {
		t.Fatal("closed port reported up")
	}
}

func TestDisplayTargetStripsCredentials(t *testing.T) {
	m := Monitor{Type: TypeHTTP, Target: "https://user:pass@example.com/h?token=abc"}
	if got := displayTarget(m); got != "https://example.com/h" {
		t.Fatalf("%s", got)
	}
	ev := (&engine{}).eventFor(m, StateDown, "x", false)
	if strings.Contains(ev.Message, "pass") || strings.Contains(ev.Message, "token") {
		t.Fatalf("leak: %s", ev.Message)
	}
}

func TestTimelineEntries(t *testing.T) {
	m := mon("a")
	m.Retries = 1
	h := newHarness(t, m, mon("b"))
	mod := &Module{eng: h.e}
	h.step("a", Result{Err: "x"})
	q := timeline.Query{Module: ID, Object: "monitors/a", From: h.now.Add(-time.Hour), To: h.now.Add(time.Hour), Limit: 10}
	got := mod.TimelineEntries(q)
	if len(got) != 1 || got[0].Kind != timeline.KindUptime || got[0].Object.ID != "monitors/a" || got[0].Level != events.LevelError {
		t.Fatalf("%+v", got)
	}
	q.Object = "monitors/b"
	if len(mod.TimelineEntries(q)) != 0 {
		t.Fatal("object filter")
	}
	q.Module = "webservice"
	q.Object = ""
	if mod.TimelineEntries(q) != nil {
		t.Fatal("module filter")
	}
}

// 检查间隔短于 1 分钟时，24 小时可用率仍覆盖完整 24 小时（按分钟桶聚合），维护窗口内采样不计入。
func TestUptime24hCoversFullDayAtShortInterval(t *testing.T) {
	st := &monState{}
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	start := now.Add(-24*time.Hour + time.Minute)
	n, bad := 0, 0
	for ts := start; !ts.After(now); ts = ts.Add(10 * time.Second) {
		// 最早 1 小时全部失败，用来确认早期采样仍在窗口内
		ok := ts.After(start.Add(time.Hour))
		st.push(Sample{T: ts, OK: ok})
		n++
		if !ok {
			bad++
		}
	}
	st.push(Sample{T: now, OK: false, M: true})
	ok, total := st.uptime24h(now)
	if total != n || ok != n-bad {
		t.Fatalf("uptime24h = %d/%d, want %d/%d", ok, total, n-bad, n)
	}
	if len(st.ring) != recentSize {
		t.Fatalf("recent ring %d", len(st.ring))
	}
	// 一天后旧桶全部过期
	if ok, total := st.uptime24h(now.Add(25 * time.Hour)); ok != 0 || total != 0 {
		t.Fatalf("stale buckets counted: %d/%d", ok, total)
	}
}

// 重启恢复时不为已删除的监控重建内存状态。
func TestRestoreSkipsDeletedMonitors(t *testing.T) {
	h := newHarness(t, mon("a"), mon("b"))
	h.step("a", Result{OK: true})
	h.step("b", Result{OK: true})
	h2 := newHarness(t, mon("a"))
	h2.e.samples, h2.e.incidents = h.e.samples, h.e.incidents
	h2.now = h.now
	h2.e.restore(map[string]bool{"a": true})
	if _, ok := h2.e.states["b"]; ok {
		t.Fatal("deleted monitor b restored into memory")
	}
	if _, ok := h2.e.states["a"]; !ok {
		t.Fatal("monitor a not restored")
	}
}

// 按对象与截止时间过滤在计数前完成，其他监控的大量记录不会挤掉目标监控。
func TestIncidentsFilterBeforeLimit(t *testing.T) {
	h := newHarness(t, mon("a"))
	base := h.now
	h.e.recordIncident(Incident{Time: base.Add(-time.Hour), Monitor: "a", Name: "a", State: StateDown})
	for i := 0; i < 20; i++ {
		h.e.recordIncident(Incident{Time: base.Add(time.Duration(i) * time.Second), Monitor: "b", Name: "b", State: StateDown})
	}
	got := h.e.incidentsOf("", time.Time{}, time.Time{}, 2, func(inc Incident) bool { return inc.Monitor == "a" })
	if len(got) != 1 || got[0].Monitor != "a" {
		t.Fatalf("got %+v", got)
	}
	if got := h.e.incidentsOf("", time.Time{}, base.Add(-time.Minute), 5, nil); len(got) != 1 || got[0].Monitor != "a" {
		t.Fatalf("until filter: %+v", got)
	}
}

// 立即检查与测试接口都只允许登录会话，API 令牌一律 403。
func TestCheckNowAndTestRejectTokens(t *testing.T) {
	m := &Module{}
	ctx := auth.WithScopeCheck(context.Background(), func(string) bool { return true })
	for name, h := range map[string]http.HandlerFunc{"check": m.handleCheckNow, "test": m.handleTest} {
		req := httptest.NewRequest(http.MethodPost, "/monitors/a/check", strings.NewReader("{}")).WithContext(ctx)
		req.SetPathValue("key", "a")
		rec := httptest.NewRecorder()
		h(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s with token: %d", name, rec.Code)
		}
	}
}

// API 令牌不能决定检查什么：不能新建、复制监控或改动目标相关字段；其余字段与启停不受影响，登录会话不受限制。
func TestTokenCannotSetTarget(t *testing.T) {
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := New()
	if err := m.Init(module.Env{Store: st, Logs: logbuf.New(50, nil)}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	m.Routes(routeFunc(func(p string, h http.HandlerFunc) { mux.HandleFunc(p, h) }))
	do := func(token bool, method, path string, body any) (int, Monitor) {
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if token {
			req = req.WithContext(auth.WithScopeCheck(req.Context(), func(string) bool { return true }))
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		var out Monitor
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	base := Monitor{Name: "a", Type: TypeHTTP, Target: "http://10.0.0.1/", Keyword: "ok"}
	if code, _ := do(true, "POST", "/monitors", base); code != http.StatusForbidden {
		t.Fatalf("令牌新建应返回 403: %d", code)
	}
	code, saved := do(false, "POST", "/monitors", base)
	if code != http.StatusOK {
		t.Fatalf("登录会话新建失败: %d", code)
	}
	path := "/monitors/" + saved.Key
	if code, _ := do(true, "POST", path+"/copy", saved); code != http.StatusForbidden {
		t.Errorf("令牌复制应返回 403: %d", code)
	}
	for name, change := range map[string]func(*Monitor){
		"type":         func(x *Monitor) { x.Type, x.Target = TypeTCP, "10.0.0.1:80" },
		"target":       func(x *Monitor) { x.Target = "http://10.0.0.2/" },
		"method":       func(x *Monitor) { x.Method, x.Keyword = "HEAD", "" },
		"expectStatus": func(x *Monitor) { x.ExpectStatus = "500" },
		"keyword":      func(x *Monitor) { x.Keyword = "secret" },
		"ignoreTLS":    func(x *Monitor) { x.IgnoreTLS = true },
	} {
		x := saved
		change(&x)
		if code, _ := do(true, "PUT", path, x); code != http.StatusForbidden {
			t.Errorf("令牌改动 %s 应返回 403: %d", name, code)
		}
	}
	x := saved
	x.Name, x.Interval, x.Notify, x.Remark = "b", 300, true, "r"
	if code, got := do(true, "PUT", path, x); code != http.StatusOK || got.Name != "b" || got.Interval != 300 {
		t.Errorf("令牌应可修改其余字段: %d %+v", code, got)
	}
	if code, _ := do(true, "PUT", path+"/enable", map[string]bool{"enable": true}); code != http.StatusOK {
		t.Errorf("令牌应可启用监控: %d", code)
	}
	x.Target = "http://10.0.0.2/"
	if code, got := do(false, "PUT", path, x); code != http.StatusOK || got.Target != x.Target {
		t.Errorf("登录会话应可修改目标: %d %+v", code, got)
	}
}

type routeFunc func(string, http.HandlerFunc)

func (f routeFunc) HandleFunc(p string, h http.HandlerFunc) { f(p, h) }

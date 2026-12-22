package uptime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/url"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/jsonlstore"
	"github.com/wangwanjie/gately/internal/logbuf"
)

// 监控状态
const (
	StateUp       = "up"
	StateDown     = "down"
	StatePending  = "pending"
	StatePaused   = "paused"
	StateDisabled = "disabled"
)

// recentSize 为每个监控在内存中保留、列表接口返回的最近采样数（迷你状态条）。
const recentSize = 60

// dayMinutes 为 24 小时可用率的分钟计数桶数：按分钟聚合，任意检查间隔都覆盖完整 24 小时且内存固定。
const dayMinutes = 1440

// minuteBucket 是某一分钟内（不计维护窗口）的采样计数。
type minuteBucket struct {
	min       int64
	ok, total uint16
}

// tickInterval 为调度循环的节拍。
const tickInterval = time.Second

// maxFirstDelay 为启动或新增监控后首次检查的最大错开延迟，避免全部监控在同一秒发起。
const maxFirstDelay = 30 * time.Second

// Sample 是一次采样记录（落盘与接口共用）。
type Sample struct {
	T    time.Time `json:"t"`
	K    string    `json:"k,omitempty"`
	OK   bool      `json:"ok"`
	Ms   int64     `json:"ms"`
	Code int       `json:"code,omitempty"`
	Err  string    `json:"err,omitempty"`
	// M 表示采样时处于维护窗口
	M bool `json:"m,omitempty"`
}

// Incident 是一次状态变化（故障或恢复）。
type Incident struct {
	Time    time.Time `json:"time"`
	Monitor string    `json:"monitor"`
	Name    string    `json:"name"`
	State   string    `json:"state"`
	Reason  string    `json:"reason,omitempty"`
	// Suppressed 表示处于维护窗口，未发送告警；Notified 表示已发布告警事件
	Suppressed bool `json:"suppressed,omitempty"`
	Notified   bool `json:"notified,omitempty"`
	// AfterMaintenance 表示这是维护窗口结束后补发的通知
	AfterMaintenance bool `json:"afterMaintenance,omitempty"`
}

// monState 是一个监控的运行状态，由 engine.mu 保护。
type monState struct {
	state     string
	since     time.Time
	fails     int
	last      Result
	lastCheck time.Time
	running   bool
	next      time.Time
	// ring 为最近 recentSize 条采样；buckets 按分钟累计最近 24 小时的采样，用于可用率
	ring    []Sample
	buckets [dayMinutes]minuteBucket
	// notified 为最近一次已发出告警的状态（"" 表示从未通知），维护窗口结束后据此判断是否补发
	notified string
	// maint 为上一个节拍时是否处于维护窗口
	maint bool
	// gen 在配置变化、删除时递增，进行中的检查结果若与之不符即丢弃
	gen int
}

func (s *monState) push(sm Sample) {
	if len(s.ring) >= recentSize {
		copy(s.ring, s.ring[1:])
		s.ring = s.ring[:recentSize-1]
	}
	s.ring = append(s.ring, sm)
	// 维护窗口内的采样不计入可用率
	if sm.M {
		return
	}
	minute := sm.T.Unix() / 60
	b := &s.buckets[minute%dayMinutes]
	if b.min != minute {
		*b = minuteBucket{min: minute}
	}
	if b.total < ^uint16(0) {
		b.total++
		if sm.OK {
			b.ok++
		}
	}
}

// uptime24h 汇总最近 24 小时（含当前分钟）的分钟桶，返回正常采样数与总采样数。
func (s *monState) uptime24h(now time.Time) (ok, total int) {
	cut := now.Unix()/60 - dayMinutes
	for i := range s.buckets {
		b := &s.buckets[i]
		if b.total == 0 || b.min <= cut {
			continue
		}
		ok += int(b.ok)
		total += int(b.total)
	}
	return ok, total
}

// snapshot 是调度时读取的配置快照。
type snapshot struct {
	settings Settings
	monitors []Monitor
	windows  []Window
}

// engine 负责调度检查、维护状态并记录采样与状态变化。
type engine struct {
	mu     sync.Mutex
	states map[string]*monState
	// sem 限制同时进行的检查数；修改并发数时整体替换，进行中的检查归还到自己取得的那个通道
	sem chan struct{}
	wg  sync.WaitGroup
	// 以下为注入的依赖，测试中替换
	check   Checker
	now     func() time.Time
	loc     func() *time.Location
	publish func(events.Event)
	config  func() snapshot
	log     *logbuf.Logger
	// samples 保存采样，incidents 保存状态变化；均可为 nil（测试或初始化失败）
	samples   *jsonlstore.Store
	incidents *jsonlstore.Store
	// wake 在配置变化时收到信号：没有需要调度的监控时调度循环停表等待它，空闲时不再每秒唤醒一次
	wake chan struct{}
}

func newEngine(config func() snapshot) *engine {
	return &engine{
		wake:    make(chan struct{}, 1),
		states:  map[string]*monState{},
		sem:     make(chan struct{}, defaultConcurrency),
		check:   defaultCheck,
		now:     time.Now,
		loc:     func() *time.Location { return time.Local },
		publish: events.Publish,
		config:  config,
	}
}

// setConcurrency 修改并发上限。
func (e *engine) setConcurrency(n int) {
	if n <= 0 {
		n = defaultConcurrency
	}
	e.mu.Lock()
	if cap(e.sem) != n {
		e.sem = make(chan struct{}, n)
	}
	e.mu.Unlock()
}

// firstDelay 按 key 计算首次检查的错开延迟（确定性，便于测试），不超过间隔与 maxFirstDelay。
func firstDelay(key string, interval time.Duration) time.Duration {
	limit := min(interval, maxFirstDelay)
	if limit <= 0 {
		return 0
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return time.Duration(h.Sum32()%uint32(limit/time.Millisecond)) * time.Millisecond
}

// stateLocked 返回监控的状态，不存在时创建。
func (e *engine) stateLocked(key string, interval time.Duration, now time.Time) *monState {
	st := e.states[key]
	if st == nil {
		st = &monState{state: StatePending, since: now, next: now.Add(firstDelay(key, interval))}
		e.states[key] = st
	}
	return st
}

// kick 通知调度循环配置已变化；不阻塞，已有未处理的信号时合并为一个。
func (e *engine) kick() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

// reset 在监控配置变化后调用（新增、修改、启停）：清零连续计数并尽快重新检查，丢弃进行中的旧结果；
// 保留历史采样与已通知状态。同时唤醒停表等待中的调度循环。
func (e *engine) reset(key string) {
	defer e.kick()
	e.mu.Lock()
	defer e.mu.Unlock()
	st := e.states[key]
	if st == nil {
		return
	}
	st.gen++
	st.running = false
	st.fails = 0
	st.next = e.now()
}

// remove 在监控删除后调用。
func (e *engine) remove(key string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.states, key)
}

// tick 执行一个调度节拍：派发到期的检查，并处理维护窗口结束后的补发通知。
// 返回 false 表示没有需要调度的监控（未开启监控，或没有启用的监控），调度循环可以停表等待配置变化。
func (e *engine) tick(ctx context.Context) bool {
	snap := e.config()
	if !snap.settings.Enable {
		return false
	}
	active := false
	now := e.now()
	loc := e.loc()
	var late []func()
	e.mu.Lock()
	sem := e.sem
	for i := range snap.monitors {
		m := snap.monitors[i]
		if !m.Enable {
			continue
		}
		active = true
		st := e.stateLocked(m.Key, m.interval(), now)
		maint := inMaintenance(snap.windows, m.Key, now, loc)
		if st.maint && !maint {
			if f := e.afterMaintenanceLocked(m, st, now); f != nil {
				late = append(late, f)
			}
		}
		st.maint = maint
		if st.running || now.Before(st.next) {
			continue
		}
		select {
		case sem <- struct{}{}:
		default:
			// 并发已满：本节拍不派发，下一节拍再试（不推迟计划时间，等到空位后立即检查）
			continue
		}
		st.running = true
		st.next = now.Add(m.interval())
		gen := st.gen
		e.wg.Add(1)
		go e.run(ctx, m, gen, sem)
	}
	e.mu.Unlock()
	for _, f := range late {
		f()
	}
	return active
}

// run 执行一次检查并处理结果。
func (e *engine) run(ctx context.Context, m Monitor, gen int, sem chan struct{}) {
	defer e.wg.Done()
	defer func() { <-sem }()
	cctx, cancel := context.WithTimeout(ctx, m.timeout())
	res := e.check(cctx, m)
	cancel()
	if ctx.Err() != nil {
		// 模块停止：丢弃结果，不把停止时的中断当作故障
		e.mu.Lock()
		if st := e.states[m.Key]; st != nil && st.gen == gen {
			st.running = false
		}
		e.mu.Unlock()
		return
	}
	e.finish(m, gen, res)
}

// finish 记录一次检查结果并在状态变化时发布告警（维护窗口内只记录不发布）。
func (e *engine) finish(m Monitor, gen int, res Result) {
	snap := e.config()
	now := e.now()
	maint := inMaintenance(snap.windows, m.Key, now, e.loc())
	sm := Sample{T: now, K: m.Key, OK: res.OK, Ms: res.Ms, Code: res.Code, Err: res.Err, M: maint}
	e.mu.Lock()
	st := e.states[m.Key]
	if st == nil || st.gen != gen {
		// 检查期间监控被修改或删除：结果作废
		e.mu.Unlock()
		return
	}
	st.running = false
	st.last, st.lastCheck = res, now
	st.push(sm)
	prev := st.state
	next := prev
	if res.OK {
		st.fails = 0
		next = StateUp
	} else {
		st.fails++
		if st.fails >= m.Retries {
			next = StateDown
		}
	}
	var inc *Incident
	var ev *events.Event
	if next != prev {
		st.state, st.since = next, now
		// 首次检查成功（pending → up）只是建立基线，不算恢复
		if next == StateDown || prev == StateDown {
			inc = &Incident{Time: now, Monitor: m.Key, Name: m.Name, State: next, Reason: reasonOf(res)}
			switch {
			case maint:
				inc.Suppressed = true
			case m.Notify:
				inc.Notified = true
				st.notified = next
				ev = e.eventFor(m, next, inc.Reason, false)
			}
		}
	}
	e.mu.Unlock()
	if e.samples != nil {
		_ = e.samples.Append(sm)
	}
	if inc != nil {
		e.recordIncident(*inc)
	}
	if ev != nil {
		e.publish(*ev)
	}
}

// afterMaintenanceLocked 在维护窗口结束时调用：当前状态与上次通知的状态不同时补发一次通知。返回在释放锁后执行的函数。
func (e *engine) afterMaintenanceLocked(m Monitor, st *monState, now time.Time) func() {
	if !m.Notify {
		return nil
	}
	need := (st.state == StateDown && st.notified != StateDown) || (st.state == StateUp && st.notified == StateDown)
	if !need {
		return nil
	}
	st.notified = st.state
	reason := reasonOf(st.last)
	inc := Incident{Time: now, Monitor: m.Key, Name: m.Name, State: st.state, Reason: reason, Notified: true, AfterMaintenance: true}
	ev := e.eventFor(m, st.state, reason, true)
	return func() {
		e.recordIncident(inc)
		e.publish(*ev)
	}
}

func (e *engine) recordIncident(inc Incident) {
	if e.incidents != nil {
		_ = e.incidents.Append(inc)
	}
	if e.log == nil {
		return
	}
	// 附带监控项 key，监控项改名后仍能找到它的日志
	log := e.log.With(logbuf.Fields{logbuf.FieldObj: inc.Monitor})
	switch {
	case inc.State == StateDown && inc.Suppressed:
		log.Warnf("%s 故障（维护窗口内，未通知）：%s", inc.Name, inc.Reason)
	case inc.State == StateDown:
		log.Warnf("%s 故障：%s", inc.Name, inc.Reason)
	case inc.Suppressed:
		log.Infof("%s 已恢复（维护窗口内，未通知）", inc.Name)
	default:
		log.Infof("%s 已恢复", inc.Name)
	}
}

func reasonOf(r Result) string {
	if r.OK {
		if r.Code != 0 {
			return fmt.Sprintf("状态码 %d，耗时 %d ms", r.Code, r.Ms)
		}
		return fmt.Sprintf("耗时 %d ms", r.Ms)
	}
	return r.Err
}

// displayTarget 去掉目标地址里的用户名、密码与查询串（常带令牌），用于事件与通知。
func displayTarget(m Monitor) string {
	if m.Type != TypeHTTP {
		return m.Target
	}
	u, err := url.Parse(m.Target)
	if err != nil {
		return ""
	}
	u.User, u.RawQuery, u.ForceQuery = nil, "", false
	return u.String()
}

// eventFor 生成告警事件。
func (e *engine) eventFor(m Monitor, state, reason string, after bool) *events.Event {
	f := map[string]string{"monitor": m.Key, "name": m.Name, "target": displayTarget(m), "reason": reason}
	if after {
		f["afterMaintenance"] = "1"
	}
	if state == StateDown {
		return &events.Event{Type: events.UptimeDown, Source: "可用性监控", Level: events.LevelError,
			Title: fmt.Sprintf("目标故障：%s", m.Name), Message: fmt.Sprintf("%s（%s）检查失败：%s", m.Name, displayTarget(m), reason), Fields: f}
	}
	return &events.Event{Type: events.UptimeUp, Source: "可用性监控", Level: events.LevelInfo,
		Title: fmt.Sprintf("目标恢复：%s", m.Name), Message: fmt.Sprintf("%s（%s）已恢复：%s", m.Name, displayTarget(m), reason), Fields: f}
}

// loop 是调度循环，ctx 取消后等待进行中的检查结束再返回。
// 没有需要调度的监控时停表，等配置变化（kick）再恢复，空闲实例不必每秒唤醒一次。
func (e *engine) loop(ctx context.Context, done chan struct{}) {
	defer close(done)
	t := time.NewTicker(tickInterval)
	defer t.Stop()
	for {
		if !e.tick(ctx) {
			t.Stop()
			select {
			case <-ctx.Done():
				e.wg.Wait()
				return
			case <-e.wake:
			}
			t.Reset(tickInterval)
			continue
		}
		select {
		case <-ctx.Done():
			e.wg.Wait()
			return
		case <-t.C:
		case <-e.wake:
		}
	}
}

// Status 是一个监控的运行状态（列表接口输出）。
type Status struct {
	State     string     `json:"state"`
	Since     *time.Time `json:"since"`
	LastCheck *time.Time `json:"lastCheck"`
	LatencyMs int64      `json:"latencyMs"`
	LastCode  int        `json:"lastCode,omitempty"`
	LastError string     `json:"lastError,omitempty"`
	// Uptime24h 为最近 24 小时（不计维护窗口内的采样）正常的百分比，没有采样时为 null
	Uptime24h   *float64 `json:"uptime24h"`
	Checks24h   int      `json:"checks24h"`
	Maintenance bool     `json:"maintenance"`
	Recent      []Sample `json:"recent"`
}

// status 返回监控的运行状态。
func (e *engine) status(m *Monitor, enabled bool, windows []Window) Status {
	now := e.now()
	out := Status{State: StatePending, Recent: []Sample{}, Maintenance: inMaintenance(windows, m.Key, now, e.loc())}
	e.mu.Lock()
	defer e.mu.Unlock()
	st := e.states[m.Key]
	if st != nil {
		out.State = st.state
		if !st.since.IsZero() {
			t := st.since
			out.Since = &t
		}
		if !st.lastCheck.IsZero() {
			t := st.lastCheck
			out.LastCheck = &t
			out.LatencyMs, out.LastCode, out.LastError = st.last.Ms, st.last.Code, st.last.Err
		}
		ok, total := st.uptime24h(now)
		out.Checks24h = total
		if total > 0 {
			v := float64(ok) * 100 / float64(total)
			out.Uptime24h = &v
		}
		from := max(0, len(st.ring)-recentSize)
		for _, s := range st.ring[from:] {
			s.K = ""
			out.Recent = append(out.Recent, s)
		}
	}
	switch {
	case !enabled:
		out.State = StateDisabled
	case !m.Enable:
		out.State = StatePaused
	}
	return out
}

// restore 在启动时从落盘记录恢复最近 24 小时的采样与每个监控最后的状态，重启后不会对仍在故障的目标重复告警。
// keep 为当前配置中的监控 key，已删除监控的历史只留在磁盘上，不在内存中重建状态。
func (e *engine) restore(keep map[string]bool) {
	now := e.now()
	since := now.Add(-24 * time.Hour)
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.incidents != nil {
		_ = e.incidents.ScanForward(time.Time{}, func(line []byte) error {
			var inc Incident
			if json.Unmarshal(line, &inc) != nil || inc.Monitor == "" || !keep[inc.Monitor] {
				return nil
			}
			st := e.states[inc.Monitor]
			if st == nil {
				st = &monState{next: now}
				e.states[inc.Monitor] = st
			}
			st.state, st.since = inc.State, inc.Time
			if inc.Notified {
				st.notified = inc.State
			}
			return nil
		})
	}
	if e.samples != nil {
		_ = e.samples.ScanForward(since, func(line []byte) error {
			var s Sample
			if json.Unmarshal(line, &s) != nil || s.K == "" || !keep[s.K] || s.T.Before(since) {
				return nil
			}
			st := e.states[s.K]
			if st == nil {
				st = &monState{state: StatePending, since: now, next: now}
				e.states[s.K] = st
			}
			st.push(s)
			st.last = Result{OK: s.OK, Ms: s.Ms, Code: s.Code, Err: s.Err}
			st.lastCheck = s.T
			return nil
		})
	}
	// 恢复的状态按各自 key 错开首次检查，避免重启后同时发起
	for k, st := range e.states {
		if st.state == "" {
			st.state = StatePending
		}
		st.next = now.Add(firstDelay(k, maxFirstDelay))
	}
}

// samplesOf 返回监控在时间范围内的采样（按时间升序），超出 limit 时只保留最新的 limit 条。
func (e *engine) samplesOf(key string, from, to time.Time, limit int) ([]Sample, bool) {
	var out []Sample
	truncated := false
	if e.samples == nil {
		return []Sample{}, false
	}
	// 采样按 json.Marshal 落盘，先按 "k":<key> 的字节预筛，避免把其他监控的采样逐行完整解析
	kb, _ := json.Marshal(key)
	needle := append([]byte(`"k":`), kb...)
	_ = e.samples.Scan(from, func(line []byte) error {
		if !bytes.Contains(line, needle) {
			return nil
		}
		var s Sample
		if json.Unmarshal(line, &s) != nil || s.K != key {
			return nil
		}
		if s.T.Before(from) || s.T.After(to) {
			return nil
		}
		if len(out) >= limit {
			truncated = true
			return jsonlstore.ErrStop
		}
		s.K = ""
		out = append(out, s)
		return nil
	})
	// Scan 从新到旧，翻转为升序
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	if out == nil {
		out = []Sample{}
	}
	return out, truncated
}

// incidentsOf 返回最近的状态变化（新到旧），monitor 为空表示全部；until 非零时跳过晚于它的记录，
// match 非空时只保留它接受的记录。过滤在计数之前完成，其他监控的大量记录不会占满 limit。
func (e *engine) incidentsOf(monitor string, since, until time.Time, limit int, match func(Incident) bool) []Incident {
	out := []Incident{}
	if e.incidents == nil {
		return out
	}
	_ = e.incidents.Scan(since, func(line []byte) error {
		var inc Incident
		if json.Unmarshal(line, &inc) != nil {
			return nil
		}
		if (monitor != "" && inc.Monitor != monitor) || (!since.IsZero() && inc.Time.Before(since)) {
			return nil
		}
		if (!until.IsZero() && inc.Time.After(until)) || (match != nil && !match(inc)) {
			return nil
		}
		out = append(out, inc)
		if len(out) >= limit {
			return jsonlstore.ErrStop
		}
		return nil
	})
	return out
}

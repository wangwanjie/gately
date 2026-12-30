// Package uptime 是可用性监控模块：按计划检查 HTTP、TCP、ICMP 目标，记录采样与故障/恢复，
// 状态变化经事件总线交给通知中心推送；维护窗口期间照常采样但不发送告警。
//
// 模块默认关闭采样（settings.enable 为 false）。检查有并发、单次超时与间隔下限，采样记录按天分片保存在
// 配置目录的 uptime/ 下，受保留天数与总大小上限约束。通知中心没有编译进来或已关闭时，状态变化只记录在时间线中。
package uptime

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/jsonlstore"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/systz"
	"github.com/wangwanjie/gately/internal/timeline"
)

// ID 是模块标识。
const ID = "uptime"

// dataDir 是采样与状态变化记录所在的子目录。
const dataDir = "uptime"

// incidentsMaxBytes 为状态变化记录的总大小上限；保留天数取采样保留天数与 30 天中的较大者。
const incidentsMaxBytes = 4 << 20

// Module 是可用性监控模块。
type Module struct {
	mu     sync.Mutex
	store  *config.Store
	logs   *logbuf.Buffer
	cfg    fileConfig
	eng    *engine
	cancel context.CancelFunc
	done   chan struct{}
}

// New 创建模块。
func New() *Module {
	m := &Module{}
	m.eng = newEngine(m.snapshot)
	return m
}

// snapshot 返回配置副本，供调度协程在不持有模块锁的情况下使用。
func (m *Module) snapshot() snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return snapshot{settings: m.cfg.Settings, monitors: slices.Clone(m.cfg.Monitors), windows: slices.Clone(m.cfg.Windows)}
}

// ID 实现 module.Module。
func (m *Module) ID() string { return ID }

// Title 实现 module.Module。
func (m *Module) Title() string { return "可用性监控" }

// Init 实现 module.Module。
func (m *Module) Init(env module.Env) error {
	m.store, m.logs = env.Store, env.Logs
	m.eng.log = m.logs.Logger("可用性监控")
	if _, err := m.store.Load(ID, &m.cfg); err != nil {
		return err
	}
	m.cfg.Settings.fillDefaults()
	for i := range m.cfg.Monitors {
		m.cfg.Monitors[i].fillDefaults()
	}
	dir := filepath.Join(m.store.Dir(), dataDir)
	samples, err := jsonlstore.Open(dir, "samples", m.sampleOptions())
	if err != nil {
		return err
	}
	incidents, err := jsonlstore.Open(dir, "incidents", m.incidentOptions())
	if err != nil {
		return err
	}
	m.eng.samples, m.eng.incidents = samples, incidents
	m.eng.setConcurrency(m.cfg.Settings.Concurrency)
	keep := make(map[string]bool, len(m.cfg.Monitors))
	for _, mon := range m.cfg.Monitors {
		keep[mon.Key] = true
	}
	m.eng.restore(keep)
	return nil
}

func (m *Module) sampleOptions() jsonlstore.Options {
	s := m.cfg.Settings
	return jsonlstore.Options{MaxDays: s.RetentionDays, MaxBytes: int64(s.MaxStorageMB) << 20}
}

func (m *Module) incidentOptions() jsonlstore.Options {
	return jsonlstore.Options{MaxDays: max(m.cfg.Settings.RetentionDays, 30), MaxBytes: incidentsMaxBytes}
}

// Start 实现 module.Module：启动调度循环（采样开关关闭时循环空转，不发起任何检查）。
func (m *Module) Start(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cancel != nil {
		return nil
	}
	ctx, m.cancel = context.WithCancel(ctx)
	m.done = make(chan struct{})
	go m.eng.loop(ctx, m.done)
	return nil
}

// Stop 实现 module.Module：取消进行中的检查并等待调度协程退出。
func (m *Module) Stop() error {
	m.mu.Lock()
	cancel, done := m.cancel, m.done
	m.cancel, m.done = nil, nil
	m.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
	return nil
}

func (m *Module) saveLocked() error { return m.store.Save(ID, m.cfg) }

// MonitorView 是监控列表的输出：配置加运行状态。
type MonitorView struct {
	Monitor
	Status Status `json:"status"`
}

// WindowView 是维护窗口列表的输出。
type WindowView struct {
	Window
	Active    bool       `json:"active"`
	NextStart *time.Time `json:"nextStart"`
}

// Routes 实现 module.Module。
func (m *Module) Routes(r module.Router) {
	monitors := &crud.Collection[Monitor]{
		Mu:        &m.mu,
		Items:     &m.cfg.Monitors,
		Save:      m.saveLocked,
		Key:       func(x *Monitor) *string { return &x.Key },
		Enabled:   func(x *Monitor) *bool { return &x.Enable },
		Group:     func(x *Monitor) *string { return &x.Group },
		Validate:  func(x *Monitor) error { return x.Validate() },
		Authorize: authorizeTarget,
		View: func(x *Monitor) any {
			return MonitorView{Monitor: *x, Status: m.eng.status(x, m.cfg.Settings.Enable, m.cfg.Windows)}
		},
		Changed: m.eng.reset,
		Removed: m.eng.remove,
		Max:     maxMonitors,
	}
	monitors.Register(r, "/monitors")
	windows := &crud.Collection[Window]{
		Mu:       &m.mu,
		Items:    &m.cfg.Windows,
		Save:     m.saveLocked,
		Key:      func(x *Window) *string { return &x.Key },
		Enabled:  func(x *Window) *bool { return &x.Enable },
		Validate: func(x *Window) error { return x.Validate() },
		Check:    m.checkWindowRefsLocked,
		View:     m.windowView,
		Max:      maxWindows,
	}
	windows.Register(r, "/windows")
	r.HandleFunc("GET /settings", m.handleGetSettings)
	r.HandleFunc("PUT /settings", m.handlePutSettings)
	r.HandleFunc("GET /status", m.handleStatus)
	r.HandleFunc("GET /monitors/{key}/samples", m.handleSamples)
	r.HandleFunc("POST /monitors/{key}/check", m.handleCheckNow)
	r.HandleFunc("GET /incidents", m.handleIncidents)
	r.HandleFunc("POST /test", m.handleTest)
	module.DocOf(r, "GET /settings", module.Doc{Summary: "读取可用性监控设置", Resp: &Settings{}})
	module.DocOf(r, "PUT /settings", module.Doc{Summary: "保存可用性监控设置", Req: &Settings{}, Resp: &Settings{}})
	module.DocOf(r, "GET /status", module.Doc{Summary: "可用性监控总体状态", Resp: &StatusSummary{}})
	module.DocOf(r, "GET /monitors/{key}/samples", module.Doc{Summary: "监控的采样记录", Resp: &SamplesResp{}})
	module.DocOf(r, "POST /monitors/{key}/check", module.Doc{Summary: "立即检查一次", Resp: &Result{}})
	module.DocOf(r, "GET /incidents", module.Doc{Summary: "最近的故障与恢复记录", Resp: []Incident{}})
	module.DocOf(r, "POST /test", module.Doc{Summary: "按未保存的配置测试一次", Req: &Monitor{}, Resp: &Result{}})
}

// checkWindowRefsLocked 校验维护窗口引用的监控都存在。
func (m *Module) checkWindowRefsLocked(w *Window) error {
	for _, k := range w.Monitors {
		if !slices.ContainsFunc(m.cfg.Monitors, func(x Monitor) bool { return x.Key == k }) {
			return fmt.Errorf("维护窗口引用的监控不存在：%s", k)
		}
	}
	return nil
}

func (m *Module) windowView(w *Window) any {
	now := m.eng.now()
	loc := m.eng.loc()
	v := WindowView{Window: *w, Active: w.activeAt(now, loc)}
	if t := w.nextStart(now, loc); !t.IsZero() {
		t = t.In(loc)
		v.NextStart = &t
	}
	return v
}

func (m *Module) handleGetSettings(w http.ResponseWriter, _ *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	httpx.OK(w, m.cfg.Settings)
}

func (m *Module) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var s Settings
	if err := httpx.ReadJSON(r, &s); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if err := s.validate(); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	m.mu.Lock()
	old := m.cfg.Settings
	m.cfg.Settings = s
	if err := m.saveLocked(); err != nil {
		m.cfg.Settings = old
		m.mu.Unlock()
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	sampleOpt, incOpt := m.sampleOptions(), m.incidentOptions()
	m.mu.Unlock()
	// 开启监控后唤醒停表等待中的调度循环
	m.eng.kick()
	m.eng.setConcurrency(s.Concurrency)
	if m.eng.samples != nil {
		m.eng.samples.SetOptions(sampleOpt)
		m.eng.samples.Prune()
	}
	if m.eng.incidents != nil {
		m.eng.incidents.SetOptions(incOpt)
		m.eng.incidents.Prune()
	}
	if old.Enable != s.Enable && m.eng.log != nil {
		if s.Enable {
			m.eng.log.Infof("已开启可用性监控")
		} else {
			m.eng.log.Infof("已关闭可用性监控")
		}
	}
	httpx.OK(w, s)
}

// StatusSummary 是总体状态。
type StatusSummary struct {
	Enable  bool `json:"enable"`
	Running bool `json:"running"`
	Total   int  `json:"total"`
	Up      int  `json:"up"`
	Down    int  `json:"down"`
	Paused  int  `json:"paused"`
	// ActiveWindows 为当前生效的维护窗口 key
	ActiveWindows []string `json:"activeWindows"`
	Timezone      string   `json:"timezone"`
	Offset        string   `json:"offset"`
	StorageBytes  int64    `json:"storageBytes"`
}

func (m *Module) handleStatus(w http.ResponseWriter, _ *http.Request) {
	snap := m.snapshot()
	m.mu.Lock()
	running := m.cancel != nil
	m.mu.Unlock()
	now := m.eng.now()
	loc := m.eng.loc()
	out := StatusSummary{Enable: snap.settings.Enable, Running: running, Total: len(snap.monitors), ActiveWindows: []string{},
		Timezone: systz.Name(loc), Offset: now.In(loc).Format("-07:00")}
	for i := range snap.monitors {
		switch m.eng.status(&snap.monitors[i], snap.settings.Enable, snap.windows).State {
		case StateUp:
			out.Up++
		case StateDown:
			out.Down++
		case StatePaused:
			out.Paused++
		}
	}
	for i := range snap.windows {
		if snap.windows[i].activeAt(now, loc) {
			out.ActiveWindows = append(out.ActiveWindows, snap.windows[i].Key)
		}
	}
	if m.eng.samples != nil {
		out.StorageBytes = m.eng.samples.Size()
	}
	if m.eng.incidents != nil {
		out.StorageBytes += m.eng.incidents.Size()
	}
	httpx.OK(w, out)
}

// SamplesResp 是采样记录接口的输出。
type SamplesResp struct {
	Samples   []Sample `json:"samples"`
	Truncated bool     `json:"truncated"`
}

func (m *Module) findMonitor(key string) (Monitor, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, x := range m.cfg.Monitors {
		if x.Key == key {
			return x, true
		}
	}
	return Monitor{}, false
}

func parseTimeParam(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	if ms, err := strconv.ParseInt(s, 10, 64); err == nil {
		return time.UnixMilli(ms)
	}
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// handleSamples 返回监控的采样，参数 from、to（RFC 3339 或毫秒时间戳，默认最近 24 小时）与 limit（默认 1440，最多 5000）。
func (m *Module) handleSamples(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if _, ok := m.findMonitor(key); !ok {
		httpx.Error(w, http.StatusNotFound, "监控不存在")
		return
	}
	qs := r.URL.Query()
	to := parseTimeParam(qs.Get("to"))
	if to.IsZero() {
		to = m.eng.now()
	}
	from := parseTimeParam(qs.Get("from"))
	if from.IsZero() {
		from = to.Add(-24 * time.Hour)
	}
	limit, _ := strconv.Atoi(qs.Get("limit"))
	if limit <= 0 {
		limit = dayMinutes
	}
	limit = min(limit, 5000)
	samples, truncated := m.eng.samplesOf(key, from, to, limit)
	loc := m.eng.loc()
	for i := range samples {
		samples[i].T = samples[i].T.In(loc)
	}
	httpx.OK(w, SamplesResp{Samples: samples, Truncated: truncated})
}

// handleIncidents 返回最近的状态变化，参数 monitor 与 limit（默认 100，最多 1000）。
func (m *Module) handleIncidents(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	limit, _ := strconv.Atoi(qs.Get("limit"))
	if limit <= 0 {
		limit = 100
	}
	limit = min(limit, 1000)
	out := m.eng.incidentsOf(qs.Get("monitor"), time.Time{}, time.Time{}, limit, nil)
	loc := m.eng.loc()
	for i := range out {
		out[i].Time = out[i].Time.In(loc)
	}
	httpx.OK(w, out)
}

// authorizeTarget 只允许登录会话决定检查什么：监控会定期连接目标，并把能否连通、状态码与是否含关键词写进结果，
// 令牌若能设置目标，就能借此探测内网的主机、端口与页面内容。令牌仍可修改名称、间隔、通知等其余设置，以及启停与删除。
func authorizeTarget(r *http.Request, old, it *Monitor) error {
	if !auth.IsToken(r.Context()) {
		return nil
	}
	if old != nil {
		// 旧配置可能缺少后来增加的字段，规范化后再比较
		o := *old
		if o.Validate() == nil && o.Type == it.Type && o.Target == it.Target && o.Method == it.Method &&
			o.ExpectStatus == it.ExpectStatus && o.Keyword == it.Keyword && o.IgnoreTLS == it.IgnoreTLS {
			return nil
		}
	}
	return errors.New("监控的检查目标只能在管理界面中设置，API 令牌不能新建监控，也不能修改类型、目标、请求方法、期望状态码、关键词与证书校验")
}

// handleCheckNow 立即检查一次已保存的监控。只返回结果，不改变调度状态与故障判定，也不写采样记录。
// 与 /test 一样只允许登录会话：否则令牌可以先建任意目标的监控再立即检查，逐次改关键词探测内网页面内容。
func (m *Module) handleCheckNow(w http.ResponseWriter, r *http.Request) {
	if auth.IsToken(r.Context()) {
		httpx.Error(w, http.StatusForbidden, "该接口不允许使用 API 令牌访问，请使用登录会话")
		return
	}
	mon, ok := m.findMonitor(r.PathValue("key"))
	if !ok {
		httpx.Error(w, http.StatusNotFound, "监控不存在")
		return
	}
	httpx.OK(w, m.checkOnce(r.Context(), mon))
}

// handleTest 按请求体中（可以尚未保存）的配置检查一次。它会向任意地址发起连接，
// 与后端连通性测试一样只允许管理界面的登录会话使用，API 令牌不能调用。
func (m *Module) handleTest(w http.ResponseWriter, r *http.Request) {
	if auth.IsToken(r.Context()) {
		httpx.Error(w, http.StatusForbidden, "该接口不允许使用 API 令牌访问，请使用登录会话")
		return
	}
	var mon Monitor
	if err := httpx.ReadJSON(r, &mon); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if mon.Name == "" {
		mon.Name = "test"
	}
	if mon.Interval == 0 {
		mon.Interval = maxInterval
	}
	if err := mon.Validate(); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	httpx.OK(w, m.checkOnce(r.Context(), mon))
}

// checkOnce 执行一次检查，占用一个并发名额，避免手动检查绕过并发上限。
func (m *Module) checkOnce(ctx context.Context, mon Monitor) Result {
	m.eng.mu.Lock()
	sem := m.eng.sem
	m.eng.mu.Unlock()
	select {
	case sem <- struct{}{}:
	case <-ctx.Done():
		return Result{Err: ctx.Err().Error()}
	}
	defer func() { <-sem }()
	cctx, cancel := context.WithTimeout(ctx, mon.timeout())
	defer cancel()
	return m.eng.check(cctx, mon)
}

// TimelineEventTypes 列出由本模块直接提供时间线记录的事件类型（含维护窗口内被抑制、未发布的状态变化），
// 故障时间线不再从事件总线重复记录这些类型。
func (m *Module) TimelineEventTypes() []string {
	return []string{events.UptimeDown, events.UptimeUp}
}

// TimelineEntries 实现 timeline.Source：把状态变化记录转换为时间线条目。
func (m *Module) TimelineEntries(q timeline.Query) []timeline.Entry {
	if (q.Module != "" && q.Module != ID) || !q.Want(timeline.KindUptime) {
		return nil
	}
	objOf := func(inc Incident) *timeline.Object {
		return &timeline.Object{Module: ID, ID: "monitors/" + inc.Monitor, Kind: "monitors", Name: inc.Name}
	}
	// 截止时间与对象过滤在扫描中完成，再计数截断
	match := func(inc Incident) bool {
		return q.MatchObject(ID, objOf(inc))
	}
	var out []timeline.Entry
	for _, inc := range m.eng.incidentsOf("", q.From, q.To, max(q.Limit, 1), match) {
		obj := objOf(inc)
		level, title := events.LevelInfo, fmt.Sprintf("目标恢复：%s", inc.Name)
		if inc.State == StateDown {
			level, title = events.LevelError, fmt.Sprintf("目标故障：%s", inc.Name)
		}
		data := map[string]string{}
		if inc.Suppressed {
			data["suppressed"] = "1"
		}
		if inc.Notified {
			data["notified"] = "1"
		}
		if inc.AfterMaintenance {
			data["afterMaintenance"] = "1"
		}
		out = append(out, timeline.Entry{Record: timeline.Record{
			Time: inc.Time, Kind: timeline.KindUptime, Level: level, Module: ID, Object: obj,
			Action: inc.State, Title: title, Message: inc.Reason, Data: data,
		}})
	}
	return out
}

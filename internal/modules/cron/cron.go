// Package cron 实现计划任务模块：按 cron 表达式定时执行命令或 HTTP 请求，并保留最近的执行记录。
package cron

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	robfig "github.com/robfig/cron/v3"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/hooktest"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/script"
	"github.com/wangwanjie/gately/internal/webhook"
)

// ID 是模块标识。
const ID = "cron"

// 任务类型
const (
	TypeCommand = "command"
	TypeHTTP    = "http"
)

// 任务的运行日志输出方式（Task.LogOutput）
const (
	// LogAll 每次执行都写日志，为默认值
	LogAll = "all"
	// LogFailure 只在出现失败时写日志：每次失败的尝试、最终失败，以及重试后成功的结果
	LogFailure = "failure"
	// LogNone 执行过程不写日志
	LogNone = "none"
)

// 每个任务保留的执行记录数
const historySize = 20

// 失败重试的上限：次数与间隔（秒）。重试期间任务保持运行中，上限避免一个任务长期占用调度。
const (
	maxRetries       = 5
	maxRetryInterval = 3600
	// defaultRetryInterval 为开启重试但未填写间隔时使用的秒数
	defaultRetryInterval = 10
)

// retryUnit 是重试间隔的时间单位，测试中缩短以免等待。
var retryUnit = time.Second

// parser 支持可选的秒字段（6 段）与 @every、@daily 等描述符。
var parser = robfig.NewParser(robfig.SecondOptional | robfig.Minute | robfig.Hour | robfig.Dom | robfig.Month | robfig.Dow | robfig.Descriptor)

// Task 是一个计划任务。
type Task struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group  string `json:"group"`
	Enable bool   `json:"enable"`
	// Spec 为 cron 表达式，例如 "0 3 * * *"、"*/30 * * * * *"、"@every 10m"
	Spec    string         `json:"spec"`
	Type    string         `json:"type"`
	Command string         `json:"command"`
	HTTP    webhook.Config `json:"http"`
	Remark  string         `json:"remark"`
	// Retries 为失败后的自动重试次数（0 不重试），RetryInterval 为两次尝试之间的间隔秒数
	Retries       int `json:"retries"`
	RetryInterval int `json:"retryInterval"`
	// MuteFail 为 true 时该任务最终失败也不发布 cron.failed 事件；默认 false，已有任务保持通知
	MuteFail bool `json:"muteFail"`
	// LogOutput 为执行过程的运行日志输出方式：all（默认）、failure、none，缺省按 all 处理。
	// 只影响运行日志，执行历史、失败通知与任务状态照旧；调度失败属于配置错误，始终记录
	LogOutput string `json:"logOutput"`
}

// Run 是一次执行记录。
type Run struct {
	Start    time.Time `json:"start"`
	Duration int64     `json:"durationMs"`
	OK       bool      `json:"ok"`
	Output   string    `json:"output"`
	Manual   bool      `json:"manual"`
	// Attempts 为本次执行实际尝试的次数（含重试），无重试时为 1
	Attempts int `json:"attempts"`
	// RID 为本次执行的 ID：各次尝试的日志与失败通知带同一个 rid，界面据此查看「本次运行」的全过程
	RID string `json:"rid,omitempty"`
	// Logged 为本次执行是否写过运行日志：受任务的日志输出设置与全局日志级别影响，为 false 时界面不提供「本次运行日志」
	Logged bool `json:"logged"`
}

type fileConfig struct {
	Tasks []Task `json:"tasks"`
}

// Validate 校验任务。
func (t *Task) Validate() error {
	if err := crud.NormalizeGroup(&t.Group); err != nil {
		return err
	}
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		return errors.New("名称不能为空")
	}
	if t.Retries < 0 || t.Retries > maxRetries {
		return fmt.Errorf("重试次数需在 0 到 %d 之间", maxRetries)
	}
	if t.RetryInterval < 0 || t.RetryInterval > maxRetryInterval {
		return fmt.Errorf("重试间隔需在 0 到 %d 秒之间", maxRetryInterval)
	}
	if t.Retries > 0 && t.RetryInterval == 0 {
		t.RetryInterval = defaultRetryInterval
	}
	if t.Retries == 0 {
		t.RetryInterval = 0
	}
	switch t.LogOutput {
	case "":
		t.LogOutput = LogAll
	case LogAll, LogFailure, LogNone:
	default:
		return fmt.Errorf("未知的日志输出方式 %q", t.LogOutput)
	}
	t.Spec = strings.TrimSpace(t.Spec)
	if _, err := parser.Parse(t.Spec); err != nil {
		return fmt.Errorf("cron 表达式无效: %w", err)
	}
	switch t.Type {
	case "", TypeCommand:
		t.Type = TypeCommand
		if strings.TrimSpace(t.Command) == "" {
			return errors.New("命令不能为空")
		}
	case TypeHTTP:
		t.HTTP.Enable = true
		if err := t.HTTP.Validate(); err != nil {
			return err
		}
	default:
		return fmt.Errorf("未知的任务类型 %q", t.Type)
	}
	return nil
}

// Module 是计划任务模块。
type Module struct {
	mu      sync.Mutex
	store   *config.Store
	logs    *logbuf.Buffer
	cfg     fileConfig
	sched   *robfig.Cron
	entries map[string]robfig.EntryID
	history map[string][]Run
	running map[string]bool
	// aborts 为正在执行的任务的取消通道：任务被删除、修改或停用时关闭，让重试等待立即结束
	aborts map[string]chan struct{}
	ctx    context.Context
	// stopCh 在 Stop 时关闭，让重试等待立即结束，避免关闭被长间隔拖住
	stopCh chan struct{}
}

// New 创建模块。
func New() *Module {
	return &Module{entries: map[string]robfig.EntryID{}, history: map[string][]Run{}, running: map[string]bool{}, aborts: map[string]chan struct{}{}}
}

// ID 实现 module.Module。
func (m *Module) ID() string { return ID }

// Title 实现 module.Module。
func (m *Module) Title() string { return "计划任务" }

// Init 实现 module.Module。
func (m *Module) Init(env module.Env) error {
	m.store, m.logs = env.Store, env.Logs
	_, err := m.store.Load(ID, &m.cfg)
	return err
}

// Start 实现 module.Module。
func (m *Module) Start(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ctx = ctx
	m.stopCh = make(chan struct{})
	m.sched = robfig.New(robfig.WithParser(parser))
	for _, t := range m.cfg.Tasks {
		if t.Enable {
			m.scheduleLocked(t)
		}
	}
	m.sched.Start()
	return nil
}

// Stop 实现 module.Module，等待正在执行的任务结束。
func (m *Module) Stop() error {
	m.mu.Lock()
	s := m.sched
	if m.stopCh != nil {
		select {
		case <-m.stopCh:
		default:
			close(m.stopCh)
		}
	}
	m.mu.Unlock()
	if s != nil {
		<-s.Stop().Done()
	}
	return nil
}

func (m *Module) saveLocked() error { return m.store.Save(ID, m.cfg) }

func (m *Module) scheduleLocked(t Task) {
	if m.sched == nil {
		return
	}
	key := t.Key
	id, err := m.sched.AddFunc(t.Spec, func() { m.execute(key, false) })
	if err != nil {
		m.logs.Logger(t.Name).With(logbuf.Fields{logbuf.FieldObj: t.Key}).Errorf("调度失败: %v", err)
		return
	}
	m.entries[key] = id
}

func (m *Module) unscheduleLocked(key string) {
	if id, ok := m.entries[key]; ok {
		m.sched.Remove(id)
		delete(m.entries, key)
	}
}

// abortLocked 结束任务正在进行的重试等待（任务被删除、修改或停用时调用）。调用方需持有 mu。
func (m *Module) abortLocked(key string) {
	if ch, ok := m.aborts[key]; ok {
		close(ch)
		delete(m.aborts, key)
	}
}

func (m *Module) changedLocked(key string) {
	m.unscheduleLocked(key)
	// 修改或停用后，按旧配置进行中的重试不再继续
	m.abortLocked(key)
	for _, t := range m.cfg.Tasks {
		if t.Key == key && t.Enable {
			m.scheduleLocked(t)
		}
	}
}

// runLogger 按任务的日志输出设置写一次执行的运行日志，并记住是否真的写入过。
type runLogger struct {
	log    *logbuf.Logger
	output string
	logged bool
}

// failure 记录一次失败（某次尝试失败或最终失败），只有「不输出」时省略。
func (l *runLogger) failure(format string, args ...any) {
	if l.output == LogNone {
		return
	}
	l.logged = l.logged || l.log.Enabled(logbuf.LevelError)
	l.log.Errorf(format, args...)
}

// success 记录执行成功。「仅失败」时一次就成功的执行不写；重试后才成功的仍写这一条：
// 前面已有「第 N 次尝试失败，稍后重试」的错误日志，缺了结果会让人以为任务最终失败。
func (l *runLogger) success(attempts int, format string, args ...any) {
	if l.output == LogNone || (l.output == LogFailure && attempts <= 1) {
		return
	}
	l.logged = l.logged || l.log.Enabled(logbuf.LevelInfo)
	l.log.Infof(format, args...)
}

// execute 执行一次任务。同一任务上一次尚未结束时跳过本次。
func (m *Module) execute(key string, manual bool) {
	m.mu.Lock()
	var task *Task
	for i := range m.cfg.Tasks {
		if m.cfg.Tasks[i].Key == key {
			t := m.cfg.Tasks[i]
			task = &t
		}
	}
	if task == nil || m.running[key] {
		m.mu.Unlock()
		return
	}
	m.running[key] = true
	abort := make(chan struct{})
	m.aborts[key] = abort
	ctx := m.ctx
	stop := m.stopCh
	m.mu.Unlock()
	if ctx == nil {
		ctx = context.Background()
	}

	rid := logbuf.NewRID()
	log := &runLogger{log: m.logs.Logger(task.Name).With(logbuf.Fields{logbuf.FieldObj: task.Key, logbuf.FieldRID: rid}), output: task.LogOutput}
	start := time.Now()
	total := 1 + task.Retries
	var out string
	var err error
	var notes []string
	attempts := 0
	canceled := false
	for attempts < total {
		attempts++
		out, err = m.attempt(ctx, task, start)
		if err == nil {
			break
		}
		if attempts >= total {
			break
		}
		wait := time.Duration(task.RetryInterval) * retryUnit
		log.failure("第 %d 次尝试失败: %v，%s 后重试（%d/%d）", attempts, err, wait, attempts, task.Retries)
		notes = append(notes, fmt.Sprintf("第 %d 次尝试失败：%s", attempts, firstLine(err.Error()+"\n"+out)))
		if !waitRetry(ctx, stop, abort, wait) {
			notes = append(notes, "重试已取消")
			canceled = true
			break
		}
	}
	run := Run{Start: start, Duration: time.Since(start).Milliseconds(), OK: err == nil, Output: script.Summarize([]byte(out), 4000), Manual: manual, Attempts: attempts, RID: rid}
	if err != nil {
		run.Output = strings.TrimSpace(err.Error() + "\n" + run.Output)
		log.failure("执行失败（%dms，共尝试 %d 次）: %v", run.Duration, attempts, err)
	} else if attempts > 1 {
		log.success(attempts, "执行完成（%dms，第 %d 次尝试成功）", run.Duration, attempts)
	} else {
		log.success(attempts, "执行完成（%dms）", run.Duration)
	}
	run.Logged = log.logged
	if len(notes) > 0 {
		run.Output = strings.Join(notes, "\n") + "\n" + run.Output
		run.Output = strings.TrimSpace(run.Output)
	}
	m.mu.Lock()
	delete(m.running, key)
	if m.aborts[key] == abort {
		delete(m.aborts, key)
	}
	// 任务已被删除时不再写回执行历史，免得留下孤立记录
	if slices.ContainsFunc(m.cfg.Tasks, func(t Task) bool { return t.Key == key }) {
		h := append(m.history[key], run)
		if len(h) > historySize {
			h = h[len(h)-historySize:]
		}
		m.history[key] = h
	}
	m.mu.Unlock()
	// 只有最终失败的定时执行才通知（任务关闭失败通知时也不发）；手动执行的结果用户当场可见。
	// 重试因任务被删除、修改、停用或模块停止（重启、升级）而取消时也不通知：这些都不是任务本身失败
	if err != nil && !manual && !canceled && !task.MuteFail {
		events.Publish(events.Event{
			Type:    events.CronFailed,
			Source:  task.Name,
			Level:   events.LevelError,
			Title:   "计划任务执行失败：" + task.Name,
			Message: fmt.Sprintf("计划任务 %s 执行失败（共尝试 %d 次）：%s", task.Name, attempts, firstLine(run.Output)),
			Fields:  map[string]string{"task": task.Name, "attempts": fmt.Sprint(attempts), "error": script.Summarize([]byte(run.Output), 500), "rid": rid},
		})
	}
}

// attempt 执行一次尝试，返回输出与错误。
func (m *Module) attempt(ctx context.Context, task *Task, start time.Time) (string, error) {
	switch task.Type {
	case TypeHTTP:
		res, err := webhook.Send(ctx, task.HTTP, map[string]string{"time": start.Format("2006-01-02 15:04:05"), "taskName": task.Name})
		out := ""
		if res != nil {
			out = fmt.Sprintf("HTTP %d %s", res.StatusCode, res.Body)
		}
		return out, redactURLError(err)
	default:
		b, err := script.Run(task.Command, map[string]string{"taskName": task.Name})
		return string(b), err
	}
}

// waitRetry 等待重试间隔，期间模块停止（ctx 结束或 stop 关闭）或任务被删除、修改、停用（abort 关闭）时立即返回 false。
func waitRetry(ctx context.Context, stop, abort <-chan struct{}, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-stop:
		return false
	case <-abort:
		return false
	case <-timer.C:
		return true
	}
}

// redactURLError 把连接失败等错误中的完整地址换成只含协议与主机的形式：
// 地址的路径与查询串里常有密钥（如 Telegram 的 /bot<令牌>/、?key=），执行历史与失败通知（会推送到外部渠道）都不应带上
func redactURLError(err error) error {
	var ue *url.Error
	if err == nil || !errors.As(err, &ue) {
		return err
	}
	if u, perr := url.Parse(ue.URL); perr == nil && u.Host != "" {
		ue.URL = u.Scheme + "://" + u.Host
	} else {
		ue.URL = "(hidden)"
	}
	return err
}

// firstLine 返回文本的第一个非空行，截断到 200 个字符。
func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			if r := []rune(l); len(r) > 200 {
				return string(r[:200]) + "…"
			}
			return l
		}
	}
	return ""
}

// TaskView 是带运行状态的任务。
type TaskView struct {
	Task
	Running bool      `json:"running"`
	NextRun time.Time `json:"nextRun,omitzero"`
	History []Run     `json:"history"`
}

func (m *Module) viewLocked(t *Task) any {
	v := TaskView{Task: *t, Running: m.running[t.Key], History: append([]Run{}, m.history[t.Key]...)}
	// 旧配置没有该字段，读取时补成默认值，界面与接口调用方始终拿到三个取值之一
	if v.LogOutput == "" {
		v.LogOutput = LogAll
	}
	if id, ok := m.entries[t.Key]; ok && m.sched != nil {
		v.NextRun = m.sched.Entry(id).Next
	}
	return v
}

// Routes 实现 module.Module。
func (m *Module) Routes(r module.Router) {
	tasks := &crud.Collection[Task]{
		Mu:       &m.mu,
		Items:    &m.cfg.Tasks,
		Save:     m.saveLocked,
		Key:      func(t *Task) *string { return &t.Key },
		Enabled:  func(t *Task) *bool { return &t.Enable },
		Group:    func(t *Task) *string { return &t.Group },
		Validate: func(t *Task) error { return t.Validate() },
		View:     m.viewLocked,
		Changed:  m.changedLocked,
		Removed: func(key string) {
			m.unscheduleLocked(key)
			m.abortLocked(key)
			delete(m.history, key)
		},
	}
	tasks.Register(r, "/tasks")
	r.HandleFunc("POST /tasks/{key}/run", func(w http.ResponseWriter, req *http.Request) {
		key := req.PathValue("key")
		m.mu.Lock()
		busy := m.running[key]
		m.mu.Unlock()
		if busy {
			httpx.Error(w, http.StatusConflict, "任务正在执行")
			return
		}
		go m.execute(key, true)
		httpx.OK(w, map[string]bool{"ok": true})
	})
	r.HandleFunc("POST /test", m.handleTest)
	module.DocOf(r, "POST /test", module.Doc{Summary: "用（可以尚未保存的）任务配置测试执行一次（不计入历史、不重试），返回变量取值、请求与响应或命令输出", Req: &Task{}, Resp: &hooktest.Result{}})
	r.HandleFunc("POST /parse", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Spec string `json:"spec"`
		}
		if err := httpx.ReadJSON(req, &body); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
		s, err := parser.Parse(strings.TrimSpace(body.Spec))
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
		// 返回接下来 5 次执行时间，帮助用户确认表达式
		var next []time.Time
		t := time.Now()
		for i := 0; i < 5; i++ {
			t = s.Next(t)
			next = append(next, t)
		}
		httpx.OK(w, map[string]any{"next": next})
	})
}

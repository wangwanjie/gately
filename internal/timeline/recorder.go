// Package timeline 按对象聚合配置变更、告警事件、审计与运行日志，形成故障时间线。
//
// 配置变更与事件以 JSON Lines 追加写入配置目录下的 timeline/，按天分片并受天数与总大小上限约束（见 jsonlstore）。
// 审计日志（audit.log）与模块运行日志不重复保存，查询时按对象与时间范围现场合并。
// 变更记录只保存对象标识、名称与修改过的字段名，不保存字段值；同名对象按列表名与稳定 key 组成的路径区分。
package timeline

import (
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/jsonlstore"
)

// 记录类别
const (
	KindChange = "change"
	KindEvent  = "event"
	// 以下类别不由 Recorder 保存，查询时从其他来源合并
	KindAudit = "audit"
	KindLog   = "log"
	// KindUptime 为可用性监控的状态变化（由可用性监控模块提供）
	KindUptime = "uptime"
)

// ActorSystem 是没有对应管理请求的配置写入（后台任务、自动续期、启动迁移）的操作者。
const ActorSystem = "system"

// 默认留存：30 天、总计 32 MiB。
const (
	DefaultMaxDays  = 30
	DefaultMaxBytes = 32 << 20
)

// eventBurst 为同一类型事件每分钟最多记录的条数，WAF 拦截、登录失败等高频事件超出部分只计数。
const eventBurst = 30

// Record 是保存在磁盘上的一条记录。
type Record struct {
	Time time.Time `json:"time"`
	Kind string    `json:"kind"`
	// Level 为 info / warn / error
	Level  string  `json:"level,omitempty"`
	Object *Object `json:"object,omitempty"`
	// Module 为所属模块，对象为空时仍可按模块筛选
	Module string `json:"module,omitempty"`
	// Action 为变更动作（KindChange），或事件类型（KindEvent）
	Action string   `json:"action,omitempty"`
	Fields []string `json:"fields,omitempty"`
	More   int      `json:"more,omitempty"`
	Title  string   `json:"title,omitempty"`
	// Message 为事件的详细描述
	Message string `json:"message,omitempty"`
	// Actor、IP 为发起变更的管理员与来源地址，只返回给管理员
	Actor string `json:"actor,omitempty"`
	IP    string `json:"ip,omitempty"`
	// Data 为事件附带的字段（已去掉疑似凭据的字段）
	Data map[string]string `json:"data,omitempty"`
	// Dropped 为本条之前被限流丢弃的同类事件数量
	Dropped int `json:"dropped,omitempty"`
}

// EventMapper 把事件映射到对象，返回 nil 表示事件不属于具体对象（仍按模块记录）。
type EventMapper func(e events.Event) (module string, obj *Object)

// Recorder 保存配置变更与事件。
type Recorder struct {
	store *jsonlstore.Store
	// modules 为需要记录变更的配置名到模块 ID 的映射；不在其中的配置（账号、令牌等）不记录
	mu      sync.Mutex
	modules map[string]string
	// inflight 为进行中的管理请求，配置写入时据此找出操作者
	inflight map[uint64]inflightReq
	nextReq  uint64
	// rate 为各事件类型当前分钟的计数与被丢弃数
	rate map[string]*rateSlot
	// skipTypes 为不记录的事件类型（由其他来源提供或与审计重复）
	skipTypes map[string]bool
	mapper    EventMapper
	// dedup 为最近一次系统写入产生的变更（对象+字段），10 分钟内相同的系统变更只记一次
	dedup map[string]time.Time
	now   func() time.Time
}

type inflightReq struct {
	module string
	actor  string
	ip     string
}

type rateSlot struct {
	minute  int64
	count   int
	dropped int
}

// New 创建写入 dir 的记录器。
func New(dir string, opt jsonlstore.Options) (*Recorder, error) {
	if opt.MaxDays <= 0 {
		opt.MaxDays = DefaultMaxDays
	}
	if opt.MaxBytes <= 0 {
		opt.MaxBytes = DefaultMaxBytes
	}
	st, err := jsonlstore.Open(dir, "timeline", opt)
	if err != nil {
		return nil, err
	}
	return &Recorder{
		store:    st,
		modules:  map[string]string{},
		inflight: map[uint64]inflightReq{},
		rate:     map[string]*rateSlot{},
		skipTypes: map[string]bool{
			// 审计日志本身会合并进时间线；测试通知没有对象含义
			events.AuditChange: true, events.AuditAccess: true, events.NotifyTest: true,
		},
		dedup: map[string]time.Time{},
		now:   time.Now,
	}, nil
}

// Store 返回底层存储（查询与测试使用）。
func (r *Recorder) Store() *jsonlstore.Store {
	return r.store
}

// SetClock 替换当前时间来源，仅供测试使用。
func (r *Recorder) SetClock(now func() time.Time) {
	r.mu.Lock()
	r.now = now
	r.mu.Unlock()
	r.store.SetClock(now)
}

// TrackConfig 登记需要记录变更的配置名及其所属模块。
func (r *Recorder) TrackConfig(name, module string) {
	r.mu.Lock()
	r.modules[name] = module
	r.mu.Unlock()
}

// SkipEventTypes 让记录器忽略这些事件类型，例如由模块直接提供时间线记录的类型。
func (r *Recorder) SkipEventTypes(types ...string) {
	r.mu.Lock()
	for _, t := range types {
		r.skipTypes[t] = true
	}
	r.mu.Unlock()
}

// SetEventMapper 设置事件到对象的映射。
func (r *Recorder) SetEventMapper(m EventMapper) {
	r.mu.Lock()
	r.mapper = m
	r.mu.Unlock()
}

// Begin 登记一个进行中的管理请求（模块 module、操作者 actor、来源 ip），返回结束时调用的函数。
// 配置写入发生在请求处理期间，ConfigWritten 据此把变更归到发起请求的管理员名下。
func (r *Recorder) Begin(module, actor, ip string) func() {
	r.mu.Lock()
	r.nextReq++
	id := r.nextReq
	r.inflight[id] = inflightReq{module: module, actor: actor, ip: ip}
	r.mu.Unlock()
	return func() {
		r.mu.Lock()
		delete(r.inflight, id)
		r.mu.Unlock()
	}
}

// actorLocked 返回正在修改 module 的唯一操作者；没有或有多个不同的操作者时分别返回 system 与空串。
func (r *Recorder) actorLocked(module string) (string, string) {
	actor, ip := "", ""
	n := 0
	for _, q := range r.inflight {
		if q.module != module {
			continue
		}
		if n > 0 && (q.actor != actor || q.ip != ip) {
			// 多个管理员同时修改同一模块时无法区分，宁可不标注也不要标错
			return "", ""
		}
		actor, ip = q.actor, q.ip
		n++
	}
	if n == 0 {
		return ActorSystem, ""
	}
	return actor, ip
}

// ConfigWritten 是配置存储的写入钩子：比较新旧内容并记录按对象聚合的变更。next 为 nil 表示文件被删除。
func (r *Recorder) ConfigWritten(name string, prev, next []byte) {
	if r == nil {
		return
	}
	r.mu.Lock()
	module, ok := r.modules[name]
	if !ok {
		r.mu.Unlock()
		return
	}
	actor, ip := r.actorLocked(module)
	now := r.now()
	r.mu.Unlock()
	changes := Diff(module, prev, next)
	for _, c := range changes {
		obj := c.Object
		if actor == ActorSystem && r.duplicateSystem(obj.Module+"|"+obj.ID+"|"+c.Action+"|"+strings.Join(c.Fields, ","), now) {
			continue
		}
		_ = r.store.Append(Record{
			Time: now, Kind: KindChange, Level: events.LevelInfo, Module: module, Object: &obj,
			Action: c.Action, Fields: c.Fields, More: c.More, Actor: actor, IP: ip,
		})
	}
}

// duplicateSystem 判断 10 分钟内是否已记录过相同的系统变更（例如后台任务反复写回同一字段）。
func (r *Recorder) duplicateSystem(key string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if t, ok := r.dedup[key]; ok && now.Sub(t) < 10*time.Minute {
		return true
	}
	if len(r.dedup) > 4096 {
		for k, t := range r.dedup {
			if now.Sub(t) >= 10*time.Minute {
				delete(r.dedup, k)
			}
		}
	}
	r.dedup[key] = now
	return false
}

// sensitiveDataKey 判断事件字段名是否可能含凭据；这类字段不写入时间线。
func sensitiveDataKey(k string) bool {
	lk := strings.ToLower(k)
	for _, s := range []string{"password", "secret", "token", "key", "cookie", "authorization", "passphrase"} {
		if strings.Contains(lk, s) && lk != "rulekey" && lk != "sitekey" && lk != "taskkey" {
			return true
		}
	}
	return false
}

// HandleEvent 是事件总线的订阅函数：按类型限流后记录事件。
func (r *Recorder) HandleEvent(e events.Event) {
	if r == nil {
		return
	}
	r.mu.Lock()
	if r.skipTypes[e.Type] {
		r.mu.Unlock()
		return
	}
	now := r.now()
	if !e.Time.IsZero() {
		now = e.Time
	}
	minute := now.Unix() / 60
	slot := r.rate[e.Type]
	if slot == nil {
		slot = &rateSlot{}
		r.rate[e.Type] = slot
	}
	if slot.minute != minute {
		slot.minute, slot.count = minute, 0
	}
	if slot.count >= eventBurst {
		slot.dropped++
		r.mu.Unlock()
		return
	}
	slot.count++
	dropped := slot.dropped
	slot.dropped = 0
	mapper := r.mapper
	r.mu.Unlock()

	var module string
	var obj *Object
	if mapper != nil {
		module, obj = mapper(e)
	}
	var data map[string]string
	for k, v := range e.Fields {
		if sensitiveDataKey(k) || v == "" {
			continue
		}
		if data == nil {
			data = map[string]string{}
		}
		if len(v) > 300 {
			v = v[:300] + "…"
		}
		data[k] = v
	}
	_ = r.store.Append(Record{
		Time: now, Kind: KindEvent, Level: e.Level, Module: module, Object: obj, Action: e.Type,
		Title: e.Title, Message: clipText(e.Message, 1000), Data: data, Dropped: dropped,
	})
}

func clipText(s string, n int) string {
	if len(s) <= n {
		return s
	}
	// 按字节截断后回退到完整的 UTF-8 字符边界
	cut := n
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut] + "…"
}

// Scan 从新到旧回调 since 之后的记录。
func (r *Recorder) Scan(since time.Time, fn func(Record) bool) {
	_ = r.store.Scan(since, func(line []byte) error {
		var rec Record
		if json.Unmarshal(line, &rec) != nil {
			return nil
		}
		if !since.IsZero() && rec.Time.Before(since) {
			return nil
		}
		if !fn(rec) {
			return jsonlstore.ErrStop
		}
		return nil
	})
}

package app

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/audit"
	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/dnscreds"
	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/fileusers"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/jsonlstore"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/timeline"
)

// timelineDir 是故障时间线记录所在的子目录（配置目录下）。
const timelineDir = "timeline"

// systemModule 是全局设置（settings.json）在时间线中的模块标识，与 /api/system/* 接口的前缀一致。
const systemModule = "system"

// initTimeline 创建故障时间线记录器：登记要记录变更的配置、挂上配置写入钩子并订阅事件总线。
// 失败时只记日志，时间线不可用不影响其他功能。
func (a *App) initTimeline() {
	rec, err := timeline.New(filepath.Join(a.store.Dir(), timelineDir), jsonlstore.Options{})
	if err != nil {
		a.sysLogs.Add(logbuf.LevelWarn, "system", "故障时间线不可用: "+err.Error())
		return
	}
	for _, e := range a.modules {
		rec.TrackConfig(e.mod.ID(), e.mod.ID())
	}
	rec.TrackConfig(settingsName, systemModule)
	rec.TrackConfig(fileusers.ID, fileusers.ID)
	rec.TrackConfig(dnscreds.FileName, dnscreds.FileName)
	rec.TrackConfig(instancesName, systemModule)
	rec.SetEventMapper(mapEventObject)
	// 由模块直接提供时间线记录的事件类型（含维护窗口内被抑制的状态变化），不再从事件总线重复记录
	for _, e := range a.modules {
		if s, ok := e.mod.(interface{ TimelineEventTypes() []string }); ok {
			rec.SkipEventTypes(s.TimelineEventTypes()...)
		}
	}
	a.store.SetWriteHook(rec.ConfigWritten)
	events.Subscribe(rec.HandleEvent)
	a.timeline = rec
}

// eventModules 把事件类型的前缀映射到所属模块；不在其中的事件（登录、更新等）属于系统级记录。
var eventModules = map[string]string{
	"ddns": "ddns", "ssl": "ssl", "waf": "waf", "upstream": "webservice", "docker": "docker",
	"backup": "backup", "cron": "cron", "guard": "guard", "knock": "knock", "stun": "stun", "perf": "perf",
	"config": systemModule,
	// 文件服务登录失败带来源 IP 与尝试的用户名，归入共享用户，按其读权限查看
	"fileauth": fileusers.ID,
	// 管理后台登录失败与封禁带来源 IP 与尝试的用户名，只给管理员查看（见 timelineAccess）
	"auth": authEventsModule,
}

// authEventsModule 是管理后台认证事件在时间线中的归属，不对应真实模块，只有管理员登录会话可见。
const authEventsModule = "auth"

// mapEventObject 把事件映射到时间线对象：带稳定 key 的事件（上游、STUN 规则、性能告警规则）精确到对象，其余只到模块。
func mapEventObject(e events.Event) (string, *timeline.Object) {
	prefix, _, _ := strings.Cut(e.Type, ".")
	mod := eventModules[prefix]
	f := e.Fields
	switch {
	case prefix == "upstream" && f["listener"] != "" && f["siteKey"] != "":
		return mod, &timeline.Object{Module: mod, ID: "listeners/" + f["listener"] + "/sites/" + f["siteKey"], Kind: "sites", Name: e.Source}
	case prefix == "stun" && f["ruleKey"] != "":
		return mod, &timeline.Object{Module: mod, ID: "rules/" + f["ruleKey"], Kind: "rules"}
	case prefix == "perf" && f["rule"] != "":
		return mod, &timeline.Object{Module: mod, ID: "rules/" + f["rule"], Kind: "rules"}
	}
	return mod, nil
}

// timelineMiddleware 在变更类管理请求处理期间登记操作者，配置写入钩子据此把变更归到对应管理员名下。
func (a *App) timelineMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.timeline == nil || r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		rest := strings.TrimPrefix(r.URL.Path, "/api/")
		mod, _, _ := strings.Cut(rest, "/")
		if mod == instancesName {
			// 实例收藏没有单独的模块，与全局设置一样归入 system（见 initTimeline 的 TrackConfig）
			mod = systemModule
		}
		done := a.timeline.Begin(mod, auth.UserFromContext(r.Context()), httpx.ClientIP(r))
		defer done()
		next.ServeHTTP(w, r)
	})
}

// timelineAccess 返回请求身份在时间线中可见的范围：模块内容按该模块的读权限，审计信息只给管理员登录会话。
func timelineAccess(r *http.Request) timeline.Access {
	ctx := r.Context()
	return timeline.Access{
		Module: func(id string) bool {
			if id == authEventsModule {
				return !auth.IsToken(ctx) && auth.RoleFromContext(ctx) == auth.RoleAdmin
			}
			if id == systemModule {
				// 全局设置的变更与系统事件：能访问时间线（系统日志读权限）即可查看
				return true
			}
			return auth.Allowed(ctx, id+":read")
		},
		Admin: !auth.IsToken(ctx) && auth.RoleFromContext(ctx) == auth.RoleAdmin,
	}
}

func (a *App) timelineEngine() *timeline.Engine {
	return &timeline.Engine{
		Rec:   a.timeline,
		Audit: a.timelineAudit,
		Logs:  a.timelineLogs,
		Sources: func() []timeline.Source {
			var out []timeline.Source
			for _, e := range a.modules {
				if !e.enabled {
					continue
				}
				if s, ok := e.mod.(timeline.Source); ok {
					out = append(out, s)
				}
			}
			return out
		},
	}
}

// handleTimeline 按对象合并配置变更、事件、审计、运行日志与可用性监控记录。
func (a *App) handleTimeline(w http.ResponseWriter, r *http.Request) {
	if a.timeline == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "故障时间线不可用")
		return
	}
	q := timeline.ParseQuery(r.URL.Query(), time.Now())
	acc := timelineAccess(r)
	if q.Module != "" && !acc.Module(q.Module) {
		httpx.Error(w, http.StatusForbidden, "没有查看模块 %s 的权限", q.Module)
		return
	}
	q.Access = acc.Module
	// 运行日志与跨模块日志查询一样逐模块脱敏：响应整体只按系统日志的写权限经中间件脱敏，
	// 有系统日志写权限、但只有某模块读权限的身份（如 API 令牌）不能借时间线看到该模块日志里的凭据
	ctx := r.Context()
	q.Redact = func(id string) bool {
		need := id + ":write"
		if id == systemModule {
			need = "logs:write"
		}
		return !auth.Allowed(ctx, need)
	}
	httpx.OK(w, a.timelineEngine().Query(q, acc))
}

// handleTimelineObjects 列出可在时间线中选择的对象（含已删除、只在记录里出现过的对象）。
func (a *App) handleTimelineObjects(w http.ResponseWriter, r *http.Request) {
	if a.timeline == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "故障时间线不可用")
		return
	}
	acc := timelineAccess(r)
	module := r.URL.Query().Get("module")
	enabled := map[string]bool{systemModule: true, fileusers.ID: true, dnscreds.FileName: true}
	for _, e := range a.modules {
		enabled[e.mod.ID()] = e.enabled
	}
	visible := timeline.Access{Admin: acc.Admin, Module: func(id string) bool { return enabled[id] && acc.Module(id) }}
	read := func(name string) []byte {
		data, err := a.store.ReadRaw(name)
		if err != nil {
			return nil
		}
		return data
	}
	httpx.OK(w, a.timelineEngine().ListObjects(module, visible, read, time.Now().AddDate(0, 0, -timeline.DefaultMaxDays)))
}

// timelineAudit 把审计日志中属于查询模块（与对象）的记录转换为时间线条目。
// 对象只能按接口路径匹配：站点等嵌套对象随所在的上级对象整体保存，按最上层对象（如 listeners/<key>）匹配。
func (a *App) timelineAudit(q timeline.Query) []timeline.Entry {
	aq := audit.Query{Limit: 1000}
	if q.Module != "" && q.Module != systemModule {
		aq.Module = q.Module
	}
	var top string
	if q.Object != "" {
		parts := strings.SplitN(q.Object, "/", 3)
		top = "/" + strings.Join(parts[:min(2, len(parts))], "/")
	}
	var out []timeline.Entry
	for _, e := range a.audit.Search(aq).Entries {
		if !q.InRange(e.Time) {
			continue
		}
		if q.Module == systemModule && e.Module != "" {
			continue
		}
		if top != "" && !strings.Contains(e.Path+"/", top+"/") {
			continue
		}
		level := events.LevelInfo
		if e.Status >= 400 {
			level = events.LevelWarn
		}
		title := strings.TrimSpace(e.Method + " " + e.Path)
		if title == "" {
			title = e.Detail
		}
		data := map[string]string{}
		if e.Status != 0 {
			data["status"] = strconv.Itoa(e.Status)
		}
		if e.Detail != "" {
			data["detail"] = e.Detail
		}
		out = append(out, timeline.Entry{Record: timeline.Record{
			Time: e.Time, Kind: timeline.KindAudit, Level: level, Module: e.Module, Action: e.Category,
			Title: title, Actor: e.Actor, IP: e.IP, Data: data,
		}})
	}
	return out
}

// 时间线运行日志的取数上限：指定模块时每个模块最多 200 条；未指定模块时跨全部有读权限的模块，每个模块最多 50 条
const (
	timelineLogsOne = 200
	timelineLogsAll = 50
)

// timelineLogs 返回对象所属模块的运行日志，默认只取警告及以上，时间线级别选了信息或调试时按所选级别。
// 未指定模块时跨全部已开启且有读权限的模块取（每个模块最多 50 条），指定模块时最多 200 条。
// Web 服务的监听及其站点按监听器 key 精确匹配；其他对象按稳定 ID（obj 字段）匹配，旧日志按来源名称关联（nameMatched）。
// 同时返回取数范围，界面据此说明“只取了警告以上”“某模块达到上限”等，避免把空结果误认为没有问题。
func (a *App) timelineLogs(q timeline.Query) ([]timeline.Entry, *timeline.LogScope) {
	scope := &timeline.LogScope{Modules: []string{}, MinLevel: logbuf.LevelWarn, PerModule: timelineLogsOne}
	// 运行日志默认只取警告及以上；显式选择信息或调试级别时按所选。时间线本身的最低级别更严格（错误）时以它为准
	if q.LogLevel == logbuf.LevelInfo || q.LogLevel == logbuf.LevelDebug {
		scope.MinLevel = q.LogLevel
	}
	if q.Level == logbuf.LevelError {
		scope.MinLevel = logbuf.LevelError
	}
	type src struct {
		id  string
		buf *logbuf.Buffer
	}
	var list []src
	if q.Module == systemModule {
		list = append(list, src{systemModule, a.sysLogs})
	} else {
		for _, e := range a.modules {
			if e.enabled && (q.Module == "" || e.mod.ID() == q.Module) {
				list = append(list, src{e.mod.ID(), e.logs})
			}
		}
		if q.Module == "" {
			list = append([]src{{systemModule, a.sysLogs}}, list...)
			scope.PerModule = timelineLogsAll
		}
	}
	var out []timeline.Entry
	for _, s := range list {
		if q.Access != nil && !q.Access(s.id) {
			continue
		}
		f := &logbuf.Filter{MinLevel: scope.MinLevel, From: q.From, To: q.To}
		nameMatched := false
		if q.Object != "" && s.id == q.Module {
			parts := strings.Split(q.Object, "/")
			switch {
			case s.id == "webservice" && len(parts) >= 2 && parts[0] == "listeners":
				f.Listener = parts[1]
			default:
				name := a.timelineObjectName(s.id, q.Object)
				key := parts[len(parts)-1]
				if name == "" && key == "" {
					continue
				}
				f.Obj = &logbuf.ObjectCond{Key: key, Name: name}
				nameMatched = true
			}
		}
		scope.Modules = append(scope.Modules, s.id)
		entries := s.buf.Query(0, 0, scope.PerModule, f)
		if len(entries) >= scope.PerModule {
			scope.Capped = true
		}
		redact := q.Redact != nil && q.Redact(s.id)
		for _, e := range entries {
			if redact {
				redactLogEntry(&e)
			}
			out = append(out, timeline.Entry{
				Record:      timeline.Record{Time: e.Time, Kind: timeline.KindLog, Level: e.Level, Module: s.id, Message: e.Message},
				Source:      e.Source,
				NameMatched: nameMatched && e.Fields[logbuf.FieldObj] == "",
			})
		}
	}
	scope.Found = len(out)
	return out, scope
}

// timelineObjectName 从当前配置中查出对象的名称。
func (a *App) timelineObjectName(module, id string) string {
	name := module
	if module == systemModule {
		name = settingsName
	}
	data, err := a.store.ReadRaw(name)
	if err != nil {
		return ""
	}
	for _, o := range timeline.Objects(module, data) {
		if o.ID == id {
			return o.Name
		}
	}
	return ""
}

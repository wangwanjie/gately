package timeline

import (
	"github.com/wangwanjie/gately/internal/systz"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Entry 是时间线接口返回的一条记录。
type Entry struct {
	Record
	// Source 为运行日志的来源标签（KindLog）
	Source string `json:"source,omitempty"`
	// NameMatched 表示该条按名称（而不是稳定 ID）关联到对象：运行日志只带来源名称，
	// 同名对象的日志无法区分，界面据此提示
	NameMatched bool `json:"nameMatched,omitempty"`
}

// Query 是时间线查询条件。
type Query struct {
	// Module 为空表示全部模块
	Module string
	// Object 为对象路径（见 Object.ID），为空表示整个模块；包含其下级对象
	Object string
	From   time.Time
	To     time.Time
	// Kinds 为要包含的类别，空表示全部
	Kinds map[string]bool
	// Level 为最低级别（info / warn / error）
	Level string
	// Text 在标题、消息、对象名称、字段名中做不区分大小写的子串匹配
	Text  string
	Limit int
	// LogLevel 为运行日志的最低级别：默认只取警告及以上（概览与时间线的开销边界），显式选择 info 或 debug 时按所选
	LogLevel string
	// Access 判断能否读取某个模块的内容，由接口按请求身份设置；跨模块取运行日志时据此跳过没有权限的模块
	Access func(module string) bool `json:"-"`
	// Redact 判断某个模块的运行日志是否要按只读身份脱敏（没有该模块的写权限），由接口按请求身份设置；为 nil 时不脱敏
	Redact func(module string) bool `json:"-"`
}

// 查询上限
const (
	defaultLimit = 200
	maxLimit     = 1000
	// defaultRange 为未指定起点时回看的时长
	defaultRange = 7 * 24 * time.Hour
)

// ParseQuery 从查询参数解析条件：module、object、from、to（RFC 3339 或毫秒时间戳）、kinds（逗号分隔）、level、q、limit。
func ParseQuery(v url.Values, now time.Time) Query {
	q := Query{Module: strings.TrimSpace(v.Get("module")), Object: strings.Trim(strings.TrimSpace(v.Get("object")), "/"), Level: v.Get("level"), LogLevel: v.Get("logLevel"), Text: strings.TrimSpace(v.Get("q"))}
	q.From = parseTime(v.Get("from"))
	q.To = parseTime(v.Get("to"))
	if q.To.IsZero() {
		q.To = now
	}
	if q.From.IsZero() {
		q.From = q.To.Add(-defaultRange)
	}
	if ks := strings.TrimSpace(v.Get("kinds")); ks != "" {
		q.Kinds = map[string]bool{}
		for _, k := range strings.Split(ks, ",") {
			if k = strings.TrimSpace(k); k != "" {
				q.Kinds[k] = true
			}
		}
	}
	q.Limit, _ = strconv.Atoi(v.Get("limit"))
	if q.Limit <= 0 {
		q.Limit = defaultLimit
	}
	if q.Limit > maxLimit {
		q.Limit = maxLimit
	}
	return q
}

func parseTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	if ms, err := strconv.ParseInt(s, 10, 64); err == nil {
		return time.UnixMilli(ms)
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	return time.Time{}
}

// Want 判断查询是否包含类别 kind。
func (q Query) Want(kind string) bool {
	return len(q.Kinds) == 0 || q.Kinds[kind]
}

// MatchObject 判断记录的模块与对象是否命中查询（对象包含其下级对象）。
func (q Query) MatchObject(module string, obj *Object) bool {
	if q.Module != "" && module != q.Module {
		return false
	}
	if q.Object == "" {
		return true
	}
	if obj == nil {
		return false
	}
	return obj.ID == q.Object || strings.HasPrefix(obj.ID, q.Object+"/")
}

// InRange 判断时间是否在查询范围内（含两端）。
func (q Query) InRange(t time.Time) bool {
	return !t.Before(q.From) && !t.After(q.To)
}

func levelRank(l string) int {
	switch l {
	case "warn":
		return 1
	case "error":
		return 2
	}
	return 0
}

func (q Query) matchLevel(l string) bool {
	return q.Level == "" || levelRank(l) >= levelRank(q.Level)
}

func (q Query) matchText(e *Entry) bool {
	if q.Text == "" {
		return true
	}
	t := strings.ToLower(q.Text)
	hay := e.Title + " " + e.Message + " " + e.Action + " " + e.Source + " " + strings.Join(e.Fields, " ")
	if e.Object != nil {
		hay += " " + e.Object.Name + " " + e.Object.ID + " " + e.Object.Parent
	}
	for _, v := range e.Data {
		hay += " " + v
	}
	if e.Actor != "" {
		hay += " " + e.Actor
	}
	return strings.Contains(strings.ToLower(hay), t)
}

// Access 描述请求者能看到的内容。
type Access struct {
	// Module 判断能否读取模块 id 的内容；系统级记录（模块为空）对能访问时间线的身份都可见
	Module func(id string) bool
	// Admin 为管理员登录会话：只有管理员能看到审计记录与变更的操作者、来源地址（与审计日志的权限一致）
	Admin bool
}

func (a Access) allow(module string) bool {
	if module == "" {
		return true
	}
	return a.Module == nil || a.Module(module)
}

// Source 是额外的时间线来源，例如可用性监控模块的状态变化。返回的记录须已按查询过滤（对象、时间范围）。
type Source interface {
	TimelineEntries(q Query) []Entry
}

// Engine 合并各来源的记录。
type Engine struct {
	Rec *Recorder
	// Audit 返回时间范围内属于 module（为空表示全部）的审计记录，可为 nil
	Audit func(q Query) []Entry
	// Logs 返回对象相关的运行日志与本次取日志的范围说明，可为 nil
	Logs func(q Query) ([]Entry, *LogScope)
	// Sources 返回当前可用的额外来源（模块可能被关闭），可为 nil
	Sources func() []Source
	// Location 为实例时区，nil 时使用 time.Local
	Location func() *time.Location
}

// Result 是一页时间线。
type Result struct {
	Entries []Entry `json:"entries"`
	// Timezone、Offset 为实例时区名称与当前 UTC 偏移，界面按实例时区显示时间
	Timezone string `json:"timezone"`
	Offset   string `json:"offset"`
	// Truncated 表示匹配的记录超过上限，只返回了最新的 limit 条
	Truncated bool `json:"truncated"`
	// From、To 为实际查询的时间范围
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
	// Logs 说明运行日志部分的范围（是否包含、哪些模块、最低级别、每个模块的上限与是否截断），
	// 没有勾选运行日志类别时为 nil；界面据此解释空结果
	Logs *LogScope `json:"logs,omitempty"`
}

// LogScope 是时间线里运行日志部分的取数范围。
type LogScope struct {
	// Modules 为实际查询了运行日志的模块（已按读权限过滤）
	Modules []string `json:"modules"`
	// MinLevel 为最低级别：默认只取警告及以上，显式选择信息或调试级别时按所选
	MinLevel string `json:"minLevel"`
	// PerModule 为每个模块最多取的条数
	PerModule int `json:"perModule"`
	// Capped 为某个模块达到了上限，更早的日志没有取到
	Capped bool `json:"capped"`
	// Found 为取到的运行日志条数（合并其他来源与截断前）
	Found int `json:"found"`
}

// maxScanRecords 为单次查询最多扫描的记录行数（默认存储上限约 32 MiB，每行数百字节，足以覆盖常见范围）。
var maxScanRecords = 100000

// Query 按条件合并各来源的记录，按时间倒序返回。
func (e *Engine) Query(q Query, acc Access) Result {
	if q.Limit <= 0 {
		q.Limit = defaultLimit
	}
	loc := time.Local
	if e.Location != nil {
		if l := e.Location(); l != nil {
			loc = l
		}
	}
	var out []Entry
	// scanCapped 表示扫描行数到达 maxScanRecords 提前结束，结果可能不完整
	scanCapped := false
	add := func(en Entry) {
		if !acc.allow(en.Module) || !q.InRange(en.Time) || !q.matchLevel(en.Level) || !q.matchText(&en) {
			return
		}
		if !acc.Admin {
			// 只读账号与 API 令牌看不到审计信息：操作者与来源地址属于审计内容
			en.Actor, en.IP = "", ""
		}
		en.Time = en.Time.In(loc)
		out = append(out, en)
	}
	if e.Rec != nil && (q.Want(KindChange) || q.Want(KindEvent)) {
		// 多取一些，合并其他来源后再截断
		budget := q.Limit * 4
		scanned := 0
		e.Rec.Scan(q.From, func(r Record) bool {
			// 过滤条件很少命中时 budget 减不下来，按扫描行数封顶，避免每次请求解析整个存储
			scanned++
			if scanned > maxScanRecords {
				scanCapped = true
				return false
			}
			if r.Time.After(q.To) || !q.Want(r.Kind) || !q.MatchObject(r.Module, r.Object) {
				return true
			}
			before := len(out)
			add(Entry{Record: r})
			if len(out) > before {
				budget--
			}
			return budget > 0
		})
	}
	if e.Audit != nil && acc.Admin && q.Want(KindAudit) {
		for _, en := range e.Audit(q) {
			add(en)
		}
	}
	var logScope *LogScope
	if e.Logs != nil && q.Want(KindLog) {
		entries, scope := e.Logs(q)
		logScope = scope
		for _, en := range entries {
			add(en)
		}
	}
	if e.Sources != nil {
		for _, s := range e.Sources() {
			for _, en := range s.TimelineEntries(q) {
				if q.Want(en.Kind) {
					add(en)
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time.After(out[j].Time) })
	res := Result{Entries: out, From: q.From.In(loc), To: q.To.In(loc), Logs: logScope}
	if len(res.Entries) > q.Limit {
		res.Entries = res.Entries[:q.Limit]
		res.Truncated = true
	}
	if scanCapped {
		res.Truncated = true
	}
	if res.Entries == nil {
		res.Entries = []Entry{}
	}
	res.Timezone = systz.Name(loc)
	res.Offset = time.Now().In(loc).Format("-07:00")
	return res
}

// ObjectInfo 是对象选择列表中的一项。
type ObjectInfo struct {
	Object
	// Duplicate 表示同一模块、同类列表中还有同名的其他对象（界面附加上级名称与 ID 区分）
	Duplicate bool `json:"duplicate,omitempty"`
	// Deleted 表示对象已不在当前配置中，只出现在时间线记录里
	Deleted bool `json:"deleted,omitempty"`
}

// ListObjects 列出当前配置中的对象，以及时间线记录里出现过、已被删除的对象。read 返回配置内容，modules 为配置名到模块 ID 的映射。
func (e *Engine) ListObjects(module string, acc Access, read func(name string) []byte, since time.Time) []ObjectInfo {
	var out []ObjectInfo
	seen := map[string]bool{}
	if e.Rec != nil {
		e.Rec.mu.Lock()
		names := make(map[string]string, len(e.Rec.modules))
		for k, v := range e.Rec.modules {
			names[k] = v
		}
		e.Rec.mu.Unlock()
		keys := make([]string, 0, len(names))
		for k := range names {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, name := range keys {
			mod := names[name]
			if (module != "" && mod != module) || !acc.allow(mod) {
				continue
			}
			data := read(name)
			if data == nil {
				continue
			}
			for _, o := range Objects(mod, data) {
				out = append(out, ObjectInfo{Object: o})
				seen[mod+"|"+o.ID] = true
			}
		}
		scanned := 0
		e.Rec.Scan(since, func(r Record) bool {
			scanned++
			if scanned > maxScanRecords {
				return false
			}
			if r.Object == nil || r.Object.ID == SettingsObject || seen[r.Object.Module+"|"+r.Object.ID] {
				return true
			}
			if (module != "" && r.Object.Module != module) || !acc.allow(r.Object.Module) {
				return true
			}
			seen[r.Object.Module+"|"+r.Object.ID] = true
			out = append(out, ObjectInfo{Object: *r.Object, Deleted: true})
			return len(out) < 5000
		})
	}
	// 标记同名对象
	count := map[string]int{}
	for _, o := range out {
		count[o.Module+"|"+o.Kind+"|"+strings.ToLower(o.Name)]++
	}
	for i := range out {
		if count[out[i].Module+"|"+out[i].Kind+"|"+strings.ToLower(out[i].Name)] > 1 {
			out[i].Duplicate = true
		}
	}
	if out == nil {
		out = []ObjectInfo{}
	}
	return out
}

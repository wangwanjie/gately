package app

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/banlist"
	"github.com/wangwanjie/gately/internal/diag"
	"github.com/wangwanjie/gately/internal/fsperm"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/i18n"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/sysstat"
)

// logsDir 是配置目录下保存运行日志的子目录：logs/<模块 ID>.log，系统日志为 logs/gately.log。
// 设置了日志目录（Settings.LogDir）时改用该目录。备份只收集配置目录顶层的 *.json，不会包含日志。
const logsDir = "logs"

// 访问日志（Web 服务）归档的默认保留策略
const (
	defaultAccessLogDays = 7
	defaultAccessLogMB   = 32
	// accessLogDiskShare 为默认总大小占日志所在分区容量的最大比例（1/20 即 5%）：
	// 闪存只有几十 MB 的路由器上自动调低，避免日志占满存储
	accessLogDiskShare = 20
)

// logDirPath 返回运行日志的保存目录。
func (a *App) logDirPath(s Settings) string {
	if s.LogDir != "" {
		return s.LogDir
	}
	return filepath.Join(a.opts.ConfigDir, logsDir)
}

// persistLogs 按设置开启或关闭一个日志缓冲的落盘；source 为模块 ID，系统日志使用 settingsName。
// access 为 true 表示访问日志，按天归档并压缩，按访问日志的保留天数与总大小清理。
func (a *App) persistLogs(buf *logbuf.Buffer, source string, access bool, s Settings) {
	if s.DisableLogPersist {
		buf.ClosePersist()
		return
	}
	dir := a.logDirPath(s)
	path := filepath.Join(dir, source+".log")
	opt := logbuf.PersistOptions{FileBytes: int64(s.LogFileMB) << 20}
	if access {
		opt = logbuf.PersistOptions{Archive: true, KeepDays: accessLogDays(s), KeepBytes: accessLogBytes(s, dir)}
	}
	if err := buf.PersistWith(path, opt); err != nil {
		// 落盘失败不影响运行，日志仍保留在内存
		a.logger.Printf("开启日志落盘失败（%s）: %v", path, err)
	}
}

// accessLogDays 返回访问日志归档的保留天数。
func accessLogDays(s Settings) int {
	if s.AccessLogDays > 0 {
		return s.AccessLogDays
	}
	return defaultAccessLogDays
}

// accessLogBytes 返回访问日志的总大小上限：填写了就用填写的值，否则为默认值，
// 但不超过日志所在分区容量的 1/accessLogDiskShare，也不低于允许填写的最小值。
func accessLogBytes(s Settings, dir string) int64 {
	if s.AccessLogMB > 0 {
		return int64(s.AccessLogMB) << 20
	}
	limit := int64(defaultAccessLogMB) << 20
	if d := sysstat.DiskUsage(dir); d != nil {
		limit = min(limit, int64(d.Total/accessLogDiskShare))
	}
	return max(limit, int64(minAccessLogMB)<<20)
}

// applyLogPersist 把日志落盘设置应用到系统日志与全部模块日志。
func (a *App) applyLogPersist(s Settings) {
	a.persistLogs(a.sysLogs, settingsName, false, s)
	for _, e := range a.modules {
		_, access := e.mod.(module.AccessLogger)
		a.persistLogs(e.logs, e.mod.ID(), access, s)
	}
}

// closeLogs 把尚未写盘的日志写入文件并停止落盘，同时等回显到标准错误输出的内容写完，在退出或重启前调用。
func (a *App) closeLogs() {
	a.sysLogs.ClosePersist()
	for _, e := range a.modules {
		e.logs.ClosePersist()
	}
	// 网卡流量统计随日志一起落盘，重启与退出前都会经过这里
	a.netTraffic.Flush()
	a.echo.Flush()
}

// stderrEcho 为进程共用的标准错误输出回显，首次使用时创建
var stderrEcho = sync.OnceValue(func() *logbuf.Echo {
	return logbuf.NewEcho(os.Stderr, echoTranslate)
})

// StderrEcho 返回进程共用的日志回显：运行日志经它异步写到标准错误输出并按服务端语言翻译。
// 主程序把标准库 log 的输出也接到它上面，并在退出前调用它的 Flush。
func StderrEcho() *logbuf.Echo {
	return stderrEcho()
}

// echoTranslate 把回显的日志翻译为服务端语言。日志带着格式串时一次查表得到译文，见 i18n.TrFormat。
func echoTranslate(source, msg, format string, args logbuf.ArgLens) (string, string) {
	lang := i18n.ServerLang()
	if lang == i18n.SourceLang {
		return source, msg
	}
	return i18n.TrLogSource(lang, source), i18n.TrFormatLines(lang, format, msg, args.Slice())
}

// translateLogMessage 按 lang 翻译一条日志的内容。
func translateLogMessage(lang string, e *logbuf.Entry) string {
	return i18n.TrFormat(lang, e.Format, e.Message, e.Args.Slice())
}

// translateLogEntries 把日志接口返回的日志按 lang 翻译：来源、内容与字段值，与翻译中间件对日志接口的处理范围相同。
// 字段表与缓冲中的日志共用，有字段需要翻译时换成新的表，不修改原日志。
func translateLogEntries(lang string, entries []logbuf.Entry) {
	for i := range entries {
		e := &entries[i]
		e.Message = translateLogMessage(lang, e)
		e.Source = i18n.Tr(lang, e.Source)
		var fields logbuf.Fields
		for k, v := range e.Fields {
			tr := i18n.Tr(lang, v)
			if tr == v {
				continue
			}
			if fields == nil {
				fields = make(logbuf.Fields, len(e.Fields))
				for k2, v2 := range e.Fields {
					fields[k2] = v2
				}
			}
			fields[k] = tr
		}
		if fields != nil {
			e.Fields = fields
		}
	}
}

// 日志级别设置：环境变量名与默认值
const (
	logLevelEnv     = "GATELY_LOG_LEVEL"
	defaultLogLevel = logbuf.LevelInfo
)

// effectiveLogLevel 返回实际生效的日志级别：优先使用设置中的级别，其次是环境变量 GATELY_LOG_LEVEL，都没有时为 info。
// 无法识别的值（手工改坏的配置文件、写错的环境变量）当作没有设置。
func effectiveLogLevel(s Settings) string {
	if logbuf.ValidLevel(s.LogLevel) {
		return s.LogLevel
	}
	if l := strings.ToLower(strings.TrimSpace(os.Getenv(logLevelEnv))); logbuf.ValidLevel(l) {
		return l
	}
	return defaultLogLevel
}

// applyLogLevel 把日志级别应用到系统日志与全部模块日志。
// 开启了临时调试日志的模块保持调试级别，到期后恢复为这里设置的级别。
func (a *App) applyLogLevel(s Settings) {
	a.applyLogLevelTo("system", a.sysLogs, s)
	for _, e := range a.modules {
		a.applyLogLevelTo(e.mod.ID(), e.logs, s)
	}
}

// validateLogDir 校验日志目录的格式：必须是绝对路径，不能是根目录，不能含控制字符。
func validateLogDir(dir string) error {
	if dir == "" {
		return nil
	}
	if len(dir) > maxLogDirLen || strings.ContainsFunc(dir, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return errors.New("日志目录无效")
	}
	if !filepath.IsAbs(dir) {
		return errors.New("日志目录必须是绝对路径")
	}
	if filepath.Dir(dir) == dir {
		return errors.New("日志目录不能是根目录")
	}
	return nil
}

// checkLogDir 确认日志目录可用：不是配置目录本身（日志与配置文件混在一起，备份与权限收紧都会受影响），
// 不是已有的普通文件，能创建并写入。会按需创建目录（权限 0700）。
func (a *App) checkLogDir(dir string) error {
	if abs, err := filepath.Abs(a.opts.ConfigDir); err == nil && filepath.Clean(abs) == dir {
		return errors.New("日志目录不能是配置目录本身，可以使用其中的子目录")
	}
	if st, err := os.Stat(dir); err == nil {
		if !st.IsDir() {
			return errors.New("日志目录已存在同名文件")
		}
	} else if err := fsperm.MkdirAll(dir, 0o700); err != nil {
		// 新建的目录设为 0700；已存在的目录不改权限，日志文件本身总是 0600
		return fmt.Errorf("无法创建日志目录: %v", err)
	}
	f, err := os.CreateTemp(dir, ".gately-write-test-*")
	if err != nil {
		return fmt.Errorf("日志目录不可写: %v", err)
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return nil
}

// privatePaths 是配置目录下保存敏感内容的文件与子目录（支持通配符）：配置、令牌、配置历史、
// frp 生成的配置、审计与运行日志、崩溃记录与运行标记、IP 列表缓存、入侵防护的封禁记录、本地备份、恢复前的备份与 Tailscale、NetBird 状态。
// bin/ 等存放用户程序的目录不在其中。
var privatePaths = []string{"*.json", "audit.log*", "crash.log*", "crash-run.*", auth.ResetFile, logsDir, "history", "frp", "iplists", "guard", "backups", "backup-*", "tailscale", "netbird"}

// tightenConfigDir 收紧配置目录下敏感文件的权限，修复旧版本在会忽略创建权限的文件系统
// （如飞牛 fnOS 的 trimacl 卷）上创建的 0755 文件，返回改动的数量。
func tightenConfigDir(dir string) int {
	n := 0
	for _, pattern := range privatePaths {
		matches, _ := filepath.Glob(filepath.Join(dir, pattern))
		for _, p := range matches {
			n += fsperm.Tighten(p)
		}
	}
	return n
}

// logFilterParams 是日志接口支持的过滤参数，接口文档据此列出查询参数。
var logFilterParams = []string{"level", "source", "q", "exclude", "ip", "host", "site", "listener", "status", "hideBanned", "hideAdmin", "from", "to", "after", "minDur", "rule", "rid", "objKey", "objName", "objText", "field"}

// parseLogFilter 解析日志过滤参数：
//   - level：最低级别（debug、info、warn、error）
//   - source：来源标签，精确匹配
//   - q：关键词，空格分隔表示同时包含，双引号包住短语，前缀 - 表示排除
//   - exclude：不包含的关键词，空格分隔，双引号包住短语，包含其中任意一个即排除；与 q 为“且”的关系
//   - ip：客户端地址，支持完整地址、CIDR 与地址片段，多个以逗号分隔，前缀 ! 或 - 表示排除
//   - host：站点名称或域名的一部分
//   - site：站点名称，不区分大小写完整匹配（访问日志的 site 字段），用于只看某个站点的日志
//   - listener：Web 服务监听器 key，完整匹配，用于区分同名站点或同名监听器（如分开监听的 IPv4、IPv6）
//   - status：状态码，如 404、4xx、500-599，多个以逗号分隔
//   - hideBanned：为 1 时隐藏被封禁来源的访问日志：封禁后被拒绝的请求，以及当前仍在封禁中的来源的全部请求（包括触发封禁的请求）
//   - hideAdmin：为 1 时隐藏带管理后台登录态的请求（管理员经站点反代访问后台产生的访问日志）
//   - from、to：时间范围，RFC 3339 格式或毫秒时间戳
//   - minDur：最小耗时（毫秒），只返回 dur 字段不小于该值的访问日志（慢请求）
//   - rule：规则 ID，完整匹配（WAF 命中、入侵防护）
//   - rid：关联 ID，完整匹配：同一个 Web 请求的访问日志、WAF 与入侵防护记录，或同一次任务执行与它触发的通知
//   - objKey、objName、objText：按对象查看。带 obj 字段的日志按 objKey 精确匹配；没有该字段的旧日志按名称关联
//     （来源等于 objName 或以「:objName」结尾；objText=1 时消息里出现名称也算）
//   - field：字段条件，可重复，key:value 表示字段等于该值，只写 key 表示带有该字段（例如 stage:issue）
//   - after：只返回序号大于该值的日志，日志页「从现在看」建立的查看边界（取自响应头 X-Log-Head）
//
// 没有任何过滤条件时返回 nil；参数无效时返回错误信息（完整字面量，便于翻译）。
func parseLogFilter(q url.Values) (*logbuf.Filter, string) {
	f := &logbuf.Filter{
		Source: strings.TrimSpace(q.Get("source")),
		Host:   strings.ToLower(strings.TrimSpace(q.Get("host"))),
		Site:   strings.TrimSpace(q.Get("site")),
		// 监听器 key 只在 Web 服务日志里出现，其他模块的日志没有该字段，带上时不会匹配任何日志
		Listener: strings.TrimSpace(q.Get("listener")),
		IP:       logbuf.ParseIP(q.Get("ip")),
	}
	if lv := q.Get("level"); lv != "" && lv != "all" {
		if !logbuf.ValidLevel(lv) {
			return nil, "level 参数无效"
		}
		f.MinLevel = lv
	}
	f.Terms, f.Excludes = logbuf.ParseKeywords(q.Get("q"))
	// exclude 中的词全部视为排除词，写不写前缀 - 都一样
	exTerms, exExcludes := logbuf.ParseKeywords(q.Get("exclude"))
	f.Excludes = append(append(f.Excludes, exTerms...), exExcludes...)
	// 只是隐藏，日志本身照常保存，关闭后可以查到
	if boolParam(q.Get("hideBanned")) {
		f.Hide = append(f.Hide, logbuf.FieldCond{Key: logbuf.FieldDeny, Value: logbuf.DenyBan})
		// 触发封禁的请求发生在封禁之前，没有 deny 标记；封禁后由防火墙丢弃的包也不再产生日志。
		// 按当前封禁列表隐藏这些来源的全部请求，解封或到期后重新显示
		f.HideIP = func(ip string) bool {
			a, err := netip.ParseAddr(ip)
			return err == nil && banlist.Default.Banned(a)
		}
	}
	if boolParam(q.Get("hideAdmin")) {
		f.Hide = append(f.Hide, logbuf.FieldCond{Key: logbuf.FieldAdmin})
	}
	if v := strings.TrimSpace(q.Get("status")); v != "" {
		st, ok := logbuf.ParseStatus(v)
		if !ok {
			return nil, "状态码格式无效，可填写 404、4xx 或 500-599"
		}
		f.Status = st
	}
	if v := strings.TrimSpace(q.Get("minDur")); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			return nil, "minDur 参数无效"
		}
		f.MinDur = n
	}
	if k, n := strings.TrimSpace(q.Get("objKey")), strings.TrimSpace(q.Get("objName")); k != "" || n != "" {
		f.Obj = &logbuf.ObjectCond{Key: k, Name: n, Text: boolParam(q.Get("objText"))}
	}
	for _, v := range q["field"] {
		k, val, _ := strings.Cut(strings.TrimSpace(v), ":")
		if k == "" || len(f.Need) >= 8 {
			return nil, "field 参数无效"
		}
		f.Need = append(f.Need, logbuf.FieldCond{Key: k, Value: val})
	}
	f.Rule = strings.TrimSpace(q.Get("rule"))
	f.RID = strings.TrimSpace(q.Get("rid"))
	if v := strings.TrimSpace(q.Get("after")); v != "" {
		n, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			return nil, "after 参数无效"
		}
		f.After = n
	}
	var ok bool
	if f.From, ok = parseLogTime(q.Get("from")); !ok {
		return nil, "from 参数无效"
	}
	if f.To, ok = parseLogTime(q.Get("to")); !ok {
		return nil, "to 参数无效"
	}
	if !f.From.IsZero() && !f.To.IsZero() && f.From.After(f.To) {
		return nil, "from 不能晚于 to"
	}
	if f.Empty() {
		return nil, ""
	}
	return f, ""
}

// boolParam 判断开关类查询参数是否开启（1 或 true）。
func boolParam(v string) bool {
	v = strings.TrimSpace(v)
	return v == "1" || strings.EqualFold(v, "true")
}

// minLogTimeMsDigits 为毫秒时间戳的最少位数：12 位对应 1973 年起的时间，
// 更短的纯数字（例如 2026）多半是只填了年份，按时间戳解析会变成 1970 年，直接视为无效
const minLogTimeMsDigits = 12

// parseLogTime 解析 RFC 3339 时间或毫秒时间戳（至少 12 位数字），空串返回零值。
func parseLogTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, true
	}
	if ms, err := strconv.ParseInt(s, 10, 64); err == nil {
		if len(strings.TrimLeft(s, "+-")) < minLogTimeMsDigits {
			return time.Time{}, false
		}
		return time.UnixMilli(ms), true
	}
	t, err := time.Parse(time.RFC3339, s)
	return t, err == nil
}

// logSourcesHandler 返回日志的全部来源标签（按名称排序）：日志中出现过的来源（含落盘记录），
// 加上模块配置中的来源（mod 实现 module.LogSourcer 时），日志页的来源下拉据此列出，不依赖已加载的日志。
func (a *App) logSourcesHandler(buf *logbuf.Buffer, mod module.Module) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		set := map[string]struct{}{}
		for _, s := range buf.Sources() {
			set[s] = struct{}{}
		}
		if ls, ok := mod.(module.LogSourcer); ok {
			for _, s := range ls.LogSources() {
				if s != "" {
					set[s] = struct{}{}
				}
			}
		}
		out := make([]string, 0, len(set))
		for s := range set {
			out = append(out, s)
		}
		sort.Strings(out)
		httpx.OK(w, out)
	}
}

// 导出格式
const (
	exportJSONL = "jsonl"
	exportCSV   = "csv"
)

// exportFieldKeys 为 CSV 导出的结构化字段列，与日志页可筛选的字段一致
var exportFieldKeys = []string{logbuf.FieldIP, logbuf.FieldHost, logbuf.FieldSite, logbuf.FieldStatus, logbuf.FieldMethod, logbuf.FieldPath, logbuf.FieldDur, logbuf.FieldUpstream, logbuf.FieldRule, logbuf.FieldUser, logbuf.FieldDeny, logbuf.FieldRID}

// 导出格式之外的另一种：纯文本，每行一条完整记录（时间含时区、级别、来源、消息与字段），与界面「复制完整记录」一致
const exportTXT = "txt"

// exportOptions 是一次导出的公共设置：格式、语言、是否脱敏与原文
type exportOptions struct {
	format string
	// lang 为导出内容的语言；raw 为 true 时导出服务端记录的原文
	lang string
	raw  bool
	// readonly 为只读身份：与查看时一样做凭据脱敏
	readonly bool
	// share 为「脱敏导出」：按诊断包规则脱敏，同一文件里相同的值用同一个代号
	share *diag.Redactor
}

// parseExportOptions 解析导出参数：format（jsonl、csv、txt）、lang、raw、redact（share 为脱敏导出）
func (a *App) parseExportOptions(r *http.Request) (exportOptions, string) {
	q := r.URL.Query()
	o := exportOptions{format: strings.ToLower(strings.TrimSpace(q.Get("format")))}
	if o.format == "" {
		o.format = exportJSONL
	}
	if o.format != exportJSONL && o.format != exportCSV && o.format != exportTXT {
		return o, "format 参数无效，可选 jsonl、csv 或 txt"
	}
	// 下载链接带不上界面语言的 Accept-Language，前端通过 lang 参数指定，关键词匹配与导出内容都按它翻译
	o.lang = i18n.RequestLang(r)
	if l := i18n.FromAcceptLanguage(q.Get("lang")); l != "" {
		o.lang = l
	}
	o.raw = boolParam(q.Get("raw"))
	if o.raw {
		o.lang = i18n.SourceLang
	}
	o.readonly = needsRedaction(r)
	switch q.Get("redact") {
	case "":
	case "share":
		o.share = diag.NewRedactor(a.opts.ConfigDir).WithAliases()
	default:
		return o, "redact 参数无效"
	}
	return o, ""
}

// translateFilter 让过滤条件按导出语言匹配译文
func (o exportOptions) translateFilter(f *logbuf.Filter) {
	if f != nil && o.lang != i18n.SourceLang {
		lang := o.lang
		f.Translate = func(s string) string { return i18n.Tr(lang, s) }
		f.TranslateMessage = func(e *logbuf.Entry) string { return translateLogMessage(lang, e) }
	}
}

// startExport 写出附件响应头并返回逐条写出的函数与结束时调用的 finish。module 不为空串时每条带模块列（跨模块导出）
func (o exportOptions) startExport(w http.ResponseWriter, name string, multi bool) (write func(module string, e *logbuf.Entry) error, finish func() error) {
	ext, ctype := "jsonl", "application/x-ndjson; charset=utf-8"
	switch o.format {
	case exportCSV:
		ext, ctype = "csv", "text/csv; charset=utf-8"
	case exportTXT:
		ext, ctype = "txt", "text/plain; charset=utf-8"
	}
	suffix := ""
	if o.share != nil {
		suffix = "-redacted"
	}
	// 文件名只含模块 ID（字母、数字与连字符）与时间，无需转义
	filename := fmt.Sprintf("gately-%s-logs-%s%s.%s", name, time.Now().Format("20060102-150405"), suffix, ext)
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	tr := func(s string) string { return s }
	trMsg := func(e *logbuf.Entry) string { return e.Message }
	if o.lang != i18n.SourceLang {
		lang := o.lang
		tr = func(s string) string { return i18n.Tr(lang, s) }
		trMsg = func(e *logbuf.Entry) string { return translateLogMessage(lang, e) }
	}
	// 只读身份看日志接口时，JSON 响应经 redactReadOnly 脱敏（消息中的地址凭据等）；
	// 导出不是 JSON、会绕过那一层，这里逐条做同样的脱敏，再按语言翻译；脱敏导出在此之后再按分享规则处理
	prepare := func(module string, e *logbuf.Entry) logbuf.Entry {
		out := *e
		if o.readonly {
			redactLogEntry(&out)
		}
		out.Source = tr(out.Source)
		// 脱敏改动过内容时格式串与内容对不上，translateLogMessage 会自动改为整句翻译
		out.Message = trMsg(&out)
		if o.share != nil {
			se := redactShareEntry(o.share, shareEntry{Time: out.Time, Level: out.Level, Module: module, Source: out.Source, Message: out.Message, Fields: out.Fields})
			out.Source, out.Message, out.Fields = se.Source, se.Message, logbuf.Fields(se.Fields)
		}
		return out
	}
	bw := bufio.NewWriterSize(w, 64<<10)
	switch o.format {
	case exportCSV:
		cw := csv.NewWriter(bw)
		// UTF-8 BOM：Excel 据此按 UTF-8 打开，中文不乱码
		_, _ = bw.WriteString("\ufeff")
		head := append([]string{"time", "level", "source", "message"}, exportFieldKeys...)
		if multi {
			head = append([]string{"module"}, head...)
		}
		_ = cw.Write(head)
		row := make([]string, len(head))
		write = func(module string, e *logbuf.Entry) error {
			out := prepare(module, e)
			i := 0
			if multi {
				row[0] = csvCell(module)
				i = 1
			}
			row[i] = out.Time.Format(time.RFC3339Nano)
			row[i+1] = out.Level
			row[i+2] = csvCell(out.Source)
			row[i+3] = csvCell(out.Message)
			for j, k := range exportFieldKeys {
				row[i+4+j] = csvCell(out.Fields[k])
			}
			if err := cw.Write(row); err != nil {
				return err
			}
			// csv.Writer 自带缓冲，写到底层 bufio 后由它攒成大块输出
			cw.Flush()
			return cw.Error()
		}
	case exportTXT:
		write = func(module string, e *logbuf.Entry) error {
			out := prepare(module, e)
			_, err := bw.WriteString(exportLine(module, &out) + "\n")
			return err
		}
	default:
		enc := json.NewEncoder(bw)
		enc.SetEscapeHTML(false)
		write = func(module string, e *logbuf.Entry) error {
			out := prepare(module, e)
			if multi {
				return enc.Encode(multiEntry{Module: module, Entry: out})
			}
			return enc.Encode(out)
		}
	}
	return write, bw.Flush
}

// exportFieldOrder 为纯文本导出的字段顺序：常用字段在前，其余按名称排序（与界面复制一致）
var exportFieldOrder = []string{logbuf.FieldIP, logbuf.FieldHost, logbuf.FieldSite, logbuf.FieldStatus, logbuf.FieldMethod, logbuf.FieldPath, logbuf.FieldDur, logbuf.FieldUpstream, logbuf.FieldRule, logbuf.FieldUser, logbuf.FieldDeny, logbuf.FieldRID, logbuf.FieldListener}

// exportLine 返回一条日志的纯文本：时间（含时区）、级别、模块、来源、消息与字段；字段值含空白或引号时加引号，
// 消息中的换行转义为 \n，一行一条，避免伪造记录行
func exportLine(module string, e *logbuf.Entry) string {
	var b strings.Builder
	b.WriteString(e.Time.Format("2006-01-02 15:04:05.000 -07:00"))
	b.WriteByte(' ')
	b.WriteString(strings.ToUpper(e.Level))
	if module != "" {
		b.WriteString(" {" + module + "}")
	}
	if e.Source != "" {
		b.WriteString(" [" + e.Source + "]")
	}
	b.WriteByte(' ')
	b.WriteString(strings.NewReplacer("\r", "\\r", "\n", "\\n").Replace(e.Message))
	keys := make([]string, 0, len(e.Fields))
	seen := map[string]bool{}
	for _, k := range exportFieldOrder {
		if e.Fields[k] != "" {
			keys = append(keys, k)
			seen[k] = true
		}
	}
	var rest []string
	for k, v := range e.Fields {
		if !seen[k] && v != "" {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	for _, k := range append(keys, rest...) {
		v := e.Fields[k]
		if strings.ContainsAny(v, " \t\r\n\"=") {
			v = strconv.Quote(v)
		}
		b.WriteString(" " + k + "=" + v)
	}
	return b.String()
}

// logExportHandler 按过滤条件导出全部日志（含落盘的历史文件与归档），以附件形式流式返回。
// name 用于文件名（模块 ID 或 system）。format 为 jsonl（默认，每行一条 JSON）、csv 或 txt（与界面「复制完整记录」相同的纯文本）。
// 日志按 lang 参数或请求语言翻译，raw=1 导出原文；redact=share 为脱敏导出（与「脱敏复制」规则相同，同一文件里相同的值用同一个代号）。
// 过滤参数与日志接口相同（含查看边界 after）。
func (a *App) logExportHandler(buf *logbuf.Buffer, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		o, msg := a.parseExportOptions(r)
		if msg != "" {
			httpx.Error(w, http.StatusBadRequest, "%s", msg)
			return
		}
		f, msg := parseLogFilter(r.URL.Query())
		if msg != "" {
			httpx.Error(w, http.StatusBadRequest, "%s", msg)
			return
		}
		o.translateFilter(f)
		write, finish := o.startExport(w, name, false)
		err := buf.Export(r.Context(), f, func(e *logbuf.Entry) error { return write("", e) })
		if ferr := finish(); err == nil {
			err = ferr
		}
		// 响应头已经发出，出错只能中断输出；客户端断开（取消下载）属于正常情况，不记录
		if err != nil && r.Context().Err() == nil {
			a.logger.Printf("导出日志（%s）中断: %v", name, err)
		}
	}
}

// 跨模块导出的条数上限（每个模块的默认与最多）：各模块合并后按时间排序再写出，需要先读进内存
const (
	multiExportDefault = 50000
	multiExportMax     = 200000
)

// multiExportTotal 为跨模块导出合计保留的条数上限：模块很多时每个模块各取 max 条会让内存随模块数成倍增长，
// 合计超过它时只保留最新的部分（测试中可调小）
var multiExportTotal = multiExportMax

// handleLogsMultiExport 跨模块导出：modules、过滤参数与跨模块查询相同，格式与单模块导出相同（多一列模块）。
// 各模块取最新的 max 条（默认 5 万，最多 20 万）合并后按时间排序写出，合计最多保留最新的 20 万条；
// 有模块达到上限或合计被截断时响应头 X-Log-Truncated 为 1。
func (a *App) handleLogsMultiExport(w http.ResponseWriter, r *http.Request) {
	o, msg := a.parseExportOptions(r)
	if msg != "" {
		httpx.Error(w, http.StatusBadRequest, "%s", msg)
		return
	}
	q := r.URL.Query()
	max := multiExportDefault
	if v := q.Get("max"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			httpx.Error(w, http.StatusBadRequest, "max 参数无效")
			return
		}
		max = min(n, multiExportMax)
	}
	f, msg := parseLogFilter(q)
	if msg != "" {
		httpx.Error(w, http.StatusBadRequest, "%s", msg)
		return
	}
	var all []multiEntry
	truncated := false
	ids := strings.Split(q.Get("modules"), ",")
	if strings.TrimSpace(q.Get("modules")) == "" {
		ids = []string{"system"}
		for _, e := range a.modules {
			ids = append(ids, e.mod.ID())
		}
	}
	seen := map[string]bool{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		buf, enabled, ok := a.logBufferOf(id)
		need := id + ":read"
		if id == "system" {
			need = "logs:read"
		}
		if !ok || !enabled || !auth.Allowed(r.Context(), need) {
			continue
		}
		var mf *logbuf.Filter
		if f != nil {
			c := *f
			mf = &c
		}
		o.translateFilter(mf)
		list := buf.QueryContext(r.Context(), 0, 0, max, mf)
		if len(list) >= max {
			truncated = true
		}
		// 没有该模块写权限的身份按只读脱敏
		ro := !auth.Allowed(r.Context(), strings.TrimSuffix(need, ":read")+":write")
		for _, e := range list {
			if ro {
				redactLogEntry(&e)
			}
			all = append(all, multiEntry{Module: id, Entry: e})
		}
		// 每合并一个模块就检查合计：超过上限时按时间排序只留最新的部分，内存峰值不随模块数增长
		if len(all) > multiExportTotal {
			sort.Slice(all, func(i, j int) bool { return keyOf(all[i]).less(keyOf(all[j])) })
			all = slices.Clone(all[len(all)-multiExportTotal:])
			truncated = true
		}
	}
	sort.Slice(all, func(i, j int) bool { return keyOf(all[i]).less(keyOf(all[j])) })
	if truncated {
		w.Header().Set("X-Log-Truncated", "1")
	}
	write, finish := o.startExport(w, "multi", true)
	var err error
	for i := range all {
		if err = r.Context().Err(); err != nil {
			break
		}
		if err = write(all[i].Module, &all[i].Entry); err != nil {
			break
		}
	}
	if ferr := finish(); err == nil {
		err = ferr
	}
	if err != nil && r.Context().Err() == nil {
		a.logger.Printf("导出日志（多个模块）中断: %v", err)
	}
}

// csvCell 防止 CSV 公式注入：以 = + - @ 或制表符、回车开头的单元格在表格软件里会被当作公式执行，
// 日志中的路径、User-Agent 等来自访客，前面加单引号按文本显示。
func csvCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// redactLogEntry 对一条日志做与 redactReadOnly 相同的脱敏：消息、来源与字段值中的地址凭据，
// 以及名称像密码、令牌的字段。字段表与缓冲中的日志共用，这里换成新的表，不修改原日志。
func redactLogEntry(e *logbuf.Entry) {
	if s, ok := redactJSON(e.Message).(string); ok {
		e.Message = s
	}
	if s, ok := redactJSON(e.Source).(string); ok {
		e.Source = s
	}
	if len(e.Fields) == 0 {
		return
	}
	m := make(map[string]any, len(e.Fields))
	for k, v := range e.Fields {
		m[k] = v
	}
	redactJSON(m)
	fields := make(logbuf.Fields, len(m))
	for k, v := range m {
		if s, ok := v.(string); ok {
			fields[k] = s
		}
	}
	e.Fields = fields
}

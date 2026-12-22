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
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/banlist"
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
func (a *App) applyLogLevel(s Settings) {
	level := effectiveLogLevel(s)
	a.sysLogs.SetMinLevel(level)
	for _, e := range a.modules {
		e.logs.SetMinLevel(level)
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
var logFilterParams = []string{"level", "source", "q", "exclude", "ip", "host", "site", "listener", "status", "hideBanned", "hideAdmin", "from", "to", "after"}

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
var exportFieldKeys = []string{logbuf.FieldIP, logbuf.FieldHost, logbuf.FieldSite, logbuf.FieldStatus, logbuf.FieldMethod, logbuf.FieldPath, logbuf.FieldRule, logbuf.FieldUser, logbuf.FieldDeny}

// logExportHandler 按过滤条件导出全部日志（含落盘的历史文件与归档），以附件形式流式返回。
// name 用于文件名（模块 ID 或 system）。format 为 jsonl（默认，每行一条 JSON）或 csv。
// 日志按 lang 参数或请求语言翻译，与日志页看到的一致；过滤参数与日志接口相同。
func (a *App) logExportHandler(buf *logbuf.Buffer, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		format := strings.ToLower(strings.TrimSpace(q.Get("format")))
		if format == "" {
			format = exportJSONL
		}
		if format != exportJSONL && format != exportCSV {
			httpx.Error(w, http.StatusBadRequest, "format 参数无效，可选 jsonl 或 csv")
			return
		}
		f, msg := parseLogFilter(q)
		if msg != "" {
			httpx.Error(w, http.StatusBadRequest, "%s", msg)
			return
		}
		// 下载链接带不上界面语言的 Accept-Language，前端通过 lang 参数指定，关键词匹配与导出内容都按它翻译
		lang := i18n.RequestLang(r)
		if l := i18n.FromAcceptLanguage(q.Get("lang")); l != "" {
			lang = l
		}
		tr := func(s string) string { return s }
		trMsg := func(e *logbuf.Entry) string { return e.Message }
		if lang != i18n.SourceLang {
			tr = func(s string) string { return i18n.Tr(lang, s) }
			trMsg = func(e *logbuf.Entry) string { return translateLogMessage(lang, e) }
			if f != nil {
				f.Translate = tr
				f.TranslateMessage = trMsg
			}
		}
		ext, ctype := "jsonl", "application/x-ndjson; charset=utf-8"
		if format == exportCSV {
			ext, ctype = "csv", "text/csv; charset=utf-8"
		}
		// 文件名只含模块 ID（字母、数字与连字符）与时间，无需转义
		filename := fmt.Sprintf("gately-%s-logs-%s.%s", name, time.Now().Format("20060102-150405"), ext)
		h := w.Header()
		h.Set("Content-Type", ctype)
		h.Set("Content-Disposition", `attachment; filename="`+filename+`"`)
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		// 只读身份看日志接口时，JSON 响应经 redactReadOnly 脱敏（消息中的地址凭据等）；
		// 导出不是 JSON、会绕过那一层，这里逐条做同样的脱敏，再按语言翻译
		redact := needsRedaction(r)
		prepare := func(e *logbuf.Entry) logbuf.Entry {
			out := *e
			if redact {
				redactLogEntry(&out)
			}
			out.Source = tr(out.Source)
			// 脱敏改动过内容时格式串与内容对不上，translateLogMessage 会自动改为整句翻译
			out.Message = trMsg(&out)
			return out
		}
		bw := bufio.NewWriterSize(w, 64<<10)
		var write func(e *logbuf.Entry) error
		if format == exportCSV {
			cw := csv.NewWriter(bw)
			// UTF-8 BOM：Excel 据此按 UTF-8 打开，中文不乱码
			_, _ = bw.WriteString("\ufeff")
			_ = cw.Write(append([]string{"time", "level", "source", "message"}, exportFieldKeys...))
			row := make([]string, 4+len(exportFieldKeys))
			write = func(e *logbuf.Entry) error {
				out := prepare(e)
				row[0] = out.Time.Format(time.RFC3339)
				row[1] = out.Level
				row[2] = csvCell(out.Source)
				row[3] = csvCell(out.Message)
				for i, k := range exportFieldKeys {
					row[4+i] = csvCell(out.Fields[k])
				}
				if err := cw.Write(row); err != nil {
					return err
				}
				// csv.Writer 自带缓冲，写到底层 bufio 后由它攒成大块输出
				cw.Flush()
				return cw.Error()
			}
		} else {
			enc := json.NewEncoder(bw)
			enc.SetEscapeHTML(false)
			write = func(e *logbuf.Entry) error {
				return enc.Encode(prepare(e))
			}
		}
		err := buf.Export(r.Context(), f, write)
		if ferr := bw.Flush(); err == nil {
			err = ferr
		}
		// 响应头已经发出，出错只能中断输出；客户端断开（取消下载）属于正常情况，不记录
		if err != nil && r.Context().Err() == nil {
			a.logger.Printf("导出日志（%s）中断: %v", name, err)
		}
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

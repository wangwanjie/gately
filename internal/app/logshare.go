package app

import (
	"net/http"
	"net/netip"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/diag"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/i18n"
	"github.com/wangwanjie/gately/internal/logbuf"
)

// 脱敏复制一次最多处理的日志条数与单条消息长度：界面多选、上下文与当前显示的日志都在这个范围内
const (
	maxShareEntries = 2000
	maxShareMessage = 64 << 10
)

// shareEntry 是脱敏复制的一条日志：界面已加载的内容（time、level 原样保留）。
type shareEntry struct {
	Time    time.Time         `json:"time"`
	Level   string            `json:"level"`
	Module  string            `json:"module,omitempty"`
	Source  string            `json:"source,omitempty"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type shareRequest struct {
	Entries []shareEntry `json:"entries"`
}

type shareResponse struct {
	Entries []shareEntry `json:"entries"`
}

// handleLogRedact 对界面选中的日志做脱敏，供「脱敏复制」预览与复制：复用诊断包的脱敏规则
// （IP、域名、邮箱、URL、凭据、Cookie、Authorization、命令行密钥参数、嵌套 JSON 中的密钥字段、用户目录等），
// 同一批次里相同的地址、域名、站点、用户与路径用同一个代号，便于对照又不暴露原值。
// 只处理请求里带来的文本，不读取任何日志，有日志读权限即可调用（只读账号也可以）。
func (a *App) handleLogRedact(w http.ResponseWriter, r *http.Request) {
	var req shareRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if len(req.Entries) > maxShareEntries {
		httpx.Error(w, http.StatusBadRequest, "一次最多脱敏 %d 条日志", maxShareEntries)
		return
	}
	red := diag.NewRedactor(a.opts.ConfigDir).WithAliases()
	out := make([]shareEntry, len(req.Entries))
	for i, e := range req.Entries {
		out[i] = redactShareEntry(red, e)
	}
	httpx.OK(w, shareResponse{Entries: out})
}

// redactShareEntry 脱敏一条日志：先按字段语义给站点、用户、路径等起代号并替换消息里出现的原值，
// 再用通用文本规则处理消息与其余字段。
func redactShareEntry(red *diag.Redactor, e shareEntry) shareEntry {
	msg := e.Message
	if len(msg) > maxShareMessage {
		msg = msg[:maxShareMessage]
	}
	out := shareEntry{Time: e.Time, Level: e.Level, Module: e.Module}
	fields := map[string]string{}
	// 消息里出现的字段原值，换成与字段相同的代号；先替换长的，避免短值破坏长值
	type rep struct{ from, to string }
	var reps []rep
	for k, v := range e.Fields {
		if v == "" {
			continue
		}
		var nv string
		switch k {
		case logbuf.FieldIP:
			if ip, err := netip.ParseAddr(v); err == nil {
				nv = red.Alias("<"+ipFamily(ip)+":"+diag.IPClass(ip)+">", ip.Unmap().String())
			} else {
				nv = red.Text(v)
			}
		case logbuf.FieldHost:
			nv = red.Alias("<domain>", v)
		case logbuf.FieldSite:
			nv = red.Alias("<site>", v)
		case logbuf.FieldUser, logbuf.FieldAdmin:
			nv = red.Alias("<user>", v)
		case logbuf.FieldPath:
			nv = sharePath(red, v)
		case logbuf.FieldStatus, logbuf.FieldMethod, logbuf.FieldDeny, logbuf.FieldListener, "dur", "rid", "rule":
			nv = v
		case "upstream":
			nv = red.Addr(v)
		default:
			if strings.HasPrefix(k, logbuf.FieldReqPrefix) {
				// 附加请求头的值是客户端、租户等业务标识，换成代号；相同的值代号相同，仍可对照
				nv = red.Alias("<header>", v)
			} else {
				nv = red.Text(v)
			}
		}
		fields[k] = nv
		if nv != v && len(v) >= 3 {
			reps = append(reps, rep{v, nv})
			// 路径在访问日志消息里带着查询串，单独再替换不带查询串的部分
			if k == logbuf.FieldPath {
				if p, _, ok := strings.Cut(v, "?"); ok && len(p) >= 3 {
					reps = append(reps, rep{p, nv})
				}
			}
		}
	}
	for i := 1; i < len(reps); i++ {
		for j := i; j > 0 && len(reps[j].from) > len(reps[j-1].from); j-- {
			reps[j], reps[j-1] = reps[j-1], reps[j]
		}
	}
	for _, rp := range reps {
		msg = strings.ReplaceAll(msg, rp.from, rp.to)
	}
	out.Message = red.Text(msg)
	out.Source = red.Text(e.Source)
	if len(fields) > 0 {
		out.Fields = fields
	}
	return out
}

func ipFamily(ip netip.Addr) string {
	if ip.Unmap().Is4() {
		return "ipv4"
	}
	return "ipv6"
}

// sharePath 脱敏请求路径：路径本身换成代号（可能含用户名、文件名），查询串只保留参数名
func sharePath(red *diag.Redactor, v string) string {
	p, q, hasQ := strings.Cut(v, "?")
	out := p
	if p != "" && p != "/" {
		out = red.Alias("<path>", p)
	}
	if hasQ {
		vals, err := url.ParseQuery(q)
		if err != nil {
			return out + "?" + diag.Redacted
		}
		names := make([]string, 0, len(vals))
		for k := range vals {
			names = append(names, url.QueryEscape(k)+"="+diag.Redacted)
		}
		sort.Strings(names)
		out += "?" + strings.Join(names, "&")
	}
	return out
}

// 前后文默认与最多返回的条数（每侧）
const (
	defaultContextLines = 20
	maxContextLines     = 200
)

// logContextHandler 返回一条日志及其前后文：?seq=<序号>&before=<条数>&after=<条数>，过滤参数与查看日志接口相同
// （界面默认只带对象范围，例如站点、监听器与来源，放宽关键词与级别以看到相关的 INFO）。
// 目标已被清空、轮转或过期时 found 为 false，返回序号附近的记录。raw=1 返回原文。
func (a *App) logContextHandler(buf *logbuf.Buffer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		seq, ok := parseSeq(q.Get("seq"))
		if !ok || seq == 0 {
			httpx.Error(w, http.StatusBadRequest, "seq 参数无效")
			return
		}
		count := func(name string) (int, bool) {
			v := q.Get(name)
			if v == "" {
				return defaultContextLines, true
			}
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return 0, false
			}
			return min(n, maxContextLines), true
		}
		nb, ok1 := count("before")
		na, ok2 := count("after")
		if !ok1 || !ok2 {
			httpx.Error(w, http.StatusBadRequest, "before 或 after 参数无效")
			return
		}
		// before/after 在这里是前后各取的条数，与过滤参数里的查看边界 after 同名：解析过滤条件前去掉，
		// 否则向后取的条数会被当成边界，目标之前的前后文被滤掉
		fq := url.Values{}
		for k, v := range q {
			if k != "before" && k != "after" {
				fq[k] = v
			}
		}
		f, msg := parseLogFilter(fq)
		if msg != "" {
			httpx.Error(w, http.StatusBadRequest, "%s", msg)
			return
		}
		lang := i18n.RequestLang(r)
		raw := boolParam(q.Get("raw"))
		if f != nil && lang != i18n.SourceLang && !raw {
			f.Translate = func(s string) string { return i18n.Tr(lang, s) }
			f.TranslateMessage = func(e *logbuf.Entry) string { return translateLogMessage(lang, e) }
		}
		setLogHeaders(w, buf)
		res := buf.Around(r.Context(), seq, nb, na, f)
		switch {
		case raw:
			i18n.SkipTranslation(r)
		case lang != i18n.SourceLang && !needsRedaction(r):
			translateLogEntries(lang, res.Entries)
			i18n.SkipTranslation(r)
		}
		httpx.OK(w, res)
	}
}

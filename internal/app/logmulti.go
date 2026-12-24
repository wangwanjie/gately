package app

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/i18n"
	"github.com/wangwanjie/gately/internal/logbuf"
)

// 聚合查询的限制：单次最多返回的条数、同时查询的模块数，以及整次查询的时限（超时的模块列为缺失来源）
const (
	multiDefaultLimit = 200
	multiMaxLimit     = 1000
	multiParallel     = 4
	multiTimeout      = 8 * time.Second
	// maxMultiModules 为 modules 参数最多列出的模块数（内置模块约 30 个）：不存在的模块会逐个列入缺失来源，
	// 不加限制时一个很长的查询串就能让响应膨胀
	maxMultiModules = 64
)

// multiModuleIDs 解析 modules 参数：逗号分隔、去掉空项与重复项；为空时返回 system 与全部模块（explicit 为 false）。
// 超过 maxMultiModules 个时 ok 为 false
func (a *App) multiModuleIDs(raw string) (ids []string, explicit bool, ok bool) {
	if strings.TrimSpace(raw) == "" {
		ids = append(ids, "system")
		for _, e := range a.modules {
			ids = append(ids, e.mod.ID())
		}
		return ids, false, true
	}
	seen := map[string]bool{}
	for _, id := range strings.Split(raw, ",") {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		if len(ids) >= maxMultiModules {
			return nil, true, false
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids, true, true
}

// multiEntry 是聚合结果中的一条日志：带所属模块
type multiEntry struct {
	Module string `json:"module"`
	logbuf.Entry
}

// multiMissing 是没有返回结果的模块与原因：disabled 未开启、forbidden 没有读权限、timeout 超时、unknown 不存在
type multiMissing struct {
	Module string `json:"module"`
	Reason string `json:"reason"`
}

type multiResponse struct {
	Entries []multiEntry `json:"entries"`
	// Heads 为各模块当前的最新序号（不套过滤条件），实时追踪时作为各模块独立的游标
	Heads map[string]uint64 `json:"heads"`
	// Next 为加载更早一页的游标（当前页最早一条的排序键），没有更早的日志时为空
	Next string `json:"next,omitempty"`
	// Missing 为缺失的来源：结果不完整时界面据此说明
	Missing []multiMissing `json:"missing,omitempty"`
	// Modules 为本次实际查询的模块
	Modules []string `json:"modules"`
}

// multiKey 是聚合分页的稳定排序键：时间（毫秒）、模块 ID、模块内序号。
// 同一毫秒、不同模块同序号的日志按模块 ID 区分，翻页时不重复、不遗漏
type multiKey struct {
	ms     int64
	module string
	seq    uint64
}

func keyOf(e multiEntry) multiKey {
	return multiKey{ms: e.Time.UnixMilli(), module: e.Module, seq: e.Seq}
}

// less 判断 a 是否早于 b
func (a multiKey) less(b multiKey) bool {
	if a.ms != b.ms {
		return a.ms < b.ms
	}
	if a.module != b.module {
		return a.module < b.module
	}
	return a.seq < b.seq
}

func (a multiKey) String() string {
	return strconv.FormatInt(a.ms, 10) + "|" + a.module + "|" + strconv.FormatUint(a.seq, 10)
}

func parseMultiKey(s string) (multiKey, bool) {
	parts := strings.Split(s, "|")
	if len(parts) != 3 {
		return multiKey{}, false
	}
	ms, err1 := strconv.ParseInt(parts[0], 10, 64)
	seq, err2 := strconv.ParseUint(parts[2], 10, 64)
	if err1 != nil || err2 != nil || parts[1] == "" {
		return multiKey{}, false
	}
	return multiKey{ms: ms, module: parts[1], seq: seq}, true
}

// parseCursors 解析实时追踪的游标：module:seq,module:seq
func parseCursors(s string) (map[string]uint64, bool) {
	out := map[string]uint64{}
	if strings.TrimSpace(s) == "" {
		return out, true
	}
	for _, p := range strings.Split(s, ",") {
		m, v, ok := strings.Cut(strings.TrimSpace(p), ":")
		n, err := strconv.ParseUint(v, 10, 64)
		if !ok || m == "" || err != nil {
			return nil, false
		}
		out[m] = n
	}
	return out, true
}

// logBufferOf 返回模块（或 system）的日志缓冲与是否开启；不存在时 ok 为 false
func (a *App) logBufferOf(id string) (buf *logbuf.Buffer, enabled bool, ok bool) {
	if id == "system" {
		return a.sysLogs, true, true
	}
	for _, e := range a.modules {
		if e.mod.ID() == id {
			return e.logs, e.enabled, true
		}
	}
	return nil, false, false
}

// handleLogsMulti 跨模块查询运行日志：
//   - modules：逗号分隔的模块 ID（system 为系统日志），为空表示全部有读权限且已开启的模块
//   - 过滤参数与单模块日志接口相同（level、q、exclude、ip、from、to 等；只适用于部分模块的条件在其他模块上自然不命中）
//   - limit：本页条数（默认 200，最多 1000）
//   - before：加载更早一页的游标（上一页响应的 next）
//   - since：实时追踪的各模块游标（module:seq,...，取自上一次响应的 heads），只返回各模块游标之后的新日志（只查内存）
//
// 逐模块按读权限过滤，没有权限的模块在指定时列为缺失来源、未指定时不出现；同时最多查询 4 个模块，整次查询最长 8 秒，
// 超时或出错的模块列为缺失来源，其余结果照常返回。结果按时间、模块 ID、模块内序号排序。
func (a *App) handleLogsMulti(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := multiDefaultLimit
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			httpx.Error(w, http.StatusBadRequest, "limit 参数无效")
			return
		}
		limit = min(n, multiMaxLimit)
	}
	var before *multiKey
	if v := q.Get("before"); v != "" {
		k, ok := parseMultiKey(v)
		if !ok {
			httpx.Error(w, http.StatusBadRequest, "before 参数无效")
			return
		}
		before = &k
	}
	cursors, ok := parseCursors(q.Get("since"))
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "since 参数无效")
		return
	}
	live := q.Get("since") != ""
	f, msg := parseLogFilter(q)
	if msg != "" {
		httpx.Error(w, http.StatusBadRequest, "%s", msg)
		return
	}
	lang := i18n.RequestLang(r)

	// 要查询的模块：指定的逐个检查；未指定时取全部已开启且有读权限的模块
	var missing []multiMissing
	ids, explicit, ok := a.multiModuleIDs(q.Get("modules"))
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "modules 参数最多列出 %d 个模块", maxMultiModules)
		return
	}
	type job struct {
		id  string
		buf *logbuf.Buffer
	}
	var jobs []job
	for _, id := range ids {
		buf, enabled, exists := a.logBufferOf(id)
		need := id + ":" + "read"
		if id == "system" {
			need = "logs:read"
		}
		switch {
		case !exists:
			if explicit {
				missing = append(missing, multiMissing{Module: id, Reason: "unknown"})
			}
		case !enabled:
			if explicit {
				missing = append(missing, multiMissing{Module: id, Reason: "disabled"})
			}
		case !auth.Allowed(r.Context(), need):
			if explicit {
				missing = append(missing, multiMissing{Module: id, Reason: "forbidden"})
			}
		default:
			jobs = append(jobs, job{id, buf})
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), multiTimeout)
	defer cancel()
	type result struct {
		id      string
		entries []logbuf.Entry
		head    uint64
		err     bool
	}
	results := make([]result, len(jobs))
	sem := make(chan struct{}, multiParallel)
	var wg sync.WaitGroup
	for i, j := range jobs {
		wg.Add(1)
		go func(i int, j job) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				// 没排上就超时：水位照常取（不读文件，很快），实时追踪的游标不会退回 0
				results[i] = result{id: j.id, head: j.buf.Head(), err: true}
				return
			}
			defer func() { <-sem }()
			res := result{id: j.id, head: j.buf.Head()}
			// 每个模块用自己的过滤条件副本：翻页时按模块设置时间上限
			var mf *logbuf.Filter
			if f != nil {
				c := *f
				mf = &c
			}
			if mf != nil && lang != i18n.SourceLang {
				mf.Translate = func(s string) string { return i18n.Tr(lang, s) }
				mf.TranslateMessage = func(e *logbuf.Entry) string { return translateLogMessage(lang, e) }
			}
			switch {
			case live:
				// 实时追踪：只取各模块游标之后的新日志；没有游标的模块从当前最新序号开始
				after, ok := cursors[j.id]
				if !ok {
					after = res.head
				}
				res.entries = j.buf.QueryContext(ctx, after, 0, 0, mf)
			case before != nil:
				// 更早一页：只取排序键早于游标的日志；同一模块直接按序号截止
				if mf == nil {
					mf = &logbuf.Filter{}
				}
				// 上限含边界，取到游标毫秒的最后一纳秒。排在游标模块之后的模块，这一毫秒内的日志前面几页都已返回，
				// 上限要再提前一毫秒：否则它们占满 limit 后又被全部去掉，更早的日志就漏掉了
				endMS := before.ms + 1
				if j.id > before.module {
					endMS = before.ms
				}
				to := time.UnixMilli(endMS).Add(-time.Nanosecond)
				if mf.To.IsZero() || to.Before(mf.To) {
					mf.To = to
				}
				var seqBefore uint64
				if j.id == before.module {
					seqBefore = before.seq
				}
				res.entries = j.buf.QueryContext(ctx, 0, seqBefore, limit, mf)
			default:
				res.entries = j.buf.QueryContext(ctx, 0, 0, limit, mf)
			}
			if ctx.Err() != nil {
				res.err = true
			}
			results[i] = res
		}(i, j)
	}
	wg.Wait()

	heads := map[string]uint64{}
	var all []multiEntry
	var modules []string
	for _, res := range results {
		if res.err {
			missing = append(missing, multiMissing{Module: res.id, Reason: "timeout"})
		}
		if res.id == "" {
			continue
		}
		modules = append(modules, res.id)
		// 水位为 0 表示该模块尚无日志；超时的模块仍给出查询前取得的水位，客户端游标不会因此退回 0 而重复拉取全部内存日志
		if res.head > 0 || !res.err {
			heads[res.id] = res.head
		}
		for _, e := range res.entries {
			me := multiEntry{Module: res.id, Entry: e}
			if before != nil && !keyOf(me).less(*before) {
				continue
			}
			all = append(all, me)
		}
	}
	sort.Slice(all, func(i, j int) bool { return keyOf(all[i]).less(keyOf(all[j])) })
	resp := multiResponse{Heads: heads, Missing: missing, Modules: modules}
	if !live && len(all) > limit {
		all = all[len(all)-limit:]
	}
	if !live && len(all) > 0 && len(all) >= limit {
		resp.Next = keyOf(all[0]).String()
	}
	// 逐模块脱敏：没有该模块写权限的身份看到的内容与单模块接口一样做凭据脱敏；之后按请求语言翻译
	redactFor := map[string]bool{}
	for _, id := range modules {
		need := id + ":write"
		if id == "system" {
			need = "logs:write"
		}
		redactFor[id] = !auth.Allowed(r.Context(), need)
	}
	entries := make([]logbuf.Entry, len(all))
	for i := range all {
		entries[i] = all[i].Entry
		if redactFor[all[i].Module] {
			redactLogEntry(&entries[i])
		}
	}
	if lang != i18n.SourceLang {
		translateLogEntries(lang, entries)
	}
	for i := range all {
		all[i].Entry = entries[i]
	}
	if all == nil {
		all = []multiEntry{}
	}
	resp.Entries = all
	i18n.SkipTranslation(r)
	httpx.OK(w, resp)
}

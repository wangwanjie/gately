package app

import (
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"time"

	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/i18n"
	"github.com/wangwanjie/gately/internal/logbuf"
)

// 异常概览统计的扫描上限：最多统计最近这么多条符合条件的日志，超过时标明已截断
const (
	statsDefaultMax = 20000
	statsMaxMax     = 50000
	statsBuckets    = 24
	statsTopN       = 10
)

type statsCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type statsBucket struct {
	Start time.Time `json:"start"`
	Total int       `json:"total"`
	Warn  int       `json:"warn"`
	Error int       `json:"error"`
}

type statsTop struct {
	// Pattern 为归一化后的消息（数字、地址等可变部分换成占位符），Sample 为其中最近一条的原文
	Pattern string    `json:"pattern"`
	Sample  string    `json:"sample"`
	Level   string    `json:"level"`
	Count   int       `json:"count"`
	Last    time.Time `json:"last"`
	Seq     uint64    `json:"seq"`
}

// logStats 是异常概览：统计范围为「符合当前条件的最近 Matched 条日志」（Truncated 时未覆盖更早的记录）
type logStats struct {
	Matched   int            `json:"matched"`
	Max       int            `json:"max"`
	Truncated bool           `json:"truncated"`
	From      *time.Time     `json:"from,omitempty"`
	To        *time.Time     `json:"to,omitempty"`
	Levels    map[string]int `json:"levels"`
	Sources   []statsCount   `json:"sources"`
	Buckets   []statsBucket  `json:"buckets"`
	Top       []statsTop     `json:"top"`
}

var (
	reStatsIP  = regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}(?::\d+)?\b|\[[0-9a-fA-F:]+\](?::\d+)?`)
	reStatsHex = regexp.MustCompile(`\b[0-9a-fA-F]{8,}\b`)
	reStatsNum = regexp.MustCompile(`\d+`)
)

// normalizeMessage 把消息里的可变部分换成占位符，同一类错误归为一组
func normalizeMessage(s string) string {
	if len(s) > 300 {
		s = s[:300]
	}
	s = reStatsIP.ReplaceAllString(s, "<ip>")
	s = reStatsHex.ReplaceAllString(s, "<id>")
	return reStatsNum.ReplaceAllString(s, "#")
}

// logStatsHandler 统计符合条件的最近若干条日志（默认 2 万条，max 参数最多 5 万）：级别分布、来源排行、
// 按时间分 24 段的数量与警告/错误数、高频的警告与错误（按归一化消息分组）。过滤参数与日志接口相同。
// 统计的是「最近 matched 条符合条件的日志」，truncated 为 true 表示更早的记录没有计入；按需调用，不随轮询刷新。
func (a *App) logStatsHandler(buf *logbuf.Buffer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		max := statsDefaultMax
		if v := q.Get("max"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n <= 0 {
				httpx.Error(w, http.StatusBadRequest, "max 参数无效")
				return
			}
			max = min(n, statsMaxMax)
		}
		f, msg := parseLogFilter(q)
		if msg != "" {
			httpx.Error(w, http.StatusBadRequest, "%s", msg)
			return
		}
		lang := i18n.RequestLang(r)
		if f != nil && lang != i18n.SourceLang {
			f.Translate = func(s string) string { return i18n.Tr(lang, s) }
			f.TranslateMessage = func(e *logbuf.Entry) string { return translateLogMessage(lang, e) }
		}
		entries := buf.QueryContext(r.Context(), 0, 0, max, f)
		redact := needsRedaction(r)
		if redact {
			for i := range entries {
				redactLogEntry(&entries[i])
			}
		}
		if lang != i18n.SourceLang {
			translateLogEntries(lang, entries)
		}
		i18n.SkipTranslation(r)
		httpx.OK(w, computeLogStats(entries, max))
	}
}

// computeLogStats 统计按时间顺序排列的日志
func computeLogStats(entries []logbuf.Entry, max int) logStats {
	st := logStats{Matched: len(entries), Max: max, Truncated: len(entries) >= max, Levels: map[string]int{}, Sources: []statsCount{}, Buckets: []statsBucket{}, Top: []statsTop{}}
	if len(entries) == 0 {
		return st
	}
	from, to := entries[0].Time, entries[len(entries)-1].Time
	st.From, st.To = &from, &to
	span := to.Sub(from)
	if span <= 0 {
		span = time.Second
	}
	step := span / statsBuckets
	if step <= 0 {
		step = time.Millisecond
	}
	st.Buckets = make([]statsBucket, statsBuckets)
	for i := range st.Buckets {
		st.Buckets[i].Start = from.Add(time.Duration(i) * step)
	}
	srcs := map[string]int{}
	tops := map[string]*statsTop{}
	for i := range entries {
		e := &entries[i]
		st.Levels[e.Level]++
		if e.Source != "" {
			srcs[e.Source]++
		}
		b := int(e.Time.Sub(from) / step)
		if b >= statsBuckets {
			b = statsBuckets - 1
		}
		if b < 0 {
			b = 0
		}
		st.Buckets[b].Total++
		switch e.Level {
		case logbuf.LevelWarn:
			st.Buckets[b].Warn++
		case logbuf.LevelError:
			st.Buckets[b].Error++
		}
		if e.Level == logbuf.LevelWarn || e.Level == logbuf.LevelError {
			p := e.Level + "\x00" + normalizeMessage(e.Message)
			t := tops[p]
			if t == nil {
				t = &statsTop{Pattern: normalizeMessage(e.Message), Level: e.Level}
				tops[p] = t
			}
			t.Count++
			// 按时间顺序遍历，最后一次出现即最近一条
			t.Last, t.Sample, t.Seq = e.Time, e.Message, e.Seq
		}
	}
	for n, c := range srcs {
		st.Sources = append(st.Sources, statsCount{Name: n, Count: c})
	}
	sort.Slice(st.Sources, func(i, j int) bool {
		if st.Sources[i].Count != st.Sources[j].Count {
			return st.Sources[i].Count > st.Sources[j].Count
		}
		return st.Sources[i].Name < st.Sources[j].Name
	})
	if len(st.Sources) > statsTopN {
		st.Sources = st.Sources[:statsTopN]
	}
	for _, t := range tops {
		st.Top = append(st.Top, *t)
	}
	sort.Slice(st.Top, func(i, j int) bool {
		if st.Top[i].Count != st.Top[j].Count {
			return st.Top[i].Count > st.Top[j].Count
		}
		return st.Top[i].Last.After(st.Top[j].Last)
	})
	if len(st.Top) > statsTopN {
		st.Top = st.Top[:statsTopN]
	}
	return st
}

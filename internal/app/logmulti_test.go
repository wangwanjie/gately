package app

import (
	"encoding/json"
	"net/url"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// 跨模块查询：结果带模块并按（时间、模块、序号）排序；同一毫秒、不同模块同序号的日志翻页时不重复、不遗漏；
// 实时追踪按各模块独立游标只返回新日志；指定不存在的模块列为缺失来源。
func TestLogsMultiPaging(t *testing.T) {
	a, srv, c := loginApp(t)
	pf := a.modules[0].logs
	pf.Clear()
	a.sysLogs.Clear()
	at := time.Now().Add(-time.Minute).Truncate(time.Millisecond)
	// 两个模块各写 5 条，时间完全相同（同一毫秒），序号也可能相同
	for i := 0; i < 5; i++ {
		pf.AddFields(logbuf.LevelInfo, "r", "pf", nil)
		a.sysLogs.AddFields(logbuf.LevelInfo, "s", "sys", nil)
	}
	_ = at
	get := func(q string) multiResponse {
		t.Helper()
		code, body := doJSON(t, c, "GET", srv.URL+"/api/logs/multi?"+q, nil)
		var r multiResponse
		if code != 200 || json.Unmarshal(body, &r) != nil {
			t.Fatalf("%s: %d %s", q, code, body)
		}
		return r
	}
	seen := map[string]bool{}
	r := get("modules=portforward,system,nope&limit=4&q=pf%20-xx")
	_ = r
	r = get("modules=portforward,system,nope&limit=4")
	if len(r.Missing) != 1 || r.Missing[0].Module != "nope" || r.Missing[0].Reason != "unknown" {
		t.Fatalf("缺失来源: %+v", r.Missing)
	}
	total := 0
	for page := 0; page < 10; page++ {
		for i := 1; i < len(r.Entries); i++ {
			if keyOf(r.Entries[i]).less(keyOf(r.Entries[i-1])) {
				t.Fatalf("第 %d 页没有按排序键升序: %+v", page, r.Entries)
			}
		}
		for _, e := range r.Entries {
			k := e.Module + ":" + u64(e.Seq)
			if seen[k] {
				t.Fatalf("翻页出现重复: %s", k)
			}
			seen[k] = true
			total++
		}
		if r.Next == "" {
			break
		}
		r = get("modules=portforward,system&limit=4&before=" + r.Next)
	}
	// 系统日志里还有登录等其他记录，至少应覆盖两个模块各 5 条
	if total < 10 {
		t.Fatalf("翻页合计 %d 条，应至少 10 条", total)
	}
	// 实时追踪
	heads := r.Heads
	pf.Add(logbuf.LevelWarn, "r", "new-pf")
	cur := "portforward:" + u64(heads["portforward"]) + ",system:" + u64(heads["system"])
	live := get("modules=portforward,system&since=" + cur)
	found := false
	for _, e := range live.Entries {
		if e.Message == "new-pf" && e.Module == "portforward" {
			found = true
		}
		if e.Module == "portforward" && e.Seq <= heads["portforward"] {
			t.Fatalf("实时追踪返回了游标之前的日志: %+v", e)
		}
	}
	if !found {
		t.Fatalf("实时追踪应返回新日志: %+v", live.Entries)
	}
	if code, _ := doJSON(t, c, "GET", srv.URL+"/api/logs/multi?before=bad", nil); code != 400 {
		t.Fatalf("before 无效应 400，实际 %d", code)
	}
	if code, _ := doJSON(t, c, "GET", srv.URL+"/api/logs/multi?since=x", nil); code != 400 {
		t.Fatalf("since 无效应 400，实际 %d", code)
	}
}

// 游标毫秒内、排在游标模块之后的日志不占用本页条数：它们前面几页已经返回过，占满 limit 会漏掉更早的日志
func TestLogsMultiPagingSameMillisecond(t *testing.T) {
	a, srv, c := loginApp(t)
	const limit = 4
	var last logbuf.Entry
	for try := 0; ; try++ {
		if try > 1000 {
			t.Fatal("没能在同一毫秒内写入足够的日志")
		}
		a.sysLogs.Clear()
		a.sysLogs.Add(logbuf.LevelInfo, "s", "older")
		time.Sleep(2 * time.Millisecond)
		for i := 0; i < limit; i++ {
			a.sysLogs.Add(logbuf.LevelInfo, "s", "same")
		}
		es := a.sysLogs.Query(0, 0, limit, nil)
		last = es[len(es)-1]
		if es[0].Message == "same" && es[0].Time.UnixMilli() == last.Time.UnixMilli() {
			break
		}
	}
	// portforward 排在 system 之前：游标落在同一毫秒的 portforward 日志上，说明这一毫秒的 system 日志都已返回
	cur := multiKey{ms: last.Time.UnixMilli(), module: "portforward", seq: 1}.String()
	code, body := doJSON(t, c, "GET", srv.URL+"/api/logs/multi?modules=portforward,system&limit=4&before="+url.QueryEscape(cur), nil)
	var r multiResponse
	if code != 200 || json.Unmarshal(body, &r) != nil {
		t.Fatalf("%d %s", code, body)
	}
	found := false
	for _, e := range r.Entries {
		if e.Message == "same" {
			t.Fatalf("已返回过的日志又出现: %+v", e)
		}
		if e.Message == "older" {
			found = true
		}
	}
	if !found {
		t.Fatalf("更早的日志被漏掉: %+v", r.Entries)
	}
}

func containsBytes(b []byte, s string) bool {
	return len(s) > 0 && string(b) != "" && (func() bool {
		for i := 0; i+len(s) <= len(b); i++ {
			if string(b[i:i+len(s)]) == s {
				return true
			}
		}
		return false
	})()
}

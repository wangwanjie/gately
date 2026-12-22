package app

import (
	"encoding/json"
	"testing"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// 故障时间线只选运行日志、未选模块：跨全部有权限的模块取警告以上的日志，并说明取数范围；
// 选了信息级别时按所选级别取。
func TestTimelineLogsWithoutModule(t *testing.T) {
	a, srv, c := loginApp(t)
	if a.timeline == nil {
		t.Skip("时间线不可用")
	}
	a.modules[0].logs.Add(logbuf.LevelError, "r", "pf-error")
	a.modules[0].logs.Add(logbuf.LevelInfo, "r", "pf-info")
	code, body := doJSON(t, c, "GET", srv.URL+"/api/logs/timeline?kinds=log", nil)
	var res struct {
		Entries []struct {
			Module  string `json:"module"`
			Message string `json:"message"`
		} `json:"entries"`
		Logs *struct {
			Modules   []string `json:"modules"`
			MinLevel  string   `json:"minLevel"`
			PerModule int      `json:"perModule"`
		} `json:"logs"`
	}
	if code != 200 || json.Unmarshal(body, &res) != nil || res.Logs == nil {
		t.Fatalf("时间线: %d %s", code, body)
	}
	if res.Logs.MinLevel != "warn" || res.Logs.PerModule != timelineLogsAll || len(res.Logs.Modules) < 2 {
		t.Fatalf("取数范围: %+v", res.Logs)
	}
	got := map[string]bool{}
	for _, e := range res.Entries {
		got[e.Message] = true
	}
	if !got["pf-error"] || got["pf-info"] {
		t.Fatalf("默认只取警告以上: %+v", res.Entries)
	}
	code, body = doJSON(t, c, "GET", srv.URL+"/api/logs/timeline?kinds=log&logLevel=info&module=portforward", nil)
	if code != 200 || !containsBytes(body, "pf-info") || !containsBytes(body, `"minLevel":"info"`) {
		t.Fatalf("显式选择信息级别: %d %s", code, body)
	}
}

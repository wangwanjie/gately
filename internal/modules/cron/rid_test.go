package cron

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/logbuf"
)

// 一次执行的各次尝试日志、执行历史与失败通知事件带同一个执行 ID，日志页据此查看「本次运行」的全过程；
// 下一次执行使用新的 ID。
func TestRunRIDLinksLogsAndEvent(t *testing.T) {
	fastRetry(t)
	ev := collectEvents(t)
	m := newModule(t)
	counter := filepath.Join(t.TempDir(), "n")
	m.cfg.Tasks = []Task{{Key: "r", Name: "rid-task", Spec: "@daily", Command: fmt.Sprintf(`echo x >> %q; exit 3`, counter), Retries: 1, RetryInterval: 1}}
	m.execute("r", false)
	h := m.history["r"]
	if len(h) != 1 || h[0].RID == "" {
		t.Fatalf("执行历史应带执行 ID: %+v", h)
	}
	rid := h[0].RID
	logs := m.logs.Query(0, 0, 0, &logbuf.Filter{RID: rid})
	if len(logs) < 2 {
		t.Fatalf("各次尝试与最终结果的日志应带同一执行 ID: %+v", m.logs.Since(0))
	}
	for _, e := range logs {
		if e.Fields[logbuf.FieldObj] != "r" {
			t.Fatalf("日志应带任务的稳定 ID: %+v", e)
		}
	}
	select {
	case e := <-ev:
		if e.Fields["rid"] != rid {
			t.Fatalf("失败通知事件应带执行 ID %s: %+v", rid, e.Fields)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("应发布失败事件")
	}
	m.execute("r", false)
	if h := m.history["r"]; len(h) != 2 || h[1].RID == rid || h[1].RID == "" {
		t.Fatalf("下一次执行应使用新的执行 ID: %+v", h)
	}
	_ = events.CronFailed
}

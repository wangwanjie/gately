package notify

import (
	"io"
	"log"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/logbuf"
)

// 触发通知的执行 ID（事件字段 rid）写进投递记录与投递日志，日志页可从任务失败一路看到通知的投递结果。
func TestDeliveryCarriesRID(t *testing.T) {
	m, _ := newTestModule(fileConfig{
		Channels: []Channel{{Key: "a", Name: "A", Enable: true}},
		Rules:    []Rule{{Key: "r", Name: "r", Enable: true, Events: []string{"cron.*"}, Channels: []string{"a"}}},
	})
	logs := logbuf.New(50, log.New(io.Discard, "", 0))
	m.log = logs.Logger("通知")
	m.handleSync(events.Event{Type: events.CronFailed, Level: events.LevelError, Time: time.Now(), Fields: map[string]string{"rid": "abc123"}})
	if len(m.history) != 1 || m.history[0].RID != "abc123" {
		t.Fatalf("投递记录应带执行 ID: %+v", m.history)
	}
	got := logs.Query(0, 0, 0, &logbuf.Filter{RID: "abc123"})
	if len(got) != 1 || got[0].Fields[logbuf.FieldObj] != "a" {
		t.Fatalf("投递成功日志应带执行 ID 与渠道 ID: %+v", logs.Since(0))
	}
}

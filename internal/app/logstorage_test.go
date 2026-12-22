package app

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// 临时调试：开启后模块记录调试日志，到期由服务端自动恢复；期间修改日志设置不打断调试；手动结束立即恢复；时长越界 400。
func TestLogTemporaryDebug(t *testing.T) {
	a, srv, c := loginApp(t)
	pf := a.modules[0].logs
	if pf.Enabled(logbuf.LevelDebug) {
		t.Fatal("默认不应记录调试日志")
	}
	if code, _ := doJSON(t, c, "POST", srv.URL+"/api/portforward/logs/debug", map[string]int{"minutes": 999}); code != 400 {
		t.Fatalf("时长越界应 400，实际 %d", code)
	}
	code, body := doJSON(t, c, "POST", srv.URL+"/api/portforward/logs/debug", map[string]int{"minutes": 5})
	var v debugView
	if code != 200 || json.Unmarshal(body, &v) != nil || v.Until == nil || v.Level != logbuf.LevelDebug || v.Restore != logbuf.LevelInfo {
		t.Fatalf("开启临时调试: %d %s", code, body)
	}
	if !pf.Enabled(logbuf.LevelDebug) {
		t.Fatal("开启后应记录调试日志")
	}
	// 期间重新应用日志设置（例如修改了其他日志设置）：仍保持调试
	a.applyLogLevel(a.settingsSnapshot())
	if !pf.Enabled(logbuf.LevelDebug) {
		t.Fatal("修改设置不应打断临时调试")
	}
	// 存储状态里能看到到期时间
	code, body = doJSON(t, c, "GET", srv.URL+"/api/logs/storage", nil)
	if code != 200 || !containsBytes(body, `"debugUntil"`) || !containsBytes(body, `"memCap"`) {
		t.Fatalf("存储状态: %d %s", code, body)
	}
	// 手动结束
	if code, _ := doJSON(t, c, "DELETE", srv.URL+"/api/portforward/logs/debug", nil); code != 200 || pf.Enabled(logbuf.LevelDebug) {
		t.Fatalf("结束临时调试后应恢复: %d", code)
	}
	// 到期自动恢复
	a.startDebug("portforward", pf, 50*time.Millisecond)
	if !pf.Enabled(logbuf.LevelDebug) {
		t.Fatal("应已开启")
	}
	deadline := time.Now().Add(2 * time.Second)
	for pf.Enabled(logbuf.LevelDebug) && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if pf.Enabled(logbuf.LevelDebug) || !a.debugState("portforward").IsZero() {
		t.Fatal("到期后应自动恢复")
	}
	got := pf.Query(0, 0, 0, &logbuf.Filter{Terms: []string{"临时调试日志已到期"}})
	if len(got) != 1 {
		t.Fatalf("到期应记一条说明: %+v", pf.Since(0))
	}
}

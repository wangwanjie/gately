package app

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// 关闭落盘、开启 syslog 后，系统与模块日志都转发出去；关闭后停止。
func TestSyslogForwarding(t *testing.T) {
	a, srv, c := loginApp(t)
	defer a.closeLogs()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	// read 读到包含 sub 的消息为止
	read := func(sub string, wait time.Duration) bool {
		buf := make([]byte, 9000)
		_ = pc.SetReadDeadline(time.Now().Add(wait))
		for {
			n, _, err := pc.ReadFrom(buf)
			if err != nil {
				return false
			}
			if strings.Contains(string(buf[:n]), sub) {
				return true
			}
		}
	}
	put := func(syslog map[string]any) (int, map[string]any) {
		_, body := doJSON(t, c, "GET", srv.URL+"/api/system/settings", nil)
		var s map[string]any
		_ = json.Unmarshal(body, &s)
		s["disableLogPersist"] = true
		s["syslog"] = syslog
		code, body := doJSON(t, c, "PUT", srv.URL+"/api/system/settings", s)
		_ = json.Unmarshal(body, &s)
		return code, s
	}
	if code, _ := put(map[string]any{"enabled": true}); code != http.StatusBadRequest {
		t.Errorf("没有填写服务器应返回 400，实际 %d", code)
	}
	on := map[string]any{"enabled": true, "server": pc.LocalAddr().String()}
	code, s := put(on)
	if got, _ := s["syslog"].(map[string]any); code != 200 || got["protocol"] != "udp" || got["format"] != "rfc5424" || got["facility"] != "local0" {
		t.Fatalf("保存失败或没有补默认值: %d %v", code, s["syslog"])
	}
	a.modules[0].logs.Logger("规则").With(logbuf.Fields{"ip": "1.2.3.4"}).Infof("module-line %d", 1)
	if !read(`[gately@32473 ip="1.2.3.4"] [`+a.modules[0].mod.ID()+`] [`, 5*time.Second) {
		t.Error("没有收到模块日志")
	}
	a.sysLogs.Add(logbuf.LevelWarn, "x", "system-line")
	if !read("[system] [x] system-line", 5*time.Second) {
		t.Error("没有收到系统日志")
	}
	_, body := doJSON(t, c, "GET", srv.URL+"/api/logs/storage", nil)
	if !strings.Contains(string(body), `"syslog":{"enabled":true`) {
		t.Errorf("存储状态缺少 syslog: %s", body)
	}
	if code, body := doJSON(t, c, "POST", srv.URL+"/api/system/settings/syslog-test", on); code != 200 || !read("syslog", 5*time.Second) {
		t.Errorf("测试发送失败: %d %s", code, body)
	}
	if code, _ := doJSON(t, c, "POST", srv.URL+"/api/system/settings/syslog-test", map[string]any{}); code != 400 {
		t.Errorf("没有地址的测试应返回 400，实际 %d", code)
	}
	on["enabled"] = false
	if code, _ := put(on); code != 200 {
		t.Fatal(code)
	}
	a.sysLogs.Add(logbuf.LevelWarn, "x", "after-off")
	if read("after-off", 300*time.Millisecond) {
		t.Error("关闭后仍在转发")
	}
}

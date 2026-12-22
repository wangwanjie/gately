package webterminal

import (
	"encoding/json"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// 会话日志只记元数据：开始与结束带同一个会话 ID、连接目标与连接的稳定 ID，结束时带时长与原因；
// 输入的命令、屏幕输出都不进日志。
func TestSessionLogMetadataOnly(t *testing.T) {
	keyPEM, pub := newKey(t)
	addr, _ := startSSHServer(t, pub)
	host, port, _ := net.SplitHostPort(addr)
	m, srv := newModule(t)
	c := Connection{Key: "c1", Name: "nas", SSH: SSHConfig{Host: host, Username: "root", AuthType: "key", PrivateKey: keyPEM}}
	c.SSH.Port, _ = strconv.Atoi(port)
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	m.cfg.Connections = []Connection{c}
	ws, ctx := openWS(t, srv, "c1")
	readUntil(t, ws, ctx, "首次连接")
	msg, _ := json.Marshal(clientMsg{T: "i", D: "echo top-secret-cmd\n"})
	_ = ws.Write(ctx, websocket.MessageText, msg)
	readUntil(t, ws, ctx, "top-secret-cmd")
	ws.Close(websocket.StatusNormalClosure, "")

	var end *logbuf.Entry
	deadline := time.Now().Add(5 * time.Second)
	for end == nil && time.Now().Before(deadline) {
		for _, e := range m.logs.Since(0) {
			if strings.Contains(e.Message, "会话结束") {
				e := e
				end = &e
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if end == nil {
		t.Fatalf("应记录会话结束: %+v", m.logs.Since(0))
	}
	rid := end.Fields[logbuf.FieldRID]
	if rid == "" || end.Fields["target"] != addr || end.Fields[logbuf.FieldObj] != "c1" || end.Fields[logbuf.FieldDur] == "" || end.Fields["reason"] == "" {
		t.Fatalf("会话结束应带会话 ID、目标、时长与原因: %+v", end.Fields)
	}
	starts := m.logs.Query(0, 0, 0, &logbuf.Filter{RID: rid, Terms: []string{"会话开始"}})
	if len(starts) != 1 {
		t.Fatalf("会话开始应带同一会话 ID: %+v", m.logs.Since(0))
	}
	for _, e := range m.logs.Since(0) {
		b, _ := json.Marshal(e)
		if strings.Contains(string(b), "top-secret-cmd") {
			t.Fatalf("日志里不应出现输入或屏幕内容: %s", b)
		}
	}
	if got := sessionTarget(&Connection{Type: TypeLocal}); got != "local" {
		t.Fatalf("本机 Shell 目标: %q", got)
	}
}

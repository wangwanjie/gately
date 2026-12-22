package docker

import (
	"encoding/binary"
	"testing"
)

func frame(stream byte, s string) []byte {
	h := make([]byte, 8)
	h[0] = stream
	binary.BigEndian.PutUint32(h[4:], uint32(len(s)))
	return append(h, s...)
}

// 多路复用日志按帧区分标准输出与标准错误，跨帧的半行拼回整行，时间戳拆出并按时间排序；TTY 容器按纯文本拆行。
func TestSplitLogLines(t *testing.T) {
	var data []byte
	data = append(data, frame(1, "2026-12-22T06:00:00.000000001Z hello \x1b[32mgreen\x1b[0m\n2026-12-22T06:00:00.3Z par")...)
	data = append(data, frame(2, "2026-12-22T06:00:00.2Z boom\n")...)
	data = append(data, frame(1, "tial line\n")...)
	got := splitLogLines(data)
	if len(got) != 3 {
		t.Fatalf("应有 3 行: %+v", got)
	}
	if got[0].Stream != "stdout" || got[0].Text != "hello \x1b[32mgreen\x1b[0m" || got[0].Time == "" {
		t.Fatalf("第一行: %+v", got[0])
	}
	if got[1].Stream != "stderr" || got[1].Text != "boom" {
		t.Fatalf("标准错误应按时间排在中间: %+v", got)
	}
	if got[2].Text != "partial line" {
		t.Fatalf("跨帧的半行应拼回: %+v", got[2])
	}
	tty := splitLogLines([]byte("plain one\r\nplain two\n"))
	if len(tty) != 2 || tty[0].Stream != "" || tty[0].Text != "plain one" {
		t.Fatalf("TTY 容器按纯文本拆行: %+v", tty)
	}
	if out := splitLogLines(nil); len(out) != 0 {
		t.Fatalf("空日志: %+v", out)
	}
}

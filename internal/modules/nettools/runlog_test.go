package nettools

import (
	"io"
	"log"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

// 每次诊断在运行日志里记开始与结果（任务 ID 作为关联 ID、带耗时与结果），逐行输出只留在任务里。
func TestTaskRunLog(t *testing.T) {
	s, _ := config.Open(t.TempDir())
	logs := logbuf.New(100, log.New(io.Discard, "", 0))
	m := New()
	if err := m.Init(module.Env{Store: s, Logs: logs}); err != nil {
		t.Fatal(err)
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	task, err := m.start(Request{Tool: ToolTCP, Target: "127.0.0.1", Ports: strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)})
	if err != nil {
		t.Fatal(err)
	}
	waitTask(t, m, task.ID)
	var got []logbuf.Entry
	for i := 0; i < 40 && len(got) < 2; i++ {
		got = logs.Query(0, 0, 0, &logbuf.Filter{RID: task.ID})
		time.Sleep(25 * time.Millisecond)
	}
	if len(got) != 2 || !strings.Contains(got[0].Message, "开始诊断") || got[1].Fields["result"] != "ok" || got[1].Fields[logbuf.FieldDur] == "" || got[1].Fields["tool"] != ToolTCP {
		t.Fatalf("应记开始与结果两条: %+v", got)
	}
	m.mu.Lock()
	lines := m.tasks[task.ID].Lines
	m.mu.Unlock()
	for _, e := range logs.Since(0) {
		for _, l := range lines {
			if l != "" && e.Message == l {
				t.Fatalf("逐行输出不应写进运行日志: %q", l)
			}
		}
	}
}

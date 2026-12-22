package webservice

import (
	"io"
	"log"
	"net"
	"strconv"
	"testing"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// 访问日志带耗时、后端与关联 ID；后端连不上时，后端错误日志与访问日志使用同一个关联 ID，日志页据此串起同一个请求。
func TestAccessLogDurUpstreamRID(t *testing.T) {
	// 一个立即关闭的端口：连接被拒绝，产生 502
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	dead := ln.Addr().String()
	ln.Close()
	logs := logbuf.New(100, log.New(io.Discard, "", 0))
	l := Listener{
		Sites: []Site{
			{Enable: true, Name: "ok", Domains: []string{"ok.test"}, Type: TypeText, Text: "hi", AccessLog: true},
			{Enable: true, Name: "down", Domains: []string{"down.test"}, Type: TypeProxy, Targets: []string{"http://" + dead}, AccessLog: true},
		},
	}
	addr, _ := startRunnerLogs(t, l, nil, nil, logs)
	c := noRedirect()
	get(t, c, addr, "ok.test", "/a", nil)
	get(t, c, addr, "down.test", "/x", nil)
	ok := logs.Query(0, 0, 0, &logbuf.Filter{Site: "ok", Status: []logbuf.StatusRange{{Min: 200, Max: 200}}})
	if len(ok) != 1 || ok[0].Fields[logbuf.FieldRID] == "" || ok[0].Fields[logbuf.FieldDur] == "" {
		t.Fatalf("访问日志应带关联 ID 与耗时: %+v", ok)
	}
	if _, err := strconv.Atoi(ok[0].Fields[logbuf.FieldDur]); err != nil {
		t.Fatalf("耗时应为整数毫秒: %q", ok[0].Fields[logbuf.FieldDur])
	}
	bad := logs.Query(0, 0, 0, &logbuf.Filter{Site: "down", Status: []logbuf.StatusRange{{Min: 502, Max: 502}}})
	if len(bad) != 1 {
		t.Fatalf("应有 502 访问日志: %+v", logs.Since(0))
	}
	rid := bad[0].Fields[logbuf.FieldRID]
	if rid == "" || rid == ok[0].Fields[logbuf.FieldRID] || bad[0].Fields[logbuf.FieldUpstream] != dead {
		t.Fatalf("502 访问日志的关联 ID 或后端不对: %+v", bad[0].Fields)
	}
	same := logs.Query(0, 0, 0, &logbuf.Filter{RID: rid})
	if len(same) != 2 {
		t.Fatalf("同一关联 ID 应有后端错误与访问日志两条: %+v", same)
	}
	if same[0].Level != logbuf.LevelWarn || same[0].Fields[logbuf.FieldUpstream] != dead {
		t.Fatalf("后端错误日志应带后端地址: %+v", same[0])
	}
}

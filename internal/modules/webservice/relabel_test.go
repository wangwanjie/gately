package webservice

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/iplist"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

// lastSource 返回最近一条包含 msg 的日志的来源标签。
func lastSource(m *Module, msg string) string {
	es := m.logs.Since(0)
	for i := len(es) - 1; i >= 0; i-- {
		if strings.Contains(es[i].Message, msg) {
			return es[i].Source
		}
	}
	return ""
}

// Issue 213：监听器改名后热更新不重启监听，本次及之后的日志使用新名称，历史日志保持旧名称。
func TestListenerRenameRelabelsLogs(t *testing.T) {
	site := []Site{{Enable: true, Domains: []string{"a.test"}, Type: TypeText, Text: "ok"}}
	a := Listener{Key: "a", Name: "Example A", Enable: true, Network: "tcp4", ListenIP: "127.0.0.1", Port: freePort(t), Sites: site}
	b := Listener{Key: "b", Name: "Same", Enable: true, Network: "tcp4", ListenIP: "127.0.0.1", Port: freePort(t), Sites: site}
	c := Listener{Key: "c", Name: "Same", Enable: true, Network: "tcp4", ListenIP: "127.0.0.1", Port: freePort(t), Sites: site}
	m := newFirewallModule(t, a, b, c)
	m.mu.Lock()
	runner := m.runners["a"]
	m.mu.Unlock()
	runner.log.Infof("before rename")

	m.mu.Lock()
	m.cfg.Listeners[0].Name = "Example B"
	m.restartLocked("a")
	same := m.runners["a"] == runner
	m.mu.Unlock()
	if !same {
		t.Fatal("rename restarted the listener")
	}
	if got := lastSource(m, "监听未中断"); got != "Example B" {
		t.Fatalf("reload log source = %q", got)
	}
	if got := lastSource(m, "before rename"); got != "Example A" {
		t.Fatalf("old log source = %q", got)
	}

	// 同名监听器带地址后缀区分；其中一个改名后，另一个不再重名，标签去掉后缀
	m.mu.Lock()
	cLabel := m.runners["c"].log.Source()
	m.cfg.Listeners[1].Name = "Other"
	m.restartLocked("b")
	m.runners["c"].log.Infof("after b renamed")
	m.mu.Unlock()
	if !strings.HasPrefix(cLabel, "Same (") {
		t.Fatalf("duplicate label = %q", cLabel)
	}
	if got := lastSource(m, "after b renamed"); got != "Same" {
		t.Fatalf("c label after b renamed = %q", got)
	}
}

// 刷新 IP 列表期间列表被改名：刷新结果的日志使用当前名称。
func TestIPListRefreshLogsCurrentName(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
		_, _ = io.WriteString(w, "127.0.0.0/8\n")
	}))
	defer srv.Close()
	st, _ := config.Open(t.TempDir())
	m := New(nil, nil)
	if err := m.Init(module.Env{Store: st, Logs: logbuf.New(50, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	const key = "test-rename"
	t.Cleanup(func() { iplist.Default.Store(key, nil) })
	l := IPList{Key: key, Name: "old-list", Enable: true, URL: srv.URL}
	if err := l.Validate(); err != nil {
		t.Fatal(err)
	}
	m.cfg.IPLists = []IPList{l}
	m.ipListStateLocked(key).refreshing = true
	done := make(chan error, 1)
	go func() { done <- m.refreshIPList(context.Background(), l) }()
	m.mu.Lock()
	m.cfg.IPLists[0].Name = "new-list"
	m.mu.Unlock()
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got := lastSource(m, "IP 列表已更新"); got != "new-list" {
		t.Fatalf("刷新日志来源 = %q", got)
	}
}

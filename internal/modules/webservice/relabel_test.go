package webservice

import (
	"strings"
	"testing"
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

package frp

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// lastSource 返回最近一条包含 sub 的日志来源。
func lastSource(b *logbuf.Buffer, sub string) string {
	es := b.Since(0)
	for i := len(es) - 1; i >= 0; i-- {
		if es[i].Message == sub {
			return es[i].Source
		}
	}
	return ""
}

// 实例改名后重启的进程输出使用新名称（托管器按新名称重建）。
func TestRenameRelabelsProcessLogs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("依赖 sh")
	}
	dir := t.TempDir()
	m, _, logs := newTestModule(t, dir)
	bin := filepath.Join(dir, "fake-frpc")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nwhile true; do echo tick; sleep 0.05; done\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.cfg.Settings.FrpcPath = bin
	m.runInstance(m.clients, binClient, "c1", "Home", "x = 1\n", true, nil)
	m.mu.Unlock()
	t.Cleanup(func() { m.mu.Lock(); m.clients["c1"].sup.Stop(); m.mu.Unlock() })
	wait := func(want string) {
		t.Helper()
		for i := 0; i < 100; i++ {
			if lastSource(logs, "tick") == want {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("进程输出来源 = %q，期望 %q", lastSource(logs, "tick"), want)
	}
	wait("frpc:Home")
	m.mu.Lock()
	m.runInstance(m.clients, binClient, "c1", "Office", "x = 1\n", true, nil)
	m.mu.Unlock()
	wait("frpc:Office")
}

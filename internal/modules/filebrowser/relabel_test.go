package filebrowser

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// 实例改名后重启的进程输出使用新名称（托管器按新名称重建）。
func TestRenameRelabelsProcessLogs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("依赖 sh")
	}
	conf := t.TempDir()
	m, _ := newTestModule(t, conf)
	writeScript(t, filepath.Join(conf, "bin", "filebrowser"), quantumVersionScript+"while true; do echo tick; sleep 0.05; done\n")
	m.mu.Lock()
	m.cfg.Instances = []Instance{{Key: "fb", Name: "Old", Enable: true, Port: 18081, AdminUser: "admin", AdminPassword: "Secret123",
		AuthMethod: AuthPassword, BaseURL: "/", Sources: []Source{{Path: t.TempDir(), Name: "s"}}}}
	m.mu.Unlock()
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer m.Stop()
	last := func() string {
		es := m.logs.Since(0)
		for i := len(es) - 1; i >= 0; i-- {
			if es[i].Message == "tick" {
				return es[i].Source
			}
		}
		return ""
	}
	wait := func(want string) {
		t.Helper()
		for i := 0; i < 150; i++ {
			if last() == want {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("进程输出来源 = %q，期望 %q", last(), want)
	}
	wait("Old")
	m.mu.Lock()
	m.cfg.Instances[0].Name = "New"
	m.applyLocked("fb")
	m.mu.Unlock()
	wait("New")
}

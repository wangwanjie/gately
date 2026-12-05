package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/servername"
)

func savedSafePath(t *testing.T, dir string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "gately.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		SafePath string `json:"safePath"`
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	return s.SafePath
}

// 命令行 -safe-path 覆盖配置文件中的安全入口；其他设置保存时写回文件中的原值，去掉覆盖后恢复。
func TestSafePathOverride(t *testing.T) {
	t.Cleanup(func() { servername.Set("") })
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gately.json"), []byte(`{"safePath":"/file-entry"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := New(Options{ConfigDir: dir, SafePath: "luci-entry/", Modules: []module.Module{}})
	if err != nil {
		t.Fatal(err)
	}
	if got := a.settingsSnapshot().SafePath; got != "/luci-entry" {
		t.Fatalf("覆盖值应规范化并生效: %q", got)
	}
	if err := a.setServerName("nas"); err != nil {
		t.Fatal(err)
	}
	if got := savedSafePath(t, dir); got != "/file-entry" {
		t.Fatalf("保存其他设置不应把覆盖值写入配置文件: %q", got)
	}
	if got := a.settingsSnapshot().SafePath; got != "/luci-entry" {
		t.Fatalf("保存后运行中仍以覆盖值为准: %q", got)
	}
	b, err := New(Options{ConfigDir: dir, Modules: []module.Module{}})
	if err != nil {
		t.Fatal(err)
	}
	if got := b.settingsSnapshot().SafePath; got != "/file-entry" {
		t.Fatalf("去掉覆盖后应使用配置文件中的值: %q", got)
	}
}

func TestSafePathOverrideInvalid(t *testing.T) {
	for _, p := range []string{"/api/x", "/ab", "/a b/c"} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "gately.json"), []byte(`{"safePath":"/file-entry"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		a, err := New(Options{ConfigDir: dir, SafePath: p, Modules: []module.Module{}})
		if err != nil {
			t.Fatalf("无效入口 %q 应忽略而不是拒绝启动: %v", p, err)
		}
		if got := a.settingsSnapshot().SafePath; got != "/file-entry" {
			t.Errorf("无效入口 %q 应回到配置文件中的值: %q", p, got)
		}
	}
}

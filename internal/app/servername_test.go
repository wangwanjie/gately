package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/servername"
)

// 设置服务器名称后立即生效、写入配置并在重启后保留；留空恢复主机名。
func TestSetServerName(t *testing.T) {
	t.Cleanup(func() { servername.Set("") })
	dir := t.TempDir()
	a, err := New(Options{ConfigDir: dir, Modules: []module.Module{}})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.setServerName("家里 NAS"); err != nil {
		t.Fatal(err)
	}
	if servername.Get() != "家里 NAS" {
		t.Fatalf("应立即生效: %q", servername.Get())
	}
	servername.Set("")
	b, err := New(Options{ConfigDir: dir, Modules: []module.Module{}})
	if err != nil {
		t.Fatal(err)
	}
	if b.settingsSnapshot().ServerName != "家里 NAS" || servername.Get() != "家里 NAS" {
		t.Fatalf("重启后应保留: %q / %q", b.settingsSnapshot().ServerName, servername.Get())
	}
	if err := b.setServerName(""); err != nil {
		t.Fatal(err)
	}
	if servername.Custom() != "" {
		t.Fatalf("留空应恢复主机名: %q", servername.Custom())
	}
}

// 设置里不合法的服务器名称在保存时被拒绝。
func TestSettingsValidateServerName(t *testing.T) {
	s := Settings{Listen: DefaultListen, ServerName: "a\nBcc: x@y"}
	if err := s.Validate(); err == nil {
		t.Fatal("含换行的名称应被拒绝")
	}
	s = Settings{Listen: DefaultListen, ServerName: strings.Repeat("名", servername.MaxLen+1)}
	if err := s.Validate(); err == nil {
		t.Fatal("超长名称应被拒绝")
	}
}

// 通知中心旧的单独名称迁移为全局名称，并从通知配置中删除旧字段。
func TestMigrateLegacyServerName(t *testing.T) {
	t.Cleanup(func() { servername.Set("") })
	dir := t.TempDir()
	legacy := `{"settings":{"proxy":"","serverName":"fnOS-B760"},"channels":[],"rules":[]}`
	if err := os.WriteFile(filepath.Join(dir, "notify.json"), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := New(Options{ConfigDir: dir, Modules: []module.Module{}})
	if err != nil {
		t.Fatal(err)
	}
	if a.settingsSnapshot().ServerName != "fnOS-B760" || servername.Get() != "fnOS-B760" {
		t.Fatalf("应迁移为全局名称: %q", a.settingsSnapshot().ServerName)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "notify.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "serverName") {
		t.Fatalf("旧字段应被清理: %s", raw)
	}
	// 用户清空全局名称后重启，旧值不能再冒出来
	if err := a.setServerName(""); err != nil {
		t.Fatal(err)
	}
	b, err := New(Options{ConfigDir: dir, Modules: []module.Module{}})
	if err != nil {
		t.Fatal(err)
	}
	if b.settingsSnapshot().ServerName != "" {
		t.Fatalf("清空后不应再迁移: %q", b.settingsSnapshot().ServerName)
	}
}

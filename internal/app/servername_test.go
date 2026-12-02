package app

import (
	"encoding/json"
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

// 全局名称已设置时也清理通知配置里的旧字段（如恢复了旧版本的备份），之后清空全局名称不会把旧值迁移回来。
func TestMigrateLegacyServerNameWhenGlobalSet(t *testing.T) {
	t.Cleanup(func() { servername.Set("") })
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gately.json"), []byte(`{"serverName":"新名字"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	legacy := `{"settings":{"proxy":"","serverName":"旧名字"},"channels":[],"rules":[]}`
	if err := os.WriteFile(filepath.Join(dir, "notify.json"), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := New(Options{ConfigDir: dir, Modules: []module.Module{}})
	if err != nil {
		t.Fatal(err)
	}
	if a.settingsSnapshot().ServerName != "新名字" {
		t.Fatalf("已有全局名称时不应被旧值覆盖: %q", a.settingsSnapshot().ServerName)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "notify.json"))
	if strings.Contains(string(raw), "serverName") {
		t.Fatalf("旧字段应被清理: %s", raw)
	}
}

// 设置页保存不改服务器名称：提交的是打开页面时读到的旧值，期间在概览页改过的名字不能被改回去。
func TestPutSettingsKeepsServerName(t *testing.T) {
	t.Cleanup(func() { servername.Set("") })
	dir := t.TempDir()
	srv, c := startAbsentApp(t, dir, nil)
	_, body := doJSON(t, c, "GET", srv.URL+"/api/system/settings", nil)
	var s settingsView
	if err := json.Unmarshal(body, &s); err != nil {
		t.Fatal(err)
	}
	if code, body := doJSON(t, c, "PUT", srv.URL+"/api/system/server-name", map[string]string{"serverName": "概览改的名"}); code != 200 {
		t.Fatalf("改名失败 %d %s", code, body)
	}
	s.ServerName = "设置页的旧值"
	if code, body := doJSON(t, c, "PUT", srv.URL+"/api/system/settings", s); code != 200 {
		t.Fatalf("保存设置失败 %d %s", code, body)
	}
	if got := servername.Custom(); got != "概览改的名" {
		t.Fatalf("保存设置不应改服务器名称: %q", got)
	}
}

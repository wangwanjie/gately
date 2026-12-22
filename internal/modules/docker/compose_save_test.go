package docker

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// 保存 Compose 配置的结果要准确：写入失败未保存；仅保存；写入后检查失败已保存；开始应用。
func TestSaveComposeConfigPhases(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "compose.yaml")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	r := saveComposeConfig(path, []byte("v1"), false, nil)
	if !r.Saved || r.Phase != composePhaseSaved || r.Err != nil {
		t.Fatalf("仅保存: %+v", r)
	}
	if b, _ := os.ReadFile(path + ".bak"); string(b) != "old" {
		t.Fatalf("应保留 .bak 备份，实际 %q", b)
	}

	r = saveComposeConfig(path, []byte("v2"), true, func() error { return errors.New("项目目录不存在") })
	if !r.Saved || r.Phase != composePhaseCheckFailed || r.Err == nil {
		t.Fatalf("写入后检查失败应报告已保存: %+v", r)
	}
	if b, _ := os.ReadFile(path); string(b) != "v2" {
		t.Fatalf("检查失败时文件已写入，实际 %q", b)
	}

	r = saveComposeConfig(path, []byte("v3"), true, func() error { return nil })
	if !r.Saved || r.Phase != composePhaseApplying || r.Err != nil {
		t.Fatalf("开始应用: %+v", r)
	}

	// 目录只读或路径不可写：写入失败，未保存
	bad := filepath.Join(dir, "missing", "compose.yaml")
	r = saveComposeConfig(bad, []byte("x"), true, func() error { t.Fatal("写入失败后不应再检查"); return nil })
	if r.Saved || r.Phase != composePhaseWriteFailed || r.Err == nil {
		t.Fatalf("写入失败: %+v", r)
	}
}

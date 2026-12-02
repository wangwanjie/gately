package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/wangwanjie/gately/internal/fsperm/fspermtest"
)

// 其他模块经 PutFile 写入本地目录挂载点：按指定权限写入（私钥、备份为 0600），覆盖已有文件时权限也随之收紧，
// 写入经临时文件改名完成，不留下临时文件。
func TestPutFileLocalMode(t *testing.T) {
	l := fspermtest.New(t)
	if err := l.Store.Save(ID, fileConfig{Mounts: []Mount{{Key: "m", Name: "共享", Type: TypeLocal, Enable: true, Path: l.Media}}}); err != nil {
		t.Fatal(err)
	}
	m, _, _ := newStorage(t, l)
	if err := m.PutFile("m", "certs/site", "privkey.pem", []byte("KEY"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.PutFile("m", "certs/site", "fullchain.pem", []byte("CERT"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(l.Media, "certs", "site")
	check := func(name string, want os.FileMode, content string) {
		t.Helper()
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && st.Mode().Perm() != want {
			t.Fatalf("%s 权限 %v，期望 %v", name, st.Mode().Perm(), want)
		}
		if b, _ := os.ReadFile(filepath.Join(dir, name)); string(b) != content {
			t.Fatalf("%s 内容 %q", name, b)
		}
	}
	check("privkey.pem", 0o600, "KEY")
	check("fullchain.pem", 0o644, "CERT")
	// 已有的宽松权限文件被覆盖后收紧
	if err := os.Chmod(filepath.Join(dir, "privkey.pem"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.PutFile("m", "certs/site", "privkey.pem", []byte("KEY2"), 0o600); err != nil {
		t.Fatal(err)
	}
	check("privkey.pem", 0o600, "KEY2")
	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Fatalf("不应留下临时文件: %v", entries)
	}
}

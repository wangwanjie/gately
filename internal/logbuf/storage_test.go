package logbuf

import (
	"os"
	"path/filepath"
	"testing"
)

// 存储状态：未落盘时只有内存信息；落盘后列出文件、大小、最早与最新时间；写盘失败时给出原因，之后成功写盘则清除。
func TestStorageInfo(t *testing.T) {
	b := New(10, nil)
	b.SetMinLevel(LevelWarn)
	b.Add(LevelError, "", "x")
	info := b.StorageInfo()
	if info.Persisting || info.MemCount != 1 || info.MemCap != 10 || info.MinLevel != LevelWarn || len(info.Files) != 0 {
		t.Fatalf("内存状态: %+v", info)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "m.log")
	if err := b.Persist(path, 1<<20); err != nil {
		t.Fatal(err)
	}
	b.Add(LevelError, "", "y")
	b.ClosePersist()
	if err := b.Persist(path, 1<<20); err != nil {
		t.Fatal(err)
	}
	info = b.StorageInfo()
	if !info.Persisting || len(info.Files) != 1 || info.Files[0].Kind != "current" || info.TotalBytes == 0 || info.Oldest.IsZero() || info.Newest.IsZero() {
		t.Fatalf("落盘状态: %+v", info)
	}
	// 让写盘失败：把日志文件换成目录
	b.ClosePersist()
	_ = os.Remove(path)
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := b.Persist(path, 1<<20); err != nil {
		t.Fatal(err)
	}
	b.Add(LevelError, "", "z")
	b.sink.flush()
	info = b.StorageInfo()
	if info.WriteError == "" || info.WriteFails == 0 {
		t.Fatalf("写盘失败应给出原因: %+v", info)
	}
	b.ClosePersist()
}

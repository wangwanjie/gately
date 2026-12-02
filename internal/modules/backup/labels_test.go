package backup

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/backup"
	"github.com/wangwanjie/gately/internal/config"
)

// 服务器标识变化（如容器重建后主机名变化）后，旧标识的备份仍按保留份数清理；其他服务器与无标识的旧备份不动。
func TestOwnLabelsPruneAcrossLabelChanges(t *testing.T) {
	dir := t.TempDir()
	m := &Module{}
	st, err := config.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	m.store = st
	if got := m.ownLabels("c1"); !slices.Equal(got, []string{"c1"}) {
		t.Fatalf("首次标识: %v", got)
	}
	if got := m.ownLabels("c2"); !slices.Equal(got, []string{"c2", "c1"}) {
		t.Fatalf("标识变化后应保留旧标识: %v", got)
	}
	if got := m.ownLabels("c1"); !slices.Equal(got, []string{"c1", "c2"}) {
		t.Fatalf("当前标识应排在最前: %v", got)
	}
	if got := m.ownLabels(""); slices.Contains(got, "") {
		t.Fatalf("空标识不能记作自己的: %v", got)
	}
	if _, err := os.Stat(filepath.Join(dir, labelsFile)); err != nil {
		t.Fatalf("标识历史未落盘: %v", err)
	}
	if filepath.Ext(labelsFile) == ".json" {
		t.Fatal("标识历史不能是 .json：会被打进备份，恢复到别的服务器后误删原服务器的备份")
	}
	for i := 0; i < maxOwnLabels+5; i++ {
		m.ownLabels("x" + string(rune('a'+i)))
	}
	if got := m.ownLabels("now"); len(got) != maxOwnLabels || got[0] != "now" {
		t.Fatalf("历史标识应有上限: %d %v", len(got), got)
	}

	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	names := []string{
		backup.Name("c1", at, false), backup.Name("c1", at.Add(time.Hour), false),
		backup.Name("c2", at.Add(2*time.Hour), false), backup.Name("c2", at.Add(3*time.Hour), false),
		backup.Name("other", at, false), backup.Name("", at, false),
	}
	got := backup.PickOwn(names, 2, "c2", "c1")
	if len(got) != 2 || !backup.IsOwnName(got[0], "c1") || !backup.IsOwnName(got[1], "c1") {
		t.Fatalf("应按时间合并清理本服务器各标识的备份，保留最新 2 份: %v", got)
	}
}

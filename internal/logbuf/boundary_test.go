package logbuf

import (
	"path/filepath"
	"testing"
)

// 查看边界：After 只保留序号严格大于边界的日志，查询、加载更早的日志与导出语义一致；
// 同一毫秒写入的多条日志按序号区分，边界水位为 0（尚无日志）时不过滤。
func TestFilterAfterBoundary(t *testing.T) {
	b := New(100, nil)
	for i := 0; i < 5; i++ {
		b.Add(LevelInfo, "s", "old")
	}
	head := b.Head()
	if head != 5 {
		t.Fatalf("Head = %d，应为 5", head)
	}
	b.Add(LevelInfo, "s", "new1")
	b.Add(LevelInfo, "s", "new2")
	f := &Filter{After: head}
	if f.Empty() {
		t.Fatal("带边界的过滤条件不应视为空")
	}
	got := b.Query(0, 0, 200, f)
	if len(got) != 2 || got[0].Message != "new1" || got[1].Message != "new2" {
		t.Fatalf("边界之后应只有两条新日志: %+v", got)
	}
	// 加载更早：before 为第一条新日志，边界以前的不返回
	if older := b.Query(0, got[0].Seq, 200, f); len(older) != 0 {
		t.Fatalf("边界以前的日志不应出现: %+v", older)
	}
	// 水位为 0：不过滤
	if all := b.Query(0, 0, 200, &Filter{After: 0}); len(all) != 7 {
		t.Fatalf("水位为 0 时应返回全部，得到 %d", len(all))
	}
	// 同一毫秒的多条：时间相同、序号不同，按序号严格大于边界
	t0 := b.at(0).Time
	b.addAt(t0, LevelInfo, "s", "same1", nil)
	b.addAt(t0, LevelInfo, "s", "same2", nil)
	mid := b.Head() - 1
	if got := b.Query(0, 0, 200, &Filter{After: mid}); len(got) != 1 || got[0].Message != "same2" {
		t.Fatalf("同一时间的日志应按序号区分: %+v", got)
	}
}

// Head 在清空后不回退；Oldest 为内存中最早一条的序号，缓冲为空时为下一条序号。
func TestHeadOldestAcrossClear(t *testing.T) {
	b := New(3, nil)
	if b.Head() != 0 || b.Oldest() != 1 {
		t.Fatalf("空缓冲 Head=%d Oldest=%d", b.Head(), b.Oldest())
	}
	for i := 0; i < 5; i++ {
		b.Add(LevelInfo, "", "x")
	}
	// 容量 3：最早的两条已被挤出
	if b.Head() != 5 || b.Oldest() != 3 {
		t.Fatalf("Head=%d Oldest=%d，应为 5 与 3", b.Head(), b.Oldest())
	}
	b.Clear()
	if b.Head() != 5 || b.Oldest() != 6 {
		t.Fatalf("清空后 Head=%d Oldest=%d，应为 5 与 6", b.Head(), b.Oldest())
	}
	if BootID() == "" {
		t.Fatal("BootID 不应为空")
	}
}

// 边界同样作用于日志文件里的历史与导出。
func TestFilterAfterFilesAndExport(t *testing.T) {
	dir := t.TempDir()
	b := New(2, nil)
	if err := b.Persist(filepath.Join(dir, "m.log"), 1<<20); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ {
		b.Add(LevelInfo, "", "x")
	}
	b.ClosePersist()
	if err := b.Persist(filepath.Join(dir, "m.log"), 1<<20); err != nil {
		t.Fatal(err)
	}
	// 内存里只有 5、6；边界 3 以后的 4 在文件里
	got := b.Query(0, 0, 10, &Filter{After: 3})
	if len(got) != 3 || got[0].Seq != 4 {
		t.Fatalf("应从文件补到序号 4: %+v", got)
	}
	var seqs []uint64
	if err := b.Export(t.Context(), &Filter{After: 3}, func(e *Entry) error {
		seqs = append(seqs, e.Seq)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(seqs) != 3 || seqs[0] != 4 || seqs[2] != 6 {
		t.Fatalf("导出应只含边界之后的日志: %v", seqs)
	}
	b.ClosePersist()
}

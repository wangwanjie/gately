package logbuf

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
)

// 前后文：目标本身不受过滤条件约束，前后按条件取，判断是否还有更多；目标已轮转时 Found 为 false。
func TestAround(t *testing.T) {
	b := New(100, nil)
	for i := 1; i <= 30; i++ {
		lv := LevelInfo
		if i%3 == 0 {
			lv = LevelError
		}
		b.Add(lv, "s", fmt.Sprintf("m%d", i))
	}
	ctx := context.Background()
	r := b.Around(ctx, 15, 5, 5, nil)
	if !r.Found || len(r.Entries) != 11 || r.Entries[0].Seq != 10 || r.Entries[10].Seq != 20 || !r.HasBefore || !r.HasAfter {
		t.Fatalf("前后各 5 条: %+v", seqsOf(r.Entries))
	}
	// 按级别过滤：前后只取错误，目标（INFO）仍返回
	r = b.Around(ctx, 16, 2, 2, &Filter{MinLevel: LevelError})
	if got := seqsOf(r.Entries); fmt.Sprint(got) != "[12 15 16 18 21]" {
		t.Fatalf("过滤后的前后文 = %v", got)
	}
	// 靠近两端
	r = b.Around(ctx, 2, 5, 5, nil)
	if r.HasBefore || r.Entries[0].Seq != 1 || len(r.Entries) != 7 {
		t.Fatalf("开头: %v %v", seqsOf(r.Entries), r.HasBefore)
	}
	r = b.Around(ctx, 30, 2, 5, nil)
	if r.HasAfter || len(r.Entries) != 3 {
		t.Fatalf("结尾: %v %v", seqsOf(r.Entries), r.HasAfter)
	}
	// 不存在的序号
	r = b.Around(ctx, 99, 2, 2, nil)
	if r.Found || len(r.Entries) != 2 {
		t.Fatalf("不存在的目标: %+v", r)
	}
	if r := b.Around(ctx, 0, 2, 2, nil); r.Found || len(r.Entries) != 0 {
		t.Fatalf("seq 0: %+v", r)
	}
}

// 目标已挤出内存但仍在日志文件里：前后文从文件补齐。
func TestAroundFromFiles(t *testing.T) {
	dir := t.TempDir()
	b := New(5, nil)
	if err := b.Persist(filepath.Join(dir, "m.log"), 1<<20); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 20; i++ {
		b.Add(LevelInfo, "", fmt.Sprintf("m%d", i))
	}
	b.ClosePersist()
	if err := b.Persist(filepath.Join(dir, "m.log"), 1<<20); err != nil {
		t.Fatal(err)
	}
	defer b.ClosePersist()
	r := b.Around(context.Background(), 8, 3, 3, nil)
	if !r.Found || fmt.Sprint(seqsOf(r.Entries)) != "[5 6 7 8 9 10 11]" {
		t.Fatalf("文件中的前后文 = %v found=%v", seqsOf(r.Entries), r.Found)
	}
}

func seqsOf(es []Entry) []uint64 {
	out := make([]uint64, len(es))
	for i, e := range es {
		out[i] = e.Seq
	}
	return out
}

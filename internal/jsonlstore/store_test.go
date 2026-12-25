package jsonlstore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type rec struct {
	N int    `json:"n"`
	P string `json:"p,omitempty"`
}

func clockAt(t *time.Time) func() time.Time {
	return func() time.Time { return *t }
}

func countLines(t *testing.T, s *Store) []int {
	t.Helper()
	var out []int
	if err := s.Scan(time.Time{}, func(line []byte) error {
		var r rec
		if err := json.Unmarshal(line, &r); err != nil {
			t.Fatalf("bad line %q: %v", line, err)
		}
		out = append(out, r.N)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAppendScanNewestFirst(t *testing.T) {
	s, err := Open(t.TempDir(), "tl", Options{})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 5; i++ {
		if err := s.Append(rec{N: i}); err != nil {
			t.Fatal(err)
		}
	}
	got := countLines(t, s)
	if fmt.Sprint(got) != "[5 4 3 2 1]" {
		t.Fatalf("got %v", got)
	}
	var fwd []int
	_ = s.ScanForward(time.Time{}, func(line []byte) error {
		var r rec
		_ = json.Unmarshal(line, &r)
		fwd = append(fwd, r.N)
		if r.N == 3 {
			return ErrStop
		}
		return nil
	})
	if fmt.Sprint(fwd) != "[1 2 3]" {
		t.Fatalf("forward %v", fwd)
	}
}

func TestChunkRotationAndSizeCap(t *testing.T) {
	dir := t.TempDir()
	// 总上限 256 KiB、分片 64 KiB：写入约 1 MiB 后总大小不得超过上限，最新的记录必须保留
	s, err := Open(dir, "tl", Options{MaxBytes: 256 << 10, ChunkBytes: 64 << 10})
	if err != nil {
		t.Fatal(err)
	}
	pad := strings.Repeat("x", 1000)
	for i := 1; i <= 1000; i++ {
		if err := s.Append(rec{N: i, P: pad}); err != nil {
			t.Fatal(err)
		}
	}
	if sz := s.Size(); sz > 256<<10 {
		t.Fatalf("size %d exceeds cap", sz)
	}
	got := countLines(t, s)
	if len(got) == 0 || got[0] != 1000 {
		t.Fatalf("newest record lost: %v", got[:min(3, len(got))])
	}
	// 剩下的记录必须连续（只从最旧的一端删除）
	for i := 1; i < len(got); i++ {
		if got[i] != got[i-1]-1 {
			t.Fatalf("gap at %d: %d -> %d", i, got[i-1], got[i])
		}
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) < 3 {
		t.Fatalf("expected several chunks, got %d", len(ents))
	}
}

func TestDayRetention(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	s, err := Open(dir, "tl", Options{MaxDays: 3})
	if err != nil {
		t.Fatal(err)
	}
	s.SetClock(clockAt(&now))
	for d := 0; d < 6; d++ {
		if err := s.Append(rec{N: d}); err != nil {
			t.Fatal(err)
		}
		now = now.AddDate(0, 0, 1)
	}
	// 最后一次写入在 12-06：保留 12-04、12-05、12-06 三天
	got := countLines(t, s)
	if fmt.Sprint(got) != "[5 4 3]" {
		t.Fatalf("got %v", got)
	}
	// Scan 的 since 跳过更早的分片
	var recent []int
	_ = s.Scan(time.Date(2026, 12, 6, 0, 0, 0, 0, time.Local), func(line []byte) error {
		var r rec
		_ = json.Unmarshal(line, &r)
		recent = append(recent, r.N)
		return nil
	})
	if fmt.Sprint(recent) != "[5]" {
		t.Fatalf("since: %v", recent)
	}
}

func TestResumeExistingChunkAfterReopen(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir, "tl", Options{})
	_ = s.Append(rec{N: 1})
	s2, _ := Open(dir, "tl", Options{})
	_ = s2.Append(rec{N: 2})
	ents, _ := os.ReadDir(dir)
	if len(ents) != 1 {
		t.Fatalf("reopen should continue today's chunk, files=%d", len(ents))
	}
	if got := countLines(t, s2); fmt.Sprint(got) != "[2 1]" {
		t.Fatalf("got %v", got)
	}
}

func TestConcurrentAppend(t *testing.T) {
	s, _ := Open(t.TempDir(), "tl", Options{MaxBytes: 64 << 20})
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				if err := s.Append(rec{N: g*1000 + i}); err != nil {
					t.Error(err)
				}
			}
		}(g)
	}
	// 写入期间并发读取不应出错，也不应读到半行
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
				_ = s.Scan(time.Time{}, func(line []byte) error {
					var r rec
					if err := json.Unmarshal(line, &r); err != nil {
						t.Errorf("torn line: %q", line)
					}
					return nil
				})
			}
		}
	}()
	wg.Wait()
	close(stop)
	if got := countLines(t, s); len(got) != 3200 {
		t.Fatalf("lines %d", len(got))
	}
}

func TestForeignFilesIgnoredAndClear(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "other-20261201.jsonl"), []byte("{}\n"), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "tl-bad.jsonl"), []byte("{}\n"), 0o600)
	s, _ := Open(dir, "tl", Options{})
	_ = s.Append(rec{N: 1})
	if got := countLines(t, s); len(got) != 1 {
		t.Fatalf("got %v", got)
	}
	if err := s.Clear(); err != nil {
		t.Fatal(err)
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 2 {
		t.Fatalf("clear removed foreign files: %d left", len(ents))
	}
	if _, err := Open(dir, "a/b", Options{}); err == nil {
		t.Fatal("bad prefix accepted")
	}
}

// 写入时钟在 UTC 负偏移时区、调用方用 UTC 时间查询时，不跳过写入时区里前一天的分片。
func TestScanSinceUsesWriterZone(t *testing.T) {
	dir := t.TempDir()
	ny := time.FixedZone("UTC-5", -5*3600)
	// 纽约 12-01 22:00 = UTC 12-02 03:00，落在 20261201 分片
	now := time.Date(2026, 12, 1, 22, 0, 0, 0, ny)
	s, err := Open(dir, "tl", Options{MaxDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	s.SetClock(clockAt(&now))
	if err := s.Append(rec{N: 1}); err != nil {
		t.Fatal(err)
	}
	var got []int
	since := time.Date(2026, 12, 2, 2, 0, 0, 0, time.UTC)
	for _, scan := range []func(time.Time, func([]byte) error) error{s.Scan, s.ScanForward} {
		_ = scan(since, func(line []byte) error {
			var r rec
			_ = json.Unmarshal(line, &r)
			got = append(got, r.N)
			return nil
		})
	}
	if fmt.Sprint(got) != "[1 1]" {
		t.Fatalf("got %v", got)
	}
}

// 写入尚未完成时文件末尾是没有换行的半行：两个方向的扫描都跳过它，已写完的行照常返回，写完后能读到。
func TestScanSkipsUnterminatedTail(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir, "tl", Options{})
	_ = s.Append(rec{N: 1})
	_ = s.Append(rec{N: 2})
	ents, _ := os.ReadDir(dir)
	f, err := os.OpenFile(filepath.Join(dir, ents[0].Name()), os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	check := func(back, forward string) {
		t.Helper()
		for i, scan := range []func(time.Time, func([]byte) error) error{s.Scan, s.ScanForward} {
			var got []string
			if err := scan(time.Time{}, func(line []byte) error {
				got = append(got, string(line))
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if want := []string{back, forward}[i]; fmt.Sprint(got) != want {
				t.Errorf("scan %d: got %v want %s", i, got, want)
			}
		}
	}
	_, _ = f.WriteString(`{"n":3`)
	check(`[{"n":2} {"n":1}]`, `[{"n":1} {"n":2}]`)
	_, _ = f.WriteString("}\n")
	check(`[{"n":3} {"n":2} {"n":1}]`, `[{"n":1} {"n":2} {"n":3}]`)
}

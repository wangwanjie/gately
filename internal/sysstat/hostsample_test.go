package sysstat

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

// 轻量采样不枚举网卡、不读静态信息，但动态字段与完整快照一致可用。
func TestHostSampleSkipsStaticAndInterfaces(t *testing.T) {
	c := New(t.TempDir())
	s := c.HostSample()
	if s.Interfaces != nil || s.Kernel != "" || s.Platform != "" || s.CPU.Model != "" || s.BootTime != 0 {
		t.Fatalf("轻量采样不应含网卡与静态信息: %+v", s)
	}
	if s.CPU.Cores <= 0 || s.Process.PID <= 0 || s.Process.Goroutines <= 0 || s.OS != runtime.GOOS {
		t.Fatalf("基本字段为空: %+v", s)
	}
	if s.Disk == nil || s.Disk.Total == 0 {
		t.Fatalf("指定目录时应统计磁盘: %+v", s.Disk)
	}
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		if s.Memory == nil || s.Memory.Total == 0 || len(s.CPU.Load) != 3 {
			t.Fatalf("应读取内存与负载: %+v %v", s.Memory, s.CPU.Load)
		}
	}
	full := c.Snapshot()
	if full.Interfaces == nil {
		t.Fatal("完整快照应包含网卡列表（可为空列表）")
	}
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		if full.Kernel == "" || full.BootTime == 0 {
			t.Fatalf("完整快照应包含内核与开机时间: %q %d", full.Kernel, full.BootTime)
		}
	}
}

// 没有指定目录时不统计磁盘。
func TestHostSampleWithoutDir(t *testing.T) {
	if s := New("").HostSample(); s.Disk != nil {
		t.Fatalf("未指定目录时不应统计磁盘: %+v", s.Disk)
	}
}

// 轻量采样与完整快照共用计数器基准：先轻量采样，隔够最小间隔后完整快照无需补采即可算出使用率（反之亦然）。
func TestHostSampleSharesBaseline(t *testing.T) {
	c := New(t.TempDir())
	first := c.HostSample()
	if first.CPU.Usage == nil {
		// 读不到主机计数器的平台（如 macOS）没有整机使用率，基准共享无从验证
		t.Skip("本平台读不到主机 CPU 计数器")
	}
	time.Sleep(minInterval)
	st := time.Now()
	s := c.Snapshot()
	if s.CPU.Usage == nil {
		t.Fatal("完整快照应沿用轻量采样的基准算出使用率")
	}
	if time.Since(st) >= minInterval {
		t.Fatal("已有新鲜基准时完整快照不应再补采等待")
	}
	time.Sleep(minInterval)
	if c.HostSample().CPU.Usage == nil {
		t.Fatal("轻量采样应沿用完整快照的基准")
	}
}

// 周期采样与概览请求并发进行（配合 -race 检查基准的读写）。
func TestHostSampleConcurrent(t *testing.T) {
	c := New(t.TempDir())
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if i%2 == 0 {
				_ = c.HostSample()
			} else {
				_ = c.Snapshot()
			}
		}()
	}
	wg.Wait()
}

// 完整快照与轻量采样的单次开销对比（go test -bench "SnapshotFull|HostSample"）。
func BenchmarkSnapshotFull(b *testing.B) {
	c := New(b.TempDir())
	_ = c.Snapshot()
	for b.Loop() {
		_ = c.Snapshot()
	}
}

func BenchmarkHostSample(b *testing.B) {
	c := New(b.TempDir())
	_ = c.HostSample()
	for b.Loop() {
		_ = c.HostSample()
	}
}

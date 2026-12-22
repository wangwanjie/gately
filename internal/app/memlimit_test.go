package app

import (
	"math"
	"runtime/debug"
	"testing"
)

// 只在 cgroup 有内存限制且没有设置 GOMEMLIMIT 时取限制的 90%。
func TestDefaultMemoryLimit(t *testing.T) {
	cases := []struct {
		env  string
		cg   uint64
		want int64
	}{
		{"", 0, 0},
		{"", 512 << 20, 512 << 20 * 9 / 10},
		{"", 100, 90},
		{"256MiB", 512 << 20, 0},
		{"off", 512 << 20, 0},
		{"  ", 1 << 30, 1 << 30 * 9 / 10},
		{"", math.MaxUint64, 0},
	}
	for _, c := range cases {
		if got := defaultMemoryLimit(c.env, c.cg); got != c.want {
			t.Errorf("defaultMemoryLimit(%q, %d) = %d，期望 %d", c.env, c.cg, got, c.want)
		}
	}
}

// ApplyDefaultMemoryLimit 只在需要时修改运行时的软内存上限。
func TestApplyDefaultMemoryLimit(t *testing.T) {
	orig := debug.SetMemoryLimit(-1)
	defer debug.SetMemoryLimit(orig)
	if got := ApplyDefaultMemoryLimit("1GiB", 512<<20); got != 0 || debug.SetMemoryLimit(-1) != orig {
		t.Fatalf("设置了 GOMEMLIMIT 时不应修改上限: %d", got)
	}
	if got := ApplyDefaultMemoryLimit("", 0); got != 0 || debug.SetMemoryLimit(-1) != orig {
		t.Fatalf("没有 cgroup 限制时不应修改上限: %d", got)
	}
	got := ApplyDefaultMemoryLimit("", 1<<30)
	if got != 1<<30*9/10 || debug.SetMemoryLimit(-1) != got {
		t.Fatalf("应设置为限制的 90%%: 返回 %d，运行时 %d", got, debug.SetMemoryLimit(-1))
	}
}

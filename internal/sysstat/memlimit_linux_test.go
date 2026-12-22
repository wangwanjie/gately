package sysstat

import (
	"os"
	"path/filepath"
	"testing"
)

// readCgroupLimit 跳过不存在、不限制（max）、无法解析与为 0 的文件，返回第一个有效值。
func TestReadCgroupLimit(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	v2max := write("v2max", "max\n")
	v2 := write("v2", "536870912\n")
	v1 := write("v1", "268435456\n")
	zero := write("zero", "0\n")
	junk := write("junk", "abc")
	missing := filepath.Join(dir, "missing")
	cases := []struct {
		files []string
		want  uint64
	}{
		{[]string{missing}, 0},
		{[]string{v2}, 536870912},
		{[]string{v2max, v1}, 268435456},
		{[]string{missing, v1}, 268435456},
		{[]string{zero, junk}, 0},
		{[]string{v2, v1}, 536870912},
		{nil, 0},
	}
	for _, c := range cases {
		if got := readCgroupLimit(c.files); got != c.want {
			t.Errorf("readCgroupLimit(%v) = %d，期望 %d", c.files, got, c.want)
		}
	}
}

// 本机的 cgroup 限制不会超过物理内存；MemoryLimit 不大于物理内存。
func TestCgroupMemoryLimitBounds(t *testing.T) {
	m := meminfo()
	if m == nil || m.Total == 0 {
		t.Skip("读不到物理内存")
	}
	if cg := CgroupMemoryLimit(); cg >= m.Total {
		t.Fatalf("cgroup 限制 %d 不应不小于物理内存 %d", cg, m.Total)
	}
	if ml := MemoryLimit(); ml == 0 || ml > m.Total {
		t.Fatalf("MemoryLimit %d 应在 (0, %d] 内", ml, m.Total)
	}
}

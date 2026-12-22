package sysstat

import (
	"os"
	"strconv"
	"strings"
)

// cgroupLimitFiles 为 cgroup v2 与 v1 的内存限制文件，按顺序读取第一个存在的
var cgroupLimitFiles = []string{"/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/memory/memory.limit_in_bytes"}

// MemoryLimit 返回本进程实际可用的内存上限（字节）：物理内存与 cgroup 内存限制中较小的一个，
// 读不到时返回 0。容器里 /proc/meminfo 显示的是宿主机内存，必须再看 cgroup 的限制。
func MemoryLimit() uint64 {
	var total uint64
	if m := meminfo(); m != nil {
		total = m.Total
	}
	if cg := readCgroupLimit(cgroupLimitFiles); cg > 0 && (total == 0 || cg < total) {
		total = cg
	}
	return total
}

// CgroupMemoryLimit 返回 cgroup 对本进程设置的内存限制（字节），没有限制或限制不小于物理内存时返回 0。
// 容器（docker run --memory、compose 的 mem_limit 等）在自己的 cgroup 命名空间里读到的就是这个限制。
func CgroupMemoryLimit() uint64 {
	cg := readCgroupLimit(cgroupLimitFiles)
	if cg == 0 {
		return 0
	}
	if m := meminfo(); m != nil && m.Total > 0 && cg >= m.Total {
		return 0
	}
	return cg
}

// readCgroupLimit 返回第一个有效的限制值，都无效时返回 0。cgroup v2 不限制时为 max（无法解析，跳过），
// v1 不限制时是一个极大的数（由调用方与物理内存比较排除）。
func readCgroupLimit(files []string) uint64 {
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		v, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
		if err != nil || v == 0 {
			continue
		}
		return v
	}
	return 0
}

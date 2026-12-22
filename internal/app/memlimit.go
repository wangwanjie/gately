package app

import (
	"math"
	"runtime/debug"
	"strings"
)

// memLimitRatio 为默认软内存上限占 cgroup 内存限制的比例：余下的一成留给栈、运行时元数据与非 Go 堆内存，
// 使 GC 在接近容器上限时提前加紧回收，而不是等到被内核 OOM 终止。
const memLimitRatio = 0.9

// defaultMemoryLimit 返回未设置环境变量 GOMEMLIMIT 时采用的软内存上限（字节），0 表示不设置。
// 只在 cgroup 限制了内存（容器设置了内存上限）时取其 90%：没有限制时程序与其他进程共用物理内存，
// 无从得知合适的上限，保持 Go 的默认（不限制）。GOMEMLIMIT 非空时由运行时按它处理，这里不覆盖。
func defaultMemoryLimit(env string, cgroupLimit uint64) int64 {
	if strings.TrimSpace(env) != "" || cgroupLimit == 0 {
		return 0
	}
	v := float64(cgroupLimit) * memLimitRatio
	if v >= math.MaxInt64 {
		return 0
	}
	return int64(v)
}

// ApplyDefaultMemoryLimit 在启动时按 defaultMemoryLimit 设置软内存上限，返回设置的值（0 表示未设置）。
// env 为环境变量 GOMEMLIMIT 的值，cgroupLimit 为 cgroup 内存限制。
func ApplyDefaultMemoryLimit(env string, cgroupLimit uint64) int64 {
	limit := defaultMemoryLimit(env, cgroupLimit)
	if limit > 0 {
		debug.SetMemoryLimit(limit)
	}
	return limit
}

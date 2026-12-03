//go:build !windows

package rclone

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/wangwanjie/gately/internal/proc"
)

// winfspInstalled 在非 Windows 系统上没有意义。
func winfspInstalled() bool { return true }

// mountState 是挂载点的状态。
type mountState struct {
	// Mounted 表示该目录上有一个文件系统（与上级目录不在同一设备）
	Mounted bool
	// Stale 表示挂载点已失联（rclone 被强制结束后遗留，访问报 Transport endpoint is not connected），需要先卸载
	Stale bool
}

// checkMount 判断挂载点是否已有文件系统挂载。
func checkMount(path string) mountState {
	fi, err := statTimeout(path, 2*time.Second)
	if err != nil {
		if errors.Is(err, syscall.ENOTCONN) || errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, syscall.EIO) {
			return mountState{Stale: true}
		}
		return mountState{}
	}
	parent, err := statTimeout(filepath.Dir(path), 2*time.Second)
	if err != nil {
		return mountState{}
	}
	a, ok1 := fi.Sys().(*syscall.Stat_t)
	b, ok2 := parent.Sys().(*syscall.Stat_t)
	if !ok1 || !ok2 {
		return mountState{}
	}
	return mountState{Mounted: uint64(a.Dev) != uint64(b.Dev)}
}

// unmount 卸载挂载点，依次尝试各系统常用的卸载命令；未挂载时返回 nil。
func unmount(path string) error {
	var cmds [][]string
	switch runtime.GOOS {
	case "linux":
		cmds = [][]string{{"fusermount3", "-u", "-z", path}, {"fusermount", "-u", "-z", path}, {"umount", "-l", path}}
	case "darwin":
		cmds = [][]string{{"umount", path}, {"umount", "-f", path}, {"diskutil", "unmount", "force", path}}
	default:
		cmds = [][]string{{"umount", path}, {"umount", "-f", path}}
	}
	var last error
	for _, c := range cmds {
		bin, err := lookPath(c[0])
		if err != nil {
			continue
		}
		if out, err := proc.Output(10*time.Second, bin, c[1:], nil); err != nil {
			last = errors.New(string(out))
			continue
		}
		return nil
	}
	if !checkMount(path).Mounted && !checkMount(path).Stale {
		return nil
	}
	if last == nil {
		last = errors.New("找不到卸载命令")
	}
	return last
}

// isRcloneMount 判断 path 上挂载的是否是 rclone 的文件系统：Linux 读 /proc/self/mountinfo 中的 fuse.rclone，
// macOS 与 FreeBSD 看 mount 输出里的 rclone（FUSE）或 localhost:/（nfsmount）。
// Gately 被强制结束后遗留的 rclone 挂载由此识别并卸载，其他文件系统一律不动。
func isRcloneMount(path string) bool {
	if runtime.GOOS == "linux" {
		data, err := os.ReadFile("/proc/self/mountinfo")
		if err != nil {
			return false
		}
		for _, line := range strings.Split(string(data), "\n") {
			// 格式：id parent major:minor root mountpoint options ... - fstype source superoptions
			left, right, ok := strings.Cut(line, " - ")
			if !ok {
				continue
			}
			fields := strings.Fields(left)
			if len(fields) < 5 || unescapeMountinfo(fields[4]) != path {
				continue
			}
			rf := strings.Fields(right)
			if len(rf) >= 2 && (rf[0] == "fuse.rclone" || rf[1] == "rclone") {
				return true
			}
		}
		return false
	}
	out, err := proc.Output(5*time.Second, "mount", nil, nil)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.Contains(line, " on "+path+" (") {
			continue
		}
		if strings.HasPrefix(line, "rclone") || strings.HasPrefix(line, "localhost:/") {
			return true
		}
	}
	return false
}

// unescapeMountinfo 还原 mountinfo 中的八进制转义（空格为 \040）。
func unescapeMountinfo(s string) string {
	return strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`).Replace(s)
}

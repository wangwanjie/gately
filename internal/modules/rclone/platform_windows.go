//go:build windows

package rclone

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// winfspInstalled 检查是否安装了 WinFsp（rclone 在 Windows 上挂载所需的驱动）。
func winfspInstalled() bool {
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "ProgramW6432"} {
		base := os.Getenv(env)
		if base == "" {
			continue
		}
		for _, dll := range []string{"winfsp-x64.dll", "winfsp-a64.dll", "winfsp-x86.dll"} {
			if _, err := os.Stat(filepath.Join(base, "WinFsp", "bin", dll)); err == nil {
				return true
			}
		}
	}
	return false
}

// mountState 是挂载点的状态。
type mountState struct {
	Mounted bool
	Stale   bool
}

// checkMount 判断挂载点是否可访问：盘符挂载后出现，目录挂载点在挂载前不存在。
func checkMount(path string) mountState {
	target := path
	if len(path) == 2 && path[1] == ':' {
		target = strings.ToUpper(path) + `\`
	}
	if target == "*" {
		return mountState{}
	}
	_, err := statTimeout(target, 2*time.Second)
	return mountState{Mounted: err == nil}
}

// unmount 在 Windows 上无需处理：rclone 退出后 WinFsp 自动卸载。
func unmount(path string) error { return nil }

// isRcloneMount 在 Windows 上没有遗留挂载的概念：rclone 退出后 WinFsp 自动卸载。
func isRcloneMount(path string) bool { return false }

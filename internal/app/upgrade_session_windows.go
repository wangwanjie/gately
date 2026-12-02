//go:build windows

package app

import "os/exec"

// detachSession 在 Windows 上无需处理：opkg / apk 安装包升级只在 OpenWrt 上使用。
func detachSession(cmd *exec.Cmd) {}

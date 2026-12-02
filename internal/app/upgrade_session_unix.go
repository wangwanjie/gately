//go:build !windows

package app

import (
	"os/exec"
	"syscall"
)

// detachSession 让命令在新会话中运行：安装脚本停掉 Gately 时不会连带结束包管理器进程。
func detachSession(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

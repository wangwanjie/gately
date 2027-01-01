//go:build linux || darwin

package smb

import (
	"net"
	"time"

	"golang.org/x/sys/unix"
)

// 断网检测。客户端休眠、拔网线或离开 Wi-Fi 时不会发出断开通知，服务端发现之前，它打开的文件一直算作使用中，
// 其他客户端无法删除或覆盖。Go 的默认设置约需 2.5 分钟；有数据未确认时系统不发 keepalive 探测，要等到读超时（5 分钟）。
// 这里统一为约 30 秒：短暂的信号波动不受影响，连接断开后文件句柄仍保留 durableTimeout 供客户端重连续用。
const (
	keepAliveIdle     = 15 * time.Second
	keepAliveInterval = 5 * time.Second
	keepAliveCount    = 3
	// unackedTimeout 为已发送的数据迟迟得不到确认时断开连接的时间，与空闲时的检测时间一致
	unackedTimeout = keepAliveIdle + keepAliveCount*keepAliveInterval
)

// setDeadPeerDetection 为新连接设置断网检测。设置失败只影响发现断网的快慢，连接照常使用。
func setDeadPeerDetection(c net.Conn) {
	tc, ok := c.(*net.TCPConn)
	if !ok {
		return
	}
	_ = tc.SetKeepAliveConfig(net.KeepAliveConfig{
		Enable: true, Idle: keepAliveIdle, Interval: keepAliveInterval, Count: keepAliveCount,
	})
	rc, err := tc.SyscallConn()
	if err != nil {
		return
	}
	_ = rc.Control(func(fd uintptr) {
		_ = unix.SetsockoptInt(int(fd), unix.IPPROTO_TCP, unackedTimeoutOpt, int(unackedTimeout/unackedTimeoutUnit))
	})
}

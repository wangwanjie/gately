//go:build linux || darwin

package smb

import (
	"net"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// TestDeadPeerDetection 检查服务接受的连接在交给 gosamba 之后仍带有断网检测参数。
func TestDeadPeerDetection(t *testing.T) {
	m, port := startTestModule(t, Settings{Users: []User{{Name: "alice", Password: "pw", Root: t.TempDir()}}})
	if _, err := dial(t, port, "alice", "pw"); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	srv := m.srv
	m.mu.Unlock()
	srv.connsMu.Lock()
	defer srv.connsMu.Unlock()
	if len(srv.conns) != 1 {
		t.Fatalf("已登录的连接数为 %d，期望 1", len(srv.conns))
	}
	for c := range srv.conns {
		rc, err := c.(*net.TCPConn).SyscallConn()
		if err != nil {
			t.Fatal(err)
		}
		_ = rc.Control(func(fd uintptr) {
			for _, o := range []struct {
				name       string
				level, opt int
				want       int
			}{
				{"空闲时间", unix.IPPROTO_TCP, keepIdleOpt, int(keepAliveIdle / time.Second)},
				{"探测间隔", unix.IPPROTO_TCP, unix.TCP_KEEPINTVL, int(keepAliveInterval / time.Second)},
				{"探测次数", unix.IPPROTO_TCP, unix.TCP_KEEPCNT, keepAliveCount},
				{"未确认数据超时", unix.IPPROTO_TCP, unackedTimeoutOpt, int(unackedTimeout / unackedTimeoutUnit)},
			} {
				if got, err := unix.GetsockoptInt(int(fd), o.level, o.opt); err != nil || got != o.want {
					t.Errorf("%s = %d（%v），期望 %d", o.name, got, err, o.want)
				}
			}
			if on, err := unix.GetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_KEEPALIVE); err != nil || on == 0 {
				t.Errorf("keepalive 未启用：%d（%v）", on, err)
			}
		})
	}
}

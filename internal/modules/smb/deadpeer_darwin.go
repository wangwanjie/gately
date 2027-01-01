package smb

import (
	"time"

	"golang.org/x/sys/unix"
)

// TCP_RXT_CONNDROPTIME 是 macOS 上与 TCP_USER_TIMEOUT 对应的选项，以秒为单位。
const (
	unackedTimeoutOpt  = unix.TCP_RXT_CONNDROPTIME
	unackedTimeoutUnit = time.Second
	keepIdleOpt        = unix.TCP_KEEPALIVE
)

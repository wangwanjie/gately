package smb

import (
	"time"

	"golang.org/x/sys/unix"
)

// TCP_USER_TIMEOUT 以毫秒为单位。
const (
	unackedTimeoutOpt  = unix.TCP_USER_TIMEOUT
	unackedTimeoutUnit = time.Millisecond
	keepIdleOpt        = unix.TCP_KEEPIDLE
)

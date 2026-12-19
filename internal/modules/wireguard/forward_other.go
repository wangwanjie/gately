//go:build !linux

package wireguard

import (
	"context"
	"errors"
)

// applyForward 在 Linux 之外的平台不支持：转发与源地址转换依赖 nftables / iptables。
func applyForward(_ context.Context, _ string, r fwdRules) ([]string, error) {
	if !r.Forward {
		return nil, nil
	}
	return nil, errors.New("转发与源地址转换只支持 Linux")
}

func removeForward(context.Context, string) {}

func checkForward(context.Context, string) bool { return true }

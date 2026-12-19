//go:build !linux && !darwin

package wireguard

import (
	"errors"
	"net/netip"
)

// platformSupported 表示当前平台能运行 WireGuard 网卡。
const platformSupported = false

var errPlatform = errors.New("WireGuard 组网只支持 Linux 与 macOS")

func cleanupOwned(*ownedLinks) {}

func createLink(linkSpec, *ownedLinks) (link, error) { return nil, errPlatform }

func applyNet(string, netConfig, []netip.Prefix, func(string)) ([]netip.Prefix, error) {
	return nil, errPlatform
}

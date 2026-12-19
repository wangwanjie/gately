//go:build linux || darwin

package wireguard

import "golang.zx2c4.com/wireguard/wgctrl"

func newWGClient() (wgClient, error) {
	return wgctrl.New()
}

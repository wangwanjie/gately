//go:build !no_wireguard

package registry

import (
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/modules/wireguard"
)

func init() {
	register(part{id: wireguard.ID, order: order(wireguard.ID), create: func(*wiring) module.Module { return wireguard.New() }})
}

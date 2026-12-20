//go:build !no_uptime

package registry

import (
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/modules/uptime"
)

func init() {
	register(part{id: uptime.ID, order: order(uptime.ID), create: func(w *wiring) module.Module { return uptime.New() }})
}

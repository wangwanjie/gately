//go:build !no_rclone

package registry

import (
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/modules/rclone"
)

func init() {
	register(part{id: rclone.ID, order: order(rclone.ID), create: func(*wiring) module.Module { return rclone.New() }})
}

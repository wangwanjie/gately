//go:build !no_ntfy

package registry

import (
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/modules/ntfy"
)

func init() {
	register(part{id: ntfy.ID, order: order(ntfy.ID), create: func(*wiring) module.Module { return ntfy.New() }})
}

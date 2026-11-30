//go:build !no_notify

package registry

import (
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/modules/notify"
)

func init() {
	var n *notify.Module
	register(part{
		id:    notify.ID,
		order: order(notify.ID),
		prepare: func(w *wiring) {
			n = notify.New()
			w.notifier = n
		},
		create: func(*wiring) module.Module { return n },
	})
}

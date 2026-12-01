//go:build !no_storage

package registry

import (
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/modules/ssl"
	"github.com/wangwanjie/gately/internal/modules/storage"
)

func init() {
	var files *storage.Module
	register(part{
		id:    storage.ID,
		order: order(storage.ID),
		prepare: func(w *wiring) {
			files = storage.New()
			w.files = files
			// 证书部署可以把证书写入存储挂载点
			w.storagePut = files.PutFile
			w.storageMounts = func() []ssl.StorageMount {
				list := files.MountList()
				out := make([]ssl.StorageMount, 0, len(list))
				for _, mt := range list {
					out = append(out, ssl.StorageMount{Key: mt.Key, Name: mt.Name, Type: mt.Type, Enable: mt.Enable, ReadOnly: mt.ReadOnly})
				}
				return out
			}
		},
		create: func(*wiring) module.Module { return files },
	})
}

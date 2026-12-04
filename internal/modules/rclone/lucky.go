package rclone

import (
	"fmt"

	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/luckyimport"
)

// ImportLucky 实现 luckyimport.Importer：迁移 Lucky 存储管理中开启了“挂载到系统”的 WebDAV 存储。
// 同一份存储管理配置里的本地目录与 WebDAV 存储本身由存储挂载模块导入，这里只处理系统挂载部分。
func (m *Module) ImportLucky(doc luckyimport.Document, opts luckyimport.Options) (*luckyimport.Report, error) {
	items, ok, err := luckyimport.StorageList(doc)
	if !ok {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var mounts []Mount
	found := 0
	rep := &luckyimport.Report{Module: ID, Title: m.Title()}
	for _, it := range items {
		if !it.SystemMount.Enable {
			continue
		}
		found++
		if it.Type != luckyimport.StoreWebDAV {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("%s: 跳过，只支持挂载 WebDAV 存储", it.Remark))
			continue
		}
		mt := Mount{
			Name:       it.Remark,
			Type:       TypeWebDAV,
			URL:        it.Params.WebDAVURL,
			SkipVerify: it.Params.InsecureSkipVerify,
			ReadOnly:   !it.Writable,
			MountPoint: it.SystemMount.MountPoint,
			Enable:     it.Enable && opts.KeepEnabled,
		}
		if !it.Params.WebDAVAnonymous {
			mt.Username, mt.Password = it.Params.WebDAVUser, it.Params.WebDAVPasswd
		}
		if it.Params.Proxy != "" {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("%s: 经 %s 代理访问暂不支持，将直接连接", it.Remark, it.Params.Proxy))
		}
		if err := mt.Validate(); err != nil {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("%s: 跳过，%v", it.Remark, err))
			continue
		}
		mounts = append(mounts, mt)
	}
	if found == 0 {
		return nil, nil
	}
	rep.Found = found
	m.mu.Lock()
	defer m.mu.Unlock()
	names := map[string]bool{}
	for _, mt := range m.cfg.Mounts {
		names[mt.Name] = true
	}
	var fresh []Mount
	for _, mt := range mounts {
		if names[mt.Name] {
			rep.Warnings = append(rep.Warnings, luckyimport.Skipped(mt.Name))
			continue
		}
		names[mt.Name] = true
		mt.Key = crud.NewKey()
		// 导入的挂载点与已启用的挂载点（含本次导入中排在前面、已启用的条目）重叠时保持停用，避免互相遮盖
		if mt.Enable && (m.conflictLocked(&mt) != "" || conflictsWith(fresh, &mt)) {
			mt.Enable = false
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("%s: 挂载点与已启用的挂载点重叠，已导入为停用", mt.Name))
		}
		fresh = append(fresh, mt)
	}
	rep.Imported = len(fresh)
	if opts.DryRun || len(fresh) == 0 {
		return rep, nil
	}
	old := m.cfg.Mounts
	m.cfg.Mounts = append(append([]Mount(nil), old...), fresh...)
	if err := m.saveLocked(); err != nil {
		m.cfg.Mounts = old
		return nil, err
	}
	for _, mt := range fresh {
		if mt.Enable {
			m.applyLocked(mt.Key)
		}
	}
	return rep, nil
}

// conflictsWith 判断 mt 与 list 中已启用的挂载点是否冲突。
func conflictsWith(list []Mount, mt *Mount) bool {
	for i := range list {
		if list[i].Enable && mountPointsConflict(list[i].MountPoint, mt.MountPoint) {
			return true
		}
	}
	return false
}

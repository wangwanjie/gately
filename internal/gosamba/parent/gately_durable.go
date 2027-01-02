//go:build linux || darwin

package parent

import "os"

// 本文件为 Gately 新增，不属于上游 gosamba。
//
// 断线后保留的 durable 句柄仍占着共享模式。MS-SMB2 只为持有 batch oplock 或 handle lease 的句柄保留断线续用，
// 别人的打开请求与它冲突时先触发 break，通知送不到已断开的客户端，句柄随即关闭（§3.3.4.6、§3.3.4.7）。
// gosamba 不授予 oplock 与 lease，没有这一步，冲突的请求会一直被拒绝到句柄过期：
// 一台电脑断线后，其他电脑在一分多钟内删除不了它打开过的文件。这里在冲突发生时直接作废这样的句柄；
// 没有冲突时照常保留，原客户端重连仍能续用。句柄已作废时重连得到 OBJECT_NAME_NOT_FOUND，由客户端重新打开文件。

// conflictingOwners 返回 key 上与这次打开冲突的全部句柄。
func (t *shareModeTable) conflictingOwners(key fileKey, desired, share uint32) []*Open {
	t.mu.Lock()
	defer t.mu.Unlock()
	probe := newShareModeEntry(nil, desired, share)
	var owners []*Open
	for _, e := range t.byFile[key] {
		if entryLive(e, key) && shareConflict(e, probe) {
			owners = append(owners, e.owner)
		}
	}
	return owners
}

// evictDetached 作废 opens 对应的断线句柄并返回 true。只要其中有一个不是断线句柄（仍在使用，或正在被重连收回），
// 作废其余的也无法消除冲突，此时不做任何改动并返回 false。
func (t *DurableTable) evictDetached(opens []*Open) bool {
	if t == nil || len(opens) == 0 {
		return false
	}
	t.mu.Lock()
	// 按指针查找：句柄上的 GUID 字段由 Open.mu 保护，这里不能读取
	keys := make(map[*Open]durableKey, len(opens))
	for _, o := range opens {
		for k, e := range t.entries {
			if e.open == o && !e.attached() {
				keys[o] = k
				break
			}
		}
		if _, ok := keys[o]; !ok {
			t.mu.Unlock()
			return false
		}
	}
	for _, k := range keys {
		delete(t.entries, k)
	}
	t.mu.Unlock()

	// 移出表后只有这里还能释放这些句柄。释放前须放开 t.mu：
	// CREATE 与连接收尾持有 Open.mu 时会再取 t.mu，反过来加锁会死锁。
	for o := range keys {
		unlock := lockOpenForRelease(o)
		releaseOpen(o)
		unlock()
	}
	return true
}

// evictDetachedHolders 在这次打开只与断线句柄冲突时作废它们，返回 true 表示调用方应重新检查共享模式。
func (d *Dispatcher) evictDetachedHolders(key fileKey, desired, share uint32) bool {
	if d.Conn == nil || d.Conn.Durable == nil {
		return false
	}
	owners := sharedShareModes.conflictingOwners(key, desired, share)
	if !d.Conn.Durable.evictDetached(owners) {
		return false
	}
	for _, o := range owners {
		d.Log.Info("disconnected durable handle closed: another open conflicts with it", "path", o.Path)
	}
	return true
}

// checkShareMode 是截断类打开的预检查：与断线句柄冲突时先作废它们再检查一次。
func (d *Dispatcher) checkShareMode(key fileKey, desired, share uint32) bool {
	if sharedShareModes.check(key, desired, share) {
		return true
	}
	return d.evictDetachedHolders(key, desired, share) && sharedShareModes.check(key, desired, share)
}

// sameFile 判断两个描述符是否指向同一个文件（设备号与 inode 相同），任何一方取不到标识都视为不同。
// 调用期间两个描述符都开着，inode 不会被系统回收复用，比对结果可靠。
func sameFile(a, b *os.File) bool {
	if a == nil || b == nil {
		return false
	}
	ka, okA := shareKeyForFd(int(a.Fd()))
	kb, okB := shareKeyForFd(int(b.Fd()))
	return okA && okB && ka == kb
}

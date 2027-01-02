//go:build linux || darwin

package parent

import (
	"bytes"
	"encoding/binary"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/gosamba/smb2"
)

// macOS 删除文件时的打开方式：只要 DELETE 权限，拒绝一切共享。
const macDeleteAccess = accDelete | accFileReadAttributes | accSynchronize

// durableRig 模拟两台客户端：owner 持有 durable 句柄，rival 来自另一条连接，共用同一个句柄表。
type durableRig struct {
	*shareModeFixture
	tbl   *DurableTable
	rival *shareModeFixture
}

func newDurableRig(t *testing.T) *durableRig {
	t.Helper()
	dir := t.TempDir()
	d, sess, tree, tbl := newDurableDispatcher(t, dir)
	f := newShareModeFixtureFrom(t, dir, d, sess, tree)
	rd, rs, rt := newWaitDispatcher(t, dir)
	rd.Conn.Durable = tbl
	rd.Conn.DurableTimeout = time.Minute
	return &durableRig{shareModeFixture: f, tbl: tbl,
		rival: &shareModeFixture{t: t, dir: dir, d: rd, sess: rs, tree: rt, baseline: f.baseline}}
}

// openDurable 打开一个 v2 durable 句柄，id 用作 CreateGuid。
func (r *durableRig) openDurable(name string, id byte, access, share uint32) (*Open, [16]byte) {
	r.t.Helper()
	var data [32]byte
	binary.LittleEndian.PutUint32(data[0:], 30000)
	data[16] = id
	ctxs := smb2.EncodeCreateContexts([]smb2.CreateContext{{Name: tagDH2Q, Data: data[:]}})
	var buf bytes.Buffer
	r.d.handleCreate(&buf, smb2.Header{Command: smb2.CommandCreate, TreeID: r.tree.ID},
		buildCreateBodyShare(name, smb2.CreateDispositionOpen, 0, access, share, ctxs), r.sess)
	hdr, resp, _ := readCreateResponse(r.t, &buf)
	if smb2.Status(hdr.Status) != smb2.StatusSuccess {
		r.t.Fatalf("durable 打开失败：%#x", hdr.Status)
	}
	var guid [16]byte
	guid[0] = id
	return r.tbl.entries[durableKey{clientGuid: r.d.Conn.ClientGuid, createGuid: guid}].open, resp.FileID
}

// drop 模拟 owner 的连接断开，走真实的连接收尾流程。
func (r *durableRig) drop() {
	r.t.Helper()
	tbl := NewSessionTable()
	s := tbl.New()
	for _, o := range r.sess.TakeAllOpens() {
		s.AddOpen(o)
	}
	releaseConnOpens(tbl, r.tbl)
}

// reconnect 用 DH2C 在新会话里收回句柄。
func (r *durableRig) reconnect(fid [16]byte, id byte) (smb2.Status, *shareModeFixture, [16]byte) {
	r.t.Helper()
	var data [36]byte
	copy(data[0:16], fid[:])
	data[16] = id
	ctxs := smb2.EncodeCreateContexts([]smb2.CreateContext{{Name: tagDH2C, Data: data[:]}})
	sess := &Session{}
	tree := sess.AddTree(r.d.Shares[0])
	var buf bytes.Buffer
	r.d.handleCreate(&buf, smb2.Header{Command: smb2.CommandCreate, TreeID: tree.ID},
		buildCreateBodyShare("f.txt", smb2.CreateDispositionOpen, 0, wantRead, shareAll, ctxs), sess)
	hdr, resp, _ := readCreateResponse(r.t, &buf)
	return smb2.Status(hdr.Status),
		&shareModeFixture{t: r.t, dir: r.dir, d: r.d, sess: sess, tree: tree, baseline: r.baseline}, resp.FileID
}

// 客户端断线后，另一台 Mac 立即就能删除它打开过的文件，原句柄不能再收回。
func TestGatelyDurable_ConflictEvictsDetached(t *testing.T) {
	r := newDurableRig(t)
	r.writeFile("f.txt", "body")
	saved, fid := r.openDurable("f.txt", 1, wantReadWrite, shareAll)
	r.drop()

	start := time.Now()
	del := r.rival.mustOpen("f.txt", macDeleteAccess, shareNone)
	if d := time.Since(start); d >= sharingViolationWait {
		t.Errorf("等待了 %v，断线句柄应立即作废", d)
	}
	if r.tbl.len() != 0 {
		t.Error("断线句柄仍在表中")
	}
	if _, err := saved.File.Stat(); err == nil {
		t.Error("断线句柄的文件描述符没有关闭")
	}
	if st, _, _ := r.reconnect(fid, 1); st != smb2.StatusObjectNameNotFound {
		t.Errorf("作废后重连返回 %#x，期望 OBJECT_NAME_NOT_FOUND", uint32(st))
	}
	r.rival.close(del)
	r.assertNoReservations("删除句柄关闭")
}

// 连接仍在时不能作废它的句柄。
func TestGatelyDurable_AttachedKept(t *testing.T) {
	r := newDurableRig(t)
	r.writeFile("f.txt", "body")
	_, fid := r.openDurable("f.txt", 1, wantReadWrite, shareAll)
	r.rival.assertViolation("f.txt", macDeleteAccess, shareNone)
	if r.tbl.len() != 1 {
		t.Error("使用中的句柄被移出了表")
	}
	if st := r.close(fid); st != smb2.StatusSuccess {
		t.Fatalf("关闭失败：%#x", uint32(st))
	}
}

// 不冲突的打开不影响断线句柄，重连照常成功。
func TestGatelyDurable_NoConflictStillReclaims(t *testing.T) {
	r := newDurableRig(t)
	r.writeFile("f.txt", "body")
	_, fid := r.openDurable("f.txt", 1, wantRead, shareAll)
	r.drop()
	r.rival.close(r.rival.mustOpen("f.txt", wantReadWrite, shareAll))
	r.rival.close(r.rival.mustOpen("f.txt", wantAttrsOnly, shareNone))
	st, f2, newFid := r.reconnect(fid, 1)
	if st != smb2.StatusSuccess {
		t.Fatalf("重连返回 %#x，期望成功", uint32(st))
	}
	f2.close(newFid)
}

// 另有使用中的句柄也冲突时，作废断线句柄无济于事，应保留它供重连。
func TestGatelyDurable_LiveConflictKeepsDetached(t *testing.T) {
	r := newDurableRig(t)
	r.writeFile("f.txt", "body")
	_, fid := r.openDurable("f.txt", 1, wantRead, shareAll)
	r.drop()
	live := r.rival.mustOpen("f.txt", wantRead, shareAll)
	r.rival.assertViolation("f.txt", macDeleteAccess, shareNone)
	st, f2, newFid := r.reconnect(fid, 1)
	if st != smb2.StatusSuccess {
		t.Fatalf("重连返回 %#x，期望成功", uint32(st))
	}
	f2.close(newFid)
	r.rival.close(live)
}

// 同一文件上的多个断线句柄一并作废。
func TestGatelyDurable_EvictsAllDetached(t *testing.T) {
	r := newDurableRig(t)
	r.writeFile("f.txt", "body")
	r.openDurable("f.txt", 1, wantRead, shareAll)
	r.openDurable("f.txt", 2, wantReadWrite, shareAll)
	r.drop()
	r.rival.close(r.rival.mustOpen("f.txt", macDeleteAccess, shareNone))
	r.assertNoReservations("作废两个断线句柄")
}

// 覆盖写入走预检查：断线句柄作废后覆盖成功；使用中的独占句柄仍能保护文件内容。
func TestGatelyDurable_TruncatingOpen(t *testing.T) {
	r := newDurableRig(t)
	p := r.writeFile("f.txt", "body")
	r.openDurable("f.txt", 1, wantReadWrite, shareNone)
	if st, _ := r.rival.openDisposition("f.txt", smb2.CreateDispositionOverwriteIf, wantWrite, shareAll); st != smb2.StatusSharingViolation {
		t.Fatalf("独占句柄使用中时覆盖返回 %#x", uint32(st))
	}
	if b, _ := os.ReadFile(p); string(b) != "body" {
		t.Fatalf("被拒绝的覆盖改动了文件：%q", b)
	}
	r.drop()
	st, fid := r.rival.openDisposition("f.txt", smb2.CreateDispositionOverwriteIf, wantWrite, shareAll)
	if st != smb2.StatusSuccess {
		t.Fatalf("断线后覆盖返回 %#x，期望成功", uint32(st))
	}
	r.rival.close(fid)
}

// 重连与冲突的打开同时发生：恰好一方得到句柄，结束后不残留占用。配合 -race 检查加锁。
func TestGatelyDurable_ReclaimRace(t *testing.T) {
	for i := 0; i < 50; i++ {
		r := newDurableRig(t)
		r.writeFile("f.txt", "body")
		_, fid := r.openDurable("f.txt", 1, wantRead, shareAll)
		r.drop()
		var wg sync.WaitGroup
		var delOK, reOK bool
		wg.Add(1)
		go func() {
			defer wg.Done()
			st, del := waitCreate(t, r.rival.d, r.rival.sess, r.rival.tree, "f.txt", macDeleteAccess, shareNone)
			if delOK = st == smb2.StatusSuccess; delOK {
				waitClose(t, r.rival.d, r.rival.sess, r.rival.tree, del)
			}
		}()
		st, f2, newFid := r.reconnect(fid, 1)
		reOK = st == smb2.StatusSuccess
		wg.Wait()
		if delOK == reOK {
			t.Fatalf("第 %d 轮：删除成功=%v，重连成功=%v，应恰好一方成功", i, delOK, reOK)
		}
		if reOK {
			f2.close(newFid)
		}
		r.assertNoReservations("竞争结束")
	}
}

// 重连期间共享模式占用不能出现空档：旧描述符先关闭、新描述符后打开时，占用会被当作失效条目清除，
// 冲突的打开随之成功，重连得到的句柄也不再占用共享模式。这里在重连全程不断检查，冲突的打开始终应被拒绝。
func TestGatelyDurable_ReclaimKeepsReservation(t *testing.T) {
	for i := 0; i < 50; i++ {
		r := newDurableRig(t)
		key, ok := shareKeyForPath(r.writeFile("f.txt", "body"))
		if !ok {
			t.Fatal("取不到文件标识")
		}
		saved, fid := r.openDurable("f.txt", 1, wantRead, shareAll)
		r.drop()

		started, stop, done := make(chan struct{}), make(chan struct{}), make(chan int)
		go func() {
			gaps := 0
			for first := true; ; first = false {
				if sharedShareModes.check(key, macDeleteAccess, shareNone) {
					gaps++
				}
				if first {
					close(started)
				}
				select {
				case <-stop:
					done <- gaps
					return
				default:
				}
			}
		}()
		<-started
		st, f2, newFid := r.reconnect(fid, 1)
		close(stop)
		gaps := <-done
		if st != smb2.StatusSuccess {
			t.Fatalf("第 %d 轮：重连返回 %#x，期望成功", i, uint32(st))
		}
		if gaps != 0 {
			t.Fatalf("第 %d 轮：重连期间有 %d 次检查未发现占用", i, gaps)
		}
		if _, err := saved.File.Stat(); err == nil {
			t.Fatalf("第 %d 轮：重连后旧文件描述符没有关闭", i)
		}
		f2.close(newFid)
		r.assertNoReservations("重连后关闭")
	}
}

// 重连在重新打开文件时失败，旧描述符与共享模式占用都要释放。
func TestGatelyDurable_FailedReclaimReleases(t *testing.T) {
	r := newDurableRig(t)
	p := r.writeFile("f.txt", "body")
	saved, fid := r.openDurable("f.txt", 1, wantRead, shareNone)
	r.drop()
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if st, _, _ := r.reconnect(fid, 1); st != smb2.StatusObjectNameNotFound {
		t.Errorf("文件已删除时重连返回 %#x，期望 OBJECT_NAME_NOT_FOUND", uint32(st))
	}
	if _, err := saved.File.Stat(); err == nil {
		t.Error("重连失败后旧文件描述符没有关闭")
	}
	r.assertNoReservations("重连失败")
}

// 断线期间原路径换成了另一个文件时拒绝重连，避免把原文件的写入落到新文件上。
func TestGatelyDurable_ReplacedFileRefused(t *testing.T) {
	cases := []struct {
		name    string
		replace func(path string) error
	}{
		{"改名覆盖", func(path string) error {
			if err := os.WriteFile(path+".tmp", []byte("new"), 0o644); err != nil {
				return err
			}
			return os.Rename(path+".tmp", path)
		}},
		{"原文件移走后新建", func(path string) error {
			if err := os.Rename(path, path+".bak"); err != nil {
				return err
			}
			return os.WriteFile(path, []byte("new"), 0o644)
		}},
		{"删除后新建", func(path string) error {
			if err := os.Remove(path); err != nil {
				return err
			}
			return os.WriteFile(path, []byte("new"), 0o644)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newDurableRig(t)
			r.writeFile("f.txt", "body")
			saved, fid := r.openDurable("f.txt", 1, wantReadWrite, shareAll)
			r.drop()
			if err := c.replace(saved.Path); err != nil {
				t.Fatal(err)
			}
			if st, _, _ := r.reconnect(fid, 1); st != smb2.StatusObjectNameNotFound {
				t.Errorf("重连返回 %#x，期望 OBJECT_NAME_NOT_FOUND", uint32(st))
			}
			if r.tbl.len() != 0 {
				t.Error("拒绝重连后句柄仍在表中")
			}
			if _, err := saved.File.Stat(); err == nil {
				t.Error("拒绝重连后旧描述符没有关闭")
			}
			r.assertNoReservations("拒绝重连")
			// 客户端随后重新打开，得到的是新文件
			r.rival.close(r.rival.mustOpen("f.txt", wantReadWrite, shareNone))
		})
	}
}

// 断线期间只是内容被改动，文件还是原来那个，重连照常成功。
func TestGatelyDurable_ModifiedInPlaceStillReclaims(t *testing.T) {
	r := newDurableRig(t)
	r.writeFile("f.txt", "body")
	saved, fid := r.openDurable("f.txt", 1, wantReadWrite, shareAll)
	r.drop()
	if err := os.WriteFile(saved.Path, []byte("changed in place"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, f2, newFid := r.reconnect(fid, 1)
	if st != smb2.StatusSuccess {
		t.Fatalf("重连返回 %#x，期望成功", uint32(st))
	}
	f2.close(newFid)
	r.assertNoReservations("重连后的句柄关闭")
}

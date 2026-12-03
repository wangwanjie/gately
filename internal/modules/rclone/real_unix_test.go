//go:build !windows

package rclone

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// rclone 被强制结束（kill -9）后挂载点会失联；Gately 在自动重启前清理它，重启后恢复挂载。仅 Linux 验证。
func TestRealStaleMountRecovery(t *testing.T) {
	bin := realBin(t)
	if runtime.GOOS != "linux" {
		t.Skip("失联挂载的清理只在 Linux 验证")
	}
	old := depsProvider
	depsProvider = checkDeps
	checkDepsCacheReset()
	t.Cleanup(func() { depsProvider = old; checkDepsCacheReset() })
	if d := checkDeps(); len(d.Missing) > 0 {
		t.Skipf("缺少 FUSE: %v", d.Missing)
	}
	remote := t.TempDir()
	if err := os.WriteFile(filepath.Join(remote, "hello.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	addr := "127.0.0.1:" + freePort(t)
	serve := exec.Command(bin, "serve", "webdav", remote, "--addr", addr)
	serve.Env = append(os.Environ(), "RCLONE_CONFIG="+filepath.Join(t.TempDir(), "x.conf"))
	if err := serve.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serve.Process.Kill(); _ = serve.Wait() })
	waitFor(t, "WebDAV 服务就绪", func() bool {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			return false
		}
		conn.Close()
		return true
	})

	_, srv, _ := newTestModule(t)
	doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"binPath": bin}, nil)
	body := goodMount(t)
	body.URL = "http://" + addr
	body.Password = ""
	body.Username = ""
	body.Enable = true
	var v MountView
	if code := doJSON(t, "POST", srv.URL+"/api/rclone/mounts", body, &v); code != 200 {
		t.Fatalf("新增失败: %d", code)
	}
	readOK := func() bool {
		data, err := os.ReadFile(filepath.Join(body.MountPoint, "hello.txt"))
		return err == nil && string(data) == "hi"
	}
	waitForTimeout(t, 40*time.Second, "首次挂载", readOK)
	var cur MountView
	waitFor(t, "取得进程号", func() bool {
		var list []MountView
		doJSON(t, "GET", srv.URL+"/api/rclone/mounts", nil, &list)
		if len(list) != 1 {
			return false
		}
		cur = list[0]
		return cur.State.PID > 0
	})
	// 强制结束：FUSE 不会被卸载，挂载点失联
	if err := syscall.Kill(cur.State.PID, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	// 托管器退避 1 秒后重启，启动前清理失联挂载，新进程重新挂载成功
	waitForTimeout(t, 60*time.Second, "重启后恢复挂载", func() bool {
		var list []MountView
		doJSON(t, "GET", srv.URL+"/api/rclone/mounts", nil, &list)
		return len(list) == 1 && list[0].State.Restarts >= 1 && list[0].State.PID != cur.State.PID && readOK()
	})
}

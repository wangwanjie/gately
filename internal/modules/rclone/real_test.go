package rclone

import (
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// 以下测试使用真实的 rclone，设置环境变量 RCLONE_TEST_BIN 指向 rclone 程序才会运行：
//
//	RCLONE_TEST_BIN=/path/to/rclone go test ./internal/modules/rclone -run TestReal -v
func realBin(t *testing.T) string {
	t.Helper()
	bin := os.Getenv("RCLONE_TEST_BIN")
	if bin == "" {
		t.Skip("未设置 RCLONE_TEST_BIN")
	}
	return bin
}

// 密码隐藏格式必须与 rclone 互通：我们生成的密文由 rclone reveal 还原，rclone obscure 的密文由我们还原。
func TestRealObscureCompat(t *testing.T) {
	bin := realBin(t)
	for _, plain := range []string{"p", "p@ss word", "中文密码", strings.Repeat("长", 50)} {
		mine, err := obscure(plain)
		if err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(bin, "reveal", mine).Output()
		if err != nil || strings.TrimRight(string(out), "\r\n") != plain {
			t.Fatalf("rclone 无法还原我们的密文 %q: %q %v", plain, out, err)
		}
		theirs, err := exec.Command(bin, "obscure", plain).Output()
		if err != nil {
			t.Fatal(err)
		}
		got, err := reveal(strings.TrimSpace(string(theirs)))
		if err != nil || got != plain {
			t.Fatalf("我们无法还原 rclone 的密文 %q: %q %v", plain, got, err)
		}
	}
}

// 真实挂载：本机起一个带账号密码的 rclone WebDAV 服务，经 Gately 挂载后读写文件，停用后卸载。
// Linux 需要 FUSE（root 或 fusermount），macOS 使用 NFS 方式，Windows 需要 WinFsp。
func TestRealMountReadWrite(t *testing.T) {
	bin := realBin(t)
	if runtime.GOOS == "windows" {
		t.Skip("Windows 需要手工验证")
	}
	old := depsProvider
	depsProvider = checkDeps
	checkDepsCacheReset()
	t.Cleanup(func() { depsProvider = old; checkDepsCacheReset() })
	if d := checkDeps(); runtime.GOOS == "linux" && len(d.Missing) > 0 {
		t.Skipf("缺少 FUSE: %v", d.Missing)
	}

	// 远端：rclone serve webdav
	remote := t.TempDir()
	if err := os.WriteFile(filepath.Join(remote, "hello.txt"), []byte("hello from remote"), 0o644); err != nil {
		t.Fatal(err)
	}
	addr := "127.0.0.1:" + freePort(t)
	serve := exec.Command(bin, "serve", "webdav", remote, "--addr", addr, "--user", "u", "--pass", "p@ss word")
	serve.Env = append(os.Environ(), "RCLONE_CONFIG="+filepath.Join(t.TempDir(), "x.conf"))
	if err := serve.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serve.Process.Kill(); _ = serve.Wait() })
	waitFor(t, "WebDAV 服务就绪", func() bool {
		req, _ := http.NewRequest("PROPFIND", "http://"+addr+"/", nil)
		req.SetBasicAuth("u", "p@ss word")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode < 500
	})

	_, srv, _ := newTestModule(t)
	if code := doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"binPath": bin}, nil); code != 200 {
		t.Fatalf("保存程序路径失败: %d", code)
	}
	body := goodMount(t)
	body.URL = "http://" + addr
	body.Username, body.Password = "u", "p@ss word"
	body.Enable = true
	var v MountView
	if code := doJSON(t, "POST", srv.URL+"/api/rclone/mounts", body, &v); code != 200 {
		t.Fatalf("新增失败: %d", code)
	}
	// 等待挂载成功：目录里能读到远端文件
	deadline := time.Now().Add(40 * time.Second)
	for {
		if data, err := os.ReadFile(filepath.Join(body.MountPoint, "hello.txt")); err == nil && string(data) == "hello from remote" {
			break
		}
		if time.Now().After(deadline) {
			var list []MountView
			doJSON(t, "GET", srv.URL+"/api/rclone/mounts", nil, &list)
			t.Fatalf("挂载超时: %+v", list)
		}
		time.Sleep(300 * time.Millisecond)
	}
	// 写入后远端可见
	if err := os.WriteFile(filepath.Join(body.MountPoint, "new.txt"), []byte("written via mount"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 写入缓存模式默认延迟 5 秒后才上传
	waitForTimeout(t, 30*time.Second, "写入同步到远端", func() bool {
		data, err := os.ReadFile(filepath.Join(remote, "new.txt"))
		return err == nil && string(data) == "written via mount"
	})
	// 状态：已挂载
	waitFor(t, "状态显示已挂载", func() bool {
		var list []MountView
		doJSON(t, "GET", srv.URL+"/api/rclone/mounts", nil, &list)
		return len(list) == 1 && list[0].Mounted
	})
	// 停用后卸载：挂载点不再有文件系统，目录为空
	doJSON(t, "PUT", srv.URL+"/api/rclone/mounts/"+v.Key+"/enable", map[string]bool{"enable": false}, nil)
	waitFor(t, "卸载", func() bool {
		st := checkMount(body.MountPoint)
		return !st.Mounted && !st.Stale
	})
	if entries, _ := os.ReadDir(body.MountPoint); len(entries) != 0 {
		t.Fatalf("卸载后挂载点应为空目录: %v", entries)
	}
	// 远端文件保持完好
	if _, err := os.Stat(filepath.Join(remote, "hello.txt")); err != nil {
		t.Fatalf("远端文件不应受影响: %v", err)
	}
}

// freePort 返回一个本机空闲端口。
func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	_, port, _ := strings.Cut(l.Addr().String(), ":")
	return port
}

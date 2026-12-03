package rclone

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// Deps 描述当前系统上挂载网盘所需的依赖，供界面提示用户安装。
type Deps struct {
	OS string `json:"os"`
	// Missing 列出缺少的依赖：fuse-device（没有 /dev/fuse）、fusermount（没有 fusermount3 或 fusermount）、winfsp（Windows 未安装 WinFsp）
	Missing []string `json:"missing"`
	// FuseInstalled 在 macOS 上表示已安装 macFUSE 或 FUSE-T；缺少时自动方式改用 NFS，不需要安装
	FuseInstalled bool `json:"fuseInstalled"`
	// OpenWrt 与 Docker 用于界面给出对应的安装提示
	OpenWrt bool `json:"openwrt"`
	Docker  bool `json:"docker"`
	// Modes 为当前系统可选的挂载方式
	Modes []string `json:"modes"`
}

// depsProvider 检查系统依赖，测试中替换。
var depsProvider = checkDeps

// depsCache 缓存依赖检查结果，列表接口每次返回都要用到挂载方式，不必每次都访问文件系统。
var depsCache struct {
	sync.Mutex
	at time.Time
	d  Deps
}

// checkDepsCached 返回最近 30 秒内的依赖检查结果。
func checkDepsCached() Deps {
	depsCache.Lock()
	defer depsCache.Unlock()
	if time.Since(depsCache.at) > 30*time.Second {
		depsCache.d, depsCache.at = depsProvider(), time.Now()
	}
	return depsCache.d
}

// checkDeps 检查当前系统的挂载依赖。
func checkDeps() Deps {
	d := Deps{OS: runtime.GOOS, Missing: []string{}, Modes: []string{ModeAuto, ModeFuse}}
	if runtime.GOOS != "windows" {
		d.Modes = append(d.Modes, ModeNFS)
	}
	if _, err := os.Stat("/etc/openwrt_release"); err == nil {
		d.OpenWrt = true
	}
	if _, err := os.Stat("/.dockerenv"); err == nil {
		d.Docker = true
	}
	switch runtime.GOOS {
	case "linux", "freebsd":
		if _, err := os.Stat("/dev/fuse"); err != nil {
			d.Missing = append(d.Missing, "fuse-device")
		}
		if !hasCommand("fusermount3") && !hasCommand("fusermount") {
			d.Missing = append(d.Missing, "fusermount")
		}
		d.FuseInstalled = len(d.Missing) == 0
	case "darwin":
		d.FuseInstalled = anyExists("/Library/Filesystems/macfuse.fs", "/Library/Filesystems/osxfuse.fs", "/Library/Filesystems/fuse-t.fs")
	case "windows":
		if !winfspInstalled() {
			d.Missing = append(d.Missing, "winfsp")
		}
		d.FuseInstalled = len(d.Missing) == 0
	}
	return d
}

func hasCommand(name string) bool {
	_, err := lookPath(name)
	return err == nil
}

// lookPath 在 PATH 之外补充 sbin 等目录查找，Gately 以服务运行时 PATH 常常不含 /sbin。
func lookPath(name string) (string, error) {
	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	if runtime.GOOS == "windows" {
		return "", exec.ErrNotFound
	}
	for _, dir := range []string{"/usr/sbin", "/sbin", "/usr/local/sbin", "/usr/bin", "/bin"} {
		p := filepath.Join(dir, name)
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p, nil
		}
	}
	return "", exec.ErrNotFound
}

func anyExists(paths ...string) bool {
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

// statTimeout 在限定时间内读取路径信息。已失联的 FUSE 挂载点上 stat 可能一直阻塞，不能卡住界面轮询。
func statTimeout(path string, timeout time.Duration) (os.FileInfo, error) {
	type result struct {
		fi  os.FileInfo
		err error
	}
	ch := make(chan result, 1)
	go func() {
		fi, err := os.Stat(path)
		ch <- result{fi, err}
	}()
	select {
	case r := <-ch:
		return r.fi, r.err
	case <-time.After(timeout):
		return nil, os.ErrDeadlineExceeded
	}
}

// checkDepsCacheReset 清除依赖检查的缓存，测试替换 depsProvider 后调用。
func checkDepsCacheReset() {
	depsCache.Lock()
	depsCache.at = time.Time{}
	depsCache.Unlock()
}

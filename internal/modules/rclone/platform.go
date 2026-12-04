package rclone

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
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

// fsTimeout 是访问挂载点等可能失联的路径时的等待上限。
var fsTimeout = 2 * time.Second

// osStat 与 osReadDir 在测试中替换为会阻塞的桩，模拟失联的挂载点。
var (
	osStat    = os.Stat
	osReadDir = os.ReadDir
)

// fsCall 是一次在途的文件系统调用。
type fsCall struct {
	done chan struct{}
	val  any
	err  error
}

// fsFlight 按“操作 + 路径”记录在途的调用：失联的 FUSE/NFS 挂载点上 stat 可能永远不返回，
// 超时后那次调用的 goroutine 仍占着一个系统线程。同一路径上一次调用还没返回时不再派发新的调用，
// 后来者等待同一次调用（同样受超时限制），所以每个失联路径最多只占一个线程，不会随轮询累积。
var fsFlight = struct {
	sync.Mutex
	m map[string]*fsCall
}{m: map[string]*fsCall{}}

// fsDo 在 fsTimeout 内执行 fn；同一 key 已有调用在途时等待它的结果，不重复执行。超时返回 os.ErrDeadlineExceeded。
func fsDo[T any](key string, fn func() (T, error)) (T, error) {
	fsFlight.Lock()
	c := fsFlight.m[key]
	if c == nil {
		c = &fsCall{done: make(chan struct{})}
		fsFlight.m[key] = c
		go func() {
			v, err := fn()
			c.val, c.err = v, err
			fsFlight.Lock()
			delete(fsFlight.m, key)
			fsFlight.Unlock()
			close(c.done)
		}()
	}
	fsFlight.Unlock()
	var zero T
	select {
	case <-c.done:
		if c.err != nil {
			return zero, c.err
		}
		v, _ := c.val.(T)
		return v, nil
	case <-time.After(fsTimeout):
		return zero, os.ErrDeadlineExceeded
	}
}

// statTimeout 在限定时间内读取路径信息。已失联的 FUSE 挂载点上 stat 可能一直阻塞，不能卡住界面轮询与配置修改。
func statTimeout(path string) (os.FileInfo, error) {
	stat := osStat
	return fsDo("stat\x00"+path, func() (os.FileInfo, error) { return stat(path) })
}

// readDirTimeout 在限定时间内列出目录。
func readDirTimeout(path string) ([]os.DirEntry, error) {
	read := osReadDir
	return fsDo("readdir\x00"+path, func() ([]os.DirEntry, error) { return read(path) })
}

// overlapTimeout 判断两个挂载点是否重叠。fsperm.Overlap 会解析符号链接并逐级 stat，碰到失联的挂载点会阻塞；
// 超时后退回只按路径文本比较（失联的挂载点本身不是符号链接，文本比较足以判断嵌套）。
func overlapTimeout(a, b string) bool {
	overlap := overlapFn
	ok, err := fsDo("overlap\x00"+a+"\x00"+b, func() (bool, error) { return overlap(a, b), nil })
	if err != nil {
		return lexicalOverlap(a, b)
	}
	return ok
}

// lexicalOverlap 只按路径文本判断两个路径是否相同或嵌套。
func lexicalOverlap(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		a, b = strings.ToLower(a), strings.ToLower(b)
	}
	within := func(parent, child string) bool {
		if parent == child {
			return true
		}
		sep := string(filepath.Separator)
		if !strings.HasSuffix(parent, sep) {
			parent += sep
		}
		return strings.HasPrefix(child, parent)
	}
	return within(a, b) || within(b, a)
}

// checkDepsCacheReset 清除依赖检查的缓存，测试替换 depsProvider 后调用。
func checkDepsCacheReset() {
	depsCache.Lock()
	depsCache.at = time.Time{}
	depsCache.Unlock()
}

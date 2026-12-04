package rclone

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/wangwanjie/gately/internal/fsperm"
)

// checkWholeDirTimeout 检查挂载点是否与 Gately 的配置目录重叠。完整检查要解析符号链接，
// 挂载点失联时会阻塞，超时后退回只按路径文本比较。
func checkWholeDirTimeout(path string) error {
	check := checkWholeDirFn
	_, err := fsDo("whole\x00"+path, func() (struct{}, error) { return struct{}{}, check(path) })
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return fsperm.CheckWholeDirLexical(path)
	}
	return err
}

// unixSystemDirs 是不能作为挂载点、也不能位于其中的系统目录（Linux、FreeBSD、OpenWrt）。
// 挂到这些位置会遮住系统文件，或让网盘里的文件被当作配置、计划任务、开机脚本加载。
var unixSystemDirs = []string{
	"/etc", "/bin", "/sbin", "/usr", "/lib", "/lib32", "/lib64", "/libx32", "/boot", "/proc", "/sys", "/dev",
	"/var/spool", "/var/lib/dpkg", "/var/lib/rpm", "/root/.ssh",
}

// darwinSystemDirs 是 macOS 上额外的系统目录（/etc、/var 实际位于 /private 下）。/System 受系统完整性保护无法挂载，
// 且 /home 等目录解析后位于 /System/Volumes/Data 下，不列入。
var darwinSystemDirs = []string{"/Library", "/private/etc", "/private/var/at", "/private/var/root"}

// sensitiveNames 是不论位于何处都不能作为挂载点或其上级的目录名：SSH 公钥目录与登录启动项目录。
var sensitiveNames = []string{".ssh", "LaunchAgents", "LaunchDaemons", "autostart"}

// systemDir 返回 mp 所在的系统目录，不在系统目录中时返回空串。同时检查原始路径与解析符号链接后的路径
// （macOS 的 /etc 指向 /private/etc）；解析可能碰到失联的挂载点，带超时，超时只检查原始路径。
func systemDir(mp string) string {
	paths := []string{filepath.Clean(mp)}
	if real, err := fsDo("resolve\x00"+mp, func() (string, error) { return resolveExisting(mp), nil }); err == nil && real != paths[0] {
		paths = append(paths, real)
	}
	for _, p := range paths {
		if dir := systemDirOf(p); dir != "" {
			return dir
		}
	}
	return ""
}

// systemDirOf 按路径文本判断 p 是否位于系统目录中。
func systemDirOf(p string) string {
	if runtime.GOOS == "windows" {
		return windowsSystemDir(p)
	}
	dirs := unixSystemDirs
	if runtime.GOOS == "darwin" {
		dirs = append(append([]string(nil), dirs...), darwinSystemDirs...)
	}
	for _, d := range dirs {
		if pathWithin(d, p) {
			return d
		}
	}
	for _, seg := range strings.Split(p, string(filepath.Separator)) {
		for _, n := range sensitiveNames {
			if strings.EqualFold(seg, n) {
				return seg
			}
		}
	}
	return ""
}

// windowsSystemDir 判断 Windows 路径是否位于系统目录或启动文件夹中。
func windowsSystemDir(p string) string {
	var dirs []string
	for _, env := range []string{"SystemRoot", "ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
		if v := os.Getenv(env); v != "" {
			dirs = append(dirs, filepath.Clean(v))
		}
	}
	dirs = append(dirs, `C:\Windows`, `C:\Program Files`, `C:\Program Files (x86)`)
	for _, d := range dirs {
		if pathWithin(d, p) {
			return d
		}
	}
	lower := strings.ToLower(p)
	if strings.Contains(lower, `\start menu\programs\startup`) || strings.Contains(lower, `\.ssh`) {
		return p
	}
	return ""
}

// pathWithin 判断 child 是否等于 parent 或位于其中；Windows 与 macOS 不区分大小写。
func pathWithin(parent, child string) bool {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		parent, child = strings.ToLower(parent), strings.ToLower(child)
	}
	if parent == child {
		return true
	}
	sep := string(filepath.Separator)
	if !strings.HasSuffix(parent, sep) {
		parent += sep
	}
	return strings.HasPrefix(child, parent)
}

// resolveExisting 解析路径中已存在部分的符号链接，再拼回尚不存在的部分。
func resolveExisting(p string) string {
	rest := ""
	for cur := filepath.Clean(p); ; {
		if real, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(real, rest)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return filepath.Clean(p)
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

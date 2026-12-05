package rclone

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"runtime"
	"strings"

	"github.com/wangwanjie/gately/internal/cmdargs"
)

// obscureKey 是 rclone 隐藏密码所用的固定密钥（fs/config/obscure）。它只用于让配置里的密码不以明文出现，
// 并不是加密；rclone 的 WebDAV 后端只接受这种形式的密码。
var obscureKey = []byte{
	0x9c, 0x93, 0x5b, 0x48, 0x73, 0x0a, 0x55, 0x4d,
	0x6b, 0xfd, 0x7c, 0x63, 0xc8, 0x86, 0xa9, 0x2b,
	0xd3, 0x90, 0x19, 0x8e, 0xb8, 0x12, 0x8a, 0xfb,
	0xf4, 0xde, 0x16, 0x2b, 0x8b, 0x95, 0xf6, 0x38,
}

// obscure 把明文密码转换为 rclone 接受的格式，与 `rclone obscure` 的结果等价（每次的随机前缀不同）。
func obscure(plain string) (string, error) {
	block, err := aes.NewCipher(obscureKey)
	if err != nil {
		return "", err
	}
	buf := make([]byte, aes.BlockSize+len(plain))
	iv := buf[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}
	cipher.NewCTR(block, iv).XORKeyStream(buf[aes.BlockSize:], []byte(plain))
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// reveal 还原 obscure 的结果，只用于测试与自检。
func reveal(obscured string) (string, error) {
	data, err := base64.RawURLEncoding.DecodeString(obscured)
	if err != nil {
		return "", err
	}
	if len(data) < aes.BlockSize {
		return "", errors.New("密文过短")
	}
	block, err := aes.NewCipher(obscureKey)
	if err != nil {
		return "", err
	}
	out := make([]byte, len(data)-aes.BlockSize)
	cipher.NewCTR(block, data[:aes.BlockSize]).XORKeyStream(out, data[aes.BlockSize:])
	return string(out), nil
}

// subcommand 返回实际使用的 rclone 子命令：mount（FUSE / WinFsp）或 nfsmount（本机 NFS）。
func (m *Mount) subcommand(d Deps) string {
	switch m.MountMode {
	case ModeFuse:
		return "mount"
	case ModeNFS:
		return "nfsmount"
	}
	// 自动：macOS 没有安装 macFUSE 或 FUSE-T 时改用 NFS，不要求用户安装第三方驱动
	if runtime.GOOS == "darwin" && !d.FuseInstalled {
		return "nfsmount"
	}
	return "mount"
}

// args 生成 rclone 命令行。每个选项都写成 --名称=值，值不会被当成另一个选项；
// 账号、密码与证书开关通过环境变量传递（见 env），不出现在命令行（ps 可见）。cacheDir 为该挂载点专用的缓存目录。
func (m *Mount) args(d Deps, cacheDir string) ([]string, error) {
	cmd := m.subcommand(d)
	fuse := cmd == "mount"
	remote := ":webdav:"
	if m.RootPath != "" {
		remote += m.RootPath
	}
	args := []string{cmd, remote, m.MountPoint, "--cache-dir=" + cacheDir}
	o := m.merged()
	add := func(name, value string) {
		if value != "" {
			args = append(args, "--"+name+"="+value)
		}
	}
	flag := func(name string, on bool) {
		if on {
			args = append(args, "--"+name)
		}
	}
	// 设备名（df、mount 里显示的文件系统名）：on-the-fly 后端默认是 webdav{随机串}:，改为跟随挂载点名称
	add("devname", deviceName(m))
	add("vfs-cache-mode", o.VFSCacheMode)
	add("vfs-cache-max-size", o.VFSCacheMaxSize)
	add("vfs-cache-max-age", o.VFSCacheMaxAge)
	add("dir-cache-time", o.DirCacheTime)
	add("vfs-read-ahead", o.ReadAhead)
	add("buffer-size", o.BufferSize)
	add("vfs-read-chunk-size", o.ReadChunkSize)
	add("attr-timeout", o.AttrTimeout)
	flag("read-only", m.ReadOnly)
	flag("no-modtime", o.NoModTime)
	if runtime.GOOS != "windows" {
		add("uid", o.UID)
		add("gid", o.GID)
		add("umask", o.Umask)
		// allow-other 只对 FUSE 有意义，NFS 方式下忽略
		if fuse {
			flag("allow-other", o.AllowOther)
		}
		flag("allow-non-empty", o.AllowNonEmpty)
	}
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		add("volname", o.VolName)
	}
	if runtime.GOOS == "windows" {
		flag("network-mode", o.NetworkMode)
	}
	extra, err := cmdargs.Split(m.ExtraArgs)
	if err != nil {
		return nil, err
	}
	return append(args, extra...), nil
}

// deviceName 返回传给 --devname 的设备名：取挂载点名称，名称为空时取 key。
// 设备名会写进 FUSE 的 -o fsname=...，逗号、反斜杠、控制字符与空白会破坏选项解析，统一替换为下划线。
func deviceName(m *Mount) string {
	name := strings.TrimSpace(m.Name)
	if name == "" {
		name = m.Key
	}
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || r == ',' || r == '\\' || r == ' ' || r == '\t' {
			return '_'
		}
		return r
	}, name)
	// 名称以 - 开头会被当成选项，值已用 --devname= 连接，这里仍去掉以免被 fusermount 误解
	return strings.TrimLeft(name, "-")
}

// env 返回传给 rclone 的环境变量：配置文件固定为 Gately 数据目录里的空文件（避免读取用户自己的 rclone.conf），
// WebDAV 地址、账号、已隐藏的密码、厂商与证书开关。
func (m *Mount) env(confPath string) ([]string, error) {
	env := []string{
		"RCLONE_CONFIG=" + confPath,
		"RCLONE_WEBDAV_URL=" + m.URL,
	}
	if m.Username != "" {
		env = append(env, "RCLONE_WEBDAV_USER="+m.Username)
	}
	if m.Password != "" {
		pass, err := obscure(m.Password)
		if err != nil {
			return nil, err
		}
		env = append(env, "RCLONE_WEBDAV_PASS="+pass)
	}
	if m.Vendor != "" {
		env = append(env, "RCLONE_WEBDAV_VENDOR="+m.Vendor)
	}
	if m.SkipVerify {
		env = append(env, "RCLONE_NO_CHECK_CERTIFICATE=true")
	}
	return env, nil
}

// sameMountPoint 判断两个挂载点是否指向同一位置；Windows 与 macOS 默认不区分大小写。
func sameMountPoint(a, b string) bool {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

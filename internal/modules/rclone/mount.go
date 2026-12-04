package rclone

import (
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/wangwanjie/gately/internal/crud"
)

// 远端类型。目前只托管 WebDAV，字段保留以便以后扩展其他后端。
const (
	TypeWebDAV = "webdav"
)

// 挂载方式。
const (
	// ModeAuto 按平台自动选择：macOS 已安装 macFUSE 或 FUSE-T 时用 FUSE，否则用不依赖第三方驱动的 NFS，其他平台用 FUSE
	ModeAuto = "auto"
	// ModeFuse 使用 rclone mount（Linux 的 FUSE、macOS 的 macFUSE、Windows 的 WinFsp）
	ModeFuse = "fuse"
	// ModeNFS 使用 rclone nfsmount（经本机 NFS 服务挂载，不需要 FUSE，Windows 不支持）
	ModeNFS = "nfs"
)

// 缓存模式取值，与 rclone 的 --vfs-cache-mode 一致。
var cacheModes = map[string]bool{"off": true, "minimal": true, "writes": true, "full": true}

// webdavVendors 是 rclone WebDAV 后端的厂商预设；留空表示 other。
var webdavVendors = map[string]bool{
	"": true, "other": true, "nextcloud": true, "owncloud": true, "sharepoint": true,
	"sharepoint-ntlm": true, "fastmail": true, "rclone": true,
}

const (
	// 预设名称。选了预设后，参数中留空的项使用预设值，填写了的项优先
	PresetStandard = "standard"
	PresetMedia    = "media"
	PresetLowMem   = "lowmem"
	PresetCustom   = "custom"
)

// Options 是 rclone mount 的常用参数。留空表示沿用预设（预设也没有则用 rclone 默认值）；
// 其他未列出的参数写在 Mount.ExtraArgs 中。
type Options struct {
	// 缓存与读取：缓存模式、缓存上限、缓存保留时间、目录缓存时间、预读、内存缓冲、读取块大小、属性缓存时间
	VFSCacheMode    string `json:"vfsCacheMode,omitempty"`
	VFSCacheMaxSize string `json:"vfsCacheMaxSize,omitempty"`
	VFSCacheMaxAge  string `json:"vfsCacheMaxAge,omitempty"`
	DirCacheTime    string `json:"dirCacheTime,omitempty"`
	ReadAhead       string `json:"readAhead,omitempty"`
	BufferSize      string `json:"bufferSize,omitempty"`
	ReadChunkSize   string `json:"readChunkSize,omitempty"`
	AttrTimeout     string `json:"attrTimeout,omitempty"`
	// 权限（Windows 不支持）：文件属主、属组与权限掩码（八进制，如 022）
	UID   string `json:"uid,omitempty"`
	GID   string `json:"gid,omitempty"`
	Umask string `json:"umask,omitempty"`
	// AllowOther 允许其他用户访问挂载点（仅 FUSE，需要 /etc/fuse.conf 开启 user_allow_other 或以 root 运行）
	AllowOther bool `json:"allowOther,omitempty"`
	// AllowNonEmpty 允许挂载到非空目录（仅 Linux 的 FUSE）
	AllowNonEmpty bool `json:"allowNonEmpty,omitempty"`
	// NoModTime 不读取与设置修改时间，用于不支持修改时间的服务端，可加快目录列表
	NoModTime bool `json:"noModTime,omitempty"`
	// VolName 为资源管理器与访达中显示的卷名（仅 Windows 与 macOS）
	VolName string `json:"volName,omitempty"`
	// NetworkMode 在 Windows 上作为网络驱动器显示，而不是本地磁盘
	NetworkMode bool `json:"networkMode,omitempty"`
}

// presets 是预设对应的参数。
var presets = map[string]Options{
	// 标准：读写都有缓存，适合日常文档与大多数 WebDAV 服务
	PresetStandard: {VFSCacheMode: "writes", DirCacheTime: "5m"},
	// 影音：完整缓存与较大的预读，适合播放视频、音乐；缓存放在磁盘上，上限 10G
	PresetMedia: {VFSCacheMode: "full", VFSCacheMaxSize: "10G", VFSCacheMaxAge: "12h", DirCacheTime: "30m", ReadAhead: "128M", BufferSize: "32M"},
	// 低内存：路由器等内存与闪存都小的设备，不落盘缓存、缓冲很小
	PresetLowMem: {VFSCacheMode: "minimal", DirCacheTime: "5m", BufferSize: "4M", ReadChunkSize: "8M"},
	// 自定义：完全按下面填写的参数，没填的用 rclone 默认值
	PresetCustom: {},
}

// PresetValues 返回预设对应的参数，供界面显示预设值。
func PresetValues() map[string]Options {
	out := make(map[string]Options, len(presets))
	for k, v := range presets {
		out[k] = v
	}
	return out
}

// Mount 是一个由 rclone 托管的网盘挂载点。
type Mount struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group  string `json:"group"`
	Remark string `json:"remark"`
	Enable bool   `json:"enable"`
	// Type 为远端类型，目前只有 webdav，留空按 webdav
	Type string `json:"type"`

	// 远端 WebDAV
	URL      string `json:"url"`
	Username string `json:"username"`
	Password string `json:"password"`
	// Vendor 为 WebDAV 厂商预设，留空等同 other
	Vendor string `json:"vendor"`
	// SkipVerify 跳过 HTTPS 证书校验
	SkipVerify bool `json:"skipVerify"`
	// RootPath 为远端子目录，留空挂载根目录
	RootPath string `json:"rootPath"`

	// MountPoint 是挂载点：Linux、macOS 为已存在或可创建的绝对路径目录；Windows 为盘符（如 X:，* 表示自动分配）或不存在的目录
	MountPoint string `json:"mountPoint"`
	// MountMode 为 auto、fuse 或 nfs，留空按 auto
	MountMode string `json:"mountMode"`
	ReadOnly  bool   `json:"readOnly"`
	// Preset 为参数预设，留空按 standard
	Preset  string  `json:"preset"`
	Options Options `json:"options"`
	// ExtraArgs 原样追加到 rclone 命令行，支持引号与反斜杠转义
	ExtraArgs string `json:"extraArgs"`
}

var (
	// 数值参数只允许数字、字母与少量符号（如 10G、1h30m、off），避免经参数值夹带其他选项
	optionValueRe = regexp.MustCompile(`^[0-9A-Za-z._+-]{1,32}$`)
	umaskRe       = regexp.MustCompile(`^[0-7]{1,4}$`)
	idRe          = regexp.MustCompile(`^[0-9]{1,10}$`)
	driveRe       = regexp.MustCompile(`^[A-Za-z]:$`)
)

// fillDefaults 为留空的参数补默认值，只改内存，不会失败。保存时由 Validate 调用，加载配置时也调用。
func (m *Mount) fillDefaults() {
	if m.Type == "" {
		m.Type = TypeWebDAV
	}
	if m.MountMode == "" {
		m.MountMode = ModeAuto
	}
	if m.Preset == "" {
		m.Preset = PresetStandard
	}
}

// Validate 校验并规范化挂载点配置。
func (m *Mount) Validate() error {
	m.fillDefaults()
	if err := crud.NormalizeGroup(&m.Group); err != nil {
		return err
	}
	m.Name = strings.TrimSpace(m.Name)
	if m.Name == "" {
		return errors.New("名称不能为空")
	}
	if m.Type != TypeWebDAV {
		return fmt.Errorf("不支持的远端类型 %q", m.Type)
	}
	if err := m.validateRemote(); err != nil {
		return err
	}
	if err := m.validateMountPoint(); err != nil {
		return err
	}
	switch m.MountMode {
	case ModeAuto, ModeFuse:
	case ModeNFS:
		if runtime.GOOS == "windows" {
			return errors.New("Windows 不支持 NFS 挂载方式，请使用 FUSE（需要安装 WinFsp）")
		}
	default:
		return fmt.Errorf("不支持的挂载方式 %q", m.MountMode)
	}
	if _, ok := presets[m.Preset]; !ok {
		return fmt.Errorf("不支持的预设 %q", m.Preset)
	}
	if err := m.Options.validate(); err != nil {
		return err
	}
	if _, err := splitArgs(m.ExtraArgs); err != nil {
		return err
	}
	return checkExtraArgs(m.ExtraArgs)
}

func (m *Mount) validateRemote() error {
	raw := strings.TrimSpace(m.URL)
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return errors.New("WebDAV 地址需以 http:// 或 https:// 开头")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("WebDAV 地址不能包含账号、查询参数或锚点，账号密码请分别填写")
	}
	m.URL = u.String()
	m.Username = strings.TrimSpace(m.Username)
	if strings.ContainsAny(m.Username, "\x00\r\n") || strings.ContainsAny(m.Password, "\x00\r\n") {
		return errors.New("账号或密码包含不允许的控制字符")
	}
	if len(m.Username) > 256 || len(m.Password) > 512 {
		return errors.New("账号或密码过长")
	}
	// 脱敏占位符只在更新时由 Merge 还原；新建时原样提交不能当作密码
	if m.Password == crud.SecretMask {
		return errors.New("请重新填写密码")
	}
	m.Vendor = strings.ToLower(strings.TrimSpace(m.Vendor))
	if !webdavVendors[m.Vendor] {
		return fmt.Errorf("不支持的 WebDAV 厂商 %q", m.Vendor)
	}
	if m.Vendor == "other" {
		m.Vendor = ""
	}
	p := strings.Trim(strings.ReplaceAll(strings.TrimSpace(m.RootPath), "\\", "/"), "/")
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return errors.New("远端子目录不能包含 ..")
		}
	}
	if strings.ContainsAny(p, "\x00\r\n") {
		return errors.New("远端子目录包含不允许的控制字符")
	}
	m.RootPath = p
	return nil
}

// validateMountPoint 校验挂载点；Windows 上也允许盘符。
func (m *Mount) validateMountPoint() error {
	mp := strings.TrimSpace(m.MountPoint)
	if mp == "" {
		return errors.New("挂载点不能为空")
	}
	if strings.ContainsAny(mp, "\x00\r\n") {
		return errors.New("挂载点包含不允许的控制字符")
	}
	if runtime.GOOS == "windows" {
		if mp == "*" {
			m.MountPoint = mp
			return nil
		}
		if driveRe.MatchString(mp) {
			m.MountPoint = strings.ToUpper(mp)
			return nil
		}
	}
	if !filepath.IsAbs(mp) {
		if runtime.GOOS == "windows" {
			return errors.New("挂载点应为盘符（如 X:）或绝对路径")
		}
		return errors.New("挂载点必须是绝对路径")
	}
	mp = filepath.Clean(mp)
	if mp == filepath.VolumeName(mp)+string(filepath.Separator) {
		return errors.New("不能挂载到根目录")
	}
	// 挂载点盖住配置目录会让 Gately 读不到自己的配置，位于其中则会把网盘内容写进配置目录
	if err := checkWholeDirTimeout(mp); err != nil {
		return err
	}
	// rclone 以 Gately 的身份（常为 root）挂载，挂到系统目录会遮住系统文件，或让网盘里的文件被当成计划任务、
	// SSH 公钥、开机启动项执行
	if dir := systemDir(mp); dir != "" {
		return fmt.Errorf("挂载点不能位于系统目录 %s", dir)
	}
	m.MountPoint = mp
	return nil
}

func (o *Options) validate() error {
	o.VFSCacheMode = strings.ToLower(strings.TrimSpace(o.VFSCacheMode))
	if o.VFSCacheMode != "" && !cacheModes[o.VFSCacheMode] {
		return fmt.Errorf("缓存模式 %q 无效，可选 off、minimal、writes、full", o.VFSCacheMode)
	}
	fields := []struct {
		name string
		v    *string
	}{
		{"缓存上限", &o.VFSCacheMaxSize}, {"缓存保留时间", &o.VFSCacheMaxAge}, {"目录缓存时间", &o.DirCacheTime},
		{"预读大小", &o.ReadAhead}, {"缓冲大小", &o.BufferSize}, {"读取块大小", &o.ReadChunkSize}, {"属性缓存时间", &o.AttrTimeout},
	}
	for _, f := range fields {
		*f.v = strings.TrimSpace(*f.v)
		if *f.v != "" && !optionValueRe.MatchString(*f.v) {
			return fmt.Errorf("%s %q 无效，应类似 10G、30m、1h", f.name, *f.v)
		}
	}
	o.UID, o.GID, o.Umask = strings.TrimSpace(o.UID), strings.TrimSpace(o.GID), strings.TrimSpace(o.Umask)
	if o.UID != "" && !idRe.MatchString(o.UID) {
		return fmt.Errorf("用户 ID %q 无效", o.UID)
	}
	if o.GID != "" && !idRe.MatchString(o.GID) {
		return fmt.Errorf("组 ID %q 无效", o.GID)
	}
	if o.Umask != "" && !umaskRe.MatchString(o.Umask) {
		return fmt.Errorf("权限掩码 %q 无效，应为八进制数，如 022", o.Umask)
	}
	o.VolName = strings.TrimSpace(o.VolName)
	if len(o.VolName) > 64 || strings.ContainsAny(o.VolName, "\x00\r\n") {
		return errors.New("卷名无效")
	}
	return nil
}

// merged 返回预设与自定义参数合并后的结果：自定义的非空项覆盖预设，开关项任一为真即为真。
func (m *Mount) merged() Options {
	base := presets[m.Preset]
	o := m.Options
	pick := func(custom, preset string) string {
		if custom != "" {
			return custom
		}
		return preset
	}
	o.VFSCacheMode = pick(o.VFSCacheMode, base.VFSCacheMode)
	o.VFSCacheMaxSize = pick(o.VFSCacheMaxSize, base.VFSCacheMaxSize)
	o.VFSCacheMaxAge = pick(o.VFSCacheMaxAge, base.VFSCacheMaxAge)
	o.DirCacheTime = pick(o.DirCacheTime, base.DirCacheTime)
	o.ReadAhead = pick(o.ReadAhead, base.ReadAhead)
	o.BufferSize = pick(o.BufferSize, base.BufferSize)
	o.ReadChunkSize = pick(o.ReadChunkSize, base.ReadChunkSize)
	o.AttrTimeout = pick(o.AttrTimeout, base.AttrTimeout)
	return o
}

// denyArgs 是不允许出现在额外参数中的选项：它们会改变 Gately 对进程的托管方式、开放无需认证的网络服务
// （--rc、--addr、--metrics-addr）、执行任意命令、读写任意文件（日志、性能分析、临时与缓存目录、证书与过滤规则文件），
// 或把认证信息写进日志（--dump）。
var denyArgs = []string{
	"--config", "--daemon", "--daemon-wait", "--daemon-timeout", "--log-file", "--log-systemd", "--syslog", "--use-json-log",
	"--password-command", "--bearer-token-command", "--bearer-token", "--webdav-pass", "--webdav-user", "--webdav-url",
	"--webdav-bearer-token", "--webdav-bearer-token-command", "--webdav-unix-socket", "--cache-dir", "--no-check-certificate",
	"--use-server-modtime", "--human-readable",
	"--addr", "--sudo", "--cpuprofile", "--memprofile", "--temp-dir", "--nfs-cache-dir",
	"--ca-cert", "--client-cert", "--client-key", "--client-pass",
	"--exclude-from", "--include-from", "--filter-from", "--files-from", "--files-from-raw",
	"--htpasswd", "--user-from-header", "--auth-proxy", "--allow-origin",
}

// denyArgPrefixes 是整组拒绝的选项前缀：远程控制接口、指标服务、调试转储与配置加密。
var denyArgPrefixes = []string{"--rc", "--metrics-", "--dump", "--config-", "--password-"}

// checkExtraArgs 拒绝会破坏托管或存在安全风险的额外参数。选项名比较时统一为小写、去掉 =值。
func checkExtraArgs(s string) error {
	args, err := splitArgs(s)
	if err != nil {
		return err
	}
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name := strings.ToLower(strings.SplitN(a, "=", 2)[0])
		bad := slices.Contains(denyArgs, name)
		for _, p := range denyArgPrefixes {
			if strings.HasPrefix(name, p) {
				bad = true
			}
		}
		if bad {
			return fmt.Errorf("额外参数不能使用 %s，它由 Gately 管理或存在安全风险", name)
		}
	}
	return nil
}

// splitArgs 按 shell 习惯把一行参数拆成列表：空白分隔，支持单引号、双引号与反斜杠转义。
func splitArgs(s string) ([]string, error) {
	var out []string
	var cur strings.Builder
	has := false
	var quote rune
	escaped := false
	for _, r := range s {
		switch {
		case escaped:
			cur.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			// Windows 路径中的反斜杠在引号之外按转义处理，路径请用正斜杠或加引号
			escaped = true
			has = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
			has = true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			if has || cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteRune(r)
		}
	}
	if quote != 0 {
		return nil, errors.New("额外参数中的引号没有闭合")
	}
	if escaped {
		return nil, errors.New("额外参数不能以反斜杠结尾")
	}
	if has || cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out, nil
}

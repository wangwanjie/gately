package explain

// 存储挂载与 rclone 挂载点的引用分析：
//   - 按 key 直接引用：定时备份的目标、证书的「存储」部署（只针对存储挂载）；
//   - 按目录推断：WebDAV / FTP / SMB 本地用户与共享用户的目录、File Browser 共享目录、Web 服务静态站点根目录、
//     证书的本机部署目录，以及（针对 rclone）本地类型的存储挂载目录。
// 目录只做字符串比较：先规范化（Clean、统一分隔符、Windows 盘符不区分大小写），按目录边界判断包含关系，
// 不读文件系统、不跟随符号链接；相对路径无法确定位置，不做推断。

import (
	"path"
	"strings"
)

const (
	// KindStorage 为存储挂载（storage.json mounts）
	KindStorage = "storage"
	// KindRclone 为 rclone 挂载点（rclone.json mounts）
	KindRclone = "rclone"
)

// 路径与按 key 引用的影响（Ref.Effect）。
const (
	// EffectBackupTargetLost 定时备份目标写不进这个挂载点
	EffectBackupTargetLost = "backupTargetLost"
	// EffectDeployLost 证书的存储部署写不进这个挂载点
	EffectDeployLost = "deployLost"
	// EffectDirShared 与本地存储挂载使用同一目录：删除或停用挂载记录不会删除目录，引用方照常使用
	EffectDirShared = "dirShared"
	// EffectMountGone rclone 挂载点卸载后，该目录下的远端文件不可访问
	EffectMountGone = "mountGone"
)

// pathKey 把路径规范成可比较的形式；无法确定位置（空、相对路径、Windows 自动盘符 *）时返回空串。
// Unix 路径用 path.Clean；Windows 路径（盘符或反斜杠）先把 \ 换成 /，盘符与整体按不区分大小写比较。
func pathKey(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	win := strings.Contains(p, `\`) || (len(p) >= 2 && p[1] == ':' && isLetter(p[0]))
	if win {
		p = strings.ReplaceAll(p, `\`, "/")
		if len(p) < 2 || p[1] != ':' || !isLetter(p[0]) {
			// UNC 路径（//server/share）同样按绝对路径处理，其余反斜杠路径视为相对路径
			if !strings.HasPrefix(p, "//") {
				return ""
			}
			return "unc:" + strings.ToLower(path.Clean(p[1:]))
		}
		rest := path.Clean("/" + p[2:])
		return strings.ToLower(p[:1]) + ":" + strings.ToLower(rest)
	}
	if !strings.HasPrefix(p, "/") {
		return ""
	}
	return path.Clean(p)
}

func isLetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// within 判断规范化后的路径 child 是否等于 parent 或位于其下（按目录边界，/mnt/a 不包含 /mnt/ab）。
func within(child, parent string) bool {
	if child == "" || parent == "" {
		return false
	}
	if child == parent {
		return true
	}
	// 根目录（/ 或 c:/）本身以 / 结尾
	if strings.HasSuffix(parent, "/") {
		return strings.HasPrefix(child, parent)
	}
	return strings.HasPrefix(child, parent+"/")
}

// overlaps 判断两个目录有重叠：一个位于另一个之下（含相同）。引用方目录在挂载点之下时只能访问挂载中的文件，
// 引用方目录包含挂载点时挂载点是它的一个子目录，两种情况都受挂载变化影响。
func overlaps(a, b string) bool {
	return within(a, b) || within(b, a)
}

// 以下为分析所需的最小配置结构，字段名与各模块配置文件一致（不读取密码等密钥字段）。

type dirMount struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type fileUser struct {
	Name     string     `json:"name"`
	Root     string     `json:"root"`
	Mounts   []dirMount `json:"mounts"`
	Disabled bool       `json:"disabled"`
}

type storageMount struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Enable bool   `json:"enable"`
	Type   string `json:"type"`
	Path   string `json:"path"`
}

type rcloneMount struct {
	Key        string `json:"key"`
	Name       string `json:"name"`
	Enable     bool   `json:"enable"`
	MountPoint string `json:"mountPoint"`
}

// pathScan 在各模块配置中查找与目录 dir 重叠的路径型字段，effect 为这些引用的影响；skipStorage 为 true 时不扫描存储挂载
func pathScan(cfgs map[string][]byte, dir string, effect string, skipStorage bool, out *Impact) {
	add := func(r Ref, p string) {
		r.Inferred, r.Detail, r.Effect = true, strings.TrimSpace(p), effect
		out.Refs = append(out.Refs, r)
	}
	// userDirs 返回用户的全部目录：单目录用 root，多目录用 mounts
	userDirs := func(u fileUser) []string {
		if len(u.Mounts) == 0 {
			return []string{u.Root}
		}
		var ds []string
		for _, m := range u.Mounts {
			ds = append(ds, m.Path)
		}
		return ds
	}
	scanUsers := func(mod string, users []fileUser, svcOn bool, typ string) {
		for _, u := range users {
			field := "root"
			if len(u.Mounts) > 0 {
				field = "mounts"
			}
			for _, d := range userDirs(u) {
				if overlaps(pathKey(d), dir) {
					add(Ref{Module: mod, Type: typ, Key: u.Name, Name: u.Name, Field: field, Enabled: svcOn && !u.Disabled}, d)
					break
				}
			}
		}
	}
	for _, mod := range []string{"webdav", "ftp", "smb"} {
		cfg := decode[struct {
			Enable bool       `json:"enable"`
			Users  []fileUser `json:"users"`
		}](cfgs, mod)
		scanUsers(mod, cfg.Users, cfg.Enable, "user")
	}
	shared := decode[struct {
		Users []fileUser `json:"users"`
	}](cfgs, "fileusers")
	scanUsers("fileusers", shared.Users, true, "sharedUser")

	fb := decode[struct {
		Instances []struct {
			Key     string     `json:"key"`
			Name    string     `json:"name"`
			Enable  bool       `json:"enable"`
			Sources []dirMount `json:"sources"`
		} `json:"instances"`
	}](cfgs, "filebrowser")
	for _, in := range fb.Instances {
		for _, s := range in.Sources {
			if overlaps(pathKey(s.Path), dir) {
				add(Ref{Module: "filebrowser", Type: "instance", Key: in.Key, Name: in.Name, Field: "sources", Enabled: in.Enable}, s.Path)
				break
			}
		}
	}

	ws := decode[struct {
		Listeners []struct {
			Key    string `json:"key"`
			Name   string `json:"name"`
			Enable bool   `json:"enable"`
			Sites  []struct {
				wsSite
				Type      string `json:"type"`
				Root      string `json:"root"`
				Locations []struct {
					Action string `json:"action"`
					Deny   string `json:"deny"`
					Root   string `json:"root"`
				} `json:"locations"`
			} `json:"sites"`
		} `json:"listeners"`
	}](cfgs, "webservice")
	for _, l := range ws.Listeners {
		for _, s := range l.Sites {
			if s.Type == "static" && overlaps(pathKey(s.Root), dir) {
				add(Ref{Module: "webservice", Type: "site", Key: s.Key, Name: siteName(s.wsSite), Parent: l.Key, ParentName: l.Name, Field: "root", Enabled: l.Enable && s.Enable}, s.Root)
				continue
			}
			// 分路径规则也可以提供静态文件（#237），同一站点只列一次
			for _, loc := range s.Locations {
				if s.Type != "close" && loc.Deny == "" && loc.Action == "static" && overlaps(pathKey(loc.Root), dir) {
					add(Ref{Module: "webservice", Type: "site", Key: s.Key, Name: siteName(s.wsSite), Parent: l.Key, ParentName: l.Name, Field: "root", Enabled: l.Enable && s.Enable}, loc.Root)
					break
				}
			}
		}
	}

	for _, c := range sslCerts(cfgs) {
		for _, d := range c.Deploys {
			if d.Type == "local" && overlaps(pathKey(d.Dir), dir) {
				add(Ref{Module: "ssl", Type: "certDeploy", Key: c.Key, Name: c.label(), Field: "deploys", Enabled: c.Enable && d.Enable}, d.Dir)
				break
			}
		}
	}

	if !skipStorage {
		st := decode[struct {
			Mounts []storageMount `json:"mounts"`
		}](cfgs, "storage")
		for _, m := range st.Mounts {
			if m.Type == "local" && overlaps(pathKey(m.Path), dir) {
				add(Ref{Module: "storage", Type: "mount", Key: m.Key, Name: m.Name, Field: "path", Enabled: m.Enable}, m.Path)
			}
		}
	}
}

type sslCert struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Remark  string `json:"remark"`
	Enable  bool   `json:"enable"`
	Deploys []struct {
		Enable     bool   `json:"enable"`
		Type       string `json:"type"`
		Connection string `json:"connection"`
		Dir        string `json:"dir"`
	} `json:"deploys"`
}

// label 返回证书的显示名：显示名称优先，没有填写时用文件名。
func (c sslCert) label() string {
	if c.Name != "" {
		return c.Name
	}
	return c.Remark
}

func sslCerts(cfgs map[string][]byte) []sslCert {
	return decode[struct {
		Certs []sslCert `json:"certs"`
	}](cfgs, "ssl").Certs
}

// analyzeStorage 计算删除或停用存储挂载的影响：定时备份目标与证书存储部署按 key 引用它（写入会失败）；
// 本地类型的挂载再按目录列出使用同一目录的对象（目录本身不受影响，仅作提示）。
func analyzeStorage(cfgs map[string][]byte, out *Impact) {
	st := decode[struct {
		Mounts []storageMount `json:"mounts"`
	}](cfgs, "storage")
	var target storageMount
	for _, m := range st.Mounts {
		if m.Key == out.Key {
			out.Found, out.Name, out.Enabled, target = true, m.Name, m.Enable, m
		}
	}
	if !out.Found {
		return
	}
	bk := decode[struct {
		Targets []struct {
			Key    string `json:"key"`
			Name   string `json:"name"`
			Enable bool   `json:"enable"`
			Kind   string `json:"kind"`
			Mount  string `json:"mount"`
		} `json:"targets"`
	}](cfgs, "backup")
	for _, t := range bk.Targets {
		// 旧配置没有 kind 字段，即写入挂载点
		if (t.Kind == "" || t.Kind == "mount") && t.Mount == out.Key {
			out.Refs = append(out.Refs, Ref{Module: "backup", Type: "backupTarget", Key: t.Key, Name: t.Name, Field: "mount", Enabled: t.Enable, Effect: EffectBackupTargetLost})
		}
	}
	for _, c := range sslCerts(cfgs) {
		for _, d := range c.Deploys {
			if d.Type == "storage" && d.Connection == out.Key {
				out.Refs = append(out.Refs, Ref{Module: "ssl", Type: "certDeploy", Key: c.Key, Name: c.label(), Field: "deploys", Enabled: c.Enable && d.Enable, Effect: EffectDeployLost})
				break
			}
		}
	}
	if target.Type == "local" {
		pathScan(cfgs, pathKey(target.Path), EffectDirShared, true, out)
	}
}

// analyzeRclone 计算删除或停用 rclone 挂载点的影响：挂载点卸载后，目录与挂载点重叠的对象访问不到远端文件。
func analyzeRclone(cfgs map[string][]byte, out *Impact) {
	rc := decode[struct {
		Mounts []rcloneMount `json:"mounts"`
	}](cfgs, "rclone")
	var target rcloneMount
	for _, m := range rc.Mounts {
		if m.Key == out.Key {
			out.Found, out.Name, out.Enabled, target = true, m.Name, m.Enable, m
		}
	}
	if !out.Found {
		return
	}
	pathScan(cfgs, pathKey(target.MountPoint), EffectMountGone, false, out)
}

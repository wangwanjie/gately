package apitoken

import (
	"net/http"
	"strings"
)

// 权限格式为 "<模块>:<read|write>"，写权限包含读权限。
// 模块位置可用 "*" 表示全部模块；单独的 "*" 等价于 "*:write"。
const (
	LevelRead  = "read"
	LevelWrite = "write"
	// Any 表示接口只要求令牌有效，不要求具体权限
	Any = ""
)

// 非模块的内置权限域
const (
	DomainStatus = "status"
	DomainLogs   = "logs"
	DomainImport = "import"
	// DomainMetrics 对应全局 Prometheus 指标接口 /api/metrics
	DomainMetrics = "metrics"
	// DomainFileUsers 对应 WebDAV、FTP、SMB 共用的文件服务共享用户接口 /api/fileusers
	DomainFileUsers = "fileusers"
	// DomainDNSCreds 对应 DDNS 与证书共用的 DNS 服务商凭据接口 /api/dnscreds
	DomainDNSCreds = "dnscreds"
)

// Denied 表示接口永远禁止令牌访问，只能使用登录会话。
const Denied = "!denied"

// forbiddenPrefixes 是禁止令牌访问的路径前缀：账号、两步验证、令牌管理、系统级高危操作。
var forbiddenPrefixes = []string{
	"/api/account",
	"/api/audit",
	"/api/history",
	"/api/tokens",
	"/api/system/settings",
	"/api/system/token",
	"/api/system/backup",
	"/api/system/diagnostics",
	"/api/system/restore",
	"/api/system/restart",
	// 忽略安全加固提醒只在管理界面中进行
	"/api/system/security/ack",
	// 确认或回滚配置变更只在管理界面中进行
	"/api/system/confirm",
	// 批量修改只在管理界面中进行
	"/api/system/changeset",
	// 访问路径含访客与本机转发的地址，只在管理界面中使用
	"/api/system/access-path",
	// 在线升级会替换可执行文件
	"/api/system/upgrade",
	"/api/system/selfcheck",
	"/api/system/onboarding",
	// 后端连通性测试能探测内网地址与端口，只允许管理员登录会话使用
	"/api/system/probe",
	// Web 终端的安全设置（两步验证、协议确认）等同于账号安全，只允许会话修改
	"/api/webterminal/security",
	// 本地备份文件含全部密钥，只允许会话下载
	"/api/backup/local",
	"/api/login",
	"/api/logout",
}

// sessionOnly 是模块前缀下个别禁止令牌访问的接口（"方法 路径"），其余接口仍按模块权限判定：
//   - 托管程序的路径：进程按这个路径启动，能改它就能让 Gately 运行服务器上的任意程序；
//   - 备份加密口令的明文：有了口令就能解开含全部密钥的配置备份；
//   - Webhook 测试接口：会请求任意地址并回显响应正文。
var sessionOnly = map[string]bool{
	"PUT /api/easytier/settings":  true,
	"PUT /api/tailscale/settings": true,
	"PUT /api/netbird/settings":   true,
	"GET /api/backup/secrets":     true,
	// 立即查询公网地址会访问外部查询服务，与自检一样只在管理界面中触发；读取上次结果按状态读权限
	"POST /api/system/public-ip": true,
	// 清空网卡流量统计只在管理界面中进行；读取按状态读权限
	"DELETE /api/system/nettraffic": true,
	// 服务器名称属于全局设置，决定备份文件的标识（共用目录里按标识清理旧备份），与其他全局设置一样只允许会话修改
	"PUT /api/system/server-name": true,
	// Webhook 测试接口按（可以尚未保存的）配置请求任意地址，并把响应正文（最多 64KB）原样返回，
	// 令牌能借此读取内网服务的内容；与 /api/system/probe 一样只在管理界面中使用
	"POST /api/ddns/test-webhook":            true,
	"POST /api/notify/channels/test-webhook": true,
	"POST /api/stun/test-hook":               true,
	"POST /api/cron/test":                    true,
	// 新建监控等于指定一个会被定期连接的地址，令牌能借此探测内网；修改目标由模块按字段判断
	"POST /api/uptime/monitors": true,
}

// sensitiveGetSuffix 列出会返回敏感内容或建立交互通道的 GET 路径片段，这些接口按写权限处理。
var sensitiveGetSegments = map[string]bool{
	"ws":              true, // WebSocket 终端
	"exec":            true, // 容器内执行命令
	"download":        true, // 证书私钥等文件下载
	"export":          true, // 镜像、数据卷导出
	"read":            true, // 容器内文件读取
	"config":          true, // compose 配置可能含密钥
	"preview-archive": true, // 读取压缩包内文件
	"secrets":         true, // 查看被脱敏的密码、令牌明文
	"files":           true, // 容器、存储挂载的目录浏览（files/list 等）
	"sftp":            true, // Web 终端 SFTP 对本机和远程主机的目录浏览（sftp/{key}/list 等）
}

// sharedFileUserScope 是通过旧接口 /api/<服务>/shared-users 修改文件服务共享用户所需的权限：
// WebDAV、FTP、SMB 共用同一份共享用户，修改会改变三个服务的登录账号，因此三个服务的写权限缺一不可。
// 新接口 /api/fileusers 使用单独的 fileusers 权限。
const sharedFileUserScope = "webdav:write,ftp:write,smb:write"

// Required 返回访问 method+path 所需的权限（如 "ddns:read"），需要多个权限时以逗号分隔、须全部具备。
// 返回 Any 表示任何有效令牌均可访问，返回 Denied 表示令牌不可访问。
func Required(method, path string) string {
	if !strings.HasPrefix(path, "/api/") {
		return Denied
	}
	for _, p := range forbiddenPrefixes {
		if path == p || strings.HasPrefix(path, p+"/") {
			return Denied
		}
	}
	// 发送测试通知会请求渠道中填写的任意地址并返回对方的响应，与 Webhook 测试接口相同
	if method == http.MethodPost && strings.HasPrefix(path, "/api/notify/channels/") && strings.HasSuffix(path, "/test") {
		return Denied
	}
	// 复制监控时可以改成别的目标，与新建监控相同
	if method == http.MethodPost && strings.HasPrefix(path, "/api/uptime/monitors/") && strings.HasSuffix(path, "/copy") {
		return Denied
	}
	if sessionOnly[method+" "+path] {
		return Denied
	}
	level := LevelWrite
	if method == http.MethodGet || method == http.MethodHead {
		level = LevelRead
	}
	switch path {
	case "/api/session", "/api/openapi.json", "/api/geoip/lookup":
		return Any
	case "/api/status", "/api/system/info", "/api/system/update", "/api/system/update/state", "/api/system/public-ip", "/api/system/nettraffic":
		return DomainStatus + ":" + LevelRead
	case "/api/logs", "/api/logs/sources", "/api/logs/export", "/api/logs/context", "/api/logs/multi", "/api/logs/stats", "/api/logs/multi/export", "/api/logs/storage":
		return DomainLogs + ":" + LevelRead
	case "/api/logs/debug":
		// 系统日志的临时调试：查看只需读权限，开启与结束会改变日志级别，需要写权限
		return DomainLogs + ":" + level
	case "/api/logs/redact":
		// 脱敏复制只处理请求里带来的文本、不读写任何数据，与查看日志同样只需读权限（只读账号也能用）
		if method == http.MethodPost {
			return DomainLogs + ":" + LevelRead
		}
	case "/api/import/lucky":
		return DomainImport + ":" + LevelWrite
	}
	if need, ok := explainScope(method, path); ok {
		return need
	}
	rest := strings.TrimPrefix(path, "/api/")
	mod, tail, _ := strings.Cut(rest, "/")
	if mod == "" {
		return Denied
	}
	if level == LevelWrite && tail == "shared-users" && (mod == "webdav" || mod == "ftp" || mod == "smb") {
		return sharedFileUserScope
	}
	// 绑定其他实例会保存对方的凭据并向填写的地址发起请求，与连通性测试一样只在管理界面中进行
	if mod == "instances" && strings.HasSuffix(tail, "/binding") {
		return Denied
	}
	if mod == "wol" {
		if need := wolTerminalScope(method, tail); need != "" {
			return need
		}
	}
	// 模块日志属于只读信息，清空日志属于写操作。导出日志与查看日志是同样的数据，
	// 虽然路径含 export 片段（其他模块的 export 是镜像、数据卷导出），仍只需读权限
	if level == LevelRead && (tail == "logs/export" || tail == "logs/sources" || tail == "logs/context" || tail == "logs/stats") {
		return mod + ":" + LevelRead
	}
	if level == LevelRead {
		for _, seg := range strings.Split(tail, "/") {
			if sensitiveGetSegments[seg] {
				level = LevelWrite
				break
			}
		}
	}
	return mod + ":" + level
}

// explainScope 返回配置可解释性接口所需的权限：结果包含多个模块的对象，需要所涉各模块的读权限。
// 引用与变更影响 /api/system/refs/{类型}/{key} 按对象类型区分；证书变更影响 /api/webservice/cert-impact 列出站点与证书。
// 不是这两类接口时 ok 为 false。
func explainScope(method, path string) (need string, ok bool) {
	if rest, found := strings.CutPrefix(path, "/api/system/refs/"); found {
		if method != http.MethodGet {
			return Denied, true
		}
		kind, _, _ := strings.Cut(rest, "/")
		switch kind {
		case "waf":
			return "waf:read,webservice:read", true
		case "listener":
			return "webservice:read,protoroute:read,portforward:read", true
		case "channel", "notifyRule":
			return "notify:read", true
		case "site":
			return "webservice:read,perf:read", true
		case "storage":
			return "storage:read,backup:read,ssl:read,webdav:read,ftp:read,smb:read,fileusers:read,filebrowser:read,webservice:read", true
		case "rclone":
			return "rclone:read,webdav:read,ftp:read,smb:read,fileusers:read,filebrowser:read,webservice:read,ssl:read,storage:read", true
		}
		return Denied, true
	}
	if path == "/api/webservice/cert-impact" && method == http.MethodGet {
		return "webservice:read,ssl:read", true
	}
	return "", false
}

// wolTerminalScope 返回网络唤醒中涉及 Web 终端 SSH 连接的接口所需的权限，其他接口返回空串。
// 远程关机会在设备选择的 Web 终端连接上执行设备里填写的命令：能新增、修改、复制设备（即能设置连接与命令）
// 或触发关机，就等于能经这些 SSH 连接执行任意命令，因此还要求 Web 终端的写权限；列出可选的 SSH 连接
// 会暴露连接的用户名、主机与端口，要求 Web 终端的读权限。唤醒、启停、删除、排序等不涉及 SSH，不受影响。
func wolTerminalScope(method, tail string) string {
	parts := strings.Split(tail, "/")
	switch {
	case method == http.MethodGet && tail == "ssh-targets":
		return "wol:read,webterminal:read"
	case method == http.MethodPost && tail == "devices",
		method == http.MethodPut && len(parts) == 2 && parts[0] == "devices",
		method == http.MethodPost && len(parts) == 3 && parts[0] == "devices" && (parts[2] == "copy" || parts[2] == "shutdown"):
		return "wol:write,webterminal:write"
	}
	return ""
}

// Match 判断令牌权限列表 scopes 是否满足所需权限 need。
func Match(scopes []string, need string) bool {
	if need == Any {
		return true
	}
	if need == Denied {
		return false
	}
	if strings.Contains(need, ",") {
		for _, one := range strings.Split(need, ",") {
			if !Match(scopes, one) {
				return false
			}
		}
		return true
	}
	mod, level, _ := strings.Cut(need, ":")
	for _, s := range scopes {
		if s == "*" {
			return true
		}
		sm, sl, ok := strings.Cut(s, ":")
		if !ok || (sm != "*" && sm != mod) {
			continue
		}
		if sl == LevelWrite || sl == level {
			return true
		}
	}
	return false
}

// ValidScope 判断单个权限字符串的格式与模块是否有效，modules 为全部可用权限域。
func ValidScope(s string, domains map[string]bool) bool {
	if s == "*" {
		return true
	}
	mod, level, ok := strings.Cut(s, ":")
	if !ok || (level != LevelRead && level != LevelWrite) {
		return false
	}
	return mod == "*" || domains[mod]
}

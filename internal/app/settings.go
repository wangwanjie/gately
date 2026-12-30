package app

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/banlist"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/i18n"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/nettraffic"
	"github.com/wangwanjie/gately/internal/outbound"
	"github.com/wangwanjie/gately/internal/resolver"
	"github.com/wangwanjie/gately/internal/servername"
	"github.com/wangwanjie/gately/internal/syslogfwd"
	"github.com/wangwanjie/gately/internal/sysstat"
	"github.com/wangwanjie/gately/internal/thirdauth"
)

// Settings 是全局设置（settings.json）。
type Settings struct {
	// Listen 为管理界面 HTTP 监听地址，例如 :16680
	Listen string `json:"listen"`
	// HTTPSListen 非空时额外以 HTTPS 提供管理界面，证书由证书模块按域名提供
	HTTPSListen string `json:"httpsListen"`
	// ForceHTTPS 把 HTTP 访问重定向到 HTTPS（仅当证书模块有该域名的证书时）
	ForceHTTPS bool `json:"forceHTTPS"`
	// SafePath 为安全入口：设置后需先访问该路径才能打开登录页，其他路径返回 404
	SafePath string `json:"safePath"`
	// LANOnly 只允许内网地址（含 Tailscale 等 CGNAT 地址）访问管理界面
	LANOnly bool `json:"lanOnly"`
	// DenyMode 为未授权访问（来源地址被封禁、仅内网访问拦截、未通过安全入口）时的响应方式，取值见 deny.go；
	// 为空时保持默认：安全入口返回 404 提示页，封禁与仅内网返回 403
	DenyMode string `json:"denyMode"`
	// DenyStatus / DenyPage 为 DenyMode 为 custom 时返回的状态码与 HTML 内容
	DenyStatus int    `json:"denyStatus"`
	DenyPage   string `json:"denyPage"`
	// GatewaySSO 为 true 时，经飞牛 fnOS 统一网关访问的飞牛管理员自动以 Gately 管理员身份登录（跳过两步验证）
	GatewaySSO bool `json:"gatewaySSO"`
	// DisableProxyHeaders 为 true 时不再信任本机反向代理传来的 X-Real-IP / X-Forwarded-For，一律以 TCP 对端为客户端地址。
	// 默认信任：管理界面放在 nginx、haproxy 或 Gately Web 服务之后时，仅内网访问、登录限流与审计日志才能看到真实来源。
	DisableProxyHeaders bool `json:"disableProxyHeaders"`
	// TrustedProxies 为本机之外额外信任的代理地址（IP 或 CIDR），例如 Docker 网桥网关 172.17.0.1
	TrustedProxies []string `json:"trustedProxies"`
	// AssumeProxyHTTPS 为 true 时，可信代理（本机与额外可信代理）转来的请求一律视为 HTTPS：登录 Cookie 加 Secure，
	// 设置页不再提示“明文 HTTP 访问”。用于 frp 等会把 X-Forwarded-Proto 改写成 http 的转发链路，
	// 仅在外层确实是 HTTPS 时开启。需要同时信任本机代理（DisableProxyHeaders 为 false）。
	AssumeProxyHTTPS bool `json:"assumeProxyHttps"`
	// MaxLoginFailures / LockMinutes 为登录限流参数
	MaxLoginFailures int `json:"maxLoginFailures"`
	LockMinutes      int `json:"lockMinutes"`
	// LoginGlobalLimit 为陌生来源（从未成功登录过的地址）10 分钟内允许累计的登录失败总数：用完后陌生地址的登录暂时受限，
	// 常用地址不受影响，用来抵御靠大量不同地址分散尝试、绕过单 IP 限流的爆破。0 表示默认 20，负数表示关闭
	LoginGlobalLimit int `json:"loginGlobalLimit"`
	// ConfirmTimeout 为管理界面修改端口转发、协议分流、Web 服务与全局设置后确认访问正常的时限（秒），
	// 超时未确认自动回滚（见 confirm.go）。0 表示默认 90，负数表示关闭
	ConfirmTimeout int `json:"confirmTimeout"`
	// LegacyAPIToken 是旧版的单个全局 API 令牌，仅用于启动时迁移为"遗留令牌"，迁移后清空。
	// 现在的令牌由 apitoken 包管理，保存在 tokens.json。
	LegacyAPIToken string `json:"apiToken,omitempty"`
	// Language 为服务端语言（日志、通知等无请求上下文的输出）；为空时按系统环境（GATELY_LANG / LANG）自动选择，
	// 环境变量未指定语言时跟随 UILanguage
	Language string `json:"language"`
	// UILanguage 为最近一次登录管理界面时界面使用的语言，由服务端在登录成功时记录，客户端提交的值被忽略
	UILanguage string `json:"uiLanguage,omitempty"`
	// ServerName 为自定义的服务器名称：概览页展示，通知、邮件、Webhook 等需要区分服务器的地方统一使用；
	// 为空时使用系统主机名
	ServerName string `json:"serverName"`
	// SecurityAck 为管理员确认接受、不再提醒的安全评分待加固项（检查项 ID 排序后以逗号连接）。
	// 评分为“建议加固”且待加固项都在其中时不再显示顶部提醒；出现新的待加固项或进入高风险时照常提醒。
	// 只由 PUT /api/system/security/ack 修改
	SecurityAck string `json:"securityAck,omitempty"`
	// TimeZone 为 IANA 时区名，例如 Asia/Shanghai；为空使用系统时区
	TimeZone string `json:"timeZone"`
	// DNSServers 为自定义 DNS 服务器，影响所有出站域名解析（DDNS、Webhook、ACME 等）；
	// 支持 IP、IP:端口、doh@主机 与 https:// DoH 地址
	DNSServers []string `json:"dnsServers"`
	// UpdateProxy 为检查更新与在线升级访问 GitHub 时使用的代理，支持 http、https 与 socks5；
	// 为空时直连（仍遵循 HTTPS_PROXY 等环境变量）
	UpdateProxy string `json:"updateProxy"`
	// RestrictOutbound 为 true 时，管理员配置的出站 HTTP 请求（Webhook、通知、IP 列表订阅、DDNS 回调与查询地址、
	// 更新与程序下载、第三方登录等）在拨号层拒绝访问回环、私网、链路本地（含 169.254.169.254）与 ULA 等地址，
	// 同时覆盖重定向与 DNS 重绑定。默认关闭以保持内网用法；反向代理上游、WOL、存储挂载等面向内网的功能不受影响
	RestrictOutbound bool `json:"restrictOutbound"`
	// DisableUpdateCheck 为 true 时不再定期检查更新与安全公告，只在点击“检查更新”时访问 GitHub。
	// 默认开启：安全修复版本发布后需要尽快让用户知道
	DisableUpdateCheck bool `json:"disableUpdateCheck"`
	// LogLevel 为运行日志记录的最低级别：debug、info、warn、error，低于它的日志不记录（不进日志页、不写文件、不回显）。
	// 为空时使用环境变量 GATELY_LOG_LEVEL，都没有时为 info
	LogLevel string `json:"logLevel"`
	// LogLines 为每个模块保留的日志条数
	LogLines int `json:"logLines"`
	// DisableLogPersist 为 true 时运行日志只保留在内存，重启后丢失；默认写入配置目录下的 logs/
	DisableLogPersist bool `json:"disableLogPersist"`
	// LogFileMB 为每个日志文件的大小上限（MB），超过后轮转并保留一份历史，0 表示默认 2 MB；
	// Web 服务访问日志另按 AccessLogDays、AccessLogMB 归档
	LogFileMB int `json:"logFileMB"`
	// AccessLogDays 为访问日志（Web 服务）归档的保留天数，0 表示默认 7 天
	AccessLogDays int `json:"accessLogDays"`
	// AccessLogMB 为访问日志当前文件与全部压缩归档的总大小上限（MB），0 表示默认：32 MB，
	// 但不超过日志所在分区容量的 5%，闪存很小的路由器上自动调低
	AccessLogMB int `json:"accessLogMB"`
	// DisableNetTraffic 为 true 时不再记录网卡流量统计，已有记录保留；默认记录
	DisableNetTraffic bool `json:"disableNetTraffic"`
	// NetTrafficDays 为网卡流量统计的保留天数，0 表示默认 90 天
	NetTrafficDays int `json:"netTrafficDays"`
	// LogDir 为运行日志的保存目录（绝对路径），为空时使用配置目录下的 logs/。
	// 修改后新日志写入新目录，原目录中的日志文件保留不动
	LogDir string `json:"logDir"`
	// Syslog 为运行日志转发到 syslog 服务器的设置，与是否落盘无关
	Syslog syslogfwd.Config `json:"syslog"`
	// GCPercent / MaxProcs 为运行时调优参数，0 表示默认
	GCPercent int `json:"gcPercent"`
	MaxProcs  int `json:"maxProcs"`
	// ThirdLogin 为管理界面的第三方登录（GitHub / Google / QQ / OIDC）
	ThirdLogin thirdauth.LoginConfig `json:"thirdLogin"`
	// DisabledModules 为关闭的功能模块 ID：只加载配置，不启动服务、不提供管理接口，界面中隐藏；修改后重启生效。
	// 采用关闭列表，升级后新增的模块默认开启
	DisabledModules []string `json:"disabledModules"`
}

// 默认值
const (
	defaultLogLines = 2000
	maxLogLines     = 20000
	maxLogFileMB    = 100
	// 访问日志保留天数与总大小的取值范围
	maxAccessLogDays = 3650
	minAccessLogMB   = 4
	maxAccessLogMB   = 100 << 10
	// maxLogDirLen 限制日志目录路径长度
	maxLogDirLen = 1024
)

// validateSafePath 校验已规范化的安全入口，空值表示不启用
func validateSafePath(p string) error {
	if p == "" {
		return nil
	}
	if p == "/api" || strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/assets") || strings.ContainsAny(p, " ?#") {
		return errors.New("安全入口不能以 /api、/assets 开头，且不能包含空格、? 或 #")
	}
	if len(p) < 4 {
		return errors.New("安全入口至少 3 个字符")
	}
	return nil
}

// forFile 返回写入配置文件的设置：被命令行覆盖的字段换回配置文件中的值
func (a *App) forFile(s Settings) Settings {
	if a.opts.Listen != "" {
		s.Listen = a.fileListen
	}
	if a.opts.SafePath != "" {
		s.SafePath = a.fileSafePath
	}
	return s
}

func (s *Settings) normalize() {
	if s.Listen == "" {
		s.Listen = DefaultListen
	}
	if s.LogLines <= 0 {
		s.LogLines = defaultLogLines
	}
	s.SafePath = strings.TrimSpace(s.SafePath)
	if s.SafePath != "" && !strings.HasPrefix(s.SafePath, "/") {
		s.SafePath = "/" + s.SafePath
	}
	s.SafePath = strings.TrimRight(s.SafePath, "/")
	s.DenyMode = strings.ToLower(strings.TrimSpace(s.DenyMode))
	// 状态码只在自定义页面下使用；其他方式下的无效值（例如手工改坏的配置文件）恢复为 200，不影响保存其他设置
	if s.DenyStatus == 0 || (s.DenyMode != denyModeCustom && !slices.Contains(denyStatuses, s.DenyStatus)) {
		s.DenyStatus = http.StatusOK
	}
	var proxies []string
	for _, p := range s.TrustedProxies {
		if p = strings.TrimSpace(p); p != "" {
			proxies = append(proxies, p)
		}
	}
	s.TrustedProxies = proxies
	var dns []string
	for _, d := range s.DNSServers {
		if d = strings.TrimSpace(d); d != "" {
			dns = append(dns, d)
		}
	}
	s.DNSServers = dns
	s.UpdateProxy = strings.TrimSpace(s.UpdateProxy)
	s.LogLevel = strings.ToLower(strings.TrimSpace(s.LogLevel))
	if s.LogDir = strings.TrimSpace(s.LogDir); s.LogDir != "" && filepath.IsAbs(s.LogDir) {
		s.LogDir = filepath.Clean(s.LogDir)
	}
	s.Syslog.Normalize()
	s.ThirdLogin.Normalize()
	s.Language = i18n.Normalize(s.Language)
	s.UILanguage = i18n.Normalize(s.UILanguage)
	// 名称不合法时留给 Validate 报错，这里只去空白
	s.ServerName = strings.TrimSpace(s.ServerName)
	// 去空、去重并排序，便于比较是否变化
	var off []string
	for _, id := range s.DisabledModules {
		if id = strings.TrimSpace(id); id != "" && !slices.Contains(off, id) {
			off = append(off, id)
		}
	}
	slices.Sort(off)
	s.DisabledModules = off
	if s.ConfirmTimeout < 0 {
		s.ConfirmTimeout = -1
	}
}

// Validate 校验设置。
func (s *Settings) Validate() error {
	s.normalize()
	if _, err := servername.Normalize(s.ServerName); err != nil {
		return err
	}
	for _, addr := range []string{s.Listen, s.HTTPSListen} {
		if addr == "" {
			continue
		}
		if _, port, err := net.SplitHostPort(addr); err != nil || port == "" {
			return fmt.Errorf("监听地址 %q 格式错误，应为 :端口 或 IP:端口", addr)
		}
	}
	if s.HTTPSListen != "" && s.HTTPSListen == s.Listen {
		return errors.New("HTTPS 监听地址不能与 HTTP 相同")
	}
	if _, err := httpx.ParsePrefixes(s.TrustedProxies); err != nil {
		return fmt.Errorf("可信代理地址无效: %w", err)
	}
	if s.ForceHTTPS && s.HTTPSListen == "" {
		return errors.New("强制 HTTPS 需要先设置 HTTPS 监听地址")
	}
	if err := validateSafePath(s.SafePath); err != nil {
		return err
	}
	if err := validateDeny(s); err != nil {
		return err
	}
	if s.MaxLoginFailures < 0 || s.MaxLoginFailures > 100 {
		return errors.New("连续登录失败上限应在 1~100 之间")
	}
	if s.LockMinutes < 0 || s.LockMinutes > 7*24*60 {
		return errors.New("锁定时长应在 1 分钟到 7 天之间")
	}
	if s.LoginGlobalLimit > 10000 {
		return errors.New("陌生来源的失败预算不能超过 10000")
	}
	if s.ConfirmTimeout > 0 && (s.ConfirmTimeout < minConfirmTimeout || s.ConfirmTimeout > maxConfirmTimeout) {
		return fmt.Errorf("配置变更的确认时限应在 %d~%d 秒之间", minConfirmTimeout, maxConfirmTimeout)
	}
	if s.TimeZone != "" {
		if _, err := time.LoadLocation(s.TimeZone); err != nil {
			return fmt.Errorf("时区 %q 无效", s.TimeZone)
		}
	}
	if err := resolver.Validate(s.DNSServers); err != nil {
		return err
	}
	if s.UpdateProxy != "" {
		if err := validateProxyURL(s.UpdateProxy); err != nil {
			return err
		}
	}
	if s.LogLevel != "" && !logbuf.ValidLevel(s.LogLevel) {
		return errors.New("日志级别无效，可选 debug、info、warn、error")
	}
	if s.LogLines > maxLogLines {
		return fmt.Errorf("日志条数不能超过 %d", maxLogLines)
	}
	if s.LogFileMB < 0 || s.LogFileMB > maxLogFileMB {
		return fmt.Errorf("日志文件上限应在 1~%d MB 之间", maxLogFileMB)
	}
	if s.AccessLogDays < 0 || s.AccessLogDays > maxAccessLogDays {
		return fmt.Errorf("访问日志保留天数应在 1~%d 之间", maxAccessLogDays)
	}
	if s.AccessLogMB != 0 && (s.AccessLogMB < minAccessLogMB || s.AccessLogMB > maxAccessLogMB) {
		return fmt.Errorf("访问日志总大小应在 %d~%d MB 之间", minAccessLogMB, maxAccessLogMB)
	}
	if s.NetTrafficDays < 0 || s.NetTrafficDays > nettraffic.MaxDays {
		return fmt.Errorf("网卡流量统计保留天数应在 1~%d 之间", nettraffic.MaxDays)
	}
	if err := validateLogDir(s.LogDir); err != nil {
		return err
	}
	if err := s.Syslog.Validate(); err != nil {
		return err
	}
	if s.GCPercent < 0 || s.GCPercent > 1000 || s.MaxProcs < 0 || s.MaxProcs > 1024 {
		return errors.New("运行时参数超出范围")
	}
	return nil
}

// restartFields 返回需要重启才能生效的字段是否变化。
func restartRequired(old, cur Settings) bool {
	return old.Listen != cur.Listen || old.HTTPSListen != cur.HTTPSListen || !slices.Equal(old.DisabledModules, cur.DisabledModules)
}

// setLocalZone 替换进程的本地时区。time.Local 是全局变量，测试中替换为不改全局状态的版本：
// 包内用例共用一个进程，某个用例导入的时区会影响其后所有用例，且与其他协程读取时间构成数据竞争。
var setLocalZone = func(loc *time.Location) {
	time.Local = loc
}

// applyRuntime 应用无需重启即可生效的设置。
func (a *App) applyRuntime() {
	s := a.settingsSnapshot()
	i18n.SetServerLang(s.Language)
	i18n.SetUILang(s.UILanguage)
	servername.Set(s.ServerName)
	a.auth.SetLimits(s.MaxLoginFailures, time.Duration(s.LockMinutes)*time.Minute)
	a.applyLoginBudget(s)
	// 已通过 Validate，解析不会失败
	extra, _ := httpx.ParsePrefixes(s.TrustedProxies)
	httpx.SetProxyTrust(!s.DisableProxyHeaders, extra)
	httpx.SetAssumeHTTPS(s.AssumeProxyHTTPS)
	// 出站请求限制随设置立即生效，已缓存的客户端在下次建立连接时读取
	outbound.SetRestricted(s.RestrictOutbound)
	// 时区变化时才替换 time.Local：它是全局变量，其他协程随时在读，未改时不重复写
	if s.TimeZone != "" && time.Local.String() != s.TimeZone {
		if loc, err := time.LoadLocation(s.TimeZone); err == nil {
			setLocalZone(loc)
		}
	}
	if err := resolver.Install(s.DNSServers); err != nil {
		a.sysLogs.Add(logbuf.LevelWarn, "settings", "部分 DNS 服务器无效: "+err.Error())
	}
	a.applyLogLevel(s)
	a.sysLogs.Resize(s.LogLines)
	for _, e := range a.modules {
		e.logs.Resize(s.LogLines)
	}
	a.applyLogPersist(s)
	a.applySyslog(s)
	if a.netTraffic != nil {
		a.netTraffic.SetDays(s.NetTrafficDays)
	}
	if s.GCPercent > 0 {
		debug.SetGCPercent(s.GCPercent)
	} else {
		debug.SetGCPercent(unsetGCPercent(os.Getenv("GOGC"), sysstat.MemoryLimit()))
	}
	if s.MaxProcs > 0 {
		runtime.GOMAXPROCS(s.MaxProcs)
	}
}

// unsetGCPercent 返回设置中 GC 百分比为 0 时使用的值：环境变量 GOGC 有效（数字或 off）时沿用它，
// 否则按可用内存取 defaultGCPercent。设置项总会调用 SetGCPercent，不先看环境变量会覆盖用户在容器里设的 GOGC。
func unsetGCPercent(env string, memLimit uint64) int {
	env = strings.TrimSpace(env)
	if strings.EqualFold(env, "off") {
		return -1
	}
	if n, err := strconv.Atoi(env); err == nil {
		return n
	}
	return defaultGCPercent(memLimit)
}

// defaultGCPercent 返回未设置 GC 百分比时使用的值。
// Gately 常驻堆只有几十 MB，按 Go 默认的 100 会频繁触发 GC：反向代理压测中 GC 约占 10% 的 CPU，
// 调到 200 后同样负载下吞吐提高约 10%，代价是堆峰值多出约一份常驻堆（几十 MB）。
// 可用内存不足 1 GiB 的设备（小内存路由器、限制了内存的容器）保持 100，内存未知时（非 Linux）用 200。
func defaultGCPercent(memLimit uint64) int {
	if memLimit > 0 && memLimit < 1<<30 {
		return 100
	}
	return 200
}

func (a *App) settingsSnapshot() Settings {
	a.settingsMu.RLock()
	defer a.settingsMu.RUnlock()
	return a.settings
}

// settingsView 是返回给前端的设置。
type settingsView struct {
	Settings
	// SessionHours 为登录会话有效期，保存在账号中
	SessionHours int `json:"sessionHours"`
	// TOTPTrustDays 为受信任设备免两步验证码的天数，0 表示每次都要求；保存在账号中，提交时省略表示不修改
	TOTPTrustDays *int `json:"totpTrustDays"`
	// RestartRequired 表示有修改需要重启后生效
	RestartRequired bool `json:"restartRequired"`
	// GatewayAvailable 表示以统一网关方式运行（飞牛 fpk 包），界面据此显示飞牛登录态自动登录开关；只读
	GatewayAvailable bool `json:"gatewayAvailable"`
	// Modules 为全部功能模块及其依赖关系，设置页据此渲染开关；只读
	Modules []moduleOption `json:"modules"`
}

func (a *App) viewSettings() settingsView {
	s := a.settingsSnapshot()
	s.LegacyAPIToken = ""
	s.ThirdLogin = s.ThirdLogin.Masked()
	trustDays := a.auth.TOTPTrustDays()
	return settingsView{Settings: s, SessionHours: a.auth.TokenTTLHours(), TOTPTrustDays: &trustDays, RestartRequired: a.restartPending.Load(), GatewayAvailable: a.opts.GatewaySocket != "", Modules: a.moduleOptions()}
}

func (a *App) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, a.viewSettings())
}

// handleSettingsSecrets 返回管理界面第三方登录的 Client Secret 明文，按登录方式标识索引（{"github": "密钥"}）。
func (a *App) handleSettingsSecrets(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, a.settingsSnapshot().ThirdLogin.Secrets())
}

func (a *App) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var req settingsView
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	next := req.Settings
	if err := next.Validate(); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if err := a.validateDisabledModules(next); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	// 新填写的日志目录要能创建、能写入，否则保存后日志只能留在内存里，用户却不知道
	if next.LogDir != "" && !next.DisableLogPersist && next.LogDir != a.settingsSnapshot().LogDir {
		if err := a.checkLogDir(next.LogDir); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
	}
	// 先检查天数再保存会话有效期，避免天数不合法时只保存了一半
	if req.TOTPTrustDays != nil {
		if err := auth.CheckTOTPTrustDays(*req.TOTPTrustDays); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
	}
	if req.SessionHours != 0 {
		if err := a.auth.SetTokenTTL(req.SessionHours); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
	}
	if req.TOTPTrustDays != nil {
		if err := a.auth.SetTOTPTrustDays(*req.TOTPTrustDays); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
	}
	a.settingsMu.Lock()
	old := a.settings
	// 第三方登录的 Client Secret 在界面上是脱敏的，需要用已保存的值还原后再校验
	if err := next.ThirdLogin.Validate(old.ThirdLogin); err != nil {
		a.settingsMu.Unlock()
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	// 没有编译进来的模块不在设置页中，保留它们原来的开关
	a.keepAbsentDisabled(old.DisabledModules, &next)
	// 令牌不再通过全局设置管理，忽略客户端提交的旧字段
	next.LegacyAPIToken = old.LegacyAPIToken
	// 界面语言只由登录记录，不随表单提交改变
	next.UILanguage = old.UILanguage
	// 服务器名称只由 PUT /api/system/server-name 修改：设置页提交的是打开页面时读到的旧值，
	// 期间在概览页改过名的话会被改回去
	next.ServerName = old.ServerName
	// 安全评分的忽略记录只由 PUT /api/system/security/ack 修改，设置页提交的旧值不能把它改回去
	next.SecurityAck = old.SecurityAck
	// 命令行 -listen 覆盖时（如 OpenWrt 的 LuCI 中设置了端口）：没改监听地址就保留配置文件中的原地址；
	// 在界面上改了则写入配置文件，运行中仍以覆盖值为准，去掉覆盖后生效
	if a.opts.Listen != "" && next.Listen == old.Listen {
		next.Listen = a.fileListen
	}
	if a.opts.SafePath != "" && next.SafePath == old.SafePath {
		next.SafePath = a.fileSafePath
	}
	if err := a.store.Save(settingsName, next); err != nil {
		a.settingsMu.Unlock()
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	if a.opts.Listen != "" {
		a.fileListen = next.Listen
		next.Listen = old.Listen
	}
	if a.opts.SafePath != "" {
		a.fileSafePath = next.SafePath
		next.SafePath = old.SafePath
	}
	a.settings = next
	a.settingsMu.Unlock()
	if restartRequired(old, next) {
		a.restartPending.Store(true)
	}
	if old.DisableUpdateCheck && !next.DisableUpdateCheck {
		// 重新开启自动检查后按上次检查时间重新计时，不必等到原定的下一次
		a.wakeUpdateCheck()
	}
	a.applyRuntime()
	a.sysLogs.Add(logbuf.LevelInfo, "settings", "全局设置已更新")
	httpx.OK(w, a.viewSettings())
}

// ---- 访问控制中间件 ----

// entryCookie 记录已通过安全入口的浏览器。
const entryCookie = "gately_entry"

func (a *App) entryValue(path string) string {
	m := hmac.New(sha256.New, []byte(a.auth.EntrySecret()))
	m.Write([]byte("entry|" + path))
	return hex.EncodeToString(m.Sum(nil))[:32]
}

// ownAdminCookie 判断后台 Cookie 是否为本实例签发且仍有效，Web 服务反代到其他后端时只剥离这些（见 httpx.SetOwnAdminCookieCheck）。
// 未知名称按本实例的处理（宁可多剥）。
func (a *App) ownAdminCookie(name, value string) bool {
	switch name {
	case auth.CookieName:
		// 会话：本实例签发的有效会话（含只读账号）
		_, ok := a.auth.Identify(value)
		return ok
	case auth.TOTPTrustCookie:
		// 受信任设备凭据：本实例签发且仍有效
		return a.auth.VerifyTOTPTrust(value)
	case entryCookie:
		// 安全入口标记：与本实例当前入口路径的标记相同；未设置入口时本实例不认任何入口标记
		safePath := a.settingsSnapshot().SafePath
		return safePath != "" && hmac.Equal([]byte(value), []byte(a.entryValue(safePath)))
	case loginNonceCookie:
		// 第三方登录随机数：带本实例的签名
		return a.ownLoginNonce(value)
	}
	return true
}

// signAdminReturn 签名后台 Cookie 的归还凭证（见 httpx.SetAdminReturnSigner）。密钥随配置保存，重启后凭证仍然有效；
// 修改密码会更换密钥，此时会话本身也已失效。
func (a *App) signAdminReturn(payload string) string {
	m := hmac.New(sha256.New, []byte(a.auth.EntrySecret()))
	m.Write([]byte("admin-return|" + payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// isPrivate 判断地址是否属于内网（含回环、链路本地、CGNAT 与 IPv6 ULA）。
func isPrivate(ip string) bool {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	a = a.Unmap()
	if a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast() {
		return true
	}
	return netip.MustParsePrefix("100.64.0.0/10").Contains(a)
}

// accessControl 依次执行：内网限制、强制 HTTPS、安全入口。
// 经统一网关访问时全部跳过：访问控制由飞牛负责（登录态、两步验证，本应用仅管理员可见），入口地址固定，协议由网关决定。
// 网关转发的客户端地址来自请求头、可被伪造，也无法据此判断是否内网，因此“仅内网访问”只约束直接访问 TCP 端口。
func (a *App) accessControl(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, viaGateway := gatewayPrefix(r); viaGateway {
			next.ServeHTTP(w, r)
			return
		}
		s := a.settingsSnapshot()
		// 被封禁的地址（入侵防护、Web 服务认证失败等）不能访问管理后台；内网与回环地址除外，
		// 避免在 Web 站点上输错几次密码就把管理员自己锁在外面
		if ip, err := netip.ParseAddr(httpx.ClientIP(r)); err == nil && !isPrivate(ip.String()) && banlist.Default.Banned(ip) {
			a.deny(w, r, s, deny403)
			return
		}
		if s.LANOnly && !isPrivate(httpx.ClientIP(r)) {
			a.deny(w, r, s, deny403)
			return
		}
		// 安全入口：isEntry 为访问入口路径本身，passed 为已越过入口（未设置入口时恒为 true）
		isEntry, passed := false, true
		if s.SafePath != "" {
			isEntry = isEntryPath(r, s.SafePath)
			passed = isEntry || a.entryPassed(r, s.SafePath)
		}
		// 隐藏管理端口的响应方式下先拦截未越过入口的请求：未授权的访客不能收到强制 HTTPS 的跳转，那会暴露 HTTPS 端口与服务的存在。
		// 入口路径本身照常跳转到 HTTPS，由 HTTPS 端写入入口 Cookie
		if !passed && s.DenyMode != denyModeDefault {
			a.deny(w, r, s, denyEntryHint)
			return
		}
		if s.ForceHTTPS && r.TLS == nil && a.httpsReady.Load() && a.hasCert(r.Host) {
			_, port, _ := net.SplitHostPort(s.HTTPSListen)
			target := "https://" + hostOnly(r.Host)
			if port != "443" {
				target += ":" + port
			}
			http.Redirect(w, r, target+r.URL.RequestURI(), http.StatusFound)
			return
		}
		if isEntry {
			http.SetCookie(w, &http.Cookie{Name: entryCookie, Value: a.entryValue(s.SafePath), Path: "/", HttpOnly: true,
				SameSite: http.SameSiteLaxMode, Secure: cookieSecure(r), MaxAge: 365 * 24 * 3600})
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		if !passed {
			a.deny(w, r, s, denyEntryHint)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isEntryPath 判断请求的是否为安全入口路径本身。
func isEntryPath(r *http.Request, safePath string) bool {
	return r.URL.Path == safePath || r.URL.Path == safePath+"/"
}

// entryPassed 判断请求能否越过安全入口：带有效的入口 Cookie、签过名的主屏幕图标地址、API 令牌、
// 模块免登录接口的有效凭据或已登录的会话。
func (a *App) entryPassed(r *http.Request, safePath string) bool {
	if c, err := r.Cookie(entryCookie); err == nil && hmac.Equal([]byte(c.Value), []byte(a.entryValue(safePath))) {
		return true
	}
	// 主屏幕图标请求不带 Cookie，凭页面中签过名的地址放行（见 webclip.go）
	// 模块免登录接口（如网络唤醒客户端）带有效凭据时放行，客户端无法先访问入口路径拿 Cookie
	if a.iconKeyValid(r, safePath) || a.tokenPeek(r) || a.publicAuth(r) {
		return true
	}
	// 已登录的会话（例如修改安全入口之前登录）仍可访问
	_, ok := a.auth.Verify(auth.TokenFromRequest(r))
	return ok
}

// hasCert 判断证书模块是否有该域名的证书。
func (a *App) hasCert(host string) bool {
	if a.opts.Certs == nil {
		return false
	}
	return a.opts.Certs.HasCertificate(hostOnly(host))
}

func hostOnly(h string) string {
	if host, _, err := net.SplitHostPort(h); err == nil {
		return host
	}
	return strings.Trim(h, "[]")
}

// rememberUILanguage 记录登录时管理界面使用的语言（前端请求的 Accept-Language 即界面语言）。
// 服务端语言为「跟随系统」且环境变量未指定语言时，日志与通知按该语言输出。
func (a *App) rememberUILanguage(r *http.Request) {
	lang := i18n.FromAcceptLanguage(r.Header.Get("Accept-Language"))
	if lang == "" {
		return
	}
	if err := a.setUILanguage(lang); err != nil {
		a.sysLogs.Add(logbuf.LevelWarn, "settings", "保存管理界面语言失败: "+err.Error())
	}
}

// setUILanguage 保存管理界面语言并立即生效；语言没变时不写配置文件。
func (a *App) setUILanguage(lang string) error {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	if a.settings.UILanguage == lang {
		return nil
	}
	next := a.settings
	next.UILanguage = lang
	if err := a.store.Save(settingsName, a.forFile(next)); err != nil {
		return err
	}
	a.settings.UILanguage = lang
	i18n.SetUILang(lang)
	return nil
}

// handleUILanguage 在管理员登录状态下切换界面语言时调用，记录新的界面语言。
// 位于 /api/account 下：API 令牌与只读账号不能访问，只有管理员的界面语言影响服务端输出。
func (a *App) handleUILanguage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Language string `json:"language"`
	}
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	lang := i18n.Normalize(req.Language)
	if lang == "" {
		httpx.Error(w, http.StatusBadRequest, "不支持的语言 %q", req.Language)
		return
	}
	if err := a.setUILanguage(lang); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	httpx.OK(w, map[string]string{"uiLanguage": lang})
}

// handleServerName 修改自定义服务器名称（概览页就地编辑），留空恢复为系统主机名。
// 单独成接口：概览页只需改这一项，不必带上全部全局设置，也不触发设置页的访问确认与回滚流程。
func (a *App) handleServerName(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ServerName string `json:"serverName"`
	}
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	name, err := servername.Normalize(req.ServerName)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if err := a.setServerName(name); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	a.sysLogs.Add(logbuf.LevelInfo, "settings", "服务器名称已更新")
	httpx.OK(w, map[string]string{"serverName": servername.Get(), "custom": name})
}

// setServerName 保存自定义服务器名称并立即生效；名称没变时不写配置文件。
func (a *App) setServerName(name string) error {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	if a.settings.ServerName == name {
		servername.Set(name)
		return nil
	}
	next := a.settings
	next.ServerName = name
	if err := a.store.Save(settingsName, a.forFile(next)); err != nil {
		return err
	}
	a.settings.ServerName = name
	servername.Set(name)
	return nil
}

// migrateLegacyServerName 把通知中心里单独设置的服务器名称迁移为全局服务器名称。
// 只在全局名称为空时迁移；无论是否迁移都从通知配置中删掉旧字段（例如恢复了旧版本的备份），
// 避免用户清空全局名称后旧值又冒出来。
func (a *App) migrateLegacyServerName() {
	var raw map[string]json.RawMessage
	if ok, err := a.store.Load("notify", &raw); err != nil || !ok {
		return
	}
	var cfg map[string]json.RawMessage
	if json.Unmarshal(raw["settings"], &cfg) != nil {
		return
	}
	var legacy string
	if json.Unmarshal(cfg["serverName"], &legacy) != nil {
		return
	}
	delete(cfg, "serverName")
	if b, err := json.Marshal(cfg); err == nil {
		raw["settings"] = b
		if err := a.store.Save("notify", raw); err != nil {
			a.sysLogs.Add(logbuf.LevelWarn, "settings", "清理通知中心的旧服务器名称失败: "+err.Error())
			return
		}
	}
	if a.settings.ServerName != "" {
		return
	}
	name, err := servername.Normalize(legacy)
	if err != nil || name == "" {
		return
	}
	if err := a.setServerName(name); err != nil {
		a.sysLogs.Add(logbuf.LevelWarn, "settings", "迁移通知中心的服务器名称失败: "+err.Error())
		return
	}
	a.sysLogs.Add(logbuf.LevelInfo, "settings", "已把通知中心的服务器名称迁移为全局服务器名称")
}

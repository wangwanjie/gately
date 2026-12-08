package frp

import (
	"errors"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"

	"github.com/wangwanjie/gately/internal/binstall"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/extracfg"
	"github.com/wangwanjie/gately/internal/hostname"
	"github.com/wangwanjie/gately/internal/iplist"
)

// 代理类型。
const (
	TypeTCP   = "tcp"
	TypeUDP   = "udp"
	TypeHTTP  = "http"
	TypeHTTPS = "https"
	TypeSTCP  = "stcp"
	TypeXTCP  = "xtcp"
)

var proxyTypes = map[string]bool{TypeTCP: true, TypeUDP: true, TypeHTTP: true, TypeHTTPS: true, TypeSTCP: true, TypeXTCP: true}

var protocols = map[string]bool{"": true, "tcp": true, "kcp": true, "quic": true, "websocket": true, "wss": true}

// QUICTuning 是 quic 传输的调节参数，frpc 与 frps 两端字段相同；0 表示使用 frp 默认值。
type QUICTuning struct {
	// QUICKeepalivePeriod 为 quic 连接的保活间隔（秒），frp 默认 10
	QUICKeepalivePeriod int `json:"quicKeepalivePeriod"`
	// QUICMaxIdleTimeout 为 quic 连接无数据时的断开时间（秒），frp 默认 30；必须大于保活间隔
	QUICMaxIdleTimeout int `json:"quicMaxIdleTimeout"`
	// QUICMaxIncomingStreams 为单个 quic 连接允许同时打开的流数量，frp 默认 100000；调小可限制单个连接占用的资源
	QUICMaxIncomingStreams int `json:"quicMaxIncomingStreams"`
}

// 与 frp 默认值保持一致，用于校验保活间隔与断开时间的关系。
const (
	frpQUICKeepalive   = 10
	frpQUICMaxIdle     = 30
	maxQUICSeconds     = 86400
	maxQUICStreamLimit = 1000000
)

// Validate 校验 quic 调节参数：范围合法，且按生效值（未填则取 frp 默认值）保活间隔小于断开时间，
// 否则 quic 连接会在发出保活包之前就被判定空闲而反复断开。
func (q *QUICTuning) Validate() error {
	if q.QUICKeepalivePeriod < 0 || q.QUICKeepalivePeriod > maxQUICSeconds {
		return fmt.Errorf("QUIC 保活间隔需在 1 到 %d 秒之间，0 为默认", maxQUICSeconds)
	}
	if q.QUICMaxIdleTimeout < 0 || q.QUICMaxIdleTimeout > maxQUICSeconds {
		return fmt.Errorf("QUIC 空闲断开时间需在 1 到 %d 秒之间，0 为默认", maxQUICSeconds)
	}
	if q.QUICMaxIncomingStreams < 0 || q.QUICMaxIncomingStreams > maxQUICStreamLimit {
		return fmt.Errorf("QUIC 最大并发流数需在 1 到 %d 之间，0 为默认", maxQUICStreamLimit)
	}
	keepalive, idle := q.QUICKeepalivePeriod, q.QUICMaxIdleTimeout
	if keepalive == 0 {
		keepalive = frpQUICKeepalive
	}
	if idle == 0 {
		idle = frpQUICMaxIdle
	}
	if keepalive >= idle {
		return errors.New("QUIC 保活间隔必须小于空闲断开时间")
	}
	return nil
}

// toml 输出非默认的 quic 参数，键名与 frp 配置一致。
func (q QUICTuning) toml(b *strings.Builder) {
	if q.QUICKeepalivePeriod != 0 {
		fmt.Fprintf(b, "transport.quic.keepalivePeriod = %d\n", q.QUICKeepalivePeriod)
	}
	if q.QUICMaxIdleTimeout != 0 {
		fmt.Fprintf(b, "transport.quic.maxIdleTimeout = %d\n", q.QUICMaxIdleTimeout)
	}
	if q.QUICMaxIncomingStreams != 0 {
		fmt.Fprintf(b, "transport.quic.maxIncomingStreams = %d\n", q.QUICMaxIncomingStreams)
	}
}

// ClientSettings 是 frpc（客户端）与 frps 之间的连接参数。
type ClientSettings struct {
	ServerAddr string `json:"serverAddr"`
	ServerPort int    `json:"serverPort"`
	Token      string `json:"token"`
	User       string `json:"user"`
	// Protocol 为 frpc 与 frps 之间的传输协议，留空使用 tcp
	Protocol string `json:"protocol"`
	// QUICTuning 只在 Protocol 为 quic 时生效
	QUICTuning
	// ExtraConfig 为用户粘贴的附加配置（frpc 配置文件的 TOML 片段），合并进生成的配置，
	// 用于表单没有提供的参数，例如 transport.poolCount、transport.heartbeatTimeout
	ExtraConfig string `json:"extraConfig"`
}

// ServerSettings 是 frps（服务端）的监听与认证参数。
type ServerSettings struct {
	// BindAddr 是 frpc 连接端口的监听地址，留空监听所有地址；
	// 填 127.0.0.1 时可放在反向代理之后，让 frpc 用 websocket / wss 连接
	BindAddr string `json:"bindAddr"`
	// BindPort 是 frpc 连接的端口
	BindPort int `json:"bindPort"`
	// KCPBindPort 为 frpc 用 kcp 协议连接的 UDP 端口，0 表示不启用；可与 BindPort 相同（TCP 与 UDP 互不占用）
	KCPBindPort int `json:"kcpBindPort"`
	// QUICBindPort 为 frpc 用 quic 协议连接的 UDP 端口，0 表示不启用；不能与 KCPBindPort 相同
	QUICBindPort int `json:"quicBindPort"`
	// QUICTuning 为 quic 监听的调节参数，只在设置了 QUICBindPort 时生效
	QUICTuning
	Token string `json:"token"`
	// AutoFirewall 为 true 时在本机防火墙放行 frps 的连接端口（TCP、KCP 与 QUIC 的 UDP）与 http / https 端口；
	// 代理远程端口由 frpc 动态申请，不在放行范围内
	AutoFirewall bool `json:"autoFirewall"`
	// ProxyBindAddr 是 HTTP / HTTPS 端口与 tcp / udp 代理远程端口的监听地址，留空监听所有地址
	ProxyBindAddr string `json:"proxyBindAddr"`
	// VhostHTTPPort 与 VhostHTTPSPort 为 0 时不启用 http / https 代理
	VhostHTTPPort  int `json:"vhostHttpPort"`
	VhostHTTPSPort int `json:"vhostHttpsPort"`
	// SubdomainHost 是子域名代理的根域名
	SubdomainHost string `json:"subdomainHost"`
	// AllowPorts 限制 frpc 可申请的远程端口，例如 "6000-6100,7000"，留空不限制
	AllowPorts string `json:"allowPorts"`
	// 控制台端口为 0 时关闭
	DashboardPort int    `json:"dashboardPort"`
	DashboardAddr string `json:"dashboardAddr"`
	DashboardUser string `json:"dashboardUser"`
	DashboardPwd  string `json:"dashboardPwd"`

	// IPMode 为 frpc 登录（连接绑定端口）的来源 IP 访问控制：""（关闭）、whitelist、blacklist；
	// 由 Gately 作为 frps 的登录插件判断，封禁表中的地址无论何种模式都会被拒绝
	IPMode string   `json:"ipMode"`
	IPList []string `json:"ipList"`
	// IPSets 为引用的订阅 IP 列表 key（在 Web 服务的 IP 列表中维护），与 IPList 一起参与判断
	IPSets []string `json:"ipSets"`
	// IPDenyList 与 IPDenySets 是优先拒绝名单：与访问控制模式无关，命中的来源一律拒绝，先于白名单、黑名单判断
	IPDenyList []string `json:"ipDenyList"`
	IPDenySets []string `json:"ipDenySets"`
	// ExtraConfig 为用户粘贴的附加配置（frps 配置文件的 TOML 片段），合并进生成的配置
	ExtraConfig string `json:"extraConfig"`
}

// quicReserved 是 quic 调节参数在 frp 配置中的键，由表单管理。
var quicReserved = []string{"transport.quic.keepalivePeriod", "transport.quic.maxIdleTimeout", "transport.quic.maxIncomingStreams"}

// clientReserved 是 frpc 附加配置不能设置的键：表单管理的连接参数、由代理列表生成的 proxies，
// 以及会让 frpc 读取其他文件或只启动部分代理的 includes、visitors、start。
// auth.method 只在表单填写了令牌时保留，未填令牌时可以用附加配置改用 oidc 认证。
func (c *ClientSettings) reserved() []string {
	r := []string{"serverAddr", "serverPort", "user", "auth.token", "transport.protocol", "proxies", "visitors", "includes", "start"}
	if c.Token != "" {
		r = append(r, "auth.method")
	}
	return append(r, quicReserved...)
}

// reserved 是 frps 附加配置不能设置的键：表单管理的监听、认证与控制台参数，
// 以及 Gately 用来执行来源 IP 访问控制的 httpPlugins。
func (s *ServerSettings) reserved() []string {
	r := []string{"bindAddr", "bindPort", "kcpBindPort", "quicBindPort", "proxyBindAddr", "vhostHTTPPort", "vhostHTTPSPort",
		"subDomainHost", "auth.token", "allowPorts", "webServer.addr", "webServer.port", "webServer.user", "webServer.password", "httpPlugins"}
	if s.Token != "" {
		r = append(r, "auth.method")
	}
	return append(r, quicReserved...)
}

// Client 是一个 frpc 实例：连接一台 frps，运行一个独立的 frpc 进程，代理通过 Proxy.Client 归属到实例。
type Client struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group  string `json:"group"`
	Enable bool   `json:"enable"`
	ClientSettings
	// Access 为浏览器访问本实例 http / https 代理的协议、端口与子域名根域名，只用于管理界面生成代理链接，
	// 不写入 frpc 配置；frpc 不知道 frps 的 vhost 端口，需要用户按 frps 一侧填写
	Access ClientAccess `json:"access"`
	Remark string       `json:"remark"`
}

// ClientAccess 是生成 http / https 代理访问地址所需的 frps 一侧信息。
type ClientAccess struct {
	// HTTPScheme 为 http 代理对外的协议，空为 http；frps 前面有终止 TLS 的反向代理或 CDN 时选 https
	HTTPScheme string `json:"httpScheme"`
	// HTTPPort 为 http 代理对外的端口，通常是 frps 的 vhostHTTPPort；0 表示不生成链接
	HTTPPort int `json:"httpPort"`
	// HTTPSPort 为 https 代理对外的端口，通常是 frps 的 vhostHTTPSPort；0 表示不生成链接
	HTTPSPort int `json:"httpsPort"`
	// SubdomainHost 为 frps 的 subDomainHost，用于生成子域名代理的地址
	SubdomainHost string `json:"subdomainHost"`
}

// Validate 校验并规范化访问地址设置。
func (a *ClientAccess) Validate() error {
	a.HTTPScheme = strings.ToLower(strings.TrimSpace(a.HTTPScheme))
	switch a.HTTPScheme {
	case "", "http", "https":
	default:
		return fmt.Errorf("不支持的访问协议 %q", a.HTTPScheme)
	}
	if a.HTTPPort < 0 || a.HTTPPort > 65535 || a.HTTPSPort < 0 || a.HTTPSPort > 65535 {
		return errors.New("访问端口无效")
	}
	host, ok := hostname.Normalize(a.SubdomainHost, false)
	if !ok {
		return fmt.Errorf("子域名根域名 %q 格式错误", strings.TrimSpace(a.SubdomainHost))
	}
	a.SubdomainHost = host
	return nil
}

// Server 是一个 frps 实例，运行一个独立的 frps 进程。
type Server struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group  string `json:"group"`
	Enable bool   `json:"enable"`
	ServerSettings
	Remark string `json:"remark"`
}

// Settings 是模块级设置。
type Settings struct {
	// FrpcPath、FrpsPath 为空时依次在配置目录 bin 与 PATH 下查找 frpc、frps
	FrpcPath string `json:"frpcPath"`
	FrpsPath string `json:"frpsPath"`
}

// Proxy 是一条 frpc 代理，把本地服务暴露到 frps。
type Proxy struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group     string `json:"group"`
	Type      string `json:"type"`
	Enable    bool   `json:"enable"`
	LocalIP   string `json:"localIp"`
	LocalPort int    `json:"localPort"`
	// RemotePort 用于 tcp 与 udp
	RemotePort int `json:"remotePort"`
	// CustomDomains 与 Subdomain 用于 http 与 https
	CustomDomains []string `json:"customDomains"`
	Subdomain     string   `json:"subdomain"`
	// SecretKey 用于 stcp 与 xtcp，访问端需使用相同密钥
	SecretKey string `json:"secretKey"`
	// UseEncryption、UseCompression 对应 frpc 代理的 transport.useEncryption 与 transport.useCompression，
	// 分别加密、压缩 frpc 与 frps 之间该代理的数据流量，需要穿透时降低被识别风险或节省带宽
	UseEncryption  bool   `json:"useEncryption"`
	UseCompression bool   `json:"useCompression"`
	Remark         string `json:"remark"`
	// Client 是代理所属 frpc 实例的 key
	Client string `json:"client"`
}

type fileConfig struct {
	Settings Settings `json:"settings"`
	// Install 为在线安装设置
	Install binstall.Config `json:"install"`
	Clients []Client        `json:"clients"`
	Servers []Server        `json:"servers"`
	Proxies []Proxy         `json:"proxies"`
	// LegacyClient、LegacyServer 是 0.5.9 及更早版本的单实例配置，仅在加载时读取并迁移为实例
	LegacyClient *v1Client `json:"client,omitempty"`
	LegacyServer *v1Server `json:"server,omitempty"`
}

// v1Client 是旧版单实例 frpc 配置。
type v1Client struct {
	Enable  bool   `json:"enable"`
	BinPath string `json:"binPath"`
	ClientSettings
}

// v1Server 是旧版单实例 frps 配置。
type v1Server struct {
	Enable  bool   `json:"enable"`
	BinPath string `json:"binPath"`
	ServerSettings
}

func validPort(p int) bool { return p >= 1 && p <= 65535 }

// Validate 校验并规范化连接参数；服务端地址是否必填由 Client.Validate 按启用状态判断。
func (c *ClientSettings) Validate() error {
	c.ServerAddr = strings.TrimSpace(c.ServerAddr)
	c.User = strings.TrimSpace(c.User)
	if c.ServerPort == 0 {
		c.ServerPort = 7000
	}
	if !validPort(c.ServerPort) {
		return errors.New("服务端端口无效")
	}
	if !protocols[c.Protocol] {
		return fmt.Errorf("不支持的传输协议 %q", c.Protocol)
	}
	if err := c.QUICTuning.Validate(); err != nil {
		return err
	}
	c.ExtraConfig = strings.TrimSpace(c.ExtraConfig)
	return extracfg.ValidateTOML(c.ExtraConfig, c.reserved())
}

// render 生成 frpc 实际运行的配置：表单生成的内容合并附加配置。
func (c ClientSettings) render(proxies []Proxy) (string, error) {
	return c.renderWith("", proxies)
}

// renderWith 同 render，prefix 为插入生成内容开头的顶层键（Gately 读取运行状态用的 webServer 设置），
// 放在开头是为了保证它们位于所有 [[proxies]] 表格之前，仍属于顶层。
func (c ClientSettings) renderWith(prefix string, proxies []Proxy) (string, error) {
	return extracfg.MergeTOML(prefix+ClientTOML(c, proxies), c.ExtraConfig, c.reserved())
}

// render 生成 frps 实际运行的配置（不含登录插件）：表单生成的内容合并附加配置。
func (s ServerSettings) render() (string, error) {
	return s.renderWith("")
}

// renderWith 同 render，prefix 为插入生成内容开头的顶层键，见 ClientSettings.renderWith。
func (s ServerSettings) renderWith(prefix string) (string, error) {
	return extracfg.MergeTOML(prefix+ServerTOML(s), s.ExtraConfig, s.reserved())
}

// Validate 校验并规范化 frpc 实例。
func (c *Client) Validate() error {
	if err := crud.NormalizeGroup(&c.Group); err != nil {
		return err
	}
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return errors.New("名称不能为空")
	}
	if err := c.ClientSettings.Validate(); err != nil {
		return err
	}
	if c.Enable && c.ServerAddr == "" {
		return errors.New("启用 frpc 时需要填写服务端地址")
	}
	return c.Access.Validate()
}

// Validate 校验并规范化 frps 实例。
func (s *Server) Validate() error {
	if err := crud.NormalizeGroup(&s.Group); err != nil {
		return err
	}
	s.Name = strings.TrimSpace(s.Name)
	if s.Name == "" {
		return errors.New("名称不能为空")
	}
	return s.ServerSettings.Validate()
}

// Validate 校验并规范化服务端配置。
func (s *ServerSettings) Validate() error {
	s.BindAddr = strings.TrimSpace(s.BindAddr)
	s.ProxyBindAddr = strings.TrimSpace(s.ProxyBindAddr)
	s.SubdomainHost = strings.TrimSpace(s.SubdomainHost)
	s.DashboardAddr = strings.TrimSpace(s.DashboardAddr)
	s.DashboardUser = strings.TrimSpace(s.DashboardUser)
	if s.BindPort == 0 {
		s.BindPort = 7000
	}
	if !validPort(s.BindPort) {
		return errors.New("绑定端口无效")
	}
	if s.BindAddr != "" && net.ParseIP(s.BindAddr) == nil {
		return errors.New("监听地址无效")
	}
	if s.ProxyBindAddr != "" && net.ParseIP(s.ProxyBindAddr) == nil {
		return errors.New("代理监听地址无效")
	}
	for _, p := range []int{s.VhostHTTPPort, s.VhostHTTPSPort, s.DashboardPort} {
		if p != 0 && !validPort(p) {
			return errors.New("端口无效")
		}
	}
	if s.KCPBindPort != 0 && !validPort(s.KCPBindPort) {
		return errors.New("KCP 端口无效")
	}
	if s.QUICBindPort != 0 && !validPort(s.QUICBindPort) {
		return errors.New("QUIC 端口无效")
	}
	// kcp 与 quic 都是 UDP 监听，同一地址上端口相同会导致后启动的一个绑定失败
	if s.KCPBindPort != 0 && s.KCPBindPort == s.QUICBindPort {
		return errors.New("KCP 与 QUIC 端口不能相同")
	}
	if err := s.QUICTuning.Validate(); err != nil {
		return err
	}
	if _, err := ParseAllowPorts(s.AllowPorts); err != nil {
		return err
	}
	if s.DashboardAddr == "" {
		// 控制台默认仅本机可访问
		s.DashboardAddr = "127.0.0.1"
	}
	if net.ParseIP(s.DashboardAddr) == nil {
		return errors.New("控制台监听地址无效")
	}
	if s.DashboardPort != 0 && (s.DashboardUser == "" || s.DashboardPwd == "") {
		return errors.New("启用控制台时需要填写用户名和密码")
	}
	s.ExtraConfig = strings.TrimSpace(s.ExtraConfig)
	if err := extracfg.ValidateTOML(s.ExtraConfig, s.reserved()); err != nil {
		return err
	}
	return s.validateAccess()
}

// validateAccess 校验并规范化来源 IP 访问控制。
func (s *ServerSettings) validateAccess() error {
	if !iplist.ValidMode(s.IPMode) {
		return fmt.Errorf("未知的访问控制模式 %q", s.IPMode)
	}
	var list []string
	for _, x := range s.IPList {
		if x = strings.TrimSpace(x); x != "" {
			list = append(list, x)
		}
	}
	s.IPList = list
	if _, err := iplist.ParsePrefixes(s.IPList); err != nil {
		return err
	}
	var sets []string
	for _, k := range s.IPSets {
		if k = strings.TrimSpace(k); k != "" && !slices.Contains(sets, k) {
			sets = append(sets, k)
		}
	}
	s.IPSets = sets
	var err error
	if s.IPDenyList, s.IPDenySets, err = iplist.CleanDeny(s.IPDenyList, s.IPDenySets); err != nil {
		return err
	}
	if s.IPMode == iplist.ModeWhitelist && len(s.IPList) == 0 && len(s.IPSets) == 0 {
		return errors.New("白名单模式需要填写 IP / 网段或选择订阅列表")
	}
	return nil
}

// PortRange 是闭区间端口范围。
type PortRange struct{ Start, End int }

// ParseAllowPorts 解析 "6000-6100,7000" 形式的端口范围。
func ParseAllowPorts(s string) ([]PortRange, error) {
	var out []PortRange
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		lo, hi, isRange := strings.Cut(part, "-")
		start, err := strconv.Atoi(strings.TrimSpace(lo))
		end := start
		if err == nil && isRange {
			end, err = strconv.Atoi(strings.TrimSpace(hi))
		}
		if err != nil || !validPort(start) || !validPort(end) || start > end {
			return nil, fmt.Errorf("允许端口范围 %q 格式错误", part)
		}
		out = append(out, PortRange{start, end})
	}
	return out, nil
}

// splitCustomDomains 把自定义域名分成规范化后可用的域名与写错的原始写法。
func splitCustomDomains(in []string) (ok, bad []string) {
	for _, raw := range in {
		d, valid := hostname.Normalize(raw, true)
		switch {
		case !valid:
			bad = append(bad, strings.TrimSpace(raw))
		case d != "" && !slices.Contains(ok, d):
			ok = append(ok, d)
		}
	}
	return ok, bad
}

// Validate 校验并规范化代理配置。
func (p *Proxy) Validate() error {
	if err := crud.NormalizeGroup(&p.Group); err != nil {
		return err
	}
	p.Name = strings.TrimSpace(p.Name)
	p.LocalIP = strings.TrimSpace(p.LocalIP)
	p.Subdomain = strings.TrimSpace(p.Subdomain)
	if p.Name == "" {
		return errors.New("代理名称不能为空")
	}

	if !proxyTypes[p.Type] {
		return fmt.Errorf("不支持的代理类型 %q", p.Type)
	}
	if p.LocalIP == "" {
		p.LocalIP = "127.0.0.1"
	}
	if !validPort(p.LocalPort) {
		return errors.New("本地端口无效")
	}
	// 自定义域名统一为 Host 中的形式（frp 支持 *.example.com 通配），写错的域名在保存时报错，
	// 免得 frpc 启动后才在 frps 一侧注册失败
	domains, bad := splitCustomDomains(p.CustomDomains)
	if len(bad) > 0 {
		return fmt.Errorf("自定义域名 %q 格式错误", bad[0])
	}
	p.CustomDomains = domains
	// frps 把子域名拼在 subDomainHost 前面，不支持 . 与 *
	if p.Subdomain != "" {
		sub, ok := hostname.Normalize(p.Subdomain, false)
		// IPv6 字面量（如 ::1）规范化后不含 .，也要排除
		if !ok || strings.Contains(sub, ".") || strings.Contains(sub, ":") {
			return fmt.Errorf("子域名 %q 格式错误，只填一级名称，如 nas", p.Subdomain)
		}
		p.Subdomain = sub
	}
	switch p.Type {
	case TypeTCP, TypeUDP:
		if !validPort(p.RemotePort) {
			return errors.New("远程端口无效")
		}
	case TypeHTTP, TypeHTTPS:
		if len(p.CustomDomains) == 0 && p.Subdomain == "" {
			return errors.New("http / https 代理需要填写自定义域名或子域名")
		}
	case TypeSTCP, TypeXTCP:
		if p.SecretKey == "" {
			return errors.New("stcp / xtcp 代理需要填写密钥")
		}
	}
	return nil
}

// quote 生成 TOML 基本字符串。
func quote(s string) string { return strconv.Quote(s) }

// ClientTOML 生成 frpc 配置文件内容（frp 0.52+ 的 TOML 格式）。
func ClientTOML(c ClientSettings, proxies []Proxy) string {
	var b strings.Builder
	fmt.Fprintf(&b, "serverAddr = %s\n", quote(c.ServerAddr))
	fmt.Fprintf(&b, "serverPort = %d\n", c.ServerPort)
	if c.User != "" {
		fmt.Fprintf(&b, "user = %s\n", quote(c.User))
	}
	// 首次登录失败时 frpc 不退出而是持续重试，服务端暂时不可达也不会让进程反复重启
	b.WriteString("loginFailExit = false\n")
	if c.Token != "" {
		b.WriteString("auth.method = \"token\"\n")
		fmt.Fprintf(&b, "auth.token = %s\n", quote(c.Token))
	}
	if c.Protocol != "" {
		fmt.Fprintf(&b, "transport.protocol = %s\n", quote(c.Protocol))
	}
	if c.Protocol == "quic" {
		c.QUICTuning.toml(&b)
	}
	names := map[string]bool{}
	for _, p := range proxies {
		// 停用与重名的代理不写入配置
		if !p.Enable || names[p.Name] {
			continue
		}
		names[p.Name] = true
		b.WriteString("\n[[proxies]]\n")
		fmt.Fprintf(&b, "name = %s\n", quote(p.Name))
		fmt.Fprintf(&b, "type = %s\n", quote(p.Type))
		fmt.Fprintf(&b, "localIP = %s\n", quote(p.LocalIP))
		fmt.Fprintf(&b, "localPort = %d\n", p.LocalPort)
		switch p.Type {
		case TypeTCP, TypeUDP:
			fmt.Fprintf(&b, "remotePort = %d\n", p.RemotePort)
		case TypeHTTP, TypeHTTPS:
			if len(p.CustomDomains) > 0 {
				quoted := make([]string, len(p.CustomDomains))
				for i, d := range p.CustomDomains {
					quoted[i] = quote(d)
				}
				fmt.Fprintf(&b, "customDomains = [%s]\n", strings.Join(quoted, ", "))
			}
			if p.Subdomain != "" {
				fmt.Fprintf(&b, "subdomain = %s\n", quote(p.Subdomain))
			}
		case TypeSTCP, TypeXTCP:
			fmt.Fprintf(&b, "secretKey = %s\n", quote(p.SecretKey))
		}
		if p.UseEncryption {
			b.WriteString("transport.useEncryption = true\n")
		}
		if p.UseCompression {
			b.WriteString("transport.useCompression = true\n")
		}
	}
	return b.String()
}

// ServerTOML 生成 frps 配置文件内容。
func ServerTOML(s ServerSettings) string {
	var b strings.Builder
	if s.BindAddr != "" {
		fmt.Fprintf(&b, "bindAddr = %s\n", quote(s.BindAddr))
	}
	fmt.Fprintf(&b, "bindPort = %d\n", s.BindPort)
	// kcp 与 quic 监听 UDP 端口，监听地址沿用 bindAddr
	if s.KCPBindPort != 0 {
		fmt.Fprintf(&b, "kcpBindPort = %d\n", s.KCPBindPort)
	}
	if s.QUICBindPort != 0 {
		fmt.Fprintf(&b, "quicBindPort = %d\n", s.QUICBindPort)
		s.QUICTuning.toml(&b)
	}
	if s.ProxyBindAddr != "" {
		fmt.Fprintf(&b, "proxyBindAddr = %s\n", quote(s.ProxyBindAddr))
	} else if s.BindAddr != "" {
		// frps 的 proxyBindAddr 默认跟随 bindAddr；这里留空表示监听所有地址，需显式写出
		b.WriteString("proxyBindAddr = \"0.0.0.0\"\n")
	}
	if s.VhostHTTPPort != 0 {
		fmt.Fprintf(&b, "vhostHTTPPort = %d\n", s.VhostHTTPPort)
	}
	if s.VhostHTTPSPort != 0 {
		fmt.Fprintf(&b, "vhostHTTPSPort = %d\n", s.VhostHTTPSPort)
	}
	if s.SubdomainHost != "" {
		fmt.Fprintf(&b, "subDomainHost = %s\n", quote(s.SubdomainHost))
	}
	if s.Token != "" {
		b.WriteString("auth.method = \"token\"\n")
		fmt.Fprintf(&b, "auth.token = %s\n", quote(s.Token))
	}
	if ranges, _ := ParseAllowPorts(s.AllowPorts); len(ranges) > 0 {
		items := make([]string, len(ranges))
		for i, r := range ranges {
			items[i] = fmt.Sprintf("{ start = %d, end = %d }", r.Start, r.End)
		}
		fmt.Fprintf(&b, "allowPorts = [%s]\n", strings.Join(items, ", "))
	}
	if s.DashboardPort != 0 {
		fmt.Fprintf(&b, "webServer.addr = %s\n", quote(s.DashboardAddr))
		fmt.Fprintf(&b, "webServer.port = %d\n", s.DashboardPort)
		fmt.Fprintf(&b, "webServer.user = %s\n", quote(s.DashboardUser))
		fmt.Fprintf(&b, "webServer.password = %s\n", quote(s.DashboardPwd))
	}
	return b.String()
}

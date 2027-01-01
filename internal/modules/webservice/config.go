package webservice

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/hostname"
	"github.com/wangwanjie/gately/internal/iplist"
	"github.com/wangwanjie/gately/internal/thirdauth"
	"github.com/wangwanjie/gately/internal/visitors"
	"golang.org/x/net/http/httpguts"
)

// 站点类型
const (
	TypeProxy    = "proxy"
	TypeRedirect = "redirect"
	TypeStatic   = "static"
	TypeText     = "text"
	// TypePanel 输出面板库中的一个导航面板，把多个服务的链接汇总在一页
	TypePanel = "panel"
	// TypeClose 不返回任何响应，直接断开连接（相当于 nginx 的 return 444），常用于默认站点拒绝未知域名的扫描
	TypeClose = "close"
)

// hostPlaceholder 在重定向地址中代表访客请求的域名。
const hostPlaceholder = "{host}"

// 访问控制模式
const (
	IPModeOff       = ""
	IPModeWhitelist = "whitelist"
	IPModeBlacklist = "blacklist"
)

// Site 是监听器下按域名匹配的一个站点。
type Site struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Enable bool   `json:"enable"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组；默认站点不分组
	Group string `json:"group"`
	// Domains 支持精确域名、*.example.com（任意级子域名）、api-*.example.com（段内通配，可在任意一段）、
	// audiobook.*.example.com（中间整段匹配一段）、audiobook.*（末尾整段匹配一段或多段）与 *（匹配所有），每条只能有一个 *
	Domains []string `json:"domains"`
	Type    string   `json:"type"`

	// 反向代理
	Targets            []string `json:"targets"`
	InsecureSkipVerify bool     `json:"insecureSkipVerify"`
	// UseTargetHost 为 true 时 Host 头使用目标地址，否则保留客户端请求的 Host
	UseTargetHost     bool `json:"useTargetHost"`
	DisableKeepAlives bool `json:"disableKeepAlives"`
	// SendProxyProtocol 向后端发送 PROXY v2 头传递真实客户端 IP（需要后端支持）
	SendProxyProtocol bool `json:"sendProxyProtocol"`
	// ForwardedHeaders 添加 X-Forwarded-For/Proto/Host/Port 与 X-Real-IP
	ForwardedHeaders bool `json:"forwardedHeaders"`
	// UpstreamSNIFromHost 为 true 时连接 HTTPS 后端使用访客请求的域名作为 SNI 并按它校验证书
	// （相当于 nginx 的 proxy_ssl_server_name on + proxy_ssl_name $host），后端按 SNI 分流时（如 frp 的 vhost_https）需要开启
	UpstreamSNIFromHost bool `json:"upstreamSniFromHost"`
	// UpstreamH2C 为 true 时，http:// 后端按明文 HTTP/2（h2c，prior knowledge）连接，
	// 用于 gRPC 等只讲 h2c 的后端（如 NetBird 管理/信令服务）；https:// 后端始终按 ALPN 协商，不受影响。
	// 后端必须支持 h2c，不支持时请求会失败；h2c 连接上没有 WebSocket 升级
	UpstreamH2C bool `json:"upstreamH2c"`
	// UpstreamProxy 为连接后端时使用的出站代理：留空直连；update 使用全局设置中的更新代理；
	// 也可填 http://、https://、socks5://（socks5h://）开头的代理地址，可带 用户名:密码@。
	// 用于后端在代理之后才能到达的场景（如把境外站点反代出来）；http、https 代理用 CONNECT 隧道，域名由代理解析。
	// 健康检查与分路径、按用户分流的后端同样经该代理
	UpstreamProxy string `json:"upstreamProxy,omitempty"`
	// PassAuthCookies 为 true 时把 Gately 的登录 Cookie（单点登录、站点会话、第三方登录随机数）原样转发给后端，
	// 用于后端是另一台 Gately 并由它负责认证的场景（如公网 Gately 只做 WAF、内网 Gately 负责登录）；
	// 默认去掉这些 Cookie，避免把登录凭据交给后端程序。本站点启用认证时不能开启，否则会把本机签发的凭据转给后端
	PassAuthCookies bool `json:"passAuthCookies"`
	// ForwardAdminCookies 为 true 时把本实例管理后台的 Cookie（登录会话、安全入口标记、第三方登录随机数）原样转发给后端，
	// 用于后端最终仍是本实例管理后台、但中间隔着其他程序的场景（如 域名站点 → 雷池 → Gately 后台）：
	// 默认只有后端地址就是本实例后台（或本实例的 Web 监听器）时才转发，经其他后端登录后台得到的 Cookie 只还给同一个后端
	// （见 admincookieret.go），其余一律剥离。后端有多个、登录与后续请求可能落在不同后端时需要开启。
	// 后端不是通往本实例后台的链路时不要开启，否则后台会话会交给后端程序
	ForwardAdminCookies bool `json:"forwardAdminCookies"`
	// Locations 为按路径前缀分到不同后端的规则，最长前缀优先，未命中时使用站点后端
	Locations []Location `json:"locations"`
	// UserRoutes 为按认证用户分到不同后端的规则，需启用认证，见 UserRoute
	UserRoutes []UserRoute `json:"userRoutes"`
	// IdentityHeaders 把认证用户的用户名、邮箱、显示名、分组写入指定请求头传给后端，见 IdentityHeader
	IdentityHeaders []IdentityHeader `json:"identityHeaders"`
	// UserHeader 为旧版的“传递用户名”请求头，运行时视为一行用户名身份请求头，保存时并入 IdentityHeaders 并清空
	UserHeader string `json:"userHeader,omitempty"`

	// 重定向：RedirectTo 为目标地址前缀，可用 {host} 代表访客请求的域名；KeepPath 时附加原路径与查询串
	RedirectTo   string `json:"redirectTo"`
	RedirectCode int    `json:"redirectCode"`
	KeepPath     bool   `json:"keepPath"`

	// 静态文件
	Root    string `json:"root"`
	ListDir bool   `json:"listDir"`
	// CleanURLs 时找不到文件会再尝试 路径.html 与 路径/index.html
	CleanURLs bool `json:"cleanUrls"`
	// NotFoundPage 为文件不存在时返回的页面，相对 Root 的路径，例如 404.html
	NotFoundPage string `json:"notFoundPage"`
	// SPAFallback 为单页应用回退：找不到文件且地址不带扩展名时，以 200 返回根目录的 index.html
	SPAFallback bool `json:"spaFallback"`

	// 导航面板：Panel 为引用的面板 key
	Panel string `json:"panel"`

	// 固定文本
	Text        string `json:"text"`
	ContentType string `json:"contentType"`
	StatusCode  int    `json:"statusCode"`

	// 认证：Users 每项为 用户名:密码（密码可为 bcrypt 哈希）。保存时明文转为 bcrypt 哈希，接口输出时密码为掩码，
	// 提交掩码或留空表示沿用原密码（见 siteusers.go）；旧版本保存的明文照常可比较
	BasicAuth bool     `json:"basicAuth"`
	WebAuth   bool     `json:"webAuth"`
	Users     []string `json:"users"`
	// SharedUsers 为 true 时网页认证与基本认证也接受全局设置中的共享用户（支持 TOTP 与跨站单点登录）
	SharedUsers bool `json:"sharedUsers"`
	// OAuthUsers 为允许通过第三方登录访问的身份，格式 提供方key:标识（用户名、邮箱、稳定 ID 均可，行尾可用 " #" 加备注），提供方key:* 表示该提供方任意用户
	OAuthUsers []string `json:"oauthUsers"`

	IPMode string   `json:"ipMode"`
	IPList []string `json:"ipList"`
	// IPSets 为引用的订阅 IP 列表 key，与 IPList 一起参与黑白名单判断
	IPSets []string `json:"ipSets"`
	// IPDenyList 与 IPDenySets 是优先拒绝名单：无论访问控制模式与路径规则如何，命中的来源一律拒绝，
	// 在白名单、黑名单之前判断，因此同时在白名单中的地址也会被拒绝（先黑后白）
	IPDenyList []string `json:"ipDenyList"`
	IPDenySets []string `json:"ipDenySets"`

	// CountryMode 为 ""（不限）、allow（仅允许列出的国家）、deny（拒绝列出的国家），需先在设置中导入 GeoIP 数据库
	CountryMode string `json:"countryMode"`
	// Countries 为两位 ISO 国家代码，如 CN、US
	Countries []string `json:"countries"`
	// ASNMode 为 ""（不限）、allow（仅允许列出的 ASN）、deny（拒绝列出的 ASN），需先在设置中导入 ASN 数据库
	ASNMode string `json:"asnMode,omitempty"`
	// ASNs 为自治系统编号列表，如 15169（Google）、13335（Cloudflare）
	ASNs []uint32 `json:"asns,omitempty"`
	// PreFilter 为在限流与 WAF 之前执行的请求快筛规则，只做字面匹配
	PreFilter PreFilter `json:"preFilter"`
	// Knock 为准入的敲门规则 key：非空时来源地址必须持有该规则的有效授权（端口敲门报文，或在放行入口站点登录取得）
	// 才能访问本站点，其余访客按 IP 访问控制拒绝（见 knockgrant.go）。准入不代替认证，留空不要求
	Knock string `json:"knock,omitempty"`
	// KnockLAN 为 true 时局域网地址（私有地址、链路本地地址，不含回环）无需放行即可访问
	KnockLAN bool `json:"knockLan,omitempty"`
	// KnockLANCIDRs 为开启 KnockLAN 时额外视为局域网的地址（IP 或 CIDR），例如 Tailscale、NetBird 等组网的
	// 100.64.0.0/10：经这类组网的虚拟网卡访问时来源是组网地址，默认不算局域网
	KnockLANCIDRs []string `json:"knockLanCidrs,omitempty"`
	// KnockGrant 为放行入口：访客通过本站点的 Gately 认证后为其来源地址登记敲门授权，见 KnockGrant
	KnockGrant KnockGrant `json:"knockGrant"`
	// DenyClose 为 true 时，被封禁、IP 访问控制（含路径规则）或国家过滤拒绝的请求不返回 403，
	// 而是像断开连接站点一样不写响应直接断开（访问日志记为 444），用于“自家 IP 放行、其余断开”
	DenyClose bool `json:"denyClose"`
	// ForwardAuth 把认证交给外部服务（如 Authelia），与基本认证、网页认证不能同时使用
	ForwardAuth ForwardAuth `json:"forwardAuth"`
	// AuthOptional 为 true 时，认证只作用于路径规则中标记为"必须认证"的路径，其余路径公开
	AuthOptional bool `json:"authOptional"`
	// AdminPass 为 true 时，已登录 Gately 管理后台的管理员访问本站点不再需要认证（基本认证、网页认证均免），
	// 需在共享认证用户设置中配置单点登录域，且管理员经单点登录域下的站点访问后台，见 adminpass.go
	AdminPass bool `json:"adminPass"`
	// TrustAuthUsers 为 true 时，带有本站点 Gately 认证有效凭据（网页认证与第三方登录的会话、共享用户单点登录、
	// 基本认证）的请求不经过 WAF，也不交给入侵防护的路径探测规则计数（issue #81，见 trustauth.go）。
	// 需启用基本认证或网页认证；转发认证由外部服务判断身份，不适用
	TrustAuthUsers bool `json:"trustAuthUsers"`
	// TrustBackendAuth 为 true 时（仅反向代理站点、本站点不启用认证），后端是另一台负责认证的 Gately：
	// 后端对受信任的已登录用户返回带签名的认证标记（全局设置的认证标记密钥须一致），本站点校验后让该凭据的请求
	// 不经过 WAF、不计入路径探测，并在返回访客前去掉标记头（issue #81，见 authmarker.go）
	TrustBackendAuth bool `json:"trustBackendAuth"`
	// Rules 为按路径前缀覆盖认证与 IP 访问控制的规则
	Rules []PathRule `json:"rules"`
	// ShareLinks 为临时分享链接，持令牌访客可绕过认证
	ShareLinks []ShareLink `json:"shareLinks"`

	// 反向代理增强：Targets 每项可附 weight=N、backup；LBPolicy 为 ""（轮询）、random、ip_hash、least_conn
	LBPolicy string      `json:"lbPolicy"`
	Health   HealthCheck `json:"health"`
	// Timeouts 为连接后端的超时，分路径与按用户分流的后端同样适用
	Timeouts BackendTimeouts `json:"timeouts"`
	// ClientTimeouts 为对访客的读写空闲超时，所有站点类型（断开连接除外）都适用
	ClientTimeouts ClientTimeouts `json:"clientTimeouts"`
	Compress       bool           `json:"compress"`
	RateLimit      RateLimit      `json:"rateLimit"`
	Cache          CacheConfig    `json:"cache"`
	Rewrites       []Rewrite      `json:"rewrites"`

	// RequestHeaders / ResponseHeaders 每项为 "Key: Value"，Value 为空表示删除该头
	RequestHeaders  []string `json:"requestHeaders"`
	ResponseHeaders []string `json:"responseHeaders"`
	CORS            bool     `json:"cors"`
	AccessLog       bool     `json:"accessLog"`
	// WAF 为引用的 WAF 实例 key，留空不检查；实例不存在或停用时放行
	WAF string `json:"waf"`
	// ErrorPage 为 404 与 5xx 错误页的样式，以及（反向代理站点）拦截后端错误的设置，见 errorpages.go。
	// 默认站点的设置同时用于没有任何站点匹配时的 404（默认站点未启用时同样生效）
	ErrorPage ErrorPageOptions `json:"errorPage"`
	// Robots 为站点自带的 robots.txt：空为不处理，disallow 为禁止所有爬虫，custom 为使用 RobotsText；
	// Favicon 为站点图标（data: 地址，上传的图片），响应 /favicon.ico。见 sitefiles.go
	Robots     string `json:"robots"`
	RobotsText string `json:"robotsText"`
	Favicon    string `json:"favicon"`
	// LoginStyle 为网页认证页面（登录、修改密码、Passkey 管理）的样式：空为跟随全局外观设置，
	// default 为默认样式，其余为内置样式 ID；品牌项与自定义 CSS 始终使用全局设置，见 loginpage.go
	LoginStyle string `json:"loginStyle"`
	Remark     string `json:"remark"`

	// scope 为 监听器key/站点key，运行时用于隔离会话 Cookie，不持久化
	scope string
	// authBase 为登录页等认证保留路径的前缀，空表示 authPath；OIDC 身份提供方的登录页使用 oidcPath
	authBase string
	// loginClient 为登录后将前往的应用名称，显示在登录页副标题中（仅 OIDC 登录页）
	loginClient string
	// oauth 为发起第三方登录时校验访问地址所需的监听信息，构建站点表时设置，见 oauthOrigin
	oauth *oauthOrigins
}

// authPrefix 返回站点认证保留路径的前缀。
func (s Site) authPrefix() string {
	if s.authBase != "" {
		return s.authBase
	}
	return authPath
}

// 开启 HTTPS 的监听器在同一端口收到明文 HTTP 请求时的处理方式。
const (
	// PlainHTTPRedirect 把明文请求跳转到同主机同端口的 https 地址
	PlainHTTPRedirect = "redirect"
	// PlainHTTPServe 直接按 HTTP 提供站点
	PlainHTTPServe = "serve"
)

// Listener 是一个监听端口及其站点。
type Listener struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Enable bool   `json:"enable"`
	// Network 为 tcp（双栈）、tcp4、tcp6
	Network  string `json:"network"`
	ListenIP string `json:"listenIp"`
	Port     int    `json:"port"`
	TLS      bool   `json:"tls"`
	// MinTLS 为 1.0 / 1.1 / 1.2 / 1.3
	MinTLS string `json:"minTls"`
	// HTTP3 在同一端口号的 UDP 上同时提供 HTTP/3（QUIC），需要开启 HTTPS
	HTTP3 bool `json:"http3"`
	// PlainHTTP 决定开启 HTTPS 后同一端口收到明文 HTTP 请求时的处理方式：
	// 空为不接受（与普通 HTTPS 端口相同），redirect 跳转到同端口的 https 地址，serve 直接按 HTTP 提供站点
	PlainHTTP string `json:"plainHttp"`
	// HTTPPort 为额外的明文 HTTP 端口，0 为不开启。它与主端口共用全部站点与设置，常用于 HTTPS 监听 443 时再开 80，
	// 不必为 HTTP 另建一个监听并重复填写站点
	HTTPPort int `json:"httpPort"`
	// HTTPPortMode 为额外 HTTP 端口收到请求时的处理方式：redirect 跳转到主端口的 https 地址，serve 直接按 HTTP 提供站点。
	// 开启 HTTPS 时默认 redirect；主端口本身是 HTTP 时只能 serve
	HTTPPortMode string `json:"httpPortMode"`
	// AcceptProxyProtocol 接收上游（如 haproxy、frp）发送的 PROXY 协议头，仅信任全局设置中的来源
	AcceptProxyProtocol bool `json:"acceptProxyProtocol"`
	// AccessScheme 与 AccessPort 为浏览器访问站点时使用的协议与端口，仅用于管理界面生成站点链接，不影响监听与转发。
	// 经协议分流、路由器端口映射、frp 或 CDN 访问时，对外的协议和端口可能与监听不同。
	// AccessScheme 为空时按是否开启 HTTPS 推算，AccessPort 为 0 时使用监听端口
	AccessScheme string `json:"accessScheme"`
	AccessPort   int    `json:"accessPort"`
	// AutoFirewall 为 true 时在本机防火墙（nftables / iptables / ip6tables 的 input 链）放行监听端口
	// （开启 HTTP/3 时还有同号 UDP 端口）；只放行监听成功的端口，绑定具体地址时只放行发往该地址的连接，
	// 只监听回环地址时不放行。监听停用、删除或启动失败时撤销。只对 Gately 所在主机的防火墙有效
	AutoFirewall bool `json:"autoFirewall"`
	// CountryMode 与 Countries 为监听级国家过滤（#221），取值同站点的国家过滤。在连接建立时、TLS 握手之前按来源地址判断，
	// 被拒绝的连接直接断开，不经过任何站点，也不计入入侵防护的握手失败与路径探测规则。
	// 经 PROXY 协议或可信代理接入的连接在读到请求后按访客真实地址判断，返回 403
	CountryMode string   `json:"countryMode"`
	Countries   []string `json:"countries"`
	// ECH 为 Encrypted Client Hello 设置：开启后访客可以加密 ClientHello 中的真实 SNI，见 ech.go
	// 请求中省略 ech 时沿用已保存的设置（旧脚本与旧版界面修改监听时不会丢失密钥）
	ECH   *ECHSettings `json:"ech,omitempty"`
	Sites []Site       `json:"sites"`
	// Default 在没有站点匹配时使用；未启用时返回 404
	Default Site   `json:"default"`
	Remark  string `json:"remark"`
}

// Settings 是模块级配置。
type Settings struct {
	Enable bool `json:"enable"`
	// TrustedProxies 为可信的 PROXY 协议来源（IP 或 CIDR）
	TrustedProxies []string `json:"trustedProxies"`
	// RealIPFrom 为可信代理（IP 或 CIDR，如 CDN / WAF 回源地址段）。原始对端（PROXY 协议处理后的地址）在其中时，
	// 按 RealIPHeaders 从请求头取得访客真实地址；为空表示不启用，一律以原始对端为客户端地址
	RealIPFrom []string `json:"realIPFrom"`
	// RealIPHeaders 为携带真实地址的请求头，按顺序查找，例如 CF-Connecting-IP、X-Forwarded-For、X-Real-IP
	RealIPHeaders []string `json:"realIPHeaders"`
	// RealPortHeader 为可信代理写入访客源端口的请求头（如 X-Real-Port），为空表示代理不提供端口。
	// 从请求头取得访客地址时，源端口只能来自这个头；取不到时端口未知，不向后端传递端口头
	RealPortHeader string `json:"realPortHeader"`
	// LogRequestHeaders 为额外写入访问日志结构化字段（req.<小写头名>）的请求头名称列表，默认为空；
	// 用于记录业务链路 ID、设备标识等非凭据头，禁止填写 Authorization、Cookie 等敏感头，见 logheaders.go
	LogRequestHeaders []string `json:"logRequestHeaders,omitempty"`
	// LANCIDRs 为全局额外视为内网的访客网段（IP 或 CIDR），例如 Tailscale、NetBird 等组网使用的 100.64.0.0/10。
	// 回环、私有与链路本地地址始终算内网；这里的网段同时作用于导航面板的内外网判断与站点准入的“局域网地址无需放行”
	LANCIDRs []string `json:"lanCidrs"`
	// AuthSecret 用于签名网页认证 Cookie，首次启动自动生成
	AuthSecret string `json:"authSecret"`
	// OAuthProviders 为自建的第三方登录配置
	OAuthProviders []OAuthProvider `json:"oauthProviders"`
	// OAuthCallbackBase 为接收第三方登录回调的站点地址（需由 Gately 的某个监听提供），例如 https://auth.example.com
	OAuthCallbackBase string `json:"oauthCallbackBase"`
	// AutoBanSeconds 为认证连续失败后自动封禁来源 IP 的秒数，0 表示不自动封禁
	AutoBanSeconds int `json:"autoBanSeconds"`
	// AuthUsers 为可在多个站点共用的认证用户，站点开启“使用共享用户”后生效
	AuthUsers []AuthUser `json:"authUsers"`
	// SSODomains 为共享用户登录态的 Cookie 域（如 example.com、example.org），设置后每个域及其子域名下的站点
	// 登录一次即可在该域内通用；各域互不嵌套，不同域之间的登录态与 Passkey 相互独立
	SSODomains []string `json:"ssoDomains"`
	// SSODomain 为早期版本的单个单点登录域，加载时并入 SSODomains 并清空，下次保存时从文件中去掉
	SSODomain string `json:"ssoDomain,omitempty"`
	// OIDC 为内置的 OIDC 身份提供方，把共享用户提供给支持 OpenID Connect 的应用登录
	OIDC OIDCSettings `json:"oidc"`
	// SelfServicePassword 为 true 时共享用户可在开启“使用共享用户”的站点与 OIDC 签发者域名上自助修改密码（认证路径下的 /password）
	SelfServicePassword bool `json:"selfServicePassword"`
	// PasskeyLogin 为 true 时共享用户可以注册 Passkey（认证路径下的 /passkey），并在登录页用 Passkey 登录；
	// 凭据 RP ID 为单点登录域（站点在该域下时）或站点域名，见 passkey.go
	PasskeyLogin bool `json:"passkeyLogin"`
	// PasskeyOnly 为 true 时共享用户只能用 Passkey 登录：登录页、基本认证与自助改密不再接受共享用户的密码，
	// 密码只用于在某个 RP ID 下注册第一个 Passkey。要求同时开启 PasskeyLogin；站点用户与第三方登录不受影响
	PasskeyOnly bool `json:"passkeyOnly"`
	// AuthMarkerKey 为认证标记密钥（至少 16 个字符），双层 Gately（外层只做 WAF、内层负责认证）两端填写相同的值：
	// 内层给受信任的已登录用户签发认证标记，外层开启信任后端 Gately 的认证标记的站点据此放行。留空不启用
	AuthMarkerKey string `json:"authMarkerKey"`
}

type fileConfig struct {
	Settings  Settings   `json:"settings"`
	Listeners []Listener `json:"listeners"`
	// IPLists 为订阅的 IP 列表，供站点访问控制引用
	IPLists []IPList `json:"ipLists"`
	// ErrorPages 为自定义错误页面库，供站点的错误页设置引用
	ErrorPages []ErrorPage `json:"errorPages"`
	// Maintenance 为维护计划，见 maintenance.go
	Maintenance []Maintenance `json:"maintenance"`
	// Visitors 为访客审计设置
	Visitors visitors.Settings `json:"visitors"`
	// Replay 为拓扑回放设置
	Replay ReplaySettings `json:"replay"`
	// Panels 为导航面板库，供导航面板类型的站点引用
	Panels []Panel `json:"panels"`
	// LoginPage 为网页认证页面（登录、修改密码、Passkey 管理）的外观，见 loginpage.go
	LoginPage LoginPage `json:"loginPage"`
}

func cleanList(in []string) []string {
	var out []string
	for _, v := range in {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// uniqueList 去除空白项与重复项，保持原有顺序。
func uniqueList(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range in {
		if v = strings.TrimSpace(v); v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// parsePrefixes 解析 IP 或 CIDR 列表。
func parsePrefixes(list []string) ([]netip.Prefix, error) {
	return iplist.ParsePrefixes(list)
}

// 全局内网网段允许的最短前缀：过宽的网段（如 0.0.0.0/0）会让所有访客都算内网，准入站点的局域网免放行随之失效
const (
	minLANBits4 = 8
	minLANBits6 = 16
)

// normalizeLANCIDRs 规范化全局内网网段：去空白去重，格式错误或网段过宽时报错。
func normalizeLANCIDRs(list []string) ([]string, []netip.Prefix, error) {
	list = uniqueList(list)
	ps, err := parsePrefixes(list)
	if err != nil {
		return nil, nil, err
	}
	for _, p := range ps {
		if (p.Addr().Is4() && p.Bits() < minLANBits4) || (p.Addr().Is6() && p.Bits() < minLANBits6) {
			return nil, nil, fmt.Errorf("内网网段 %s 范围过大，IPv4 前缀至少 /%d、IPv6 至少 /%d", p, minLANBits4, minLANBits6)
		}
	}
	return list, ps, nil
}

// assignSiteKeys 为没有 key 或 key 重复的站点分配新 key。站点的统计、连接与拓扑都按 key 关联，
// 插在列表中间的新站点（例如复制的站点）不能抢走后面已有站点的 key。
func (l *Listener) assignSiteKeys() {
	crud.AssignKeys(len(l.Sites), func(i int) *string { return &l.Sites[i].Key }, "s")
}

// dropShareLinks 清空全部站点（含默认站点）的分享链接。复制监听时使用：分享链接的令牌可绕过认证，
// 不应随副本扩散到新的端口上。
func (l *Listener) dropShareLinks() {
	for i := range l.Sites {
		l.Sites[i].ShareLinks = nil
	}
	l.Default.ShareLinks = nil
}

// Validate 校验监听器及其站点。
func (l *Listener) Validate() error {
	l.Name = strings.TrimSpace(l.Name)
	switch l.Network {
	case "":
		l.Network = "tcp"
	case "tcp", "tcp4", "tcp6":
	default:
		return fmt.Errorf("不支持的网络类型 %q", l.Network)
	}
	l.ListenIP = strings.Trim(strings.TrimSpace(l.ListenIP), "[]")
	if l.ListenIP != "" && net.ParseIP(l.ListenIP) == nil {
		return fmt.Errorf("监听地址 %q 无效", l.ListenIP)
	}
	if l.Port < 1 || l.Port > 65535 {
		return errors.New("监听端口无效")
	}
	if l.HTTP3 && !l.TLS {
		return errors.New("HTTP/3 需要同时开启 HTTPS")
	}
	switch l.PlainHTTP {
	case "", PlainHTTPRedirect, PlainHTTPServe:
	default:
		return fmt.Errorf("不支持的明文 HTTP 处理方式 %q", l.PlainHTTP)
	}
	// 未开启 HTTPS 时端口本来就是明文 HTTP，这个选项没有意义
	if !l.TLS {
		l.PlainHTTP = ""
	}
	if err := l.normalizeHTTPPort(); err != nil {
		return err
	}
	switch l.MinTLS {
	case "", "1.0", "1.1", "1.2", "1.3":
	default:
		return fmt.Errorf("不支持的 TLS 版本 %q", l.MinTLS)
	}
	l.AccessScheme = strings.ToLower(strings.TrimSpace(l.AccessScheme))
	switch l.AccessScheme {
	case "", "http", "https":
	default:
		return fmt.Errorf("不支持的访问协议 %q", l.AccessScheme)
	}
	if l.AccessPort < 0 || l.AccessPort > 65535 {
		return errors.New("访问端口无效")
	}
	codes, err := normalizeCountryFilter(l.CountryMode, l.Countries)
	if err != nil {
		return err
	}
	l.Countries = codes
	for i := range l.Sites {
		s := &l.Sites[i]
		if err := s.validate(false); err != nil {
			label := s.Name
			if label == "" && len(s.Domains) > 0 {
				label = s.Domains[0]
			}
			// 没有名称也没有域名（如漏填域名）时按序号称呼，避免出现“站点 : …”这样的空名前缀
			if label == "" {
				return fmt.Errorf("第 %d 个站点: %w", i+1, err)
			}
			return fmt.Errorf("站点 %s: %w", label, err)
		}
	}
	l.assignSiteKeys()
	if l.Default.Enable {
		if err := l.Default.validate(true); err != nil {
			return fmt.Errorf("默认站点: %w", err)
		}
	} else if err := l.Default.ErrorPage.validate(); err != nil {
		// 默认站点停用时其错误页设置仍用于未匹配任何站点的 404，单独校验
		return fmt.Errorf("默认站点: %w", err)
	}
	l.Default.Key = "default"
	// 默认站点固定排在最后，不参与分组（停用时不经过 validate，这里单独清空）
	l.Default.Group = ""
	return nil
}

// normalizeHTTPPort 校验额外 HTTP 端口并补全处理方式。
func (l *Listener) normalizeHTTPPort() error {
	if l.HTTPPort == 0 {
		l.HTTPPortMode = ""
		return nil
	}
	if l.HTTPPort < 0 || l.HTTPPort > 65535 {
		return errors.New("HTTP 端口无效")
	}
	if l.HTTPPort == l.Port {
		return errors.New("HTTP 端口不能与监听端口相同")
	}
	switch l.HTTPPortMode {
	case "":
		l.HTTPPortMode = PlainHTTPRedirect
	case PlainHTTPRedirect, PlainHTTPServe:
	default:
		return fmt.Errorf("不支持的 HTTP 端口处理方式 %q", l.HTTPPortMode)
	}
	// 主端口是 HTTP 时没有可跳转的 HTTPS 地址，额外端口只是同一组站点的另一个入口
	if !l.TLS {
		l.HTTPPortMode = PlainHTTPServe
	}
	return nil
}

// httpsPort 返回从额外 HTTP 端口跳转时使用的 HTTPS 端口：填写了访问端口（且访问协议不是 http）时用它，
// 例如经路由器把外网 443 映射到本机 8443；否则用监听端口。
func (l *Listener) httpsPort() int {
	if l.AccessPort > 0 && l.AccessScheme != "http" {
		return l.AccessPort
	}
	return l.Port
}

// splitDomains 把域名分成规范化后可用的域名与无法使用的原始写法，导入外部配置时用它跳过个别错误域名，
// 避免一个域名写错导致整个监听被跳过。
func splitDomains(in []string) (ok, bad []string) {
	for _, raw := range in {
		d, err := normalizeSiteDomain(raw)
		switch {
		case err != nil:
			bad = append(bad, strings.TrimSpace(raw))
		case d != "" && !slices.Contains(ok, d):
			ok = append(ok, d)
		}
	}
	return ok, bad
}

// normalizeSiteDomain 把站点域名规范化为请求 Host 的形式：小写、IPv6 不带方括号、国际化域名转 punycode。
// 域名后的 /* 与 / 表示该域名下的全部路径，与只写域名等价，去掉后再规范化（#220）；
// 其余带路径的写法报错并提示改用分路径后端或路径规则，带端口、@ 等永远匹配不上的写法同样报错。
func normalizeSiteDomain(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if host, rest, found := strings.Cut(s, "/"); found && host != "" && !strings.Contains(s, "://") {
		if rest != "" && rest != "*" {
			return "", fmt.Errorf("域名 %q 带有路径，站点域名只匹配主机名；按路径分流请用分路径后端，按路径限制访问请用路径规则", s)
		}
		s = host
	}
	d, ok := hostname.NormalizePattern(s)
	if !ok {
		return "", fmt.Errorf("域名 %q 格式错误", strings.TrimSpace(raw))
	}
	return d, nil
}

// fillDefaults 为站点中留空（零值）的参数补默认值，不做校验、不会失败。保存时由 validate 开头调用；
// 从配置文件加载时也调用，手工编辑或外部生成的配置缺这些字段时不会以零值运行
// （类型留空没有处理器、重定向或固定文本状态码 0 时 WriteHeader(0) panic 等）。
func (s *Site) fillDefaults() {
	if s.Type == "" {
		s.Type = TypeProxy
	}
	switch s.Type {
	case TypeRedirect:
		if s.RedirectCode == 0 {
			s.RedirectCode = 302
		}
	case TypeText:
		if s.StatusCode == 0 {
			s.StatusCode = 200
		}
		if s.ContentType == "" {
			s.ContentType = "text/plain; charset=utf-8"
		}
	}
	s.fillProxyDefaults()
}

// fillDefaults 为监听器及其全部站点中留空（零值）的参数补默认值，不做校验、不会失败，
// 从配置文件加载时调用。完整的 Validate 会检查静态目录是否存在、转换明文密码等，开机时挂载未就绪
// 就可能失败，不能为此停掉整个监听，所以加载时只补默认值，校验仍留给保存。
func (l *Listener) fillDefaults() {
	if l.Network == "" {
		l.Network = "tcp"
	}
	// 与 normalizeHTTPPort 一致：HTTPS 监听的额外 HTTP 端口默认跳转，HTTP 监听只能直接提供服务
	if l.HTTPPort > 0 && l.HTTPPortMode == "" {
		if l.TLS {
			l.HTTPPortMode = PlainHTTPRedirect
		} else {
			l.HTTPPortMode = PlainHTTPServe
		}
	}
	for i := range l.Sites {
		l.Sites[i].fillDefaults()
	}
	l.Default.fillDefaults()
}

// validateRedirect 校验重定向设置，站点类型与分路径规则（#237）共用；下面几个同理。
func (s *Site) validateRedirect() error {
	s.RedirectTo = strings.TrimSpace(s.RedirectTo)
	// 变量换成示例值后再检查，例如 https://{1}.example.com:{STUN_web_PORT}{path}{args}
	sample, err := expandVars(s.RedirectTo, sampleVar)
	if err != nil {
		return err
	}
	u, err := url.Parse(sample)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return errors.New("重定向地址需为完整 URL")
	}
	switch s.RedirectCode {
	case 301, 302, 307, 308:
		return nil
	}
	return errors.New("重定向状态码只能是 301/302/307/308")
}

func (s *Site) validateStatic() error {
	if !filepath.IsAbs(s.Root) {
		return errors.New("静态文件目录需为绝对路径")
	}
	if err := checkStaticRoot(s.Root); err != nil {
		return err
	}
	s.NotFoundPage = strings.TrimSpace(s.NotFoundPage)
	if strings.Contains(s.NotFoundPage, "..") {
		return errors.New("404 页面需为站点目录内的相对路径")
	}
	return nil
}

func (s *Site) validatePanelRef() error {
	// 引用的面板是否存在由 checkPanelRefsLocked 检查
	s.Panel = strings.TrimSpace(s.Panel)
	if s.Panel == "" {
		return errors.New("请选择导航面板")
	}
	return nil
}

func (s *Site) validateText() error {
	if s.StatusCode < 100 || s.StatusCode > 599 {
		return errors.New("状态码无效")
	}
	return nil
}

func (s *Site) validate(isDefault bool) error {
	s.Name = strings.TrimSpace(s.Name)
	s.fillDefaults()
	if isDefault {
		s.Group = ""
	}
	if err := crud.NormalizeGroup(&s.Group); err != nil {
		return err
	}
	var domains []string
	for _, raw := range s.Domains {
		d, err := normalizeSiteDomain(raw)
		if err != nil {
			return err
		}
		if d == "" || slices.Contains(domains, d) {
			continue
		}
		domains = append(domains, d)
	}
	s.Domains = domains
	// 断开连接站点不产生错误页，界面也不显示错误页设置；从其他类型切换过来时清掉，
	// 以免看不见的自定义页面引用挡住页面删除。默认站点的设置还用于未匹配站点的 404，保留。
	// 固定文本站点在请求域名非法（400）或变量暂时无法展开（503）时输出错误页，设置保留（#178）
	if !isDefault && s.Type == TypeClose {
		s.ErrorPage = ErrorPageOptions{}
	}
	if !isDefault && len(s.Domains) == 0 {
		return errors.New("至少填写一个域名")
	}
	switch s.Type {
	case TypeProxy:
		s.Targets = cleanList(s.Targets)
		if len(s.Targets) == 0 {
			return errors.New("请填写后端地址")
		}
		for _, t := range s.Targets {
			if _, err := parseUpstream(t); err != nil {
				return err
			}
		}
	case TypeRedirect:
		if err := s.validateRedirect(); err != nil {
			return err
		}
	case TypeStatic:
		if err := s.validateStatic(); err != nil {
			return err
		}
	case TypePanel:
		if err := s.validatePanelRef(); err != nil {
			return err
		}
	case TypeText:
		if err := s.validateText(); err != nil {
			return err
		}
	case TypeClose:
		// 断开连接的站点不经过认证、访问控制、重写与请求头等处理，其余设置都不生效，不再校验，
		// 以免从其他类型切换过来时被已不显示的设置拦住
		return nil
	default:
		return fmt.Errorf("未知的站点类型 %q", s.Type)
	}
	s.Users = cleanList(s.Users)
	s.OAuthUsers = cleanList(s.OAuthUsers)
	if s.BasicAuth && len(s.Users) == 0 && !s.SharedUsers {
		return errors.New("启用基本认证时至少添加一个用户")
	}
	if s.WebAuth && len(s.Users) == 0 && len(s.OAuthUsers) == 0 && !s.SharedUsers {
		return errors.New("启用网页认证时至少添加一个用户或第三方登录身份")
	}
	if err := thirdauth.ValidateEntries(s.OAuthUsers); err != nil {
		return err
	}
	if err := s.ForwardAuth.validate(); err != nil {
		return err
	}
	if s.ForwardAuth.URL != "" && (s.BasicAuth || s.WebAuth) {
		return errors.New("转发认证不能与基本认证、网页认证同时启用")
	}
	if err := s.validateLocations(); err != nil {
		return err
	}
	if err := s.PreFilter.normalizeAndValidate(); err != nil {
		return err
	}
	if err := s.validateUserRoutes(); err != nil {
		return err
	}
	for _, u := range s.Users {
		if name, _, ok := strings.Cut(u, ":"); !ok || name == "" {
			return fmt.Errorf("用户格式应为 用户名:密码，实际 %q", u)
		}
	}
	// 明文密码转为 bcrypt 哈希保存（存量明文在这里随所在监听的下一次保存转换）
	users, err := hashSiteUsers(s.Users)
	if err != nil {
		return err
	}
	s.Users = users
	switch s.IPMode {
	case IPModeOff, IPModeWhitelist, IPModeBlacklist:
	default:
		return fmt.Errorf("未知的访问控制模式 %q", s.IPMode)
	}
	if _, err := parsePrefixes(s.IPList); err != nil {
		return err
	}
	s.IPSets = uniqueList(s.IPSets)
	s.IPDenyList = cleanList(s.IPDenyList)
	if _, err := parsePrefixes(s.IPDenyList); err != nil {
		return err
	}
	s.IPDenySets = uniqueList(s.IPDenySets)
	if err := validateHeaderLines(append(append([]string{}, s.RequestHeaders...), s.ResponseHeaders...)); err != nil {
		return err
	}
	if err := s.ClientTimeouts.validate(); err != nil {
		return err
	}
	if err := s.validateProxyExtras(); err != nil {
		return err
	}
	s.LoginStyle = strings.TrimSpace(s.LoginStyle)
	if err := validateSiteLoginStyle(s.LoginStyle); err != nil {
		return err
	}
	if err := s.ErrorPage.validate(); err != nil {
		return err
	}
	if err := s.validateSiteFiles(); err != nil {
		return err
	}
	if err := s.validateKnock(isDefault); err != nil {
		return err
	}
	return s.validateAccess()
}

// validateHeaderLines 校验 "Key: Value" 形式的请求头 / 响应头。
// 名称或值含非法字符时 Go 的 Transport 会拒绝整个请求（站点每次都返回 502），所以保存时就要拦下。
func validateHeaderLines(list []string) error {
	for _, h := range list {
		k, v, ok := strings.Cut(h, ":")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !ok || k == "" {
			return fmt.Errorf("请求头格式应为 Key: Value，实际 %q", h)
		}
		if !httpguts.ValidHeaderFieldName(k) {
			return fmt.Errorf("请求头名称 %q 含有非法字符", k)
		}
		if !httpguts.ValidHeaderFieldValue(v) {
			return fmt.Errorf("请求头 %s 的值含有非法字符", k)
		}
	}
	return nil
}

// ownedDomain 判断站点域名规则匹配到的域名是否都归管理员所有：最后一段固定的规则（精确域名、*.example.com、
// audiobook.*.example.com、a.api-*.example.com）只匹配管理员域名下的名字；* 与末尾段含 * 的规则（audiobook.*）
// 会匹配任何人都能注册的域名（audiobook.attacker.com），不能用来认定来源属于本站点（第三方登录回跳、跨域来源）。
func ownedDomain(rule string) bool {
	last := rule[strings.LastIndexByte(rule, '.')+1:]
	return rule != "" && !strings.Contains(last, "*")
}

// matchDomain 判断 host 是否匹配规则。返回匹配优先级：精确 3、通配 2、全部 1，不匹配 0。
func matchDomain(rule, host string) int {
	switch {
	case rule == host:
		return 3
	case rule == "*":
		return 1
	}
	if _, ok := hostname.CapturePattern(rule, host); ok {
		return 2
	}
	return 0
}

// portsOverlap 判断两个监听的地址能否同时绑定同一端口号：tcp4 与 tcp6 互不冲突（tcp6 只监听 IPv6），
// 其余情况下监听地址相同、或任一方监听全部地址（留空、0.0.0.0、::）即冲突。
func portsOverlap(a, b *Listener) bool {
	if (a.Network == "tcp4" && b.Network == "tcp6") || (a.Network == "tcp6" && b.Network == "tcp4") {
		return false
	}
	wild := func(ip string) bool { return ip == "" || ip == "0.0.0.0" || ip == "::" }
	return a.ListenIP == b.ListenIP || wild(a.ListenIP) || wild(b.ListenIP)
}

// checkHTTPPortConflict 检查监听 l 的额外 HTTP 端口与其他已启用监听的端口（主端口或额外 HTTP 端口）是否冲突，
// 以及其他监听的额外 HTTP 端口是否占用了 l 的主端口。冲突时谁先启动谁占用端口，结果取决于启动顺序，因此保存时拒绝。
// 主端口之间的重复沿用原有行为，不在这里检查。l 未启用时不检查。
func checkHTTPPortConflict(l *Listener, others []Listener) error {
	if !l.Enable {
		return nil
	}
	for i := range others {
		o := &others[i]
		if o.Key == l.Key || !o.Enable || !portsOverlap(l, o) {
			continue
		}
		name := o.Name
		if name == "" {
			name = ":" + strconv.Itoa(o.Port)
		}
		if l.HTTPPort > 0 && (l.HTTPPort == o.Port || l.HTTPPort == o.HTTPPort) {
			return fmt.Errorf("HTTP 端口 %d 已被监听「%s」使用", l.HTTPPort, name)
		}
		if o.HTTPPort > 0 && o.HTTPPort == l.Port {
			return fmt.Errorf("端口 %d 已被监听「%s」用作 HTTP 端口", l.Port, name)
		}
	}
	return nil
}

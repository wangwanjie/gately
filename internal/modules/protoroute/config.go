package protoroute

import (
	"fmt"
	"net"
	"net/textproto"
	"slices"
	"strings"

	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/hostname"
	"github.com/wangwanjie/gately/internal/iplist"
	"github.com/wangwanjie/gately/internal/knockgate"
	"github.com/wangwanjie/gately/internal/l4proxy"
	"github.com/wangwanjie/gately/internal/proxyx"
)

// 支持的监听协议：只处理 TCP，tcp 为双栈，tcp4 仅 IPv4，tcp6 仅 IPv6。
var validProtocols = map[string]bool{"tcp": true, "tcp4": true, "tcp6": true}

// 识别超时的取值范围（秒），0 表示使用默认值。
const (
	minSniffTimeout = 0.1
	maxSniffTimeout = 60
)

// Rule 是一条协议分流规则：在监听端口上预读客户端最先发送的数据，识别协议（TLS 再看 SNI 与 ALPN，HTTP 再看 Host）后，
// 按路由把整条连接透传到对应后端，不解密、不终止任何协议。作用相当于 haproxy 的 req_ssl_sni 规则加上 sslh。
type Rule struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Enable bool   `json:"enable"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group         string   `json:"group"`
	Protocols     []string `json:"protocols"`
	ListenAddress string   `json:"listenAddress"`
	ListenPorts   string   `json:"listenPorts"`
	// AutoFirewall 为 true 时在本机防火墙（nftables / iptables / ip6tables 的 input 链）放行监听成功的端口，
	// 连续端口合并为一条规则，绑定具体地址时只放行发往该地址的连接，只监听回环地址时不放行；规则停止时撤销
	AutoFirewall bool `json:"autoFirewall"`
	// Routes 是按顺序展示的路由表，匹配优先级见 router.go
	Routes []Route `json:"routes"`
	// TargetAddresses、TargetPorts、ProxyProtocol 是默认目标：未命中路由或无法识别协议时使用，地址留空表示直接断开
	TargetAddresses []string `json:"targetAddresses"`
	TargetPorts     string   `json:"targetPorts"`
	ProxyProtocol   string   `json:"proxyProtocol"`
	// TargetWeb 为默认目标的另一种写法：本机 Web 服务监听的 key，连接经进程内通道直接交给它（见 internal/inproc），
	// 不经回环套接字，也不需要 PROXY 协议，Web 服务看到的对端就是访客地址。与目标地址、目标端口、PROXY 协议互斥
	TargetWeb string `json:"targetWeb,omitempty"`
	// UpstreamProxy 为连接各路由与默认目标时使用的出站代理：留空直连；update 使用全局设置中的更新代理；
	// 也可填 http://、https://、socks5://（socks5h://）开头的代理地址，可带 用户名:密码@，目标域名由代理解析
	UpstreamProxy string `json:"upstreamProxy,omitempty"`
	// SniffTimeout 是等待客户端发来可识别数据的秒数，可带小数（最短 0.1 秒），0 表示默认 5 秒。
	// 超时仍未收到任何数据的连接交给「等待超时」路由，因此它也是 VNC 等服务端先发送数据的协议的连接延迟；
	// 客户端先发送数据的协议通常在握手后几毫秒内就发出首包，有等待超时路由时可调到 0.3～1 秒
	SniffTimeout float64 `json:"sniffTimeout"`
	// MaxConnections 是该规则每个端口的最大并发连接数，0 表示使用全局默认值
	MaxConnections int `json:"maxConnections"`
	// MaxConnsPerSource 是每个端口上单个来源（IPv4 地址、IPv6 /64）的最大并发连接数，0 表示使用全局默认值
	MaxConnsPerSource int `json:"maxConnsPerSource"`
	// Access 为来源 IP 访问控制（白名单 / 黑名单），在识别协议之前判断；封禁表中的地址无论何种模式都会被拒绝
	iplist.Access
	Remark string `json:"remark"`
}

// Route 是分流规则中的一条路由，作用相当于 haproxy 的一个 backend。
type Route struct {
	Name string `json:"name"`
	// Disabled 为 true 时路由临时停用：配置保留，但不参与匹配，命中它的连接按其他路由或默认目标处理。
	// 缺省为启用，旧配置与不带该字段的 API 请求都视为启用
	Disabled bool `json:"disabled,omitempty"`
	// Protocol 为路由匹配的协议（tls、http、ssh、rdp、socks、openvpn、xmpp、mqtt、postgresql、timeout），空按 tls 处理
	Protocol string `json:"protocol"`
	// Domains 仅 TLS（匹配 SNI）与 HTTP（匹配 Host）路由使用：精确域名、*.example.com 通配（匹配任意层级子域名）
	// 或 *（匹配所有携带域名的连接），不区分大小写；留空匹配该协议的全部连接
	Domains []string `json:"domains"`
	// ALPN 仅 TLS 路由使用：客户端声明的 ALPN 含其中任一项时才匹配，例如 h2、http/1.1、acme-tls/1、postgresql；留空不限
	ALPN []string `json:"alpn"`
	// Headers 仅 HTTP 路由使用：请求头条件，全部满足时才命中这条路由（例如 User-Agent 含 curl）；留空不限。
	// 同一域名下带请求头条件的路由先于不带条件的路由，按路由表中的先后顺序依次判断，第一条全部满足的路由命中
	Headers         []HeaderMatch `json:"headers,omitempty"`
	TargetAddresses []string      `json:"targetAddresses"`
	// TargetPort 为目标端口，0 表示与监听端口相同
	TargetPort int `json:"targetPort"`
	// ProxyProtocol 为发给该目标的 PROXY 协议版本（v1/v2），空为不发送
	ProxyProtocol string `json:"proxyProtocol"`
	// TargetWeb 为本机 Web 服务监听的 key：连接经进程内通道直接交给该监听（见 Rule.TargetWeb），
	// 与目标地址、目标端口、PROXY 协议互斥
	TargetWeb string `json:"targetWeb,omitempty"`
	// Knock 为端口敲门规则 key：非空时只有持有该规则有效敲门授权的来源地址才能使用这条路由，其余连接直接断开。
	// 敲门路由（协议 spa）不能设置
	Knock string `json:"knock,omitempty"`
}

// HeaderMatch 是 HTTP 路由的一项请求头条件：请求头 Name 的值与 Value 匹配。
// Value 不区分大小写，其中的 * 匹配任意长度的任意字符（含空），没有 * 时要求整体相等；单独的 * 表示只要带有该请求头。
// 请求头由客户端自行填写，只适合区分客户端类型，不能当作身份认证。
type HeaderMatch struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Settings 是模块级配置。
type Settings struct {
	Enable                bool `json:"enable"`
	DefaultMaxConnections int  `json:"defaultMaxConnections"`
	// DefaultMaxConnsPerSource 是单个来源（IPv4 地址、IPv6 /64）的默认最大并发连接数，0 表示取所在端口最大连接数的一半；
	// 回环与内网来源不受此限制。只连接不发送数据的连接由识别超时处理，不另设超时
	DefaultMaxConnsPerSource int `json:"defaultMaxConnsPerSource"`
	// PerSourceExempt 为不受单来源上限约束的来源（IP 或 CIDR），例如把所有访客汇聚成同一个来源的公网中转或前置代理；
	// 回环与内网来源本来就不受限制，不必填写
	PerSourceExempt []string `json:"perSourceExempt"`
	// DialTimeout 是连接目标的超时（秒）
	DialTimeout int `json:"dialTimeout"`
}

// fileConfig 是 protoroute.json 的结构。
type fileConfig struct {
	Settings Settings `json:"settings"`
	Rules    []Rule   `json:"rules"`
}

func defaultSettings() Settings {
	return Settings{Enable: true, DefaultMaxConnections: 256, DialTimeout: 5}
}

// normalize 填充缺省值，保证运行时不出现 0 值导致的异常行为。
func (s *Settings) normalize() {
	d := defaultSettings()
	if s.DefaultMaxConnections <= 0 {
		s.DefaultMaxConnections = d.DefaultMaxConnections
	}
	if s.DialTimeout <= 0 {
		s.DialTimeout = d.DialTimeout
	}
	if s.DefaultMaxConnsPerSource < 0 {
		s.DefaultMaxConnsPerSource = 0
	}
	s.PerSourceExempt = cleanExempt(s.PerSourceExempt)
}

// cleanExempt 去掉单来源豁免列表中的空白与重复项，保持原有顺序。
func cleanExempt(list []string) []string {
	var out []string
	for _, v := range list {
		v = strings.TrimSpace(v)
		if v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// validate 校验全局设置中用户填写的内容。
func (s *Settings) validate() error {
	// 逐项校验，报错时指出是哪一项
	for _, v := range s.PerSourceExempt {
		if _, err := l4proxy.ParseExempt([]string{v}); err != nil {
			return fmt.Errorf("不受单来源限制的来源 %q 不是 IP 或 CIDR", v)
		}
	}
	return nil
}

// Validate 校验规则，并规范化协议、域名、ALPN 与地址。
func (r *Rule) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	if err := crud.NormalizeGroup(&r.Group); err != nil {
		return err
	}
	r.ListenAddress = strings.Trim(strings.TrimSpace(r.ListenAddress), "[]")
	if len(r.Protocols) == 0 {
		return fmt.Errorf("至少选择一种协议")
	}
	seen := map[string]bool{}
	for _, p := range r.Protocols {
		if !validProtocols[p] {
			return fmt.Errorf("协议分流仅支持 TCP，不支持 %q", p)
		}
		if seen[p] {
			return fmt.Errorf("协议 %q 重复", p)
		}
		seen[p] = true
	}
	if r.ListenAddress != "" && net.ParseIP(r.ListenAddress) == nil {
		return fmt.Errorf("监听地址 %q 不是有效 IP", r.ListenAddress)
	}
	r.TargetWeb = strings.TrimSpace(r.TargetWeb)
	if r.TargetWeb != "" && (len(l4proxy.CleanTargets(r.TargetAddresses)) > 0 || strings.TrimSpace(r.TargetPorts) != "" || r.ProxyProtocol != "") {
		return fmt.Errorf("默认目标选择本机 Web 监听时，不能再填写目标地址、目标端口或 PROXY 协议")
	}
	// 目标地址写成「主机:端口」时把端口拆到目标端口；与已填的目标端口冲突时拒绝
	targets, port, err := l4proxy.SplitTargets(r.TargetAddresses)
	if err != nil {
		return err
	}
	if r.TargetPorts, err = l4proxy.MergeTargetPorts(r.TargetPorts, port); err != nil {
		return err
	}
	r.TargetAddresses = targets
	if _, err := l4proxy.MapPorts(r.ListenPorts, r.TargetPorts); err != nil {
		return err
	}
	if err := l4proxy.ValidateProxyProtocol(r.ProxyProtocol); err != nil {
		return err
	}
	var perr error
	if r.UpstreamProxy, perr = proxyx.Prepare(r.UpstreamProxy); perr != nil {
		return perr
	}
	if r.SniffTimeout != 0 && (r.SniffTimeout < minSniffTimeout || r.SniffTimeout > maxSniffTimeout) {
		return fmt.Errorf("识别超时需为 0（使用默认 5 秒）或 %g～%d 秒", minSniffTimeout, maxSniffTimeout)
	}
	if r.MaxConnections < 0 || r.MaxConnsPerSource < 0 {
		return fmt.Errorf("连接数不能为负数")
	}
	if len(r.Routes) == 0 && len(r.TargetAddresses) == 0 && r.TargetWeb == "" {
		return fmt.Errorf("至少添加一条路由或填写默认目标")
	}
	if err := r.Access.Normalize(); err != nil {
		return err
	}
	return r.validateRoutes()
}

// validateRoutes 校验路由表，并规范化协议、域名与 ALPN。
func (r *Rule) validateRoutes() error {
	// 同一协议下同一域名（以及同一 ALPN）只能属于一条路由，否则命中结果取决于书写顺序，容易配错
	type owners struct {
		generic string
		alpn    map[string]string
		// headers 为带请求头条件的路由：条件集合相同的路由永远只有先出现的一条会命中
		headers map[string]string
	}
	domainOwner := map[string]*owners{}
	protoOwner := map[string]string{}
	for i := range r.Routes {
		rt := &r.Routes[i]
		rt.Name = strings.TrimSpace(rt.Name)
		label := rt.Name
		if label == "" {
			label = fmt.Sprintf("第 %d 条路由", i+1)
		}
		rt.Protocol = strings.ToLower(strings.TrimSpace(rt.Protocol))
		if rt.Protocol == "" {
			rt.Protocol = ProtoTLS
		}
		if !routeProtocols[rt.Protocol] {
			return fmt.Errorf("%s: 不支持的协议 %q", label, rt.Protocol)
		}
		domains, err := cleanRouteDomains(rt.Domains)
		if err != nil {
			return fmt.Errorf("%s: %v", label, err)
		}
		alpn, err := cleanALPN(rt.ALPN)
		if err != nil {
			return fmt.Errorf("%s: %v", label, err)
		}
		headers, err := cleanHeaders(rt.Headers)
		if err != nil {
			return fmt.Errorf("%s: %v", label, err)
		}
		if rt.Protocol != ProtoHTTP && len(headers) > 0 {
			return fmt.Errorf("%s: 只有 HTTP 路由可以填写请求头条件", label)
		}
		rt.Headers = headers
		if !protocolUsesDomains(rt.Protocol) && len(domains) > 0 {
			return fmt.Errorf("%s: 只有 TLS、HTTP 与 Minecraft 路由可以填写域名", label)
		}
		if rt.Protocol != ProtoTLS && len(alpn) > 0 {
			return fmt.Errorf("%s: 只有 TLS 路由可以填写 ALPN", label)
		}
		rt.Domains = domains
		rt.ALPN = alpn

		// 停用的路由不参与匹配，因此不参与冲突检查：同一域名或协议可以保留一条启用、若干条停用的备选路由，
		// 切换时只改开关；内容仍照常校验，重新启用时不会因格式问题保存失败
		if !rt.Disabled && protocolUsesDomains(rt.Protocol) {
			keys := domains
			if len(keys) == 0 {
				keys = []string{""}
			}
			for _, d := range keys {
				o := domainOwner[rt.Protocol+" "+d]
				if o == nil {
					o = &owners{alpn: map[string]string{}, headers: map[string]string{}}
					domainOwner[rt.Protocol+" "+d] = o
				}
				if len(headers) > 0 {
					hk := headersKey(headers)
					if prev, ok := o.headers[hk]; ok {
						return headerConflictError(d, prev, label)
					}
					o.headers[hk] = label
					continue
				}
				if len(alpn) == 0 {
					if o.generic != "" {
						return conflictError(d, "", o.generic, label)
					}
					o.generic = label
					continue
				}
				for _, p := range alpn {
					if prev, ok := o.alpn[p]; ok {
						return conflictError(d, p, prev, label)
					}
					o.alpn[p] = label
				}
			}
		} else if !rt.Disabled {
			if prev, ok := protoOwner[rt.Protocol]; ok {
				return fmt.Errorf("%s 与 %s 匹配同一协议，每种协议只能有一条路由", prev, label)
			}
			protoOwner[rt.Protocol] = label
		}

		rt.Knock = strings.TrimSpace(rt.Knock)
		if rt.Protocol == ProtoSPA {
			// 敲门报文交给端口敲门模块处理，不转发，没有目标
			if len(l4proxy.CleanTargets(rt.TargetAddresses)) > 0 || rt.TargetPort != 0 || rt.ProxyProtocol != "" {
				return fmt.Errorf("%s: 敲门路由把报文交给端口敲门模块处理，不能填写目标", label)
			}
			if rt.Knock != "" {
				return fmt.Errorf("%s: 敲门路由本身不能要求敲门", label)
			}
			rt.TargetAddresses = []string{}
			// 敲门路由不转发，接口误带的本机 Web 监听同样清空，不留在配置里
			rt.TargetWeb = ""
			continue
		}
		rt.TargetWeb = strings.TrimSpace(rt.TargetWeb)
		if rt.TargetWeb != "" {
			if len(l4proxy.CleanTargets(rt.TargetAddresses)) > 0 || rt.TargetPort != 0 || rt.ProxyProtocol != "" {
				return fmt.Errorf("%s: 选择本机 Web 监听时，不能再填写目标地址、目标端口或 PROXY 协议", label)
			}
			rt.TargetAddresses = []string{}
			continue
		}
		targets, port, err := l4proxy.SplitTargets(rt.TargetAddresses)
		if err != nil {
			return fmt.Errorf("%s: %v", label, err)
		}
		rt.TargetAddresses = targets
		if len(rt.TargetAddresses) == 0 {
			return fmt.Errorf("%s: 至少填写一个目标地址", label)
		}
		if rt.TargetPort < 0 || rt.TargetPort > 65535 {
			return fmt.Errorf("%s: 无效端口 %d", label, rt.TargetPort)
		}
		if rt.TargetPort, err = l4proxy.MergeTargetPort(rt.TargetPort, port); err != nil {
			return fmt.Errorf("%s: %v", label, err)
		}
		if err := l4proxy.ValidateProxyProtocol(rt.ProxyProtocol); err != nil {
			return fmt.Errorf("%s: %v", label, err)
		}
	}
	return nil
}

// targetProblems 返回已保存的默认目标与启用路由里连不上的目标写法（旧版本保存的「主机:端口」等）。
func (r *Rule) targetProblems() []string {
	out := l4proxy.TargetProblems(r.TargetAddresses)
	for i, rt := range r.Routes {
		if rt.Disabled || rt.Protocol == ProtoSPA {
			continue
		}
		label := rt.Name
		if label == "" {
			label = fmt.Sprintf("第 %d 条路由", i+1)
		}
		for _, p := range l4proxy.TargetProblems(rt.TargetAddresses) {
			out = append(out, label+": "+p)
		}
	}
	return out
}

// hasSPARoute 判断规则是否有启用的敲门路由。
func (r *Rule) hasSPARoute() bool {
	for _, rt := range r.Routes {
		if !rt.Disabled && rt.Protocol == ProtoSPA {
			return true
		}
	}
	return false
}

// checkKnocks 检查规则与各路由引用的敲门规则都存在、启用的敲门路由端口没有被敲门防火墙拦截，供保存规则时持锁调用。
func (r *Rule) checkKnocks() error {
	if err := r.Access.CheckSets(); err != nil {
		return err
	}
	if r.Enable {
		if err := r.checkSPAPorts(); err != nil {
			return err
		}
	}
	for i, rt := range r.Routes {
		if rt.Knock == "" {
			continue
		}
		if _, ok := knockgate.Default.RuleName(rt.Knock); !ok {
			label := rt.Name
			if label == "" {
				label = fmt.Sprintf("第 %d 条路由", i+1)
			}
			return fmt.Errorf("%s: 引用的敲门规则 %q 不存在", label, rt.Knock)
		}
	}
	return nil
}

// checkSPAPorts 检查带敲门路由的规则的监听端口没有被端口敲门在防火墙中拦截：拦截后 TCP 敲门报文无法送达。
func (r *Rule) checkSPAPorts() error {
	if !r.hasSPARoute() {
		return nil
	}
	ports, err := l4proxy.ParsePorts(r.ListenPorts)
	if err != nil {
		return nil
	}
	for _, p := range ports {
		if knockgate.Default.Protected("tcp", p) {
			return fmt.Errorf("TCP %d 在端口敲门的防火墙拦截中，经该端口发来的敲门报文会被丢弃，请先在端口敲门规则中取消拦截", p)
		}
	}
	return nil
}

// conflictError 描述两条路由匹配相同域名（与 ALPN）的冲突；domain 为空表示两条路由都未填写域名。
func conflictError(domain, alpn, prev, label string) error {
	switch {
	case domain != "" && alpn == "":
		return fmt.Errorf("域名 %s 同时出现在 %s 与 %s", domain, prev, label)
	case domain != "":
		return fmt.Errorf("域名 %s 的 ALPN %s 同时出现在 %s 与 %s", domain, alpn, prev, label)
	case alpn == "":
		return fmt.Errorf("%s 与 %s 都未填写域名，同一协议只能有一条", prev, label)
	}
	return fmt.Errorf("ALPN %s 同时出现在 %s 与 %s", alpn, prev, label)
}

// cleanRouteDomains 规范化并校验路由的域名，丢弃空项与重复项。
// 域名统一为 SNI / Host 中的形式：小写、IPv6 不带方括号、国际化域名转 punycode；带端口、路径等写法报错。
func cleanRouteDomains(in []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, raw := range in {
		d, ok := hostname.Normalize(raw, true)
		if !ok {
			return nil, fmt.Errorf("域名 %q 格式无效，支持 example.com、*.example.com 或 *", strings.TrimSpace(raw))
		}
		if d == "" || seen[d] {
			continue
		}
		seen[d] = true
		out = append(out, d)
	}
	return out, nil
}

// 请求头条件的上限：每条路由的条件数、值的长度与 * 的个数，保证每个连接的匹配开销有界
const (
	maxRouteHeaders       = 4
	maxHeaderPatternLen   = 128
	maxHeaderPatternStars = 4
)

// cleanHeaders 规范化并校验路由的请求头条件：名称为 RFC 7230 的 token（统一成 User-Agent 这样的写法），
// 值不能为空，丢弃重复项。Host 请使用域名匹配，这里不接受。
func cleanHeaders(in []HeaderMatch) ([]HeaderMatch, error) {
	var out []HeaderMatch
	seen := map[string]bool{}
	for _, h := range in {
		name := strings.TrimSpace(h.Name)
		value := strings.TrimSpace(h.Value)
		if name == "" && value == "" {
			continue
		}
		if name == "" || len(name) > 64 || !validHeaderName(name) {
			return nil, fmt.Errorf("请求头名称 %q 格式无效", name)
		}
		name = textproto.CanonicalMIMEHeaderKey(name)
		if strings.EqualFold(name, "host") {
			return nil, fmt.Errorf("Host 请使用域名匹配，不能作为请求头条件")
		}
		if value == "" {
			return nil, fmt.Errorf("请求头 %s 的匹配值不能为空，只要求带有该请求头时填 *", name)
		}
		if len(value) > maxHeaderPatternLen {
			return nil, fmt.Errorf("请求头 %s 的匹配值最长 %d 个字符", name, maxHeaderPatternLen)
		}
		if strings.Count(value, "*") > maxHeaderPatternStars {
			return nil, fmt.Errorf("请求头 %s 的匹配值最多包含 %d 个 *", name, maxHeaderPatternStars)
		}
		for i := 0; i < len(value); i++ {
			if c := value[i]; c < 0x20 || c == 0x7f {
				return nil, fmt.Errorf("请求头 %s 的匹配值含有控制字符", name)
			}
		}
		k := strings.ToLower(name) + ":" + strings.ToLower(value)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, HeaderMatch{Name: name, Value: value})
	}
	if len(out) > maxRouteHeaders {
		return nil, fmt.Errorf("每条路由最多 %d 个请求头条件", maxRouteHeaders)
	}
	return out, nil
}

// validHeaderName 判断是否为合法的请求头名称（token：字母、数字与 !#$%&'*+-.^_`|~）。
func validHeaderName(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0:
		default:
			return false
		}
	}
	return s != ""
}

// headersKey 返回请求头条件集合的标识，与书写顺序、大小写无关。
func headersKey(hs []HeaderMatch) string {
	keys := make([]string, 0, len(hs))
	for _, h := range hs {
		keys = append(keys, strings.ToLower(h.Name)+":"+strings.ToLower(h.Value))
	}
	slices.Sort(keys)
	return strings.Join(keys, "\n")
}

// headerConflictError 描述两条路由的域名与请求头条件完全相同的冲突。
func headerConflictError(domain, prev, label string) error {
	if domain == "" {
		return fmt.Errorf("%s 与 %s 的请求头条件相同且都未填写域名，后一条永远不会命中", prev, label)
	}
	return fmt.Errorf("域名 %s 下 %s 与 %s 的请求头条件相同，后一条永远不会命中", domain, prev, label)
}

// cleanALPN 去掉 ALPN 两侧的空白并丢弃空项与重复项。ALPN 区分大小写，按原样比较。
func cleanALPN(in []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, p := range in {
		p = strings.TrimSpace(p)
		if p == "" || seen[p] {
			continue
		}
		if len(p) > 255 || strings.ContainsAny(p, " ,") {
			return nil, fmt.Errorf("ALPN %q 格式无效", p)
		}
		seen[p] = true
		out = append(out, p)
	}
	return out, nil
}

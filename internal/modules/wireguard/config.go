package wireguard

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"strconv"
	"strings"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// 设计要点：
//
//   - 一个实例对应一个 WireGuard 网卡。服务端与客户端没有本质区别：服务端监听固定端口、对端不填地址；
//     客户端填写对端地址（Endpoint）并通常开启保活。同一实例可以同时有两种对端。
//   - Linux 上优先创建内核 WireGuard 网卡（只需 NET_ADMIN，Docker 默认部署即可）；内核不支持时回退到内嵌的
//     wireguard-go（需要 /dev/net/tun）。macOS 只有用户态。两种方式都经 wgctrl 读写配置与状态，
//     用户态实现会在 /var/run/wireguard 下打开与 wireguard-go 相同的控制套接字，宿主机上的 wg show 也能看到。
//   - Gately 只删除自己创建的网卡（记录在配置目录 wireguard/links.json），同名网卡已存在且不是 Gately 创建的时报错，
//     不会误删系统里已有的 wg0（例如 OpenWrt 用 UCI 配置的接口）。
//   - 按对端的 AllowedIPs 添加路由，但不添加默认路由（0.0.0.0/0、::/0）：接管默认路由会让本机（包括管理界面）
//     的流量全部进入隧道，需要策略路由，超出本模块的范围；导出给客户端的配置可以使用默认路由。

// 驱动选择
const (
	DriverAuto      = "auto"
	DriverKernel    = "kernel"
	DriverUserspace = "userspace"
)

// 默认值
const (
	defaultMTU = 1420
	// defaultClientKeepalive 是导出给对端的配置中的保活间隔：对端多在 NAT 之后，需要定期发包保持映射
	defaultClientKeepalive = 25
)

// 数量上限，防止超长配置
const (
	maxPeers     = 1024
	maxPrefixes  = 256
	maxAddresses = 16
	maxDNS       = 8
)

// Peer 是一个对端。
type Peer struct {
	// Name 为对端名称，只用于展示与导出的文件名，同一实例内不能重复
	Name   string `json:"name"`
	Enable bool   `json:"enable"`
	// PublicKey 为对端公钥（Base64）。由 Gately 生成密钥对时由 PrivateKey 推出，提交时可以留空
	PublicKey string `json:"publicKey"`
	// PrivateKey 为 Gately 替对端生成的私钥，只用于导出对端的配置文件与二维码；对端自带密钥时留空
	PrivateKey string `json:"privateKey"`
	// PresharedKey 为预共享密钥（Base64），可选，增加一层对称加密
	PresharedKey string `json:"presharedKey"`
	// Endpoint 为对端地址 主机:端口，留空表示等对端连过来（服务端常见做法）；主机名在应用配置时解析
	Endpoint string `json:"endpoint"`
	// AllowedIPs 为允许经该对端收发的网段，逗号或换行分隔，例如 10.8.0.2/32, 192.168.2.0/24
	AllowedIPs string `json:"allowedIPs"`
	// Keepalive 为保活间隔（秒），0 表示关闭；本机在 NAT 之后并且需要对端主动访问本机时开启，常用 25
	Keepalive int `json:"keepalive"`
	// ClientAllowedIPs 为导出的对端配置中 [Peer] 的 AllowedIPs，留空时使用本实例的网段
	ClientAllowedIPs string `json:"clientAllowedIPs"`
	// ClientDNS 为导出的对端配置中 [Interface] 的 DNS，可选，逗号或换行分隔
	ClientDNS string `json:"clientDNS"`
	Remark    string `json:"remark"`
}

// Options 是实例的运行参数。
type Options struct {
	// IfName 为网卡名；macOS 上由系统分配 utunN，此项不生效
	IfName string `json:"ifName"`
	// PrivateKey 为本机私钥（Base64），新增时留空由 Gately 生成
	PrivateKey string `json:"privateKey"`
	// ListenPort 为监听的 UDP 端口，0 表示随机（只主动连接对端时可用）
	ListenPort int `json:"listenPort"`
	// Addresses 为网卡地址，逗号或换行分隔，例如 10.8.0.1/24, fd08::1/64
	Addresses string `json:"addresses"`
	// MTU 为 0 时使用 1420
	MTU int `json:"mtu"`
	// Driver 为 auto（Linux 优先内核，失败时用户态）、kernel 或 userspace
	Driver string `json:"driver"`
	// Forward 开启后允许对端经本机访问其他网络（打开 IP 转发并在防火墙放行该网卡的转发）
	Forward bool `json:"forward"`
	// Masquerade 开启后对端经本机访问其他网络时做源地址转换，对方网络无需添加回程路由
	Masquerade bool `json:"masquerade"`
	// AutoFirewall 开启后在本机防火墙放行监听端口（UDP）与该网卡的入站
	AutoFirewall bool `json:"autoFirewall"`
	// PublicEndpoint 为对端连接本机使用的地址 主机:端口（例如 DDNS 域名），用于导出对端配置；留空时导出的配置没有 Endpoint
	PublicEndpoint string `json:"publicEndpoint"`
	Peers          []Peer `json:"peers"`
}

// Instance 是一个 WireGuard 网卡。
type Instance struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Group  string `json:"group"`
	Enable bool   `json:"enable"`
	Options
	Remark string `json:"remark"`
}

// fileConfig 是 wireguard.json 的内容。
type fileConfig struct {
	Instances []Instance `json:"instances"`
}

var (
	// ifNameRe 是 Linux 网卡名允许的字符，最长 15 个字符
	ifNameRe = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,15}$`)
	// listSepRe 拆分逗号、空白分隔的列表
	listSepRe = regexp.MustCompile(`[,\s]+`)
)

// splitList 把逗号或换行分隔的文本拆成非空项，忽略 # 开头的注释行。
func splitList(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		for _, f := range listSepRe.Split(line, -1) {
			if f != "" {
				out = append(out, f)
			}
		}
	}
	return out
}

// parsePrefixes 解析网段列表。host 为 true 时保留主机位（网卡地址 10.8.0.1/24），否则规范为网段（10.8.0.0/24）。
func parsePrefixes(text, what string, host bool, max int) ([]netip.Prefix, error) {
	items := splitList(text)
	if len(items) > max {
		return nil, fmt.Errorf("%s最多 %d 项", what, max)
	}
	out := make([]netip.Prefix, 0, len(items))
	for _, s := range items {
		p, err := netip.ParsePrefix(s)
		if err != nil {
			// 允许省略掩码：单个 IPv4 地址视为 /32，IPv6 视为 /128
			a, aerr := netip.ParseAddr(s)
			if aerr != nil || a.Zone() != "" {
				return nil, fmt.Errorf("%s %q 格式应为 10.8.0.0/24 这样的网段", what, s)
			}
			p = netip.PrefixFrom(a, a.BitLen())
		}
		if !host {
			p = p.Masked()
		}
		out = append(out, p)
	}
	return out, nil
}

// joinPrefixes 把网段列表写成逗号分隔的文本。
func joinPrefixes(ps []netip.Prefix) string {
	s := make([]string, len(ps))
	for i, p := range ps {
		s[i] = p.String()
	}
	return strings.Join(s, ", ")
}

// parseKey 解析 Base64 编码的 32 字节密钥。
func parseKey(s, what string) (wgtypes.Key, error) {
	k, err := wgtypes.ParseKey(strings.TrimSpace(s))
	if err != nil {
		return wgtypes.Key{}, fmt.Errorf("%s格式不正确（应为 44 个字符的 Base64）", what)
	}
	return k, nil
}

// checkEndpoint 校验 主机:端口 形式的地址；IPv6 需写成 [地址]:端口。
func checkEndpoint(s, what string) error {
	host, port, err := net.SplitHostPort(s)
	if err != nil || host == "" {
		return fmt.Errorf("%s %q 格式应为 主机:端口，IPv6 写成 [2001:db8::1]:51820", what, s)
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("%s %q 的端口需在 1-65535 之间", what, s)
	}
	if strings.ContainsAny(host, " \t\r\n\x00/") {
		return fmt.Errorf("%s %q 含有非法字符", what, s)
	}
	return nil
}

// isDefaultRoute 判断网段是否为默认路由。
func isDefaultRoute(p netip.Prefix) bool {
	return p.Bits() == 0
}

// isBroadRoute 判断网段是否等同于接管默认路由：默认路由本身，以及前缀短于 /8（IPv6 短于 /7）的网段。
// wg-quick 常用 0.0.0.0/1 + 128.0.0.0/1（::/1 + 8000::/1）代替默认路由，这些路由比默认路由更具体，
// 添加后本机（包括管理界面与对端地址本身）的流量会全部进入隧道；局域网网段不会这么大（10.0.0.0/8、fc00::/7 仍照常添加）。
func isBroadRoute(p netip.Prefix) bool {
	if p.Addr().Is4() {
		return p.Bits() < 8
	}
	return p.Bits() < 7
}

// Validate 校验并规范化实例：去掉首尾空白、补默认值、由私钥推出公钥。不检查与其他实例的冲突（见 checkConflicts）。
func (in *Instance) Validate() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return errors.New("名称不能为空")
	}
	if len(in.Name) > 64 {
		return errors.New("名称最长 64 个字符")
	}
	in.IfName = strings.TrimSpace(in.IfName)
	if in.IfName == "" {
		in.IfName = "wg0"
	}
	if !ifNameRe.MatchString(in.IfName) {
		return errors.New("网卡名只能包含字母、数字与 _ . -，最长 15 个字符")
	}
	switch in.Driver {
	case "":
		in.Driver = DriverAuto
	case DriverAuto, DriverKernel, DriverUserspace:
	default:
		return errors.New("驱动只能是 auto、kernel 或 userspace")
	}
	in.PrivateKey = strings.TrimSpace(in.PrivateKey)
	if in.PrivateKey == "" {
		k, err := wgtypes.GeneratePrivateKey()
		if err != nil {
			return fmt.Errorf("生成私钥失败: %v", err)
		}
		in.PrivateKey = k.String()
	} else if _, err := parseKey(in.PrivateKey, "私钥"); err != nil {
		return err
	}
	if in.ListenPort < 0 || in.ListenPort > 65535 {
		return errors.New("监听端口需在 0-65535 之间，0 表示随机")
	}
	if in.MTU == 0 {
		in.MTU = defaultMTU
	}
	if in.MTU < 1280 || in.MTU > 9000 {
		return errors.New("MTU 需在 1280-9000 之间")
	}
	addrs, err := parsePrefixes(in.Addresses, "网卡地址", true, maxAddresses)
	if err != nil {
		return err
	}
	if len(addrs) == 0 {
		return errors.New("请填写网卡地址，例如 10.8.0.1/24")
	}
	for _, a := range addrs {
		if isDefaultRoute(a) || a.Addr().IsUnspecified() || a.Addr().IsMulticast() {
			return fmt.Errorf("网卡地址 %s 不正确", a)
		}
	}
	in.Addresses = joinPrefixes(addrs)
	if in.Masquerade && !in.Forward {
		return errors.New("源地址转换需要同时开启转发")
	}
	in.PublicEndpoint = strings.TrimSpace(in.PublicEndpoint)
	if in.PublicEndpoint != "" {
		if err := checkEndpoint(in.PublicEndpoint, "对端连接本机的地址"); err != nil {
			return err
		}
	}
	if len(in.Peers) > maxPeers {
		return fmt.Errorf("对端最多 %d 个", maxPeers)
	}
	if in.Peers == nil {
		in.Peers = []Peer{}
	}
	self, _ := parseKey(in.PrivateKey, "私钥")
	selfPub := self.PublicKey().String()
	names := map[string]bool{}
	keys := map[string]string{}
	for i := range in.Peers {
		p := &in.Peers[i]
		if err := p.validate(); err != nil {
			return fmt.Errorf("对端 %s: %v", peerLabel(p, i), err)
		}
		if names[p.Name] {
			return fmt.Errorf("对端名称 %s 重复", p.Name)
		}
		names[p.Name] = true
		if other, ok := keys[p.PublicKey]; ok {
			return fmt.Errorf("对端 %s 与 %s 的公钥相同", other, p.Name)
		}
		keys[p.PublicKey] = p.Name
		if p.PublicKey == selfPub {
			return fmt.Errorf("对端 %s 的公钥与本机相同", p.Name)
		}
	}
	return checkPeerOverlap(in.Peers)
}

// peerLabel 返回报错时使用的对端名称，名称为空时用序号。
func peerLabel(p *Peer, i int) string {
	if p.Name != "" {
		return p.Name
	}
	return "#" + strconv.Itoa(i+1)
}

// validate 校验并规范化对端。
func (p *Peer) validate() error {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return errors.New("名称不能为空")
	}
	if len(p.Name) > 64 || strings.ContainsAny(p.Name, "/\\\x00\r\n") {
		return errors.New("名称最长 64 个字符，不能包含 / \\ 与换行")
	}
	p.PrivateKey = strings.TrimSpace(p.PrivateKey)
	p.PublicKey = strings.TrimSpace(p.PublicKey)
	if p.PrivateKey != "" {
		k, err := parseKey(p.PrivateKey, "私钥")
		if err != nil {
			return err
		}
		pub := k.PublicKey().String()
		if p.PublicKey != "" && p.PublicKey != pub {
			return errors.New("公钥与私钥不匹配，替换密钥时请清空公钥")
		}
		p.PublicKey = pub
	}
	if p.PublicKey == "" {
		return errors.New("请填写对端公钥，或由 Gately 生成密钥对")
	}
	if _, err := parseKey(p.PublicKey, "公钥"); err != nil {
		return err
	}
	p.PresharedKey = strings.TrimSpace(p.PresharedKey)
	if p.PresharedKey != "" {
		if _, err := parseKey(p.PresharedKey, "预共享密钥"); err != nil {
			return err
		}
	}
	p.Endpoint = strings.TrimSpace(p.Endpoint)
	if p.Endpoint != "" {
		if err := checkEndpoint(p.Endpoint, "对端地址"); err != nil {
			return err
		}
	}
	allowed, err := parsePrefixes(p.AllowedIPs, "AllowedIPs", false, maxPrefixes)
	if err != nil {
		return err
	}
	if len(allowed) == 0 {
		return errors.New("请填写 AllowedIPs，例如 10.8.0.2/32")
	}
	p.AllowedIPs = joinPrefixes(allowed)
	if p.Keepalive < 0 || p.Keepalive > 65535 {
		return errors.New("保活间隔需在 0-65535 秒之间")
	}
	client, err := parsePrefixes(p.ClientAllowedIPs, "导出配置的 AllowedIPs", false, maxPrefixes)
	if err != nil {
		return err
	}
	p.ClientAllowedIPs = joinPrefixes(client)
	dns := splitList(p.ClientDNS)
	if len(dns) > maxDNS {
		return fmt.Errorf("导出配置的 DNS 最多 %d 项", maxDNS)
	}
	for _, d := range dns {
		if _, err := netip.ParseAddr(d); err != nil {
			return fmt.Errorf("导出配置的 DNS %q 应为 IP 地址", d)
		}
	}
	p.ClientDNS = strings.Join(dns, ", ")
	return nil
}

// checkPeerOverlap 检查启用的对端之间 AllowedIPs 是否完全相同：WireGuard 按 AllowedIPs 选对端，
// 同一网段只能属于一个对端，后配置的会把前一个的覆盖掉，结果取决于顺序，提前报错。
func checkPeerOverlap(peers []Peer) error {
	owner := map[netip.Prefix]string{}
	for _, p := range peers {
		if !p.Enable {
			continue
		}
		ps, _ := parsePrefixes(p.AllowedIPs, "", false, maxPrefixes)
		for _, x := range ps {
			if o, ok := owner[x]; ok && o != p.Name {
				return fmt.Errorf("对端 %s 与 %s 的 AllowedIPs 都包含 %s，同一网段只能属于一个对端", o, p.Name, x)
			}
			owner[x] = p.Name
		}
	}
	return nil
}

// checkConflicts 检查与其他已启用实例的冲突：网卡名、监听端口不能相同。
// running 为 true 时只在 in 已启用时检查（启动前），为 false 时用于保存与启用前的检查。
func checkConflicts(all []Instance, in *Instance, running bool) error {
	if running && !in.Enable {
		return nil
	}
	for i := range all {
		o := &all[i]
		if o.Key == in.Key || !o.Enable {
			continue
		}
		if !running && !in.Enable {
			continue
		}
		if o.IfName == in.IfName {
			return fmt.Errorf("网卡名 %s 已被实例 %s 使用", in.IfName, o.Name)
		}
		if in.ListenPort != 0 && o.ListenPort == in.ListenPort {
			return fmt.Errorf("监听端口 %d 已被实例 %s 使用", in.ListenPort, o.Name)
		}
	}
	return nil
}

// localPrefixes 返回实例网卡地址所在的网段（10.8.0.1/24 → 10.8.0.0/24），作为导出配置 AllowedIPs 的默认值。
func (in *Instance) localPrefixes() []netip.Prefix {
	addrs, _ := parsePrefixes(in.Addresses, "", true, maxAddresses)
	out := make([]netip.Prefix, 0, len(addrs))
	for _, a := range addrs {
		out = append(out, a.Masked())
	}
	return out
}

// routePrefixes 返回需要添加路由的网段：全部启用对端的 AllowedIPs，去掉默认路由（含等同默认路由的大网段，见 isBroadRoute）、重复项，
// 以及已被网卡地址所在网段覆盖的部分（内核会自动添加这些网段的路由）。
func (in *Instance) routePrefixes() []netip.Prefix {
	local := in.localPrefixes()
	seen := map[netip.Prefix]bool{}
	var out []netip.Prefix
	for _, p := range in.Peers {
		if !p.Enable {
			continue
		}
		ps, _ := parsePrefixes(p.AllowedIPs, "", false, maxPrefixes)
		for _, x := range ps {
			if isBroadRoute(x) || seen[x] || coveredBy(x, local) {
				continue
			}
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// coveredBy 判断网段 p 是否完全落在 list 中某个网段内。
func coveredBy(p netip.Prefix, list []netip.Prefix) bool {
	for _, l := range list {
		if l.Addr().Is4() == p.Addr().Is4() && l.Bits() <= p.Bits() && l.Contains(p.Addr()) {
			return true
		}
	}
	return false
}

// hasDefaultRoute 判断是否有启用的对端在 AllowedIPs 中写了默认路由或等同默认路由的大网段。
func (in *Instance) hasDefaultRoute() bool {
	for _, p := range in.Peers {
		if !p.Enable {
			continue
		}
		ps, _ := parsePrefixes(p.AllowedIPs, "", false, maxPrefixes)
		for _, x := range ps {
			if isBroadRoute(x) {
				return true
			}
		}
	}
	return false
}

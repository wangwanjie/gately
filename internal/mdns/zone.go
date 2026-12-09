// Package mdns 是进程内共享的 mDNS（Bonjour / DNS-SD）响应器：SMB、WebDAV、FTP 与导航面板链接
// 各自登记要在局域网中广播的服务，由同一个响应器应答查询，局域网中的客户端（访达、Nautilus、
// 安卓文件管理器等）可以直接发现并打开。只处理 IPv4 组播（224.0.0.251:5353），服务目标可以是 IPv6 地址。
package mdns

import (
	"errors"
	"net/netip"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/dns/dnsmessage"
)

const (
	// recordTTL 为广播记录的有效期（秒），与常见实现一致
	recordTTL = 120
	// legacyTTL 为回复给非 5353 端口的单播查询（如 dig）时使用的有效期，见 RFC 6762 6.7 节
	legacyTTL = 10
	// cacheFlush 为唯一记录（SRV、TXT、A、AAAA）类别上的缓存刷新位，客户端据此用新记录替换旧记录
	cacheFlush = 1 << 15
	// MaxNameBytes 为服务显示名称的最大字节数（DNS 标签上限）
	MaxNameBytes = 63
	// maxTXTBytes 为单条 TXT 字符串的最大字节数
	maxTXTBytes = 255
	// maxOwnerServices 为每个登记方最多广播的服务数，超出部分忽略
	maxOwnerServices = 100
	// servicesMeta 为 DNS-SD 服务类型枚举名称，客户端用它列出局域网中有哪些服务类型
	servicesMeta = "_services._dns-sd._udp.local."
)

// Service 是一个要广播的服务。
type Service struct {
	// Instance 为显示名称（服务实例名），超过 63 字节时截断，同类型重名时自动加「 (2)」等后缀
	Instance string
	// Type 为服务类型，如 _smb._tcp、_webdav._tcp、_http._tcp
	Type string
	Port int
	// Target 为服务所在主机：空为本机；IP 地址时由本响应器代为应答该地址（代理主机名 gately-<地址>.local）；
	// 其他为主机名，原样作为 SRV 目标，由客户端自行解析
	Target string
	// TXT 为 TXT 记录内容，如 path=/；为空时发送一个空字符串（RFC 6763 6.1 节）
	TXT []string
}

// svc 是编译后的服务记录。
type svc struct {
	inst, typ, target dnsmessage.Name
	// instKey、typKey 为小写的完整名称，查询匹配时不区分大小写
	instKey, typKey string
	port            uint16
	txt             []string
	// self 为 true 表示目标为本机；proxy 有效时目标为代理主机名，由本响应器应答该地址
	self  bool
	proxy netip.Addr
}

// zone 是某一时刻全部服务编译后的只读快照，查询时无锁读取。
type zone struct {
	host    dnsmessage.Name
	hostKey string
	svcs    []*svc
	byType  map[string][]*svc
	byInst  map[string]*svc
	// proxies 为代理主机名（小写）到地址的映射
	proxies map[string]proxyHost
	// types 为出现过的服务类型，用于应答服务类型枚举
	types []dnsmessage.Name
}

type proxyHost struct {
	name dnsmessage.Name
	addr netip.Addr
}

// HostLabel 返回本机在 .local 域中的主机名（系统主机名的第一段），取不到时为 gately。
func HostLabel() string {
	h, _ := os.Hostname()
	h, _, _ = strings.Cut(h, ".")
	h = strings.Map(func(r rune) rune {
		if r < 0x80 && (r == '-' || unicode.IsLetter(r) || unicode.IsDigit(r)) {
			return r
		}
		return '-'
	}, h)
	h = strings.Trim(h, "-")
	if h == "" {
		return "gately"
	}
	return truncateBytes(h, MaxNameBytes)
}

// DefaultName 返回服务默认的显示名称「主机名 (Gately)」，便于与 NAS 自带的同类服务区分。
func DefaultName() string {
	return truncateBytes(HostLabel(), MaxNameBytes-len(" (Gately)")) + " (Gately)"
}

// ValidateName 校验用户填写的显示名称（已去掉首尾空白）：空表示使用默认名称。
// DNS-SD 名称本可以含点号，但 dnsmessage 不支持转义，这里直接不允许。
func ValidateName(name string) error {
	if len(name) > MaxNameBytes {
		return errors.New("广播名称不能超过 63 字节（约 21 个汉字）")
	}
	if !utf8.ValidString(name) || strings.ContainsFunc(name, func(r rune) bool { return r == '.' || unicode.IsControl(r) }) {
		return errors.New("广播名称不能包含点号或控制字符")
	}
	return nil
}

// cleanInstance 把显示名称规范为可用的 DNS 标签：去掉控制字符，点号换成连字符，按字节截断。
func cleanInstance(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '.' {
			return '-'
		}
		if unicode.IsControl(r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
	return truncateBytes(s, MaxNameBytes)
}

// truncateBytes 按字节截断字符串，不截断多字节字符。
func truncateBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// validType 检查服务类型形如 _name._tcp 或 _name._udp。
func validType(t string) bool {
	name, proto, ok := strings.Cut(t, ".")
	if !ok || (proto != "_tcp" && proto != "_udp") || len(name) < 2 || len(name) > 16 || name[0] != '_' {
		return false
	}
	for _, r := range name[1:] {
		if !(r == '-' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}

// targetName 返回服务目标的 SRV 名称：IP 地址时为代理主机名与地址，主机名时为其完整写法。
func targetName(target string) (name string, proxy netip.Addr, ok bool) {
	target = strings.TrimSuffix(strings.Trim(target, "[]"), ".")
	if a, err := netip.ParseAddr(target); err == nil {
		a = a.Unmap()
		if a.Zone() != "" || a.IsLoopback() || a.IsUnspecified() || a.IsMulticast() {
			return "", netip.Addr{}, false
		}
		label := strings.NewReplacer(".", "-", ":", "-").Replace(a.String())
		return "gately-" + label + ".local.", a, true
	}
	if target == "" || len(target) > 253 || strings.EqualFold(target, "localhost") {
		return "", netip.Addr{}, false
	}
	for _, label := range strings.Split(target, ".") {
		if label == "" || len(label) > 63 {
			return "", netip.Addr{}, false
		}
	}
	return target + ".", netip.Addr{}, true
}

// buildZone 编译全部登记方的服务。登记方按名称排序，重名时先登记的保留原名，结果与调用顺序无关。
func buildZone(hostLabel string, owners map[string][]Service) *zone {
	hostFQDN := hostLabel + ".local."
	z := &zone{
		host:    dnsmessage.MustNewName(hostFQDN),
		hostKey: strings.ToLower(hostFQDN),
		byType:  map[string][]*svc{},
		byInst:  map[string]*svc{},
		proxies: map[string]proxyHost{},
	}
	keys := make([]string, 0, len(owners))
	for k := range owners {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		list := owners[k]
		if len(list) > maxOwnerServices {
			list = list[:maxOwnerServices]
		}
		for _, s := range list {
			z.add(s)
		}
	}
	return z
}

// add 编译并加入一个服务，无效的服务直接忽略。
func (z *zone) add(s Service) {
	if !validType(s.Type) || s.Port < 1 || s.Port > 65535 {
		return
	}
	typFQDN := s.Type + ".local."
	typKey := strings.ToLower(typFQDN)
	base := cleanInstance(s.Instance)
	if base == "" {
		base = DefaultName()
	}
	inst := base
	for n := 2; z.byInst[strings.ToLower(inst+"."+typFQDN)] != nil; n++ {
		suffix := " (" + strconv.Itoa(n) + ")"
		inst = truncateBytes(base, MaxNameBytes-len(suffix)) + suffix
	}
	instFQDN := inst + "." + typFQDN
	instName, err := dnsmessage.NewName(instFQDN)
	if err != nil {
		return
	}
	v := &svc{
		inst:    instName,
		typ:     dnsmessage.MustNewName(typFQDN),
		instKey: strings.ToLower(instFQDN),
		typKey:  typKey,
		port:    uint16(s.Port),
	}
	if s.Target == "" {
		v.self, v.target = true, z.host
	} else {
		name, proxy, ok := targetName(s.Target)
		if !ok {
			return
		}
		if v.target, err = dnsmessage.NewName(name); err != nil {
			return
		}
		if proxy.IsValid() {
			v.proxy = proxy
			z.proxies[strings.ToLower(name)] = proxyHost{name: v.target, addr: proxy}
		}
	}
	for _, t := range s.TXT {
		if t != "" && len(t) <= maxTXTBytes {
			v.txt = append(v.txt, t)
		}
	}
	if len(v.txt) == 0 {
		v.txt = []string{""}
	}
	if len(z.byType[typKey]) == 0 {
		z.types = append(z.types, v.typ)
	}
	z.byType[typKey] = append(z.byType[typKey], v)
	z.byInst[v.instKey] = v
	z.svcs = append(z.svcs, v)
}

// group 是需要放在同一个报文里的一组记录：answers 为回答，extras 为附加记录。
type group struct {
	answers, extras []dnsmessage.Resource
}

// answer 计算对查询问题的回答。self 为收到查询的网卡上本机的 IPv4 地址，用于本机主机名的 A 记录。
// 每个服务单独成组，服务很多时按报文大小分批发送。
func (z *zone) answer(qs []dnsmessage.Question, self []netip.Addr) []group {
	var out []group
	done := map[*svc]bool{}
	for _, q := range qs {
		key := strings.ToLower(q.Name.String())
		all := q.Type == dnsmessage.TypeALL
		if q.Type == dnsmessage.TypePTR || all {
			if key == servicesMeta {
				var g group
				for _, t := range z.types {
					g.answers = append(g.answers, ptrRR(dnsmessage.MustNewName(servicesMeta), t, recordTTL))
				}
				if len(g.answers) > 0 {
					out = append(out, g)
				}
			}
			for _, v := range z.byType[key] {
				if !done[v] {
					done[v] = true
					out = append(out, z.serviceGroup(v, self, recordTTL))
				}
			}
		}
		if v := z.byInst[key]; v != nil && (all || q.Type == dnsmessage.TypeSRV || q.Type == dnsmessage.TypeTXT) && !done[v] {
			done[v] = true
			g := group{answers: []dnsmessage.Resource{srvRR(v, recordTTL), txtRR(v, recordTTL)}}
			g.extras = z.addrRRs(v, self, recordTTL)
			out = append(out, g)
		}
		if key == z.hostKey && (all || q.Type == dnsmessage.TypeA) {
			if rrs := hostRRs(z.host, self, recordTTL); len(rrs) > 0 {
				out = append(out, group{answers: rrs})
			}
		}
		if p, ok := z.proxies[key]; ok && (all || (q.Type == dnsmessage.TypeA && p.addr.Is4()) || (q.Type == dnsmessage.TypeAAAA && p.addr.Is6())) {
			out = append(out, group{answers: []dnsmessage.Resource{addrRR(p.name, p.addr, recordTTL)}})
		}
	}
	return out
}

// serviceGroup 返回一个服务的完整记录：PTR 为回答，SRV、TXT 与目标地址为附加记录。
func (z *zone) serviceGroup(v *svc, self []netip.Addr, ttl uint32) group {
	g := group{answers: []dnsmessage.Resource{ptrRR(v.typ, v.inst, ttl)}}
	g.extras = append(g.extras, srvRR(v, ttl), txtRR(v, ttl))
	g.extras = append(g.extras, z.addrRRs(v, self, ttl)...)
	return g
}

// addrRRs 返回服务目标的地址记录：本机时为收到查询网卡上的 IPv4 地址，代理主机时为其地址，其他主机名不附带。
func (z *zone) addrRRs(v *svc, self []netip.Addr, ttl uint32) []dnsmessage.Resource {
	if v.self {
		return hostRRs(z.host, self, ttl)
	}
	if v.proxy.IsValid() {
		return []dnsmessage.Resource{addrRR(v.target, v.proxy, ttl)}
	}
	return nil
}

func hostRRs(host dnsmessage.Name, self []netip.Addr, ttl uint32) []dnsmessage.Resource {
	var out []dnsmessage.Resource
	for _, a := range self {
		out = append(out, addrRR(host, a, ttl))
	}
	return out
}

func ptrRR(name, ptr dnsmessage.Name, ttl uint32) dnsmessage.Resource {
	return dnsmessage.Resource{
		Header: dnsmessage.ResourceHeader{Name: name, Type: dnsmessage.TypePTR, Class: dnsmessage.ClassINET, TTL: ttl},
		Body:   &dnsmessage.PTRResource{PTR: ptr},
	}
}

func srvRR(v *svc, ttl uint32) dnsmessage.Resource {
	return dnsmessage.Resource{
		Header: dnsmessage.ResourceHeader{Name: v.inst, Type: dnsmessage.TypeSRV, Class: dnsmessage.ClassINET | cacheFlush, TTL: ttl},
		Body:   &dnsmessage.SRVResource{Port: v.port, Target: v.target},
	}
}

func txtRR(v *svc, ttl uint32) dnsmessage.Resource {
	return dnsmessage.Resource{
		Header: dnsmessage.ResourceHeader{Name: v.inst, Type: dnsmessage.TypeTXT, Class: dnsmessage.ClassINET | cacheFlush, TTL: ttl},
		Body:   &dnsmessage.TXTResource{TXT: v.txt},
	}
}

func addrRR(name dnsmessage.Name, a netip.Addr, ttl uint32) dnsmessage.Resource {
	if a.Is4() {
		return dnsmessage.Resource{
			Header: dnsmessage.ResourceHeader{Name: name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET | cacheFlush, TTL: ttl},
			Body:   &dnsmessage.AResource{A: a.As4()},
		}
	}
	return dnsmessage.Resource{
		Header: dnsmessage.ResourceHeader{Name: name, Type: dnsmessage.TypeAAAA, Class: dnsmessage.ClassINET | cacheFlush, TTL: ttl},
		Body:   &dnsmessage.AAAAResource{AAAA: a.As16()},
	}
}

// maxPacket 为单个报文的目标大小，超过时拆成多个报文，避免 IP 分片
const maxPacket = 1400

// pack 把若干组记录打包成报文：同组记录不拆开，超过 maxPacket 时开始新报文。
// legacy 为回复非 5353 端口的单播查询：带上原查询的 ID 与问题，TTL 不超过 10 秒且不设缓存刷新位。
func pack(groups []group, legacy bool, id uint16, qs []dnsmessage.Question) [][]byte {
	var out [][]byte
	var cur dnsmessage.Message
	reset := func() {
		cur = dnsmessage.Message{Header: dnsmessage.Header{Response: true, Authoritative: true}}
		if legacy {
			cur.Header.ID = id
			cur.Questions = qs
		}
	}
	flush := func() {
		if len(cur.Answers) == 0 {
			return
		}
		if b, err := cur.Pack(); err == nil {
			out = append(out, b)
		}
	}
	reset()
	for _, g := range groups {
		answers, extras := g.answers, g.extras
		if legacy {
			answers, extras = legacyRRs(answers), legacyRRs(extras)
		}
		prevA, prevE := len(cur.Answers), len(cur.Additionals)
		cur.Answers = append(cur.Answers, answers...)
		cur.Additionals = append(cur.Additionals, extras...)
		if prevA == 0 {
			continue
		}
		if b, err := cur.Pack(); err == nil && len(b) <= maxPacket {
			continue
		}
		// 加入本组后超出大小：先发出之前的记录，本组放进新报文
		cur.Answers, cur.Additionals = cur.Answers[:prevA], cur.Additionals[:prevE]
		flush()
		reset()
		cur.Answers = append(cur.Answers, answers...)
		cur.Additionals = append(cur.Additionals, extras...)
	}
	flush()
	return out
}

// legacyRRs 复制记录并改为单播回复的写法。
func legacyRRs(rrs []dnsmessage.Resource) []dnsmessage.Resource {
	out := make([]dnsmessage.Resource, len(rrs))
	for i, rr := range rrs {
		rr.Header.Class &^= cacheFlush
		if rr.Header.TTL > legacyTTL {
			rr.Header.TTL = legacyTTL
		}
		out[i] = rr
	}
	return out
}

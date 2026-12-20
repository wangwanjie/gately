package sitediag

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"
)

// LookupFunc 按地址族解析域名，network 为 ip4 或 ip6。
type LookupFunc func(ctx context.Context, network, host string) ([]net.IP, error)

// CNAMEFunc 查询域名的规范名称（CNAME 链的终点），没有 CNAME 时返回域名本身。
type CNAMEFunc func(ctx context.Context, host string) (string, error)

// SystemLookup 使用本机（或设置中自定义的）DNS 解析，不向其他服务查询。
func SystemLookup(ctx context.Context, network, host string) ([]net.IP, error) {
	return net.DefaultResolver.LookupIP(ctx, network, host)
}

// SystemCNAME 使用本机 DNS 查询规范名称。
func SystemCNAME(ctx context.Context, host string) (string, error) {
	return net.DefaultResolver.LookupCNAME(ctx, host)
}

// LocalAddrs 是判断解析结果是否指向本机的依据：Iface 为本机网卡地址，Public 为已知的本机公网地址
// （概览或自检查询过的结果，体检本身不查询公网地址）。
type LocalAddrs struct {
	Iface  []netip.Addr
	Public []netip.Addr
}

// has 判断地址是否属于本机。
func (l LocalAddrs) has(a netip.Addr) bool {
	a = a.Unmap()
	return slices.Contains(l.Iface, a) || slices.Contains(l.Public, a)
}

// knowsPublic 判断是否知道该地址族的本机公网地址（网卡上直接配置的公网地址也算）。
func (l LocalAddrs) knowsPublic(v6 bool) bool {
	for _, list := range [][]netip.Addr{l.Public, l.Iface} {
		for _, a := range list {
			if a.Unmap().Is6() == v6 && isPublic(a) {
				return true
			}
		}
	}
	return false
}

// isPublic 判断地址是否为公网地址。
func isPublic(a netip.Addr) bool {
	a = a.Unmap()
	return a.IsGlobalUnicast() && !a.IsPrivate() && !inCGNAT(a)
}

// cgnat 为运营商级 NAT 与 Tailscale 等组网常用的共享地址段 100.64.0.0/10。
var cgnat = netip.MustParsePrefix("100.64.0.0/10")

func inCGNAT(a netip.Addr) bool {
	return cgnat.Contains(a)
}

// DNSInput 是解析检查的输入。
type DNSInput struct {
	Host    string
	Local   LocalAddrs
	Lookup  LookupFunc
	CNAME   CNAMEFunc
	Timeout time.Duration
}

// 地址族的判断结果。
const (
	famNone     = ""
	famLocal    = "local"
	famCDN      = "cdn"
	famPrivate  = "private"
	famUnknown  = "unknown"
	famMismatch = "mismatch"
)

// famResult 是一个地址族的解析结果与判断。
type famResult struct {
	addrs []netip.Addr
	err   error
	kind  string
	cdn   string
}

// CheckDNS 解析域名的 A 与 AAAA 记录，识别 CDN，判断各地址族是否指向本机以及两者是否一致。
func CheckDNS(ctx context.Context, in DNSInput) Check {
	c := NewCheck(IDDNS)
	if in.Host == "" {
		c.Add("dns.noDomain", StatusSkip)
		return c.Finish()
	}
	if a, err := netip.ParseAddr(in.Host); err == nil {
		c.Add("dns.ipLiteral", StatusInfo, "addr", a.String())
		return c.Finish()
	}
	timeout := in.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	lookup := in.Lookup
	if lookup == nil {
		lookup = SystemLookup
	}
	cnameFn := in.CNAME
	if cnameFn == nil {
		cnameFn = SystemCNAME
	}
	qctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var (
		wg     sync.WaitGroup
		v4, v6 famResult
		cname  string
	)
	wg.Add(3)
	go func() {
		defer wg.Done()
		v4.addrs, v4.err = lookupAddrs(qctx, lookup, "ip4", in.Host)
	}()
	go func() {
		defer wg.Done()
		v6.addrs, v6.err = lookupAddrs(qctx, lookup, "ip6", in.Host)
	}()
	go func() {
		defer wg.Done()
		if name, err := cnameFn(qctx, in.Host); err == nil {
			name = strings.TrimSuffix(strings.ToLower(name), ".")
			if name != strings.TrimSuffix(strings.ToLower(in.Host), ".") {
				cname = name
			}
		}
	}()
	wg.Wait()

	if ctx.Err() != nil {
		c.Add("dns.canceled", StatusSkip)
		return c.Finish()
	}
	if cname != "" {
		c.Add("dns.cname", StatusInfo, "cname", cname)
	}
	cnameCDN := CDNByName(cname)
	classify(&v4, in.Local, cnameCDN, false)
	classify(&v6, in.Local, cnameCDN, true)

	if len(v4.addrs) == 0 && len(v6.addrs) == 0 {
		switch {
		case isTimeout(v4.err) || isTimeout(v6.err):
			c.Add("dns.timeout", StatusWarn, "seconds", formatSeconds(timeout))
		default:
			c.Add("dns.none", StatusError, "domain", in.Host)
		}
		return c.Finish()
	}
	addFamily(c, "A", v4)
	addFamily(c, "AAAA", v6)

	// CDN：解析到 CDN 时浏览器连接的是 CDN 节点，证书、端口与真实来源地址都由 CDN 决定
	if p := firstNonEmpty(v4.cdn, v6.cdn); p != "" {
		c.Add("dns.cdn", StatusInfo, "provider", p)
	}
	// A 与 AAAA 指向不一致：一个地址族指向本机（或 CDN），另一个指向别处，
	// 双栈访客会优先使用 IPv6，访问结果随网络环境变化，往往表现为“有时能打开有时不能”
	if len(v4.addrs) > 0 && len(v6.addrs) > 0 {
		good4 := v4.kind == famLocal || v4.kind == famCDN
		good6 := v6.kind == famLocal || v6.kind == famCDN
		switch {
		case good4 && v6.kind == famMismatch:
			c.Add("dns.divergent", StatusWarn, "ok", "A", "bad", "AAAA", "addrs", joinAddrs(v6.addrs))
		case good6 && v4.kind == famMismatch:
			c.Add("dns.divergent", StatusWarn, "ok", "AAAA", "bad", "A", "addrs", joinAddrs(v4.addrs))
		case (v4.kind == famCDN && v6.kind == famLocal) || (v4.kind == famLocal && v6.kind == famCDN):
			// 一半流量绕过 CDN 直连本机，CDN 的防护与缓存对这部分访客无效
			direct, viaCDN := "AAAA", "A"
			if v4.kind == famLocal {
				direct, viaCDN = "A", "AAAA"
			}
			c.Add("dns.divergentCdn", StatusWarn, "direct", direct, "cdn", viaCDN)
		}
	}
	return c.Finish()
}

// lookupAddrs 解析一个地址族，结果去重并统一为 netip.Addr。
func lookupAddrs(ctx context.Context, lookup LookupFunc, network, host string) ([]netip.Addr, error) {
	ips, err := lookup(ctx, network, host)
	if err != nil {
		return nil, err
	}
	var out []netip.Addr
	for _, ip := range ips {
		a, ok := netip.AddrFromSlice(ip)
		if !ok {
			continue
		}
		a = a.Unmap()
		// 解析 ip4 时个别实现会混入 IPv6，按地址族过滤
		if (network == "ip4") != a.Is4() {
			continue
		}
		if !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	return out, nil
}

// classify 判断一个地址族的解析结果：指向本机、CDN、内网、无法判断或指向别处。
func classify(f *famResult, local LocalAddrs, cnameCDN string, v6 bool) {
	if len(f.addrs) == 0 {
		f.kind = famNone
		return
	}
	for _, a := range f.addrs {
		if local.has(a) {
			f.kind = famLocal
			return
		}
	}
	if cnameCDN != "" {
		f.kind, f.cdn = famCDN, cnameCDN
		return
	}
	for _, a := range f.addrs {
		if p := CDNByAddr(a); p != "" {
			f.kind, f.cdn = famCDN, p
			return
		}
	}
	allPrivate := true
	for _, a := range f.addrs {
		if isPublic(a) {
			allPrivate = false
			break
		}
	}
	switch {
	case allPrivate:
		f.kind = famPrivate
	case !local.knowsPublic(v6):
		f.kind = famUnknown
	default:
		f.kind = famMismatch
	}
}

// addFamily 输出一个地址族的解析证据。
func addFamily(c *Check, rr string, f famResult) {
	if len(f.addrs) == 0 {
		if isTimeout(f.err) {
			c.Add("dns.familyTimeout", StatusWarn, "rr", rr)
			return
		}
		c.Add("dns.familyNone", StatusInfo, "rr", rr)
		return
	}
	addrs := joinAddrs(f.addrs)
	switch f.kind {
	case famLocal:
		c.Add("dns.local", StatusOK, "rr", rr, "addrs", addrs)
	case famCDN:
		c.Add("dns.viaCdn", StatusOK, "rr", rr, "addrs", addrs, "provider", f.cdn)
	case famPrivate:
		c.Add("dns.private", StatusInfo, "rr", rr, "addrs", addrs)
	case famUnknown:
		c.Add("dns.publicUnknown", StatusInfo, "rr", rr, "addrs", addrs)
	default:
		c.Add("dns.notLocal", StatusWarn, "rr", rr, "addrs", addrs)
	}
}

func joinAddrs(list []netip.Addr) string {
	parts := make([]string, 0, len(list))
	for _, a := range list {
		parts = append(parts, a.String())
	}
	return strings.Join(parts, ", ")
}

func firstNonEmpty(list ...string) string {
	for _, s := range list {
		if s != "" {
			return s
		}
	}
	return ""
}

// isTimeout 判断解析错误是否为超时。
func isTimeout(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var de *net.DNSError
	if errors.As(err, &de) {
		return de.IsTimeout
	}
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

// cdnSuffixes 为常见 CDN 的 CNAME 后缀与服务商名称（服务商名称为品牌名，界面不翻译）。
var cdnSuffixes = []struct{ suffix, provider string }{
	{".cdn.cloudflare.net", "Cloudflare"},
	{".cloudfront.net", "Amazon CloudFront"},
	{".akamaiedge.net", "Akamai"},
	{".edgekey.net", "Akamai"},
	{".edgesuite.net", "Akamai"},
	{".akamaized.net", "Akamai"},
	{".fastly.net", "Fastly"},
	{".fastlylb.net", "Fastly"},
	{".azureedge.net", "Azure CDN"},
	{".azurefd.net", "Azure Front Door"},
	{".b-cdn.net", "Bunny CDN"},
	{".kunlunca.com", "Alibaba Cloud CDN"},
	{".kunlunaq.com", "Alibaba Cloud CDN"},
	{".kunlungr.com", "Alibaba Cloud CDN"},
	{".alikunlun.com", "Alibaba Cloud CDN"},
	{".alikunlun.net", "Alibaba Cloud CDN"},
	{".cdngslb.com", "Alibaba Cloud CDN"},
	{".aliyuncs.com", "Alibaba Cloud"},
	{".cdn.dnsv1.com", "Tencent Cloud CDN"},
	{".cdn.dnsv1.com.cn", "Tencent Cloud CDN"},
	{".dsa.dnsv1.com", "Tencent Cloud CDN"},
	{".eo.dnse1.com", "Tencent EdgeOne"},
	{".eo.dnse2.com", "Tencent EdgeOne"},
	{".edgeone.app", "Tencent EdgeOne"},
	{".tencent-cloud.net", "Tencent Cloud CDN"},
	{".qiniudns.com", "Qiniu CDN"},
	{".wscdns.com", "Wangsu CDN"},
	{".wsglb0.com", "Wangsu CDN"},
	{".wswebpic.com", "Wangsu CDN"},
	{".cdnhwc1.com", "Huawei Cloud CDN"},
	{".cdnhwc2.com", "Huawei Cloud CDN"},
	{".cdnhwc3.com", "Huawei Cloud CDN"},
	{".jomodns.com", "Baidu AI Cloud CDN"},
	{".bdydns.com", "Baidu AI Cloud CDN"},
	{".ksyuncdn.com", "Kingsoft Cloud CDN"},
	{".vercel-dns.com", "Vercel"},
	{".netlify.app", "Netlify"},
}

// CDNByName 按 CNAME 后缀识别 CDN，未识别时返回空串。
func CDNByName(name string) string {
	name = "." + strings.TrimSuffix(strings.ToLower(name), ".")
	if name == "." {
		return ""
	}
	for _, s := range cdnSuffixes {
		// 至少要有一段前缀：后缀本身（如 cdn.dnsv1.com）不是加速域名
		if len(name) > len(s.suffix) && strings.HasSuffix(name, s.suffix) {
			return s.provider
		}
	}
	return ""
}

// cloudflareRanges 为 Cloudflare 公布的边缘节点地址段（https://www.cloudflare.com/ips/），
// 开启代理（橙色云朵）的记录直接返回这些地址，没有 CNAME 可供识别。
var cloudflareRanges = mustPrefixes(
	"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22", "141.101.64.0/18",
	"108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20", "197.234.240.0/22", "198.41.128.0/17",
	"162.158.0.0/15", "104.16.0.0/13", "104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
	"2400:cb00::/32", "2606:4700::/32", "2803:f800::/32", "2405:b500::/32", "2405:8100::/32",
	"2a06:98c0::/29", "2c0f:f248::/32",
)

func mustPrefixes(list ...string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(list))
	for _, s := range list {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}

// CDNByAddr 按地址段识别 CDN，未识别时返回空串。
func CDNByAddr(a netip.Addr) string {
	a = a.Unmap()
	for _, p := range cloudflareRanges {
		if p.Contains(a) {
			return "Cloudflare"
		}
	}
	return ""
}

// InterfaceAddrs 返回本机网卡上的地址（去掉网段长度）。
func InterfaceAddrs() []netip.Addr {
	list, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var out []netip.Addr
	for _, a := range list {
		if p, err := netip.ParsePrefix(a.String()); err == nil {
			out = append(out, p.Addr().Unmap())
		}
	}
	return out
}

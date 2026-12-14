package ipsource

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/demo"
	"github.com/wangwanjie/gately/internal/script"
)

// DHCPv6 租约来源：OpenWrt 上由 odhcpd 分配给局域网设备的 IPv6 地址。
// 优先执行 `ubus call dhcp ipv6leases` 读取 odhcpd 的实时租约，读不到时回退到 odhcpd 的租约文件。
// 两条路径的命令参数都是固定值，不拼接任何用户输入。

// defaultOdhcpdLeaseFile 是 OpenWrt 默认配置中 odhcpd 的租约文件位置（dhcp.odhcpd.leasefile）。
const defaultOdhcpdLeaseFile = "/tmp/odhcpd.leases"

// legacyOdhcpdLeaseFile 是 OpenWrt 24.10 及更早版本的默认租约文件，租约行与 hosts 记录混在一起。
const legacyOdhcpdLeaseFile = "/tmp/hosts/odhcpd"

// maxLeaseOutput 限制读取的 ubus 输出与租约文件大小，避免异常数据占用过多内存。
const maxLeaseOutput = 4 << 20

// maxDUIDHexLen 是 DUID 十六进制串的最大长度（RFC 8415 规定 DUID 最长 130 字节）。
const maxDUIDHexLen = 260

// infiniteLifetime 表示租约或地址永久有效（odhcpd 输出为 -1）。
const infiniteLifetime = -1

// ErrDHCPv6Unsupported 表示当前系统无法读取 odhcpd 的 DHCPv6 租约。
var ErrDHCPv6Unsupported = errors.New("读取 DHCPv6 租约仅支持在 OpenWrt 路由器上运行的 Gately（需要 odhcpd）")

// dhcpv6Lease 是解析后的一条租约（一个 IA_NA）。
type dhcpv6Lease struct {
	Interface string
	DUID      string
	IAID      uint32
	Hostname  string
	Addrs     []leaseAddr
}

// leaseAddr 是租约中的一个地址及其剩余有效期（秒，-1 表示永久）。
type leaseAddr struct {
	Addr  netip.Addr
	Valid int64
}

// DHCPv6Device 是按 DUID 汇总的局域网设备，供界面选择。
type DHCPv6Device struct {
	DUID string `json:"duid"`
	// Hostname 为设备上报的主机名，未上报时为空
	Hostname string `json:"hostname"`
	// Interface 为租约所在的路由器接口（如 br-lan），多个接口时以逗号分隔
	Interface string `json:"interface"`
	// Addrs 为当前有效的地址，按剩余有效期从长到短排列
	Addrs []string `json:"addrs"`
	// Address 为不填筛选正则时会选用的地址（第一个公网地址），没有时为空
	Address string `json:"address"`
}

// NormalizeDUID 去掉 DUID 中的分隔符（冒号、横线、空白）并转为小写，便于与 odhcpd 输出比较。
func NormalizeDUID(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		switch r {
		case ':', '-', ' ', '\t':
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// validateDUID 校验规范化后的 DUID：非空、十六进制、字节完整且不超过最大长度。
func validateDUID(duid string) error {
	if duid == "" {
		return errors.New("请选择设备或填写 DUID")
	}
	if len(duid) > maxDUIDHexLen || len(duid)%2 != 0 {
		return fmt.Errorf("DUID %q 格式无效", duid)
	}
	for _, r := range duid {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return fmt.Errorf("DUID %q 格式无效", duid)
		}
	}
	return nil
}

// readDHCPv6Leases 读取当前所有 DHCPv6 租约，测试中可替换。
var readDHCPv6Leases = loadDHCPv6Leases

// loadDHCPv6Leases 优先通过 ubus 读取，失败时回退到租约文件。
func loadDHCPv6Leases(ctx context.Context) ([]dhcpv6Lease, error) {
	// 演示实例对公众开放：返回文档保留地址的示例设备，不读取宿主机的真实租约
	if demo.Enabled() {
		return demoDHCPv6Leases(), nil
	}
	if runtime.GOOS != "linux" {
		return nil, ErrDHCPv6Unsupported
	}
	var errs []string
	if _, err := exec.LookPath("ubus"); err == nil {
		out, err := runFixed(ctx, "ubus", "call", "dhcp", "ipv6leases")
		if err == nil {
			leases, perr := parseUbusIPv6Leases(out)
			if perr == nil {
				return leases, nil
			}
			errs = append(errs, "ubus: "+perr.Error())
		} else {
			// odhcpd 未运行时 ubus 返回 "Command failed: Not found"
			errs = append(errs, "ubus call dhcp ipv6leases: "+err.Error())
		}
	}
	for _, path := range odhcpdLeaseFiles(ctx) {
		f, err := os.Open(path)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				errs = append(errs, fmt.Sprintf("读取 %s 失败: %v", path, err))
			}
			continue
		}
		data, err := io.ReadAll(io.LimitReader(f, maxLeaseOutput))
		f.Close()
		if err != nil {
			errs = append(errs, fmt.Sprintf("读取 %s 失败: %v", path, err))
			continue
		}
		return parseOdhcpdLeaseFile(data, time.Now()), nil
	}
	if len(errs) == 0 {
		// 既没有 ubus 也没有租约文件，多半不是 OpenWrt
		return nil, ErrDHCPv6Unsupported
	}
	return nil, fmt.Errorf("读取 DHCPv6 租约失败（请确认 odhcpd 已运行并开启 DHCPv6 服务）: %s", strings.Join(errs, "; "))
}

// odhcpdLeaseFiles 返回依次尝试的 odhcpd 租约文件：uci 配置的 dhcp.odhcpd.leasefile 优先，
// 其后是各版本的默认位置（25.12 为 /tmp/odhcpd.leases，24.10 及更早为 /tmp/hosts/odhcpd）。
func odhcpdLeaseFiles(ctx context.Context) []string {
	paths := make([]string, 0, 3)
	if _, err := exec.LookPath("uci"); err == nil {
		if out, err := runFixed(ctx, "uci", "-q", "get", "dhcp.odhcpd.leasefile"); err == nil {
			p := strings.TrimSpace(string(out))
			// 只接受绝对路径，避免配置异常时读到相对路径下的文件
			if strings.HasPrefix(p, "/") {
				paths = append(paths, p)
			}
		}
	}
	for _, p := range []string{defaultOdhcpdLeaseFile, legacyOdhcpdLeaseFile} {
		if !containsString(paths, p) {
			paths = append(paths, p)
		}
	}
	return paths
}

// runFixed 以固定参数执行只读命令，限时 10 秒并限制输出大小。
func runFixed(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	script.Prepare(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &limitedBuffer{buf: &stdout, n: maxLeaseOutput}
	cmd.Stderr = &limitedBuffer{buf: &stderr, n: 4096}
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, fmt.Errorf("%w: %s", err, msg)
		}
		return nil, err
	}
	return stdout.Bytes(), nil
}

// limitedBuffer 只保留前 n 字节，超出部分丢弃但不报错，避免子进程因管道写失败而阻塞。
type limitedBuffer struct {
	buf *bytes.Buffer
	n   int
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	if rest := l.n - l.buf.Len(); rest > 0 {
		if len(p) > rest {
			l.buf.Write(p[:rest])
		} else {
			l.buf.Write(p)
		}
	}
	return len(p), nil
}

// ubusIPv6Leases 对应 `ubus call dhcp ipv6leases` 的输出。
type ubusIPv6Leases struct {
	Device map[string]struct {
		Leases []ubusIPv6Lease `json:"leases"`
	} `json:"device"`
}

type ubusIPv6Lease struct {
	DUID     string      `json:"duid"`
	IAID     json.Number `json:"iaid"`
	Hostname string      `json:"hostname"`
	Valid    json.Number `json:"valid"`
	// IA_NA 的地址在 ipv6-addr 中；IA_PD 下发的是前缀（ipv6-prefix），不是设备自身地址，不读取
	Addrs []struct {
		Address string      `json:"address"`
		Valid   json.Number `json:"valid-lifetime"`
	} `json:"ipv6-addr"`
}

// parseUbusIPv6Leases 解析 odhcpd 的 ubus 输出，跳过已过期的租约与地址。
func parseUbusIPv6Leases(data []byte) ([]dhcpv6Lease, error) {
	var raw ubusIPv6Leases
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("解析 odhcpd 租约失败: %w", err)
	}
	ifaces := make([]string, 0, len(raw.Device))
	for name := range raw.Device {
		ifaces = append(ifaces, name)
	}
	// map 无序，按接口名排序保证结果稳定
	sort.Strings(ifaces)
	var out []dhcpv6Lease
	for _, name := range ifaces {
		for _, l := range raw.Device[name].Leases {
			leaseValid := lifetime(l.Valid, infiniteLifetime)
			if expired(leaseValid) {
				continue
			}
			lease := dhcpv6Lease{
				Interface: name,
				DUID:      NormalizeDUID(l.DUID),
				IAID:      parseIAID(l.IAID),
				Hostname:  strings.TrimSpace(l.Hostname),
			}
			for _, a := range l.Addrs {
				addr, err := netip.ParseAddr(a.Address)
				if err != nil || !addr.Is6() || addr.Is4In6() {
					continue
				}
				valid := lifetime(a.Valid, leaseValid)
				if expired(valid) {
					continue
				}
				lease.Addrs = append(lease.Addrs, leaseAddr{Addr: addr, Valid: valid})
			}
			if lease.DUID == "" || len(lease.Addrs) == 0 {
				continue
			}
			out = append(out, lease)
		}
	}
	return out, nil
}

// lifetime 把 ubus 输出的有效期转成秒数，字段缺失时用 fallback。
// odhcpd 以有符号 32 位整数输出 u32，永久有效显示为 -1。
func lifetime(n json.Number, fallback int64) int64 {
	if n == "" {
		return fallback
	}
	v, err := n.Int64()
	if err != nil {
		return fallback
	}
	return v
}

// expired 判断剩余有效期是否已用完（-1 表示永久有效）。
func expired(valid int64) bool {
	return valid != infiniteLifetime && valid <= 0
}

// parseIAID 解析 IAID；odhcpd 以有符号 32 位整数输出，负数还原为对应的无符号值。
func parseIAID(n json.Number) uint32 {
	v, err := n.Int64()
	if err != nil {
		return 0
	}
	return uint32(v)
}

// parseOdhcpdLeaseFile 解析 odhcpd 租约文件。
// 每条 DHCPv6 租约一行（24.10 及更早的文件里夹有「地址 主机名」形式的 hosts 记录，直接跳过）：# <接口> <DUID> <IAID 十六进制> <主机名> <到期时间戳> <分配 ID> <前缀长度> <地址/长度>...
// 主机名未上报时为 "-"；到期时间戳 -1 表示永久，0 表示已过期；前缀长度不是 128 的是 IA_PD 前缀，跳过。
func parseOdhcpdLeaseFile(data []byte, now time.Time) []dhcpv6Lease {
	var out []dhcpv6Lease
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 9 || f[0] != "#" {
			continue
		}
		// odhcpd 兼任 DHCPv4 服务器时 IPv4 租约的 IAID 列写 ipv4
		if f[3] == "ipv4" || f[7] != "128" {
			continue
		}
		until, err := strconv.ParseInt(f[5], 10, 64)
		if err != nil {
			continue
		}
		var valid int64 = infiniteLifetime
		if until != infiniteLifetime {
			valid = until - now.Unix()
		}
		if expired(valid) {
			continue
		}
		iaid, _ := strconv.ParseUint(f[3], 16, 32)
		host := f[4]
		// 主机名被判定为不合法时 odhcpd 会追加 -broken 后缀
		host = strings.TrimSuffix(host, "-broken")
		if host == "-" {
			host = ""
		}
		lease := dhcpv6Lease{Interface: f[1], DUID: NormalizeDUID(f[2]), IAID: uint32(iaid), Hostname: host}
		for _, s := range f[8:] {
			p, err := netip.ParsePrefix(s)
			if err != nil {
				continue
			}
			if a := p.Addr(); a.Is6() && !a.Is4In6() {
				lease.Addrs = append(lease.Addrs, leaseAddr{Addr: a, Valid: valid})
			}
		}
		if lease.DUID != "" && len(lease.Addrs) > 0 {
			out = append(out, lease)
		}
	}
	return out
}

// leaseCandidates 收集指定 DUID 所有租约中的地址，按剩余有效期从长到短排序（永久有效的排最前）并去重。
func leaseCandidates(leases []dhcpv6Lease, duid string) []netip.Addr {
	duid = NormalizeDUID(duid)
	var addrs []leaseAddr
	for _, l := range leases {
		if l.DUID == duid {
			addrs = append(addrs, l.Addrs...)
		}
	}
	return sortLeaseAddrs(addrs)
}

// sortLeaseAddrs 按剩余有效期从长到短排序并去重，有效期相同时公网地址在前，其余保持原有顺序。
func sortLeaseAddrs(addrs []leaseAddr) []netip.Addr {
	rank := func(v int64) int64 {
		if v == infiniteLifetime {
			return 1 << 62
		}
		return v
	}
	sort.SliceStable(addrs, func(i, j int) bool {
		ri, rj := rank(addrs[i].Valid), rank(addrs[j].Valid)
		if ri != rj {
			return ri > rj
		}
		return IsPublic(addrs[i].Addr) && !IsPublic(addrs[j].Addr)
	})
	seen := make(map[netip.Addr]bool, len(addrs))
	out := make([]netip.Addr, 0, len(addrs))
	for _, a := range addrs {
		if !seen[a.Addr] {
			seen[a.Addr] = true
			out = append(out, a.Addr)
		}
	}
	return out
}

// fromDHCPLease 读取租约并返回指定 DUID 的候选地址。
func fromDHCPLease(ctx context.Context, duid string) ([]netip.Addr, error) {
	leases, err := readDHCPv6Leases(ctx)
	if err != nil {
		return nil, err
	}
	cands := leaseCandidates(leases, duid)
	if len(cands) == 0 {
		return nil, fmt.Errorf("没有找到 DUID 为 %s 的有效 DHCPv6 租约", NormalizeDUID(duid))
	}
	return cands, nil
}

// ListDHCPv6Devices 列出当前持有有效 DHCPv6 租约的设备，按 DUID 汇总，供界面选择。
func ListDHCPv6Devices(ctx context.Context) ([]DHCPv6Device, error) {
	leases, err := readDHCPv6Leases(ctx)
	if err != nil {
		return nil, err
	}
	return groupDevices(leases), nil
}

// groupDevices 把租约按 DUID 汇总，结果按主机名、DUID 排序（没有主机名的排在后面）。
func groupDevices(leases []dhcpv6Lease) []DHCPv6Device {
	type acc struct {
		dev    DHCPv6Device
		ifaces []string
		addrs  []leaseAddr
	}
	byDUID := map[string]*acc{}
	var order []string
	for _, l := range leases {
		a := byDUID[l.DUID]
		if a == nil {
			a = &acc{dev: DHCPv6Device{DUID: l.DUID}}
			byDUID[l.DUID] = a
			order = append(order, l.DUID)
		}
		if a.dev.Hostname == "" {
			a.dev.Hostname = l.Hostname
		}
		if !containsString(a.ifaces, l.Interface) {
			a.ifaces = append(a.ifaces, l.Interface)
		}
		a.addrs = append(a.addrs, l.Addrs...)
	}
	out := make([]DHCPv6Device, 0, len(order))
	for _, duid := range order {
		a := byDUID[duid]
		a.dev.Interface = strings.Join(a.ifaces, ",")
		a.dev.Addrs = []string{}
		for _, addr := range sortLeaseAddrs(a.addrs) {
			a.dev.Addrs = append(a.dev.Addrs, addr.String())
			if a.dev.Address == "" && IsPublic(addr) {
				a.dev.Address = addr.String()
			}
		}
		out = append(out, a.dev)
	}
	sort.SliceStable(out, func(i, j int) bool {
		hi, hj := strings.ToLower(out[i].Hostname), strings.ToLower(out[j].Hostname)
		if (hi == "") != (hj == "") {
			return hi != ""
		}
		if hi != hj {
			return hi < hj
		}
		return out[i].DUID < out[j].DUID
	})
	return out
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// demoDHCPv6Leases 返回演示模式下的示例租约，地址全部取自文档保留地址段。
func demoDHCPv6Leases() []dhcpv6Lease {
	return []dhcpv6Lease{
		{Interface: "br-lan", DUID: "000100012f3c5a7b02420a000002", IAID: 1, Hostname: "nas", Addrs: []leaseAddr{
			{Addr: netip.MustParseAddr("2001:db8:10::2a3"), Valid: 43200},
			{Addr: netip.MustParseAddr("fd00:db8::2a3"), Valid: 43200},
		}},
		{Interface: "br-lan", DUID: "0004a1b2c3d4e5f60718293a4b5c6d7e8f90", IAID: 2, Hostname: "", Addrs: []leaseAddr{
			{Addr: netip.MustParseAddr("2001:db8:10::5c1"), Valid: 3600},
		}},
	}
}

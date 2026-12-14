package ipsource

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ubusSample 按 odhcpd 的 `ubus call dhcp ipv6leases` 输出格式构造：
// 两个接口；nas 有两个 IAID、每个租约同时带 ULA 与公网地址；phone 没有主机名；
// old 的租约已过期（valid 为负）；pd 只有 IA_PD 前缀；forever 永久有效。
const ubusSample = `{
	"device": {
		"br-lan": {
			"leases": [
				{
					"duid": "00010001AABBCCDD0242AC110002",
					"iaid": 1,
					"hostname": "nas",
					"accept-reconf": false,
					"assigned": 675,
					"flags": ["bound"],
					"ipv6-addr": [
						{"address": "fd12:3456::2a3", "preferred-lifetime": 3000, "valid-lifetime": 3500},
						{"address": "2408:8207:1234:5678::2a3", "preferred-lifetime": 3000, "valid-lifetime": 3500}
					],
					"valid": 3500
				},
				{
					"duid": "00010001aabbccdd0242ac110002",
					"iaid": -2,
					"hostname": "nas",
					"assigned": 1234,
					"flags": ["bound"],
					"ipv6-addr": [
						{"address": "2408:8207:1234:5678::4d2", "preferred-lifetime": 6000, "valid-lifetime": 7000}
					],
					"valid": 7000
				},
				{
					"duid": "0004a1b2c3d4e5f60718293a4b5c6d7e8f90",
					"iaid": 3,
					"hostname": "",
					"assigned": 99,
					"flags": ["bound"],
					"ipv6-addr": [
						{"address": "fe80::99", "preferred-lifetime": 100, "valid-lifetime": 200},
						{"address": "2408:8207:1234:5678::63", "preferred-lifetime": 100, "valid-lifetime": 200}
					],
					"valid": 200
				},
				{
					"duid": "000300010242ac110009",
					"iaid": 4,
					"hostname": "old",
					"assigned": 9,
					"flags": ["bound"],
					"ipv6-addr": [
						{"address": "2408:8207:1234:5678::9", "preferred-lifetime": 0, "valid-lifetime": 0}
					],
					"valid": -5
				},
				{
					"duid": "000300010242ac11000a",
					"iaid": 5,
					"hostname": "pd",
					"assigned": 1,
					"flags": ["bound"],
					"ipv6-prefix": [
						{"address": "2408:8207:1234:5601::", "preferred-lifetime": 3000, "valid-lifetime": 3500, "prefix-length": 64}
					],
					"valid": 3500
				}
			]
		},
		"br-guest": {
			"leases": [
				{
					"duid": "000300010242ac11000b",
					"iaid": 6,
					"hostname": "forever",
					"ipv6-addr": [
						{"address": "2408:8207:1234:9999::b", "preferred-lifetime": -1, "valid-lifetime": -1}
					],
					"valid": -1
				}
			]
		}
	}
}`

func TestParseUbusIPv6Leases(t *testing.T) {
	leases, err := parseUbusIPv6Leases([]byte(ubusSample))
	if err != nil {
		t.Fatal(err)
	}
	// 过期租约与只有前缀的 IA_PD 不应出现
	if len(leases) != 4 {
		t.Fatalf("应解析出 4 条有效租约，实际 %d: %+v", len(leases), leases)
	}
	// 接口按名称排序：br-guest 在前
	if leases[0].Interface != "br-guest" || leases[0].Addrs[0].Valid != infiniteLifetime {
		t.Fatalf("永久租约解析错误: %+v", leases[0])
	}
	nas := leases[1]
	if nas.DUID != "00010001aabbccdd0242ac110002" || nas.Hostname != "nas" || len(nas.Addrs) != 2 {
		t.Fatalf("DUID 应转为小写、两个地址都保留: %+v", nas)
	}
	if leases[2].IAID != 0xfffffffe {
		t.Fatalf("负数 IAID 应还原为无符号值: %d", leases[2].IAID)
	}
	if leases[3].Hostname != "" {
		t.Fatalf("没有主机名时应为空: %+v", leases[3])
	}
	for _, l := range leases {
		if l.Hostname == "old" || l.Hostname == "pd" {
			t.Fatalf("不应包含过期租约或 IA_PD: %+v", l)
		}
	}
	if _, err := parseUbusIPv6Leases([]byte("Command failed: Not found")); err == nil {
		t.Fatal("非 JSON 输出应报错")
	}
	empty, err := parseUbusIPv6Leases([]byte(`{"device":{}}`))
	if err != nil || len(empty) != 0 {
		t.Fatalf("没有租约时应返回空列表: %v %v", empty, err)
	}
}

func TestLeaseCandidates(t *testing.T) {
	leases, err := parseUbusIPv6Leases([]byte(ubusSample))
	if err != nil {
		t.Fatal(err)
	}
	// DUID 匹配不区分大小写，允许冒号分隔
	got := leaseCandidates(leases, "00:01:00:01:AA:BB:CC:DD:02:42:AC:11:00:02")
	// 有效期相同时公网地址排在 ULA 前面
	want := []string{"2408:8207:1234:5678::4d2", "2408:8207:1234:5678::2a3", "fd12:3456::2a3"}
	if len(got) != len(want) {
		t.Fatalf("候选数量错误: %v", got)
	}
	for i := range want {
		if got[i].String() != want[i] {
			t.Fatalf("候选应按剩余有效期从长到短排列: %v", got)
		}
	}
	// 默认只取公网地址：跳过 ULA
	a, err := pick(got, IPv6, "")
	if err != nil || a.String() != "2408:8207:1234:5678::4d2" {
		t.Fatalf("默认应取有效期最长的公网地址: %v %v", a, err)
	}
	// 正则可以刻意选择 ULA
	a, err = pick(got, IPv6, `^fd`)
	if err != nil || a.String() != "fd12:3456::2a3" {
		t.Fatalf("正则应能选中 ULA: %v %v", a, err)
	}
	if c := leaseCandidates(leases, "000300010242ac110009"); len(c) != 0 {
		t.Fatalf("过期租约不应产生候选: %v", c)
	}
}

func TestGetDHCPLease(t *testing.T) {
	readDHCPv6Leases = func(context.Context) ([]dhcpv6Lease, error) {
		return parseUbusIPv6Leases([]byte(ubusSample))
	}
	defer func() { readDHCPv6Leases = loadDHCPv6Leases }()
	ctx := context.Background()

	a, err := Get(ctx, Source{Enable: true, Type: TypeDHCPLease, DUID: "0004A1B2C3D4E5F60718293A4B5C6D7E8F90"}, IPv6)
	if err != nil || a.String() != "2408:8207:1234:5678::63" {
		t.Fatalf("应取到无主机名设备的公网地址（跳过链路本地）: %v %v", a, err)
	}
	if _, err := Get(ctx, Source{Enable: true, Type: TypeDHCPLease, DUID: "0003000100000000"}, IPv6); err == nil || !strings.Contains(err.Error(), "0003000100000000") {
		t.Fatalf("没有匹配的 DUID 时应报错并带上 DUID: %v", err)
	}
	if _, err := Get(ctx, Source{Enable: true, Type: TypeDHCPLease, DUID: "00010001aabbccdd0242ac110002"}, IPv4); err == nil {
		t.Fatal("IPv4 不能使用 DHCPv6 租约")
	}
	// 只有 ULA 时默认报错
	readDHCPv6Leases = func(context.Context) ([]dhcpv6Lease, error) {
		return parseUbusIPv6Leases([]byte(`{"device":{"br-lan":{"leases":[{"duid":"0003000102","iaid":1,"hostname":"x","ipv6-addr":[{"address":"fd00::5","valid-lifetime":100}],"valid":100}]}}}`))
	}
	if _, err := Get(ctx, Source{Enable: true, Type: TypeDHCPLease, DUID: "0003000102"}, IPv6); err == nil {
		t.Fatal("只有 ULA 且未填正则时应报错")
	}
	// 读取失败的错误原样返回
	readDHCPv6Leases = func(context.Context) ([]dhcpv6Lease, error) { return nil, ErrDHCPv6Unsupported }
	if _, err := Get(ctx, Source{Enable: true, Type: TypeDHCPLease, DUID: "0003000102"}, IPv6); !errors.Is(err, ErrDHCPv6Unsupported) {
		t.Fatalf("应返回不支持的错误: %v", err)
	}
}

func TestParseOdhcpdLeaseFile(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	data := strings.Join([]string{
		"# br-lan 00010001aabbccdd0242ac110002 1 nas 1800003500 2a3 128 2408:8207:1234:5678::2a3/128 fd12:3456::2a3/128 ",
		"# br-lan 0004A1B2C3D4E5F60718293A4B5C6D7E8F90 fffffffe - 1800000200 63 128 2408:8207:1234:5678::63/128 ",
		"# br-lan 000300010242ac110009 4 old 1799999000 9 128 2408:8207:1234:5678::9/128 ",
		"# br-lan 000300010242ac11000a 5 pd 1800003500 1 64 2408:8207:1234:5601::/64 ",
		"# br-lan 000300010242ac11000b 6 bad-broken -1 b 128 2408:8207:1234:5678::b/128 ",
		"# br-lan 000300010242ac11000c 0 expired0 0 c 128 2408:8207:1234:5678::c/128 ",
		"# br-lan 01:02:03:04:05:06 ipv4 router 1800003500 1 32 192.168.1.5/32 ",
		"2408:8207:1234:5678::2a3 nas",
		"",
	}, "\n")
	leases := parseOdhcpdLeaseFile([]byte(data), now)
	if len(leases) != 3 {
		t.Fatalf("应解析出 3 条有效租约，实际 %d: %+v", len(leases), leases)
	}
	if leases[0].Hostname != "nas" || len(leases[0].Addrs) != 2 || leases[0].Addrs[0].Valid != 3500 {
		t.Fatalf("租约解析错误: %+v", leases[0])
	}
	if leases[1].Hostname != "" || leases[1].DUID != "0004a1b2c3d4e5f60718293a4b5c6d7e8f90" || leases[1].IAID != 0xfffffffe {
		t.Fatalf("无主机名租约解析错误: %+v", leases[1])
	}
	if leases[2].Hostname != "bad" || leases[2].Addrs[0].Valid != infiniteLifetime {
		t.Fatalf("永久租约与 -broken 后缀处理错误: %+v", leases[2])
	}
}

func TestGroupDevices(t *testing.T) {
	leases, err := parseUbusIPv6Leases([]byte(ubusSample))
	if err != nil {
		t.Fatal(err)
	}
	devs := groupDevices(leases)
	if len(devs) != 3 {
		t.Fatalf("应按 DUID 汇总为 3 台设备: %+v", devs)
	}
	// 有主机名的按名称排序在前，没有主机名的在后
	if devs[0].Hostname != "forever" || devs[1].Hostname != "nas" || devs[2].Hostname != "" {
		t.Fatalf("排序错误: %+v", devs)
	}
	nas := devs[1]
	if len(nas.Addrs) != 3 || nas.Address != "2408:8207:1234:5678::4d2" || nas.Interface != "br-lan" {
		t.Fatalf("设备汇总错误: %+v", nas)
	}
	if devs[0].Interface != "br-guest" {
		t.Fatalf("接口错误: %+v", devs[0])
	}
}

func TestValidateDHCPLease(t *testing.T) {
	s := Source{Enable: true, Type: TypeDHCPLease, DUID: " 00:01:00:01:AA:BB "}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if s.DUID != "00010001aabb" {
		t.Fatalf("保存时应规范化 DUID: %q", s.DUID)
	}
	for _, bad := range []string{"", "  ", "xyz123", "abc", strings.Repeat("ab", 131)} {
		s := Source{Enable: true, Type: TypeDHCPLease, DUID: bad}
		if err := s.Validate(); err == nil {
			t.Fatalf("DUID %q 应校验失败", bad)
		}
	}
	s = Source{Enable: true, Type: TypeDHCPLease, DUID: "0001", Regex: "("}
	if err := s.Validate(); err == nil {
		t.Fatal("无效正则应校验失败")
	}
	// 未启用时不校验
	s = Source{Enable: false, Type: TypeDHCPLease}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLimitedBuffer(t *testing.T) {
	var b bytes.Buffer
	lb := &limitedBuffer{buf: &b, n: 5}
	for _, p := range []string{"abc", "defg", "hij"} {
		if n, err := lb.Write([]byte(p)); err != nil || n != len(p) {
			t.Fatalf("超出上限也应报告全部写入: %d %v", n, err)
		}
	}
	if b.String() != "abcde" {
		t.Fatalf("只应保留前 5 字节: %q", b.String())
	}
}

// 以下用例使用在 OpenWrt 25.12 与 24.10 容器中由 odhcpd 实际生成的输出（testdata/），地址为 ULA。
func TestRealOdhcpdSamples(t *testing.T) {
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	// 25.12：gamma 用两个 IAID 各拿到一个地址，一个设备没有主机名，IAID 为负数
	leases, err := parseUbusIPv6Leases(read("ubus-ipv6leases-25.12.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(leases) != 5 {
		t.Fatalf("25.12 样例应有 5 条租约: %d", len(leases))
	}
	devs := groupDevices(leases)
	if len(devs) != 4 || devs[0].Hostname != "alpha" || devs[1].Hostname != "gamma" || devs[3].Hostname != "" {
		t.Fatalf("25.12 设备汇总错误: %+v", devs)
	}
	if len(devs[1].Addrs) != 2 || devs[1].Addrs[0] != "fd08:2d14:80da::756" || devs[1].Address != "" {
		t.Fatalf("gamma 应有两个地址且没有公网地址: %+v", devs[1])
	}
	cands := leaseCandidates(leases, "00030001F6E60BE9DA81")
	if _, err := pick(cands, IPv6, ""); err == nil {
		t.Fatal("只有 ULA 时默认应报错")
	}
	if a, err := pick(cands, IPv6, "::755$"); err != nil || a.String() != "fd08:2d14:80da::755" {
		t.Fatalf("正则应能选中指定 ULA: %v %v", a, err)
	}

	// 25.12 租约文件：static1 的短租约已过期，其余与 ubus 输出一致
	fileLeases := parseOdhcpdLeaseFile(read("odhcpd.leases-25.12"), time.Unix(1797260000, 0))
	if len(fileLeases) != 4 {
		t.Fatalf("25.12 租约文件应有 4 条未过期租约: %+v", fileLeases)
	}
	if fileLeases[0].DUID != "00030001969515bb4720" || fileLeases[0].Hostname != "" || fileLeases[0].IAID != 0xa1a5b3d2 {
		t.Fatalf("租约文件解析错误: %+v", fileLeases[0])
	}

	// 24.10：结构相同；租约文件 /tmp/hosts/odhcpd 夹有 hosts 记录
	leases, err = parseUbusIPv6Leases(read("ubus-ipv6leases-24.10.json"))
	if err != nil || len(leases) != 3 || leases[0].Hostname != "" {
		t.Fatalf("24.10 样例解析错误: %+v %v", leases, err)
	}
	fileLeases = parseOdhcpdLeaseFile(read("hosts-odhcpd-24.10"), time.Unix(1797260000, 0))
	if len(fileLeases) != 3 || fileLeases[1].Hostname != "clientstatic" || fileLeases[1].Addrs[0].Addr.String() != "fdc6:454a:59f1::dc7" {
		t.Fatalf("24.10 租约文件解析错误: %+v", fileLeases)
	}
}

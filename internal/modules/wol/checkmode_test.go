package wol

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/icmpprobe"
)

// TestValidateCheckMode 校验两种探测方式的地址格式要求，以及旧配置（没有 CheckMode）的兼容行为。
func TestValidateCheckMode(t *testing.T) {
	base := Device{Name: "pc", MACs: []string{"aa:bb:cc:dd:ee:ff"}}

	// 旧配置没有 CheckMode 字段，视为 tcp，要求 host:port
	d := base
	d.CheckAddr = "192.168.1.10:3389"
	if err := d.Validate(); err != nil {
		t.Fatalf("旧配置（空 CheckMode）应视为 tcp 通过校验: %v", err)
	}
	if d.CheckMode != CheckTCP {
		t.Fatalf("空 CheckMode 应补全为 tcp: %q", d.CheckMode)
	}

	// tcp 模式缺端口应报错
	d = base
	d.CheckMode = CheckTCP
	d.CheckAddr = "192.168.1.10"
	if err := d.Validate(); err == nil {
		t.Fatal("tcp 模式下地址缺端口应报错")
	}

	// icmp 模式只填主机，不带端口
	d = base
	d.CheckMode = CheckICMP
	d.CheckAddr = "192.168.1.10"
	if err := d.Validate(); err != nil {
		t.Fatalf("icmp 模式下只填主机应通过校验: %v", err)
	}

	// icmp 模式填域名也应通过（探测时再解析，不在校验阶段判断能否解析）
	d = base
	d.CheckMode = CheckICMP
	d.CheckAddr = "nas.lan"
	if err := d.Validate(); err != nil {
		t.Fatalf("icmp 模式下填域名应通过校验: %v", err)
	}

	// icmp 模式地址包含非法字符应报错
	d = base
	d.CheckMode = CheckICMP
	d.CheckAddr = "192.168.1.10\n恶意"
	if err := d.Validate(); err == nil {
		t.Fatal("icmp 模式下地址含非法字符应报错")
	}

	// icmp 模式带端口（从 tcp 切换过来遗留的写法）应报错，IPv6 地址可带方括号
	for _, addr := range []string{"192.168.1.10:3389", "[fe80::1]:22", "nas.lan:80"} {
		d = base
		d.CheckMode = CheckICMP
		d.CheckAddr = addr
		if err := d.Validate(); err == nil {
			t.Fatalf("icmp 模式下 %q 带端口应报错", addr)
		}
	}
	for addr, want := range map[string]string{"fe80::1%eth0": "fe80::1%eth0", "[fd00::1]": "fd00::1"} {
		d = base
		d.CheckMode = CheckICMP
		d.CheckAddr = addr
		if err := d.Validate(); err != nil || d.CheckAddr != want {
			t.Fatalf("icmp 模式下 %q 应通过并规范为 %q: %q %v", addr, want, d.CheckAddr, err)
		}
	}

	// 不支持的探测方式应报错
	d = base
	d.CheckMode = "udp"
	d.CheckAddr = "192.168.1.10"
	if err := d.Validate(); err == nil {
		t.Fatal("不支持的探测方式应报错")
	}
}

// TestProbeOnlineICMP 校验 ICMP 探测方式：本机回环应可达，无法解析的主机应判定为离线而不是报错中断。
func TestProbeOnlineICMP(t *testing.T) {
	if _, _, err := icmpprobe.Open(netip.MustParseAddr("127.0.0.1")); err != nil {
		t.Skipf("当前环境无法创建 ICMP 套接字: %v", err)
	}
	d := Device{CheckMode: CheckICMP, CheckAddr: "127.0.0.1"}
	if !probeOnline(context.Background(), d) {
		t.Fatal("ICMP 探测回环地址应判定为在线")
	}

	// 空主机解析必然失败（不依赖外部 DNS 行为，部分网络环境会把 NXDOMAIN 劫持到固定 IP，
	// 用保留域名测试会不稳定）；探测应判定为离线而不是 panic 或长时间阻塞
	d = Device{CheckMode: CheckICMP, CheckAddr: ""}
	start := time.Now()
	if probeOnline(context.Background(), d) {
		t.Fatal("无法解析的主机应判定为离线")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("域名解析失败不应长时间阻塞: %v", elapsed)
	}
}

// TestProbeOnlineTCPUnchanged 确认 tcp 模式的探测行为不受本次改动影响：连接不上视为离线。
func TestProbeOnlineTCPUnchanged(t *testing.T) {
	d := Device{CheckMode: CheckTCP, CheckAddr: "127.0.0.1:1"}
	if probeOnline(context.Background(), d) {
		t.Fatal("连接不上的端口应判定为离线")
	}
}

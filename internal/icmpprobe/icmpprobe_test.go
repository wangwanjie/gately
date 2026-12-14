package icmpprobe

import (
	"context"
	"net"
	"net/netip"
	"os"
	"testing"
	"time"
)

// TestReachableLoopback 验证回环地址可达；当前环境没有 NET_RAW 权限、也没放开
// net.ipv4.ping_group_range 时跳过（Open 会先返回错误）。
func TestReachableLoopback(t *testing.T) {
	addr := netip.MustParseAddr("127.0.0.1")
	if _, _, err := Open(addr); err != nil {
		t.Skipf("当前环境无法创建 ICMP 套接字: %v", err)
	}
	ok, err := Reachable(context.Background(), addr, 2*time.Second)
	if err != nil {
		t.Fatalf("探测回环地址不应报错: %v", err)
	}
	if !ok {
		t.Fatal("回环地址应判定为可达")
	}
}

// TestPeerIs 验证应答方地址比对：忽略 IPv6 区域与 IPv4 映射形式，其他地址不算。
func TestPeerIs(t *testing.T) {
	cases := []struct {
		peer   net.Addr
		target string
		want   bool
	}{
		{&net.IPAddr{IP: net.ParseIP("192.168.1.10")}, "192.168.1.10", true},
		{&net.UDPAddr{IP: net.ParseIP("192.168.1.10")}, "192.168.1.10", true},
		{&net.IPAddr{IP: net.ParseIP("::ffff:192.168.1.10")}, "192.168.1.10", true},
		{&net.IPAddr{IP: net.ParseIP("fe80::1"), Zone: "eth0"}, "fe80::1%eth0", true},
		{&net.IPAddr{IP: net.ParseIP("192.168.1.11")}, "192.168.1.10", false},
		{&net.TCPAddr{IP: net.ParseIP("192.168.1.10")}, "192.168.1.10", false},
	}
	for _, c := range cases {
		if got := peerIs(c.peer, netip.MustParseAddr(c.target)); got != c.want {
			t.Errorf("peerIs(%v, %s) = %v，应为 %v", c.peer, c.target, got, c.want)
		}
	}
}

// TestReachableIgnoresOtherReplies 验证同时探测在线与不可达的地址时，不可达的地址不会因为收到
// 别的探测的应答而被判成可达（原始套接字会收到本机所有回显应答）。
func TestReachableIgnoresOtherReplies(t *testing.T) {
	lo := netip.MustParseAddr("127.0.0.1")
	if _, _, err := Open(lo); err != nil {
		t.Skipf("当前环境无法创建 ICMP 套接字: %v", err)
	}
	// 默认用文档保留地址 192.0.2.1（TEST-NET-1）；可用 ICMPPROBE_UNREACHABLE 换成当前网络里确定没有应答的地址
	target := netip.MustParseAddr("192.0.2.1")
	if s := os.Getenv("ICMPPROBE_UNREACHABLE"); s != "" {
		target = netip.MustParseAddr(s)
	}
	// 部分网络（代理的 TUN、虚拟机网络）会代答任意地址，先单独探测一次，有应答就无法验证
	if ok, _ := Reachable(context.Background(), target, 500*time.Millisecond); ok {
		t.Skipf("%s 在当前网络有应答，无法验证", target)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		for ctx.Err() == nil {
			_, _ = Reachable(ctx, lo, 200*time.Millisecond)
		}
	}()
	ok, err := Reachable(context.Background(), target, time.Second)
	if err != nil {
		t.Skipf("无法探测: %v", err)
	}
	if ok {
		t.Fatal("不可达的地址不应因其他探测的应答被判为可达")
	}
}

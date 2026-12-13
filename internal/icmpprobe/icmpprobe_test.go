package icmpprobe

import (
	"context"
	"net/netip"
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

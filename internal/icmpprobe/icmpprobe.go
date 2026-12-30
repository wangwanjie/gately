// Package icmpprobe 封装 ICMP Echo（ping）探测的底层收发逻辑，供 nettools 的 ping 工具、
// 网络唤醒（WOL）的在线探测等多处复用。
package icmpprobe

import (
	"context"
	"net"
	"net/netip"
	"os"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

// Open 先尝试无特权的 UDP 型 ICMP 套接字，失败再尝试原始套接字。
func Open(target netip.Addr) (*icmp.PacketConn, bool, error) {
	v6 := target.Is6()
	nets := []string{"udp4", "ip4:icmp"}
	listen := "0.0.0.0"
	if v6 {
		nets = []string{"udp6", "ip6:ipv6-icmp"}
		listen = "::"
	}
	var firstErr error
	for _, n := range nets {
		c, err := icmp.ListenPacket(n, listen)
		if err == nil {
			return c, v6, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	return nil, v6, firstErr
}

// Echo 发送一个回显请求并等待应答，返回往返耗时与应答方地址。
func Echo(ctx context.Context, conn *icmp.PacketConn, target netip.Addr, v6 bool, id, seq int, timeout time.Duration) (time.Duration, string, error) {
	var typ icmp.Type = ipv4.ICMPTypeEcho
	proto := 1
	if v6 {
		typ, proto = ipv6.ICMPTypeEchoRequest, 58
	}
	msg := icmp.Message{Type: typ, Code: 0, Body: &icmp.Echo{ID: id, Seq: seq, Data: []byte("gately-ping")}}
	b, err := msg.Marshal(nil)
	if err != nil {
		return 0, "", err
	}
	// 原始套接字需要 IPAddr，UDP 型需要 UDPAddr；通过本地地址类型区分
	var dst net.Addr = &net.UDPAddr{IP: target.AsSlice()}
	_, raw := conn.LocalAddr().(*net.IPAddr)
	if raw {
		dst = &net.IPAddr{IP: target.AsSlice()}
	}
	start := time.Now()
	if _, err := conn.WriteTo(b, dst); err != nil {
		return 0, "", err
	}
	deadline := start.Add(timeout)
	buf := make([]byte, 1500)
	for {
		if ctx.Err() != nil {
			return 0, "", ctx.Err()
		}
		_ = conn.SetReadDeadline(deadline)
		n, peer, err := conn.ReadFrom(buf)
		if err != nil {
			return 0, "", err
		}
		rm, err := icmp.ParseMessage(proto, stripIPv4Header(buf[:n], v6))
		if err != nil {
			continue
		}
		if rm.Type != ipv4.ICMPTypeEchoReply && rm.Type != ipv6.ICMPTypeEchoReply {
			continue
		}
		echo, ok := rm.Body.(*icmp.Echo)
		if !ok || echo.Seq != seq {
			continue
		}
		// 原始套接字会收到本机所有的回显应答（例如并发探测其他设备的应答），需按 ID 与应答方地址过滤；
		// UDP 型套接字的 ID 由内核改写为本地端口，只按应答方地址过滤
		if raw && echo.ID != id {
			continue
		}
		if !peerIs(peer, target) {
			continue
		}
		host := peer.String()
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		return time.Since(start), host, nil
	}
}

// peerIs 判断应答方地址是否为探测目标（忽略 IPv6 区域与 IPv4 映射形式）。
func peerIs(peer net.Addr, target netip.Addr) bool {
	var ip net.IP
	switch a := peer.(type) {
	case *net.IPAddr:
		ip = a.IP
	case *net.UDPAddr:
		ip = a.IP
	default:
		return false
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return false
	}
	return addr.Unmap() == target.Unmap().WithZone("")
}

// Reachable 发送一次 ICMP Echo 并等待应答，在超时内收到应答视为可达。
// 没有 NET_RAW 权限、也没有放开 net.ipv4.ping_group_range 时无法创建套接字，返回的 error 说明原因，
// 调用方应把这种情况当作“无法探测”而不是“离线”处理。
func Reachable(ctx context.Context, target netip.Addr, timeout time.Duration) (bool, error) {
	conn, v6, err := Open(target)
	if err != nil {
		return false, err
	}
	defer conn.Close()
	pid := os.Getpid() & 0xffff
	_, _, err = Echo(ctx, conn, target, v6, pid, 1, timeout)
	return err == nil, nil
}

// stripIPv4Header 去掉报文前可能残留的 IPv4 头。macOS 上复用套接字探测回环地址时，
// 即使设置了 IP_STRIPHDR，内核也会从某个时刻起把 IP 头一并交上来。
// ICMP 首字节为类型，0x45~0x4f 均未分配，不会与正常的 ICMP 报文混淆。
func stripIPv4Header(b []byte, v6 bool) []byte {
	if v6 || len(b) < ipv4.HeaderLen || b[0]>>4 != 4 {
		return b
	}
	hdr := int(b[0]&0x0f) << 2
	if hdr < ipv4.HeaderLen || len(b) < hdr || b[9] != 1 {
		return b
	}
	return b[hdr:]
}

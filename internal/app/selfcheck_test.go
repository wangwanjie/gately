package app

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/ipsource"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/openports"
)

func TestPortCheck(t *testing.T) {
	// 端口关闭后可能被并行运行的其他测试进程立即占用，换端口重试几次，避免偶发失败
	for attempt := 0; attempt < 5; attempt++ {
		ln, err := net.Listen("tcp", ":0")
		if err != nil {
			t.Fatal(err)
		}
		port := ln.Addr().(*net.TCPAddr).Port
		r := portCheck(port)
		if r.Status != module.CheckInfo || r.Params["state"] != "inuse" || r.ID != "port."+strconv.Itoa(port) {
			ln.Close()
			t.Fatalf("占用的端口应为 info/inuse: %+v", r)
		}
		ln.Close()
		r = portCheck(port)
		if r.Status == module.CheckOK {
			return
		}
		t.Logf("端口 %d 关闭后仍被占用（可能被其他进程抢占），重试: %+v", port, r)
	}
	t.Fatal("空闲端口应为 ok：连续 5 次关闭后仍显示占用")
}

// issue 226：443 由 Gately 自己监听时，自检不应报告“已被占用”。
func TestPortCheckOwnListener(t *testing.T) {
	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	release := openports.Hold(ln.Addr())
	r := portCheck(port)
	if r.ID != "port.gately" || r.Status != module.CheckOK || r.Params["port"] != strconv.Itoa(port) {
		t.Fatalf("Gately 自己监听的端口应为正常: %+v", r)
	}
	release()
	if r = portCheck(port); r.Status != module.CheckInfo || r.Params["state"] != "inuse" {
		t.Fatalf("撤销登记后应视为其他程序占用: %+v", r)
	}
}

func TestNatChecks(t *testing.T) {
	old := listIfaceAddrs
	defer func() { listIfaceAddrs = old }()
	mk := func(name string, ips ...string) ifaceAddr {
		ia := ifaceAddr{name: name}
		for _, s := range ips {
			ia.addrs = append(ia.addrs, netip.MustParseAddr(s))
		}
		return ia
	}
	ids := func(rs []module.CheckResult) string {
		var out []string
		for _, r := range rs {
			out = append(out, r.ID)
		}
		return strings.Join(out, ",")
	}
	// 真实场景：内网 IPv4 + 直连公网 IPv6，另有 Tailscale 网卡（100.64.x 不应判为运营商 NAT）
	listIfaceAddrs = func() []ifaceAddr {
		return []ifaceAddr{
			mk("eth0", "192.168.1.8", "2001:db8:ac7:1::f93"),
			mk("tailscale0", "100.64.0.4", "fd7a:115c:a1e0::4"),
			mk("veth-odd", "100.64.0.9", "fd7a:115c:a1e0::9"),
		}
	}
	if got := ids(natChecks("198.51.100.3", "2001:db8:ac7:1::f93")); got != "net.direct6,net.behindNat4" {
		t.Fatalf("Tailscale 网卡不应触发 CGNAT，且应识别直连 IPv6: %s", got)
	}
	// 真正的运营商 NAT：普通网卡拿到 100.64.x
	listIfaceAddrs = func() []ifaceAddr { return []ifaceAddr{mk("eth0", "100.72.1.2")} }
	if got := ids(natChecks("203.0.113.7", "")); got != "net.behindNat,net.cgnat" {
		t.Fatalf("应判为运营商 NAT: %s", got)
	}
	// 运营商 NAT 同时有公网 IPv6：只说明 IPv4 位于 NAT 之后
	listIfaceAddrs = func() []ifaceAddr { return []ifaceAddr{mk("eth0", "100.72.1.2", "2001:db8::8")} }
	if got := ids(natChecks("203.0.113.7", "2001:db8::8")); got != "net.direct6,net.behindNat4,net.cgnat" {
		t.Fatalf("应只说明 IPv4 位于 NAT 之后: %s", got)
	}
	// 没有直接持有公网 IPv6（如容器 bridge 网络）时保持原提示
	listIfaceAddrs = func() []ifaceAddr { return []ifaceAddr{mk("eth0", "172.17.0.2")} }
	if got := ids(natChecks("203.0.113.7", "2001:db8::8")); got != "net.behindNat" {
		t.Fatalf("本机没有公网地址时应提示位于 NAT 之后: %s", got)
	}
	// 直接持有公网 IPv4
	listIfaceAddrs = func() []ifaceAddr { return []ifaceAddr{mk("ppp0", "203.0.113.7")} }
	if got := ids(natChecks("203.0.113.7", "")); got != "net.direct" {
		t.Fatalf("应判为直连公网: %s", got)
	}
	if got := natChecks("", ""); len(got) != 0 {
		t.Fatalf("没有公网地址时不应给出结论: %+v", got)
	}
}

func TestClockSkewFromDateHeader(t *testing.T) {
	// 返回 5 分钟前的 Date 头，模拟本机时钟偏快
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Date", time.Now().Add(-5*time.Minute).UTC().Format(http.TimeFormat))
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()
	old := ipsource.DefaultIPv4URLs
	ipsource.DefaultIPv4URLs = []string{"http://127.0.0.1:1/unreachable", srv.URL}
	defer func() { ipsource.DefaultIPv4URLs = old }()
	r := clockCheck(context.Background())
	if sec, _ := strconv.Atoi(r.Params["seconds"]); r.Status != module.CheckWarn || sec < 290 || sec > 310 {
		t.Fatalf("应检测到约 300 秒偏差（即使状态码非 2xx，且前一个地址不可达）: %+v", r)
	}
}

// 组网虚拟网卡识别：按网卡名或 Tailscale IPv6 地址段，普通网卡不算。
func TestIsOverlayIface(t *testing.T) {
	cg := []netip.Addr{netip.MustParseAddr("100.96.0.2")}
	for _, name := range []string{"tailscale0", "wt0", "zt3jnxxx", "utun4", "CloudflareWARP"} {
		if !isOverlayIface(ifaceAddr{name: name, addrs: cg}) {
			t.Errorf("%s 应识别为组网网卡", name)
		}
	}
	if !isOverlayIface(ifaceAddr{name: "tun9", addrs: []netip.Addr{netip.MustParseAddr("fd7a:115c:a1e0::5")}}) {
		t.Error("带 Tailscale IPv6 地址的网卡应识别为组网网卡")
	}
	for _, name := range []string{"eth0", "enp3s0", "br-lan", "pppoe-wan"} {
		if isOverlayIface(ifaceAddr{name: name, addrs: cg}) {
			t.Errorf("%s 不应识别为组网网卡", name)
		}
	}
}

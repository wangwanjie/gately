//go:build linux

package wireguard

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"syscall"

	"github.com/vishvananda/netlink"
)

// platformSupported 表示当前平台能运行 WireGuard 网卡。
const platformSupported = true

// kernelLink 是内核 WireGuard 网卡。
type kernelLink struct {
	name  string
	owned *ownedLinks
}

func (l *kernelLink) Name() string { return l.name }
func (l *kernelLink) Kind() string { return DriverKernel }

func (l *kernelLink) Close() error {
	err := deleteLink(l.name)
	if err == nil {
		l.owned.set(l.name, false)
	}
	return err
}

// deleteLink 删除网卡，不存在时视为成功。
func deleteLink(name string) error {
	lk, err := netlink.LinkByName(name)
	if err != nil {
		var nf netlink.LinkNotFoundError
		if errors.As(err, &nf) {
			return nil
		}
		return err
	}
	return netlink.LinkDel(lk)
}

// cleanupOwned 删除上次运行留下的内核网卡（进程异常退出时内核网卡不会自动消失）。
// 只删除类型为 wireguard 的同名网卡，网卡已被他人换成别的类型时只取消记录。
func cleanupOwned(owned *ownedLinks) {
	for _, name := range owned.list() {
		lk, err := netlink.LinkByName(name)
		if err == nil && lk.Type() == "wireguard" {
			_ = netlink.LinkDel(lk)
		}
		owned.set(name, false)
	}
}

// createLink 按驱动创建网卡：auto 先试内核网卡，内核不支持时改用用户态。
func createLink(spec linkSpec, owned *ownedLinks) (link, error) {
	if ifaceExists(spec.Name) {
		if !owned.has(spec.Name) {
			return nil, fmt.Errorf("网卡 %s 已存在且不是 Gately 创建的，请换一个网卡名: %w", spec.Name, errLinkExists)
		}
		// 上次运行留下的网卡：删除后重建，参数以本次为准
		if err := deleteLink(spec.Name); err != nil {
			return nil, fmt.Errorf("删除上次留下的网卡 %s 失败: %v", spec.Name, err)
		}
		owned.set(spec.Name, false)
	}
	if spec.Driver != DriverUserspace {
		l, err := createKernelLink(spec, owned)
		if err == nil {
			return l, nil
		}
		if spec.Driver == DriverKernel {
			return nil, err
		}
		spec.Log.Infof("内核 WireGuard 不可用（%v），改用内嵌的用户态实现", err)
	}
	return createUserLink(spec.Name, spec.MTU, spec.Log)
}

func createKernelLink(spec linkSpec, owned *ownedLinks) (link, error) {
	attrs := netlink.NewLinkAttrs()
	attrs.Name = spec.Name
	attrs.MTU = spec.MTU
	if err := netlink.LinkAdd(&netlink.Wireguard{LinkAttrs: attrs}); err != nil {
		switch {
		case errors.Is(err, syscall.EOPNOTSUPP), errors.Is(err, syscall.ENOTSUP):
			return nil, errors.New("内核没有 WireGuard 模块")
		case errors.Is(err, syscall.EPERM):
			return nil, errors.New("没有权限创建网卡（需要 root 或 NET_ADMIN）")
		}
		return nil, fmt.Errorf("创建内核网卡失败: %v", err)
	}
	owned.set(spec.Name, true)
	return &kernelLink{name: spec.Name, owned: owned}, nil
}

// prefixNet 把 netip.Prefix 转为 net.IPNet。
func prefixNet(p netip.Prefix) *net.IPNet {
	return &net.IPNet{IP: p.Addr().AsSlice(), Mask: net.CIDRMask(p.Bits(), p.Addr().BitLen())}
}

// applyNet 设置网卡的 MTU 与地址并启用网卡，按 cfg 增删路由。prev 为上一次添加的路由，不再需要的删除。
// 返回实际添加成功的路由；单条路由失败（例如与已有路由冲突）只记录警告，不影响其他路由。
func applyNet(name string, cfg netConfig, prev []netip.Prefix, warn func(string)) ([]netip.Prefix, error) {
	lk, err := netlink.LinkByName(name)
	if err != nil {
		return nil, fmt.Errorf("找不到网卡 %s: %v", name, err)
	}
	if lk.Attrs().MTU != cfg.MTU {
		if err := netlink.LinkSetMTU(lk, cfg.MTU); err != nil {
			return nil, fmt.Errorf("设置 MTU 失败: %v", err)
		}
	}
	// 地址：删除不再需要的，添加缺少的
	want := map[netip.Prefix]bool{}
	for _, a := range cfg.Addrs {
		want[a] = true
	}
	have := map[netip.Prefix]bool{}
	cur, _ := netlink.AddrList(lk, netlink.FAMILY_ALL)
	for _, a := range cur {
		p, ok := netipPrefix(a.IPNet)
		if !ok || p.Addr().IsLinkLocalUnicast() {
			continue
		}
		have[p] = true
		if !want[p] {
			_ = netlink.AddrDel(lk, &a)
		}
	}
	for _, a := range cfg.Addrs {
		if have[a] {
			continue
		}
		if err := netlink.AddrAdd(lk, &netlink.Addr{IPNet: prefixNet(a)}); err != nil && !errors.Is(err, syscall.EEXIST) {
			return nil, fmt.Errorf("添加地址 %s 失败: %v", a, err)
		}
	}
	if err := netlink.LinkSetUp(lk); err != nil {
		return nil, fmt.Errorf("启用网卡失败: %v", err)
	}
	// 路由
	wantR := map[netip.Prefix]bool{}
	for _, r := range cfg.Routes {
		wantR[r] = true
	}
	for _, r := range prev {
		if !wantR[r] {
			_ = netlink.RouteDel(&netlink.Route{LinkIndex: lk.Attrs().Index, Dst: prefixNet(r)})
		}
	}
	var added []netip.Prefix
	for _, r := range cfg.Routes {
		// 用 RouteAdd 而非 RouteReplace：对端的 AllowedIPs 误写成本机局域网网段时，替换会把局域网路由改到隧道里，
		// 本机（包括管理界面）随之断网。已有同一目标的路由时只在它属于本网卡时视为成功，否则提示冲突
		err := netlink.RouteAdd(&netlink.Route{LinkIndex: lk.Attrs().Index, Dst: prefixNet(r), Scope: netlink.SCOPE_LINK})
		if errors.Is(err, syscall.EEXIST) && routeOnLink(lk.Attrs().Index, r) {
			err = nil
		}
		if err != nil {
			if errors.Is(err, syscall.EEXIST) {
				warn(fmt.Sprintf("没有添加到 %s 的路由：系统中已有到该网段的路由，请检查对端的 AllowedIPs 是否与本机网络重叠", r))
			} else {
				warn(fmt.Sprintf("添加路由 %s 失败: %v", r, err))
			}
			continue
		}
		added = append(added, r)
	}
	return added, nil
}

// routeOnLink 判断主路由表中到 dst 的路由是否经过该网卡。
func routeOnLink(index int, dst netip.Prefix) bool {
	family := netlink.FAMILY_V4
	if dst.Addr().Is6() {
		family = netlink.FAMILY_V6
	}
	routes, err := netlink.RouteListFiltered(family, &netlink.Route{Dst: prefixNet(dst)}, netlink.RT_FILTER_DST)
	if err != nil {
		return false
	}
	for _, r := range routes {
		if r.LinkIndex == index {
			return true
		}
	}
	return false
}

// netipPrefix 把 net.IPNet 转为 netip.Prefix（保留主机位）。
func netipPrefix(n *net.IPNet) (netip.Prefix, bool) {
	if n == nil {
		return netip.Prefix{}, false
	}
	a, ok := netip.AddrFromSlice(n.IP)
	if !ok {
		return netip.Prefix{}, false
	}
	bits, _ := n.Mask.Size()
	return netip.PrefixFrom(a.Unmap(), bits), true
}

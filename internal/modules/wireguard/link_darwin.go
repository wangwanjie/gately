//go:build darwin

package wireguard

import (
	"context"
	"fmt"
	"net/netip"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// platformSupported 表示当前平台能运行 WireGuard 网卡。
const platformSupported = true

// cleanupOwned 在 macOS 上无事可做：只有用户态网卡，随进程退出消失。
func cleanupOwned(*ownedLinks) {}

// createLink 在 macOS 上只能创建用户态网卡，名称由系统分配（utunN），配置中的网卡名不生效。
func createLink(spec linkSpec, _ *ownedLinks) (link, error) {
	if spec.Driver == DriverKernel {
		return nil, fmt.Errorf("macOS 没有内核 WireGuard，请选择自动或用户态")
	}
	return createUserLink("utun", spec.MTU, spec.Log)
}

// run 执行系统命令，返回合并后的输出。
func run(name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %v %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// applyNet 用 ifconfig 与 route 设置地址和路由。utun 是点对点网卡，IPv4 地址需要同时给出对端地址（用本机地址），
// 网卡地址所在网段的路由也要手动添加。
func applyNet(name string, cfg netConfig, prev []netip.Prefix, warn func(string)) ([]netip.Prefix, error) {
	if err := run("/sbin/ifconfig", name, "mtu", strconv.Itoa(cfg.MTU)); err != nil {
		return nil, err
	}
	routes := append([]netip.Prefix{}, cfg.Routes...)
	for _, a := range cfg.Addrs {
		var err error
		if a.Addr().Is4() {
			err = run("/sbin/ifconfig", name, "inet", a.String(), a.Addr().String(), "alias")
		} else {
			err = run("/sbin/ifconfig", name, "inet6", a.String(), "alias")
		}
		if err != nil {
			return nil, err
		}
		if a.Bits() < a.Addr().BitLen() {
			routes = append(routes, a.Masked())
		}
	}
	if err := run("/sbin/ifconfig", name, "up"); err != nil {
		return nil, err
	}
	want := map[netip.Prefix]bool{}
	for _, r := range routes {
		want[r] = true
	}
	for _, r := range prev {
		if !want[r] {
			_ = run("/sbin/route", "-q", "-n", "delete", family(r), r.String(), "-interface", name)
		}
	}
	var added []netip.Prefix
	for _, r := range routes {
		if err := run("/sbin/route", "-q", "-n", "add", family(r), r.String(), "-interface", name); err != nil {
			if strings.Contains(err.Error(), "File exists") {
				added = append(added, r)
				continue
			}
			warn(fmt.Sprintf("添加路由 %s 失败: %v", r, err))
			continue
		}
		added = append(added, r)
	}
	return added, nil
}

func family(p netip.Prefix) string {
	if p.Addr().Is4() {
		return "-inet"
	}
	return "-inet6"
}

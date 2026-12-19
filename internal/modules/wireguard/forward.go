package wireguard

import "net/netip"

// fwdRules 是一个实例需要的转发与源地址转换规则。
type fwdRules struct {
	Iface string
	// Forward 为 false 时删除全部规则
	Forward    bool
	Masquerade bool
	// V4、V6 为做源地址转换的源网段（实例网卡地址所在网段）
	V4, V6 []netip.Prefix
	// HasV6 表示有对端经本机转发 IPv6（需要打开 IPv6 转发）
	HasV6 bool
}

// prefixesByFamily 把网段按地址族拆开。
func prefixesByFamily(ps []netip.Prefix) (v4, v6 []netip.Prefix) {
	for _, p := range ps {
		if p.Addr().Is4() {
			v4 = append(v4, p)
		} else {
			v6 = append(v6, p)
		}
	}
	return
}

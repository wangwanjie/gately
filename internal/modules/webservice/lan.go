package webservice

import "net/netip"

// 内网判断：导航面板的内外网与站点准入的“局域网地址无需放行”共用同一口径——
// 私有地址、链路本地地址，加上全局设置的额外内网网段（Settings.LANCIDRs）与各自额外指定的网段。
// 回环地址只在导航面板算内网：准入时同机的 frpc、cloudflared 等转发进来的访客都显示为回环地址，见 knockLAN。

// setLANNets 替换全局额外内网网段；无效条目在保存时已被拒绝，这里解析失败时按空列表处理。
func (a *authenticator) setLANNets(list []string) {
	ps, _ := parsePrefixes(list)
	a.lanNets.Store(&ps)
}

// inGlobalLAN 判断地址是否属于全局额外内网网段。a 需已还原为 IPv4（Unmap）。
func (a *authenticator) inGlobalLAN(addr netip.Addr) bool {
	if a == nil {
		return false
	}
	ps := a.lanNets.Load()
	if ps == nil {
		return false
	}
	for _, p := range *ps {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

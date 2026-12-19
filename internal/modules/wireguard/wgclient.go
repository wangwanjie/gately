package wireguard

import "golang.zx2c4.com/wireguard/wgctrl/wgtypes"

// wgClient 读写 WireGuard 网卡的配置与状态。wgctrl 在 FreeBSD 等平台上无法编译，只在支持的平台上引用（见 wgclient_unix.go）。
type wgClient interface {
	Device(name string) (*wgtypes.Device, error)
	ConfigureDevice(name string, cfg wgtypes.Config) error
	Close() error
}

//go:build linux || darwin

package wireguard

import (
	"fmt"
	"net"
	"strings"
	"sync"

	"github.com/wangwanjie/gately/internal/logbuf"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/ipc"
	"golang.zx2c4.com/wireguard/tun"
)

// userLink 是内嵌 wireguard-go 创建的用户态网卡。它打开与 wireguard-go 相同的控制套接字
// （/var/run/wireguard/<网卡名>.sock），配置与状态统一经 wgctrl 读写，系统里的 wg 命令也能查看。
type userLink struct {
	name string
	dev  *device.Device
	uapi net.Listener
	once sync.Once
}

func (l *userLink) Name() string { return l.name }
func (l *userLink) Kind() string { return DriverUserspace }

func (l *userLink) Close() error {
	l.once.Do(func() {
		if l.uapi != nil {
			l.uapi.Close()
		}
		// Close 同时关闭 TUN 设备，网卡随之消失
		l.dev.Close()
	})
	return nil
}

// deviceLogger 把 wireguard-go 的日志写入实例日志：错误照常记录，详细日志只在调试级别记录。
func deviceLogger(log *logbuf.Logger) *device.Logger {
	return &device.Logger{
		Verbosef: func(format string, args ...any) {
			// 握手等详细日志较多，未开启调试级别时不格式化
			if !log.Enabled("debug") {
				return
			}
			log.Debugf("%s", strings.TrimSpace(fmt.Sprintf(format, args...)))
		},
		Errorf: func(format string, args ...any) {
			log.Warnf("%s", strings.TrimSpace(fmt.Sprintf(format, args...)))
		},
	}
}

// createUserLink 创建 TUN 网卡并启动 wireguard-go。name 为 utun 时由 macOS 分配编号。
func createUserLink(name string, mtu int, log *logbuf.Logger) (link, error) {
	td, err := tun.CreateTUN(name, mtu)
	if err != nil {
		return nil, fmt.Errorf("无法创建 TUN 网卡: %v。需要 root 权限与 TUN 设备（Docker 需要 /dev/net/tun）", err)
	}
	real, err := td.Name()
	if err != nil {
		td.Close()
		return nil, fmt.Errorf("读取网卡名失败: %v", err)
	}
	dev := device.NewDevice(td, conn.NewDefaultBind(), deviceLogger(log))
	l := &userLink{name: real, dev: dev}
	f, err := ipc.UAPIOpen(real)
	if err != nil {
		l.Close()
		return nil, fmt.Errorf("无法打开控制套接字: %v", err)
	}
	uapi, err := ipc.UAPIListen(real, f)
	if err != nil {
		f.Close()
		l.Close()
		return nil, fmt.Errorf("无法监听控制套接字: %v", err)
	}
	l.uapi = uapi
	go func() {
		for {
			c, err := uapi.Accept()
			if err != nil {
				return
			}
			go dev.IpcHandle(c)
		}
	}()
	if err := dev.Up(); err != nil {
		l.Close()
		return nil, fmt.Errorf("启动网卡失败: %v", err)
	}
	return l, nil
}

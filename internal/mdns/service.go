package mdns

import (
	"net/netip"
	"strings"
)

// FileService 生成文件服务（SMB、WebDAV、FTP）的广播记录：name 为空时用默认名称，
// listenIP 为空或通配地址时目标为本机，为具体地址时广播该地址（客户端不会连到没有监听的地址），
// 为回环地址时局域网访问不到，不广播。
func FileService(name, typ, listenIP string, port int, txt ...string) []Service {
	target := ""
	if listenIP != "" {
		a, err := netip.ParseAddr(strings.Trim(listenIP, "[]"))
		if err != nil || a.Unmap().IsLoopback() {
			return nil
		}
		if !a.IsUnspecified() {
			target = a.Unmap().String()
		}
	}
	if strings.TrimSpace(name) == "" {
		name = DefaultName()
	}
	return []Service{{Instance: name, Type: typ, Port: port, Target: target, TXT: txt}}
}

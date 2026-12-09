package webservice

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"

	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/mdns"
)

// panelMDNSOwner 为导航面板链接在共享 mDNS 响应器中的登记名
const panelMDNSOwner = "panel"

// panelMDNSTypes 为可在局域网中广播的链接协议对应的 DNS-SD 服务类型与默认端口。
var panelMDNSTypes = map[string]struct {
	typ  string
	port int
}{
	"http":  {"_http._tcp", 80},
	"https": {"_https._tcp", 443},
	"ftp":   {"_ftp._tcp", 21},
	"sftp":  {"_sftp-ssh._tcp", 22},
	"ssh":   {"_ssh._tcp", 22},
	"smb":   {"_smb._tcp", 445},
	"afp":   {"_afpovertcp._tcp", 548},
	"nfs":   {"_nfs._tcp", 2049},
	"vnc":   {"_rfb._tcp", 5900},
	"rdp":   {"_rdp._tcp", 3389},
}

// mdnsService 返回链接在局域网中广播的服务：地址取内网地址，没有时取地址；显示名称为链接名称。
// 广播在后台进行，没有访客请求，所以地址里不能有 {host} 等变量。
func (l *PanelLink) mdnsService() (mdns.Service, error) {
	raw := l.LANURL
	if raw == "" {
		raw = l.URL
	}
	if strings.Contains(raw, "{") {
		return mdns.Service{}, errors.New("局域网广播需要不含变量的地址，可在内网地址中填写固定地址")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return mdns.Service{}, errors.New("地址需为完整 URL，例如 https://nas.example.com")
	}
	scheme := strings.ToLower(u.Scheme)
	t, ok := panelMDNSTypes[scheme]
	if !ok {
		return mdns.Service{}, fmt.Errorf("%s: 协议的地址不能在局域网中广播", scheme)
	}
	host := u.Hostname()
	if a, err := netip.ParseAddr(host); (err == nil && (a.Unmap().IsLoopback() || a.IsUnspecified())) || strings.EqualFold(strings.TrimSuffix(host, "."), "localhost") {
		return mdns.Service{}, errors.New("局域网广播不能使用回环地址")
	}
	port := t.port
	if p := u.Port(); p != "" {
		// 超出范围的端口无法写入 SRV 记录，保存时直接报错，避免界面显示已广播而实际没有
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return mdns.Service{}, errors.New("端口应在 1-65535 之间")
		}
		port = n
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}
	var txt []string
	// TXT 记录单条不超过 255 字节，过长的路径不写，客户端打开根路径
	if len("path=")+len(path) <= 255 {
		txt = []string{"path=" + path}
	}
	return mdns.Service{Instance: l.Name, Type: t.typ, Port: port, Target: host, TXT: txt}, nil
}

// panelMDNSServices 返回已启用面板中勾选了局域网广播的链接。登录后可见的链接（含所在分组设为登录后可见）不广播，
// 局域网里的任何设备都能看到广播内容。
func (s *panelStore) mdnsServices() []mdns.Service {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []mdns.Service
	for _, p := range s.panels {
		if !p.Enable {
			continue
		}
		for i := range p.Links {
			l := &p.Links[i]
			if !l.MDNS || p.authOnly(l) {
				continue
			}
			if svc, err := l.mdnsService(); err == nil {
				out = append(out, svc)
			}
		}
	}
	return out
}

// syncPanelMDNSLocked 按面板库更新局域网广播：模块未启动或已停用时撤销全部广播。
func (m *Module) syncPanelMDNSLocked() {
	var svcs []mdns.Service
	if m.ctx != nil && m.cfg.Settings.Enable {
		svcs = m.auth.panels.mdnsServices()
	}
	if err := mdns.Set(panelMDNSOwner, svcs); err != nil {
		m.logs.Add(logbuf.LevelWarn, "", "导航面板链接的局域网广播失败: "+err.Error())
	}
}

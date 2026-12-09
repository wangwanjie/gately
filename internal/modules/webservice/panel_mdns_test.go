package webservice

import (
	"strings"
	"testing"
)

func TestPanelLinkMDNSService(t *testing.T) {
	cases := []struct {
		link             PanelLink
		typ, target, txt string
		port             int
		err              string
	}{
		{link: PanelLink{Name: "Jellyfin", URL: "https://jf.example.com", LANURL: "http://192.168.1.20:8096/web?x=1"}, typ: "_http._tcp", target: "192.168.1.20", port: 8096, txt: "path=/web?x=1"},
		{link: PanelLink{Name: "NAS", URL: "https://nas.example.com"}, typ: "_https._tcp", target: "nas.example.com", port: 443, txt: "path=/"},
		{link: PanelLink{Name: "共享", URL: "smb://[fd00::5]/share"}, typ: "_smb._tcp", target: "fd00::5", port: 445, txt: "path=/share"},
		{link: PanelLink{Name: "变量", URL: "https://{host}:8443"}, err: "不含变量"},
		{link: PanelLink{Name: "邮件", URL: "mailto:a@b.c"}, err: "不能在局域网中广播"},
		{link: PanelLink{Name: "本机", URL: "http://localhost:8080"}, err: "回环"},
		{link: PanelLink{Name: "本机", URL: "http://127.0.0.1:8080"}, err: "回环"},
		{link: PanelLink{Name: "端口", URL: "http://192.168.1.20:99999"}, err: "1-65535"},
		{link: PanelLink{Name: "端口", URL: "http://192.168.1.20:0"}, err: "1-65535"},
	}
	for _, c := range cases {
		svc, err := c.link.mdnsService()
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%s: err = %v，应含 %q", c.link.URL, err, c.err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.link.URL, err)
			continue
		}
		if svc.Instance != c.link.Name || svc.Type != c.typ || svc.Target != c.target || svc.Port != c.port || len(svc.TXT) != 1 || svc.TXT[0] != c.txt {
			t.Errorf("%s: %+v", c.link.URL, svc)
		}
	}
}

// TestPanelMDNSServices 只广播已启用面板中勾选了广播、且不是登录后可见的链接；保存时校验地址能否广播。
func TestPanelMDNSServices(t *testing.T) {
	s := newPanelStore()
	s.set([]Panel{
		{Key: "a", Name: "A", Enable: true, AuthGroups: []string{"私有"}, Links: []PanelLink{
			{Name: "广播", URL: "http://192.168.1.2:5000", MDNS: true},
			{Name: "不广播", URL: "http://192.168.1.3"},
			{Name: "登录后可见", URL: "http://192.168.1.4", MDNS: true, AuthOnly: true},
			{Name: "私有分组", Group: "私有", URL: "http://192.168.1.5", MDNS: true},
		}},
		{Key: "b", Name: "B", Links: []PanelLink{{Name: "停用面板", URL: "http://192.168.1.6", MDNS: true}}},
	})
	svcs := s.mdnsServices()
	if len(svcs) != 1 || svcs[0].Instance != "广播" || svcs[0].Port != 5000 {
		t.Fatalf("services = %+v", svcs)
	}
	l := PanelLink{Name: "x", URL: "https://{host}/", MDNS: true}
	if _, err := l.validate(); err == nil {
		t.Fatal("勾选广播时含变量的地址应校验失败")
	}
	l.LANURL = "http://192.168.1.9"
	if _, err := l.validate(); err != nil {
		t.Fatalf("有固定内网地址时应通过: %v", err)
	}
}

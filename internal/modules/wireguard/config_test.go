package wireguard

import (
	"net/netip"
	"strings"
	"testing"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func genKey(t *testing.T) wgtypes.Key {
	t.Helper()
	k, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestSplitList(t *testing.T) {
	got := splitList("10.8.0.2/32, 192.168.2.0/24\n# 注释\n\n fd08::2/128 ,10.9.0.0/16")
	want := []string{"10.8.0.2/32", "192.168.2.0/24", "fd08::2/128", "10.9.0.0/16"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %v", got)
	}
}

func TestValidateDefaults(t *testing.T) {
	in := Instance{Name: " 总部 ", Options: Options{Addresses: "10.8.0.1/24"}}
	if err := in.Validate(); err != nil {
		t.Fatal(err)
	}
	if in.Name != "总部" || in.IfName != "wg0" || in.MTU != defaultMTU || in.Driver != DriverAuto {
		t.Fatalf("默认值不对: %+v", in)
	}
	if _, err := wgtypes.ParseKey(in.PrivateKey); err != nil {
		t.Fatalf("未生成私钥: %q", in.PrivateKey)
	}
	if in.Peers == nil {
		t.Fatal("Peers 应为空切片")
	}
}

func TestValidateErrors(t *testing.T) {
	self := genKey(t)
	peer := genKey(t)
	base := func() Instance {
		return Instance{Name: "a", Options: Options{Addresses: "10.8.0.1/24", PrivateKey: self.String(),
			Peers: []Peer{{Name: "p1", Enable: true, PublicKey: peer.PublicKey().String(), AllowedIPs: "10.8.0.2/32"}}}}
	}
	cases := map[string]func(in *Instance){
		"名称":           func(in *Instance) { in.Name = " " },
		"网卡名":          func(in *Instance) { in.IfName = "wg 0" },
		"网卡名过长":        func(in *Instance) { in.IfName = "abcdefghijklmnop" },
		"驱动":           func(in *Instance) { in.Driver = "x" },
		"私钥":           func(in *Instance) { in.PrivateKey = "abc" },
		"端口":           func(in *Instance) { in.ListenPort = 70000 },
		"MTU":          func(in *Instance) { in.MTU = 100 },
		"无地址":          func(in *Instance) { in.Addresses = "" },
		"地址格式":         func(in *Instance) { in.Addresses = "10.8.0.300/24" },
		"默认路由地址":       func(in *Instance) { in.Addresses = "0.0.0.0/0" },
		"转换需转发":        func(in *Instance) { in.Masquerade = true },
		"公网地址":         func(in *Instance) { in.PublicEndpoint = "example.com" },
		"对端名为空":        func(in *Instance) { in.Peers[0].Name = "" },
		"对端名含斜杠":       func(in *Instance) { in.Peers[0].Name = "a/b" },
		"对端无公钥":        func(in *Instance) { in.Peers[0].PublicKey = "" },
		"对端公钥错误":       func(in *Instance) { in.Peers[0].PublicKey = "xyz" },
		"对端公钥同本机":      func(in *Instance) { in.Peers[0].PublicKey = self.PublicKey().String() },
		"对端预共享密钥":      func(in *Instance) { in.Peers[0].PresharedKey = "short" },
		"对端地址":         func(in *Instance) { in.Peers[0].Endpoint = "1.2.3.4" },
		"对端地址端口":       func(in *Instance) { in.Peers[0].Endpoint = "1.2.3.4:0" },
		"无 AllowedIPs": func(in *Instance) { in.Peers[0].AllowedIPs = " " },
		"保活":           func(in *Instance) { in.Peers[0].Keepalive = -1 },
		"DNS":          func(in *Instance) { in.Peers[0].ClientDNS = "dns.google" },
		"私钥公钥不匹配": func(in *Instance) {
			in.Peers[0].PrivateKey = genKey(t).String()
		},
		"对端重名": func(in *Instance) {
			in.Peers = append(in.Peers, Peer{Name: "p1", Enable: true, PublicKey: genKey(t).PublicKey().String(), AllowedIPs: "10.8.0.3/32"})
		},
		"对端公钥重复": func(in *Instance) {
			in.Peers = append(in.Peers, Peer{Name: "p2", Enable: true, PublicKey: peer.PublicKey().String(), AllowedIPs: "10.8.0.3/32"})
		},
		"AllowedIPs 重叠": func(in *Instance) {
			in.Peers = append(in.Peers, Peer{Name: "p2", Enable: true, PublicKey: genKey(t).PublicKey().String(), AllowedIPs: "10.8.0.2"})
		},
	}
	for name, mod := range cases {
		in := base()
		mod(&in)
		if err := in.Validate(); err == nil {
			t.Errorf("%s: 应校验失败", name)
		}
	}
	ok := base()
	if err := ok.Validate(); err != nil {
		t.Fatalf("基准配置应通过: %v", err)
	}
	// 停用的对端不参与 AllowedIPs 重叠检查
	in := base()
	in.Peers = append(in.Peers, Peer{Name: "p2", Enable: false, PublicKey: genKey(t).PublicKey().String(), AllowedIPs: "10.8.0.2/32"})
	if err := in.Validate(); err != nil {
		t.Fatalf("停用的对端不应报重叠: %v", err)
	}
}

func TestValidateNormalizes(t *testing.T) {
	pk := genKey(t)
	in := Instance{Name: "a", Options: Options{Addresses: "10.8.0.1/24\nfd08::1/64", Peers: []Peer{{
		Name: "phone", Enable: true, PrivateKey: pk.String(), AllowedIPs: "10.8.0.2, 192.168.2.9/24",
		ClientAllowedIPs: "0.0.0.0/0,::/0", ClientDNS: "1.1.1.1 8.8.8.8",
	}}}}
	if err := in.Validate(); err != nil {
		t.Fatal(err)
	}
	p := in.Peers[0]
	if p.PublicKey != pk.PublicKey().String() {
		t.Fatal("应由私钥推出公钥")
	}
	if in.Addresses != "10.8.0.1/24, fd08::1/64" {
		t.Fatalf("地址保留主机位: %q", in.Addresses)
	}
	if p.AllowedIPs != "10.8.0.2/32, 192.168.2.0/24" {
		t.Fatalf("AllowedIPs 规范化: %q", p.AllowedIPs)
	}
	if p.ClientAllowedIPs != "0.0.0.0/0, ::/0" || p.ClientDNS != "1.1.1.1, 8.8.8.8" {
		t.Fatalf("导出字段: %q %q", p.ClientAllowedIPs, p.ClientDNS)
	}
}

func TestCheckConflicts(t *testing.T) {
	all := []Instance{
		{Key: "a", Name: "A", Enable: true, Options: Options{IfName: "wg0", ListenPort: 51820}},
		{Key: "b", Name: "B", Enable: false, Options: Options{IfName: "wg1", ListenPort: 51821}},
	}
	same := Instance{Key: "c", Name: "C", Enable: true, Options: Options{IfName: "wg0"}}
	if err := checkConflicts(all, &same, false); err == nil || !strings.Contains(err.Error(), "网卡名") {
		t.Fatalf("网卡名冲突: %v", err)
	}
	port := Instance{Key: "c", Name: "C", Enable: true, Options: Options{IfName: "wg2", ListenPort: 51820}}
	if err := checkConflicts(all, &port, false); err == nil || !strings.Contains(err.Error(), "端口") {
		t.Fatalf("端口冲突: %v", err)
	}
	// 与停用的实例不冲突；自身停用时不检查；随机端口不冲突
	other := Instance{Key: "c", Name: "C", Enable: true, Options: Options{IfName: "wg1", ListenPort: 51821}}
	if err := checkConflicts(all, &other, false); err != nil {
		t.Fatal(err)
	}
	off := Instance{Key: "c", Name: "C", Enable: false, Options: Options{IfName: "wg0", ListenPort: 51820}}
	if err := checkConflicts(all, &off, false); err != nil {
		t.Fatal(err)
	}
	all[0].ListenPort = 0
	rnd := Instance{Key: "c", Name: "C", Enable: true, Options: Options{IfName: "wg3"}}
	if err := checkConflicts(all, &rnd, true); err != nil {
		t.Fatal(err)
	}
}

func TestRoutePrefixes(t *testing.T) {
	in := Instance{Options: Options{Addresses: "10.8.0.1/24, fd08::1/64", Peers: []Peer{
		{Name: "a", Enable: true, AllowedIPs: "10.8.0.2/32, 192.168.2.0/24"},
		{Name: "b", Enable: true, AllowedIPs: "0.0.0.0/0, fd08::5/128, 192.168.2.0/24"},
		{Name: "c", Enable: false, AllowedIPs: "172.16.0.0/16"},
	}}}
	got := in.routePrefixes()
	if len(got) != 1 || got[0] != netip.MustParsePrefix("192.168.2.0/24") {
		t.Fatalf("路由: %v", got)
	}
	if !in.hasDefaultRoute() {
		t.Fatal("应检测到默认路由")
	}
	in.Peers[1].Enable = false
	if in.hasDefaultRoute() {
		t.Fatal("停用的对端不算")
	}
	// wg-quick 式拆分默认路由与其他大网段等同默认路由：不添加路由并提示；/8、fc00::/7 等局域网规模的网段照常添加
	in.Peers[0].AllowedIPs = "10.8.0.2/32, 0.0.0.0/1, 128.0.0.0/1, ::/1, 8000::/1, 2000::/3, 64.0.0.0/2, 10.0.0.0/8, fc00::/7"
	got = in.routePrefixes()
	want := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("fc00::/7")}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("路由: %v，应为 %v", got, want)
	}
	if !in.hasDefaultRoute() {
		t.Fatal("拆分的默认路由应提示")
	}
	in.Peers[0].AllowedIPs = "10.8.0.2/32, 10.0.0.0/8, fc00::/7"
	if in.hasDefaultRoute() {
		t.Fatal("/8 与 fc00::/7 不算默认路由")
	}
}

func TestPeerConfigFile(t *testing.T) {
	self := genKey(t)
	pk := genKey(t)
	psk := genKey(t)
	in := Instance{Name: "hub", Options: Options{Addresses: "10.8.0.1/24", PrivateKey: self.String(), PublicEndpoint: "vpn.example.com:51820", MTU: 1380}}
	p := Peer{Name: "phone", PrivateKey: pk.String(), PresharedKey: psk.String(), AllowedIPs: "10.8.0.2/32, 192.168.5.0/24", ClientDNS: "10.8.0.1"}
	text, err := peerConfigFile(&in, &p)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"PrivateKey = " + pk.String(), "Address = 10.8.0.2/32", "DNS = 10.8.0.1", "MTU = 1380",
		"PublicKey = " + self.PublicKey().String(), "PresharedKey = " + psk.String(),
		"AllowedIPs = 10.8.0.0/24", "Endpoint = vpn.example.com:51820", "PersistentKeepalive = 25",
	} {
		if !strings.Contains(text, want+"\n") {
			t.Errorf("缺少 %q:\n%s", want, text)
		}
	}
	p.ClientAllowedIPs = "0.0.0.0/0"
	text, _ = peerConfigFile(&in, &p)
	if !strings.Contains(text, "AllowedIPs = 0.0.0.0/0\n") {
		t.Fatal("应使用导出 AllowedIPs")
	}
	if _, err := peerConfigFile(&in, &Peer{Name: "x", AllowedIPs: "10.8.0.3/32"}); err == nil {
		t.Fatal("没有私钥时不能导出")
	}
	if _, err := peerConfigFile(&in, &Peer{Name: "x", PrivateKey: pk.String(), AllowedIPs: "192.168.0.0/24"}); err == nil {
		t.Fatal("没有主机地址时不能导出")
	}
}

func TestKeepPeerSecrets(t *testing.T) {
	a, b := genKey(t), genKey(t)
	old := []Peer{
		{Name: "a", PublicKey: a.PublicKey().String(), PrivateKey: a.String(), PresharedKey: "psk-a"},
		{Name: "b", PublicKey: b.PublicKey().String(), PresharedKey: "psk-b"},
	}
	// 调换顺序并改名：按公钥恢复
	upd := []Peer{
		{Name: "b2", PublicKey: b.PublicKey().String(), PresharedKey: "********"},
		{Name: "a", PublicKey: a.PublicKey().String(), PrivateKey: "********", PresharedKey: "********"},
	}
	keepPeerSecrets(old, upd)
	if upd[0].PresharedKey != "psk-b" || upd[1].PrivateKey != a.String() || upd[1].PresharedKey != "psk-a" {
		t.Fatalf("恢复错误: %+v", upd)
	}
}

func TestPeerConfigEndpoint(t *testing.T) {
	k := genKey(t)
	p := Peer{Name: "a", PublicKey: k.PublicKey().String(), AllowedIPs: "10.8.0.2/32", Endpoint: "vpn.example.com:51820", Keepalive: 25}
	pc, err := peerConfig(&p, map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	if pc.Endpoint != nil {
		t.Fatal("未解析的域名不应设置地址")
	}
	pc, _ = peerConfig(&p, map[string]string{p.PublicKey: "203.0.113.5:51820"})
	if pc.Endpoint == nil || pc.Endpoint.String() != "203.0.113.5:51820" {
		t.Fatalf("应使用解析结果: %v", pc.Endpoint)
	}
	p.Endpoint = "[2001:db8::1]:51820"
	pc, _ = peerConfig(&p, nil)
	if pc.Endpoint == nil || pc.Endpoint.String() != "[2001:db8::1]:51820" {
		t.Fatalf("IP 地址直接使用: %v", pc.Endpoint)
	}
	if *pc.PersistentKeepaliveInterval != 25e9 || len(pc.AllowedIPs) != 1 || !pc.ReplaceAllowedIPs {
		t.Fatalf("参数: %+v", pc)
	}
	if *pc.PresharedKey != (wgtypes.Key{}) {
		t.Fatal("未设置预共享密钥时应清空")
	}
}

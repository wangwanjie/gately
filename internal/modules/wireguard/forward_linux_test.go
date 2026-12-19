//go:build linux

package wireguard

import (
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNFTScript(t *testing.T) {
	r := fwdRules{Iface: "wg0", Forward: true, Masquerade: true,
		V4: []netip.Prefix{netip.MustParsePrefix("10.8.0.0/24")}, V6: []netip.Prefix{netip.MustParsePrefix("fd08::/64")}}
	s := nftScript("gately_wg_x", r)
	for _, want := range []string{
		"table inet gately_wg_x {}\ndelete table inet gately_wg_x\n",
		"type filter hook forward priority -5; policy accept;",
		`iifname "wg0" accept`, `oifname "wg0" ct state established,related accept`,
		"type nat hook postrouting priority 100;",
		`ip saddr { 10.8.0.0/24 } oifname != "wg0" masquerade`,
		`ip6 saddr { fd08::/64 } oifname != "wg0" masquerade`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("缺少 %q:\n%s", want, s)
		}
	}
	r.Masquerade = false
	if strings.Contains(nftScript("t", r), "masquerade") {
		t.Fatal("未开启源地址转换时不应写 masquerade")
	}
}

func TestParseForwardChains(t *testing.T) {
	raw := `{"nftables":[{"metainfo":{}},
{"chain":{"family":"ip","table":"filter","name":"FORWARD","type":"filter","hook":"forward","prio":0,"policy":"drop"}},
{"chain":{"family":"inet","table":"fw4","name":"forward","type":"filter","hook":"forward","prio":0,"policy":"drop"}},
{"chain":{"family":"inet","table":"gately_wg_x","name":"forward","type":"filter","hook":"forward"}},
{"chain":{"family":"ip","table":"nat","name":"POSTROUTING","type":"nat","hook":"postrouting"}},
{"chain":{"family":"ip","table":"filter","name":"DOCKER"}},
{"chain":{"family":"bridge","table":"b","name":"f","type":"filter","hook":"forward"}}]}`
	got, err := parseForwardChains(raw, "gately_wg_x")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Table != "filter" || got[1].Table != "fw4" {
		t.Fatalf("got %+v", got)
	}
}

func TestParseTaggedHandles(t *testing.T) {
	raw := `{"nftables":[{"rule":{"family":"ip","table":"filter","chain":"FORWARD","handle":12,"comment":"gately-wg:k1","expr":[]}},
{"rule":{"handle":13,"comment":"gately-wg:k2"}},{"rule":{"handle":14}},{"rule":{"handle":15,"comment":"gately-wg:k1"}}]}`
	got := parseTaggedHandles(raw, "gately-wg:k1")
	if len(got) != 2 || got[0] != 12 || got[1] != 15 {
		t.Fatalf("got %v", got)
	}
}

func TestIptRules(t *testing.T) {
	r := fwdRules{Iface: "wg0", Forward: true, Masquerade: true, V4: []netip.Prefix{netip.MustParsePrefix("10.8.0.0/24")}}
	rules := iptRules("gately-wg:k", r, false, true)
	if len(rules) != 3 {
		t.Fatalf("规则数: %v", rules)
	}
	joined := strings.Join(rules[2], " ")
	if joined != "nat POSTROUTING -s 10.8.0.0/24 ! -o wg0 -m comment --comment gately-wg:k -j MASQUERADE" {
		t.Fatalf("masquerade: %s", joined)
	}
	if len(iptRules("gately-wg:k", r, false, false)) != 2 {
		t.Fatal("有 nft 时 iptables 不写 masquerade")
	}
	if len(iptRules("gately-wg:k", r, true, true)) != 2 {
		t.Fatal("没有 IPv6 网段时不写 IPv6 masquerade")
	}
}

func TestIptCommentMatch(t *testing.T) {
	if !hasIptComment("-A FORWARD -i wg0 -m comment --comment gately-wg:k -j ACCEPT", "gately-wg:k") {
		t.Fatal("应匹配")
	}
	if !hasIptComment(`-A FORWARD -i wg0 -m comment --comment "gately-wg:k" -j ACCEPT`, "gately-wg:k") {
		t.Fatal("应匹配带引号的注释")
	}
	if hasIptComment("-A FORWARD -m comment --comment gately-wg:k2 -j ACCEPT", "gately-wg:k") {
		t.Fatal("不应匹配其他实例")
	}
	got := splitIptLine(`FORWARD -i wg0 -m comment --comment "a b" -j ACCEPT`)
	if len(got) != 9 || got[6] != "a b" || got[7] != "-j" {
		t.Fatalf("拆分: %q", got)
	}
}

// 放行规则插在 DOCKER-USER、ufw-before-forward 等用户限制跳转之后
func TestIptForwardPos(t *testing.T) {
	cases := []struct {
		rules string
		want  int
	}{
		{"-P FORWARD DROP\n", 1},
		{"-P FORWARD DROP\n-A FORWARD -j DOCKER-USER\n-A FORWARD -j DOCKER-FORWARD\n", 2},
		{"-P FORWARD DROP\n-A FORWARD -i eth0 -j ACCEPT\n-A FORWARD -j ufw-before-logging-forward\n-A FORWARD -j ufw-before-forward\n-A FORWARD -j ufw-after-forward\n", 4},
		{"-P FORWARD ACCEPT\n-A FORWARD -o br0 -j DOCKER-USER-X\n", 1},
	}
	for i, c := range cases {
		if got := iptForwardPos(c.rules); got != c.want {
			t.Errorf("case %d: pos = %d, want %d", i, got, c.want)
		}
	}
}

func TestIsIptNFTChain(t *testing.T) {
	if !isIptNFTChain(nftChain{Family: "ip", Table: "filter", Name: "FORWARD"}) || !isIptNFTChain(nftChain{Family: "ip6", Table: "filter", Name: "FORWARD"}) {
		t.Fatal("iptables-nft 的 FORWARD 链应交给 iptables 命令")
	}
	for _, c := range []nftChain{{Family: "inet", Table: "fw4", Name: "forward"}, {Family: "inet", Table: "filter", Name: "FORWARD"}, {Family: "ip", Table: "docker-bridges", Name: "filter-FORWARD"}} {
		if isIptNFTChain(c) {
			t.Fatalf("%+v 是原生 nft 链", c)
		}
	}
}

// 打开 IPv6 转发前把 accept_ra=1 的网卡改为 2，其他取值不动；已开启转发时不改
func TestEnableIPForwardKeepsRA(t *testing.T) {
	dir := t.TempDir()
	write := func(p, v string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(p string) string {
		b, _ := os.ReadFile(p)
		return strings.TrimSpace(string(b))
	}
	old := procForward
	t.Cleanup(func() { procForward = old })
	procForward.v4 = filepath.Join(dir, "ip_forward")
	procForward.v6conf = filepath.Join(dir, "conf")
	procForward.v6 = filepath.Join(procForward.v6conf, "all", "forwarding")
	write(procForward.v4, "0")
	write(procForward.v6, "0")
	for name, v := range map[string]string{"all": "1", "default": "1", "lo": "1", "eth0": "1", "eth1": "0", "eth2": "2"} {
		write(filepath.Join(procForward.v6conf, name, "accept_ra"), v)
	}
	if n := enableIPForward(true); n != "" {
		t.Fatalf("note = %q", n)
	}
	if read(procForward.v4) != "1" || read(procForward.v6) != "1" {
		t.Fatal("IP 转发未打开")
	}
	want := map[string]string{"all": "1", "default": "1", "lo": "1", "eth0": "2", "eth1": "0", "eth2": "2"}
	for name, v := range want {
		if got := read(filepath.Join(procForward.v6conf, name, "accept_ra")); got != v {
			t.Errorf("%s accept_ra = %s, want %s", name, got, v)
		}
	}
	// 已开启转发：不再改网卡参数
	write(filepath.Join(procForward.v6conf, "eth3", "accept_ra"), "1")
	enableIPForward(true)
	if got := read(filepath.Join(procForward.v6conf, "eth3", "accept_ra")); got != "1" {
		t.Fatalf("eth3 accept_ra = %s, want 1", got)
	}
}

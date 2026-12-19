//go:build linux

package wireguard

import (
	"net/netip"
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

package fwopen

import (
	"strings"
	"testing"
)

// 网卡放行：入站登记写入 input 链与 forward 链，出站登记只写入 forward 链；端口只写入 input 链。
func TestReconcileIface(t *testing.T) {
	in := target{Kind: "nft", Family: "inet", Table: "fw4", Chain: "input", Hook: "input", Policy: "drop"}
	fwd := target{Kind: "nft", Family: "inet", Table: "fw4", Chain: "forward", Hook: "forward", Policy: "drop"}
	iptIn := target{Kind: "iptables", Family: "ip", Table: "filter", Chain: "INPUT", Hook: "input", Policy: "drop"}
	iptFwd := target{Kind: "iptables", Family: "ip", Table: "filter", Chain: "FORWARD", Hook: "forward", Policy: "drop"}
	f := &fakeBackend{chains: []target{in, fwd, iptIn, iptFwd}, rules: map[string][]existing{}}
	m := newTestManager(f)

	ports := append(ForIface("et-1a2b"), Port{Proto: "udp", Port: 11010})
	status, ok := m.set("easytier:k", ports, nil)
	if !ok {
		t.Fatalf("status = %q", status)
	}
	if n := len(f.rules[in.String()]); n != 2 {
		t.Fatalf("input 规则数 = %d: %v", n, comments(f, in.String()))
	}
	if n := len(f.rules[fwd.String()]); n != 2 {
		t.Fatalf("forward 规则数 = %d: %v", n, comments(f, fwd.String()))
	}
	for _, c := range comments(f, fwd.String()) {
		if strings.Contains(c, "udp") {
			t.Fatalf("端口写入了 forward 链: %s", c)
		}
	}
	for _, c := range comments(f, in.String()) {
		if strings.HasSuffix(c, "-out") {
			t.Fatalf("出站登记写入了 input 链: %s", c)
		}
	}
	if len(f.rules[iptFwd.String()]) != 2 || len(f.rules[iptIn.String()]) != 2 {
		t.Fatalf("iptables 规则 = %+v", f.rules)
	}
	if strings.Count(status, "网卡 et-1a2b") != 1 || !strings.Contains(status, "UDP 11010") {
		t.Fatalf("status = %q", status)
	}
	// 撤销后 forward 链上的规则一并删除
	m.clear("easytier:k")
	if len(f.rules[fwd.String()]) != 0 || len(f.rules[in.String()]) != 0 {
		t.Fatalf("rules = %+v", f.rules)
	}
}

// 规则匹配部分：网卡按 iifname / oifname 匹配，非法网卡名被过滤，不会写进 nft 语句。
func TestIfaceMatch(t *testing.T) {
	inet := target{Family: "inet"}
	in, out := Port{Iface: "et0"}, Port{Iface: "et0", Out: true}
	if got := nftMatch(inet, in); got != `iifname "et0"` {
		t.Fatalf("nft in = %q", got)
	}
	if got := nftMatch(inet, out); got != `oifname "et0"` {
		t.Fatalf("nft out = %q", got)
	}
	if got := nftMatch(inet, Port{Iface: "et0", Family: "6"}); got != `meta nfproto ipv6 iifname "et0"` {
		t.Fatalf("nft v6 = %q", got)
	}
	if got := strings.Join(iptArgs(out), " "); got != "-o et0" {
		t.Fatalf("ipt = %q", got)
	}
	got := normalize([]Port{{Iface: `et0"; flush ruleset`}, {Iface: "a-very-long-interface-name"}, {Iface: "et0", Proto: "tcp", Port: 1}, {Proto: "tcp", Port: 2, Out: true}})
	if len(got) != 1 || got[0] != (Port{Iface: "et0"}) {
		t.Fatalf("normalize = %+v", got)
	}
	// 专用链模式下网卡规则与同端口规则的键不同
	if ruleKey(false, "-i et0 -j ACCEPT") == ruleKey(false, "-o et0 -j ACCEPT") {
		t.Fatal("ruleKey 未区分 -i / -o")
	}
}

// parseNFTChains 同时取出 forward 基础链（跳过 mangle 等优先级小于 0 的转发链），parseIPTables 按链名解析 FORWARD。
func TestParseForwardChains(t *testing.T) {
	chains := `{"nftables":[{"chain":{"family":"inet","table":"fw4","name":"input","type":"filter","hook":"input","policy":"accept"}},
{"chain":{"family":"inet","table":"fw4","name":"forward","type":"filter","hook":"forward","policy":"drop"}},
{"chain":{"family":"inet","table":"fw4","name":"mangle_forward","type":"filter","hook":"forward","prio":-150,"policy":"accept"}},
{"chain":{"family":"inet","table":"fw4","name":"output","type":"filter","hook":"output","policy":"accept"}}]}`
	list, err := parseNFTChains([]byte(chains))
	if err != nil || len(list) != 2 || list[1].Hook != "forward" || list[1].Chain != "forward" {
		t.Fatalf("list = %+v err = %v", list, err)
	}
	out := "-P FORWARD DROP\n-A FORWARD -i et0 -m comment --comment \"gately-open:x:easytier:k:if-et0\" -j ACCEPT\n-A FORWARD -j zone_lan\n"
	tg, rules := parseIPTables(out, "FORWARD")
	if tg.Hook != "forward" || tg.Policy != "drop" || !tg.Busy || len(rules) != 1 || rules[0].Ref != "-i et0 -m comment --comment gately-open:x:easytier:k:if-et0 -j ACCEPT" {
		t.Fatalf("tg = %+v rules = %+v", tg, rules)
	}
}

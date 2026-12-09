package fwopen

import (
	"strings"
	"testing"
)

// 网卡放行：入站登记写入 input 链与 forward 链，出站登记只写入 forward 链；端口只写入 input 链。
// 出站登记分为已建立连接的回包与来自内网私有地址的新连接，按地址族写入对应的链。
func TestReconcileIface(t *testing.T) {
	in := target{Kind: "nft", Family: "inet", Table: "fw4", Chain: "input", Hook: "input", Policy: "drop"}
	fwd := target{Kind: "nft", Family: "inet", Table: "fw4", Chain: "forward", Hook: "forward", Policy: "drop"}
	iptIn := target{Kind: "iptables", Family: "ip", Table: "filter", Chain: "INPUT", Hook: "input", Policy: "drop"}
	iptFwd := target{Kind: "iptables", Family: "ip", Table: "filter", Chain: "FORWARD", Hook: "forward", Policy: "drop"}
	ip6Fwd := target{Kind: "ip6tables", Family: "ip6", Table: "filter", Chain: "FORWARD", Hook: "forward", Policy: "drop"}
	f := &fakeBackend{chains: []target{in, fwd, iptIn, iptFwd, ip6Fwd}, rules: map[string][]existing{
		// 旧版出站登记（不限来源）的规则：对账时删除，按新规则补回
		fwd.String(): {{Comment: ownPrefix() + "easytier:k:if-et-1a2b-out", Ref: "old"}},
	}}
	m := newTestManager(f)

	ports := append(ForIface("et-1a2b"), Port{Proto: "udp", Port: 11010})
	status, ok := m.set("easytier:k", ports, nil)
	if !ok {
		t.Fatalf("status = %q", status)
	}
	if n := len(f.rules[in.String()]); n != 2 {
		t.Fatalf("input 规则数 = %d: %v", n, comments(f, in.String()))
	}
	// 入站 1 条、回包 1 条、内网来源 IPv4 三段与 IPv6 ULA 一段
	if n := len(f.rules[fwd.String()]); n != 6 {
		t.Fatalf("forward 规则数 = %d: %v", n, comments(f, fwd.String()))
	}
	for _, c := range comments(f, fwd.String()) {
		if strings.Contains(c, "udp") || strings.HasSuffix(c, "-out") {
			t.Fatalf("forward 链中有不该出现的规则: %s", c)
		}
	}
	for _, c := range comments(f, in.String()) {
		if strings.Contains(c, "-ret") || strings.Contains(c, "-src") {
			t.Fatalf("出站登记写入了 input 链: %s", c)
		}
	}
	// iptables 只有 IPv4 的三段内网来源，ip6tables 只有 ULA
	if n := len(f.rules[iptFwd.String()]); n != 5 {
		t.Fatalf("iptables FORWARD 规则数 = %d: %v", n, comments(f, iptFwd.String()))
	}
	if n := len(f.rules[ip6Fwd.String()]); n != 3 {
		t.Fatalf("ip6tables FORWARD 规则数 = %d: %v", n, comments(f, ip6Fwd.String()))
	}
	if len(f.rules[iptIn.String()]) != 2 {
		t.Fatalf("iptables 规则 = %+v", f.rules)
	}
	if strings.Count(status, "网卡 et-1a2b") != 1 || !strings.Contains(status, "UDP 11010") {
		t.Fatalf("status = %q", status)
	}
	// 撤销后 forward 链上的规则一并删除
	m.clear("easytier:k")
	if len(f.rules[fwd.String()]) != 0 || len(f.rules[in.String()]) != 0 || len(f.rules[ip6Fwd.String()]) != 0 {
		t.Fatalf("rules = %+v", f.rules)
	}
}

// 规则匹配部分：网卡按 iifname / oifname 匹配；转发到网卡的流量只放行已建立连接的回包与来自内网私有地址的连接，
// 路由器 WAN 侧发往组网网段的新连接不被放行；非法网卡名与来源被过滤，不会写进 nft 语句。
func TestIfaceMatch(t *testing.T) {
	inet := target{Family: "inet"}
	in, out := Port{Iface: "et0"}, Port{Iface: "et0", Out: true}
	if got := nftMatch(inet, in); got != `iifname "et0"` {
		t.Fatalf("nft in = %q", got)
	}
	if got := nftMatch(inet, out); got != `oifname "et0" ct state established,related` {
		t.Fatalf("nft out = %q", got)
	}
	if got := nftMatch(inet, Port{Iface: "et0", Out: true, Src: "10.0.0.0/8", Family: "4"}); got != `meta nfproto ipv4 oifname "et0" ip saddr 10.0.0.0/8` {
		t.Fatalf("nft out src = %q", got)
	}
	if got := nftMatch(target{Family: "ip6"}, Port{Iface: "et0", Out: true, Src: "fc00::/7", Family: "6"}); got != `oifname "et0" ip6 saddr fc00::/7` {
		t.Fatalf("nft out src6 = %q", got)
	}
	if got := nftMatch(inet, Port{Iface: "et0", Family: "6"}); got != `meta nfproto ipv6 iifname "et0"` {
		t.Fatalf("nft v6 = %q", got)
	}
	if got := strings.Join(iptArgs(out), " "); got != "-o et0 -m conntrack --ctstate RELATED,ESTABLISHED" {
		t.Fatalf("ipt = %q", got)
	}
	if got := strings.Join(iptArgs(Port{Iface: "et0", Out: true, Src: "192.168.0.0/16", Family: "4"}), " "); got != "-o et0 -s 192.168.0.0/16" {
		t.Fatalf("ipt src = %q", got)
	}
	// 出站登记的内网来源只包含私有地址段，不含运营商级 NAT（100.64.0.0/10）与公网地址
	for _, p := range ForIface("et0") {
		if p.Src == "" {
			continue
		}
		if !p.Out || strings.HasPrefix(p.Src, "100.64.") {
			t.Fatalf("ForIface 来源 = %+v", p)
		}
	}
	got := normalize([]Port{{Iface: `et0"; flush ruleset`}, {Iface: "a-very-long-interface-name"}, {Iface: "et0", Proto: "tcp", Port: 1}, {Proto: "tcp", Port: 2, Out: true},
		{Iface: "et1", Out: true, Src: `10.0.0.0/8; flush ruleset`}, {Iface: "et1", Src: "10.0.0.0/8"}, {Iface: "et2", Out: true, Src: "10.1.2.3/8"}})
	want := []Port{{Iface: "et0"}, {Iface: "et2", Out: true, Src: "10.0.0.0/8", Family: "4"}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("normalize = %+v", got)
	}
	// 专用链模式下网卡规则与同端口规则的键不同
	if ruleKey(false, "-i et0 -j ACCEPT") == ruleKey(false, "-o et0 -j ACCEPT") {
		t.Fatal("ruleKey 未区分 -i / -o")
	}
	// 回包与不同来源的出站登记注释互不相同，也与旧版出站登记不同
	keys := map[string]bool{}
	for _, p := range ForIface("et0") {
		k := p.key()
		if keys[k] || strings.HasSuffix(k, "-out") || strings.Contains(k, ":") {
			t.Fatalf("key 重复或不合法: %s", k)
		}
		keys[k] = true
	}
}

// iptables FORWARD 链中有 Docker 的 DOCKER-USER 或 ufw 的 ufw-before-forward 跳转时，
// Gately 的规则插在这些跳转之后，用户在那里写的限制对组网网卡仍然生效；排在跳转之前的旧规则删除后按新位置补回。
func TestIPTablesForwardPosition(t *testing.T) {
	own := ownPrefix() + "easytier:k:if-et0"
	other := "gately-open:other:easytier:k:if-et0"
	docker := "-P FORWARD DROP\n-A FORWARD -i et0 -m comment --comment \"" + own + "\" -j ACCEPT\n" +
		"-A FORWARD -i et0 -m comment --comment \"" + other + "\" -j ACCEPT\n-A FORWARD -j DOCKER-USER\n-A FORWARD -j DOCKER-FORWARD\n"
	tg, rules := parseIPTables(docker, "FORWARD")
	if tg.InsertAt != 4 {
		t.Fatalf("InsertAt = %d", tg.InsertAt)
	}
	// 本实例的规则标记为需要重建，其他实例的规则由它自己维护
	if len(rules) != 2 || rules[0].Comment == own || rules[1].Comment != other {
		t.Fatalf("排在 DOCKER-USER 之前的规则应标记为需要重建: %+v", rules)
	}
	// 标记后的注释仍归原 owner（删除失败时报告给它），但不再对应任何登记，对账时删除并按新位置补回
	if owner, mine := ownerOf(rules[0].Comment); !mine || owner != "easytier:k" || hasComment("easytier:k", ForIface("et0"), tg, rules[0].Comment) {
		t.Fatalf("标记后的注释 = %s", rules[0].Comment)
	}
	if got := strings.Join(iptInsertArgs(tg, "c", Port{Iface: "et0"}), " "); got != "-w -I FORWARD 4 -i et0 -m comment --comment c -j ACCEPT" {
		t.Fatalf("args = %q", got)
	}
	ufw := "-P FORWARD DROP\n-A FORWARD -j ufw-before-logging-forward\n-A FORWARD -j ufw-before-forward\n-A FORWARD -i et0 -m comment --comment \"" + own + "\" -j ACCEPT\n-A FORWARD -j ufw-after-forward\n"
	tg, rules = parseIPTables(ufw, "FORWARD")
	if tg.InsertAt != 3 || len(rules) != 1 || rules[0].Comment != own {
		t.Fatalf("tg = %+v rules = %+v", tg, rules)
	}
	ufw6 := "-P FORWARD DROP\n-A FORWARD -j ufw6-before-logging-forward\n-A FORWARD -j ufw6-before-forward\n"
	if tg, _ := parseIPTables(ufw6, "FORWARD"); tg.InsertAt != 3 {
		t.Fatalf("ufw6 InsertAt = %d", tg.InsertAt)
	}
	// 没有这些跳转时插在第一条；INPUT 链不受影响
	if tg, _ := parseIPTables("-P FORWARD DROP\n-A FORWARD -j zone_lan\n", "FORWARD"); tg.InsertAt != 0 {
		t.Fatalf("InsertAt = %d", tg.InsertAt)
	}
	if tg, _ := parseIPTables("-P INPUT DROP\n-A INPUT -j DOCKER-USER\n", "INPUT"); tg.InsertAt != 0 {
		t.Fatalf("INPUT InsertAt = %d", tg.InsertAt)
	}
	if got := strings.Join(iptInsertArgs(target{Chain: "INPUT"}, "c", Port{Proto: "tcp", Port: 80}), " "); got != "-w -I INPUT 1 -p tcp --dport 80 -m comment --comment c -j ACCEPT" {
		t.Fatalf("args = %q", got)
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

package fwopen

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeBins 在临时目录写入假的 nft / iptables 脚本并只让 PATH 指向它，候选路径也清空，避免用到宿主机上的真实命令。
// 返回临时目录：假 iptables-legacy 把参数追加到 calls.log，假 iptables-legacy-save 输出 filter.txt 的内容。
func fakeBins(t *testing.T, scripts map[string]string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("需要 shell 脚本")
	}
	dir := t.TempDir()
	for name, body := range scripts {
		body = strings.ReplaceAll(body, "$DIR", dir)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	oldN, oldI, oldI6, oldC, oldF := nftPaths, iptablesPaths, ip6tablesPaths, chainDirs, firewallCmdPaths
	nftPaths, iptablesPaths, ip6tablesPaths, chainDirs, firewallCmdPaths = nil, nil, nil, nil, nil
	t.Cleanup(func() {
		nftPaths, iptablesPaths, ip6tablesPaths, chainDirs, firewallCmdPaths = oldN, oldI, oldI6, oldC, oldF
	})
	return dir
}

// 群晖 DSM 的 nft 报错（issue #74）：内核没有 nf_tables
const dsmNFT = `echo "netlink: Error: cache initialization failed: Invalid argument" >&2; exit 1
`

// 假 iptables-legacy：-V 报版本，没有 PRIMITIVE_INPUT 链（只有群晖的 iptables 有），其他调用记录到 calls.log
const legacyIPT = `case "$1 $2 $3" in
-V*) echo "iptables v1.8.10 (legacy)";;
"-w -S PRIMITIVE_INPUT") echo "iptables: No chain/target/match by that name." >&2; exit 1;;
*) echo "$*" >> $DIR/calls.log;;
esac
`

// 假 iptables-legacy-save：输出 filter.txt
const legacySave = `/bin/cat $DIR/filter.txt
`

func readCalls(t *testing.T, dir string) string {
	t.Helper()
	b, _ := os.ReadFile(filepath.Join(dir, "calls.log"))
	return string(b)
}

func writeFilter(t *testing.T, dir, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "filter.txt"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// 内核没有 nf_tables 但有 iptables（legacy）时改用专用链；INPUT 没有其他规则时无需放行
func TestChainModeIdleFirewall(t *testing.T) {
	dir := fakeBins(t, map[string]string{"nft": dsmNFT, "iptables-legacy": legacyIPT, "iptables-legacy-save": legacySave})
	writeFilter(t, dir, "*filter\n:INPUT ACCEPT [0:0]\n:FORWARD ACCEPT [0:0]\nCOMMIT\n")
	b := &cmdBackend{}
	list, have, err := b.targets(context.Background())
	if err != nil {
		t.Fatalf("应改用专用链: %v", err)
	}
	if b.chain == nil || len(list) != 1 || list[0].Kind != "iptables" || list[0].needed() || len(have) != 0 {
		t.Fatalf("没有其他规则、策略为 ACCEPT 时无需放行: %+v %v", list, have)
	}
	if calls := readCalls(t, dir); calls != "" {
		t.Fatalf("无需放行时不应改动防火墙: %q", calls)
	}
}

// 群晖防火墙开启（INPUT 有其他规则）时：创建专用链、跳转插到第一位、在链中放行
func TestChainModeAddAndReconcile(t *testing.T) {
	dir := fakeBins(t, map[string]string{"nft": dsmNFT, "iptables-legacy": legacyIPT, "iptables-legacy-save": legacySave})
	SetInstance("/tmp/gately-chain-test")
	own := chainName()
	writeFilter(t, dir, "*filter\n:INPUT ACCEPT [0:0]\n:INPUT_FIREWALL - [0:0]\n-A INPUT -j INPUT_FIREWALL\n-A INPUT_FIREWALL -j DROP\nCOMMIT\n")
	m := &manager{be: &cmdBackend{}, owners: map[string]*ownerState{}}
	m.owners["web:a"] = &ownerState{ports: []Port{{Proto: "tcp", Port: 443}, {Proto: "udp", Port: 3478, End: 3479, Family: "4"}}}
	m.reconcile(context.Background(), false)
	calls := readCalls(t, dir)
	for _, want := range []string{
		"-w -N " + own,
		"-w -I INPUT 1 -j " + own,
		"-w -A " + own + " -p tcp --dport 443 -j ACCEPT",
		"-w -A " + own + " -p udp --dport 3478:3479 -j ACCEPT",
	} {
		if !strings.Contains(calls, want) {
			t.Errorf("缺少调用 %q:\n%s", want, calls)
		}
	}
	if st := m.owners["web:a"]; !st.ok || !strings.Contains(st.status, "iptables INPUT") {
		t.Fatalf("应放行成功: %+v", st)
	}

	// 下次对账：规则已存在（iptables-save 规范化了参数），不重复添加；群晖防火墙把自己的跳转插到了最前面，挪回第一位
	writeFilter(t, dir, "*filter\n:INPUT ACCEPT [0:0]\n:INPUT_FIREWALL - [0:0]\n:"+own+" - [0:0]\n"+
		"-A INPUT -j INPUT_FIREWALL\n-A INPUT -j "+own+"\n-A INPUT_FIREWALL -j DROP\n"+
		"-A "+own+" -p tcp -m tcp --dport 443 -j ACCEPT\n-A "+own+" -p udp -m udp --dport 3478:3479 -j ACCEPT\nCOMMIT\n")
	os.Remove(filepath.Join(dir, "calls.log"))
	m.reconcile(context.Background(), true)
	calls = readCalls(t, dir)
	if strings.Contains(calls, "-A "+own) {
		t.Errorf("已存在的规则不应重复添加:\n%s", calls)
	}
	if !strings.Contains(calls, "-w -D INPUT -j "+own) || !strings.Contains(calls, "-w -I INPUT 1 -j "+own) {
		t.Errorf("跳转不在第一位时应挪回:\n%s", calls)
	}

	// 撤销放行：删除链中的规则
	delete(m.owners, "web:a")
	writeFilter(t, dir, "*filter\n:INPUT ACCEPT [0:0]\n:"+own+" - [0:0]\n-A INPUT -j "+own+"\n-A INPUT -j INPUT_FIREWALL\n"+
		"-A "+own+" -p tcp -m tcp --dport 443 -j ACCEPT\nCOMMIT\n")
	os.Remove(filepath.Join(dir, "calls.log"))
	m.reconcile(context.Background(), false)
	if calls = readCalls(t, dir); !strings.Contains(calls, "-w -D "+own+" -p tcp -m tcp --dport 443 -j ACCEPT") {
		t.Errorf("撤销后应删除规则:\n%s", calls)
	}
}

// 进程重启后链中留下的规则不认识：删除后按登记补回
func TestChainModeUnknownRulesAfterRestart(t *testing.T) {
	dir := fakeBins(t, map[string]string{"nft": dsmNFT, "iptables-legacy": legacyIPT, "iptables-legacy-save": legacySave})
	SetInstance("/tmp/gately-chain-test2")
	own := chainName()
	writeFilter(t, dir, "*filter\n:INPUT DROP [0:0]\n:"+own+" - [0:0]\n-A INPUT -j "+own+"\n-A "+own+" -p tcp -m tcp --dport 8080 -j ACCEPT\nCOMMIT\n")
	m := &manager{be: &cmdBackend{}, owners: map[string]*ownerState{}}
	m.owners["pf:x"] = &ownerState{ports: []Port{{Proto: "tcp", Port: 8080}}}
	m.reconcile(context.Background(), false)
	calls := readCalls(t, dir)
	if !strings.Contains(calls, "-w -D "+own+" -p tcp -m tcp --dport 8080 -j ACCEPT") || !strings.Contains(calls, "-w -A "+own+" -p tcp --dport 8080 -j ACCEPT") {
		t.Errorf("不认识的规则应删除后补回:\n%s", calls)
	}
}

// 两个登记者放行同一端口（例如 STUN 的 UPnP 内部端口正是 Web 服务的监听端口）：链中有两条相同的规则，
// 各自对应一个登记者，之后的对账不再来回增删；其中一个撤销时只删一条
func TestChainModeSamePortTwoOwners(t *testing.T) {
	dir := fakeBins(t, map[string]string{"nft": dsmNFT, "iptables-legacy": legacyIPT, "iptables-legacy-save": legacySave})
	SetInstance("/tmp/gately-chain-test3")
	own := chainName()
	writeFilter(t, dir, "*filter\n:INPUT DROP [0:0]\nCOMMIT\n")
	m := &manager{be: &cmdBackend{}, owners: map[string]*ownerState{}}
	m.owners["web:a"] = &ownerState{ports: []Port{{Proto: "tcp", Port: 443}}}
	m.owners["stun:b"] = &ownerState{ports: []Port{{Proto: "tcp", Port: 443, Family: "4"}}}
	m.reconcile(context.Background(), false)
	if n := strings.Count(readCalls(t, dir), "-w -A "+own+" -p tcp --dport 443 -j ACCEPT"); n != 2 {
		t.Fatalf("两个登记者各写一条规则，实际 %d 条:\n%s", n, readCalls(t, dir))
	}
	// 链中已有两条（iptables-save 规范化后的）相同规则：反复对账都不应再改动
	saved := "*filter\n:INPUT DROP [0:0]\n:" + own + " - [0:0]\n-A INPUT -j " + own + "\n" +
		"-A " + own + " -p tcp -m tcp --dport 443 -j ACCEPT\n-A " + own + " -p tcp -m tcp --dport 443 -j ACCEPT\nCOMMIT\n"
	writeFilter(t, dir, saved)
	for range 3 {
		os.Remove(filepath.Join(dir, "calls.log"))
		m.reconcile(context.Background(), true)
		if calls := readCalls(t, dir); calls != "" {
			t.Fatalf("规则齐全时不应增删:\n%s", calls)
		}
	}
	// 撤销其中一个：只删一条
	delete(m.owners, "stun:b")
	os.Remove(filepath.Join(dir, "calls.log"))
	m.reconcile(context.Background(), false)
	calls := readCalls(t, dir)
	if strings.Count(calls, "-w -D "+own) != 1 || strings.Contains(calls, "-w -A "+own) {
		t.Fatalf("撤销一个登记者时只删一条规则:\n%s", calls)
	}
	if st := m.owners["web:a"]; !st.ok {
		t.Fatalf("另一个登记者应保持放行: %+v", st)
	}
}

// 同一主机上的多个实例：其他实例的专用链跳转排在前面时不挪动，避免互相抢第一位；群晖防火墙的规则在前时照常挪回
func TestChainModeOtherInstanceAhead(t *testing.T) {
	dir := fakeBins(t, map[string]string{"nft": dsmNFT, "iptables-legacy": legacyIPT, "iptables-legacy-save": legacySave})
	SetInstance("/tmp/gately-chain-test4")
	own := chainName()
	m := &manager{be: &cmdBackend{}, owners: map[string]*ownerState{}}
	m.owners["web:a"] = &ownerState{ports: []Port{{Proto: "tcp", Port: 443}}}
	body := ":" + own + " - [0:0]\n-A " + own + " -p tcp -m tcp --dport 443 -j ACCEPT\n"
	writeFilter(t, dir, "*filter\n:INPUT DROP [0:0]\n:GTLY_OPEN_0badc0de - [0:0]\n"+body+
		"-A INPUT -j GTLY_OPEN_0badc0de\n-A INPUT -j "+own+"\n-A INPUT -j INPUT_FIREWALL\nCOMMIT\n")
	// 第一轮把链中进程重启前留下的规则认领为本实例的登记，之后再看跳转位置
	m.reconcile(context.Background(), true)
	os.Remove(filepath.Join(dir, "calls.log"))
	m.reconcile(context.Background(), true)
	if calls := readCalls(t, dir); calls != "" {
		t.Fatalf("其他实例的跳转在前时不应挪动:\n%s", calls)
	}
	writeFilter(t, dir, "*filter\n:INPUT DROP [0:0]\n"+body+"-A INPUT -j INPUT_FIREWALL\n-A INPUT -j "+own+"\nCOMMIT\n")
	m.reconcile(context.Background(), true)
	if calls := readCalls(t, dir); !strings.Contains(calls, "-w -I INPUT 1 -j "+own) {
		t.Fatalf("其他规则在前时应挪回第一位:\n%s", calls)
	}
}

// 群晖 DSM 直接安装：没有 nft，自带的 iptables 没有 comment 模块，命令里的 INPUT 被改写成 DEFAULT_INPUT
// （排在群晖防火墙之后），真正的内建链要写成 PRIMITIVE_INPUT：改用专用链，跳转插到 PRIMITIVE_INPUT 第一位
func TestChainModeSynologyNativeIPTables(t *testing.T) {
	dsmIPT := `case "$1 $2 $3" in
-V*) echo "iptables v1.8.3 (legacy)";;
"-m comment -h") echo "iptables v1.8.3 (legacy): Couldn't load match 'comment':No such file or directory" >&2; exit 2;;
"-w -S PRIMITIVE_INPUT") echo "-P INPUT ACCEPT";;
"-w -S INPUT") echo "-N DEFAULT_INPUT";;
*) echo "$*" >> $DIR/calls.log;;
esac
`
	dir := fakeBins(t, map[string]string{"iptables": dsmIPT, "iptables-save": legacySave})
	SetInstance("/tmp/gately-chain-test5")
	own := chainName()
	writeFilter(t, dir, "*filter\n:INPUT ACCEPT [0:0]\n:DEFAULT_INPUT - [0:0]\n:INPUT_FIREWALL - [0:0]\n"+
		"-A INPUT -j INPUT_FIREWALL\n-A INPUT -j DEFAULT_INPUT\n-A INPUT_FIREWALL -j DROP\nCOMMIT\n")
	m := &manager{be: &cmdBackend{}, owners: map[string]*ownerState{}}
	m.owners["pf:a"] = &ownerState{ports: []Port{{Proto: "tcp", Port: 8443}}}
	m.reconcile(context.Background(), false)
	calls := readCalls(t, dir)
	for _, want := range []string{"-w -N " + own, "-w -I PRIMITIVE_INPUT 1 -j " + own, "-w -A " + own + " -p tcp --dport 8443 -j ACCEPT"} {
		if !strings.Contains(calls, want) {
			t.Errorf("缺少调用 %q:\n%s", want, calls)
		}
	}
	if strings.Contains(calls, "comment") || strings.Contains(calls, " INPUT 1") {
		t.Errorf("不应使用 comment 模块，也不应写到会被改写的 INPUT:\n%s", calls)
	}
	if st := m.owners["pf:a"]; !st.ok {
		t.Fatalf("应放行成功: %+v", st)
	}
	// 群晖防火墙重新加载后把 INPUT_FIREWALL 插回最前：用 PRIMITIVE_INPUT 挪回第一位
	writeFilter(t, dir, "*filter\n:INPUT ACCEPT [0:0]\n:"+own+" - [0:0]\n-A INPUT -j INPUT_FIREWALL\n-A INPUT -j "+own+"\n"+
		"-A "+own+" -p tcp -m tcp --dport 8443 -j ACCEPT\nCOMMIT\n")
	os.Remove(filepath.Join(dir, "calls.log"))
	m.reconcile(context.Background(), true)
	if calls = readCalls(t, dir); !strings.Contains(calls, "-w -D PRIMITIVE_INPUT -j "+own) || !strings.Contains(calls, "-w -I PRIMITIVE_INPUT 1 -j "+own) {
		t.Errorf("应经 PRIMITIVE_INPUT 挪回第一位:\n%s", calls)
	}
}

// 专用链中最后一条规则删除后，删除跳转与空链；链中还有规则时保留
func TestChainModeDropsEmptyChain(t *testing.T) {
	dir := fakeBins(t, map[string]string{"iptables-legacy": legacyIPT, "iptables-legacy-save": legacySave})
	SetInstance("/tmp/gately-chain-test6")
	own := chainName()
	b := &cmdBackend{}
	f := chainFam{bin: filepath.Join(dir, "iptables-legacy"), save: filepath.Join(dir, "iptables-legacy-save"), input: "INPUT"}
	writeFilter(t, dir, "*filter\n:INPUT DROP [0:0]\n:"+own+" - [0:0]\n-A INPUT -j "+own+"\n-A "+own+" -p tcp -m tcp --dport 80 -j ACCEPT\nCOMMIT\n")
	b.dropEmptyChain(context.Background(), f)
	if calls := readCalls(t, dir); calls != "" {
		t.Fatalf("链中还有规则时不应删除:\n%s", calls)
	}
	writeFilter(t, dir, "*filter\n:INPUT DROP [0:0]\n:"+own+" - [0:0]\n-A INPUT -j "+own+"\nCOMMIT\n")
	b.dropEmptyChain(context.Background(), f)
	calls := readCalls(t, dir)
	if !strings.Contains(calls, "-w -D INPUT -j "+own) || !strings.Contains(calls, "-w -X "+own) {
		t.Fatalf("空链应删除跳转与链:\n%s", calls)
	}
}

// 内核没有 nf_tables 且没有 iptables（legacy）时给出明确说明；iptables 是 nf_tables 版本时同样不能使用
func TestTargetsNoNFTablesNoLegacy(t *testing.T) {
	fakeBins(t, map[string]string{"nft": dsmNFT, "iptables": `echo "iptables v1.8.10 (nf_tables)"` + "\n", "iptables-save": "true\n"})
	_, _, err := (&cmdBackend{}).targets(context.Background())
	if err == nil || !strings.Contains(err.Error(), "不支持 nftables") {
		t.Fatalf("应说明内核不支持: %v", err)
	}
}

// nft 的其他错误（如权限不足）仍原样报告，不改用 iptables
func TestTargetsNFTPermissionErrorNotFallback(t *testing.T) {
	fakeBins(t, map[string]string{
		"nft":                  `echo "netlink: Error: cache initialization failed: Operation not permitted" >&2; exit 1` + "\n",
		"iptables-legacy":      legacyIPT,
		"iptables-legacy-save": legacySave,
	})
	_, _, err := (&cmdBackend{}).targets(context.Background())
	if err == nil || !strings.Contains(err.Error(), "没有修改防火墙的权限") {
		t.Fatalf("权限错误应原样报告: %v", err)
	}
}

func TestRuleKey(t *testing.T) {
	cases := []struct {
		v6   bool
		args string
		p    Port
	}{
		{false, "-d 192.168.1.2/32 -p tcp -m tcp --dport 443 -j ACCEPT", Port{Proto: "tcp", Port: 443, Addr: "192.168.1.2"}},
		{true, "-d 2001:db8::1/128 -p udp -m udp --dport 3478:3480 -j ACCEPT", Port{Proto: "udp", Port: 3478, End: 3480, Addr: "2001:db8::1"}},
	}
	for _, c := range cases {
		if ruleKey(c.v6, c.args) != portKey(c.v6, c.p) {
			t.Errorf("规范化后的规则应与端口匹配: %q %q", ruleKey(c.v6, c.args), portKey(c.v6, c.p))
		}
	}
	if ruleKey(false, "-p tcp -m tcp --dport 443 -j ACCEPT") == ruleKey(true, "-p tcp -m tcp --dport 443 -j ACCEPT") {
		t.Error("不同地址族的键应不同")
	}
}

func TestKernelNoNFT(t *testing.T) {
	if !kernelNoNFT("netlink: Error: cache initialization failed: Invalid argument") || kernelNoNFT("Operation not permitted") {
		t.Fatal("kernelNoNFT 判断不符")
	}
}

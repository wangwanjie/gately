package fwopen

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFwdRich(t *testing.T) {
	cases := []struct {
		p    Port
		want string
	}{
		// 与 firewall-cmd --list-rich-rules 的实际输出一致
		{Port{Proto: "tcp", Port: 34101}, `rule port port="34101" protocol="tcp" accept`},
		{Port{Proto: "udp", Port: 8000, End: 8010, Family: "4", Addr: "10.1.2.3"}, `rule family="ipv4" destination address="10.1.2.3" port port="8000-8010" protocol="udp" accept`},
		{Port{Proto: "tcp", Port: 443, Family: "6"}, `rule family="ipv6" port port="443" protocol="tcp" accept`},
	}
	for _, c := range cases {
		if got := fwdRich(c.p); got != c.want {
			t.Errorf("fwdRich(%v) = %s, want %s", c.p, got, c.want)
		}
	}
}

func TestParseActiveZones(t *testing.T) {
	out := "public (default)\n  interfaces: eth0\nlibvirt\n  interfaces: virbr0\n  sources: 10.0.0.0/8\n"
	if got := parseActiveZones(out); !slices.Equal(got, []string{"public", "libvirt"}) {
		t.Fatalf("parseActiveZones = %v", got)
	}
}

// 假 firewall-cmd：区域 public 为默认区域，富规则存于 $DIR/<区域>.rich，网卡存于 $DIR/<区域>.if；只用 shell 内建命令。
// 网卡 busy0 模拟已绑定到其他区域（ZONE_CONFLICT）。
const fakeFirewallCmd = `echo "$*" >> $DIR/fwd.log
show() { [ -f "$1" ] && while IFS= read -r l; do echo "$l"; done < "$1"; return 0; }
has() { [ -f "$1" ] && while IFS= read -r l; do [ "$l" = "$2" ] && return 0; done < "$1"; return 1; }
drop() { show "$1" > $DIR/tmp; : > "$1"; while IFS= read -r l; do [ "$l" = "$2" ] || echo "$l" >> "$1"; done < $DIR/tmp; }
case "$1" in
--state) echo running;;
--get-default-zone) echo public;;
--get-active-zones) printf 'public (default)\n  interfaces: eth0\ntrusted\n  interfaces: lo\n';;
--zone=*)
  z=${1#--zone=}
  case "$2" in
  --list-rich-rules) show $DIR/$z.rich;;
  --list-interfaces) for i in $(show $DIR/$z.if); do printf '%s ' "$i"; done; echo;;
  --add-rich-rule=*) r=${2#--add-rich-rule=}; has $DIR/$z.rich "$r" || echo "$r" >> $DIR/$z.rich;;
  --remove-rich-rule=*) drop $DIR/$z.rich "${2#--remove-rich-rule=}";;
  --add-interface=busy0) echo "Error: ZONE_CONFLICT: 'busy0' already bound to 'public'" >&2; exit 18;;
  --add-interface=*) has $DIR/$z.if "${2#--add-interface=}" || echo "${2#--add-interface=}" >> $DIR/$z.if;;
  --remove-interface=*) drop $DIR/$z.if "${2#--remove-interface=}";;
  esac;;
esac
`

// 假 nft：只有 firewalld 的表，写入调用记录到 nft.log
const fakeNFTFirewalld = `case "$*" in
"-j list chains") echo '{"nftables":[{"chain":{"family":"inet","table":"firewalld","name":"filter_INPUT","type":"filter","hook":"input","prio":10,"policy":"accept"}}]}';;
*) echo "$*" >> $DIR/nft.log;;
esac
`

func readFile(dir, name string) string {
	b, _ := os.ReadFile(filepath.Join(dir, name))
	return string(b)
}

func useFwdState(t *testing.T, dir string) {
	t.Helper()
	setFirewalldStateDir(dir)
	t.Cleanup(func() {
		fwdState.mu.Lock()
		fwdState.path, fwdState.entries, fwdState.loaded = "", nil, false
		fwdState.mu.Unlock()
	})
}

func TestFirewalldReconcile(t *testing.T) {
	dir := fakeBins(t, map[string]string{"nft": fakeNFTFirewalld, "firewall-cmd": fakeFirewallCmd})
	useFwdState(t, dir)
	m := &manager{be: &cmdBackend{}, owners: map[string]*ownerState{}}
	ctx := context.Background()
	a := normalize(append([]Port{{Proto: "tcp", Port: 34101}, {Proto: "udp", Port: 8000, End: 8010, Addr: "10.1.2.3"}}, ForIface("tun0")...))
	m.owners["a"] = &ownerState{ports: a}
	m.reconcile(ctx, false)

	if o := m.owners["a"]; !o.ok || !strings.Contains(o.status, "firewalld 区域 public") || !strings.Contains(o.status, "firewalld 区域 trusted") {
		t.Fatalf("应通过 firewall-cmd 放行: %+v", o)
	}
	rich := readFile(dir, "public.rich")
	for _, r := range []string{`rule port port="34101" protocol="tcp" accept`, `rule family="ipv4" destination address="10.1.2.3" port port="8000-8010" protocol="udp" accept`} {
		if !strings.Contains(rich, r+"\n") {
			t.Fatalf("public 区域缺少富规则 %s: %q", r, rich)
		}
	}
	if readFile(dir, "trusted.if") != "tun0\n" || readFile(dir, "trusted.rich") != "" {
		t.Fatalf("网卡应只加入 trusted 区域: if=%q rich=%q", readFile(dir, "trusted.if"), readFile(dir, "trusted.rich"))
	}
	if log := readFile(dir, "nft.log"); log != "" {
		t.Fatalf("不应写 firewalld 的 nft 表: %q", log)
	}
	if _, err := os.Stat(filepath.Join(dir, "fwopen-firewalld.json")); err != nil {
		t.Fatalf("应记录写入的规则: %v", err)
	}

	// 再次对账不重复写入
	_ = os.Remove(filepath.Join(dir, "fwd.log"))
	m.reconcile(ctx, false)
	if log := readFile(dir, "fwd.log"); strings.Contains(log, "--add-") || strings.Contains(log, "--remove-") {
		t.Fatalf("规则齐全时不应改动: %q", log)
	}

	// firewall-cmd --reload 清掉运行时规则后补回
	for _, f := range []string{"public.rich", "trusted.if"} {
		_ = os.Remove(filepath.Join(dir, f))
	}
	m.reconcile(ctx, false)
	if !strings.Contains(readFile(dir, "public.rich"), "34101") || readFile(dir, "trusted.if") != "tun0\n" {
		t.Fatalf("重载后应补回: %q %q", readFile(dir, "public.rich"), readFile(dir, "trusted.if"))
	}

	// 两个 owner 共用同一条富规则：撤销其中一个时保留
	m.owners["b"] = &ownerState{ports: normalize([]Port{{Proto: "tcp", Port: 34101}})}
	m.reconcile(ctx, false)
	delete(m.owners, "a")
	m.reconcile(ctx, false)
	if rich := readFile(dir, "public.rich"); rich != "rule port port=\"34101\" protocol=\"tcp\" accept\n" || readFile(dir, "trusted.if") != "" {
		t.Fatalf("应只保留 b 仍需要的规则: %q %q", rich, readFile(dir, "trusted.if"))
	}

	// 进程被强制结束后重启：按记录文件清理遗留规则
	fwdState.mu.Lock()
	fwdState.entries, fwdState.loaded = nil, false
	fwdState.mu.Unlock()
	m2 := &manager{be: &cmdBackend{}, owners: map[string]*ownerState{}}
	m2.reconcile(ctx, false)
	if rich := readFile(dir, "public.rich"); rich != "" {
		t.Fatalf("遗留规则应清理: %q", rich)
	}
	if _, err := os.Stat(filepath.Join(dir, "fwopen-firewalld.json")); !os.IsNotExist(err) {
		t.Fatalf("没有规则时应删除记录文件: %v", err)
	}
}

// 不是 Gately 写入的同名规则不删除
func TestFirewalldKeepsForeignRules(t *testing.T) {
	dir := fakeBins(t, map[string]string{"nft": fakeNFTFirewalld, "firewall-cmd": fakeFirewallCmd})
	useFwdState(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "public.rich"), []byte("rule port port=\"22\" protocol=\"tcp\" accept\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := &manager{be: &cmdBackend{}, owners: map[string]*ownerState{}}
	m.reconcile(context.Background(), false)
	if !strings.Contains(readFile(dir, "public.rich"), `port="22"`) {
		t.Fatal("不应删除其他人写入的富规则")
	}
}

// 登记前用户已加的网卡与富规则（例如按 Tailscale 文档把 tailscale0 加入 trusted）：视为已放行，撤销登记时不删除
func TestFirewalldKeepsPreexistingRules(t *testing.T) {
	dir := fakeBins(t, map[string]string{"nft": fakeNFTFirewalld, "firewall-cmd": fakeFirewallCmd})
	useFwdState(t, dir)
	const rule = `rule port port="41641" protocol="udp" accept`
	if err := os.WriteFile(filepath.Join(dir, "trusted.if"), []byte("tailscale0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "public.rich"), []byte(rule+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	m := &manager{be: &cmdBackend{}, owners: map[string]*ownerState{}}
	ports := normalize(append([]Port{{Proto: "udp", Port: 41641}}, ForIface("tailscale0")...))
	m.owners["a"] = &ownerState{ports: ports}
	m.owners["b"] = &ownerState{ports: ports}
	m.reconcile(ctx, false)
	if o := m.owners["a"]; !o.ok {
		t.Fatalf("已存在的规则应视为已放行: %+v", o)
	}
	if log := readFile(dir, "fwd.log"); strings.Contains(log, "--add-") {
		t.Fatalf("已存在的规则不应重复写入: %q", log)
	}
	delete(m.owners, "a")
	m.reconcile(ctx, false)
	delete(m.owners, "b")
	m.reconcile(ctx, false)
	if readFile(dir, "trusted.if") != "tailscale0\n" || readFile(dir, "public.rich") != rule+"\n" {
		t.Fatalf("用户原有的规则不应删除: if=%q rich=%q", readFile(dir, "trusted.if"), readFile(dir, "public.rich"))
	}
	if log := readFile(dir, "fwd.log"); strings.Contains(log, "--remove-") {
		t.Fatalf("不应执行删除: %q", log)
	}
	if _, err := os.Stat(filepath.Join(dir, "fwopen-firewalld.json")); !os.IsNotExist(err) {
		t.Fatalf("撤销后应清空记录: %v", err)
	}
}

func TestFirewalldZoneConflict(t *testing.T) {
	dir := fakeBins(t, map[string]string{"nft": fakeNFTFirewalld, "firewall-cmd": fakeFirewallCmd})
	useFwdState(t, dir)
	m := &manager{be: &cmdBackend{}, owners: map[string]*ownerState{"a": {ports: normalize(ForIface("busy0"))}}}
	m.reconcile(context.Background(), false)
	if o := m.owners["a"]; o.ok || !strings.Contains(o.status, "其他区域") {
		t.Fatalf("网卡已绑定其他区域时应说明原因: %+v", o)
	}
}

// firewalld 管理防火墙、却没有 firewall-cmd（例如容器内）：报告原因，不写 firewalld 的表
func TestFirewalldMissingCmd(t *testing.T) {
	dir := fakeBins(t, map[string]string{"nft": fakeNFTFirewalld})
	useFwdState(t, dir)
	m := &manager{be: &cmdBackend{}, owners: map[string]*ownerState{"a": {ports: normalize([]Port{{Proto: "tcp", Port: 80}})}}}
	m.reconcile(context.Background(), false)
	if o := m.owners["a"]; o.ok || !strings.Contains(o.status, "firewall-cmd") {
		t.Fatalf("应提示需要 firewall-cmd: %+v", o)
	}
	if log := readFile(dir, "nft.log"); log != "" {
		t.Fatalf("不应写 firewalld 的 nft 表: %q", log)
	}
}

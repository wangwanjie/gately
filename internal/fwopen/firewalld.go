package fwopen

// firewalld 模式：firewalld 2.x 建表时带 owner 标志（nftables 的 NFT_TABLE_F_OWNER），其他程序往它的链里插规则会被内核拒绝（EPERM），
// 所以检测到 firewalld 在运行时改用 firewall-cmd 做运行时（不写永久配置）放行：
//   - 端口：富规则 rule [family="ipv4"] [destination address="…"] port port="…" protocol="…" accept，
//     加到默认区域与所有活动区域（trusted 区域本来就接受全部流量，跳过）；
//   - 网卡：加入 trusted 区域（入站与经该网卡进来的转发都接受）。网卡已绑定到其他区域时 firewall-cmd 拒绝，原样报告。
//
// 富规则不能带注释，Gately 写过哪些规则记在配置目录的 fwopen-firewalld.json 中：对账时只认这里记录的规则，
// 进程被强制结束后留下的运行时规则在下次启动对账时删除；firewall-cmd --reload 清掉的规则在定时对账时补回。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

var firewallCmdPaths = []string{"/usr/bin/firewall-cmd", "/bin/firewall-cmd", "/usr/sbin/firewall-cmd"}

// fwdKind 为 firewalld 区域对应的 target.Kind。
const fwdKind = "firewalld"

// fwdMissing 为 firewalld 管理防火墙、却找不到 firewall-cmd 时的占位 target.Kind，写入时报告原因。
const fwdMissing = "firewalld-missing"

// fwdTrusted 为放行网卡使用的区域。
const fwdTrusted = "trusted"

// fwdEntry 是 Gately 通过 firewall-cmd 写入的一条放行：Zone 区域，Rule 为富规则原文或网卡名（Iface 为 true 时）。
// Foreign 表示登记时这条富规则或网卡已经存在（用户自己用 firewall-cmd 加的，例如按 Tailscale 文档把 tailscale0 加入 trusted），
// 只记录以便对账时视为已放行，撤销时不删除。
type fwdEntry struct {
	Comment string `json:"comment"`
	Zone    string `json:"zone"`
	Rule    string `json:"rule"`
	Iface   bool   `json:"iface,omitempty"`
	Foreign bool   `json:"foreign,omitempty"`
}

// same 判断两条记录是否为同一登记（忽略 Foreign）。
func (e fwdEntry) same(x fwdEntry) bool {
	return e.Comment == x.Comment && e.Zone == x.Zone && e.Rule == x.Rule && e.Iface == x.Iface
}

// fwdStore 保存 Gately 写入的 firewalld 规则记录，path 为空时只保存在内存中。
type fwdStore struct {
	mu      sync.Mutex
	path    string
	entries []fwdEntry
	loaded  bool
}

var fwdState = &fwdStore{}

// setFirewalldStateDir 设置记录文件所在的目录（配置目录），由 SetInstance 调用。
func setFirewalldStateDir(dir string) {
	fwdState.mu.Lock()
	defer fwdState.mu.Unlock()
	fwdState.path = filepath.Join(dir, "fwopen-firewalld.json")
	fwdState.loaded = false
}

func (s *fwdStore) load() {
	if s.loaded {
		return
	}
	s.loaded = true
	if s.path == "" {
		return
	}
	if b, err := os.ReadFile(s.path); err == nil {
		var list []fwdEntry
		if json.Unmarshal(b, &list) == nil {
			s.entries = list
		}
	}
}

func (s *fwdStore) save() {
	if s.path == "" {
		return
	}
	if len(s.entries) == 0 {
		_ = os.Remove(s.path)
		return
	}
	b, _ := json.MarshalIndent(s.entries, "", "  ")
	_ = os.WriteFile(s.path, b, 0o600)
}

// list 返回记录的副本。
func (s *fwdStore) list() []fwdEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.load()
	return slices.Clone(s.entries)
}

func (s *fwdStore) add(e fwdEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.load()
	for _, x := range s.entries {
		if x.same(e) {
			return
		}
	}
	s.entries = append(s.entries, e)
	s.save()
}

func (s *fwdStore) remove(e fwdEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.load()
	s.entries = slices.DeleteFunc(s.entries, func(x fwdEntry) bool { return x.same(e) })
	s.save()
}

// fwdRich 生成端口对应的富规则，与 firewall-cmd --list-rich-rules 的输出格式一致。
func fwdRich(p Port) string {
	var parts []string
	switch {
	case p.Family == "4":
		parts = append(parts, `family="ipv4"`)
	case p.Family == "6":
		parts = append(parts, `family="ipv6"`)
	}
	if p.Addr != "" {
		parts = append(parts, fmt.Sprintf(`destination address="%s"`, p.Addr))
	}
	parts = append(parts, fmt.Sprintf(`port port="%s" protocol="%s"`, p.portText(), p.Proto), "accept")
	return "rule " + strings.Join(parts, " ")
}

// fwdRunning 判断 firewalld 是否在运行。
func fwdRunning(ctx context.Context, bin string) bool {
	out, err := run(ctx, "", bin, "--state")
	return err == nil && strings.TrimSpace(out) == "running"
}

// parseActiveZones 解析 firewall-cmd --get-active-zones：顶格的行是区域名（默认区域后带 “ (default)”），缩进的行是区域的网卡与来源。
func parseActiveZones(out string) []string {
	var zones []string
	for _, line := range strings.Split(out, "\n") {
		if line == "" || line[0] == ' ' || line[0] == '\t' {
			continue
		}
		zones = append(zones, strings.TrimSuffix(strings.TrimSpace(line), " (default)"))
	}
	return zones
}

// firewalldTargets 返回 firewalld 模式的 targets：每个需要写端口的区域一个，外加放行网卡的 trusted 区域；
// have 为记录中仍存在于 firewalld 运行时配置的规则。
func (b *cmdBackend) firewalldTargets(ctx context.Context) ([]target, map[string][]existing, error) {
	def, err := run(ctx, "", b.fwd, "--get-default-zone")
	if err != nil {
		return nil, nil, err
	}
	zones := []string{strings.TrimSpace(def)}
	if out, err := run(ctx, "", b.fwd, "--get-active-zones"); err == nil {
		zones = append(zones, parseActiveZones(out)...)
	}
	var list []target
	seen := map[string]bool{}
	for _, z := range zones {
		if z == "" || z == fwdTrusted || seen[z] || !safeName.MatchString(z) {
			continue
		}
		seen[z] = true
		list = append(list, target{Kind: fwdKind, Family: "inet", Table: "firewalld", Chain: z, Hook: "input", Policy: "drop"})
	}
	list = append(list, target{Kind: fwdKind, Family: "inet", Table: "firewalld", Chain: fwdTrusted, Hook: "iface", Policy: "drop"})

	// 每个区域只查询一次当前的富规则或网卡
	current := map[string]map[string]bool{}
	for _, t := range list {
		args := []string{"--zone=" + t.Chain, "--list-rich-rules"}
		if t.Chain == fwdTrusted {
			args = []string{"--zone=" + fwdTrusted, "--list-interfaces"}
		}
		out, err := run(ctx, "", b.fwd, args...)
		if err != nil {
			return nil, nil, err
		}
		set := map[string]bool{}
		if t.Chain == fwdTrusted {
			for _, f := range strings.Fields(out) {
				set[f] = true
			}
		} else {
			for _, l := range strings.Split(out, "\n") {
				if l = strings.TrimSpace(l); l != "" {
					set[l] = true
				}
			}
		}
		current[t.Chain] = set
	}
	b.fwdCurrent = current
	have := map[string][]existing{}
	for _, e := range fwdState.list() {
		set, ok := current[e.Zone]
		if !ok {
			// 区域不再活动（例如默认区域改了）：删除留在该区域的规则（原本就存在的不删），需要时按登记在新区域放行
			if !e.Foreign {
				_ = b.fwdRemove(ctx, e)
			}
			fwdState.remove(e)
			continue
		}
		if !set[e.Rule] {
			// 已被 firewall-cmd --reload 清除：记录作废，需要时按登记重新放行
			fwdState.remove(e)
			continue
		}
		key := target{Kind: fwdKind, Family: "inet", Table: "firewalld", Chain: e.Zone}.String()
		have[key] = append(have[key], existing{Comment: e.Comment, Ref: e.Rule})
	}
	return list, have, nil
}

// fwdAdd 用 firewall-cmd 写入一条放行并记录。
func (b *cmdBackend) fwdAdd(ctx context.Context, t target, c string, p Port) error {
	e := fwdEntry{Comment: c, Zone: t.Chain}
	args := []string{"--zone=" + t.Chain}
	if p.Iface != "" {
		e.Rule, e.Iface = p.Iface, true
		args = append(args, "--add-interface="+p.Iface)
	} else {
		e.Rule = fwdRich(p)
		args = append(args, "--add-rich-rule="+e.Rule)
	}
	// 规则已在运行时配置中：同一规则已有记录时沿用其归属，否则是用户自己加的，只记录不写入
	for _, x := range fwdState.list() {
		if x.Zone == e.Zone && x.Rule == e.Rule && x.Iface == e.Iface {
			e.Foreign = x.Foreign
			fwdState.add(e)
			return nil
		}
	}
	if b.fwdCurrent[t.Chain][e.Rule] {
		e.Foreign = true
		fwdState.add(e)
		return nil
	}
	if _, err := run(ctx, "", b.fwd, args...); err != nil {
		if strings.Contains(err.Error(), "ZONE_CONFLICT") {
			return fmt.Errorf("网卡 %s 已绑定到 firewalld 的其他区域，请在该区域中放行，或用 firewall-cmd 把它移到 trusted 区域", p.Iface)
		}
		return err
	}
	fwdState.add(e)
	return nil
}

// fwdDel 用 firewall-cmd 删除一条放行并去掉记录。同一条富规则或网卡被其他登记使用时只去掉记录，不删除。
func (b *cmdBackend) fwdDel(ctx context.Context, t target, e existing) error {
	entry := fwdEntry{Comment: e.Comment, Zone: t.Chain, Rule: e.Ref, Iface: t.Chain == fwdTrusted}
	for _, x := range fwdState.list() {
		if x.same(entry) {
			entry.Foreign = x.Foreign
		}
	}
	fwdState.remove(entry)
	for _, x := range fwdState.list() {
		if x.Zone == entry.Zone && x.Rule == entry.Rule {
			return nil
		}
	}
	if entry.Foreign {
		// 登记前就存在的规则留给用户管理
		return nil
	}
	return b.fwdRemove(ctx, entry)
}

// fwdRemove 用 firewall-cmd 删除记录对应的富规则或网卡。
func (b *cmdBackend) fwdRemove(ctx context.Context, e fwdEntry) error {
	args := []string{"--zone=" + e.Zone, "--remove-rich-rule=" + e.Rule}
	if e.Iface {
		args = []string{"--zone=" + e.Zone, "--remove-interface=" + e.Rule}
	}
	_, err := run(ctx, "", b.fwd, args...)
	return err
}

// errFirewalldNoCmd 在系统防火墙由 firewalld 管理、却没有 firewall-cmd 时返回（例如 Gately 运行在容器中）。
var errFirewalldNoCmd = errors.New("系统防火墙由 firewalld 管理，它的规则表不允许其他程序写入，且找不到 firewall-cmd 命令（容器内部署时请在宿主机用 firewall-cmd 放行）")

// hasFirewalldTable 判断 nft 中是否有 firewalld 的表。
func hasFirewalldTable(chains []target) bool {
	for _, c := range chains {
		if c.Family == "inet" && c.Table == "firewalld" {
			return true
		}
	}
	return false
}

// lookFirewallCmd 返回 firewall-cmd 的路径，没有安装时为空。
func lookFirewallCmd() string {
	return lookPath("firewall-cmd", firewallCmdPaths)
}

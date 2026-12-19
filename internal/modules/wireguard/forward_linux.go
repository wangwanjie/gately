//go:build linux

package wireguard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/demo"
	"github.com/wangwanjie/gately/internal/nftbin"
)

// 转发与源地址转换的实现：
//
//   - 有 nft 时在独立的表 inet gately_wg_<摘要> 中写转发放行与 masquerade，整表替换，删除时整表删除。
//   - 系统里其他表的 forward 基础链（OpenWrt fw4、firewalld、Docker 用 iptables-nft 写的 ip filter FORWARD）
//     可能默认丢弃转发流量；nftables 中任一基础链丢弃数据包即被丢弃，只在自己的表里放行不够，
//     所以还要在这些链的开头插入带注释的放行规则，删除时按注释找回规则句柄删除。
//     iptables-nft 管理的 ip / ip6 filter 表改用 iptables 命令写入（原生 nft 规则会让 iptables -S 报表不兼容），
//     并排在 Docker 的 DOCKER-USER、ufw 的 ufw-before-forward 跳转之后，用户写在其中的转发限制仍然生效。
//   - 旧版 iptables（iptables-legacy）的 FORWARD 链默认丢弃时同样插入放行规则；
//     没有 nft 时 masquerade 也写到 iptables-legacy 的 nat 表。
//   - 打开内核的 IP 转发开关；容器内 /proc/sys 只读时检查是否已经开启，未开启时提示在宿主机开启。
//     停用时不关闭 IP 转发：它是全局开关，可能被其他程序依赖。

// fwdCmdTimeout 是单条防火墙命令的超时。
const fwdCmdTimeout = 10 * time.Second

// sbinDirs 是 PATH 之外查找命令的目录：以服务方式运行时 PATH 里常常没有 sbin 目录。
var sbinDirs = []string{"/usr/sbin", "/sbin", "/usr/bin", "/bin"}

func lookCmd(name string) string {
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	for _, d := range sbinDirs {
		p := d + "/" + name
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return p
		}
	}
	return ""
}

// fwdRun 执行防火墙命令；nft 由 nftbin 执行（镜像自带的旧版 nft 崩溃时改用新版）。
func fwdRun(ctx context.Context, stdin, bin string, args ...string) (string, error) {
	if err := demo.Check(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, fwdCmdTimeout)
	defer cancel()
	out, errOut, err := nftbin.Run(ctx, stdin, bin, args...)
	if err != nil {
		msg := strings.TrimSpace(errOut)
		if msg == "" {
			msg = err.Error()
		}
		if len(msg) > 400 {
			msg = msg[:400]
		}
		return out, errors.New(msg)
	}
	return out, nil
}

// fwdTag 是规则注释，用于找回 Gately 插入的规则。
func fwdTag(key string) string { return "gately-wg:" + key }

// fwdTable 是实例独占的 nft 表名。
func fwdTable(key string) string {
	sum := sha256.Sum256([]byte(key))
	return "gately_wg_" + hex.EncodeToString(sum[:4])
}

// nftQuote 把网卡名写成 nft 字符串（网卡名已校验为字母、数字与 _ . -）。
func nftQuote(s string) string { return `"` + s + `"` }

// nftScript 返回实例独占表的完整定义：先确保表存在再删除，然后重建，nft -f 原子执行。
func nftScript(table string, r fwdRules) string {
	var b strings.Builder
	fmt.Fprintf(&b, "table inet %s {}\ndelete table inet %s\ntable inet %s {\n", table, table, table)
	ifn := nftQuote(r.Iface)
	b.WriteString("  chain forward {\n    type filter hook forward priority -5; policy accept;\n")
	fmt.Fprintf(&b, "    iifname %s accept\n    oifname %s ct state established,related accept\n  }\n", ifn, ifn)
	if r.Masquerade && (len(r.V4) > 0 || len(r.V6) > 0) {
		b.WriteString("  chain postrouting {\n    type nat hook postrouting priority 100; policy accept;\n")
		if len(r.V4) > 0 {
			fmt.Fprintf(&b, "    ip saddr { %s } oifname != %s masquerade\n", joinPrefixes(r.V4), ifn)
		}
		if len(r.V6) > 0 {
			fmt.Fprintf(&b, "    ip6 saddr { %s } oifname != %s masquerade\n", joinPrefixes(r.V6), ifn)
		}
		b.WriteString("  }\n")
	}
	b.WriteString("}\n")
	return b.String()
}

// nftChain 是 nft -j list chains 输出中的链。
type nftChain struct {
	Family string `json:"family"`
	Table  string `json:"table"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Hook   string `json:"hook"`
}

// parseForwardChains 从 nft -j list chains 的输出中取出其他表的 filter 类型 forward 基础链。
func parseForwardChains(raw string, own string) ([]nftChain, error) {
	var doc struct {
		Nftables []struct {
			Chain *nftChain `json:"chain"`
		} `json:"nftables"`
	}
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, err
	}
	var out []nftChain
	for _, it := range doc.Nftables {
		c := it.Chain
		if c == nil || c.Hook != "forward" || c.Type != "filter" || c.Table == own {
			continue
		}
		switch c.Family {
		case "ip", "ip6", "inet":
			out = append(out, *c)
		}
	}
	return out, nil
}

// parseTaggedHandles 从 nft -j -a list chain 的输出中取出注释为 tag 的规则句柄。
func parseTaggedHandles(raw, tag string) []int {
	var doc struct {
		Nftables []struct {
			Rule *struct {
				Handle  int    `json:"handle"`
				Comment string `json:"comment"`
			} `json:"rule"`
		} `json:"nftables"`
	}
	if json.Unmarshal([]byte(raw), &doc) != nil {
		return nil
	}
	var out []int
	for _, it := range doc.Nftables {
		if it.Rule != nil && it.Rule.Comment == tag {
			out = append(out, it.Rule.Handle)
		}
	}
	return out
}

// applyForward 按 r 写入转发规则，返回需要展示给用户的提示（例如 IP 转发未开启）。
// r.Forward 为 false 时删除全部规则。
func applyForward(ctx context.Context, key string, r fwdRules) ([]string, error) {
	if !r.Forward {
		removeForward(ctx, key)
		return nil, nil
	}
	var notes []string
	if n := enableIPForward(len(r.V6) > 0 || r.HasV6); n != "" {
		notes = append(notes, n)
	}
	tag := fwdTag(key)
	nft := lookCmd("nft")
	legacy := lookCmd("iptables-legacy")
	if nft != "" {
		if _, err := fwdRun(ctx, "", nft, "list", "tables"); err != nil {
			// 内核没有 nf_tables（如群晖 DSM）时改用 iptables-legacy
			nft = ""
		}
	}
	if nft == "" && legacy == "" {
		if p := lookCmd("iptables"); p != "" {
			legacy = p
		}
	}
	if nft == "" && legacy == "" {
		return notes, errors.New("找不到 nft 或 iptables 命令，无法写入转发规则")
	}
	if nft != "" {
		if _, err := fwdRun(ctx, nftScript(fwdTable(key), r), nft, "-f", "-"); err != nil {
			return notes, fmt.Errorf("写入 nftables 规则失败: %v", err)
		}
		iptN := iptablesNFT(ctx)
		managed, err := nftForeign(ctx, nft, key, r.Iface, true, iptN != "")
		if err != nil {
			notes = append(notes, "在系统防火墙的转发链中放行失败: "+err.Error())
		}
		// iptables-nft 的 FORWARD 链只在表已存在时写入（避免凭空创建 filter 表），不写 masquerade（已在独占表中）
		if managed.v4 || managed.v6 {
			ip4, ip6 := "", ""
			if managed.v4 {
				ip4 = iptN
			}
			if managed.v6 {
				ip6 = lookCmd("ip6tables")
			}
			if err := iptApply(ctx, ip4, ip6, tag, r, false); err != nil {
				notes = append(notes, "在 iptables 的 FORWARD 链中放行失败: "+err.Error())
			}
		}
	}
	// 有 nft 时只在旧版 iptables 的 FORWARD 链确实在用（默认丢弃或已有规则）时才写入，免得在只用 nftables 的系统上
	// 额外创建一套 iptables-legacy 规则
	if legacy != "" && (nft == "" || iptForwardInUse(ctx, legacy)) {
		if err := iptApply(ctx, legacy, lookCmd(strings.Replace(legacyBase(legacy), "iptables", "ip6tables", 1)), tag, r, nft == ""); err != nil {
			if nft == "" {
				return notes, err
			}
			notes = append(notes, "在 iptables 的 FORWARD 链中放行失败: "+err.Error())
		}
	}
	return notes, nil
}

// legacyBase 返回命令文件名。
func legacyBase(p string) string {
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		return p[i+1:]
	}
	return p
}

// iptManaged 记录 iptables-nft 管理、交给 iptables 命令写入的转发链所在的地址族。
type iptManaged struct{ v4, v6 bool }

// isIptNFTChain 判断链是否由 iptables-nft 管理（ip / ip6 filter 表的 FORWARD 链）。
func isIptNFTChain(c nftChain) bool {
	return (c.Family == "ip" || c.Family == "ip6") && c.Table == "filter" && c.Name == "FORWARD"
}

// nftForeign 在其他表的 forward 基础链中删除本实例的放行规则，add 为 true 时再在链首插入。
// iptNFT 为 true 时（iptables 是 nf_tables 版本）不往 iptables-nft 的链里插入原生 nft 规则，返回这些链的地址族由调用方用 iptables 命令写入。
func nftForeign(ctx context.Context, nft, key, iface string, add, iptNFT bool) (iptManaged, error) {
	var managed iptManaged
	raw, err := fwdRun(ctx, "", nft, "-j", "list", "chains")
	if err != nil {
		return managed, err
	}
	chains, err := parseForwardChains(raw, fwdTable(key))
	if err != nil {
		return managed, err
	}
	tag := fwdTag(key)
	var errs []string
	for _, c := range chains {
		if strings.HasPrefix(c.Table, "gately_wg_") {
			continue
		}
		skip := iptNFT && isIptNFTChain(c)
		if skip {
			if c.Family == "ip" {
				managed.v4 = true
			} else {
				managed.v6 = true
			}
		}
		out, err := fwdRun(ctx, "", nft, "-j", "-a", "list", "chain", c.Family, c.Table, c.Name)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		// 删除时也清理 iptables-nft 链里的原生规则（早期版本写入过）
		for _, h := range parseTaggedHandles(out, tag) {
			_, _ = fwdRun(ctx, "", nft, "delete", "rule", c.Family, c.Table, c.Name, "handle", fmt.Sprint(h))
		}
		if !add || skip {
			continue
		}
		ifn := nftQuote(iface)
		// 先插入回程规则再插入出站规则，两条都位于链首，出站规则在最前
		rules := []string{
			fmt.Sprintf("oifname %s ct state established,related counter accept comment %s", ifn, nftQuote(tag)),
			fmt.Sprintf("iifname %s counter accept comment %s", ifn, nftQuote(tag)),
		}
		for _, rule := range rules {
			args := append([]string{"insert", "rule", c.Family, c.Table, c.Name}, strings.Fields(rule)...)
			if _, err := fwdRun(ctx, "", nft, args...); err != nil {
				errs = append(errs, fmt.Sprintf("%s %s %s: %v", c.Family, c.Table, c.Name, err))
				break
			}
		}
	}
	if len(errs) > 0 {
		return managed, errors.New(strings.Join(errs, "; "))
	}
	return managed, nil
}

// iptablesNFT 返回 nf_tables 版本的 iptables 命令路径（iptables -V 含 nf_tables），不是时返回空。
func iptablesNFT(ctx context.Context) string {
	p := lookCmd("iptables")
	if p == "" {
		return ""
	}
	out, err := fwdRun(ctx, "", p, "-V")
	if err != nil || !strings.Contains(out, "nf_tables") {
		return ""
	}
	return p
}

// iptRules 返回 iptables 规则参数（不含 -A/-I/-D 与链名之前的部分）：链、规则。
func iptRules(tag string, r fwdRules, v6, masq bool) [][]string {
	cm := []string{"-m", "comment", "--comment", tag}
	out := [][]string{
		append([]string{"filter", "FORWARD", "-o", r.Iface, "-m", "conntrack", "--ctstate", "RELATED,ESTABLISHED"}, append(cm, "-j", "ACCEPT")...),
		append([]string{"filter", "FORWARD", "-i", r.Iface}, append(cm, "-j", "ACCEPT")...),
	}
	if !masq || !r.Masquerade {
		return out
	}
	src := r.V4
	if v6 {
		src = r.V6
	}
	for _, p := range src {
		out = append(out, append([]string{"nat", "POSTROUTING", "-s", p.String(), "!", "-o", r.Iface}, append(cm, "-j", "MASQUERADE")...))
	}
	return out
}

// forwardHooks 是 FORWARD 链中供用户编写转发限制的跳转目标（Docker 文档要求自定义规则写在 DOCKER-USER），
// 放行规则插在它们之后，用户的限制先生效。
var forwardHooks = []string{"-j DOCKER-USER", "-j ufw-before-forward", "-j ufw6-before-forward"}

// iptForwardPos 返回 FORWARD 链中放行规则的插入位置（从 1 开始）：最后一个用户限制跳转之后，没有时为 1。
func iptForwardPos(rules string) int {
	pos, n := 1, 0
	for _, line := range strings.Split(rules, "\n") {
		if !strings.HasPrefix(line, "-A FORWARD ") {
			continue
		}
		n++
		for _, h := range forwardHooks {
			if strings.HasSuffix(strings.TrimSpace(line), h) {
				pos = n + 1
			}
		}
	}
	return pos
}

// iptApply 在 iptables（与 ip6tables）中删除旧规则后写入新规则，命令路径为空的地址族跳过。
// masq 为 true 时同时写 masquerade（没有 nft 时）。
func iptApply(ctx context.Context, ipt, ip6t, tag string, r fwdRules, masq bool) error {
	iptRemove(ctx, ipt, ip6t, tag)
	write := func(bin string, v6 bool) error {
		pos := "1"
		if out, err := fwdRun(ctx, "", bin, "-w", "-t", "filter", "-S", "FORWARD"); err == nil {
			pos = fmt.Sprint(iptForwardPos(out))
		}
		for _, rule := range iptRules(tag, r, v6, masq) {
			args := []string{"-w", "-t", rule[0]}
			if rule[1] == "FORWARD" {
				args = append(args, "-I", rule[1], pos)
			} else {
				args = append(args, "-A", rule[1])
			}
			if _, err := fwdRun(ctx, "", bin, append(args, rule[2:]...)...); err != nil {
				return err
			}
		}
		return nil
	}
	if ipt != "" {
		if err := write(ipt, false); err != nil {
			return err
		}
	}
	if ip6t != "" && (len(r.V6) > 0 || r.HasV6) {
		if err := write(ip6t, true); err != nil {
			return err
		}
	}
	return nil
}

// iptRemove 按注释删除 iptables 与 ip6tables 中本实例的规则。
func iptRemove(ctx context.Context, ipt, ip6t, tag string) {
	for _, bin := range []string{ipt, ip6t} {
		if bin == "" {
			continue
		}
		for _, table := range []string{"filter", "nat"} {
			out, err := fwdRun(ctx, "", bin, "-w", "-t", table, "-S")
			if err != nil {
				continue
			}
			for _, line := range strings.Split(out, "\n") {
				if !strings.HasPrefix(line, "-A ") || !hasIptComment(line, tag) {
					continue
				}
				args := append([]string{"-w", "-t", table, "-D"}, splitIptLine(strings.TrimPrefix(line, "-A "))...)
				_, _ = fwdRun(ctx, "", bin, args...)
			}
		}
	}
}

// hasIptComment 判断 iptables -S 输出的一行是否带有注释 tag（注释含空白时会被加上引号）。
func hasIptComment(line, tag string) bool {
	return strings.Contains(line+" ", "--comment "+tag+" ") || strings.Contains(line, `--comment "`+tag+`"`)
}

// iptForwardInUse 判断 iptables 的 FORWARD 链是否在用：默认丢弃或已有规则。
func iptForwardInUse(ctx context.Context, ipt string) bool {
	out, err := fwdRun(ctx, "", ipt, "-w", "-t", "filter", "-S", "FORWARD")
	if err != nil {
		return false
	}
	return strings.Contains(out, "-P FORWARD DROP") || strings.Contains(out, "-A FORWARD")
}

// splitIptLine 按空白拆分 iptables -S 输出的一行，去掉注释值两侧的引号。
func splitIptLine(s string) []string {
	var out []string
	var cur strings.Builder
	inQ := false
	for _, ch := range s {
		switch {
		case ch == '"':
			inQ = !inQ
		case ch == ' ' && !inQ:
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(ch)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// removeForward 删除实例写入的全部转发规则。
func removeForward(ctx context.Context, key string) {
	if demo.Check() != nil {
		return
	}
	if nft := lookCmd("nft"); nft != "" {
		_, _ = fwdRun(ctx, "", nft, "delete", "table", "inet", fwdTable(key))
		_, _ = nftForeign(ctx, nft, key, "", false, false)
	}
	tag := fwdTag(key)
	for _, name := range []string{"iptables-legacy", "iptables"} {
		if p := lookCmd(name); p != "" {
			iptRemove(ctx, p, lookCmd(strings.Replace(name, "iptables", "ip6tables", 1)), tag)
		}
	}
}

// checkForward 判断实例的转发规则是否仍然存在（防火墙重载、nft flush ruleset 会清除）。只检查独占表。
func checkForward(ctx context.Context, key string) bool {
	nft := lookCmd("nft")
	if nft == "" {
		return true
	}
	if _, err := fwdRun(ctx, "", nft, "list", "tables"); err != nil {
		return true
	}
	_, err := fwdRun(ctx, "", nft, "list", "table", "inet", fwdTable(key))
	return err == nil
}

// procForward 是 IP 转发开关的路径，v6conf 为各网卡 IPv6 参数所在目录，测试时替换。
var procForward = struct{ v4, v6, v6conf string }{"/proc/sys/net/ipv4/ip_forward", "/proc/sys/net/ipv6/conf/all/forwarding", "/proc/sys/net/ipv6/conf"}

// keepAcceptRA 在打开 IPv6 转发之前把 accept_ra 为 1 的网卡改为 2：开启转发后 accept_ra=1 的网卡不再处理
// 路由通告，靠 SLAAC 获得的 IPv6 默认路由过期后本机 IPv6 断网；accept_ra=2 在转发开启时仍接收路由通告，
// 转发关闭时与 1 相同。
func keepAcceptRA() {
	ents, err := os.ReadDir(procForward.v6conf)
	if err != nil {
		return
	}
	for _, e := range ents {
		switch e.Name() {
		case "all", "default", "lo":
			continue
		}
		p := procForward.v6conf + "/" + e.Name() + "/accept_ra"
		if cur, err := os.ReadFile(p); err == nil && strings.TrimSpace(string(cur)) == "1" {
			_ = os.WriteFile(p, []byte("2\n"), 0o644)
		}
	}
}

// enableIPForward 打开 IP 转发，无法打开且当前未开启时返回提示。
func enableIPForward(v6 bool) string {
	paths := []string{procForward.v4}
	if v6 {
		paths = append(paths, procForward.v6)
	}
	var off []string
	for _, p := range paths {
		if cur, err := os.ReadFile(p); err == nil && strings.TrimSpace(string(cur)) == "1" {
			continue
		}
		if p == procForward.v6 {
			keepAcceptRA()
		}
		if err := os.WriteFile(p, []byte("1\n"), 0o644); err != nil {
			off = append(off, p)
		}
	}
	if len(off) == 0 {
		return ""
	}
	return "IP 转发未开启且无法自动开启（容器内 /proc/sys 只读），请在宿主机执行 sysctl -w net.ipv4.ip_forward=1（IPv6 为 net.ipv6.conf.all.forwarding=1）"
}

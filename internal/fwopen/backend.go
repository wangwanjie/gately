package fwopen

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/demo"
	"github.com/wangwanjie/gately/internal/nftbin"
)

func newBackend() backend {
	if runtime.GOOS != "linux" {
		return unsupported{}
	}
	return &cmdBackend{}
}

type unsupported struct{}

func (unsupported) targets(context.Context) ([]target, map[string][]existing, error) {
	return nil, nil, errUnsupported{}
}
func (unsupported) add(context.Context, target, string, Port) error { return errUnsupported{} }
func (unsupported) del(context.Context, target, existing) error     { return errUnsupported{} }

// cmdBackend 通过 nft / iptables / ip6tables 命令读写防火墙。
type cmdBackend struct {
	nft, iptables, ip6tables string
	// iptNFT / ip6tNFT 表示 iptables / ip6tables 是 nf_tables 版本（iptables-nft），其规则也会出现在 nft 中
	iptNFT, ip6tNFT bool
	// chain 不为 nil 时使用专用链模式（内核没有 nf_tables），见 chain.go
	chain *chainState
	// fwd 为 firewall-cmd 的路径，firewalld 在运行时非空，见 firewalld.go
	fwd string
	// fwdCurrent 为最近一次读取的各 firewalld 区域运行时规则（区域 → 富规则或网卡），fwdAdd 据此识别用户已有的规则
	fwdCurrent map[string]map[string]bool
	// fnos 为最近一次读取的飞牛系统防火墙配置，不是飞牛时为 nil，见 fnos.go
	fnos *fnosState
	// fnosErr 为上次读取飞牛配置的错误，同一错误只记一次日志（对账周期性执行）
	fnosErr string
}

var (
	nftPaths       = []string{"/usr/sbin/nft", "/sbin/nft", "/usr/bin/nft"}
	iptablesPaths  = []string{"/usr/sbin/iptables", "/sbin/iptables", "/usr/bin/iptables"}
	ip6tablesPaths = []string{"/usr/sbin/ip6tables", "/sbin/ip6tables", "/usr/bin/ip6tables"}
	// safeName 限制写入命令的表名与链名，防止异常名称破坏 nft 语句
	safeName = regexp.MustCompile(`^[A-Za-z0-9_.\-]+$`)
)

func lookPath(name string, candidates []string) string {
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	for _, p := range candidates {
		if _, err := exec.LookPath(p); err == nil {
			return p
		}
	}
	return ""
}

func run(ctx context.Context, stdin string, bin string, args ...string) (string, error) {
	// 演示模式下不执行任何外部命令
	if err := demo.Check(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, errb, err := nftbin.Run(ctx, stdin, bin, args...)
	if err != nil {
		msg := strings.TrimSpace(errb)
		if msg == "" {
			msg = err.Error()
		}
		return out, classify(msg)
	}
	return out, nil
}

// classify 把权限错误转换为带部署提示的说明。
func classify(msg string) error {
	low := strings.ToLower(msg)
	if strings.Contains(low, "operation not permitted") || strings.Contains(low, "permission denied") {
		return errors.New("没有修改防火墙的权限（需要 root；Docker 部署需要 host 网络与 cap_add: NET_ADMIN）")
	}
	if len(msg) > 300 {
		msg = msg[:300]
	}
	return errors.New(msg)
}

// iptHasComment 判断 iptables 能否加载 comment 匹配模块（群晖等精简系统没有）。
func iptHasComment(ctx context.Context, bin string) bool {
	_, err := run(ctx, "", bin, "-m", "comment", "-h")
	return err == nil || !strings.Contains(err.Error(), "comment")
}

// kernelNoNFT 判断 nft 基础查询的错误是否表示内核没有 nf_tables：
// 未编入 nf_tables 时 netlink 返回 EINVAL，连 nfnetlink 都没有时返回 EPROTONOSUPPORT 等。
func kernelNoNFT(msg string) bool {
	low := strings.ToLower(msg)
	for _, s := range []string{"invalid argument", "protocol not supported", "address family not supported", "operation not supported"} {
		if strings.Contains(low, s) {
			return true
		}
	}
	return false
}

func (b *cmdBackend) detect(ctx context.Context) {
	b.nft = lookPath("nft", nftPaths)
	b.iptables = lookPath("iptables", iptablesPaths)
	b.ip6tables = lookPath("ip6tables", ip6tablesPaths)
	b.iptNFT, b.ip6tNFT = false, false
	if b.iptables != "" {
		if v, err := run(ctx, "", b.iptables, "-V"); err == nil {
			b.iptNFT = strings.Contains(v, "nf_tables")
		}
	}
	if b.ip6tables != "" {
		if v, err := run(ctx, "", b.ip6tables, "-V"); err == nil {
			b.ip6tNFT = strings.Contains(v, "nf_tables")
		}
	}
	b.fwd = ""
	if bin := lookFirewallCmd(); bin != "" && fwdRunning(ctx, bin) {
		b.fwd = bin
	}
}

// bin 返回 iptables 类链对应的命令。
func (b *cmdBackend) bin(t target) string {
	if t.Kind == "ip6tables" {
		return b.ip6tables
	}
	return b.iptables
}

// targets 返回内核防火墙（nftables / iptables / firewalld）的链，飞牛 fnOS 上再加上它的系统防火墙。
func (b *cmdBackend) targets(ctx context.Context) ([]target, map[string][]existing, error) {
	b.fnos = nil
	list, have, err := b.kernelTargets(ctx)
	if err != nil || !fnosAvailable() {
		return list, have, err
	}
	st, t, rules, err := loadFnos()
	if err != nil {
		// 飞牛配置读不了（例如系统升级改了格式）时只跳过它，nftables / iptables 等仍照常放行
		if msg := err.Error(); msg != b.fnosErr {
			b.fnosErr = msg
			log.Printf("自动放行防火墙：跳过飞牛系统防火墙: %v", err)
		}
		return list, have, nil
	}
	b.fnos = st
	b.fnosErr = ""
	if have == nil {
		have = map[string][]existing{}
	}
	have[t.String()] = rules
	return append(list, t), have, nil
}

// flush 把本轮对账对飞牛防火墙配置的修改写回文件，并让 security_service 重新加载。
func (b *cmdBackend) flush(context.Context) error {
	if b.fnos == nil || !b.fnos.dirty {
		return nil
	}
	if err := demo.Check(); err != nil {
		return err
	}
	if err := b.fnos.save(); err != nil {
		return err
	}
	if b.fnos.enabled {
		fnosReload.request()
	}
	return nil
}

func (b *cmdBackend) kernelTargets(ctx context.Context) ([]target, map[string][]existing, error) {
	if b.chain != nil {
		return b.chainTargets(ctx)
	}
	b.detect(ctx)
	if b.nft == "" && b.iptables == "" && b.fwd == "" {
		return nil, nil, errors.New("没有找到 nft 或 iptables 命令，无法放行防火墙")
	}
	var list []target
	have := map[string][]existing{}
	// hasIPFilter / hasIP6Filter 表示 nft 中存在 iptables-nft / ip6tables-nft 的 filter 表 INPUT 链，
	// ipFwd / ip6Fwd 表示存在其 FORWARD 链
	hasIPFilter, hasIP6Filter := false, false
	ipFwd, ip6Fwd := false, false
	var chainsOut string
	if b.nft != "" {
		out, err := run(ctx, "", b.nft, "-j", "list", "chains")
		chainsOut = out
		switch {
		case err != nil && kernelNoNFT(err.Error()):
			// 内核没有 nf_tables（如群晖 DSM）时 nft 命令存在也无法使用，改用 iptables（legacy）的专用链放行
			if fams := findChainFams(); len(fams) > 0 {
				b.chain = &chainState{fams: fams, known: map[string][]string{}}
				return b.chainTargets(ctx)
			}
			return nil, nil, fmt.Errorf("当前系统内核不支持 nftables，且没有 iptables（legacy）命令，无法放行防火墙: %w", err)
		case err != nil:
			return nil, nil, err
		}
	}
	if b.nft != "" {
		chains, err := parseNFTChains([]byte(chainsOut))
		if err != nil {
			return nil, nil, err
		}
		if hasFirewalldTable(chains) && b.fwd == "" {
			// 表归 firewalld 所有、无法写入，又没有 firewall-cmd：报告原因，不误报成权限不足
			list = append(list, target{Kind: fwdMissing, Family: "inet", Table: "firewalld", Chain: "INPUT", Hook: "input", Policy: "drop"})
		}
		for _, c := range chains {
			if c.Table == "firewalld" {
				// firewalld 的表带 owner 标志，其他程序写入会被内核拒绝，改用 firewall-cmd
				continue
			}
			if c.Family == "ip" && c.Table == "filter" && (c.Chain == "INPUT" || c.Chain == "FORWARD") && b.iptNFT {
				// iptables-nft 管理的 INPUT / FORWARD 链用 iptables 命令写入，iptables -L 等工具才能正常显示；
				// 手写的同名表中其他名字的链（如 input）仍按 nft 处理
				if c.Chain == "INPUT" {
					hasIPFilter = true
				} else {
					ipFwd = true
				}
				continue
			}
			if c.Family == "ip6" && c.Table == "filter" && (c.Chain == "INPUT" || c.Chain == "FORWARD") && b.ip6tNFT {
				if c.Chain == "INPUT" {
					hasIP6Filter = true
				} else {
					ip6Fwd = true
				}
				continue
			}
			rout, err := run(ctx, "", b.nft, "-j", "-a", "list", "chain", c.Family, c.Table, c.Chain)
			if err != nil {
				return nil, nil, err
			}
			busy, rules, err := parseNFTRules([]byte(rout))
			if err != nil {
				return nil, nil, err
			}
			c.Busy = busy
			list = append(list, c)
			have[c.String()] = rules
		}
	}
	// iptables-legacy 的规则不在 nft 中，总是检查；iptables-nft 只在 filter 表已存在时使用，避免凭空创建表
	if b.iptables != "" && (!b.iptNFT || hasIPFilter || b.nft == "") {
		// 群晖 DSM 直接安装时没有 nft，系统自带的 iptables 没有 comment 模块（无法给规则做标记），
		// 命令里的 INPUT 还会被改写成 DEFAULT_INPUT：有 iptables-save 时改用专用链放行
		if b.nft == "" && !b.iptNFT && !iptHasComment(ctx, b.iptables) {
			if fams := findChainFams(); len(fams) > 0 {
				b.chain = &chainState{fams: fams, known: map[string][]string{}}
				return b.chainTargets(ctx)
			}
		}
		out, err := run(ctx, "", b.iptables, "-w", "-S", "INPUT")
		if err != nil {
			return nil, nil, err
		}
		t, rules := parseIPTables(out, "INPUT")
		list = append(list, t)
		have[t.String()] = rules
		// FORWARD 链只用于放行虚拟网卡的转发，读取失败不影响端口放行
		if !b.iptNFT || ipFwd || b.nft == "" {
			if out, err := run(ctx, "", b.iptables, "-w", "-S", "FORWARD"); err == nil {
				t, rules := parseIPTables(out, "FORWARD")
				list = append(list, t)
				have[t.String()] = rules
			}
		}
	}
	if b.fwd != "" {
		fl, fh, err := b.firewalldTargets(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("读取 firewalld 配置失败: %w", err)
		}
		list = append(list, fl...)
		for k, v := range fh {
			have[k] = v
		}
	}
	if b.ip6tables != "" && (!b.ip6tNFT || hasIP6Filter || b.nft == "") {
		out, err := run(ctx, "", b.ip6tables, "-w", "-S", "INPUT")
		if err != nil {
			// 内核未启用 IPv6 时 ip6tables 会报错，不影响 IPv4 的放行
			if b.iptables != "" || b.nft != "" || b.fwd != "" {
				return list, have, nil
			}
			return nil, nil, err
		}
		t, rules := parseIPTables(out, "INPUT")
		t.Kind, t.Family = "ip6tables", "ip6"
		list = append(list, t)
		have[t.String()] = rules
		if !b.ip6tNFT || ip6Fwd || b.nft == "" {
			if out, err := run(ctx, "", b.ip6tables, "-w", "-S", "FORWARD"); err == nil {
				t, rules := parseIPTables(out, "FORWARD")
				t.Kind, t.Family = "ip6tables", "ip6"
				list = append(list, t)
				have[t.String()] = rules
			}
		}
	}
	return list, have, nil
}

// nftMatch 生成 nft 规则的匹配部分：地址族、目标地址与端口（区间）。
func nftMatch(t target, p Port) string {
	var parts []string
	if p.Iface != "" {
		switch {
		case t.Family == "inet" && p.Family == "4":
			parts = append(parts, "meta nfproto ipv4")
		case t.Family == "inet" && p.Family == "6":
			parts = append(parts, "meta nfproto ipv6")
		}
		if p.Out {
			parts = append(parts, fmt.Sprintf("oifname %q", p.Iface))
			switch {
			case p.Src != "" && p.Family == "6":
				parts = append(parts, "ip6 saddr "+p.Src)
			case p.Src != "":
				parts = append(parts, "ip saddr "+p.Src)
			default:
				parts = append(parts, "ct state established,related")
			}
			return strings.Join(parts, " ")
		}
		return strings.Join(append(parts, fmt.Sprintf("iifname %q", p.Iface)), " ")
	}
	switch {
	case p.Addr != "" && p.Family == "6":
		parts = append(parts, "ip6 daddr "+p.Addr)
	case p.Addr != "":
		parts = append(parts, "ip daddr "+p.Addr)
	case t.Family == "inet" && p.Family == "4":
		parts = append(parts, "meta nfproto ipv4")
	case t.Family == "inet" && p.Family == "6":
		parts = append(parts, "meta nfproto ipv6")
	}
	parts = append(parts, p.Proto+" dport "+p.portText())
	return strings.Join(parts, " ")
}

// iptArgs 生成 iptables / ip6tables 规则的匹配参数。
func iptArgs(p Port) []string {
	if p.Iface != "" {
		if p.Out {
			if p.Src != "" {
				return []string{"-o", p.Iface, "-s", p.Src}
			}
			return []string{"-o", p.Iface, "-m", "conntrack", "--ctstate", "RELATED,ESTABLISHED"}
		}
		return []string{"-i", p.Iface}
	}
	port := strconv.Itoa(p.Port)
	if p.last() > p.Port {
		port += ":" + strconv.Itoa(p.last())
	}
	args := []string{"-p", p.Proto, "--dport", port}
	if p.Addr != "" {
		args = append(args, "-d", p.Addr)
	}
	return args
}

func (b *cmdBackend) add(ctx context.Context, t target, c string, p Port) error {
	if b.chain != nil && t.Kind != fnosKind {
		return b.chainAdd(ctx, t, c, p)
	}
	switch t.Kind {
	case fwdKind:
		return b.fwdAdd(ctx, t, c, p)
	case fwdMissing:
		return errFirewalldNoCmd
	case fnosKind:
		if b.fnos == nil {
			return errors.New("没有读取飞牛防火墙配置")
		}
		return b.fnos.add(c, p)
	}
	if t.Kind == "iptables" || t.Kind == "ip6tables" {
		if t.Hook == "forward" {
			// 插入位置取决于 Docker / ufw 跳转的当前位置，同一轮对账中删除旧规则会让位置前移，写入前重新读取
			out, err := run(ctx, "", b.bin(t), "-w", "-S", t.Chain)
			if err != nil {
				return err
			}
			cur, _ := parseIPTables(out, t.Chain)
			t.InsertAt = cur.InsertAt
		}
		_, err := run(ctx, "", b.bin(t), iptInsertArgs(t, c, p)...)
		return err
	}
	stmt := fmt.Sprintf("insert rule %s %s %s %s counter accept comment %q\n", t.Family, t.Table, t.Chain, nftMatch(t, p), c)
	_, err := run(ctx, stmt, b.nft, "-f", "-")
	return err
}

func (b *cmdBackend) del(ctx context.Context, t target, e existing) error {
	if b.chain != nil && t.Kind != fnosKind {
		return b.chainDel(ctx, t, e)
	}
	switch t.Kind {
	case fwdKind:
		return b.fwdDel(ctx, t, e)
	case fwdMissing:
		return nil
	case fnosKind:
		if b.fnos != nil {
			b.fnos.del(e.Ref)
		}
		return nil
	}
	if t.Kind == "iptables" || t.Kind == "ip6tables" {
		args := append([]string{"-w", "-D", t.Chain}, strings.Fields(e.Ref)...)
		_, err := run(ctx, "", b.bin(t), args...)
		return err
	}
	stmt := fmt.Sprintf("delete rule %s %s %s handle %s\n", t.Family, t.Table, t.Chain, e.Ref)
	_, err := run(ctx, stmt, b.nft, "-f", "-")
	return err
}

// iptInsertArgs 生成插入一条 iptables 放行规则的参数：插在 t.InsertAt 指定的位置，未指定时插在第一条。
func iptInsertArgs(t target, c string, p Port) []string {
	pos := t.InsertAt
	if pos < 1 {
		pos = 1
	}
	args := append([]string{"-w", "-I", t.Chain, strconv.Itoa(pos)}, iptArgs(p)...)
	return append(args, "-m", "comment", "--comment", c, "-j", "ACCEPT")
}

// forwardHooks 是 FORWARD 链中供用户编写转发限制的跳转目标：Docker 的 DOCKER-USER（Docker 文档要求自定义规则写在这里），
// ufw 的 ufw-before-forward / ufw6-before-forward（其中调用 ufw route 规则所在的 ufw-user-forward）。
// Gately 的转发放行插在这些跳转之后，用户的限制先于放行生效。
var forwardHooks = map[string]bool{"DOCKER-USER": true, "ufw-before-forward": true, "ufw6-before-forward": true}

// movedSuffix 加在排错位置的 Gately 规则注释后：注释仍归原 owner，但不再对应任何登记，对账时删除并按新位置补回
const movedSuffix = "-moved"

// parseNFTChains 从 `nft -j list chains` 中取出 ip / ip6 / inet 的 filter 类型 input 与 forward 基础链，跳过入侵防护使用的 inet gately 表。
func parseNFTChains(raw []byte) ([]target, error) {
	var doc struct {
		Nftables []struct {
			Chain *struct {
				Family string `json:"family"`
				Table  string `json:"table"`
				Name   string `json:"name"`
				Type   string `json:"type"`
				Hook   string `json:"hook"`
				Prio   int    `json:"prio"`
				Policy string `json:"policy"`
			} `json:"chain"`
		} `json:"nftables"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("解析 nft 输出失败: %w", err)
	}
	var out []target
	for _, it := range doc.Nftables {
		c := it.Chain
		if c == nil || (c.Hook != "input" && c.Hook != "forward") || c.Type != "filter" {
			continue
		}
		if c.Family != "ip" && c.Family != "ip6" && c.Family != "inet" {
			continue
		}
		if c.Family == "inet" && c.Table == "gately" {
			continue
		}
		// 转发只写过滤优先级（0 及以后）的链：fw4 的 mangle_forward（-150）等改包链中提前 accept
		// 会让经虚拟网卡出入的流量跳过其中的 MSS 钳制等规则，而这类链本身不丢弃流量
		if c.Hook == "forward" && c.Prio < 0 {
			continue
		}
		if !safeName.MatchString(c.Table) || !safeName.MatchString(c.Name) {
			continue
		}
		out = append(out, target{Kind: "nft", Family: c.Family, Table: c.Table, Chain: c.Name, Hook: c.Hook, Policy: strings.ToLower(c.Policy)})
	}
	return out, nil
}

// parseNFTRules 从 `nft -j -a list chain` 中取出 Gately 规则，并判断链中是否还有其他规则。
func parseNFTRules(raw []byte) (bool, []existing, error) {
	var doc struct {
		Nftables []struct {
			Rule *struct {
				Handle  int    `json:"handle"`
				Comment string `json:"comment"`
			} `json:"rule"`
		} `json:"nftables"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return false, nil, fmt.Errorf("解析 nft 输出失败: %w", err)
	}
	busy := false
	var rules []existing
	for _, it := range doc.Nftables {
		if it.Rule == nil {
			continue
		}
		if strings.HasPrefix(it.Rule.Comment, commentPrefix) {
			rules = append(rules, existing{Comment: it.Rule.Comment, Ref: strconv.Itoa(it.Rule.Handle)})
			continue
		}
		busy = true
	}
	return busy, rules, nil
}

// parseIPTables 解析 `iptables -S <chain>` 的输出，chain 为 INPUT 或 FORWARD。
func parseIPTables(out, chain string) (target, []existing) {
	t := target{Kind: "iptables", Family: "ip", Table: "filter", Chain: chain, Hook: "input"}
	if chain == "FORWARD" {
		t.Hook = "forward"
	}
	var rules []existing
	lines := strings.Split(out, "\n")
	// hookAt 为 FORWARD 链中最后一个用户限制跳转的序号（从 1 开始），插入位置在它之后；没有时为 0
	hookAt, n := 0, 0
	if t.Hook == "forward" {
		for _, line := range lines {
			f := strings.Fields(strings.TrimSpace(line))
			if len(f) < 2 || f[0] != "-A" || f[1] != chain {
				continue
			}
			n++
			if len(f) == 4 && f[2] == "-j" && forwardHooks[f[3]] {
				hookAt = n
			}
		}
		if hookAt > 0 {
			t.InsertAt = hookAt + 1
		}
	}
	n = 0
	for _, line := range lines {
		f := strings.Fields(strings.TrimSpace(line))
		if len(f) < 2 || f[1] != chain {
			continue
		}
		if f[0] == "-A" {
			n++
		}
		switch f[0] {
		case "-P":
			if len(f) >= 3 {
				t.Policy = strings.ToLower(f[2])
			}
		case "-A":
			c := ""
			for i := 2; i+1 < len(f); i++ {
				if f[i] == "--comment" {
					c = strings.Trim(f[i+1], `"`)
				}
			}
			if strings.HasPrefix(c, commentPrefix) {
				// 删除时按原规则参数匹配，注释可能带引号，去掉后与写入时一致
				ref := make([]string, 0, len(f)-2)
				for _, s := range f[2:] {
					ref = append(ref, strings.Trim(s, `"`))
				}
				if _, mine := ownerOf(c); mine && n < hookAt {
					// 旧版插在第一条、排在 DOCKER-USER 等跳转之前的规则，标记后删除并按新位置补回
					c += movedSuffix
				}
				rules = append(rules, existing{Comment: c, Ref: strings.Join(ref, " ")})
				continue
			}
			t.Busy = true
		}
	}
	return t, rules
}

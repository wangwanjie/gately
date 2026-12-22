// Package explain 计算配置的可解释信息（管理体验第 5 阶段）：对象之间的引用与变更影响（5A），
// 以及两份配置之间按对象的差异（5C 恢复预检、变更说明）。
//
// 输入是各模块配置文件的原始 JSON（与 config.Store.ReadRaw 读到的一致），只解析、不写入，
// 不依赖各模块的代码，模块被裁剪或关闭时同样可用。按地址推断的引用使用四层转发运行时同一个端口映射函数 l4proxy.MapPorts。
package explain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/netip"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/l4proxy"
)

// 引用分析支持的对象类型。
const (
	KindWAF      = "waf"      // WAF 实例（waf.json instances）
	KindListener = "listener" // Web 服务监听（webservice.json listeners）
	KindChannel  = "channel"  // 通知渠道（notify.json channels）
	// KindSite 为 Web 服务站点（含默认站点）：key 为「监听key/站点key」，批量删除或停用时可用逗号连接多个，按一起操作计算影响
	KindSite = "site"
	// KindNotifyRule 为通知规则（notify.json rules）：没有对象引用它，影响为删除或停用后不再有任何规则推送的事件类型（Impact.Uncovered）
	KindNotifyRule = "notifyRule"
)

// maxSites 为一次分析的站点数上限，与批量操作的上限一致。
const maxSites = 500

// Modules 返回分析某类对象需要读取的模块配置（第一个为对象自身所在模块）。
func Modules(kind string) []string {
	switch kind {
	case KindWAF:
		return []string{"waf", "webservice"}
	case KindListener:
		return []string{"webservice", "protoroute", "portforward"}
	case KindChannel, KindNotifyRule:
		return []string{"notify"}
	case KindSite:
		return []string{"webservice", "perf"}
	case KindStorage:
		return []string{"storage", "backup", "ssl", "webdav", "ftp", "smb", "fileusers", "filebrowser", "webservice"}
	case KindRclone:
		return []string{"rclone", "webdav", "ftp", "smb", "fileusers", "filebrowser", "webservice", "ssl", "storage"}
	}
	return nil
}

// SharedConfig 判断配置不属于某个功能模块（如文件服务共享用户 fileusers），不参与「模块不可用」的判断
func SharedConfig(name string) bool {
	return name == "fileusers"
}

// 引用对删除或停用目标对象后的影响（Ref.Effect）。
const (
	// EffectWAFBypass 站点不再经过 WAF 检查（实例不存在或停用时放行）
	EffectWAFBypass = "wafBypass"
	// EffectTargetLost 转发目标失去，经它进入的连接无法转到 Web 服务
	EffectTargetLost = "targetLost"
	// EffectChannelDropped 规则少了这个渠道，仍有其他可用渠道
	EffectChannelDropped = "channelDropped"
	// EffectRuleSilent 规则不再有可用渠道，命中的事件不会发出通知
	EffectRuleSilent = "ruleSilent"
	// EffectSiteUnwatched 性能告警规则不再监控被删除（或停用）的站点，仍监控列表中其他存在且启用的站点
	EffectSiteUnwatched = "siteUnwatched"
	// EffectPerfRuleIdle 性能告警规则列出的站点中已没有其他存在且启用的站点，规则不再对任何站点生效（站点标识不会自动清理）
	EffectPerfRuleIdle = "perfRuleIdle"
)

// Ref 是一个引用目标对象的对象。
type Ref struct {
	// Module 为引用方所在模块，Type 为引用方类型：site、defaultSite、rule、route、notifyRule、perfRule，
	// 存储挂载与 rclone 挂载点的引用方另有 user、sharedUser、instance、certDeploy、backupTarget、mount
	Module string `json:"module"`
	Type   string `json:"type"`
	Key    string `json:"key"`
	Name   string `json:"name"`
	// Parent / ParentName 为上级对象（站点所在监听、路由所在规则）
	Parent     string `json:"parent,omitempty"`
	ParentName string `json:"parentName,omitempty"`
	// Field 为引用所在字段：waf、targetWeb、targetAddresses、channels
	Field string `json:"field"`
	// Enabled 为引用方当前是否启用（上级停用时同样为 false）
	Enabled bool `json:"enabled"`
	// Inferred 为 true 表示按目标地址与端口推断（转发到本机回环地址上监听的端口），或按目录推断（目录与挂载重叠），不是按 key 直接引用
	Inferred bool `json:"inferred,omitempty"`
	// Detail 为推断依据，例如 127.0.0.1:443 或引用方的目录
	Detail string `json:"detail,omitempty"`
	Effect string `json:"effect"`
}

// Impact 是一个对象的引用与变更影响。
type Impact struct {
	Kind  string `json:"kind"`
	Key   string `json:"key"`
	Name  string `json:"name"`
	Found bool   `json:"found"`
	// Enabled 为目标对象当前是否启用
	Enabled bool  `json:"enabled"`
	Refs    []Ref `json:"refs"`
	// Contains 为对象包含、会随删除一起移除的子对象数量（监听下的站点，含已启用的默认站点）
	Contains int `json:"contains,omitempty"`
	// Unavailable 为本次分析需要、但当前实例没有提供（未编译进来或已关闭）的模块，其中的引用无法核对
	Unavailable []string `json:"unavailable,omitempty"`
	// Uncovered 为删除或停用目标通知规则后不再有任何规则推送的事件类型（按 events.Catalog 的顺序），
	// 只用于 notifyRule；目标规则当前已停用或没有启用的渠道时它本就不推送，为空
	Uncovered []string `json:"uncovered,omitempty"`
	// Revision 为参与分析的配置内容摘要，配置变化后不同，删除或停用前据此重新核对
	Revision string `json:"revision"`
}

// Revision 计算参与分析的配置摘要（按模块名排序，缺失的模块按空内容计）。
func Revision(cfgs map[string][]byte, modules []string) string {
	h := sha256.New()
	names := slices.Clone(modules)
	sort.Strings(names)
	for _, n := range names {
		h.Write([]byte(n))
		h.Write([]byte{0})
		h.Write(cfgs[n])
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
}

// Analyze 计算 kind 类型、key 对象的引用与影响。cfgs 为模块名到配置原始 JSON 的映射，缺失的模块视为没有配置。
// unavailable 为当前实例不提供的模块，原样写入结果。kind 不受支持时 Found 为 false。
func Analyze(cfgs map[string][]byte, kind, key string, unavailable []string) Impact {
	out := Impact{Kind: kind, Key: key, Refs: []Ref{}, Unavailable: unavailable, Revision: Revision(cfgs, Modules(kind))}
	switch kind {
	case KindWAF:
		analyzeWAF(cfgs, &out)
	case KindListener:
		analyzeListener(cfgs, &out)
	case KindChannel:
		analyzeChannel(cfgs, &out)
	case KindSite:
		analyzeSites(cfgs, &out)
	case KindNotifyRule:
		analyzeNotifyRule(cfgs, &out)
	case KindStorage:
		analyzeStorage(cfgs, &out)
	case KindRclone:
		analyzeRclone(cfgs, &out)
	}
	return out
}

// 以下为分析所需的最小配置结构，字段名与各模块配置文件一致。

type wsSite struct {
	Key     string   `json:"key"`
	Name    string   `json:"name"`
	Enable  bool     `json:"enable"`
	Domains []string `json:"domains"`
	WAF     string   `json:"waf"`
}

type wsListener struct {
	Key      string   `json:"key"`
	Name     string   `json:"name"`
	Enable   bool     `json:"enable"`
	ListenIP string   `json:"listenIp"`
	Port     int      `json:"port"`
	HTTPPort int      `json:"httpPort"`
	Sites    []wsSite `json:"sites"`
	Default  wsSite   `json:"default"`
}

type l4Route struct {
	Name            string   `json:"name"`
	Disabled        bool     `json:"disabled"`
	TargetAddresses []string `json:"targetAddresses"`
	TargetPort      int      `json:"targetPort"`
	TargetWeb       string   `json:"targetWeb"`
}

type l4Rule struct {
	Key             string    `json:"key"`
	Name            string    `json:"name"`
	Enable          bool      `json:"enable"`
	ListenPorts     string    `json:"listenPorts"`
	TargetAddresses []string  `json:"targetAddresses"`
	TargetPorts     string    `json:"targetPorts"`
	TargetWeb       string    `json:"targetWeb"`
	Routes          []l4Route `json:"routes"`
}

type namedObj struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Enable bool   `json:"enable"`
}

type notifyRule struct {
	Key      string   `json:"key"`
	Name     string   `json:"name"`
	Enable   bool     `json:"enable"`
	Events   []string `json:"events"`
	MinLevel string   `json:"minLevel"`
	Channels []string `json:"channels"`
}

func decode[T any](cfgs map[string][]byte, mod string) T {
	var v T
	if b := cfgs[mod]; len(b) > 0 {
		_ = json.Unmarshal(b, &v)
	}
	return v
}

// siteName 返回站点显示名：名称、第一个域名或 key。
func siteName(s wsSite) string {
	if s.Name != "" {
		return s.Name
	}
	if len(s.Domains) > 0 {
		return s.Domains[0]
	}
	return s.Key
}

func analyzeWAF(cfgs map[string][]byte, out *Impact) {
	wafCfg := decode[struct {
		Instances []namedObj `json:"instances"`
	}](cfgs, "waf")
	for _, in := range wafCfg.Instances {
		if in.Key == out.Key {
			out.Found, out.Name, out.Enabled = true, in.Name, in.Enable
		}
	}
	ws := decode[struct {
		Listeners []wsListener `json:"listeners"`
	}](cfgs, "webservice")
	for _, l := range ws.Listeners {
		for _, s := range l.Sites {
			if s.WAF == out.Key {
				out.Refs = append(out.Refs, Ref{Module: "webservice", Type: "site", Key: s.Key, Name: siteName(s), Parent: l.Key, ParentName: l.Name,
					Field: "waf", Enabled: l.Enable && s.Enable, Effect: EffectWAFBypass})
			}
		}
		if l.Default.WAF == out.Key {
			out.Refs = append(out.Refs, Ref{Module: "webservice", Type: "defaultSite", Key: l.Default.Key, Name: "", Parent: l.Key, ParentName: l.Name,
				Field: "waf", Enabled: l.Enable && l.Default.Enable, Effect: EffectWAFBypass})
		}
	}
}

// loopbackTarget 判断转发目标是否为本机回环地址（127.0.0.0/8、::1、localhost）。
// 只有回环地址能确定连到本机的监听；监听全部地址时局域网地址也可能指向本机，无法仅凭配置确认，不做推断。
func loopbackTarget(host string) bool {
	host = strings.Trim(strings.TrimSpace(host), "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	a, err := netip.ParseAddr(host)
	return err == nil && a.Unmap().IsLoopback()
}

// listenerAccepts 判断监听能否接收发往回环地址的连接：监听全部地址或回环地址。
func listenerAccepts(l wsListener) bool {
	ip := strings.Trim(l.ListenIP, "[]")
	if ip == "" || ip == "0.0.0.0" || ip == "::" {
		return true
	}
	a, err := netip.ParseAddr(ip)
	return err == nil && a.Unmap().IsLoopback()
}

func analyzeListener(cfgs map[string][]byte, out *Impact) {
	ws := decode[struct {
		Listeners []wsListener `json:"listeners"`
	}](cfgs, "webservice")
	var target wsListener
	for _, l := range ws.Listeners {
		if l.Key == out.Key {
			out.Found, out.Name, out.Enabled, target = true, l.Name, l.Enable, l
			out.Contains = len(l.Sites)
			if l.Default.Enable {
				out.Contains++
			}
		}
	}
	ports := map[int]bool{}
	if out.Found && listenerAccepts(target) {
		ports[target.Port] = true
		if target.HTTPPort > 0 {
			ports[target.HTTPPort] = true
		}
	}
	// inferred 返回目标地址中第一个指向本监听端口的回环地址（host:port），没有时为空
	inferred := func(addrs []string, port int) string {
		if !ports[port] {
			return ""
		}
		for _, h := range l4proxy.CleanTargets(addrs) {
			if loopbackTarget(h) {
				return h + ":" + strconv.Itoa(port)
			}
		}
		return ""
	}
	for _, mod := range []string{"protoroute", "portforward"} {
		cfg := decode[struct {
			Rules []l4Rule `json:"rules"`
		}](cfgs, mod)
		for _, r := range cfg.Rules {
			pairs, _ := l4proxy.MapPorts(r.ListenPorts, r.TargetPorts)
			if r.TargetWeb != "" && r.TargetWeb == out.Key {
				out.Refs = append(out.Refs, Ref{Module: mod, Type: "rule", Key: r.Key, Name: r.Name, Field: "targetWeb", Enabled: r.Enable, Effect: EffectTargetLost})
			} else if r.TargetWeb == "" {
				for _, p := range pairs {
					if d := inferred(r.TargetAddresses, p.Target); d != "" {
						out.Refs = append(out.Refs, Ref{Module: mod, Type: "rule", Key: r.Key, Name: r.Name, Field: "targetAddresses", Enabled: r.Enable,
							Inferred: true, Detail: d, Effect: EffectTargetLost})
						break
					}
				}
			}
			for _, rt := range r.Routes {
				enabled := r.Enable && !rt.Disabled
				if rt.TargetWeb != "" {
					if rt.TargetWeb == out.Key {
						out.Refs = append(out.Refs, Ref{Module: mod, Type: "route", Key: rt.Name, Name: rt.Name, Parent: r.Key, ParentName: r.Name,
							Field: "targetWeb", Enabled: enabled, Effect: EffectTargetLost})
					}
					continue
				}
				if len(l4proxy.CleanTargets(rt.TargetAddresses)) == 0 {
					continue
				}
				// 路由目标端口为 0 时与监听端口相同
				for _, p := range pairs {
					tp := rt.TargetPort
					if tp == 0 {
						tp = p.Listen
					}
					if d := inferred(rt.TargetAddresses, tp); d != "" {
						out.Refs = append(out.Refs, Ref{Module: mod, Type: "route", Key: rt.Name, Name: rt.Name, Parent: r.Key, ParentName: r.Name,
							Field: "targetAddresses", Enabled: enabled, Inferred: true, Detail: d, Effect: EffectTargetLost})
						break
					}
				}
			}
		}
	}
}

func analyzeChannel(cfgs map[string][]byte, out *Impact) {
	cfg := decode[struct {
		Channels []namedObj   `json:"channels"`
		Rules    []notifyRule `json:"rules"`
	}](cfgs, "notify")
	enabled := map[string]bool{}
	for _, c := range cfg.Channels {
		enabled[c.Key] = c.Enable
		if c.Key == out.Key {
			out.Found, out.Name, out.Enabled = true, c.Name, c.Enable
		}
	}
	for _, r := range cfg.Rules {
		if !slices.Contains(r.Channels, out.Key) {
			continue
		}
		// 去掉这个渠道后规则是否还有启用的渠道
		effect := EffectRuleSilent
		for _, ck := range r.Channels {
			if ck != out.Key && enabled[ck] {
				effect = EffectChannelDropped
				break
			}
		}
		out.Refs = append(out.Refs, Ref{Module: "notify", Type: "notifyRule", Key: r.Key, Name: r.Name, Field: "channels", Enabled: r.Enable, Effect: effect})
	}
}

// analyzeNotifyRule 计算删除或停用一条通知规则的影响：按事件目录中每类事件的典型级别，
// 找出目标规则会推送、而其余规则都不会推送的事件类型。规则会推送指规则启用、至少有一个启用的渠道、
// 级别不低于最低级别且类型命中事件匹配式，与通知模块运行时的匹配一致（共用 events.MatchType / LevelAtLeast）。
// 事件实际发布时的级别可能与典型级别不同，结果按典型级别估算。
func analyzeNotifyRule(cfgs map[string][]byte, out *Impact) {
	cfg := decode[struct {
		Channels []namedObj   `json:"channels"`
		Rules    []notifyRule `json:"rules"`
	}](cfgs, "notify")
	enabled := map[string]bool{}
	for _, c := range cfg.Channels {
		enabled[c.Key] = c.Enable
	}
	// active 判断规则当前能否推送：启用且至少有一个启用的渠道
	active := func(r notifyRule) bool {
		if !r.Enable {
			return false
		}
		for _, ck := range r.Channels {
			if enabled[ck] {
				return true
			}
		}
		return false
	}
	hits := func(r notifyRule, ev events.TypeInfo) bool {
		return events.LevelAtLeast(ev.Level, r.MinLevel) && events.MatchType(r.Events, ev.Type)
	}
	var target notifyRule
	var others []notifyRule
	for _, r := range cfg.Rules {
		if r.Key == out.Key && !out.Found {
			out.Found, out.Name, out.Enabled, target = true, r.Name, r.Enable, r
			continue
		}
		if active(r) {
			others = append(others, r)
		}
	}
	if !out.Found || !active(target) {
		return
	}
	for _, ev := range events.Catalog {
		if !hits(target, ev) {
			continue
		}
		covered := false
		for _, r := range others {
			if hits(r, ev) {
				covered = true
				break
			}
		}
		if !covered {
			out.Uncovered = append(out.Uncovered, ev.Type)
		}
	}
}

type perfRule struct {
	Key    string   `json:"key"`
	Name   string   `json:"name"`
	Enable bool     `json:"enable"`
	Sites  []string `json:"sites"`
}

// analyzeSites 计算一起删除若干站点的影响。out.Key 为逗号连接的「监听key/站点key」；全部存在时 Found 为 true，
// Name 为站点显示名（多个时用顿号连接），Contains 为找到的站点数。删除与停用共用同一结果：
// 引用方为性能监控告警规则，规则按站点标识列出生效的站点，站点删除后标识不会自动清理，停用期间站点没有数据。
func analyzeSites(cfgs map[string][]byte, out *Impact) {
	var ids []string
	for _, k := range strings.Split(out.Key, ",") {
		if k = strings.TrimSpace(k); k != "" && !slices.Contains(ids, k) {
			ids = append(ids, k)
		}
	}
	if len(ids) == 0 || len(ids) > maxSites {
		return
	}
	ws := decode[struct {
		Listeners []wsListener `json:"listeners"`
	}](cfgs, "webservice")
	var names []string
	found := map[string]bool{}
	// live 为当前存在且启用（所在监听也启用）的站点，规则中其余标识（已删除或已停用的站点）不算仍在监控
	live := map[string]bool{}
	for _, l := range ws.Listeners {
		// 默认站点不能删除，但可以停用，性能告警规则同样可以按「监听key/default」引用它
		all := append(slices.Clone(l.Sites), l.Default)
		for _, s := range all {
			id := l.Key + "/" + s.Key
			if s.Key != "" && l.Enable && s.Enable {
				live[id] = true
			}
			if s.Key != "" && slices.Contains(ids, id) && !found[id] {
				found[id] = true
				names = append(names, siteName(s))
			}
		}
	}
	out.Found = len(found) == len(ids)
	out.Contains = len(found)
	out.Name = strings.Join(names, "、")
	perf := decode[struct {
		Rules []perfRule `json:"rules"`
	}](cfgs, "perf")
	for _, r := range perf.Rules {
		hit, remaining := false, 0
		for _, s := range r.Sites {
			if found[s] {
				hit = true
			} else if live[s] {
				remaining++
			}
		}
		if !hit {
			continue
		}
		effect := EffectSiteUnwatched
		if remaining == 0 {
			effect = EffectPerfRuleIdle
		}
		out.Refs = append(out.Refs, Ref{Module: "perf", Type: "perfRule", Key: r.Key, Name: r.Name, Field: "sites", Enabled: r.Enable, Effect: effect})
	}
}

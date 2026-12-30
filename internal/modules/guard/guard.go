// Package guard 实现入侵防护模块（类似 fail2ban）：按日志规则、诱饵端口与端口扫描检测发现恶意 IP，
// 写入共享封禁表（internal/banlist），并同步到系统防火墙（nftables）在内核层丢弃其全部流量。
//
// 没有 nftables 或权限不足的平台（Windows、macOS、未授予 NET_ADMIN 的容器等）只在 Gately 自身的服务上生效，
// 诱饵端口退化为用户态监听，端口扫描检测不可用。
package guard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wangwanjie/gately/internal/banlist"
	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/fsperm"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/webprobe"
)

// ID 是模块标识。
const ID = "guard"

// 时长上下限（秒）
const (
	defaultBanSeconds    = 3600
	defaultMaxBanSeconds = 7 * 24 * 3600
	maxBanSeconds        = 365 * 24 * 3600
	defaultScanThreshold = 12
	// defaultTrapPorts 是常被扫描、NAS 与家用服务器通常不会对外开放的端口；正在监听的端口会自动排除
	defaultTrapPorts = "23,135,1433,1521,3389,5900,6379,11211"
)

// TrapSettings 是诱饵端口设置：任何来源连接这些端口即被封禁。
type TrapSettings struct {
	Enable bool `json:"enable"`
	// Ports 为端口列表，逗号或换行分隔，支持 5900-5910 这样的范围
	Ports string `json:"ports"`
	// BanSeconds 为封禁时长，0 表示沿用默认时长
	BanSeconds int `json:"banSeconds"`
}

// ScanSettings 是端口扫描检测设置：同一来源每分钟连接本机未开放端口的次数超过阈值即被封禁。
type ScanSettings struct {
	Enable bool `json:"enable"`
	// Threshold 为每分钟允许的未开放端口连接次数
	Threshold int `json:"threshold"`
	// ExcludePorts 为额外视为开放的端口（例如由其他防火墙规则转发的端口），格式同诱饵端口
	ExcludePorts string `json:"excludePorts"`
	BanSeconds   int    `json:"banSeconds"`
	// IPv6Strict 为 true 时 IPv6 来源只允许连接开放端口（正在监听的端口加 ExcludePorts），
	// 第一次连接其他端口即被封禁，不再按 Threshold 计数；IPv4 仍按阈值检测。仅在扫描检测启用时生效
	IPv6Strict bool `json:"ipv6Strict"`
}

// Settings 是模块全局设置。
type Settings struct {
	// Firewall 为 true 时把封禁同步到 nftables，在内核层丢弃被封禁地址的全部流量
	Firewall bool `json:"firewall"`
	// BanSeconds 为默认封禁时长
	BanSeconds int `json:"banSeconds"`
	// Increment 为 true 时同一地址再次被封禁的时长翻倍，最长 MaxBanSeconds
	Increment     bool `json:"increment"`
	MaxBanSeconds int  `json:"maxBanSeconds"`
	// IgnorePrivate 为 true 时内网、回环与链路本地地址不会被自动封禁
	IgnorePrivate bool `json:"ignorePrivate"`
	// IgnoreList 为白名单 IP、网段或域名，域名定时解析，按当前地址生效（见 allowhost.go）
	IgnoreList []string     `json:"ignoreList"`
	Trap       TrapSettings `json:"trap"`
	Scan       ScanSettings `json:"scan"`
	// resolved 为白名单中的域名当前解析到的地址，只存在于运行时的设置快照中，不保存也不输出
	resolved []netip.Prefix
}

type fileConfig struct {
	Settings Settings `json:"settings"`
	Jails    []Jail   `json:"jails"`
}

func defaultSettings() Settings {
	return Settings{
		Firewall: true, BanSeconds: defaultBanSeconds, Increment: true, MaxBanSeconds: defaultMaxBanSeconds,
		IgnorePrivate: true, IgnoreList: []string{},
		Trap: TrapSettings{Ports: defaultTrapPorts},
		Scan: ScanSettings{Threshold: defaultScanThreshold},
	}
}

// privatePrefixes 是“忽略内网地址”包含的网段：回环、私有地址、运营商级 NAT（Tailscale 也使用该段）与链路本地地址。
var privatePrefixes = mustPrefixes("127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "100.64.0.0/10", "169.254.0.0/16",
	"::1/128", "fc00::/7", "fe80::/10")

func mustPrefixes(list ...string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(list))
	for _, s := range list {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}

// Validate 校验并规范化设置。
func (s *Settings) Validate() error {
	if s.BanSeconds == 0 {
		s.BanSeconds = defaultBanSeconds
	}
	if s.BanSeconds < 60 || s.BanSeconds > maxBanSeconds {
		return errors.New("默认封禁时长应在 1 分钟到 365 天之间")
	}
	if s.MaxBanSeconds == 0 {
		s.MaxBanSeconds = defaultMaxBanSeconds
	}
	if s.MaxBanSeconds < s.BanSeconds || s.MaxBanSeconds > maxBanSeconds {
		return errors.New("最长封禁时长应不小于默认时长，且不超过 365 天")
	}
	var list []string
	for _, v := range s.IgnoreList {
		if v = strings.TrimSpace(v); v == "" {
			continue
		}
		if _, err := parsePrefix(v); err != nil {
			host, ok := parseAllowHost(v)
			if !ok {
				return fmt.Errorf("白名单 %q 无效: 需为 IP 地址、CIDR 网段或域名", v)
			}
			v = host
		}
		list = append(list, v)
	}
	if list == nil {
		list = []string{}
	}
	s.IgnoreList = list
	if len(s.allowHosts()) > maxAllowHosts {
		return fmt.Errorf("白名单中的域名最多 %d 个", maxAllowHosts)
	}
	// 0 表示沿用默认时长，-1 表示永久封禁（见 banOptions），其余取值限定在 1 分钟到 365 天
	for _, sec := range []int{s.Trap.BanSeconds, s.Scan.BanSeconds} {
		if sec != 0 && sec != -1 && (sec < 60 || sec > maxBanSeconds) {
			return errors.New("封禁时长应在 1 分钟到 365 天之间")
		}
	}
	ports, err := parsePorts(s.Trap.Ports)
	if err != nil {
		return fmt.Errorf("诱饵端口: %w", err)
	}
	if s.Trap.Enable && len(ports) == 0 {
		return errors.New("启用诱饵端口时至少填写一个端口")
	}
	s.Trap.Ports = formatPorts(ports)
	ex, err := parsePorts(s.Scan.ExcludePorts)
	if err != nil {
		return fmt.Errorf("排除端口: %w", err)
	}
	s.Scan.ExcludePorts = formatPorts(ex)
	if s.Scan.Threshold == 0 {
		s.Scan.Threshold = defaultScanThreshold
	}
	if s.Scan.Threshold < 3 || s.Scan.Threshold > 1000 {
		return errors.New("扫描检测阈值应为每分钟 3~1000 次")
	}
	return nil
}

// parsePrefix 解析 IP 或 CIDR 为网段，IPv4 映射地址按 IPv4 处理。
func parsePrefix(s string) (netip.Prefix, error) {
	s = strings.TrimSpace(s)
	if a, err := netip.ParseAddr(s); err == nil {
		a = a.Unmap()
		return netip.PrefixFrom(a, a.BitLen()), nil
	}
	p, err := netip.ParsePrefix(s)
	if err != nil {
		return netip.Prefix{}, errors.New("需为 IP 地址或 CIDR 网段")
	}
	if p.Addr().Is4In6() {
		if p.Bits() < 96 {
			return netip.Prefix{}, errors.New("需为 IP 地址或 CIDR 网段")
		}
		p = netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96)
	}
	return p.Masked(), nil
}

// ignoreSet 是编译后的白名单。
type ignoreSet struct {
	prefixes []netip.Prefix
}

// ignoreSet 编译白名单；忽略内网地址时一并加入本机网卡所在的 IPv6 网段 local。
func (s Settings) ignoreSet(local []netip.Prefix) *ignoreSet {
	set := &ignoreSet{}
	if s.IgnorePrivate {
		set.prefixes = append(set.prefixes, privatePrefixes...)
		set.prefixes = append(set.prefixes, local...)
	}
	for _, v := range s.IgnoreList {
		if p, err := parsePrefix(v); err == nil {
			set.prefixes = append(set.prefixes, p)
		}
	}
	set.prefixes = append(set.prefixes, s.resolved...)
	return set
}

// overlaps 判断将被封禁的网段是否与白名单重叠。封禁按 IPv6 /64 进行，白名单中的单个地址也要保护它所在的 /64。
func (s *ignoreSet) overlaps(p netip.Prefix) bool {
	if p.Addr().IsLoopback() || p.Addr().IsUnspecified() {
		return true
	}
	for _, q := range s.prefixes {
		if q.Overlaps(p) {
			return true
		}
	}
	return false
}

// contains 按封禁粒度判断地址是否在白名单中。
func (s *ignoreSet) contains(a netip.Addr) bool {
	p, _ := banlist.KeyPrefix(banlist.KeyFor(a))
	return s.overlaps(p)
}

// localPrefixes 返回本机网卡所在的 IPv6 网段（/64 或更长的前缀，按 /64 计），可在测试中替换。
// 家庭网络常把同一个公网 /64 分给局域网内所有设备，而封禁按 /64 进行，
// 不把它视为内网的话，一台设备触发封禁就会连带整个局域网。更短的前缀（如 VPS 共用的 /48）不加入。
var localPrefixes = func() []netip.Prefix {
	var out []netip.Prefix
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok || ipn.IP.To4() != nil {
				continue
			}
			ip, ok := netip.AddrFromSlice(ipn.IP)
			bits, _ := ipn.Mask.Size()
			if !ok || bits < 64 || !ip.IsGlobalUnicast() || ip.IsPrivate() {
				continue
			}
			p := netip.PrefixFrom(ip, 64).Masked()
			if !slices.Contains(out, p) {
				out = append(out, p)
			}
		}
	}
	slices.SortFunc(out, func(a, b netip.Prefix) int { return a.Addr().Compare(b.Addr()) })
	return out
}

// Deps 是由装配处注入的外部能力，避免模块之间直接依赖。
type Deps struct {
	// FollowDocker 持续读取容器新产生的日志行，直到 ctx 取消或出错；Docker 模块关闭时为 nil
	FollowDocker func(ctx context.Context, container string, onLine func(string)) error
}

// Module 是入侵防护模块。
type Module struct {
	mu    sync.Mutex
	store *config.Store
	logs  *logbuf.Buffer
	cfg   fileConfig
	deps  Deps
	// settings 为当前设置的快照，供日志规则、诱饵端口等协程无锁读取（这些协程在 m.mu 持有期间可能被等待退出）
	settings atomic.Pointer[Settings]

	ctx     context.Context
	cancel  context.CancelFunc
	started bool
	// local 为本机网卡所在的 IPv6 网段，定期刷新（受 m.mu 保护）
	local []netip.Prefix
	// hosts 为白名单中各域名的解析结果（受 m.mu 保护），hostWake 通知解析协程立即刷新
	hosts    map[string]*allowHost
	hostWake chan struct{}
	// hostDone 在解析协程退出后关闭，停止模块时等待它
	hostDone chan struct{}
	jails    map[string]*jailRunner
	// webJails 为启用中的 Web 路径探测规则快照，每个请求都会读取，不能经过 m.mu
	webJails atomic.Pointer[[]*jailRunner]
	// tlsJails 为启用中的 TLS 握手失败规则快照，每次握手失败都会读取，不能经过 m.mu
	tlsJails atomic.Pointer[[]*jailRunner]
	fw       *firewall
	trap     *userTrap
	unsub    []func()
	// logins 为最近登录管理后台成功的地址，免于诱饵端口与扫描检测的封禁（见 login.go）
	logins loginTrust

	// saveTimer 延迟保存封禁表，合并短时间内的多次变化；fileMu 保证同一时间只有一次写文件
	saveMu    sync.Mutex
	saveTimer *time.Timer
	fileMu    sync.Mutex
}

// New 创建模块。
func New(deps Deps) *Module {
	return &Module{deps: deps, jails: map[string]*jailRunner{},
		hosts: map[string]*allowHost{}, hostWake: make(chan struct{}, 1)}
}

// ID 实现 module.Module。
func (m *Module) ID() string { return ID }

// Title 实现 module.Module。
func (m *Module) Title() string { return "入侵防护" }

// Init 实现 module.Module。
func (m *Module) Init(env module.Env) error {
	m.store, m.logs = env.Store, env.Logs
	m.cfg = fileConfig{Settings: defaultSettings(), Jails: []Jail{}}
	if _, err := m.store.Load(ID, &m.cfg); err != nil {
		return err
	}
	if err := m.cfg.Settings.Validate(); err != nil {
		m.logs.Add(logbuf.LevelWarn, "", "设置无效，已恢复默认值: "+err.Error())
		m.cfg.Settings = defaultSettings()
	}
	if m.cfg.Jails == nil {
		m.cfg.Jails = []Jail{}
	}
	// 加载后补全留空参数的默认值；只改内存，不回写文件，下次保存时随其他改动一并写入
	for i := range m.cfg.Jails {
		m.cfg.Jails[i].fillDefaults()
	}
	s := m.cfg.Settings
	m.settings.Store(&s)
	m.fw = newFirewall(m.logs.Logger("防火墙"))
	return nil
}

// bansPath 是封禁表的持久化文件。
func (m *Module) bansPath() string {
	return filepath.Join(m.store.Dir(), ID, "bans.json")
}

type bansFile struct {
	Bans     []banlist.Entry            `json:"bans"`
	Offenses map[string]banlist.Offense `json:"offenses"`
}

func (m *Module) loadBans() {
	data, err := os.ReadFile(m.bansPath())
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			m.logs.Add(logbuf.LevelWarn, "", "读取封禁记录失败: "+err.Error())
		}
		return
	}
	var f bansFile
	if err := json.Unmarshal(data, &f); err != nil {
		m.logs.Add(logbuf.LevelWarn, "", "封禁记录格式无效: "+err.Error())
		return
	}
	banlist.Default.Import(f.Bans, f.Offenses)
}

// saveBans 立即把封禁表写入文件。
func (m *Module) saveBans() {
	m.fileMu.Lock()
	defer m.fileMu.Unlock()
	bans, offenses := banlist.Default.Export()
	// 不缩进：封禁多的机器上文件有数百 KB，每次封禁都整份重写，缩进会让写入量多出约三分之一
	data, err := json.Marshal(bansFile{Bans: bans, Offenses: offenses})
	if err != nil {
		return
	}
	dir := filepath.Dir(m.bansPath())
	if err := fsperm.MkdirAll(dir, 0o700); err != nil {
		m.logs.Add(logbuf.LevelWarn, "", "保存封禁记录失败: "+err.Error())
		return
	}
	tmp := m.bansPath() + ".tmp"
	if err := fsperm.WriteFile(tmp, data, 0o600); err != nil {
		m.logs.Add(logbuf.LevelWarn, "", "保存封禁记录失败: "+err.Error())
		return
	}
	if err := os.Rename(tmp, m.bansPath()); err != nil {
		m.logs.Add(logbuf.LevelWarn, "", "保存封禁记录失败: "+err.Error())
	}
}

// saveDelay 是封禁表变化后延迟写文件的时间，期间的变化合并为一次写入；测试中缩短。
var saveDelay = 2 * time.Second

// scheduleSave 在 saveDelay 后保存封禁表，期间的变化合并为一次写入。
func (m *Module) scheduleSave() {
	m.saveMu.Lock()
	defer m.saveMu.Unlock()
	if m.saveTimer != nil {
		return
	}
	m.saveTimer = time.AfterFunc(saveDelay, func() {
		m.saveMu.Lock()
		m.saveTimer = nil
		m.saveMu.Unlock()
		m.saveBans()
	})
}

// Start 实现 module.Module。
func (m *Module) Start(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ctx, m.cancel = context.WithCancel(ctx)
	m.started = true
	// 重新启用模块时沿用停止前的解析结果，解析协程随后刷新
	m.applyHostsLocked()
	s := m.cur()
	m.local = localPrefixes()
	banlist.Default.SetIgnore(s.ignoreSet(m.local).overlaps)
	m.loadBans()
	m.unsub = append(m.unsub, banlist.Default.Subscribe(m.onBanChange))
	m.unsub = append(m.unsub, events.Subscribe(m.onEvent))
	webprobe.SetHandler(m.onWebHit)
	m.unsub = append(m.unsub, func() { webprobe.SetHandler(nil) })
	// TLS 握手失败处理函数只在有规则时注册（见 refreshTLSLocked），没有规则时 Web 服务连分类都不做
	m.unsub = append(m.unsub, func() { webprobe.SetTLSHandler(nil) })
	m.fw.setOnPorts(m.refreshTrap)
	m.fw.start(m.ctx, s, m.local, m.importPortBans, m.onFirewallActive)
	m.applyTrapLocked()
	for _, j := range m.cfg.Jails {
		m.startJailLocked(j)
	}
	go m.pruneLoop(m.ctx)
	m.hostDone = make(chan struct{})
	go m.allowHostLoop(m.ctx, m.hostDone)
	return nil
}

// Stop 实现 module.Module。
func (m *Module) Stop() error {
	m.mu.Lock()
	if !m.started {
		m.mu.Unlock()
		return nil
	}
	m.started = false
	for _, u := range m.unsub {
		u()
	}
	m.unsub = nil
	for k, j := range m.jails {
		j.stop()
		delete(m.jails, k)
	}
	m.refreshWebLocked()
	if m.trap != nil {
		m.trap.stop()
		m.trap = nil
	}
	m.cancel()
	hostDone := m.hostDone
	m.mu.Unlock()
	// 在 m.mu 之外等待：解析协程应用结果时需要这把锁
	<-hostDone
	m.fw.stop()
	banlist.Default.SetIgnore(nil)
	m.logins.clear()
	m.saveMu.Lock()
	if m.saveTimer != nil {
		m.saveTimer.Stop()
		m.saveTimer = nil
	}
	m.saveMu.Unlock()
	m.saveBans()
	return nil
}

func (m *Module) saveLocked() error { return m.store.Save(ID, m.cfg) }

// pruneLoop 定期清除到期的封禁（到期记录由防火墙同步逻辑从 nftables 中移除），并每分钟刷新一次本机所在的 IPv6 网段。
func (m *Module) pruneLoop(ctx context.Context) {
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	tick := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			for _, e := range banlist.Default.Prune() {
				m.logs.Logger("").Infof("%s 的封禁已到期", e.Key)
			}
			tick++
			if tick%4 == 0 {
				m.refreshLocal()
			}
		}
	}
}

// refreshLocal 在本机 IPv6 网段变化（例如运营商重新分配前缀）时更新白名单。
func (m *Module) refreshLocal() {
	local := localPrefixes()
	m.mu.Lock()
	if !m.started || slices.Equal(local, m.local) {
		m.mu.Unlock()
		return
	}
	m.local = local
	s := m.cur()
	banlist.Default.SetIgnore(s.ignoreSet(local).overlaps)
	m.mu.Unlock()
	m.fw.setLocal(m.ctx, local)
}

// localSnapshot 返回本机所在的 IPv6 网段，调用方需持有 m.mu。
func (m *Module) localSnapshotLocked() []netip.Prefix {
	return append([]netip.Prefix{}, m.local...)
}

// onFirewallActive 在防火墙规则生效状态或重定向是否可用变化时调用：重定向生效后诱饵端口由内核交给 Gately 确认，不再直接监听。
func (m *Module) onFirewallActive() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started {
		m.applyTrapLocked()
	}
}

// onBanChange 在封禁表变化时同步防火墙、保存文件。
func (m *Module) onBanChange(c banlist.Change) {
	for _, e := range c.Evicted {
		m.logs.Logger("").Warnf("封禁表已满（上限 %d 条），已移除最早的临时封禁 %s（%s）", banlist.DefaultLimit, e.Key, e.Reason)
	}
	m.fw.change(c)
	if c.Expired && len(c.Added) == 0 {
		// 只是到期清除：文件里留着到期记录无害（加载时会跳过），不为此单独重写文件，
		// 等下一次封禁、解封或模块停止时一并写入
		return
	}
	m.scheduleSave()
}

// banOptions 返回一次自动封禁的参数：sec 为封禁秒数，0 表示沿用默认时长，-1 表示永久。
func (s Settings) banOptions(sec int, reason, source string) banlist.Options {
	o := banlist.Options{Reason: reason, Source: source, Increment: s.Increment, MaxDuration: time.Duration(s.MaxBanSeconds) * time.Second}
	switch {
	case sec < 0:
		o.Permanent = true
	case sec == 0:
		o.Duration = time.Duration(s.BanSeconds) * time.Second
	default:
		o.Duration = time.Duration(sec) * time.Second
	}
	return o
}

// cur 返回当前设置。
func (m *Module) cur() Settings {
	return *m.settings.Load()
}

// ban 按设置封禁地址并记录日志、发布事件。不获取 m.mu，可在被 m.mu 持有者等待的协程中调用。
// jailKey 为封禁规则的稳定 key，写入日志的 obj 字段；诱饵端口等非规则来源传空串。
// rid 为触发封禁的请求的关联 ID（Web 路径探测），为空表示没有对应的单个请求。
func (m *Module) ban(a netip.Addr, sec int, reason, source, jailName, jailKey, rid string) {
	s := m.cur()
	e, added, err := banlist.Default.Ban(banlist.KeyFor(a), s.banOptions(sec, reason, source))
	if err != nil || !added {
		return
	}
	until := "永久"
	if !e.Permanent() {
		until = e.Until.Local().Format("2006-01-02 15:04:05")
	}
	m.logs.Logger(jailName).With(logbuf.Fields{logbuf.FieldObj: jailKey, logbuf.FieldIP: e.Key, logbuf.FieldRID: rid}).Warnf("封禁 %s 至 %s（%s，第 %d 次）", e.Key, until, reason, e.Count)
	events.Publish(events.Event{
		Type:    events.GuardBanned,
		Source:  jailName,
		Level:   events.LevelWarn,
		Title:   fmt.Sprintf("入侵防护封禁了 %s", e.Key),
		Message: fmt.Sprintf("%s：%s，封禁至 %s", jailName, reason, until),
		Fields:  map[string]string{"ip": e.Key, "reason": reason},
	})
}

// portBanReasonMaxPorts 为封禁原因中最多列出的端口数
const portBanReasonMaxPorts = 8

// portBanReason 生成诱饵端口与扫描检测封禁的原因，ports 为该来源命中的端口（升序，可能为空）。
func portBanReason(source string, ports []int) string {
	shown := ports
	if len(shown) > portBanReasonMaxPorts {
		shown = shown[:portBanReasonMaxPorts]
	}
	texts := make([]string, 0, len(shown))
	for _, p := range shown {
		texts = append(texts, strconv.Itoa(p))
	}
	list := strings.Join(texts, ", ")
	if source == banlist.SourceScan {
		switch {
		case len(ports) == 0:
			return "端口扫描"
		case len(ports) > len(shown):
			return fmt.Sprintf("端口扫描（端口 %s 等 %d 个）", list, len(ports))
		default:
			return fmt.Sprintf("端口扫描（端口 %s）", list)
		}
	}
	if len(ports) == 0 {
		return "连接诱饵端口"
	}
	return fmt.Sprintf("连接诱饵端口 %s", list)
}

// importPortBans 接收防火墙经握手确认的诱饵端口与扫描检测来源，写入封禁表（按设置递增时长）。
// ports 为各来源命中的端口，写入封禁原因，方便事后判断是真实扫描还是自家设备误触。
func (m *Module) importPortBans(source string, addrs []netip.Addr, ports portHits) {
	s := m.cur()
	sec, name := s.Trap.BanSeconds, "诱饵端口"
	if source == banlist.SourceScan {
		sec, name = s.Scan.BanSeconds, "扫描检测"
	}
	var keys []string
	// base 为不含端口的原因，用于批量通知的标题；detail 为单个地址的原因（含命中的端口）
	base, detail := portBanReason(source, nil), ""
	for _, a := range addrs {
		reason := portBanReason(source, ports[banlist.KeyFor(a)])
		if m.skipPortBan(a) {
			// 管理后台登录成功的地址免于这两类封禁（防火墙已不重定向它们，这里兜住登录发生在握手确认之间的情形）
			continue
		}
		e, added, err := banlist.Default.Ban(banlist.KeyFor(a), s.banOptions(sec, reason, source))
		if err != nil || !added {
			continue
		}
		keys = append(keys, e.Key)
		detail = reason
		m.logs.Logger(name).Warnf("封禁 %s（%s，第 %d 次）", e.Key, reason, e.Count)
	}
	if len(keys) == 0 {
		return
	}
	// 扫描往往成批出现，每批只发一条通知
	shown := keys
	if len(shown) > 10 {
		shown = shown[:10]
	}
	msg := strings.Join(shown, "、")
	if len(keys) > len(shown) {
		msg = fmt.Sprintf("%s 等 %d 个地址", msg, len(keys))
	}
	if len(keys) == 1 {
		// 只有一个地址时把命中的端口一并写进通知
		msg = fmt.Sprintf("%s：%s", keys[0], detail)
		base = detail
	}
	events.Publish(events.Event{
		Type:    events.GuardBanned,
		Source:  name,
		Level:   events.LevelWarn,
		Title:   fmt.Sprintf("入侵防护因%s封禁了 %d 个 IP", base, len(keys)),
		Message: msg,
		Fields:  map[string]string{"ip": keys[0], "reason": base, "count": fmt.Sprint(len(keys))},
	})
}

// onEvent 把 Gately 内部事件（管理后台登录失败、WAF 拦截）交给来源为“内部事件”的规则计数；
// 管理后台登录成功的地址记为免于诱饵端口与扫描检测的封禁（见 noteLogin）。
func (m *Module) onEvent(e events.Event) {
	ip := e.Fields["ip"]
	if ip == "" {
		return
	}
	if e.Type == events.LoginSuccessful {
		m.noteLogin(e)
		return
	}
	a, ok := parseAddr(ip)
	if !ok {
		return
	}
	m.mu.Lock()
	var hit []*jailRunner
	for _, j := range m.jails {
		// 停用的规则只是占位（m 为 nil），不参与计数
		if j.m != nil && j.jail.Source == SourceEvent && j.jail.Target == e.Type {
			hit = append(hit, j)
		}
	}
	m.mu.Unlock()
	for _, j := range hit {
		if !eventMatchesFilter(j.jail.Filter, j.jail.Ignore, e) {
			continue
		}
		j.record(a, "", func() string { return e.Message })
	}
}

func isEventFieldKey(k string) bool {
	if k == "" {
		return false
	}
	for _, c := range k {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

// eventMatchesFilter 判断内部事件是否匹配过滤与排除规则：
// 每行支持 key=substr（只匹配对应 Fields[key]）或纯子串（优先匹配 reason，其次 path，均为空时回退 Message）。
func eventMatchesFilter(filter, ignore string, e events.Event) bool {
	filters, ignores := splitLines(filter), splitLines(ignore)
	if len(filters) == 0 && len(ignores) == 0 {
		return true
	}
	candidate := e.Fields["reason"]
	if candidate == "" {
		candidate = e.Fields["path"]
	}
	if candidate == "" {
		candidate = e.Message
	}
	matchLine := func(rule string) bool {
		if k, v, ok := strings.Cut(rule, "="); ok && isEventFieldKey(k) {
			return v != "" && strings.Contains(strings.ToLower(e.Fields[k]), strings.ToLower(v))
		}
		return strings.Contains(strings.ToLower(candidate), strings.ToLower(rule))
	}
	matched := len(filters) == 0
	for _, l := range filters {
		if matchLine(l) {
			matched = true
			break
		}
	}
	if !matched {
		return false
	}
	for _, l := range ignores {
		if matchLine(l) {
			return false
		}
	}
	return true
}

// parseAddr 解析 IP 或 host:port 形式的地址。
func parseAddr(s string) (netip.Addr, bool) {
	s = strings.TrimSpace(s)
	if a, err := netip.ParseAddr(s); err == nil {
		return a.Unmap(), true
	}
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap(), true
	}
	return netip.Addr{}, false
}

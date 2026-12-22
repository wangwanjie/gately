// Package wireguard 在本机创建 WireGuard 网卡，把多台服务器、路由器与内网连成私有网络。
// 每个实例是一个网卡，可同时作为服务端（监听端口等对端连入）与客户端（主动连接填写了地址的对端）。
package wireguard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/demo"
	"github.com/wangwanjie/gately/internal/fwopen"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// ID 是模块标识。
const ID = "wireguard"

// 后台循环的间隔，测试时可调整
var (
	// resolveInterval 是检查对端域名解析与重试启动失败实例的间隔
	resolveInterval = 30 * time.Second
	// forwardCheckEvery 表示每隔几轮检查一次转发规则是否被外部清除
	forwardCheckEvery = 2
)

// onlineWindow 是判断对端在线的握手时间窗口：WireGuard 每 2 分钟重新握手，超过 3 分钟没有握手视为离线。
const onlineWindow = 3 * time.Minute

// staleHandshake 是需要重新解析对端域名的握手间隔：超过这个时间没有握手，对端地址可能已经变化（例如 DDNS）。
const staleHandshake = 135 * time.Second

// instRuntime 是一个实例的运行时信息，由模块锁保护。
type instRuntime struct {
	link link
	// linkSig 为创建网卡时的参数签名，变化时重建网卡；网卡不存在时为空
	linkSig string
	// err 为最近一次应用配置的错误，非空时网卡未创建或配置不完整
	err string
	// notes 为不影响运行的提示，例如路由冲突、IP 转发未开启
	notes []string
	// routes 为已添加的路由
	routes []netip.Prefix
	// fwd 为最近一次登记写入的转发规则，Forward 为 false 表示没有规则
	fwd fwdRules
	// fwdGen 为最近一次登记的序号，fwdNotes 为该次执行的提示与错误（规则由 fwdQueue 在锁外执行，完成后回写）
	fwdGen   uint64
	fwdNotes []string
	// resolved 记录对端域名最近一次解析的结果，key 为对端公钥
	resolved map[string]string
}

// Module 是 WireGuard 模块。
type Module struct {
	mu      sync.Mutex
	store   *config.Store
	logs    *logbuf.Buffer
	cfg     fileConfig
	runs    map[string]*instRuntime
	started bool
	owned   *ownedLinks
	fw      *fwopen.Group
	// kick 通知后台循环立即解析对端域名
	kick   chan struct{}
	cancel context.CancelFunc
	done   chan struct{}
	// wgc 是 wgctrl 客户端，首次使用时创建
	wgc wgClient
	// fwq 在锁外执行转发规则的写入与删除
	fwq *fwdQueue
}

// New 创建模块。
func New() *Module {
	m := &Module{
		runs: map[string]*instRuntime{},
		fw:   fwopen.NewGroup("wireguard"),
		kick: make(chan struct{}, 1),
	}
	m.fwq = newFwdQueue(m.fwdDone)
	return m
}

// fwdStopWait 是停止模块时等待转发规则删除完成的最长时间。
const fwdStopWait = 30 * time.Second

// fwdDone 回写一次转发规则执行的结果：只有仍是该实例最近一次登记的结果才显示在运行状态中。
func (m *Module) fwdDone(key string, gen uint64, notes []string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	log := m.moduleLog()
	if in := m.findInstance(key); in != nil {
		log = m.instLog(in)
	}
	if err != nil {
		log.Warnf("%s", err)
	}
	for _, n := range notes {
		log.Warnf("%s", n)
	}
	rt := m.runs[key]
	if rt == nil || rt.fwdGen != gen {
		return
	}
	rt.fwdNotes = append([]string(nil), notes...)
	if err != nil {
		rt.fwdNotes = append(rt.fwdNotes, err.Error())
	}
}

// ID 实现 module.Module。
func (m *Module) ID() string { return ID }

// Title 实现 module.Module。
func (m *Module) Title() string { return "WireGuard 组网" }

// Init 实现 module.Module。
func (m *Module) Init(env module.Env) error {
	m.store, m.logs = env.Store, env.Logs
	m.owned = newOwnedLinks(m.store.Dir())
	fwopen.Setup(m.store.Dir())
	_, err := m.store.Load(ID, &m.cfg)
	return err
}

func (m *Module) saveLocked() error {
	if m.cfg.Instances == nil {
		m.cfg.Instances = []Instance{}
	}
	return m.store.Save(ID, m.cfg)
}

func (m *Module) moduleLog() *logbuf.Logger { return m.logs.Logger("wireguard") }

// logSource 返回实例的日志来源，例如 wireguard:总部。
func logSource(name string) string { return "wireguard:" + name }

// instLog 返回实例的日志写入器，附带实例 key，实例改名后仍能找到它的日志。
func (m *Module) instLog(in *Instance) *logbuf.Logger {
	return m.logs.Logger(logSource(in.Name)).With(logbuf.Fields{logbuf.FieldObj: in.Key})
}

// Start 实现 module.Module。
func (m *Module) Start(ctx context.Context) error {
	m.mu.Lock()
	m.started = true
	if demo.Check() == nil {
		// 清理上次异常退出留下的内核网卡
		cleanupOwned(m.owned)
	}
	for i := range m.cfg.Instances {
		m.applyLocked(m.cfg.Instances[i].Key)
	}
	loopCtx, cancel := context.WithCancel(ctx)
	m.cancel = cancel
	m.done = make(chan struct{})
	done := m.done
	m.mu.Unlock()
	go m.loop(loopCtx, done)
	return nil
}

// Stop 实现 module.Module：删除全部网卡与转发规则。
func (m *Module) Stop() error {
	m.mu.Lock()
	m.started = false
	cancel, done := m.cancel, m.done
	m.cancel, m.done = nil, nil
	for key := range m.runs {
		m.teardownLocked(key)
	}
	if m.wgc != nil {
		m.wgc.Close()
		m.wgc = nil
	}
	m.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
	// 退出前等待转发规则删除完成，不在系统防火墙里留下规则
	if !m.fwq.wait(fwdStopWait) {
		m.moduleLog().Warnf("等待删除转发规则超时")
	}
	m.fw.ClearAll()
	return nil
}

func (m *Module) findInstance(key string) *Instance {
	for i := range m.cfg.Instances {
		if m.cfg.Instances[i].Key == key {
			return &m.cfg.Instances[i]
		}
	}
	return nil
}

// client 返回 wgctrl 客户端。调用方持有 mu。
func (m *Module) clientLocked() (wgClient, error) {
	if m.wgc == nil {
		c, err := newWGClient()
		if err != nil {
			return nil, fmt.Errorf("无法连接 WireGuard 控制接口: %v", err)
		}
		m.wgc = c
	}
	return m.wgc, nil
}

// linkSignature 返回决定是否重建网卡的参数：网卡名、驱动、MTU、地址。其余参数（密钥、端口、对端）原地更新，不中断连接。
func linkSignature(in *Instance) string {
	b, _ := json.Marshal([]any{in.IfName, in.Driver, in.MTU, in.Addresses})
	return string(b)
}

// teardownLocked 删除实例的网卡与规则。调用方持有 mu。
func (m *Module) teardownLocked(key string) {
	rt := m.runs[key]
	m.fw.Want(key, nil, nil)
	if rt == nil {
		return
	}
	if rt.fwd.Forward {
		m.fwq.put(key, fwdRules{})
	}
	if rt.link != nil {
		if err := rt.link.Close(); err != nil {
			m.moduleLog().Warnf("删除网卡 %s 失败: %v", rt.link.Name(), err)
		}
	}
	delete(m.runs, key)
}

// applyLocked 让实例的运行状态与配置一致：停用时删除网卡；网卡参数变化时重建；其余参数原地更新。调用方持有 mu。
func (m *Module) applyLocked(key string) {
	in := m.findInstance(key)
	if in == nil {
		m.teardownLocked(key)
		return
	}
	if !m.started || !in.Enable {
		m.teardownLocked(key)
		return
	}
	log := m.instLog(in)
	rt := m.runs[key]
	if rt == nil {
		rt = &instRuntime{resolved: map[string]string{}}
		m.runs[key] = rt
	}
	// 后台循环会定期重试失败的实例，同一个错误只记录一次日志，免得刷屏
	prevErr := rt.err
	rt.err, rt.notes = "", nil
	fail := func(err error) {
		rt.err = err.Error()
		if rt.err != prevErr {
			log.Errorf("%s", rt.err)
		}
	}
	// 网卡名会写进防火墙规则：手改配置文件或导入备份时不经过接口校验，这里再查一次
	if in.IfName != "" && !ifNameRe.MatchString(in.IfName) {
		fail(errors.New("网卡名只能包含字母、数字与 _ . -，最长 15 个字符"))
		m.dropLinkLocked(key, rt)
		return
	}
	if err := checkConflicts(m.cfg.Instances, in, true); err != nil {
		m.dropLinkLocked(key, rt)
		fail(err)
		return
	}
	if !platformSupported {
		fail(errors.New("WireGuard 组网只支持 Linux 与 macOS"))
		return
	}
	if err := demo.Check(); err != nil {
		fail(err)
		return
	}
	sig := linkSignature(in)
	if rt.link == nil || rt.linkSig != sig {
		m.dropLinkLocked(key, rt)
		l, err := createLink(linkSpec{Name: in.IfName, MTU: in.MTU, Driver: in.Driver, Log: log}, m.owned)
		if err != nil {
			fail(err)
			return
		}
		rt.link, rt.linkSig, rt.routes = l, sig, nil
		log.Infof("已创建网卡 %s（%s）", l.Name(), kindText(l.Kind()))
	}
	if err := m.configureLocked(in, rt); err != nil {
		fail(err)
		return
	}
	addrs, _ := parsePrefixes(in.Addresses, "", true, maxAddresses)
	routes, err := applyNet(rt.link.Name(), netConfig{Addrs: addrs, Routes: in.routePrefixes(), MTU: in.MTU}, rt.routes, func(s string) {
		rt.notes = append(rt.notes, s)
		log.Warnf("%s", s)
	})
	if err != nil {
		fail(err)
		return
	}
	rt.routes = routes
	if in.hasDefaultRoute() {
		rt.notes = append(rt.notes, "对端的 AllowedIPs 含默认路由（0.0.0.0/0、::/0，或 0.0.0.0/1 + 128.0.0.0/1 这类短于 /8 的大网段）：该对端可以经隧道转发任意地址的流量，但 Gately 不为这些网段添加路由，本机的流量不会改走隧道")
	}
	m.applyForwardLocked(in, rt)
	m.syncFirewallLocked(in, rt)
	// 有域名形式的对端地址时让后台循环立即解析
	select {
	case m.kick <- struct{}{}:
	default:
	}
}

// dropLinkLocked 删除网卡与转发规则，但保留运行时（错误信息）。调用方持有 mu。
func (m *Module) dropLinkLocked(key string, rt *instRuntime) {
	if rt.fwd.Forward {
		rt.fwd = fwdRules{}
		rt.fwdGen, rt.fwdNotes = m.fwq.put(key, rt.fwd), nil
	}
	m.fw.Want(key, nil, nil)
	if rt.link != nil {
		_ = rt.link.Close()
		rt.link, rt.linkSig, rt.routes = nil, "", nil
	}
}

func kindText(kind string) string {
	if kind == DriverKernel {
		return "内核"
	}
	return "用户态"
}

// configureLocked 写入私钥、监听端口与对端：已有对端原地更新（保持会话），配置中没有的对端删除。调用方持有 mu。
func (m *Module) configureLocked(in *Instance, rt *instRuntime) error {
	c, err := m.clientLocked()
	if err != nil {
		return err
	}
	priv, err := parseKey(in.PrivateKey, "私钥")
	if err != nil {
		return err
	}
	name := rt.link.Name()
	dev, err := c.Device(name)
	if err != nil {
		return fmt.Errorf("读取网卡 %s 失败: %v", name, err)
	}
	port := in.ListenPort
	cfg := wgtypes.Config{PrivateKey: &priv}
	// 监听端口为 0（随机）时保留当前端口，避免每次保存都换端口
	if port != 0 || dev.ListenPort == 0 {
		cfg.ListenPort = &port
	}
	want := map[wgtypes.Key]bool{}
	for _, p := range in.Peers {
		if !p.Enable {
			continue
		}
		pc, err := peerConfig(&p, rt.resolved)
		if err != nil {
			return fmt.Errorf("对端 %s: %v", p.Name, err)
		}
		want[pc.PublicKey] = true
		cfg.Peers = append(cfg.Peers, pc)
	}
	for _, p := range dev.Peers {
		if !want[p.PublicKey] {
			cfg.Peers = append(cfg.Peers, wgtypes.PeerConfig{PublicKey: p.PublicKey, Remove: true})
		}
	}
	if err := c.ConfigureDevice(name, cfg); err != nil {
		if port != 0 && strings.Contains(err.Error(), "address already in use") {
			return fmt.Errorf("监听端口 %d 已被占用", port)
		}
		return fmt.Errorf("写入 WireGuard 配置失败: %v", err)
	}
	return nil
}

// peerConfig 把对端转为 wgctrl 配置。地址为 IP 时直接使用，为域名时使用后台循环最近一次的解析结果（还没解析时暂不设置）。
func peerConfig(p *Peer, resolved map[string]string) (wgtypes.PeerConfig, error) {
	pub, err := parseKey(p.PublicKey, "公钥")
	if err != nil {
		return wgtypes.PeerConfig{}, err
	}
	psk := wgtypes.Key{}
	if p.PresharedKey != "" {
		if psk, err = parseKey(p.PresharedKey, "预共享密钥"); err != nil {
			return wgtypes.PeerConfig{}, err
		}
	}
	ka := time.Duration(p.Keepalive) * time.Second
	allowed, _ := parsePrefixes(p.AllowedIPs, "", false, maxPrefixes)
	pc := wgtypes.PeerConfig{
		PublicKey:                   pub,
		PresharedKey:                &psk,
		PersistentKeepaliveInterval: &ka,
		ReplaceAllowedIPs:           true,
	}
	for _, a := range allowed {
		pc.AllowedIPs = append(pc.AllowedIPs, *prefixIPNet(a))
	}
	if p.Endpoint != "" {
		addr := p.Endpoint
		if r, ok := resolved[p.PublicKey]; ok && !isIPEndpoint(p.Endpoint) {
			addr = r
		}
		if isIPEndpoint(addr) {
			ua, err := net.ResolveUDPAddr("udp", addr)
			if err == nil {
				pc.Endpoint = ua
			}
		}
	}
	return pc, nil
}

// isIPEndpoint 判断 主机:端口 中的主机是否为 IP。
func isIPEndpoint(s string) bool {
	host, _, err := net.SplitHostPort(s)
	if err != nil {
		return false
	}
	_, err = netip.ParseAddr(host)
	return err == nil
}

func prefixIPNet(p netip.Prefix) *net.IPNet {
	return &net.IPNet{IP: p.Addr().AsSlice(), Mask: net.CIDRMask(p.Bits(), p.Addr().BitLen())}
}

// applyForwardLocked 登记写入或删除转发规则，由 fwdQueue 在锁外执行。调用方持有 mu。
func (m *Module) applyForwardLocked(in *Instance, rt *instRuntime) {
	r := fwdRules{Iface: rt.link.Name(), Forward: in.Forward, Masquerade: in.Masquerade}
	r.V4, r.V6 = prefixesByFamily(in.localPrefixes())
	for _, p := range in.Peers {
		if !p.Enable {
			continue
		}
		ps, _ := parsePrefixes(p.AllowedIPs, "", false, maxPrefixes)
		for _, x := range ps {
			if x.Addr().Is6() {
				r.HasV6 = true
			}
		}
	}
	if !r.Forward && !rt.fwd.Forward {
		return
	}
	rt.fwd = r
	rt.fwdGen = m.fwq.put(in.Key, r)
	if !r.Forward {
		rt.fwdNotes = nil
	}
}

// firewallPorts 返回自动放行需要的端口：监听端口（UDP）与网卡入站。
func (in *Instance) firewallPorts(iface string) []fwopen.Port {
	var out []fwopen.Port
	if in.ListenPort != 0 {
		out = append(out, fwopen.ForListen("udp", "", []int{in.ListenPort})...)
	}
	if iface != "" {
		out = append(out, fwopen.ForIface(iface)...)
	}
	return out
}

// syncFirewallLocked 按自动放行开关登记或撤销防火墙放行。调用方持有 mu。
func (m *Module) syncFirewallLocked(in *Instance, rt *instRuntime) {
	if !in.AutoFirewall || runtime.GOOS != "linux" {
		m.fw.Want(in.Key, nil, nil)
		return
	}
	m.fw.Want(in.Key, in.firewallPorts(rt.link.Name()), m.instLog(in))
}

// removeLocked 在实例删除后删除网卡。调用方持有 mu。
func (m *Module) removeLocked(key string) {
	m.teardownLocked(key)
	// 删除可能解除了与其他实例的冲突
	for i := range m.cfg.Instances {
		if rt := m.runs[m.cfg.Instances[i].Key]; rt != nil && rt.err != "" {
			m.applyLocked(m.cfg.Instances[i].Key)
		}
	}
}

// changedLocked 在实例新增、修改、启停后应用配置；与其他实例冲突而未启动的实例一并重试。调用方持有 mu。
func (m *Module) changedLocked(key string) {
	m.applyLocked(key)
	for i := range m.cfg.Instances {
		k := m.cfg.Instances[i].Key
		if k == key {
			continue
		}
		rt := m.runs[k]
		if rt != nil && rt.err != "" || rt == nil && m.cfg.Instances[i].Enable {
			m.applyLocked(k)
		}
	}
}

// loop 定期解析对端域名、重试启动失败的实例、检查转发规则是否被外部清除。
func (m *Module) loop(ctx context.Context, done chan struct{}) {
	defer close(done)
	t := time.NewTicker(resolveInterval)
	defer t.Stop()
	round := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-m.kick:
			m.resolvePeers(ctx)
		case <-t.C:
			round++
			m.retryFailed()
			if round%forwardCheckEvery == 0 {
				m.checkForwards(ctx)
			}
			m.resolvePeers(ctx)
		}
	}
}

// retryFailed 重试启动失败的实例：例如开机时内核模块还没加载、端口暂时被占用。
func (m *Module) retryFailed() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.started {
		return
	}
	for key, rt := range m.runs {
		if rt.err != "" && rt.link == nil {
			if in := m.findInstance(key); in != nil && checkConflicts(m.cfg.Instances, in, true) == nil {
				m.applyLocked(key)
			}
		}
	}
}

// checkForwards 检查转发规则是否仍在，被防火墙重载清除时重新写入。
func (m *Module) checkForwards(ctx context.Context) {
	m.mu.Lock()
	var keys []string
	for key, rt := range m.runs {
		if rt.fwd.Forward && rt.link != nil {
			keys = append(keys, key)
		}
	}
	m.mu.Unlock()
	for _, key := range keys {
		if checkForward(ctx, key) {
			continue
		}
		m.mu.Lock()
		if rt := m.runs[key]; rt != nil && rt.link != nil && rt.fwd.Forward {
			if in := m.findInstance(key); in != nil {
				m.instLog(in).Warnf("转发规则已被外部清除，重新写入")
				m.applyForwardLocked(in, rt)
			}
		}
		m.mu.Unlock()
	}
}

// resolveJob 是一个需要解析的对端地址。
type resolveJob struct {
	key, iface, endpoint string
	pub                  wgtypes.Key
}

// resolvePeers 解析域名形式的对端地址：从未解析过、或超过 staleHandshake 没有握手时重新解析，结果变化时更新网卡配置。
// DNS 查询在锁外进行。
func (m *Module) resolvePeers(ctx context.Context) {
	m.mu.Lock()
	if !m.started || len(m.runs) == 0 {
		m.mu.Unlock()
		return
	}
	c, err := m.clientLocked()
	if err != nil {
		m.mu.Unlock()
		return
	}
	var jobs []resolveJob
	for key, rt := range m.runs {
		in := m.findInstance(key)
		if in == nil || rt.link == nil {
			continue
		}
		for _, p := range in.Peers {
			if !p.Enable || p.Endpoint == "" || isIPEndpoint(p.Endpoint) {
				continue
			}
			pub, err := parseKey(p.PublicKey, "")
			if err != nil {
				continue
			}
			jobs = append(jobs, resolveJob{key: key, iface: rt.link.Name(), endpoint: p.Endpoint, pub: pub})
		}
	}
	m.mu.Unlock()
	for _, j := range jobs {
		if dev, err := c.Device(j.iface); err == nil {
			fresh := false
			for _, p := range dev.Peers {
				if p.PublicKey == j.pub && p.Endpoint != nil && time.Since(p.LastHandshakeTime) < staleHandshake {
					fresh = true
				}
			}
			if fresh {
				continue
			}
		}
		addr, err := resolveEndpoint(ctx, j.endpoint)
		m.mu.Lock()
		rt := m.runs[j.key]
		in := m.findInstance(j.key)
		if rt == nil || in == nil || rt.link == nil || rt.link.Name() != j.iface {
			m.mu.Unlock()
			continue
		}
		if err != nil {
			m.instLog(in).Warnf("解析对端地址 %s 失败: %v", j.endpoint, err)
			m.mu.Unlock()
			continue
		}
		prev := rt.resolved[j.pub.String()]
		rt.resolved[j.pub.String()] = addr
		ua, _ := net.ResolveUDPAddr("udp", addr)
		if err := c.ConfigureDevice(j.iface, wgtypes.Config{Peers: []wgtypes.PeerConfig{{PublicKey: j.pub, UpdateOnly: true, Endpoint: ua}}}); err != nil {
			m.instLog(in).Warnf("更新对端地址失败: %v", err)
		} else if prev != addr {
			m.instLog(in).Infof("对端地址 %s 解析为 %s", j.endpoint, addr)
		}
		m.mu.Unlock()
	}
}

// resolveEndpoint 把 域名:端口 解析为 IP:端口，同时有 IPv4 与 IPv6 时优先 IPv4。
func resolveEndpoint(ctx context.Context, endpoint string) (string, error) {
	host, port, err := net.SplitHostPort(endpoint)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return "", err
	}
	if len(ips) == 0 {
		return "", errors.New("没有解析结果")
	}
	pick := ips[0]
	for _, ip := range ips {
		if ip.Unmap().Is4() {
			pick = ip
			break
		}
	}
	return net.JoinHostPort(pick.Unmap().String(), port), nil
}

// PeerStatus 是对端的运行状态。
type PeerStatus struct {
	Name      string `json:"name"`
	PublicKey string `json:"publicKey"`
	// Endpoint 为对端当前的实际地址（收到对端的包后会更新为对端的源地址）
	Endpoint string `json:"endpoint,omitempty"`
	// LastHandshake 为最近一次握手时间，从未握手时省略
	LastHandshake time.Time `json:"lastHandshake,omitzero"`
	Rx            int64     `json:"rx"`
	Tx            int64     `json:"tx"`
	// Online 表示 3 分钟内有过握手
	Online bool `json:"online"`
}

// StatusView 是实例的运行状态。
type StatusView struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Enable bool   `json:"enable"`
	// Status 为 stopped（未启用）、error（创建或配置失败）或 running
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
	// Notes 为不影响运行的提示
	Notes []string `json:"notes"`
	// Iface 为实际网卡名，Kind 为 kernel 或 userspace
	Iface      string       `json:"iface,omitempty"`
	Kind       string       `json:"kind,omitempty"`
	ListenPort int          `json:"listenPort,omitempty"`
	PublicKey  string       `json:"publicKey"`
	Online     int          `json:"online"`
	Peers      []PeerStatus `json:"peers"`
}

// statusLocked 返回实例状态。调用方持有 mu。
func (m *Module) statusLocked(in *Instance) StatusView {
	v := StatusView{Key: in.Key, Name: in.Name, Enable: in.Enable, Status: "stopped", Notes: []string{}, Peers: []PeerStatus{}}
	if k, err := parseKey(in.PrivateKey, ""); err == nil {
		v.PublicKey = k.PublicKey().String()
	}
	rt := m.runs[in.Key]
	if rt == nil {
		return v
	}
	v.Notes = append(v.Notes, rt.notes...)
	v.Notes = append(v.Notes, rt.fwdNotes...)
	if rt.err != "" {
		v.Status, v.Error = "error", rt.err
	}
	if rt.link == nil {
		return v
	}
	v.Iface, v.Kind = rt.link.Name(), rt.link.Kind()
	if v.Status != "error" {
		v.Status = "running"
	}
	names := map[string]string{}
	for _, p := range in.Peers {
		names[p.PublicKey] = p.Name
	}
	c, err := m.clientLocked()
	if err != nil {
		return v
	}
	dev, err := c.Device(rt.link.Name())
	if err != nil {
		v.Status, v.Error = "error", fmt.Sprintf("读取网卡状态失败: %v", err)
		return v
	}
	v.ListenPort = dev.ListenPort
	for _, p := range dev.Peers {
		ps := PeerStatus{Name: names[p.PublicKey.String()], PublicKey: p.PublicKey.String(), Rx: p.ReceiveBytes, Tx: p.TransmitBytes}
		if p.Endpoint != nil {
			ps.Endpoint = p.Endpoint.String()
		}
		if !p.LastHandshakeTime.IsZero() && p.LastHandshakeTime.Unix() > 0 {
			ps.LastHandshake = p.LastHandshakeTime
			ps.Online = time.Since(p.LastHandshakeTime) < onlineWindow
		}
		if ps.Online {
			v.Online++
		}
		v.Peers = append(v.Peers, ps)
	}
	sort.SliceStable(v.Peers, func(i, j int) bool { return v.Peers[i].Name < v.Peers[j].Name })
	return v
}

// InstanceView 是界面展示的实例，私钥与预共享密钥已脱敏。
type InstanceView struct {
	Instance
	// PublicKey 为本机公钥，由私钥推出
	PublicKey string `json:"publicKey"`
	// Status、Error、Iface、Kind 同 StatusView
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
	Iface  string `json:"iface,omitempty"`
	Kind   string `json:"kind,omitempty"`
	// Firewall 为自动放行防火墙的结果说明，FirewallFailed 表示放行失败
	Firewall       string `json:"firewall,omitempty"`
	FirewallFailed bool   `json:"firewallFailed,omitempty"`
}

func (m *Module) instanceView(in *Instance) InstanceView {
	v := InstanceView{Instance: *in, Status: "stopped"}
	if k, err := parseKey(in.PrivateKey, ""); err == nil {
		v.PublicKey = k.PublicKey().String()
	}
	v.PrivateKey = crud.Mask(in.PrivateKey)
	v.Peers = make([]Peer, len(in.Peers))
	for i, p := range in.Peers {
		p.PrivateKey = crud.Mask(p.PrivateKey)
		p.PresharedKey = crud.Mask(p.PresharedKey)
		v.Peers[i] = p
	}
	if rt := m.runs[in.Key]; rt != nil {
		v.Error = rt.err
		if rt.link != nil {
			v.Iface, v.Kind, v.Status = rt.link.Name(), rt.link.Kind(), "running"
		}
		if rt.err != "" {
			v.Status = "error"
		}
		if in.AutoFirewall && rt.link != nil {
			v.Firewall = m.fw.Status(in.Key)
			v.FirewallFailed = m.fw.Failed(in.Key)
		}
	}
	return v
}

// keepPeerSecrets 把对端中仍为占位符的私钥与预共享密钥恢复为原值（按公钥匹配）。
func keepPeerSecrets(old, updated []Peer) {
	pub := func(p *Peer) string { return p.PublicKey }
	crud.KeepSecrets(old, updated, pub, func(p *Peer) *string { return &p.PrivateKey })
	crud.KeepSecrets(old, updated, pub, func(p *Peer) *string { return &p.PresharedKey })
}

// KeyPair 是生成的密钥对。
type KeyPair struct {
	PrivateKey string `json:"privateKey"`
	PublicKey  string `json:"publicKey"`
}

// Routes 实现 module.Module。
func (m *Module) Routes(r module.Router) {
	instances := &crud.Collection[Instance]{
		Mu:       &m.mu,
		Items:    &m.cfg.Instances,
		Save:     m.saveLocked,
		Key:      func(in *Instance) *string { return &in.Key },
		Enabled:  func(in *Instance) *bool { return &in.Enable },
		Group:    func(in *Instance) *string { return &in.Group },
		Validate: func(in *Instance) error { return in.Validate() },
		Check: func(in *Instance) error {
			return checkConflicts(m.cfg.Instances, in, false)
		},
		CheckEnable: func(in *Instance) error {
			return checkConflicts(m.cfg.Instances, in, false)
		},
		Merge: func(old, updated *Instance) {
			crud.KeepSecret(old.PrivateKey, &updated.PrivateKey)
			keepPeerSecrets(old.Peers, updated.Peers)
		},
		Copy: func(src, dst *Instance) {
			// 副本是另一台设备的身份：本机私钥重新生成（Validate 中），对端沿用模板的密钥
			if dst.PrivateKey == crud.SecretMask {
				dst.PrivateKey = ""
			}
			keepPeerSecrets(src.Peers, dst.Peers)
		},
		View: func(in *Instance) any { return m.instanceView(in) },
		Secrets: func(in *Instance) map[string]string {
			return map[string]string{"privateKey": in.PrivateKey}
		},
		Changed: m.changedLocked,
		Removed: m.removeLocked,
	}
	instances.Register(r, "/instances")

	r.HandleFunc("GET /status", func(w http.ResponseWriter, req *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		out := make([]StatusView, 0, len(m.cfg.Instances))
		for i := range m.cfg.Instances {
			out = append(out, m.statusLocked(&m.cfg.Instances[i]))
		}
		httpx.OK(w, out)
	})
	module.DocOf(r, "GET /status", module.Doc{Summary: "查看全部实例的运行状态", Resp: []StatusView{}})
	r.HandleFunc("GET /instances/{key}/status", func(w http.ResponseWriter, req *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		in := m.findInstance(req.PathValue("key"))
		if in == nil {
			httpx.Error(w, http.StatusNotFound, "实例不存在")
			return
		}
		httpx.OK(w, m.statusLocked(in))
	})
	module.DocOf(r, "GET /instances/{key}/status", module.Doc{Summary: "查看实例的运行状态", Resp: &StatusView{}})
	r.HandleFunc("POST /instances/{key}/restart", func(w http.ResponseWriter, req *http.Request) {
		key := req.PathValue("key")
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.findInstance(key) == nil {
			httpx.Error(w, http.StatusNotFound, "实例不存在")
			return
		}
		m.teardownLocked(key)
		m.applyLocked(key)
		httpx.OK(w, map[string]bool{"ok": true})
	})
	module.DocOf(r, "POST /instances/{key}/restart", module.Doc{Summary: "重建实例的网卡"})
	r.HandleFunc("GET /instances/{key}/peers/{peer}/config", func(w http.ResponseWriter, req *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		in := m.findInstance(req.PathValue("key"))
		if in == nil {
			httpx.Error(w, http.StatusNotFound, "实例不存在")
			return
		}
		name := req.PathValue("peer")
		for i := range in.Peers {
			if in.Peers[i].Name == name {
				text, err := peerConfigFile(in, &in.Peers[i])
				if err != nil {
					httpx.Error(w, http.StatusBadRequest, "%v", err)
					return
				}
				httpx.OK(w, PeerConfigView{Name: name, Config: text})
				return
			}
		}
		httpx.Error(w, http.StatusNotFound, "对端不存在")
	})
	module.DocOf(r, "GET /instances/{key}/peers/{peer}/config", module.Doc{Summary: "导出对端的配置文件", Resp: &PeerConfigView{}})
	r.HandleFunc("POST /keypair", func(w http.ResponseWriter, req *http.Request) {
		k, err := wgtypes.GeneratePrivateKey()
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "%v", err)
			return
		}
		httpx.OK(w, KeyPair{PrivateKey: k.String(), PublicKey: k.PublicKey().String()})
	})
	module.DocOf(r, "POST /keypair", module.Doc{Summary: "生成密钥对", Resp: &KeyPair{}})
	r.HandleFunc("POST /psk", func(w http.ResponseWriter, req *http.Request) {
		k, err := wgtypes.GenerateKey()
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "%v", err)
			return
		}
		httpx.OK(w, map[string]string{"presharedKey": k.String()})
	})
	module.DocOf(r, "POST /psk", module.Doc{Summary: "生成预共享密钥"})
	r.HandleFunc("POST /reset", func(w http.ResponseWriter, req *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		old := m.cfg
		m.cfg = fileConfig{}
		if err := m.saveLocked(); err != nil {
			m.cfg = old
			httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
			return
		}
		for key := range m.runs {
			m.teardownLocked(key)
		}
		m.moduleLog().Infof("已恢复默认配置")
		httpx.OK(w, map[string]bool{"ok": true})
	})
}

// PeerConfigView 是导出的对端配置。
type PeerConfigView struct {
	Name   string `json:"name"`
	Config string `json:"config"`
}

// peerConfigFile 生成对端使用的 wg-quick 格式配置：对端的私钥必须由 Gately 生成（否则导出时没有私钥），
// 地址取对端 AllowedIPs 中的主机地址（/32、/128），[Peer] 为本机。
func peerConfigFile(in *Instance, p *Peer) (string, error) {
	if p.PrivateKey == "" {
		return "", errors.New("该对端的密钥不是由 Gately 生成的，没有私钥，无法导出配置；请在对端设备上自行填写本机的公钥与地址")
	}
	priv, err := parseKey(in.PrivateKey, "私钥")
	if err != nil {
		return "", err
	}
	allowed, _ := parsePrefixes(p.AllowedIPs, "", false, maxPrefixes)
	var addrs []string
	for _, a := range allowed {
		if a.IsSingleIP() {
			addrs = append(addrs, a.String())
		}
	}
	if len(addrs) == 0 {
		return "", errors.New("对端的 AllowedIPs 中没有主机地址（如 10.8.0.2/32），无法确定对端的网卡地址")
	}
	var b strings.Builder
	b.WriteString("[Interface]\n")
	fmt.Fprintf(&b, "PrivateKey = %s\n", p.PrivateKey)
	fmt.Fprintf(&b, "Address = %s\n", strings.Join(addrs, ", "))
	if p.ClientDNS != "" {
		fmt.Fprintf(&b, "DNS = %s\n", p.ClientDNS)
	}
	if in.MTU != 0 && in.MTU != defaultMTU {
		fmt.Fprintf(&b, "MTU = %d\n", in.MTU)
	}
	b.WriteString("\n[Peer]\n")
	fmt.Fprintf(&b, "PublicKey = %s\n", priv.PublicKey().String())
	if p.PresharedKey != "" {
		fmt.Fprintf(&b, "PresharedKey = %s\n", p.PresharedKey)
	}
	client := p.ClientAllowedIPs
	if client == "" {
		client = joinPrefixes(in.localPrefixes())
	}
	fmt.Fprintf(&b, "AllowedIPs = %s\n", client)
	if in.PublicEndpoint != "" {
		fmt.Fprintf(&b, "Endpoint = %s\n", in.PublicEndpoint)
	}
	fmt.Fprintf(&b, "PersistentKeepalive = %d\n", defaultClientKeepalive)
	return b.String(), nil
}

// Summary 实现 module.Summarizer。
func (m *Module) Summary() []module.SummaryItem {
	m.mu.Lock()
	defer m.mu.Unlock()
	enabled, running, failed, online, peers := 0, 0, 0, 0, 0
	for i := range m.cfg.Instances {
		in := &m.cfg.Instances[i]
		if !in.Enable {
			continue
		}
		enabled++
		st := m.statusLocked(in)
		switch st.Status {
		case "running":
			running++
		case "error":
			failed++
		}
		online += st.Online
		peers += len(st.Peers)
	}
	if enabled == 0 {
		return []module.SummaryItem{{Label: "状态", Value: "未启用", Level: "info"}}
	}
	level := "ok"
	switch {
	case failed > 0:
		level = "error"
	case running < enabled:
		level = "warn"
	}
	return []module.SummaryItem{
		{Label: "状态", Value: fmt.Sprintf("%d / %d 运行中", running, enabled), Level: level},
		{Label: "对端在线", Value: strconv.Itoa(online) + "/" + strconv.Itoa(peers)},
	}
}

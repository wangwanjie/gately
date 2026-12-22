// Package wol 实现网络唤醒模块：向局域网发送魔术包唤醒设备，并可通过 TCP 端口探测设备是否在线；
// 远程关机有三种方式：经 Web 终端的 SSH 连接执行命令、由设备上运行的客户端执行（客户端主动连接，
// 还支持重启与睡眠）、向设备或其他服务发送 HTTP 请求；并可接入巴法云，用小爱同学、小度等语音助手开关设备。
package wol

import (
	"context"
	"errors"
	"fmt"
	"github.com/wangwanjie/gately/internal/demo"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/icmpprobe"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

// ID 是模块标识。
const ID = "wol"

// Device 是一台可唤醒的设备。
type Device struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group string   `json:"group"`
	MACs  []string `json:"macs"`
	// BroadcastIPs 为空时向 255.255.255.255 及各网卡广播地址发送
	BroadcastIPs []string `json:"broadcastIps"`
	Port         int      `json:"port"`
	Repeat       int      `json:"repeat"`
	// CheckAddr 用于探测设备是否在线，留空不探测；CheckMode 为 tcp 时填 host:port（例如 192.168.1.10:3389），
	// 为 icmp 时只填主机（IP 或域名）
	CheckAddr string `json:"checkAddr"`
	// CheckMode 为在线探测方式：tcp 连接指定端口，icmp 发送 ping；旧配置没有该字段时视为 tcp，与原行为一致
	CheckMode string `json:"checkMode"`
	// ShutdownMode 为远程关机方式：ssh 经 Web 终端的 SSH 连接执行命令，agent 由设备上运行的客户端执行，
	// http 发送 HTTP 请求；留空表示不支持关机。旧配置没有该字段、只填了 ShutdownConn 时视为 ssh
	ShutdownMode string `json:"shutdownMode"`
	// ShutdownConn 为 ssh 方式使用的 Web 终端 SSH 连接 key
	ShutdownConn string `json:"shutdownConn"`
	// ShutdownCommand 为 ssh 方式的关机命令，例如 Linux 的 shutdown -h now、Windows 的 shutdown /s /t 0
	ShutdownCommand string `json:"shutdownCommand"`
	// AgentToken 为 agent 方式的客户端凭据，由服务端生成，接口输出时脱敏；换成其他方式时清空，旧客户端随即失效
	AgentToken string `json:"agentToken"`
	// ShutdownHTTP 为 http 方式发送的请求
	ShutdownHTTP HTTPAction `json:"shutdownHttp"`
	// BemfaTopic 为巴法云主题，留空不接入。收到 on 时唤醒，收到 off 时关机（需配置关机）
	BemfaTopic string `json:"bemfaTopic"`
	Remark     string `json:"remark"`
	// Enable 为了复用通用接口保留，网络唤醒设备始终可用
	Enable bool `json:"enable"`
}

type fileConfig struct {
	Devices []Device `json:"devices"`
	// Bemfa 为巴法云接入设置
	Bemfa BemfaSettings `json:"bemfa"`
}

// MagicPacket 生成魔术包：6 字节 0xFF 后跟 16 次 MAC。
func MagicPacket(mac string) ([]byte, error) {
	hw, err := net.ParseMAC(strings.TrimSpace(mac))
	if err != nil || len(hw) != 6 {
		return nil, fmt.Errorf("无效的 MAC 地址 %q", mac)
	}
	pkt := make([]byte, 0, 102)
	for i := 0; i < 6; i++ {
		pkt = append(pkt, 0xFF)
	}
	for i := 0; i < 16; i++ {
		pkt = append(pkt, hw...)
	}
	return pkt, nil
}

// 在线探测方式
const (
	CheckTCP  = "tcp"
	CheckICMP = "icmp"
)

// fillDefaults 为留空（零值）的参数补默认值，不做校验、不会失败。保存时由 Validate 开头调用；
// 从配置文件加载时也调用，手工编辑或外部生成的配置缺这些字段时不会以零值运行
// （重复次数 0 时一个唤醒包都不发却显示成功，端口 0 时发送失败）。
func (d *Device) fillDefaults() {
	d.normalizeMode()
	// 旧配置没有 CheckMode 字段，一律视为 TCP 端口探测，保持原有行为不变
	if d.CheckMode == "" {
		d.CheckMode = CheckTCP
	}
	if d.Port == 0 {
		d.Port = 9
	}
	if d.Repeat <= 0 {
		d.Repeat = 3
	}
	if d.Repeat > 20 {
		d.Repeat = 20
	}
	// 与 HTTPAction.Validate 一致：未指定请求方法时有请求体用 POST，否则 GET
	if d.ShutdownMode == ModeHTTP && strings.TrimSpace(d.ShutdownHTTP.Method) == "" {
		d.ShutdownHTTP.Method = "GET"
		if d.ShutdownHTTP.Body != "" {
			d.ShutdownHTTP.Method = "POST"
		}
	}
}

// Validate 校验设备配置。
func (d *Device) Validate() error {
	d.fillDefaults()
	if err := crud.NormalizeGroup(&d.Group); err != nil {
		return err
	}
	d.Name = strings.TrimSpace(d.Name)
	if d.Name == "" {
		return errors.New("设备名称不能为空")
	}
	var macs []string
	for _, m := range d.MACs {
		if m = strings.TrimSpace(m); m == "" {
			continue
		}
		hw, err := net.ParseMAC(m)
		if err != nil || len(hw) != 6 {
			return fmt.Errorf("无效的 MAC 地址 %q", m)
		}
		macs = append(macs, hw.String())
	}
	if len(macs) == 0 {
		return errors.New("至少填写一个 MAC 地址")
	}
	d.MACs = macs
	var bcs []string
	for _, b := range d.BroadcastIPs {
		if b = strings.TrimSpace(b); b == "" {
			continue
		}
		if ip := net.ParseIP(b); ip == nil || ip.To4() == nil {
			return fmt.Errorf("广播地址 %q 不是 IPv4", b)
		}
		bcs = append(bcs, b)
	}
	d.BroadcastIPs = bcs
	if d.Port < 1 || d.Port > 65535 {
		return errors.New("端口无效")
	}
	d.CheckAddr = strings.TrimSpace(d.CheckAddr)
	switch d.CheckMode {
	case CheckTCP:
		if d.CheckAddr != "" {
			if _, _, err := net.SplitHostPort(d.CheckAddr); err != nil {
				return errors.New("在线探测地址格式应为 主机:端口")
			}
		}
	case CheckICMP:
		// ICMP 探测只需要主机（IP 或域名），不带端口；真正能否解析留到探测时判断，
		// 填错时降级为「离线」而不是在这里阻止保存
		if strings.ContainsAny(d.CheckAddr, " \t\r\n\x00") {
			return errors.New("在线探测地址无效")
		}
		// 方括号包住的 IPv6 地址去掉括号；从 TCP 切换过来时遗留的 主机:端口 会一直探测失败，直接提示
		if strings.HasPrefix(d.CheckAddr, "[") && strings.HasSuffix(d.CheckAddr, "]") {
			d.CheckAddr = d.CheckAddr[1 : len(d.CheckAddr)-1]
		}
		if _, _, err := net.SplitHostPort(d.CheckAddr); err == nil {
			return errors.New("ICMP 在线探测只填主机（IP 或域名），不带端口")
		}
	default:
		return fmt.Errorf("不支持的在线探测方式 %q", d.CheckMode)
	}
	if err := d.validateShutdown(); err != nil {
		return err
	}
	d.BemfaTopic = strings.TrimSpace(d.BemfaTopic)
	if d.BemfaTopic != "" && !validTopic(d.BemfaTopic) {
		return errors.New("巴法云主题只能包含字母、数字、下划线与连字符，且不超过 64 个字符")
	}
	d.Enable = true
	return nil
}

// 远程关机方式
const (
	ModeSSH   = "ssh"
	ModeAgent = "agent"
	ModeHTTP  = "http"
)

// normalizeMode 补全旧配置的关机方式：没有 ShutdownMode、只填了 ShutdownConn 的设备视为 ssh。
func (d *Device) normalizeMode() {
	d.ShutdownMode = strings.TrimSpace(d.ShutdownMode)
	if d.ShutdownMode == "" && strings.TrimSpace(d.ShutdownConn) != "" {
		d.ShutdownMode = ModeSSH
	}
}

// validateShutdown 校验远程关机设置，并清空与所选方式无关的字段：换成其他方式后旧的凭据、命令不再保留。
func (d *Device) validateShutdown() error {
	d.normalizeMode()
	d.ShutdownConn = strings.TrimSpace(d.ShutdownConn)
	d.ShutdownCommand = strings.TrimSpace(d.ShutdownCommand)
	if d.ShutdownMode != ModeSSH {
		d.ShutdownConn, d.ShutdownCommand = "", ""
	}
	if d.ShutdownMode != ModeAgent {
		d.AgentToken = ""
	}
	if d.ShutdownMode != ModeHTTP {
		d.ShutdownHTTP = HTTPAction{}
	}
	switch d.ShutdownMode {
	case "":
		return nil
	case ModeSSH:
		if d.ShutdownConn == "" {
			return errors.New("请选择关机使用的 SSH 连接")
		}
		if d.ShutdownCommand == "" {
			return errors.New("请填写关机命令")
		}
		if len(d.ShutdownCommand) > 1024 || strings.ContainsAny(d.ShutdownCommand, "\r\n\x00") {
			return errors.New("关机命令只能是一行，且不超过 1024 个字符")
		}
	case ModeAgent:
		// 新增、复制设备或刚换成客户端方式时生成凭据；修改时脱敏占位符已由 Merge 还原为原值
		if d.AgentToken == "" || d.AgentToken == crud.SecretMask {
			d.AgentToken = newAgentToken()
		} else if !validAgentToken(d.AgentToken) {
			return errors.New("客户端凭据格式无效，请重新生成")
		}
	case ModeHTTP:
		return d.ShutdownHTTP.Validate()
	default:
		return fmt.Errorf("不支持的关机方式 %q", d.ShutdownMode)
	}
	return nil
}

// interfaceBroadcasts 返回各启用网卡的 IPv4 广播地址。
func interfaceBroadcasts() []string {
	var out []string
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagBroadcast == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok || ipn.IP.To4() == nil {
				continue
			}
			ip := ipn.IP.To4()
			mask := net.IP(ipn.Mask).To4()
			if mask == nil {
				continue
			}
			bc := make(net.IP, 4)
			for i := range bc {
				bc[i] = ip[i] | ^mask[i]
			}
			out = append(out, bc.String())
		}
	}
	return out
}

// sendFunc 允许测试截获发送的数据包。
var sendFunc = func(addr string, pkt []byte) error {
	// 演示模式下不发出任何网络数据包
	if err := demo.Check(); err != nil {
		return err
	}
	c, err := net.Dial("udp4", addr)
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = c.Write(pkt)
	return err
}

// Wake 发送魔术包，返回实际发送的目标数量。
func Wake(d Device) (int, error) {
	targets := d.BroadcastIPs
	if len(targets) == 0 {
		targets = append([]string{"255.255.255.255"}, interfaceBroadcasts()...)
	}
	sent := 0
	var lastErr error
	for _, mac := range d.MACs {
		pkt, err := MagicPacket(mac)
		if err != nil {
			return sent, err
		}
		for i := 0; i < d.Repeat; i++ {
			for _, t := range targets {
				if err := sendFunc(net.JoinHostPort(t, strconv.Itoa(d.Port)), pkt); err != nil {
					lastErr = err
					continue
				}
				sent++
			}
		}
	}
	if sent == 0 && lastErr != nil {
		return 0, lastErr
	}
	return sent, nil
}

// SSHTarget 是可用于远程关机的 Web 终端 SSH 连接。
type SSHTarget struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Host string `json:"host"`
	// Trusted 表示已记录主机密钥，可以无人值守地执行命令
	Trusted bool `json:"trusted"`
}

// Deps 是模块依赖的其他模块能力，经注入提供；Web 终端模块未编译时均为 nil，关机不可用。
type Deps struct {
	// SSHExec 经 SSH 连接执行一条命令并返回输出
	SSHExec func(ctx context.Context, conn, command string) (string, error)
	// SSHTargets 列出可选的 SSH 连接
	SSHTargets func() []SSHTarget
}

// Module 是网络唤醒模块。
type Module struct {
	mu    sync.Mutex
	store *config.Store
	logs  *logbuf.Buffer
	cfg   fileConfig
	deps  Deps
	// busy 记录正在关机的设备，同一设备的关机请求不重复执行
	busy map[string]bool
	// agents 为设备上运行的客户端连接状态（agent 方式）
	agents *agentHub
	// bemfa 为巴法云连接，Start 后运行
	bemfa  *bemfaClient
	cancel context.CancelFunc
}

// New 创建模块。deps 可省略（测试或未编译 Web 终端时）。
func New(deps ...Deps) *Module {
	m := &Module{busy: map[string]bool{}, agents: newAgentHub()}
	if len(deps) > 0 {
		m.deps = deps[0]
	}
	m.bemfa = newBemfaClient(m)
	return m
}

// ID 实现 module.Module。
func (m *Module) ID() string { return ID }

// Title 实现 module.Module。
func (m *Module) Title() string { return "网络唤醒" }

// Init 实现 module.Module。
func (m *Module) Init(env module.Env) error {
	m.store, m.logs = env.Store, env.Logs
	if _, err := m.store.Load(ID, &m.cfg); err != nil {
		return err
	}
	// 加载后补全旧配置的关机方式与留空参数的默认值；只改内存，不回写文件
	for i := range m.cfg.Devices {
		m.cfg.Devices[i].fillDefaults()
	}
	return nil
}

// Start 实现 module.Module：启动巴法云连接（未开启时等待设置变化）。
func (m *Module) Start(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ctx, m.cancel = context.WithCancel(ctx)
	m.bemfa.start(ctx)
	return nil
}

// Stop 实现 module.Module。
func (m *Module) Stop() error {
	m.mu.Lock()
	cancel := m.cancel
	m.cancel = nil
	m.mu.Unlock()
	if cancel != nil {
		cancel()
		m.bemfa.wait()
	}
	return nil
}

func (m *Module) saveLocked() error { return m.store.Save(ID, m.cfg) }

// Routes 实现 module.Module。
func (m *Module) Routes(r module.Router) {
	devices := &crud.Collection[Device]{
		Mu:       &m.mu,
		Items:    &m.cfg.Devices,
		Save:     m.saveLocked,
		Key:      func(d *Device) *string { return &d.Key },
		Enabled:  func(d *Device) *bool { return &d.Enable },
		Group:    func(d *Device) *string { return &d.Group },
		Validate: func(d *Device) error { return d.Validate() },
		// 巴法云主题不能被两台设备同时使用（复制设备时界面会清空主题）
		Check: m.checkLocked,
		// 列表与详情中客户端凭据脱敏，修改时原样提交的占位符还原为原值；复制的设备重新生成凭据，不与模板共用
		View:    func(d *Device) any { v := *d; v.AgentToken = crud.Mask(v.AgentToken); return v },
		Merge:   func(old, d *Device) { crud.KeepSecret(old.AgentToken, &d.AgentToken) },
		Copy:    func(_, dst *Device) { dst.AgentToken = "" },
		Secrets: func(d *Device) map[string]string { return map[string]string{"agentToken": d.AgentToken} },
		Changed: func(key string) { m.bemfa.kick(); m.syncAgentLocked(key) },
		Removed: func(key string) { m.bemfa.kick(); m.agents.drop(key) },
	}
	devices.Register(r, "/devices")
	r.HandleFunc("POST /devices/{key}/wake", m.handleWake)
	r.HandleFunc("POST /devices/{key}/shutdown", m.handleShutdown)
	module.DocOf(r, "POST /devices/{key}/shutdown", module.Doc{Summary: "远程关机（客户端方式还可重启、睡眠）", Req: &powerRequest{}, Resp: shutdownResult{}})
	m.agentRoutes(r)
	r.HandleFunc("GET /status", m.handleStatus)
	r.HandleFunc("GET /ssh-targets", m.handleSSHTargets)
	module.DocOf(r, "GET /ssh-targets", module.Doc{Summary: "列出可用于远程关机的 SSH 连接", Resp: []SSHTarget{}})
	m.bemfaRoutes(r)
}

// checkLocked 检查设备之间不能冲突的设置：巴法云主题不能被两台设备同时使用。
func (m *Module) checkLocked(d *Device) error {
	if d.BemfaTopic == "" {
		return nil
	}
	for _, o := range m.cfg.Devices {
		if o.Key != d.Key && strings.EqualFold(o.BemfaTopic, d.BemfaTopic) {
			return fmt.Errorf("巴法云主题 %s 已被设备「%s」使用", d.BemfaTopic, o.Name)
		}
	}
	return nil
}

func (m *Module) find(key string) (Device, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, d := range m.cfg.Devices {
		if d.Key == key {
			return d, true
		}
	}
	return Device{}, false
}

func (m *Module) handleWake(w http.ResponseWriter, r *http.Request) {
	d, ok := m.find(r.PathValue("key"))
	if !ok {
		httpx.Error(w, http.StatusNotFound, "设备不存在")
		return
	}
	n, err := m.wake(d)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "发送失败: %v", err)
		return
	}
	httpx.OK(w, map[string]int{"sent": n})
}

// wake 发送唤醒包并记录日志，管理界面、接口与巴法云共用。
func (m *Module) wake(d Device) (int, error) {
	n, err := Wake(d)
	log := m.logs.Logger(d.Name).With(logbuf.Fields{logbuf.FieldObj: d.Key})
	if err != nil {
		log.Errorf("发送唤醒包失败: %v", err)
		return 0, err
	}
	log.Infof("已发送 %d 个唤醒包（%s）", n, strings.Join(d.MACs, ", "))
	// 无论从哪里唤醒都把开关状态写回巴法云，避免云端停留在“关”：重连补发旧状态时也不会与实际相反
	m.bemfa.publishState(d.BemfaTopic, "on")
	return n, nil
}

// handleStatus 并发探测所有设备的在线状态。
func (m *Module) handleStatus(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	devices := append([]Device{}, m.cfg.Devices...)
	m.mu.Unlock()
	out := map[string]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, d := range devices {
		// 客户端方式以客户端连接为准：已连接即在线；未连接时有探测地址再探测，没有则为离线
		if d.ShutdownMode == ModeAgent && m.agents.online(d.Key) {
			mu.Lock()
			out[d.Key] = "online"
			mu.Unlock()
			continue
		}
		if d.CheckAddr == "" {
			if d.ShutdownMode == ModeAgent {
				mu.Lock()
				out[d.Key] = "offline"
				mu.Unlock()
			}
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			status := "offline"
			// 演示模式下不探测任何地址，状态由演示数据层给出
			if demo.Enabled() {
				mu.Lock()
				out[d.Key] = status
				mu.Unlock()
				return
			}
			if probeOnline(r.Context(), d) {
				status = "online"
			}
			mu.Lock()
			out[d.Key] = status
			mu.Unlock()
		}()
	}
	wg.Wait()
	httpx.OK(w, out)
}

// probeOnline 按设备配置的探测方式判断是否在线：TCP 端口探测失败、ICMP 无应答（包括没有
// NET_RAW 权限创建不了 ICMP 套接字、域名解析失败等情况）都视为离线，不中断其他设备的探测。
func probeOnline(ctx context.Context, d Device) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if d.CheckMode == CheckICMP {
		// IP 地址直接使用（保留 IPv6 区域，如 fe80::1%eth0），域名再解析
		addr, err := netip.ParseAddr(d.CheckAddr)
		if err != nil {
			ipAddr, err := net.DefaultResolver.LookupIPAddr(ctx, d.CheckAddr)
			if err != nil || len(ipAddr) == 0 {
				return false
			}
			a, ok := netip.AddrFromSlice(ipAddr[0].IP)
			if !ok {
				return false
			}
			addr = a.Unmap().WithZone(ipAddr[0].Zone)
		}
		ok, _ := icmpprobe.Reachable(ctx, addr, 1500*time.Millisecond)
		return ok
	}
	c, err := net.DialTimeout("tcp", d.CheckAddr, 1500*time.Millisecond)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

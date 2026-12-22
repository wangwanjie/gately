// Package protoroute 实现协议分流模块：多个服务共用一个 TCP 端口，按客户端最先发送的数据识别协议
// （TLS 再看 SNI 与 ALPN，HTTP 再看 Host），把整条连接透传给对应的后端。
//
// 文件划分：sniff.go 识别协议，tls.go 解析 TLS ClientHello，router.go 按识别结果选择目标，
// runner.go 管理监听与连接，migrate.go 从旧版端口转发迁移 SNI 分流规则。
// 监听、连接数限制、目标故障转移与 PROXY 协议等四层中转的公共部分在 internal/l4proxy，与端口转发模块共用。
package protoroute

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/wangwanjie/gately/internal/applyhold"
	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/fwopen"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/iplist"
	"github.com/wangwanjie/gately/internal/knockgate"
	"github.com/wangwanjie/gately/internal/l4proxy"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/proxyx"
)

// ID 是模块标识。
const ID = "protoroute"

// Module 是协议分流模块。
type Module struct {
	mu      sync.Mutex
	store   *config.Store
	logs    *logbuf.Buffer
	cfg     fileConfig
	ctx     context.Context
	runners map[string]*runner
	// errors 记录规则级启动错误（规则 key -> 错误信息）
	errors map[string]string
	// migrated 是本次启动从端口转发迁移来的规则数，Init 时写入日志
	migrated int
	// fw 管理各规则的自动放行防火墙，key 为规则 key
	fw *fwopen.Group
}

// New 创建模块实例。
func New() *Module {
	return &Module{runners: map[string]*runner{}, errors: map[string]string{}, fw: fwopen.NewGroup("pr")}
}

// ID 实现 module.Module。
func (m *Module) ID() string { return ID }

// Title 实现 module.Module。
func (m *Module) Title() string { return "协议分流" }

// Migrate 实现 module.Migrator：把旧版端口转发中的 SNI 分流规则搬到本模块。
func (m *Module) Migrate(store *config.Store) (string, error) {
	n, err := migrateFromPortForward(store)
	if err != nil {
		return "", err
	}
	m.migrated = n
	if n == 0 {
		return "", nil
	}
	return portForwardID, nil
}

// Init 实现 module.Module。
func (m *Module) Init(env module.Env) error {
	m.store = env.Store
	m.logs = env.Logs
	// 自动放行防火墙按配置目录区分实例，并清理上次运行遗留的放行规则
	fwopen.Setup(m.store.Dir())
	m.cfg = fileConfig{Settings: defaultSettings()}
	if _, err := m.store.Load(ID, &m.cfg); err != nil {
		return err
	}
	m.cfg.Settings.normalize()
	// 模块启动前先登记一次，Web 服务的 IP 列表页也能看到引用
	m.publishIPSetUsersLocked()
	if m.migrated > 0 {
		m.logs.Add(logbuf.LevelInfo, "", fmt.Sprintf("已从端口转发迁移 %d 条 SNI 分流规则", m.migrated))
	}
	return nil
}

// Start 实现 module.Module。
func (m *Module) Start(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ctx = ctx
	if !m.cfg.Settings.Enable {
		m.logs.Add(logbuf.LevelInfo, "", "协议分流模块已禁用")
		return nil
	}
	for _, rule := range m.cfg.Rules {
		if rule.Enable {
			m.startRuleLocked(rule)
		}
	}
	return nil
}

// Stop 实现 module.Module。
func (m *Module) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for key := range m.runners {
		m.stopRuleLocked(key)
	}
	// 同步撤销自动放行，进程退出前关闭端口
	m.fw.ClearAll()
	return nil
}

func (m *Module) startRuleLocked(rule Rule) {
	if m.ctx == nil {
		return
	}
	r := newRunner(rule, m.cfg.Settings, m.logs.Logger(ruleLabel(rule)).With(logbuf.Fields{logbuf.FieldObj: rule.Key}))
	if err := r.start(m.ctx); err != nil {
		m.errors[rule.Key] = err.Error()
		m.fw.Want(rule.Key, nil, nil)
		return
	}
	m.setRuleErrorLocked(rule, r)
	m.runners[rule.Key] = r
	m.syncFirewallLocked(rule, r)
}

// setRuleErrorLocked 按运行结果设置规则的错误状态：部分端口监听失败，或目标地址写法连不上。
// 旧版本保存的「主机:端口」目标照常启动（其余目标仍可用），但记录告警并在规则状态上显示错误，避免只显示运行中却连不上。
func (m *Module) setRuleErrorLocked(rule Rule, r *runner) {
	var msgs []string
	if len(r.listenErrors) > 0 {
		msgs = append(msgs, fmt.Sprintf("%d 个监听失败", len(r.listenErrors)))
	}
	problems := rule.targetProblems()
	for _, p := range problems {
		r.current().log.Warnf("%s", p)
	}
	msgs = append(msgs, problems...)
	if len(msgs) == 0 {
		delete(m.errors, rule.Key)
		return
	}
	m.errors[rule.Key] = strings.Join(msgs, "；")
}

// syncFirewallLocked 按规则当前的开关登记自动放行，只放行 r 中监听成功的端口。
func (m *Module) syncFirewallLocked(rule Rule, r *runner) {
	if !rule.AutoFirewall {
		m.fw.Want(rule.Key, nil, nil)
		return
	}
	m.fw.Want(rule.Key, r.firewallPorts(), r.current().log)
}

func (m *Module) stopRuleLocked(key string) {
	if r, ok := m.runners[key]; ok {
		r.stop()
		delete(m.runners, key)
		r.current().log.Infof("已停止")
	}
	delete(m.errors, key)
	m.fw.Want(key, nil, nil)
}

// restartLocked 按当前配置重启一条规则（规则不存在或已禁用时只停止）。
// 监听参数不变时只热替换路由表与默认目标，不断开已有连接：管理界面本身可能正经由这条规则访问，
// 重启会把正在等待响应的保存请求一起断开。
func (m *Module) restartLocked(key string) {
	// 批量修改期间暂缓生效：配置已保存，运行中的规则保持不变，结束批量修改时再按最新配置重启
	if applyhold.Defer(ID, key, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.restartLocked(key)
	}) {
		return
	}
	if r, ok := m.runners[key]; ok && m.cfg.Settings.Enable {
		for _, rule := range m.cfg.Rules {
			if rule.Key == key && rule.Enable && r.canUpdate(rule, m.cfg.Settings) {
				r.update(rule, m.cfg.Settings, m.logs.Logger(ruleLabel(rule)).With(logbuf.Fields{logbuf.FieldObj: rule.Key}))
				m.setRuleErrorLocked(rule, r)
				// 自动放行开关不影响监听，在热更新时同步
				m.syncFirewallLocked(rule, r)
				return
			}
		}
	}
	m.stopRuleLocked(key)
	if !m.cfg.Settings.Enable {
		return
	}
	for _, rule := range m.cfg.Rules {
		if rule.Key == key && rule.Enable {
			m.startRuleLocked(rule)
		}
	}
}

func (m *Module) saveLocked() error {
	return m.store.Save(ID, m.cfg)
}

// publishIPSetUsersLocked 向 IP 列表注册表登记各规则对订阅列表的引用，Web 服务据此展示引用方并阻止删除仍被引用的列表。
// 调用方持有 mu（或处于 Init）。
func (m *Module) publishIPSetUsersLocked() {
	iplist.PublishUsers(ID, m.cfg.Rules, func(r *Rule) (*iplist.Access, string) {
		return &r.Access, ID + " / " + ruleLabel(*r)
	})
	// 敲门规则的引用还包括各路由要求的敲门，覆盖 PublishUsers 只按规则登记的结果
	knocks := map[string][]string{}
	for _, r := range m.cfg.Rules {
		label := ID + " / " + ruleLabel(r)
		if r.Knock != "" {
			knocks[r.Knock] = append(knocks[r.Knock], label)
		}
		for i, rt := range r.Routes {
			if rt.Knock == "" {
				continue
			}
			name := rt.Name
			if name == "" {
				name = fmt.Sprintf("#%d", i+1)
			}
			knocks[rt.Knock] = append(knocks[rt.Knock], label+" / "+name)
		}
	}
	knockgate.Default.SetUsers(ID, knocks)
	knockgate.Default.SetSPAPorts(ID, spaListenPorts(m.cfg.Rules))
}

// spaListenPorts 返回启用且带敲门路由的规则监听的 TCP 端口：端口敲门模块不会在防火墙中拦截它们，
// 否则经这些端口发来的敲门报文在建立连接前就被丢弃。
func spaListenPorts(rules []Rule) []int {
	var out []int
	for _, r := range rules {
		if !r.Enable || !r.hasSPARoute() {
			continue
		}
		ports, err := l4proxy.ParsePorts(r.ListenPorts)
		if err != nil {
			continue
		}
		out = append(out, ports...)
	}
	return out
}

func ruleLabel(r Rule) string {
	if r.Name != "" {
		return r.Name
	}
	return r.ListenPorts
}

// RuleView 是带运行状态的规则，用于 API 输出。
type RuleView struct {
	Rule
	Running bool          `json:"running"`
	Error   string        `json:"error,omitempty"`
	Details []string      `json:"details,omitempty"`
	Stats   StatsSnapshot `json:"stats"`
	// Firewall 为自动放行防火墙的结果说明，未开启或规则未运行时为空
	Firewall string `json:"firewall,omitempty"`
	// FirewallFailed 表示自动放行有端口放行失败（例如没有权限），界面据此提示
	FirewallFailed bool `json:"firewallFailed,omitempty"`
}

func (m *Module) viewLocked(rule Rule) RuleView {
	// 代理地址中的密码在输出时掩码，提交仍为掩码时由 Merge 沿用已保存的密码
	rule.UpstreamProxy = proxyx.Mask(rule.UpstreamProxy)
	v := RuleView{Rule: rule, Error: m.errors[rule.Key], Stats: StatsSnapshot{RouteConns: make([]int64, len(rule.Routes))}}
	if r, ok := m.runners[rule.Key]; ok {
		v.Running = true
		v.Stats = r.snapshot()
		v.Details = r.listenErrors
		if rule.AutoFirewall {
			v.Firewall = m.fw.Status(rule.Key)
			v.FirewallFailed = m.fw.Failed(rule.Key)
			if v.Firewall == "" && fwopen.IsLoopback(rule.ListenAddress) {
				v.Firewall = fwopen.LoopbackNote
			}
		}
	}
	return v
}

// Routes 实现 module.Module。
func (m *Module) Routes(r module.Router) {
	rules := &crud.Collection[Rule]{
		Mu:       &m.mu,
		Items:    &m.cfg.Rules,
		Save:     m.saveLocked,
		Key:      func(r *Rule) *string { return &r.Key },
		Enabled:  func(r *Rule) *bool { return &r.Enable },
		Group:    func(r *Rule) *string { return &r.Group },
		Validate: func(r *Rule) error { return r.Validate() },
		Merge:    func(old, updated *Rule) { keepProxyPass(old, updated) },
		Copy:     func(src, dst *Rule) { keepProxyPass(src, dst) },
		Check:    func(r *Rule) error { return r.checkKnocks() },
		// 启用时检查敲门路由的监听端口是否被端口敲门的防火墙拦截
		CheckEnable: func(r *Rule) error { return r.checkSPAPorts() },
		View:        func(r *Rule) any { return m.viewLocked(*r) },
		Changed: func(key string) {
			m.publishIPSetUsersLocked()
			m.restartLocked(key)
		},
		Removed: func(key string) {
			m.publishIPSetUsersLocked()
			// 规则已不在配置中，按配置重启即停止；经 restartLocked 以便批量修改期间同样暂缓
			m.restartLocked(key)
		},
	}
	rules.Register(r, "/rules")
	r.HandleFunc("GET /settings", m.handleGetSettings)
	r.HandleFunc("PUT /settings", m.handlePutSettings)
}

func (m *Module) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	httpx.OK(w, m.cfg.Settings)
}

func (m *Module) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var s Settings
	if err := httpx.ReadJSON(r, &s); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	s.normalize()
	if err := s.validate(); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	old := m.cfg.Settings
	m.cfg.Settings = s
	if err := m.saveLocked(); err != nil {
		m.cfg.Settings = old
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	// 全局参数影响所有规则：逐条应用，连接上限变化的规则才重启
	for _, rule := range m.cfg.Rules {
		m.restartLocked(rule.Key)
	}
	httpx.OK(w, s)
}

// keepProxyPass 把提交中仍为掩码密码的代理地址恢复为 old 中同一账号的密码；找不到原密码时保持掩码，
// 随后的校验返回「密码已隐藏」让用户重新填写（Merge 与 Copy 钩子不能返回错误）。
func keepProxyPass(old, updated *Rule) {
	if u, err := proxyx.Keep(old.UpstreamProxy, updated.UpstreamProxy); err == nil {
		updated.UpstreamProxy = u
	}
}

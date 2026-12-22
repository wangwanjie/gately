// Package cloudflared 托管 cloudflared 隧道：
// 使用 Cloudflare Zero Trust 的隧道令牌运行已配置的隧道，或创建无需账号的临时公网隧道。
package cloudflared

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/binstall"
	"github.com/wangwanjie/gately/internal/cmdargs"
	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/outbound"
	"github.com/wangwanjie/gately/internal/proc"
)

// ID 是模块标识。
const ID = "cloudflared"

// 隧道模式。
const (
	// ModeToken 使用在 Cloudflare 控制台创建的隧道令牌，公网主机名与回源服务在控制台配置
	ModeToken = "token"
	// ModeQuick 创建 trycloudflare.com 临时隧道，把本地服务暴露到随机公网地址
	ModeQuick = "quick"
)

// Settings 是模块级配置。
type Settings struct {
	// BinPath 为空时依次在配置目录 bin 与 PATH 下查找 cloudflared
	BinPath string `json:"binPath"`
}

// Tunnel 是一条隧道。
type Tunnel struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group  string `json:"group"`
	Enable bool   `json:"enable"`
	Mode   string `json:"mode"`
	// Token 为 ModeToken 的隧道令牌
	Token string `json:"token"`
	// APIToken 为 ModeToken 可选的 Cloudflare API 令牌（需要 Cloudflare Tunnel 编辑权限，同步 DNS 还需要 DNS 编辑权限），
	// 填写后可在 Gately 中编辑隧道的路由规则
	APIToken string `json:"apiToken,omitempty"`
	// Service 为 ModeQuick 要暴露的本地服务地址，例如 http://localhost:8080
	Service string `json:"service"`
	// Protocol 为边缘连接协议：auto、quic、http2
	Protocol string `json:"protocol"`
	// EdgeIPVersion 为 auto、4、6
	EdgeIPVersion string `json:"edgeIpVersion"`
	// ExtraArgs 为附加的 cloudflared tunnel 参数（如 --retries 10 --grace-period 60s），插在 run / --url 之前，
	// 支持引号；令牌、配置文件、协议等由 Gately 管理的参数不能写在这里
	ExtraArgs string `json:"extraArgs"`
	Remark    string `json:"remark"`
}

// denyArgs 是附加参数中不能使用的选项：表单管理的协议与边缘 IP 版本、Gately 传递的令牌与本地服务地址，
// 会改用其他配置来源的 --config / 凭据文件，以及让状态解析失效的日志级别。均写成两个 - 开头（比较前由 goFlagNames 统一），-p 写作 --p。
var denyArgs = []string{
	"--token", "--token-file", "--url", "--config", "--credentials-file", "--cred-file", "--credentials-contents",
	"--hello-world", "--protocol", "--p", "--edge-ip-version", "--loglevel", "--autoupdate-freq",
}

type fileConfig struct {
	Settings Settings `json:"settings"`
	// Install 为在线安装设置
	Install binstall.Config `json:"install"`
	Tunnels []Tunnel        `json:"tunnels"`
}

// Validate 校验并规范化隧道配置。
func (t *Tunnel) Validate() error {
	if err := crud.NormalizeGroup(&t.Group); err != nil {
		return err
	}
	t.Name = strings.TrimSpace(t.Name)
	t.Token = strings.TrimSpace(t.Token)
	t.APIToken = strings.TrimSpace(t.APIToken)
	t.Service = strings.TrimSpace(t.Service)
	if t.Name == "" {
		return errors.New("隧道名称不能为空")
	}
	switch t.Mode {
	case ModeToken:
		if t.Token == "" {
			return errors.New("请填写隧道令牌")
		}
		t.Service = ""
	case ModeQuick:
		u, err := url.Parse(t.Service)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "tcp" && u.Scheme != "ssh" && u.Scheme != "rdp") {
			return errors.New("本地服务地址格式应为 http://localhost:8080")
		}
		t.Token, t.APIToken = "", ""
	default:
		return fmt.Errorf("不支持的模式 %q", t.Mode)
	}
	switch t.Protocol {
	case "", "auto", "quic", "http2":
	default:
		return fmt.Errorf("不支持的协议 %q", t.Protocol)
	}
	switch t.EdgeIPVersion {
	case "", "auto", "4", "6":
	default:
		return fmt.Errorf("不支持的边缘 IP 版本 %q", t.EdgeIPVersion)
	}
	t.ExtraArgs = strings.TrimSpace(t.ExtraArgs)
	args, err := cmdargs.Split(t.ExtraArgs)
	if err != nil {
		return err
	}
	if name := cmdargs.Denied(goFlagNames(args), denyArgs, nil); name != "" {
		return fmt.Errorf("额外参数不能使用 %s，它由 Gately 管理", name)
	}
	return nil
}

// goFlagNames 把选项统一写成两个 - 开头，供 cmdargs.Denied 比较：cloudflared 用 urfave/cli（Go flag 包）解析选项，
// -token 与 --token 等价，短选项 -p 也能写成 --p；只按原样比较会让 -token、-config 等写法绕过检查。
// 单独的 - 与 --（选项结束标记）原样保留。
func goFlagNames(args []string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		if len(a) > 1 && a[0] == '-' && a != "--" {
			a = "--" + strings.TrimLeft(a, "-")
		}
		out[i] = a
	}
	return out
}

// Args 生成 cloudflared 命令行参数与环境变量。令牌通过环境变量传递，避免出现在进程列表中。
func (t *Tunnel) Args() (args, env []string) {
	args = []string{"tunnel", "--no-autoupdate"}
	if t.Protocol != "" && t.Protocol != "auto" {
		args = append(args, "--protocol", t.Protocol)
	}
	if t.EdgeIPVersion != "" && t.EdgeIPVersion != "auto" {
		args = append(args, "--edge-ip-version", t.EdgeIPVersion)
	}
	// 附加参数属于 tunnel 命令的选项，放在 run / --url 之前；保存时已校验，拆分不会出错
	extra, _ := cmdargs.Split(t.ExtraArgs)
	args = append(args, extra...)
	if t.Mode == ModeQuick {
		return append(args, "--url", t.Service), nil
	}
	return append(args, "run"), []string{"TUNNEL_TOKEN=" + t.Token}
}

// runtime 是隧道的运行时信息。
type runtime struct {
	sup *proc.Supervisor
	err string

	mu sync.Mutex
	// url 为临时隧道分配的公网地址
	url string
	// conns 为当前已注册的边缘连接数，等于 registered 的元素个数
	conns int
	// registered 记录当前已注册的连接序号（connIndex）。同一序号断线重连只占一个位置，
	// 避免把“注册事件次数”当成“当前连接数”而随重连不断增长
	registered map[string]struct{}
	// ready 为监控接口 /ready 返回的就绪连接数，readyOK 表示最近一次查询成功。
	// 监控接口是 cloudflared 的公开接口，比解析日志文案稳定，可用时优先使用，查询失败时回退到日志计数
	ready   int
	readyOK bool
	// cancel 停止监控接口的轮询
	cancel context.CancelFunc
}

// stopPoll 停止监控接口轮询。
func (rt *runtime) stopPoll() {
	rt.mu.Lock()
	c := rt.cancel
	rt.cancel = nil
	rt.mu.Unlock()
	if c != nil {
		c()
	}
}

// connections 返回当前边缘连接数：监控接口可用时取其结果，否则取日志计数。
func (rt *runtime) connections() int {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if rt.readyOK {
		return rt.ready
	}
	return rt.conns
}

// fetchReady 查询 cloudflared 监控接口的 /ready，返回就绪连接数。
// 无连接时接口返回 503，但响应体格式相同，因此不检查状态码。
func fetchReady(ctx context.Context, cli *http.Client, addr string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/ready", nil)
	if err != nil {
		return 0, err
	}
	resp, err := cli.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var body struct {
		ReadyConnections *int `json:"readyConnections"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&body); err != nil {
		return 0, err
	}
	if body.ReadyConnections == nil {
		return 0, errors.New("响应缺少 readyConnections")
	}
	return *body.ReadyConnections, nil
}

// poll 周期性查询 /ready 直到 ctx 结束。
func (rt *runtime) poll(ctx context.Context, addr string) {
	cli := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{Proxy: nil}}
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	for {
		n, err := fetchReady(ctx, cli, addr)
		rt.mu.Lock()
		if ctx.Err() == nil {
			rt.ready, rt.readyOK = n, err == nil
		}
		rt.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// freeMetricsAddr 取一个本机空闲端口作为 cloudflared 监控接口地址。
func freeMetricsAddr() (string, bool) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", false
	}
	defer l.Close()
	return l.Addr().String(), true
}

var (
	quickURLRe = regexp.MustCompile(`https://[a-z0-9-]+\.trycloudflare\.com`)
	connRe     = regexp.MustCompile(`Registered tunnel connection`)
	// 连接断开时 cloudflared 输出 “Connection terminated” 与 “Retrying connection”，二者都带 connIndex
	connDownRe  = regexp.MustCompile(`Connection terminated|Retrying connection`)
	connIndexRe = regexp.MustCompile(`connIndex=(\d+)`)
)

func (rt *runtime) onLine(line string) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if u := quickURLRe.FindString(line); u != "" {
		rt.url = u
	}
	m := connIndexRe.FindStringSubmatch(line)
	if m == nil {
		return
	}
	if connRe.MatchString(line) {
		if rt.registered == nil {
			rt.registered = map[string]struct{}{}
		}
		rt.registered[m[1]] = struct{}{}
	} else if connDownRe.MatchString(line) {
		delete(rt.registered, m[1])
	} else {
		return
	}
	rt.conns = len(rt.registered)
}

func (rt *runtime) reset() {
	rt.mu.Lock()
	rt.url, rt.conns, rt.registered, rt.ready, rt.readyOK = "", 0, nil, 0, false
	rt.mu.Unlock()
}

// Module 是 cloudflared 模块。
type Module struct {
	mu sync.Mutex
	// ingressMu 串行化路由规则的保存（读取远程配置、核对版本、写入），不与 mu 嵌套
	ingressMu sync.Mutex
	store     *config.Store
	logs      *logbuf.Buffer
	cfg       fileConfig
	runs      map[string]*runtime
	started   bool
	// version 缓存已探测的二进制版本
	version     string
	versionPath string
	// httpClient 返回下载程序使用的 HTTP 客户端，由框架按“更新代理”设置注入
	httpClient func() *http.Client
	install    *binstall.Installer
}

// New 创建模块。
func New() *Module {
	return &Module{runs: map[string]*runtime{}, httpClient: func() *http.Client { return outbound.DefaultClient() }}
}

// SetHTTPClient 实现 module.HTTPClientAware。
func (m *Module) SetHTTPClient(fn func() *http.Client) {
	if fn != nil {
		m.httpClient = fn
	}
}

// ID 实现 module.Module。
func (m *Module) ID() string { return ID }

// Title 实现 module.Module。
func (m *Module) Title() string { return "Cloudflare 隧道" }

// Init 实现 module.Module。
func (m *Module) Init(env module.Env) error {
	m.store, m.logs = env.Store, env.Logs
	m.install = m.newInstaller()
	_, err := m.store.Load(ID, &m.cfg)
	return err
}

// Start 实现 module.Module。
func (m *Module) Start(context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.started = true
	for i := range m.cfg.Tunnels {
		m.applyLocked(m.cfg.Tunnels[i].Key)
	}
	return nil
}

// Stop 实现 module.Module。
func (m *Module) Stop() error {
	m.mu.Lock()
	m.started = false
	runs := m.runs
	m.runs = map[string]*runtime{}
	m.mu.Unlock()
	for _, rt := range runs {
		rt.stopPoll()
		rt.sup.Stop()
	}
	return nil
}

func (m *Module) saveLocked() error { return m.store.Save(ID, m.cfg) }

func (m *Module) find(key string) *Tunnel {
	for i := range m.cfg.Tunnels {
		if m.cfg.Tunnels[i].Key == key {
			return &m.cfg.Tunnels[i]
		}
	}
	return nil
}

// applyLocked 按配置启停指定隧道；调用方持有 mu。
func (m *Module) applyLocked(key string) {
	t := m.find(key)
	if t == nil {
		m.dropLocked(key)
		return
	}
	rt := m.runs[key]
	if rt == nil {
		rt = &runtime{sup: proc.New(m.logs.Logger(t.Name).With(logbuf.Fields{logbuf.FieldObj: t.Key}))}
		m.runs[key] = rt
	}
	rt.stopPoll()
	rt.sup.Stop()
	rt.err = ""
	rt.reset()
	if !m.started || !t.Enable {
		return
	}
	bin, err := proc.Resolve(m.cfg.Settings.BinPath, m.store.Dir(), "cloudflared")
	if err != nil {
		rt.err = err.Error()
		m.logs.Logger(t.Name).With(logbuf.Fields{logbuf.FieldObj: t.Key}).Errorf("%v", err)
		return
	}
	// 名称可能被修改，重建托管器以使用新的日志来源
	rt.sup = proc.New(m.logs.Logger(t.Name).With(logbuf.Fields{logbuf.FieldObj: t.Key}))
	args, env := t.Args()
	// 开启本机监控接口以读取就绪连接数；用户在附加参数里自行指定 --metrics 时不覆盖，回退到日志计数
	if !hasMetricsArg(t.ExtraArgs) {
		if addr, ok := freeMetricsAddr(); ok {
			args = append([]string{args[0], "--metrics", addr}, args[1:]...)
			ctx, cancel := context.WithCancel(context.Background())
			rt.mu.Lock()
			rt.cancel = cancel
			rt.mu.Unlock()
			go rt.poll(ctx, addr)
		}
	}
	rt.sup.Start(proc.Spec{Path: bin, Args: args, Env: env, OnLine: rt.onLine, OnStart: rt.reset, Module: ID, Name: t.Name})
}

// hasMetricsArg 判断附加参数是否已指定 --metrics。
func hasMetricsArg(extra string) bool {
	args, _ := cmdargs.Split(extra)
	for _, a := range goFlagNames(args) {
		if a == "--metrics" || strings.HasPrefix(a, "--metrics=") {
			return true
		}
	}
	return false
}

func (m *Module) dropLocked(key string) {
	if rt := m.runs[key]; rt != nil {
		rt.stopPoll()
		rt.sup.Stop()
		delete(m.runs, key)
	}
}

// TunnelView 是界面展示的隧道。
type TunnelView struct {
	Tunnel
	State proc.State `json:"state"`
	Error string     `json:"error"`
	// URL 为临时隧道的公网地址
	URL string `json:"url,omitempty"`
	// Connections 为已注册的边缘连接数
	Connections int `json:"connections"`
	// TunnelID 为从令牌解析出的隧道 ID
	TunnelID string `json:"tunnelId,omitempty"`
}

func (m *Module) viewLocked(t *Tunnel) TunnelView {
	v := TunnelView{Tunnel: *t}
	v.Token = crud.Mask(v.Token)
	v.APIToken = crud.Mask(v.APIToken)
	if info, err := parseToken(t.Token); err == nil {
		v.TunnelID = info.TunnelID
	}
	if rt := m.runs[t.Key]; rt != nil {
		v.State = rt.sup.State()
		v.Error = rt.err
		if v.Error == "" {
			v.Error = v.State.Error
		}
		rt.mu.Lock()
		v.URL = rt.url
		rt.mu.Unlock()
		v.Connections = rt.connections()
	}
	return v
}

// Routes 实现 module.Module。
func (m *Module) Routes(r module.Router) {
	tunnels := &crud.Collection[Tunnel]{
		Mu:       &m.mu,
		Items:    &m.cfg.Tunnels,
		Save:     m.saveLocked,
		Key:      func(t *Tunnel) *string { return &t.Key },
		Enabled:  func(t *Tunnel) *bool { return &t.Enable },
		Group:    func(t *Tunnel) *string { return &t.Group },
		Validate: func(t *Tunnel) error { return t.Validate() },
		Merge: func(old, updated *Tunnel) {
			crud.KeepSecret(old.Token, &updated.Token)
			crud.KeepSecret(old.APIToken, &updated.APIToken)
		},
		Copy: func(src, dst *Tunnel) {
			crud.KeepSecret(src.Token, &dst.Token)
			crud.KeepSecret(src.APIToken, &dst.APIToken)
		},
		View: func(t *Tunnel) any { return m.viewLocked(t) },
		// 查看被脱敏的隧道令牌明文
		Secrets: func(t *Tunnel) map[string]string { return map[string]string{"token": t.Token, "apiToken": t.APIToken} },
		Changed: m.applyLocked,
		Removed: m.dropLocked,
	}
	tunnels.Register(r, "/tunnels")
	r.HandleFunc("POST /tunnels/{key}/restart", func(w http.ResponseWriter, req *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		key := req.PathValue("key")
		if m.find(key) == nil {
			httpx.Error(w, http.StatusNotFound, "隧道不存在")
			return
		}
		m.applyLocked(key)
		httpx.OK(w, map[string]bool{"ok": true})
	})
	m.ingressRoutes(r)
	r.HandleFunc("GET /settings", func(w http.ResponseWriter, req *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		out := map[string]any{"settings": m.cfg.Settings, "binary": "", "version": "", "error": ""}
		bin, err := proc.Resolve(m.cfg.Settings.BinPath, m.store.Dir(), "cloudflared")
		if err != nil {
			out["error"] = err.Error()
		} else {
			if m.versionPath != bin {
				m.versionPath, m.version = bin, proc.Version(bin, "--version")
			}
			out["binary"], out["version"] = bin, m.version
		}
		httpx.OK(w, out)
	})
	r.HandleFunc("PUT /settings", func(w http.ResponseWriter, req *http.Request) {
		var s Settings
		if err := httpx.ReadJSON(req, &s); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
		s.BinPath = strings.TrimSpace(s.BinPath)
		m.mu.Lock()
		defer m.mu.Unlock()
		old := m.cfg.Settings
		m.cfg.Settings = s
		if err := m.saveLocked(); err != nil {
			m.cfg.Settings = old
			httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
			return
		}
		// 二进制路径变化后重启全部已启用的隧道
		m.restartAllLocked()
		httpx.OK(w, map[string]bool{"ok": true})
	})
	m.install.Register(r)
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
		// 停止并移除全部隧道；旧配置留在配置历史中，安装的程序不受影响
		for key := range m.runs {
			m.dropLocked(key)
		}
		m.versionPath = ""
		m.logs.Logger("").Infof("已恢复默认配置")
		httpx.OK(w, map[string]bool{"ok": true})
	})
}

// restartAllLocked 重启全部已启用的隧道；调用方持有 mu。
func (m *Module) restartAllLocked() {
	for i := range m.cfg.Tunnels {
		if m.cfg.Tunnels[i].Enable {
			m.applyLocked(m.cfg.Tunnels[i].Key)
		}
	}
}

// Summary 实现 module.Summarizer。
func (m *Module) Summary() []module.SummaryItem {
	m.mu.Lock()
	defer m.mu.Unlock()
	enabled, running, failed := 0, 0, 0
	for i := range m.cfg.Tunnels {
		t := &m.cfg.Tunnels[i]
		if !t.Enable {
			continue
		}
		enabled++
		if rt := m.runs[t.Key]; rt != nil {
			if rt.sup.State().Running {
				running++
			} else if rt.err != "" || rt.sup.State().Error != "" {
				failed++
			}
		}
	}
	level := "ok"
	if failed > 0 {
		level = "error"
	} else if running < enabled {
		level = "warn"
	}
	return []module.SummaryItem{{Label: "运行中", Value: fmt.Sprintf("%d / %d", running, enabled), Level: level}}
}

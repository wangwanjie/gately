package tailscale

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/proc"
)

// ServeRule 是一条 Tailscale Serve / Funnel 规则：把节点 HTTPS（或 HTTP）端口上的一个路径反向代理到本机或内网的服务。
// Funnel 为 false 时只对 tailnet 内的设备开放（Serve），为 true 时通过 Tailscale 的 Funnel 对公网开放。
type ServeRule struct {
	// ID 由服务端分配，用于把应用结果对应到规则
	ID     string `json:"id"`
	Enable bool   `json:"enable"`
	// Proto 为节点上对外的协议：https（默认，需要控制服务器签发证书）或 http（只在 tailnet 内可用，
	// Headscale 等不支持 HTTPS 证书的控制服务器只能用 http）
	Proto string `json:"proto"`
	// Funnel 为 true 时对公网开放，只支持 https；公网只能使用 443、8443、10000 三个端口
	Funnel bool `json:"funnel"`
	// Port 为节点上的监听端口，留空时 https 为 443、http 为 80
	Port int `json:"port"`
	// Path 为对外的访问路径，默认 /
	Path string `json:"path"`
	// Target 为后端地址，形如 http://127.0.0.1:8080；https+insecure:// 表示后端使用自签名证书
	Target string `json:"target"`
	Remark string `json:"remark"`
}

// maxServeRules 限制每个实例的规则数量
const maxServeRules = 32

// serveCmdTimeout 是单条 serve/funnel 命令的最长执行时间：官方控制服务器的 tailnet 未开启 HTTPS 或 Funnel 时
// 命令会打印开启链接并一直等待。测试中会调小
var serveCmdTimeout = 25 * time.Second

// serveResetTimeout 是停用或删除实例时撤销 Serve 配置的最长等待时间（期间持有模块锁）
var serveResetTimeout = 10 * time.Second

// funnelPorts 是 Tailscale 允许 Funnel 使用的端口。
var funnelPorts = map[int]bool{443: true, 8443: true, 10000: true}

// normalizeServeTarget 把后端地址规范化为带协议的 URL：只写端口时视为本机，缺少协议时按 http 处理。
func normalizeServeTarget(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("后端地址不能为空")
	}
	if strings.ContainsAny(s, " \t\r\n") {
		return "", errors.New("后端地址不能包含空白字符")
	}
	if n, err := strconv.Atoi(s); err == nil {
		if n < 1 || n > 65535 {
			return "", errors.New("后端端口需在 1-65535 之间")
		}
		return fmt.Sprintf("http://127.0.0.1:%d", n), nil
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return "", errors.New("后端地址格式应为 http://127.0.0.1:8080")
	}
	switch u.Scheme {
	case "http", "https", "https+insecure":
	default:
		return "", errors.New("后端地址的协议只支持 http、https 与 https+insecure")
	}
	if u.User != nil {
		return "", errors.New("后端地址不能包含用户名与密码")
	}
	if p := u.Port(); p != "" {
		if n, err := strconv.Atoi(p); err != nil || n < 1 || n > 65535 {
			return "", errors.New("后端端口需在 1-65535 之间")
		}
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("后端地址不能包含查询参数或锚点")
	}
	return u.String(), nil
}

// normalizeServePath 规范化对外路径：留空为 /，必须以 / 开头，不含空白、查询与锚点。
func normalizeServePath(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "/", nil
	}
	if p[0] != '/' {
		return "", errors.New("访问路径需以 / 开头")
	}
	if len(p) > 200 || strings.ContainsAny(p, " \t\r\n?#") {
		return "", errors.New("访问路径不能包含空白、? 或 #，且不超过 200 个字符")
	}
	// tailscale 只接受规范形式的路径（与 path.Clean 一致，末尾的 / 可保留），否则每次应用都会失败
	if c := path.Clean(p); c != p && (c == "/" || c+"/" != p) {
		return "", fmt.Errorf("访问路径不能包含 //、. 或 .. 路径段，可改为 %s", c)
	}
	return p, nil
}

// validateServes 校验并规范化规则列表：为空 ID 分配 key，检查端口、路径、后端地址，
// 并保证启用的规则之间 端口+路径 不重复、同一端口上 Funnel 开关一致（Tailscale 的 Funnel 以端口为单位）。
func validateServes(list []ServeRule) ([]ServeRule, error) {
	if len(list) > maxServeRules {
		return nil, fmt.Errorf("每个实例最多 %d 条规则", maxServeRules)
	}
	out := make([]ServeRule, 0, len(list))
	ids := map[string]bool{}
	type pathKey struct {
		port int
		path string
	}
	paths := map[pathKey]bool{}
	funnelOf := map[int]bool{}
	protoOf := map[int]string{}
	for i, r := range list {
		r.Remark = strings.TrimSpace(r.Remark)
		if utf8.RuneCountInString(r.Remark) > 200 {
			return nil, fmt.Errorf("第 %d 条规则的备注不能超过 200 个字符", i+1)
		}
		r.Proto = strings.ToLower(strings.TrimSpace(r.Proto))
		switch r.Proto {
		case "":
			r.Proto = "https"
		case "https", "http":
		default:
			return nil, fmt.Errorf("第 %d 条规则的协议只能是 https 或 http", i+1)
		}
		if r.Funnel && r.Proto != "https" {
			return nil, fmt.Errorf("第 %d 条规则开启 Funnel 时协议只能是 https", i+1)
		}
		if r.Port == 0 {
			r.Port = 443
			if r.Proto == "http" {
				r.Port = 80
			}
		}
		if r.Port < 1 || r.Port > 65535 {
			return nil, fmt.Errorf("第 %d 条规则的端口需在 1-65535 之间", i+1)
		}
		if r.Funnel && !funnelPorts[r.Port] {
			return nil, fmt.Errorf("第 %d 条规则开启 Funnel 时端口只能是 443、8443 或 10000", i+1)
		}
		var err error
		if r.Path, err = normalizeServePath(r.Path); err != nil {
			return nil, fmt.Errorf("第 %d 条规则：%w", i+1, err)
		}
		if r.Target, err = normalizeServeTarget(r.Target); err != nil {
			return nil, fmt.Errorf("第 %d 条规则：%w", i+1, err)
		}
		if r.ID == "" || ids[r.ID] || strings.ContainsAny(r.ID, " \t\r\n") || len(r.ID) > 64 {
			r.ID = crud.NewKey()
		}
		ids[r.ID] = true
		if r.Enable {
			k := pathKey{r.Port, r.Path}
			if paths[k] {
				return nil, fmt.Errorf("端口 %d 的路径 %s 已被另一条启用的规则使用", r.Port, r.Path)
			}
			paths[k] = true
			if p, ok := protoOf[r.Port]; ok && p != r.Proto {
				return nil, fmt.Errorf("端口 %d 上的规则需要使用同一种协议", r.Port)
			}
			protoOf[r.Port] = r.Proto
			if f, ok := funnelOf[r.Port]; ok && f != r.Funnel {
				return nil, fmt.Errorf("端口 %d 上的规则需要统一：要么全部开启 Funnel，要么全部关闭", r.Port)
			}
			funnelOf[r.Port] = r.Funnel
		}
		out = append(out, r)
	}
	return out, nil
}

// serveArgs 生成应用一条规则的命令行：funnel 与 serve 的参数一致，--bg 让配置写入 tailscaled 后立即返回。
// http 规则用 --http，只在 tailnet 内可用。
func (r *ServeRule) serveArgs(global []string) []string {
	sub := "serve"
	if r.Funnel {
		sub = "funnel"
	}
	flag := "--https"
	if r.Proto == "http" {
		flag = "--http"
	}
	args := append(append([]string{}, global...), sub, "--bg", fmt.Sprintf("%s=%d", flag, r.Port))
	if r.Path != "" && r.Path != "/" {
		args = append(args, "--set-path="+r.Path)
	}
	return append(args, r.Target)
}

// serveState 是实例最近一次应用规则的结果，由 serveMu 保护。
type serveState struct {
	// busy 为 true 表示正在应用
	busy bool
	// err 为整体失败的原因（例如 reset 失败、tailnet 未开启 Serve）
	err string
	// ruleErr 为各条规则应用失败的原因，key 为规则 ID
	ruleErr map[string]string
	// at 为最近一次应用结束的时间
	at time.Time
}

// queryServeConfig 读取 tailscaled 当前的 Serve 配置。命令成功但没有输出 JSON 时视为空配置。
func queryServeConfig(cli string, global []string) (*rawServeStatus, error) {
	out, err := proc.Output(statusTimeout, cli, append(append([]string{}, global...), "serve", "status", "--json"), nil)
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}
	return decodeServeStatus(out)
}

// decodeServeStatus 解析 serve status --json。命令行与 tailscaled 版本不一致时 JSON 前会有一行警告，从第一个 { 开始解析。
func decodeServeStatus(out []byte) (*rawServeStatus, error) {
	raw := &rawServeStatus{}
	i := bytes.IndexByte(out, '{')
	if i < 0 {
		return raw, nil
	}
	if err := json.NewDecoder(bytes.NewReader(out[i:])).Decode(raw); err != nil {
		return nil, fmt.Errorf("无法解析 Serve 配置: %w", err)
	}
	return raw, nil
}

// clearNodeServe 清空节点名称下的 Serve / Funnel 配置，返回失败原因。serve reset 会把节点上的 Tailscale Services
// 一并清掉，存在 Service 时改为逐个端口移除。run 执行一条 tailscale 命令并返回失败原因。
func clearNodeServe(cli string, global []string, run func(args ...string) string) string {
	raw, err := queryServeConfig(cli, global)
	if err != nil {
		return err.Error()
	}
	if len(raw.Services) == 0 {
		return run("serve", "reset")
	}
	for port, h := range raw.TCP {
		flag := "--https="
		if h.TCPForward != "" {
			flag = "--tcp="
		} else if h.HTTP {
			flag = "--http="
		}
		msg := run("serve", "--yes", flag+port, "off")
		// 节点改名后旧名称的配置无法用命令单独移除，也不再响应请求，忽略
		if msg != "" && !strings.Contains(msg, "handler does not exist") {
			return msg
		}
	}
	return ""
}

// advertisedServices 返回 tailscaled 当前宣告的 Service（svc:名称），读取失败时为空。
func advertisedServices(cli string, global []string) []string {
	out, err := proc.Output(statusTimeout, cli, append(append([]string{}, global...), "debug", "prefs"), nil)
	i := bytes.IndexByte(out, '{')
	if err != nil || i < 0 {
		return nil
	}
	var prefs struct {
		AdvertiseServices []string `json:"AdvertiseServices"`
	}
	if json.NewDecoder(bytes.NewReader(out[i:])).Decode(&prefs) != nil {
		return nil
	}
	return prefs.AdvertiseServices
}

// restoreAdvertised 重新宣告 before 中因 tailscale up 丢失的 Service，待撤销的除外。
func restoreAdvertised(ctx context.Context, log *logbuf.Logger, cli string, global, before, retired []string) {
	if len(before) == 0 {
		return
	}
	now := advertisedServices(cli, global)
	for _, svc := range before {
		name := strings.TrimPrefix(svc, "svc:")
		if slices.Contains(now, svc) || slices.Contains(retired, name) {
			continue
		}
		if msg, _ := runServeCmd(ctx, log, cli, append(append([]string{}, global...), "serve", "advertise", svc)); msg != "" {
			log.Warnf("恢复 Service %s 的宣告失败: %s", name, proc.MaskURLPaths(msg))
		}
	}
}

// runServe 把规则列表应用到 tailscaled：先清空节点名称下的配置（保留 Services），再逐条添加已启用的规则。规则列表为空且无需清理时什么也不做，
// 不改动用户在命令行里手工配置的 serve。gen 用于丢弃被后来的修改取代的应用。不使用模块锁。
func (rt *instRuntime) runServe(ctx context.Context, log *logbuf.Logger, cli string, global []string, gen int64, resetIfEmpty bool) {
	rt.serveRun.Lock()
	defer rt.serveRun.Unlock()
	if rt.serveGen.Load() != gen || ctx.Err() != nil {
		return
	}
	rt.serveMu.Lock()
	rules := append([]ServeRule(nil), rt.serveRules...)
	rt.serveMu.Unlock()
	if len(rules) == 0 && !resetIfEmpty {
		return
	}
	rt.setServe(serveState{busy: true})
	st := serveState{ruleErr: map[string]string{}}
	defer func() {
		st.at = time.Now()
		rt.setServe(st)
	}()

	if msg := clearNodeServe(cli, global, func(args ...string) string {
		msg, _ := runServeCmd(ctx, log, cli, append(append([]string{}, global...), args...))
		return msg
	}); msg != "" {
		st.err = "清空 Serve 配置失败: " + msg
		log.Errorf("%s", proc.MaskURLPaths(st.err))
		return
	}
	applied := 0
	for _, r := range rules {
		if !r.Enable {
			continue
		}
		if rt.serveGen.Load() != gen || ctx.Err() != nil {
			return
		}
		msg, timedOut := runServeCmd(ctx, log, cli, r.serveArgs(global))
		if msg != "" {
			msg = serveHint(msg)
			st.ruleErr[r.ID] = msg
			log.Errorf("应用规则 %s %d%s 失败: %s", r.Target, r.Port, r.Path, proc.MaskURLPaths(msg))
		} else {
			applied++
		}
		if timedOut {
			// 命令在等待授权（tailnet 未开启 HTTPS 或 Serve/Funnel），后面的规则同样会卡住
			st.err = "命令等待超时：请按提示在 Tailscale 管理后台开启 HTTPS 证书与 Serve / Funnel 后重试"
			return
		}
	}
	if applied > 0 {
		log.Infof("已应用 %d 条 Serve / Funnel 规则", applied)
	}
}

// serveHint 给常见的失败原因补一句说明：Headscale 等不支持 HTTPS 证书的控制服务器对 --https 返回 501。
func serveHint(msg string) string {
	if strings.Contains(msg, "enabling https feature") && strings.Contains(msg, "501") {
		return msg + "\n控制服务器不支持 HTTPS 证书（例如 Headscale），请把协议改为 HTTP"
	}
	return msg
}

// runServeCmd 执行一条 tailscale 命令，成功返回空串，失败返回输出里的错误信息；timedOut 表示命令超时。
func runServeCmd(ctx context.Context, log *logbuf.Logger, cli string, args []string) (msg string, timedOut bool) {
	cctx, cancel := context.WithTimeout(ctx, serveCmdTimeout)
	defer cancel()
	var lines []string
	err := proc.Run(cctx, proc.Spec{Path: cli, Args: args, LogLine: proc.MaskURLPaths, OnLine: func(l string) {
		if l = strings.TrimSpace(l); l != "" && len(lines) < 12 {
			lines = append(lines, l)
		}
	}}, log)
	if err == nil {
		return "", false
	}
	timedOut = errors.Is(cctx.Err(), context.DeadlineExceeded)
	msg = strings.Join(lines, "\n")
	if len(msg) > 600 {
		msg = msg[:600]
	}
	if msg == "" {
		msg = err.Error()
	}
	return msg, timedOut
}

func (rt *instRuntime) setServe(s serveState) {
	rt.serveMu.Lock()
	rt.serve = s
	rt.serveMu.Unlock()
}

// resetServeLocked 在实例停用或删除前撤销它应用过的 Serve / Funnel 配置：系统自带的 tailscaled 不随实例停止，
// 不撤销的话 Funnel 会继续对公网开放；托管的 tailscaled 的配置也会留在状态目录里。只在实例正在运行且有规则时执行，
// 没有规则的实例不动用户手工配置的 serve。先取消进行中的应用，避免它在 reset 之后又加回规则。调用方持有 mu。
func (m *Module) resetServeLocked(rt *instRuntime) {
	if rt == nil || rt.sig == "" || rt.conflict != "" {
		return
	}
	rt.serveMu.Lock()
	n := len(rt.serveRules)
	names := append(enabledServices(rt.services), rt.retired...)
	rt.serveMu.Unlock()
	if n == 0 && len(names) == 0 {
		return
	}
	in := rt.inst
	if in.ManageDaemon && !rt.daemon.State().Running {
		return
	}
	if rt.serveStop != nil {
		rt.serveStop()
	}
	dir := m.store.Dir()
	cli, err := proc.Resolve(m.cfg.Settings.TailscalePath, dir, "tailscale")
	if err != nil {
		return
	}
	log := m.logs.Logger(cliSource(in.Name)).With(logbuf.Fields{logbuf.FieldObj: in.Key})
	global := in.CLIArgs(dir)
	// 所有命令共用一个时限，避免 Service 较多时长时间占用模块锁
	deadline := time.Now().Add(serveResetTimeout)
	run := func(args ...string) string {
		left := time.Until(deadline)
		if left <= 0 {
			return "执行超时"
		}
		out, err := proc.Output(left, cli, append(append([]string{}, global...), args...), nil)
		if err == nil {
			return ""
		}
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return msg
		}
		return err.Error()
	}
	// 先撤销节点名称下的配置：其中可能有对公网开放的 Funnel，不能因 Service 撤销得慢、用完时限而保留
	if n > 0 {
		if msg := clearNodeServe(cli, global, run); msg != "" {
			log.Warnf("撤销 Serve / Funnel 配置失败: %s", proc.MaskURLPaths(msg))
		} else {
			log.Infof("已撤销 Serve / Funnel 配置")
		}
	}
	if len(names) == 0 {
		return
	}
	raw, err := queryServeConfig(cli, global)
	if err != nil {
		log.Warnf("撤销 Service 失败: %s", proc.MaskURLPaths(err.Error()))
		return
	}
	for _, name := range names {
		if msg := run(withdrawArgs(raw, name)...); msg != "" {
			log.Warnf("撤销 Service %s 失败: %s", name, proc.MaskURLPaths(msg))
		}
	}
}

// kickServeLocked 在规则变化后异步重新应用。实例未运行（停用、冲突、启动失败）时规则只保存，
// 启动完成后由 bringUp 应用。调用方持有 mu。
func (m *Module) kickServeLocked(key string, resetIfEmpty bool) {
	rt, in := m.runs[key], m.findInstance(key)
	if rt == nil || in == nil || rt.sig == "" || rt.conflict != "" || rt.serveCtx == nil {
		return
	}
	rt.serveMu.Lock()
	rt.serveRules = append([]ServeRule(nil), in.Serves...)
	rt.serveMu.Unlock()
	cli, err := proc.Resolve(m.cfg.Settings.TailscalePath, m.store.Dir(), "tailscale")
	if err != nil {
		return
	}
	global := in.CLIArgs(m.store.Dir())
	log := m.logs.Logger(cliSource(in.Name)).With(logbuf.Fields{logbuf.FieldObj: in.Key})
	gen := rt.serveGen.Add(1)
	go rt.runServe(rt.serveCtx, log, cli, global, gen, resetIfEmpty)
}

// rawServeConfig 是节点或一个 Service 的 Serve 配置：TCP 按端口记录协议（HTTPS / HTTP 为 true，或 TCPForward 转发），
// Web 按 主机:端口 记录各路径的反向代理。
type rawServeConfig struct {
	TCP map[string]struct {
		HTTPS         bool   `json:"HTTPS"`
		HTTP          bool   `json:"HTTP"`
		TCPForward    string `json:"TCPForward"`
		TerminateTLS  string `json:"TerminateTLS"`
		ProxyProtocol int    `json:"ProxyProtocol"`
	} `json:"TCP"`
	Web map[string]struct {
		Handlers map[string]struct {
			Proxy string `json:"Proxy"`
		} `json:"Handlers"`
	} `json:"Web"`
}

// rawServeStatus 对应 tailscale serve status --json：顶层为节点名称下的配置，Services 按 svc:名称 记录各个 Service，
// AllowFunnel 记录对公网开放的 主机:端口。
type rawServeStatus struct {
	rawServeConfig
	Services    map[string]*rawServeConfig `json:"Services"`
	AllowFunnel map[string]bool            `json:"AllowFunnel"`
}

// ServeApplied 是 tailscaled 当前实际生效的一条反向代理。
type ServeApplied struct {
	Host string `json:"host"`
	// Proto 为 https、http 或 tcp（TCP 转发，Target 为 主机:端口，Path 为空）
	Proto  string `json:"proto"`
	Port   int    `json:"port"`
	Path   string `json:"path"`
	Target string `json:"target"`
	Funnel bool   `json:"funnel"`
}

// parseServeStatus 解析 serve status --json，输出不是 JSON（例如“没有配置”）时返回空列表。
func parseServeStatus(out []byte) []ServeApplied {
	raw, err := decodeServeStatus(out)
	if err != nil {
		return []ServeApplied{}
	}
	list := []ServeApplied{}
	for hostport, web := range raw.Web {
		host, portText, err := net.SplitHostPort(hostport)
		if err != nil {
			host, portText = hostport, "443"
		}
		port, _ := strconv.Atoi(portText)
		proto := "https"
		if t, ok := raw.TCP[portText]; ok && t.HTTP && !t.HTTPS {
			proto = "http"
		}
		for path, h := range web.Handlers {
			list = append(list, ServeApplied{Host: host, Proto: proto, Port: port, Path: path, Target: h.Proxy, Funnel: raw.AllowFunnel[hostport]})
		}
	}
	// 命令行添加的 TCP 转发没有 Web 配置，也列出来，避免界面以为节点上没有其他配置
	for portText, t := range raw.TCP {
		if t.TCPForward == "" {
			continue
		}
		port, _ := strconv.Atoi(portText)
		list = append(list, ServeApplied{Proto: "tcp", Port: port, Target: t.TCPForward})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Port != list[j].Port {
			return list[i].Port < list[j].Port
		}
		return list[i].Path < list[j].Path
	})
	return list
}

// ServeRuleView 是界面展示的规则及其生效情况。
type ServeRuleView struct {
	ServeRule
	// Active 表示 tailscaled 里已有与该规则一致的配置
	Active bool `json:"active"`
	// URL 为规则生效后的访问地址，节点尚未取得 MagicDNS 名称时为空
	URL string `json:"url,omitempty"`
	// Error 为该规则最近一次应用失败的原因
	Error string `json:"error,omitempty"`
}

// ServeView 是 GET /instances/{key}/serve 的返回内容。
type ServeView struct {
	Rules []ServeRuleView `json:"rules"`
	// Applied 为 tailscaled 当前实际生效的配置，含不是由 Gately 添加的
	Applied []ServeApplied `json:"applied"`
	// Busy 表示正在应用规则
	Busy bool `json:"busy"`
	// Error 为整体应用失败的原因
	Error string `json:"error,omitempty"`
	// DNSName 为本节点的 MagicDNS 名称
	DNSName string `json:"dnsName,omitempty"`
	// Running 表示实例已启用且 tailscaled 可查询；否则规则只保存，等实例运行后应用
	Running bool `json:"running"`
}

// sameTarget 判断后端地址是否相同：忽略末尾的 /，以及 IPv6 地址的方括号（tailscale 保存 http://[::1]:80 时会去掉括号）。
func sameTarget(a, b string) bool {
	norm := strings.NewReplacer("[", "", "]", "")
	return norm.Replace(strings.TrimSuffix(a, "/")) == norm.Replace(strings.TrimSuffix(b, "/"))
}

// serveURL 返回规则的访问地址。
func serveURL(dns string, r *ServeRule) string {
	if dns == "" {
		return ""
	}
	scheme, def := "https", 443
	if r.Proto == "http" {
		scheme, def = "http", 80
	}
	u := scheme + "://" + dns
	if r.Port != def {
		u += ":" + strconv.Itoa(r.Port)
	}
	if r.Path != "/" {
		u += r.Path
	}
	return u
}

// maskAuthLinks 在 canSeeURL 为 false 时抹掉错误信息里授权链接的路径。
func maskAuthLinks(msg string, canSeeURL bool) string {
	if canSeeURL || msg == "" {
		return msg
	}
	lines := strings.Split(msg, "\n")
	for i := range lines {
		lines[i] = proc.MaskURLPaths(lines[i])
	}
	return strings.Join(lines, "\n")
}

// serveView 组合规则、应用结果与 tailscaled 的实际配置。canSeeURL 为 false 时抹掉错误信息里的授权链接路径。
func (m *Module) serveView(key string, canSeeURL bool) (ServeView, bool) {
	m.mu.Lock()
	in := m.findInstance(key)
	if in == nil {
		m.mu.Unlock()
		return ServeView{}, false
	}
	inst := *in
	rt := m.runs[key]
	s, dir := m.cfg.Settings, m.store.Dir()
	m.mu.Unlock()

	v := ServeView{Rules: []ServeRuleView{}, Applied: []ServeApplied{}}
	var st serveState
	if rt != nil {
		rt.serveMu.Lock()
		st = rt.serve
		rt.serveMu.Unlock()
	}
	v.Busy, v.Error = st.busy, st.err
	if inst.Enable {
		status, _ := m.status(key)
		if status.Self != nil && status.BackendState == "Running" {
			v.Running = true
			v.DNSName = status.Self.DNSName
			if cli, err := proc.Resolve(s.TailscalePath, dir, "tailscale"); err == nil {
				out, _ := proc.Output(statusTimeout, cli, append(inst.CLIArgs(dir), "serve", "status", "--json"), nil)
				v.Applied = parseServeStatus(out)
			}
		}
	}
	v.Error = maskAuthLinks(v.Error, canSeeURL)
	for _, r := range inst.Serves {
		rv := ServeRuleView{ServeRule: r, Error: maskAuthLinks(st.ruleErr[r.ID], canSeeURL), URL: serveURL(v.DNSName, &r)}
		for _, a := range v.Applied {
			if a.Proto == r.Proto && a.Port == r.Port && a.Path == r.Path && a.Funnel == r.Funnel && sameTarget(a.Target, r.Target) {
				rv.Active = r.Enable
			}
		}
		v.Rules = append(v.Rules, rv)
	}
	return v, true
}

// serveRoutes 注册规则的读取与保存接口。
func (m *Module) serveRoutes(r module.Router, withInstance func(fn func(w http.ResponseWriter, req *http.Request, key string)) http.HandlerFunc) {
	r.HandleFunc("GET /instances/{key}/serve", withInstance(func(w http.ResponseWriter, req *http.Request, key string) {
		v, ok := m.serveView(key, auth.Allowed(req.Context(), ID+":write"))
		if !ok {
			httpx.Error(w, http.StatusNotFound, "实例不存在")
			return
		}
		httpx.OK(w, v)
	}))
	module.DocOf(r, "GET /instances/{key}/serve", module.Doc{Summary: "查看实例的 Serve / Funnel 规则与生效情况", Resp: &ServeView{}})

	r.HandleFunc("PUT /instances/{key}/serve", withInstance(func(w http.ResponseWriter, req *http.Request, key string) {
		// 请求体可以是 GET 读回的视图：规则里的 active、url、error 是展示字段，接受后丢弃
		var body struct {
			Rules []ServeRuleView `json:"rules"`
		}
		if err := httpx.ReadJSON(req, &body); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
		input := make([]ServeRule, len(body.Rules))
		for i := range body.Rules {
			input[i] = body.Rules[i].ServeRule
		}
		rules, err := validateServes(input)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
		m.mu.Lock()
		in := m.findInstance(key)
		if in == nil {
			m.mu.Unlock()
			httpx.Error(w, http.StatusNotFound, "实例不存在")
			return
		}
		old := in.Serves
		in.Serves = rules
		if err := m.saveLocked(); err != nil {
			in.Serves = old
			m.mu.Unlock()
			httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
			return
		}
		if rt := m.runs[key]; rt != nil {
			rt.inst = *in
		}
		// 原来有规则、现在清空时也要 reset，撤销之前由 Gately 添加的配置
		m.kickServeLocked(key, len(old) > 0)
		m.mu.Unlock()
		v, _ := m.serveView(key, auth.Allowed(req.Context(), ID+":write"))
		httpx.OK(w, v)
	}))
	module.DocOf(r, "PUT /instances/{key}/serve", module.Doc{Summary: "保存实例的 Serve / Funnel 规则并应用", Req: &struct {
		Rules []ServeRule `json:"rules"`
	}{}, Resp: &ServeView{}})
}

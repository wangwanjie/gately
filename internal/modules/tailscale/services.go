package tailscale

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

// Service 是一个 Tailscale Service：应用在 tailnet 内以 <name>.<tailnet>.ts.net 访问，与节点名称无关。
// 配置 OAuth 凭据后，定义由 Tailscale API 自动创建/更新；本模块负责由本节点发布。
type Service struct {
	// ID 由服务端分配，用于把应用结果对应到 Service
	ID     string `json:"id"`
	Enable bool   `json:"enable"`
	// Name 为 Service 名称，不带 svc: 前缀，在 tailnet 内作为主机名使用
	Name   string `json:"name"`
	Remark string `json:"remark"`
	// Tags 是同步到 Tailscale Service 定义的标签。
	Tags []string `json:"tags,omitempty"`
	// Endpoints 为对外的端口，同一个 Service 内端口不能重复
	Endpoints []ServiceEndpoint `json:"endpoints"`
}

// ServiceEndpoint 是 Service 上的一个端口及其后端。
type ServiceEndpoint struct {
	// Proto 为 https（默认）、http 或 tcp
	Proto string `json:"proto"`
	// Port 为 Service 上的端口，留空时 https 为 443、http 为 80，tcp 必填
	Port int `json:"port"`
	// Target 为后端地址：http / https 端口形如 http://127.0.0.1:8080，tcp 端口形如 127.0.0.1:22
	Target string `json:"target"`
	// ProxyProtocol 为转发到后端时附带的 PROXY 协议版本，只用于 tcp：0 不附带，1 或 2 为对应版本
	ProxyProtocol int `json:"proxyProtocol"`
}

const (
	// maxServices 限制每个实例的 Service 数量，maxServiceEndpoints 限制每个 Service 的端口数量
	maxServices         = 64
	maxServiceEndpoints = 16
)

// serviceNameRe 是 Service 名称的格式：小写的 DNS 标签。
var serviceTagRe = regexp.MustCompile(`^tag:[a-z][a-z0-9-]*$`)

var serviceNameRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// svc 返回命令行使用的名称。
func (s *Service) svc() string { return "svc:" + s.Name }

// normalizeTCPTarget 把 TCP 后端规范化为 主机:端口，只写端口时视为本机。
func normalizeTCPTarget(s string) (string, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "tcp://")
	if s == "" {
		return "", errors.New("后端地址不能为空")
	}
	if _, err := strconv.Atoi(s); err == nil {
		s = "127.0.0.1:" + s
	}
	host, port, err := net.SplitHostPort(s)
	if err != nil || host == "" || strings.ContainsAny(s, " \t\r\n/@?#") {
		return "", errors.New("TCP 后端地址格式应为 127.0.0.1:22")
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return "", errors.New("后端端口需在 1-65535 之间")
	}
	return s, nil
}

// validateServices 校验并规范化 Service 列表：为空 ID 分配 key，检查名称、端口与后端地址，名称与端口不能重复。
func validateServices(list []Service) ([]Service, error) {
	if len(list) > maxServices {
		return nil, fmt.Errorf("每个实例最多 %d 个 Service", maxServices)
	}
	out := make([]Service, 0, len(list))
	ids, names := map[string]bool{}, map[string]bool{}
	for _, s := range list {
		s.Name = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(s.Name), "svc:"))
		if !serviceNameRe.MatchString(s.Name) {
			return nil, fmt.Errorf("Service 名称 %q 只能包含小写字母、数字和连字符，不能以连字符开头或结尾，且不超过 63 个字符", s.Name)
		}
		if names[s.Name] {
			return nil, fmt.Errorf("Service 名称 %s 重复", s.Name)
		}
		names[s.Name] = true
		tags := make([]string, 0, len(s.Tags))
		seenTags := map[string]bool{}
		for _, tag := range s.Tags {
			tag = strings.TrimSpace(tag)
			if !serviceTagRe.MatchString(tag) {
				return nil, fmt.Errorf("Service %s 的标签 %q 格式无效，请使用 tag:name", s.Name, tag)
			}
			if !seenTags[tag] {
				tags = append(tags, tag)
				seenTags[tag] = true
			}
		}
		s.Tags = tags
		s.Remark = strings.TrimSpace(s.Remark)
		if utf8.RuneCountInString(s.Remark) > 200 {
			return nil, fmt.Errorf("Service %s 的备注不能超过 200 个字符", s.Name)
		}
		if len(s.Endpoints) == 0 {
			return nil, fmt.Errorf("Service %s 至少需要一个端口", s.Name)
		}
		if len(s.Endpoints) > maxServiceEndpoints {
			return nil, fmt.Errorf("Service %s 最多 %d 个端口", s.Name, maxServiceEndpoints)
		}
		ports := map[int]bool{}
		eps := make([]ServiceEndpoint, 0, len(s.Endpoints))
		for _, e := range s.Endpoints {
			if err := e.normalize(); err != nil {
				return nil, fmt.Errorf("Service %s：%w", s.Name, err)
			}
			if ports[e.Port] {
				return nil, fmt.Errorf("Service %s 的端口 %d 重复", s.Name, e.Port)
			}
			ports[e.Port] = true
			eps = append(eps, e)
		}
		s.Endpoints = eps
		if s.ID == "" || ids[s.ID] || strings.ContainsAny(s.ID, " \t\r\n") || len(s.ID) > 64 {
			s.ID = crud.NewKey()
		}
		ids[s.ID] = true
		out = append(out, s)
	}
	return out, nil
}

func (e *ServiceEndpoint) normalize() error {
	e.Proto = strings.ToLower(strings.TrimSpace(e.Proto))
	var err error
	switch e.Proto {
	case "", "https":
		e.Proto = "https"
		if e.Port == 0 {
			e.Port = 443
		}
	case "http":
		if e.Port == 0 {
			e.Port = 80
		}
	case "tcp":
	default:
		return errors.New("协议只能是 https、http 或 tcp")
	}
	if e.Port < 1 || e.Port > 65535 {
		return errors.New("端口需在 1-65535 之间")
	}
	if e.Proto == "tcp" {
		e.Target, err = normalizeTCPTarget(e.Target)
	} else {
		e.Target, err = normalizeServeTarget(e.Target)
	}
	if err != nil {
		return err
	}
	if e.ProxyProtocol < 0 || e.ProxyProtocol > 2 {
		return errors.New("PROXY 协议版本只能是 0、1 或 2")
	}
	if e.ProxyProtocol != 0 && e.Proto != "tcp" {
		return errors.New("PROXY 协议只能用于 TCP 端口")
	}
	return nil
}

// args 生成在 tailscaled 中添加该端口的命令行参数（不含全局参数）。
func (e *ServiceEndpoint) args(svc string) []string {
	args := []string{"serve", "--service=" + svc, fmt.Sprintf("--%s=%d", e.Proto, e.Port)}
	if e.Proto != "tcp" {
		return append(args, e.Target)
	}
	if e.ProxyProtocol != 0 {
		args = append(args, fmt.Sprintf("--proxy-protocol=%d", e.ProxyProtocol))
	}
	return append(args, "tcp://"+e.Target)
}

// serviceEndpoints 把 tailscaled 中一个 Service 的配置整理为按端口索引的列表。host 为 Service 的完整域名；
// 不能用 ServiceEndpoint 表示的配置（带子路径、旧域名、由 tailscaled 终止 TLS 的 TCP 转发）的 Target 为空，不会与任何期望值相等。
func serviceEndpoints(raw *rawServeConfig, host string) map[int]ServiceEndpoint {
	out := map[int]ServiceEndpoint{}
	if raw == nil {
		return out
	}
	for portText, h := range raw.TCP {
		port, _ := strconv.Atoi(portText)
		e := ServiceEndpoint{Port: port}
		switch {
		case h.TCPForward != "":
			e.Proto, e.ProxyProtocol = "tcp", h.ProxyProtocol
			if h.TerminateTLS == "" {
				e.Target = h.TCPForward
			}
		default:
			e.Proto = "https"
			if h.HTTP {
				e.Proto = "http"
			}
			if web, ok := raw.Web[net.JoinHostPort(host, portText)]; ok && len(web.Handlers) == 1 {
				e.Target = web.Handlers["/"].Proxy
			}
		}
		out[port] = e
	}
	return out
}

// same 判断期望的端口与 tailscaled 中的是否一致，忽略 URL 末尾的 /。
func (e *ServiceEndpoint) same(cur ServiceEndpoint) bool {
	return cur.Target != "" && e.Proto == cur.Proto && e.Port == cur.Port && e.ProxyProtocol == cur.ProxyProtocol &&
		sameTarget(e.Target, cur.Target)
}

// serviceApplyState 是最近一次应用 Service 的结果，由 serveMu 保护。
type serviceApplyState struct {
	busy bool
	// err 为整体失败的原因
	err string
	// svcErr 为各个 Service 应用失败的原因，key 为名称
	svcErr map[string]string
	at     time.Time
}

// enabledServices 返回启用的 Service 名称。
func enabledServices(list []Service) []string {
	var out []string
	for _, s := range list {
		if s.Enable {
			out = append(out, s.Name)
		}
	}
	return out
}

// retireServices 计算保存后仍需撤销的名称：原有待撤销的加上这次停用或删除的，去掉重新启用的。
func retireServices(retired []string, old, updated []Service) []string {
	on := enabledServices(updated)
	var out []string
	for _, n := range append(slices.Clone(retired), enabledServices(old)...) {
		if !slices.Contains(on, n) && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// serviceHint 给常见的失败原因补一句说明。
func serviceHint(msg string) string {
	switch {
	case strings.Contains(msg, "must be tagged nodes"):
		return msg + "\n发布 Service 的节点必须使用标签身份：请编辑实例填写「节点标签」，并重新登录"
	case strings.Contains(msg, "flag provided but not defined"):
		return msg + "\n当前的 Tailscale 版本不支持该功能，请更新 Tailscale（Services 需要 1.86 或更高版本）"
	}
	return serveHint(msg)
}

// tailscaleServiceAPI 通过 Tailscale OAuth API 管理 tailnet 中的 Service 定义。
// 本地 tailscale serve 仍负责发布节点端点；这里仅负责创建/更新控制平面资源。
type tailscaleServiceAPI struct {
	client  *http.Client
	tailnet string
	token   string
}

type tailscaleOAuthToken struct {
	AccessToken string `json:"access_token"`
}

type tailscaleServiceDefinition struct {
	Name        string            `json:"name"`
	DisplayName string            `json:"displayName,omitempty"`
	Addrs       []string          `json:"addrs,omitempty"`
	Comment     string            `json:"comment,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	Ports       []string          `json:"ports,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	ServiceType string            `json:"serviceType,omitempty"`
	Config      json.RawMessage   `json:"config,omitempty"`
}

func newTailscaleServiceAPI(ctx context.Context, client *http.Client, tailnet, clientID, clientSecret string) (*tailscaleServiceAPI, error) {
	if client == nil {
		client = http.DefaultClient
	}
	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"scope":         {"services"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.tailscale.com/api/v2/oauth/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	tokenCtx, cancel := context.WithTimeout(req.Context(), 20*time.Second)
	defer cancel()
	req = req.WithContext(tokenCtx)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OAuth token 请求失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("OAuth token 请求返回 HTTP %d（请检查凭据与 services 写入权限）", resp.StatusCode)
	}
	var token tailscaleOAuthToken
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&token); err != nil {
		return nil, fmt.Errorf("OAuth token 响应无法解析: %w", err)
	}
	if token.AccessToken == "" {
		return nil, errors.New("OAuth token 响应缺少 access_token")
	}
	return &tailscaleServiceAPI{client: client, tailnet: tailnet, token: token.AccessToken}, nil
}

func (a *tailscaleServiceAPI) request(ctx context.Context, method, name string, body any) (*http.Response, error) {
	endpoint := "https://api.tailscale.com/api/v2/tailnet/" + url.PathEscape(a.tailnet) + "/vip-services/" + url.PathEscape(name)
	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = strings.NewReader(string(data))
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, payload)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return a.client.Do(req)
}

func tailscaleAPIError(resp *http.Response) error {
	defer resp.Body.Close()
	var detail struct {
		Message string `json:"message"`
		Error   string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&detail)
	msg := strings.TrimSpace(detail.Message)
	if msg == "" {
		msg = strings.TrimSpace(detail.Error)
	}
	if msg == "" {
		msg = http.StatusText(resp.StatusCode)
	}
	if len(msg) > 300 {
		msg = msg[:300]
	}
	return fmt.Errorf("HTTP %d: %s", resp.StatusCode, msg)
}

// upsertService creates a missing Service or updates its advertised ports. Existing tags,
// addresses, annotations and other metadata are retained instead of being overwritten.
func (a *tailscaleServiceAPI) upsertService(ctx context.Context, s Service) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	resp, err := a.request(ctx, http.MethodGet, s.svc(), nil)
	if err != nil {
		return err
	}
	definition := tailscaleServiceDefinition{Name: s.svc(), DisplayName: s.Name}
	switch resp.StatusCode {
	case http.StatusOK:
		err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&definition)
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("读取现有 Service 定义失败: %w", err)
		}
	case http.StatusNotFound:
		resp.Body.Close()
	default:
		return tailscaleAPIError(resp)
	}
	ports := make([]string, 0, len(s.Endpoints))
	for _, endpoint := range s.Endpoints {
		// Tailscale Service 的资源端口是 TCP；HTTPS/HTTP/TCP 的本地终止方式由 Serve 配置决定。
		ports = append(ports, fmt.Sprintf("tcp:%d", endpoint.Port))
	}
	sort.Strings(ports)
	definition.Name = s.svc()
	if definition.DisplayName == "" {
		definition.DisplayName = s.Name
	}
	definition.Comment = s.Remark
	// 保留控制平面已有标签，只添加本实例配置的标签。
	for _, tag := range s.Tags {
		if !slices.Contains(definition.Tags, tag) {
			definition.Tags = append(definition.Tags, tag)
		}
	}
	definition.Ports = ports
	resp, err = a.request(ctx, http.MethodPut, s.svc(), definition)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return tailscaleAPIError(resp)
	}
	resp.Body.Close()
	return nil
}

// runServices 让 tailscaled 中由 Gately 管理的 Service 与配置一致：先撤销已停用或删除的，再逐个比较端口，只执行有差异的命令，
// 未改动的 Service 不会中断。节点上其他来源的 Service 不受影响。forget 在撤销成功后调用。不使用模块锁。
func (rt *instRuntime) runServices(ctx context.Context, log *logbuf.Logger, cli string, global []string, inst Instance, httpClient *http.Client, gen int64, forget func(name string)) {
	rt.serveRun.Lock()
	defer rt.serveRun.Unlock()
	stale := func() bool { return rt.serviceGen.Load() != gen || ctx.Err() != nil }
	if stale() {
		return
	}
	rt.serveMu.Lock()
	services, retired := slices.Clone(rt.services), slices.Clone(rt.retired)
	rt.serveMu.Unlock()
	if len(retired) == 0 && len(enabledServices(services)) == 0 {
		rt.setServices(serviceApplyState{at: time.Now()})
		return
	}
	rt.setServices(serviceApplyState{busy: true})
	st := serviceApplyState{svcErr: map[string]string{}}
	defer func() {
		st.at = time.Now()
		rt.setServices(st)
	}()
	run := func(args ...string) (string, bool) {
		return runServeCmd(ctx, log, cli, append(slices.Clone(global), args...))
	}

	raw, err := queryServeConfig(cli, global)
	if err != nil {
		st.err = "读取 Serve 配置失败: " + err.Error()
		log.Errorf("%s", proc.MaskURLPaths(st.err))
		return
	}
	suffix := ""
	var status *rawStatus
	if s, err := runStatus(cli, global); err == nil {
		status, suffix = s, s.MagicDNSSuffix
	}
	var api *tailscaleServiceAPI
	if inst.APIClientID != "" || inst.APIClientSecret != "" {
		if inst.APIClientID == "" || inst.APIClientSecret == "" {
			st.err = "自动创建 Tailscale Service 需要同时填写 OAuth Client ID 和 Client Secret"
			return
		}
		if status == nil || status.CurrentTailnet == nil || strings.TrimSpace(status.CurrentTailnet.Name) == "" {
			st.err = "无法确定当前 tailnet，不能通过 Tailscale API 创建 Service"
			return
		}
		api, err = newTailscaleServiceAPI(ctx, httpClient, status.CurrentTailnet.Name, inst.APIClientID, inst.APIClientSecret)
		if err != nil {
			st.err = "连接 Tailscale API 失败: " + err.Error()
			log.Errorf("%s", st.err)
			return
		}
	}
	for _, name := range retired {
		if stale() {
			return
		}
		if msg, _ := run(withdrawArgs(raw, name)...); msg != "" {
			st.err = fmt.Sprintf("撤销 Service %s 失败: %s", name, msg)
			log.Errorf("%s", proc.MaskURLPaths(st.err))
			continue
		}
		log.Infof("已停止发布 Service %s", name)
		forget(name)
	}
	for _, s := range services {
		if !s.Enable {
			continue
		}
		if stale() {
			return
		}
		if api != nil {
			if err := api.upsertService(ctx, s); err != nil {
				st.svcErr[s.Name] = "同步 Tailscale Service 定义失败: " + err.Error()
				log.Errorf("同步 Tailscale Service %s 定义失败: %v", s.Name, err)
				continue
			}
		}
		cur := serviceEndpoints(raw.Services[s.svc()], s.Name+"."+suffix)
		msg, timedOut := s.apply(cur, run)
		if msg != "" {
			msg = serviceHint(msg)
			st.svcErr[s.Name] = msg
			log.Errorf("发布 Service %s 失败: %s", s.Name, proc.MaskURLPaths(msg))
		}
		if timedOut {
			st.err = "命令等待超时：请按提示在 Tailscale 管理后台开启 HTTPS 证书后重试"
			return
		}
	}
}

// withdrawArgs 返回停止发布一个 Service 的命令：有配置时 clear 同时清除配置与宣告；
// 没有配置时 clear 什么也不做，用 drain 撤销可能残留的宣告。
func withdrawArgs(raw *rawServeStatus, name string) []string {
	if _, ok := raw.Services["svc:"+name]; ok {
		return []string{"serve", "clear", "svc:" + name}
	}
	return []string{"serve", "drain", "svc:" + name}
}

// apply 执行让一个 Service 与期望一致所需的命令，cur 为 tailscaled 中现有的端口。返回失败原因，timedOut 表示命令等待授权超时。
func (s *Service) apply(cur map[int]ServiceEndpoint, run func(args ...string) (string, bool)) (msg string, timedOut bool) {
	want := map[int]ServiceEndpoint{}
	for _, e := range s.Endpoints {
		want[e.Port] = e
	}
	// 去掉多余的端口；协议不同的端口、无法识别的配置也要先去掉才能重新添加
	for port, c := range cur {
		if w, ok := want[port]; ok && w.Proto == c.Proto && c.Target != "" {
			continue
		}
		if m, _ := run("serve", "--yes", "--service="+s.svc(), fmt.Sprintf("--%s=%d", c.Proto, port), "off"); m != "" {
			// 例如 tailnet 改名后旧域名的配置无法单独移除，整个清除后重新添加
			if m, _ = run("serve", "clear", s.svc()); m != "" {
				return m, false
			}
			cur = nil
			break
		}
		delete(cur, port)
	}
	added := 0
	var fails []string
	for _, e := range s.Endpoints {
		if e.same(cur[e.Port]) {
			continue
		}
		m, timeout := run(e.args(s.svc())...)
		if m != "" {
			fails = append(fails, fmt.Sprintf("%s %d: %s", strings.ToUpper(e.Proto), e.Port, m))
			if timeout {
				return strings.Join(fails, "\n"), true
			}
			continue
		}
		added++
	}
	// 添加端口时会自动宣告；端口都没有变化时补一次，tailscale up --reset 会清掉宣告
	if added == 0 && len(fails) < len(s.Endpoints) {
		if m, _ := run("serve", "advertise", s.svc()); m != "" {
			fails = append(fails, m)
		}
	}
	return strings.Join(fails, "\n"), false
}

func (rt *instRuntime) setServices(s serviceApplyState) {
	rt.serveMu.Lock()
	rt.serviceState = s
	rt.serveMu.Unlock()
}

// forgetRetired 返回撤销成功后从待撤销列表移除名称的函数。实例运行时已被替换（重启、停止）时不再改动配置，
// 下次应用会再撤销一次。应用协程不能使用模块锁，因此在单独的协程里执行。
func (m *Module) forgetRetired(key string, rt *instRuntime) func(name string) {
	return func(name string) {
		rt.serveMu.Lock()
		rt.retired = slices.DeleteFunc(slices.Clone(rt.retired), func(n string) bool { return n == name })
		rt.serveMu.Unlock()
		go func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			in := m.findInstance(key)
			if in == nil || m.runs[key] != rt {
				return
			}
			// 撤销期间可能又被停用一次，以运行时里的列表为准
			rt.serveMu.Lock()
			left := slices.Clone(rt.retired)
			rt.serveMu.Unlock()
			if slices.Equal(left, in.RetiredServices) {
				return
			}
			in.RetiredServices = left
			if err := m.saveLocked(); err != nil {
				m.logs.Logger("tailscale").Warnf("保存失败: %v", err)
			}
		}()
	}
}

// kickServicesLocked 在 Service 变化后异步重新应用；实例未运行时只保存，启动完成后应用。调用方持有 mu。
func (m *Module) kickServicesLocked(key string) {
	rt, in := m.runs[key], m.findInstance(key)
	if rt == nil || in == nil || rt.sig == "" || rt.conflict != "" || rt.serveCtx == nil {
		return
	}
	rt.serveMu.Lock()
	rt.services, rt.retired = slices.Clone(in.Services), slices.Clone(in.RetiredServices)
	rt.serveMu.Unlock()
	cli, err := proc.Resolve(m.cfg.Settings.TailscalePath, m.store.Dir(), "tailscale")
	if err != nil {
		return
	}
	log := m.logs.Logger(cliSource(in.Name)).With(logbuf.Fields{logbuf.FieldObj: in.Key})
	go rt.runServices(rt.serveCtx, log, cli, in.CLIArgs(m.store.Dir()), *in, m.httpClient(), rt.serviceGen.Add(1), m.forgetRetired(key, rt))
}

// Service 的状态。
const (
	// serviceDisabled 已停用
	serviceDisabled = "disabled"
	// servicePending 尚未写入 tailscaled（实例未运行或正在应用）
	servicePending = "pending"
	// serviceError 应用失败
	serviceError = "error"
	// serviceWaiting 已由本节点发布，控制服务器还没有分配地址：等待在管理后台定义或批准
	serviceWaiting = "waiting"
	// serviceActive 已批准，可以访问
	serviceActive = "active"
)

// ServiceEndpointView 是界面展示的端口。
type ServiceEndpointView struct {
	ServiceEndpoint
	// Active 表示 tailscaled 里已有一致的配置
	Active bool `json:"active"`
	// URL 为访问地址，tcp 端口为 主机:端口；尚不知道 tailnet 域名时为空
	URL string `json:"url,omitempty"`
}

// ServiceView 是界面展示的 Service 及其状态。
type ServiceView struct {
	Service
	Endpoints []ServiceEndpointView `json:"endpoints"`
	// State 为 disabled、pending、error、waiting（等待在管理后台批准）或 active
	State string `json:"state"`
	// Error 为最近一次应用失败的原因
	Error string `json:"error,omitempty"`
	// IPs 为控制服务器给该 Service 分配的地址，批准后才有
	IPs []string `json:"ips,omitempty"`
}

// ServicesView 是 GET /instances/{key}/services 的返回内容。
type ServicesView struct {
	Services []ServiceView `json:"services"`
	// Foreign 为节点上不由 Gately 管理的 Service 名称
	Foreign []string `json:"foreign"`
	Busy    bool     `json:"busy"`
	// Error 为整体应用失败的原因
	Error string `json:"error,omitempty"`
	// Running 表示实例已连接到 tailnet；否则只保存，等实例运行后应用
	Running bool `json:"running"`
	// Tagged 表示节点使用标签身份，发布 Service 的前提
	Tagged bool `json:"tagged"`
	// HTTPSReady 表示 tailnet 已开启 HTTPS 证书
	HTTPSReady bool `json:"httpsReady"`
}

func (e *ServiceEndpoint) url(host string) string {
	switch {
	case e.Proto == "tcp":
		return net.JoinHostPort(host, strconv.Itoa(e.Port))
	case e.Proto == "https" && e.Port == 443, e.Proto == "http" && e.Port == 80:
		return e.Proto + "://" + host
	}
	return e.Proto + "://" + net.JoinHostPort(host, strconv.Itoa(e.Port))
}

// servicesView 组合配置、应用结果与 tailscaled 的实际状态。canSeeURL 为 false 时抹掉错误信息里的授权链接路径。
func (m *Module) servicesView(key string, canSeeURL bool) (ServicesView, bool) {
	m.mu.Lock()
	in := m.findInstance(key)
	if in == nil {
		m.mu.Unlock()
		return ServicesView{}, false
	}
	inst, rt := *in, m.runs[key]
	tsPath, dir := m.cfg.Settings.TailscalePath, m.store.Dir()
	m.mu.Unlock()

	v := ServicesView{Services: []ServiceView{}, Foreign: []string{}}
	var st serviceApplyState
	if rt != nil {
		rt.serveMu.Lock()
		st = rt.serviceState
		rt.serveMu.Unlock()
	}
	v.Busy, v.Error = st.busy, maskAuthLinks(st.err, canSeeURL)
	raw, status := &rawServeStatus{}, StatusView{}
	if inst.Enable {
		status, _ = m.status(key)
		if status.Self != nil && status.BackendState == "Running" {
			v.Running, v.Tagged, v.HTTPSReady = true, len(status.Self.Tags) > 0, status.httpsReady
			if cli, err := proc.Resolve(tsPath, dir, "tailscale"); err == nil {
				if r, err := queryServeConfig(cli, inst.CLIArgs(dir)); err == nil {
					raw = r
				}
			}
		}
	}
	mine := map[string]bool{}
	for _, n := range inst.RetiredServices {
		mine["svc:"+n] = true
	}
	for _, s := range inst.Services {
		if s.Enable {
			mine[s.svc()] = true
		}
		v.Services = append(v.Services, s.view(raw, &status, maskAuthLinks(st.svcErr[s.Name], canSeeURL)))
	}
	for name := range raw.Services {
		if !mine[name] {
			v.Foreign = append(v.Foreign, strings.TrimPrefix(name, "svc:"))
		}
	}
	slices.Sort(v.Foreign)
	return v, true
}

func (s *Service) view(raw *rawServeStatus, status *StatusView, errText string) ServiceView {
	sv := ServiceView{Service: *s, Endpoints: []ServiceEndpointView{}}
	host := ""
	if status.MagicDNSSuffix != "" {
		host = s.Name + "." + status.MagicDNSSuffix
	}
	cur := serviceEndpoints(raw.Services[s.svc()], host)
	applied := s.Enable
	for _, e := range s.Endpoints {
		ev := ServiceEndpointView{ServiceEndpoint: e, Active: s.Enable && e.same(cur[e.Port])}
		if host != "" {
			ev.URL = e.url(host)
		}
		applied = applied && ev.Active
		sv.Endpoints = append(sv.Endpoints, ev)
	}
	if !s.Enable {
		sv.State = serviceDisabled
		return sv
	}
	sv.Error, sv.IPs = errText, status.serviceIPs[s.svc()]
	switch {
	case errText != "":
		sv.State = serviceError
	case !applied:
		sv.State = servicePending
	case len(sv.IPs) == 0:
		sv.State = serviceWaiting
	default:
		sv.State = serviceActive
	}
	return sv
}

// serviceRoutes 注册 Service 的读取与保存接口。
func (m *Module) serviceRoutes(r module.Router, withInstance func(fn func(w http.ResponseWriter, req *http.Request, key string)) http.HandlerFunc) {
	r.HandleFunc("GET /instances/{key}/services", withInstance(func(w http.ResponseWriter, req *http.Request, key string) {
		v, ok := m.servicesView(key, auth.Allowed(req.Context(), ID+":write"))
		if !ok {
			httpx.Error(w, http.StatusNotFound, "实例不存在")
			return
		}
		httpx.OK(w, v)
	}))
	module.DocOf(r, "GET /instances/{key}/services", module.Doc{Summary: "查看实例发布的 Tailscale Services 与状态", Resp: &ServicesView{}})

	r.HandleFunc("PUT /instances/{key}/services", withInstance(func(w http.ResponseWriter, req *http.Request, key string) {
		// 请求体可以是 GET 读回的视图，展示字段接受后丢弃
		var body struct {
			Services []ServiceView `json:"services"`
		}
		if err := httpx.ReadJSON(req, &body); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
		input := make([]Service, len(body.Services))
		for i, sv := range body.Services {
			input[i] = sv.Service
			input[i].Endpoints = nil
			for _, e := range sv.Endpoints {
				input[i].Endpoints = append(input[i].Endpoints, e.ServiceEndpoint)
			}
		}
		services, err := validateServices(input)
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
		oldServices, oldRetired := in.Services, in.RetiredServices
		in.Services, in.RetiredServices = services, retireServices(oldRetired, oldServices, services)
		if err := m.saveLocked(); err != nil {
			in.Services, in.RetiredServices = oldServices, oldRetired
			m.mu.Unlock()
			httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
			return
		}
		if rt := m.runs[key]; rt != nil {
			rt.inst = *in
		}
		m.kickServicesLocked(key)
		m.mu.Unlock()
		v, _ := m.servicesView(key, auth.Allowed(req.Context(), ID+":write"))
		httpx.OK(w, v)
	}))
	module.DocOf(r, "PUT /instances/{key}/services", module.Doc{Summary: "保存实例发布的 Tailscale Services 并应用", Req: &struct {
		Services []Service `json:"services"`
	}{}, Resp: &ServicesView{}})
}

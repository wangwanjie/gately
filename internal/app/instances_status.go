package app

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"github.com/wangwanjie/gately/internal/apitoken"
	"github.com/wangwanjie/gately/internal/demo"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/outbound"
	"github.com/wangwanjie/gately/internal/resolver"
)

// 实例状态汇总：本机用只读 API 令牌向收藏的实例拉取状态。信任是单向的：对方不保存本机的地址与凭据，
// 也不会主动连接本机。对方可能已被攻陷，因此响应只按固定字段解析、限制大小，不跟随重定向，也不转发原文。

const (
	// instancePullTimeout 为拉取一个实例的总时限
	instancePullTimeout = 8 * time.Second
	// instanceCacheTTL 内重复查询直接返回上次结果，多个浏览器同时打开页面时不会成倍请求对方
	instanceCacheTTL = 5 * time.Second
	// 对方拒绝访问时每次请求都会在它的日志里留下一条警告，因此放慢重试：令牌被拒绝后 1 分钟内不再请求，
	// 缺少某个组网模块的权限时 5 分钟内不再读取该模块。重新绑定后立即生效
	instanceDeniedTTL = time.Minute
	tunnelDeniedTTL   = 5 * time.Minute
	// instancePullLimit 为同时拉取的实例数
	instancePullLimit = 8
	// instanceMaxBody 为单个响应的大小上限
	instanceMaxBody = 2 << 20
	// instanceMaxTunnels、instanceMaxNICs 等限制采用的条目数
	instanceMaxTunnels = 16
	instanceMaxNICs    = 64
	// instanceMaxRate 为网速上限（字节/秒），超出视为异常数据
	instanceMaxRate    = 1e15
	instanceMaxModules = 64
	instanceMaxText    = 64
)

// InstanceBinding 是读取实例状态所用的凭据，只保存在本机配置中，任何接口都不返回令牌。
type InstanceBinding struct {
	Token string `json:"token"`
	// SkipVerify 为不校验 HTTPS 证书，只对内网地址有效
	SkipVerify bool `json:"skipVerify,omitempty"`
	// AllowPublic 为管理员已确认经公网地址访问；未确认时地址解析到公网 IP 会拒绝连接
	AllowPublic bool `json:"allowPublic,omitempty"`
}

// 状态代码，界面据此显示说明。底层错误原文可能含内网信息，不返回。
const (
	instOnline         = "online"
	instUnauthorized   = "unauthorized"
	instForbidden      = "forbidden"
	instTimeout        = "timeout"
	instRefused        = "refused"
	instDNS            = "dns"
	instTLS            = "tls"
	instRedirect       = "redirect"
	instInvalid        = "invalid"
	instPublic         = "public"
	instPublicInsecure = "publicInsecure"
	instUnreachable    = "unreachable"
)

// 隧道数据的读取结果
const (
	tunnelsOK        = "ok"
	tunnelsForbidden = "forbidden"
	tunnelsError     = "error"
)

// InstanceUsage 是已用与总量（字节）。
type InstanceUsage struct {
	Used  uint64 `json:"used"`
	Total uint64 `json:"total"`
}

// InstanceTunnel 是对方一个已启用的组网实例。
type InstanceTunnel struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	// State 为 running、starting、login（等待登录）或 stopped
	State string `json:"state"`
	// Online、Total 为在线（EasyTier 为已连接）节点数与节点总数
	Online int `json:"online"`
	Total  int `json:"total"`
}

// InstanceStatus 是一个已绑定实例的状态。
type InstanceStatus struct {
	Key string `json:"key"`
	// State 为 online 或失败原因代码
	State     string    `json:"state"`
	CheckedAt time.Time `json:"checkedAt"`
	LatencyMs int64     `json:"latencyMs"`

	ServerName string         `json:"serverName,omitempty"`
	Version    string         `json:"version,omitempty"`
	OS         string         `json:"os,omitempty"`
	Arch       string         `json:"arch,omitempty"`
	BootTime   int64          `json:"bootTime,omitempty"`
	CPU        *float64       `json:"cpu,omitempty"`
	Memory     *InstanceUsage `json:"memory,omitempty"`
	Disk       *InstanceUsage `json:"disk,omitempty"`
	RxRate     *float64       `json:"rxRate,omitempty"`
	TxRate     *float64       `json:"txRate,omitempty"`
	// ErrorModules 为摘要中有错误项的模块 ID
	ErrorModules []string `json:"errorModules"`
	// Tunnels 为已启用的 EasyTier 与 Tailscale 实例
	Tunnels []InstanceTunnel `json:"tunnels"`
	// TunnelAccess 为各组网模块的读取结果：ok、forbidden（令牌没有读权限）或 error；对方未开启的模块不出现
	TunnelAccess map[string]string `json:"tunnelAccess"`
}

type instanceStatusResponse struct {
	Statuses []InstanceStatus `json:"statuses"`
}

// instanceError 携带可以展示给用户的状态代码。
type instanceError struct{ code string }

func (e *instanceError) Error() string { return "instance: " + e.code }

func instanceCode(err error) string {
	var ie *instanceError
	var dns *net.DNSError
	var cert *tls.CertificateVerificationError
	var unknown x509.UnknownAuthorityError
	var host x509.HostnameError
	var record tls.RecordHeaderError
	var ne net.Error
	switch {
	case errors.As(err, &ie):
		return ie.code
	case errors.As(err, &dns) && !dns.IsTimeout:
		return instDNS
	case errors.As(err, &cert), errors.As(err, &unknown), errors.As(err, &host), errors.As(err, &record):
		return instTLS
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
		return instTimeout
	case errors.Is(err, syscall.ECONNREFUSED):
		return instRefused
	}
	return instUnreachable
}

// instanceTarget 是一次拉取的目标，可比较，兼作缓存的有效性依据：地址或凭据改变后旧结果作废。
type instanceTarget struct {
	origin  string
	binding InstanceBinding
}

// instanceBase 取地址的协议与主机端口：路径可能是对方的安全入口，API 固定在根路径下，带有效令牌时不需要入口。
func instanceBase(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	host := strings.ToLower(u.Host)
	switch {
	case u.Scheme == "https":
		host = strings.TrimSuffix(host, ":443")
	case u.Scheme == "http":
		host = strings.TrimSuffix(host, ":80")
	}
	return u.Scheme + "://" + host
}

// checkInstanceAddr 在拨号层按解析后的 IP 检查目标，发出令牌之前就拒绝不安全的连接，域名改指向公网也无法绕过。
func checkInstanceAddr(t instanceTarget, address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return err
	}
	ip = ip.Unmap()
	// 链路本地地址含云厂商元数据服务
	if ip.IsLinkLocalUnicast() || ip.IsMulticast() || ip.IsUnspecified() {
		return &instanceError{instUnreachable}
	}
	if outbound.IsBlocked(ip) {
		return nil
	}
	if strings.HasPrefix(t.origin, "http://") || t.binding.SkipVerify {
		return &instanceError{instPublicInsecure}
	}
	if !t.binding.AllowPublic {
		return &instanceError{instPublic}
	}
	return nil
}

// instanceClient 是对一个实例的只读客户端，一次拉取内复用连接。
type instanceClient struct {
	target instanceTarget
	http   *http.Client
}

func newInstanceClient(t instanceTarget) *instanceClient {
	tr := &http.Transport{
		// 不使用环境变量中的代理：组网地址经代理无法到达，经代理时也无法检查真实目标
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if err := demo.Check(); err != nil {
				return nil, err
			}
			d := &net.Dialer{Timeout: 5 * time.Second, Resolver: resolver.Current(), Control: func(_, address string, _ syscall.RawConn) error {
				return checkInstanceAddr(t, address)
			}}
			return d.DialContext(ctx, network, addr)
		},
		// 跳过校验只在内网地址生效，见 checkInstanceAddr
		TLSClientConfig:        &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: t.binding.SkipVerify},
		TLSHandshakeTimeout:    5 * time.Second,
		MaxResponseHeaderBytes: 64 << 10,
	}
	return &instanceClient{target: t, http: &http.Client{
		Transport: tr,
		// 不跟随重定向，令牌只发给绑定的地址
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (c *instanceClient) close() { c.http.CloseIdleConnections() }

// get 请求一个固定的只读接口并解析到 out。
func (c *instanceClient) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.target.origin+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.target.binding.Token)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return &instanceError{instUnauthorized}
	case resp.StatusCode == http.StatusForbidden:
		return &instanceError{instForbidden}
	case resp.StatusCode >= 300 && resp.StatusCode < 400:
		return &instanceError{instRedirect}
	case resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json"):
		return &instanceError{instInvalid}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, instanceMaxBody+1))
	if err != nil {
		return err
	}
	if len(data) > instanceMaxBody || json.Unmarshal(data, out) != nil {
		return &instanceError{instInvalid}
	}
	return nil
}

// remoteStatus 只声明 /api/status 中会用到的字段。
type remoteStatus struct {
	Version    string `json:"version"`
	OS         string `json:"os"`
	Arch       string `json:"arch"`
	ServerName string `json:"serverName"`
	Modules    []struct {
		ID      string `json:"id"`
		Enabled bool   `json:"enabled"`
		Summary []struct {
			Level string `json:"level"`
		} `json:"summary"`
	} `json:"modules"`
	Host *struct {
		Hostname string `json:"hostname"`
		BootTime int64  `json:"bootTime"`
		CPU      struct {
			Usage *float64 `json:"usage"`
		} `json:"cpu"`
		Memory     *InstanceUsage `json:"memory"`
		Disk       *InstanceUsage `json:"disk"`
		Interfaces []struct {
			RxRate *float64 `json:"rxRate"`
			TxRate *float64 `json:"txRate"`
		} `json:"interfaces"`
	} `json:"host"`
}

// remoteTunnel 兼容 EasyTier（status）与 Tailscale（backendState）的状态字段。
type remoteTunnel struct {
	Name         string `json:"name"`
	Enable       bool   `json:"enable"`
	Status       string `json:"status"`
	BackendState string `json:"backendState"`
	Peers        []struct {
		Online bool `json:"online"`
	} `json:"peers"`
}

var moduleIDPattern = regexp.MustCompile(`^[a-z][a-z0-9]{0,31}$`)

// instanceText 去掉控制字符与双向文本控制符并截断，对方返回的文字只作为纯文本显示。
func instanceText(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
	if rs := []rune(s); len(rs) > instanceMaxText {
		s = string(rs[:instanceMaxText])
	}
	return s
}

func instanceUsage(u *InstanceUsage) *InstanceUsage {
	if u == nil || u.Total == 0 {
		return nil
	}
	return &InstanceUsage{Used: min(u.Used, u.Total), Total: u.Total}
}

// fill 把对方的状态整理为固定字段。
func (s *InstanceStatus) fill(r *remoteStatus) {
	s.ServerName, s.Version, s.OS, s.Arch = instanceText(r.ServerName), instanceText(r.Version), instanceText(r.OS), instanceText(r.Arch)
	for i, m := range r.Modules {
		if i >= instanceMaxModules {
			break
		}
		if !m.Enabled || !moduleIDPattern.MatchString(m.ID) {
			continue
		}
		for _, it := range m.Summary {
			if it.Level == "error" {
				s.ErrorModules = append(s.ErrorModules, m.ID)
				break
			}
		}
	}
	h := r.Host
	if h == nil {
		return
	}
	if s.ServerName == "" {
		s.ServerName = instanceText(h.Hostname)
	}
	s.BootTime = h.BootTime
	if h.CPU.Usage != nil {
		v := min(max(*h.CPU.Usage, 0), 100)
		s.CPU = &v
	}
	s.Memory, s.Disk = instanceUsage(h.Memory), instanceUsage(h.Disk)
	add := func(sum **float64, v *float64) {
		if v == nil || *v < 0 {
			return
		}
		if *sum == nil {
			*sum = new(float64)
		}
		// 对方返回的极大值相加会成为无穷大，无法编码为 JSON，按上限截断
		**sum = min(**sum+*v, instanceMaxRate)
	}
	for i, n := range h.Interfaces {
		if i >= instanceMaxNICs {
			break
		}
		add(&s.RxRate, n.RxRate)
		add(&s.TxRate, n.TxRate)
	}
}

// addTunnels 整理一个组网模块的实例，停用的不列出。
func (s *InstanceStatus) addTunnels(kind string, list []remoteTunnel) {
	for _, r := range list {
		if !r.Enable {
			continue
		}
		if len(s.Tunnels) >= instanceMaxTunnels {
			return
		}
		t := InstanceTunnel{Kind: kind, Name: instanceText(r.Name), State: "stopped", Total: len(r.Peers)}
		switch {
		case r.Status == "running" || r.BackendState == "Running":
			t.State = "running"
		case r.Status == "starting" || r.BackendState == "Starting":
			t.State = "starting"
		case r.BackendState == "NeedsLogin" || r.BackendState == "NeedsMachineAuth":
			t.State = "login"
		}
		if kind == "easytier" {
			// EasyTier 只列出已连上的节点
			t.Online = t.Total
		} else {
			for _, p := range r.Peers {
				if p.Online {
					t.Online++
				}
			}
		}
		s.Tunnels = append(s.Tunnels, t)
	}
}

// pullInstance 拉取一个实例的状态。denied 记录各组网模块因权限不足被拒绝的时间，由调用方在多次拉取之间保留，可为 nil。
func pullInstance(ctx context.Context, key string, t instanceTarget, denied map[string]time.Time) InstanceStatus {
	ctx, cancel := context.WithTimeout(ctx, instancePullTimeout)
	defer cancel()
	s := InstanceStatus{Key: key, ErrorModules: []string{}, Tunnels: []InstanceTunnel{}, TunnelAccess: map[string]string{}}
	c := newInstanceClient(t)
	defer c.close()
	start := time.Now()
	var r remoteStatus
	err := c.get(ctx, "/api/status", &r)
	s.CheckedAt = time.Now()
	if err == nil && (r.Version == "" || r.Modules == nil) {
		// 返回了 JSON，但不是 Gately 的状态
		err = &instanceError{instInvalid}
	}
	if err != nil {
		s.State = instanceCode(err)
		return s
	}
	s.LatencyMs = time.Since(start).Milliseconds()
	s.State = instOnline
	s.fill(&r)
	enabled := map[string]bool{}
	for _, m := range r.Modules {
		enabled[m.ID] = m.Enabled
	}
	for _, kind := range []string{"easytier", "tailscale"} {
		if !enabled[kind] {
			continue
		}
		if at, ok := denied[kind]; ok && time.Since(at) < tunnelDeniedTTL {
			s.TunnelAccess[kind] = tunnelsForbidden
			continue
		}
		var list []remoteTunnel
		switch err := c.get(ctx, "/api/"+kind+"/status", &list); {
		case err == nil:
			s.TunnelAccess[kind] = tunnelsOK
			s.addTunnels(kind, list)
		case instanceCode(err) == instForbidden:
			s.TunnelAccess[kind] = tunnelsForbidden
			if denied != nil {
				denied[kind] = time.Now()
			}
		default:
			s.TunnelAccess[kind] = tunnelsError
		}
	}
	return s
}

// instancePuller 缓存各实例的状态，并合并同一实例的并发拉取。没有人查看时不发起任何请求。
type instancePuller struct {
	mu      sync.Mutex
	entries map[string]*instanceEntry
	sem     chan struct{}
}

type instanceEntry struct {
	target instanceTarget
	// done 在拉取完成后关闭，此后 status 不再改变
	done   chan struct{}
	status InstanceStatus
	// denied 见 pullInstance；同一目标的拉取不会并发，沿用给下一次拉取时无需加锁
	denied map[string]time.Time
}

func newInstancePuller() *instancePuller {
	return &instancePuller{entries: map[string]*instanceEntry{}, sem: make(chan struct{}, instancePullLimit)}
}

func (e *instanceEntry) fresh(t instanceTarget) bool {
	if e.target != t {
		return false
	}
	select {
	case <-e.done:
		ttl := instanceCacheTTL
		if e.status.State == instUnauthorized || e.status.State == instForbidden {
			ttl = instanceDeniedTTL
		}
		return time.Since(e.status.CheckedAt) < ttl
	default:
		return true
	}
}

// pull 返回 targets 的状态，顺序与 keys 相同，并清掉已不存在的实例的缓存。
func (p *instancePuller) pull(ctx context.Context, keys []string, targets map[string]instanceTarget) ([]InstanceStatus, error) {
	entries := make([]*instanceEntry, len(keys))
	p.mu.Lock()
	for k := range p.entries {
		if _, ok := targets[k]; !ok {
			delete(p.entries, k)
		}
	}
	for i, k := range keys {
		e := p.entries[k]
		if e == nil || !e.fresh(targets[k]) {
			denied := map[string]time.Time{}
			// 目标相同且走到这里，说明上一次拉取已经完成
			if e != nil && e.target == targets[k] {
				denied = e.denied
			}
			e = &instanceEntry{target: targets[k], done: make(chan struct{}), denied: denied}
			p.entries[k] = e
			go func() {
				defer close(e.done)
				p.sem <- struct{}{}
				defer func() { <-p.sem }()
				// 结果由多个请求共用，不随其中一个请求取消
				e.status = pullInstance(context.Background(), k, e.target, e.denied)
			}()
		}
		entries[i] = e
	}
	p.mu.Unlock()
	out := make([]InstanceStatus, len(keys))
	for i, e := range entries {
		select {
		case <-e.done:
			out[i] = e.status
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return out, nil
}

// handleInstancesStatus 返回全部已绑定实例的状态。结果不含地址与令牌，只读账号也可查看。
func (a *App) handleInstancesStatus(w http.ResponseWriter, r *http.Request) {
	instancesMu.Lock()
	f, err := a.loadInstances()
	instancesMu.Unlock()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	var keys []string
	targets := map[string]instanceTarget{}
	for _, it := range f.Instances {
		if it.Binding != nil {
			keys = append(keys, it.Key)
			targets[it.Key] = instanceTarget{instanceBase(it.URL), *it.Binding}
		}
	}
	list, err := a.instances.pull(r.Context(), keys, targets)
	if err != nil {
		// 浏览器已断开
		return
	}
	httpx.OK(w, instanceStatusResponse{Statuses: list})
}

// instanceBindError 返回绑定失败时给管理员看的说明。
func instanceBindError(code string) string {
	switch code {
	case instUnauthorized:
		return "对方拒绝了这个令牌：令牌无效、已停用或已过期"
	case instForbidden:
		return "对方拒绝访问：令牌缺少“系统状态”读权限，或本机地址不在对方允许访问的范围内"
	case instTimeout:
		return "连接超时，请检查地址、端口与组网是否连通"
	case instRefused:
		return "对方拒绝连接，请检查端口与对方的监听地址"
	case instDNS:
		return "无法解析实例地址的域名"
	case instTLS:
		return "HTTPS 证书校验失败；自签证书的内网实例可以开启“跳过证书校验”"
	case instRedirect:
		return "对方返回了跳转，请填写 Gately 管理界面的直接地址"
	case instInvalid:
		return "该地址返回的内容不是 Gately 接口的响应"
	case instPublicInsecure:
		return "公网地址必须使用 HTTPS 并校验证书，否则令牌可能被截获"
	}
	return "无法连接到该实例"
}

// verifyInstanceBinding 检查令牌能读取状态且没有写权限。
func verifyInstanceBinding(ctx context.Context, t instanceTarget) (scopes []string, code string, err error) {
	ctx, cancel := context.WithTimeout(ctx, instancePullTimeout)
	defer cancel()
	c := newInstanceClient(t)
	defer c.close()
	var sess struct {
		Username string   `json:"username"`
		Scopes   []string `json:"scopes"`
	}
	if err := c.get(ctx, "/api/session", &sess); err != nil {
		code = instanceCode(err)
		return nil, code, errors.New(instanceBindError(code))
	}
	if !strings.HasPrefix(sess.Username, "api-token:") {
		// 登录会话的凭据也能放在 Authorization 头里，它带有账号的全部权限
		return nil, instInvalid, errors.New("请填写在对方“API 令牌”页创建的令牌")
	}
	if sess.Scopes == nil {
		// 旧版本不返回权限列表：请求一个只有全部写权限才能访问的不存在的路径，403 表示没有该权限
		var ignored any
		if err := c.get(ctx, "/api/gately-scope-check/config", &ignored); instanceCode(err) != instForbidden {
			return nil, instInvalid, errors.New("这个令牌有写权限，请在对方创建只读令牌后再绑定")
		}
	}
	for _, s := range sess.Scopes {
		if !strings.HasSuffix(s, ":"+apitoken.LevelRead) {
			return nil, instInvalid, errors.New("这个令牌有写权限，请在对方创建只读令牌后再绑定")
		}
	}
	var st remoteStatus
	if err := c.get(ctx, "/api/status", &st); err != nil {
		code = instanceCode(err)
		return nil, code, errors.New(instanceBindError(code))
	}
	if st.Version == "" || st.Modules == nil {
		return nil, instInvalid, errors.New(instanceBindError(instInvalid))
	}
	return sess.Scopes, "", nil
}

// instanceBindResult 是绑定成功的结果。
type instanceBindResult struct {
	// ScopesVerified 为 false 表示对方版本较旧、不返回令牌权限，只确认了令牌没有全部写权限
	ScopesVerified bool `json:"scopesVerified"`
}

// handleInstanceBind 校验令牌并保存绑定。校验期间不持锁，保存前再次确认条目与地址没有变化。
func (a *App) handleInstanceBind(w http.ResponseWriter, r *http.Request) {
	var req InstanceBinding
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	req.Token = strings.TrimSpace(req.Token)
	if req.Token == "" || len(req.Token) > 512 || strings.ContainsFunc(req.Token, func(c rune) bool { return c <= ' ' || c > '~' }) {
		httpx.Error(w, http.StatusBadRequest, "请填写有效的 API 令牌")
		return
	}
	key := r.PathValue("key")
	instancesMu.Lock()
	f, err := a.loadInstances()
	instancesMu.Unlock()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	it := f.find(key)
	if it == nil {
		httpx.Error(w, http.StatusNotFound, "实例不存在")
		return
	}
	target := instanceTarget{instanceBase(it.URL), req}
	scopes, code, err := verifyInstanceBinding(r.Context(), target)
	if err != nil {
		if code == instPublic {
			// 409 专用于需要管理员确认的公网地址，界面据此显示警告；此时令牌还没有发出
			httpx.Error(w, http.StatusConflict, "实例地址是公网地址，确认风险后才能绑定")
			return
		}
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	instancesMu.Lock()
	defer instancesMu.Unlock()
	if f, err = a.loadInstances(); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	it = f.find(key)
	if it == nil || instanceBase(it.URL) != target.origin {
		httpx.Error(w, http.StatusBadRequest, "实例地址已变化，请重新绑定")
		return
	}
	it.Binding = &req
	if err := a.store.Save(instancesName, f); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	a.sysLogs.Add(logbuf.LevelInfo, "system", fmt.Sprintf("已绑定实例“%s”，用于读取状态", it.Alias))
	httpx.OK(w, instanceBindResult{ScopesVerified: scopes != nil})
}

// handleInstanceUnbind 删除绑定与令牌，收藏本身保留。
func (a *App) handleInstanceUnbind(w http.ResponseWriter, r *http.Request) {
	instancesMu.Lock()
	defer instancesMu.Unlock()
	f, err := a.loadInstances()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	it := f.find(r.PathValue("key"))
	if it == nil {
		httpx.Error(w, http.StatusNotFound, "实例不存在")
		return
	}
	it.Binding = nil
	if err := a.store.Save(instancesName, f); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	httpx.OK(w, map[string]bool{"ok": true})
}

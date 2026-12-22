package frp

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/extracfg"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/module"
)

// 运行状态来自 frp 自带的 HTTP 接口（frps 控制台、frpc 管理接口，配置中都叫 webServer）：
// 用户填写了控制台（frps）或在附加配置里设置了 webServer.port（frpc）时直接使用；
// 否则 Gately 在本机回环地址的随机端口上开启它，用户名固定、密码每次运行随机生成，只写入权限 0600 的配置文件。
// frps 只有开启控制台时才统计代理的连接数与流量，所以没有控制台时也必须由 Gately 开启。

// statsAPI 是读取一个实例运行状态的 webServer 接口。
type statsAPI struct {
	// addr 为 host:port，监听所有地址时换成回环地址
	addr string
	user string
	pass string
	// tls 为 true 时 webServer 开启了 HTTPS（附加配置里设置了 webServer.tls.certFile）
	tls bool
}

// generatedAPIUser 是 Gately 生成的 webServer 用户名。
const generatedAPIUser = "gately"

// statusState 是读取运行状态所需的运行时数据，由模块的 mu 保护（connTracker 自带锁）。
type statusState struct {
	// apis 为 Gately 生成的 webServer，"frpc:<key>" / "frps:<key>" -> 接口；本次运行内保持不变，
	// 避免每次生成配置都换端口导致内容变化、实例被重启
	apis map[string]*statsAPI
	// conns 为各 frps 实例的用户连接统计，实例 key -> 统计；实例重启后保留，删除实例时清除
	conns map[string]*connTracker
}

func apiID(bin, key string) string { return bin + ":" + key }

// toml 返回写入配置开头的 webServer 设置。
func (a *statsAPI) toml() string {
	host, port, _ := net.SplitHostPort(a.addr)
	return fmt.Sprintf("webServer.addr = %s\nwebServer.port = %s\nwebServer.user = %s\nwebServer.password = %s\n",
		quote(host), port, quote(a.user), quote(a.pass))
}

// portFree 判断地址当前能否监听。
func portFree(addr string) bool {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

// generatedAPILocked 返回实例的生成接口，没有时新建；name 为实例名称，用作日志来源。实例未运行且端口已被其他程序占用时换一个端口，
// 否则 frp 会因为 webServer 监听失败而退出；实例运行中时端口由它自己占用，保持不变。调用方持有 mu。
func (m *Module) generatedAPILocked(bin, key, name string) *statsAPI {
	id := apiID(bin, key)
	a := m.apis[id]
	runs := m.clients
	if bin == binServer {
		runs = m.servers
	}
	running := false
	if rt := runs[key]; rt != nil {
		running = rt.sup.State().Running
	}
	if a != nil && (running || portFree(a.addr)) {
		return a
	}
	port, err := m.freeLoopbackPortLocked()
	if err != nil {
		// 取不到端口时沿用旧接口（可能仍可用），一次都没有时不开启，实例照常运行，只是看不到运行状态
		m.instLog(bin, key, name).Warnf("分配读取运行状态的本机端口失败: %v", err)
		return a
	}
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	a = &statsAPI{addr: net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), user: generatedAPIUser, pass: hex.EncodeToString(buf)}
	m.apis[id] = a
	return a
}

// freeLoopbackPortLocked 由系统分配一个回环地址上的空闲端口，避开其他实例已经使用的生成端口。调用方持有 mu。
func (m *Module) freeLoopbackPortLocked() (int, error) {
	used := map[string]bool{}
	for _, a := range m.apis {
		used[a.addr] = true
	}
	for i := 0; i < 8; i++ {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return 0, err
		}
		addr := ln.Addr().String()
		_ = ln.Close()
		if !used[addr] {
			return ln.Addr().(*net.TCPAddr).Port, nil
		}
	}
	return 0, errors.New("没有可用端口")
}

// extraWebServer 返回附加配置中的 webServer 表格。附加配置无效时 frp 实际不会使用它（生成配置时整体忽略），返回 nil。
func extraWebServer(extra string, reserved []string) map[string]any {
	em, err := extracfg.ParseTOML(extra)
	if err != nil || em == nil || extracfg.Check(em, reserved) != nil {
		return nil
	}
	v, _ := extracfg.Lookup(em, "webServer")
	tbl, _ := v.(map[string]any)
	return tbl
}

func wsString(ws map[string]any, path string) (string, bool) {
	v, ok := extracfg.Lookup(ws, path)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func wsInt(ws map[string]any, path string) int {
	v, _ := extracfg.Lookup(ws, path)
	switch n := v.(type) {
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}

func wsTLS(ws map[string]any) bool {
	s, _ := wsString(ws, "tls.certFile")
	return strings.TrimSpace(s) != ""
}

// dialHost 把 webServer 的监听地址换成 Gately 连接用的地址：留空与监听所有地址时连本机回环地址。
func dialHost(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "127.0.0.1"
	}
	if ip := net.ParseIP(addr); ip != nil && ip.IsUnspecified() {
		if ip.To4() == nil {
			return "::1"
		}
		return "127.0.0.1"
	}
	return addr
}

// clientAPI 返回 frpc 实例的管理接口。附加配置设置了 webServer.port 时使用用户的设置，否则使用 gen
// （附加配置单独改了地址、用户名或密码时，合并后以附加配置为准，这里同样以它为准）。gen 为 nil 时返回 nil。
func clientAPI(c *Client, gen *statsAPI) *statsAPI {
	ws := extraWebServer(c.ExtraConfig, c.reserved())
	if port := wsInt(ws, "port"); port > 0 {
		user, _ := wsString(ws, "user")
		pass, _ := wsString(ws, "password")
		addr, _ := wsString(ws, "addr")
		return &statsAPI{addr: net.JoinHostPort(dialHost(addr), strconv.Itoa(port)), user: user, pass: pass, tls: wsTLS(ws)}
	}
	if gen == nil {
		return nil
	}
	a := *gen
	if v, ok := wsString(ws, "user"); ok {
		a.user = v
	}
	if v, ok := wsString(ws, "password"); ok {
		a.pass = v
	}
	if v, ok := wsString(ws, "addr"); ok {
		_, port, _ := net.SplitHostPort(gen.addr)
		a.addr = net.JoinHostPort(dialHost(v), port)
	}
	a.tls = wsTLS(ws)
	return &a
}

// serverAPI 返回 frps 实例的控制台接口：填写了控制台端口时使用表单设置，否则使用 gen，gen 为 nil 时返回 nil。
func serverAPI(s *Server, gen *statsAPI) *statsAPI {
	ws := extraWebServer(s.ExtraConfig, s.reserved())
	if s.DashboardPort != 0 {
		return &statsAPI{addr: net.JoinHostPort(dialHost(s.DashboardAddr), strconv.Itoa(s.DashboardPort)),
			user: s.DashboardUser, pass: s.DashboardPwd, tls: wsTLS(ws)}
	}
	if gen == nil {
		return nil
	}
	a := *gen
	a.tls = wsTLS(ws)
	return &a
}

// clientAPIPrefixLocked 返回 frpc 配置需要插入的 webServer 设置；附加配置自行设置了端口时为空。调用方持有 mu。
func (m *Module) clientAPIPrefixLocked(c *Client) string {
	if wsInt(extraWebServer(c.ExtraConfig, c.reserved()), "port") > 0 {
		return ""
	}
	if a := m.generatedAPILocked(binClient, c.Key, c.Name); a != nil {
		return a.toml()
	}
	return ""
}

// serverAPIPrefixLocked 返回 frps 配置需要插入的 webServer 设置；填写了控制台端口时为空。调用方持有 mu。
func (m *Module) serverAPIPrefixLocked(s *Server) string {
	if s.DashboardPort != 0 {
		return ""
	}
	if a := m.generatedAPILocked(binServer, s.Key, s.Name); a != nil {
		return a.toml()
	}
	return ""
}

// trackerLocked 返回 frps 实例的用户连接统计，没有时新建。调用方持有 mu。
func (m *Module) trackerLocked(key string) *connTracker {
	t := m.conns[key]
	if t == nil {
		t = newConnTracker()
		m.conns[key] = t
	}
	return t
}

// forgetStatusLocked 清除已删除实例的生成接口与连接统计。调用方持有 mu。
func (m *Module) forgetStatusLocked(bin, key string) {
	delete(m.apis, apiID(bin, key))
	if bin == binServer {
		delete(m.conns, key)
	}
}

// 读取运行状态的 HTTP 客户端：只连接本机或用户自己填写的 webServer 地址，不走代理。
// 回环地址与本机网卡地址上的 HTTPS 是本机 frp 自己的证书（常为自签名），流量不离开本机，跳过证书校验；
// 其他地址照常校验，避免把 webServer 的用户名密码发给冒充的服务。
var (
	statusClient         = &http.Client{Transport: &http.Transport{Proxy: nil, MaxIdleConnsPerHost: 4, IdleConnTimeout: 30 * time.Second}}
	statusClientLoopback = &http.Client{Transport: &http.Transport{Proxy: nil, MaxIdleConnsPerHost: 4, IdleConnTimeout: 30 * time.Second,
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}} // #nosec G402 -- 仅用于本机地址上 frp 自己的 webServer
)

// isLocalIP 判断地址是否属于本机网卡，测试中可替换。
var isLocalIP = func(ip net.IP) bool {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.Equal(ip) {
			return true
		}
	}
	return false
}

// trustFrpCert 判断连接 host 上的 webServer 时能否跳过证书校验：回环地址与本机网卡地址上只可能是本机的 frp，
// 地址来自管理员填写的控制台或附加配置，接口另有 Basic 认证。域名与其他地址照常校验。
func trustFrpCert(host string) bool {
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || isLocalIP(ip)
}

// 单次读取的超时与响应大小上限。
const (
	statusTimeout  = 4 * time.Second
	maxStatusBytes = 8 << 20
)

// errStatusUnsupported 表示接口不存在（frp 版本较旧）。
var errStatusUnsupported = errors.New("unsupported")

// get 读取 webServer 的一个 JSON 接口。
func (a *statsAPI) get(ctx context.Context, path string, out any) error {
	scheme := "http"
	client := statusClient
	if a.tls {
		scheme = "https"
		host, _, _ := net.SplitHostPort(a.addr)
		if trustFrpCert(host) {
			client = statusClientLoopback
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, scheme+"://"+a.addr+path, nil)
	if err != nil {
		return err
	}
	if a.user != "" || a.pass != "" {
		req.SetBasicAuth(a.user, a.pass)
	}
	resp, err := client.Do(req)
	if err != nil {
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return errors.New("读取运行状态超时")
		}
		// 证书校验失败时说明原因（如自签名证书、证书与地址不符），否则界面只显示连接失败，看不出该改哪里
		var cve *tls.CertificateVerificationError
		if errors.As(err, &cve) {
			return fmt.Errorf("连接 %s 失败：证书校验未通过（%v）", a.addr, cve.Err)
		}
		return fmt.Errorf("连接 %s 失败", a.addr)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return errors.New("webServer 用户名或密码不正确")
	case resp.StatusCode == http.StatusNotFound:
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return errStatusUnsupported
	case resp.StatusCode != http.StatusOK:
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return fmt.Errorf("读取运行状态失败: HTTP %d", resp.StatusCode)
	}
	// 旧版 frp 没有的接口会落到控制台首页（HTML），解码失败按不支持处理
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxStatusBytes)).Decode(out); err != nil {
		return errStatusUnsupported
	}
	return nil
}

// ---- frps ----

// frpsServerInfo 是 frps /api/serverinfo 中本模块使用的部分。
type frpsServerInfo struct {
	Version         string           `json:"version"`
	TotalTrafficIn  int64            `json:"totalTrafficIn"`
	TotalTrafficOut int64            `json:"totalTrafficOut"`
	CurConns        int64            `json:"curConns"`
	ClientCounts    int64            `json:"clientCounts"`
	ProxyTypeCounts map[string]int64 `json:"proxyTypeCount"`
}

// frpsProxy 是 frps /api/proxy/{type} 返回的一个代理。
type frpsProxy struct {
	Name string `json:"name"`
	Conf struct {
		RemotePort    int      `json:"remotePort"`
		CustomDomains []string `json:"customDomains"`
		SubDomain     string   `json:"subdomain"`
	} `json:"conf"`
	User            string `json:"user"`
	ClientVersion   string `json:"clientVersion"`
	TodayTrafficIn  int64  `json:"todayTrafficIn"`
	TodayTrafficOut int64  `json:"todayTrafficOut"`
	CurConns        int64  `json:"curConns"`
	LastStartTime   string `json:"lastStartTime"`
	LastCloseTime   string `json:"lastCloseTime"`
	Status          string `json:"status"`
}

// frpsClient 是 frps /api/clients（frp 0.65 起）返回的一个客户端。
type frpsClient struct {
	User             string `json:"user"`
	ClientID         string `json:"clientID"`
	RunID            string `json:"runID"`
	Version          string `json:"version"`
	Hostname         string `json:"hostname"`
	ClientIP         string `json:"clientIP"`
	FirstConnectedAt int64  `json:"firstConnectedAt"`
	LastConnectedAt  int64  `json:"lastConnectedAt"`
	DisconnectedAt   int64  `json:"disconnectedAt"`
	Online           bool   `json:"online"`
}

// frpsProxyTypes 是逐类查询代理的类型，frps 只提供按类型列出的接口。
var frpsProxyTypes = []string{"tcp", "udp", "http", "https", "tcpmux", "stcp", "sudp", "xtcp"}

// ServerProxyStatus 是 frps 上一个代理的状态。
type ServerProxyStatus struct {
	Name string `json:"name"`
	Type string `json:"type"`
	// Status 为 online、offline；frps 中已没有、只剩连接统计的代理为空
	Status     string   `json:"status"`
	User       string   `json:"user,omitempty"`
	RemotePort int      `json:"remotePort,omitempty"`
	Domains    []string `json:"domains,omitempty"`
	// ClientVersion 为注册该代理的 frpc 版本
	ClientVersion   string `json:"clientVersion,omitempty"`
	CurConns        int64  `json:"curConns"`
	TodayTrafficIn  int64  `json:"todayTrafficIn"`
	TodayTrafficOut int64  `json:"todayTrafficOut"`
	// LastStartTime、LastCloseTime 为 frps 给出的时间文本（frps 本地时间，格式随 frp 版本）
	LastStartTime string          `json:"lastStartTime,omitempty"`
	LastCloseTime string          `json:"lastCloseTime,omitempty"`
	Conns         *ProxyConnStats `json:"conns,omitempty"`
}

// ServerClientStatus 是连接到 frps 的一个 frpc。
type ServerClientStatus struct {
	User             string `json:"user,omitempty"`
	ClientID         string `json:"clientId,omitempty"`
	RunID            string `json:"runId,omitempty"`
	Version          string `json:"version,omitempty"`
	Hostname         string `json:"hostname,omitempty"`
	ClientIP         string `json:"clientIp,omitempty"`
	Online           bool   `json:"online"`
	FirstConnectedAt int64  `json:"firstConnectedAt,omitempty"`
	LastConnectedAt  int64  `json:"lastConnectedAt,omitempty"`
	DisconnectedAt   int64  `json:"disconnectedAt,omitempty"`
}

// ServerSummary 是 frps 实例运行状态的概要，列表卡片使用。
type ServerSummary struct {
	Running bool   `json:"running"`
	Error   string `json:"error,omitempty"`
	Version string `json:"version,omitempty"`
	// Clients 为在线的 frpc 数量，Proxies 为在线代理数量，CurConns 为当前的用户连接数
	Clients         int64 `json:"clients"`
	Proxies         int64 `json:"proxies"`
	CurConns        int64 `json:"curConns"`
	TotalTrafficIn  int64 `json:"totalTrafficIn"`
	TotalTrafficOut int64 `json:"totalTrafficOut"`
}

// ServerStatus 是 GET /servers/{key}/status 的返回内容。
type ServerStatus struct {
	ServerSummary
	Proxies []ServerProxyStatus  `json:"proxyList"`
	Clients []ServerClientStatus `json:"clientList"`
	// ClientsSupported 为 false 表示 frps 版本较旧，没有客户端列表接口
	ClientsSupported bool `json:"clientsSupported"`
	// TimelineStart 为各代理 conns.minutes 第一分钟的 Unix 秒
	TimelineStart int64 `json:"timelineStart"`
}

// statusTarget 是读取一个实例状态所需的数据，在持锁时取出，释放锁后再发起请求。
type statusTarget struct {
	key     string
	name    string
	running bool
	err     string
	api     *statsAPI
	tracker *connTracker
}

// serverTargetLocked 取出 frps 实例的状态读取目标。只读取已有的生成接口，不新建。调用方持有 mu。
func (m *Module) serverTargetLocked(s *Server) statusTarget {
	st := stateOf(m.servers, s.Key)
	return statusTarget{key: s.Key, name: s.Name, running: st.State.Running, err: st.Error,
		api: serverAPI(s, m.apis[apiID(binServer, s.Key)]), tracker: m.conns[s.Key]}
}

func (m *Module) clientTargetLocked(c *Client) statusTarget {
	st := stateOf(m.clients, c.Key)
	return statusTarget{key: c.Key, name: c.Name, running: st.State.Running, err: st.Error,
		api: clientAPI(c, m.apis[apiID(binClient, c.Key)])}
}

// serverSummary 读取 frps 的概要（只请求 /api/serverinfo 一次）。
func serverSummary(ctx context.Context, t statusTarget) ServerSummary {
	sum := ServerSummary{Running: t.running}
	if !t.running {
		sum.Error = t.err
		return sum
	}
	if t.api == nil {
		sum.Error = "未开启读取运行状态的接口"
		return sum
	}
	var info frpsServerInfo
	if err := t.api.get(ctx, "/api/serverinfo", &info); err != nil {
		sum.Error = statusErr(err)
		return sum
	}
	sum.Version, sum.Clients, sum.CurConns = info.Version, info.ClientCounts, info.CurConns
	sum.TotalTrafficIn, sum.TotalTrafficOut = info.TotalTrafficIn, info.TotalTrafficOut
	for _, n := range info.ProxyTypeCounts {
		sum.Proxies += n
	}
	return sum
}

func statusErr(err error) string {
	if errors.Is(err, errStatusUnsupported) {
		return "frp 版本过旧，不支持读取运行状态"
	}
	return err.Error()
}

// serverStatus 读取 frps 的完整状态：概要、各类代理、客户端列表，并合并 Gately 统计的用户连接。
func serverStatus(ctx context.Context, t statusTarget) ServerStatus {
	out := ServerStatus{ServerSummary: serverSummary(ctx, t), Proxies: []ServerProxyStatus{}, Clients: []ServerClientStatus{}}
	var stats map[string]ProxyConnStats
	if t.tracker != nil {
		stats, out.TimelineStart = t.tracker.snapshot()
	} else {
		out.TimelineStart = (time.Now().Unix()/60 - connMinutes + 1) * 60
	}
	if out.Running && out.Error == "" {
		var (
			wg      sync.WaitGroup
			mu      sync.Mutex
			clients []frpsClient
			cliErr  error
		)
		lists := make([][]frpsProxy, len(frpsProxyTypes))
		for i, typ := range frpsProxyTypes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				var resp struct {
					Proxies []frpsProxy `json:"proxies"`
				}
				if err := t.api.get(ctx, "/api/proxy/"+typ, &resp); err == nil {
					mu.Lock()
					lists[i] = resp.Proxies
					mu.Unlock()
				}
			}()
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			cliErr = t.api.get(ctx, "/api/clients", &clients)
		}()
		wg.Wait()
		for i, list := range lists {
			for _, p := range list {
				out.Proxies = append(out.Proxies, proxyStatusOf(frpsProxyTypes[i], p))
			}
		}
		out.ClientsSupported = cliErr == nil
		for _, c := range clients {
			out.Clients = append(out.Clients, ServerClientStatus{User: c.User, ClientID: c.ClientID, RunID: c.RunID, Version: c.Version,
				Hostname: c.Hostname, ClientIP: c.ClientIP, Online: c.Online, FirstConnectedAt: c.FirstConnectedAt,
				LastConnectedAt: c.LastConnectedAt, DisconnectedAt: c.DisconnectedAt})
		}
		sort.SliceStable(out.Clients, func(i, j int) bool {
			if out.Clients[i].Online != out.Clients[j].Online {
				return out.Clients[i].Online
			}
			return out.Clients[i].LastConnectedAt > out.Clients[j].LastConnectedAt
		})
	}
	// 合并连接统计；frps 里已经没有的代理（已下线并被 frps 清理，或 frps 重启后还没重新注册）
	// 在最近一小时有连接时仍列出，便于查看刚才的来源
	seen := map[string]bool{}
	for i := range out.Proxies {
		p := &out.Proxies[i]
		seen[p.Name] = true
		if st, ok := stats[p.Name]; ok {
			p.Conns = &st
		}
	}
	now := time.Now()
	for name, st := range stats {
		if !seen[name] && now.Sub(st.Last) <= connProxyTTL {
			out.Proxies = append(out.Proxies, ServerProxyStatus{Name: name, Type: "tcp", Conns: &st})
		}
	}
	sort.SliceStable(out.Proxies, func(i, j int) bool {
		a, b := &out.Proxies[i], &out.Proxies[j]
		if (a.Status == "online") != (b.Status == "online") {
			return a.Status == "online"
		}
		return a.Name < b.Name
	})
	return out
}

// proxyStatusOf 把 frps 返回的代理转换为界面展示的状态。
func proxyStatusOf(typ string, p frpsProxy) ServerProxyStatus {
	v := ServerProxyStatus{Name: p.Name, Type: typ, Status: p.Status, User: p.User, ClientVersion: p.ClientVersion,
		CurConns: p.CurConns, TodayTrafficIn: p.TodayTrafficIn, TodayTrafficOut: p.TodayTrafficOut,
		LastStartTime: p.LastStartTime, LastCloseTime: p.LastCloseTime}
	if typ == "tcp" || typ == "udp" {
		v.RemotePort = p.Conf.RemotePort
	}
	v.Domains = append(v.Domains, p.Conf.CustomDomains...)
	if p.Conf.SubDomain != "" {
		v.Domains = append(v.Domains, p.Conf.SubDomain+".*")
	}
	return v
}

// ---- frpc ----

// ClientProxyStatus 是 frpc 上一个代理的运行状态（来自 frpc 的 /api/status）。
type ClientProxyStatus struct {
	Name string `json:"name"`
	Type string `json:"type"`
	// Status 为 frpc 报告的状态：running、start error、wait start、check failed、closed 等
	Status     string `json:"status"`
	Err        string `json:"err,omitempty"`
	LocalAddr  string `json:"localAddr,omitempty"`
	Plugin     string `json:"plugin,omitempty"`
	RemoteAddr string `json:"remoteAddr,omitempty"`
}

// ClientStatus 是一个 frpc 实例的运行状态。
type ClientStatus struct {
	Running bool                `json:"running"`
	Error   string              `json:"error,omitempty"`
	Proxies []ClientProxyStatus `json:"proxies"`
}

// clientStatus 读取 frpc 的代理状态。
func clientStatus(ctx context.Context, t statusTarget) ClientStatus {
	out := ClientStatus{Running: t.running, Proxies: []ClientProxyStatus{}}
	if !t.running {
		out.Error = t.err
		return out
	}
	if t.api == nil {
		out.Error = "未开启读取运行状态的接口"
		return out
	}
	var resp map[string][]struct {
		Name       string `json:"name"`
		Type       string `json:"type"`
		Status     string `json:"status"`
		Err        string `json:"err"`
		LocalAddr  string `json:"local_addr"`
		Plugin     string `json:"plugin"`
		RemoteAddr string `json:"remote_addr"`
	}
	if err := t.api.get(ctx, "/api/status", &resp); err != nil {
		out.Error = statusErr(err)
		return out
	}
	for _, list := range resp {
		for _, p := range list {
			out.Proxies = append(out.Proxies, ClientProxyStatus{Name: p.Name, Type: p.Type, Status: p.Status, Err: p.Err,
				LocalAddr: p.LocalAddr, Plugin: p.Plugin, RemoteAddr: p.RemoteAddr})
		}
	}
	sort.Slice(out.Proxies, func(i, j int) bool { return out.Proxies[i].Name < out.Proxies[j].Name })
	return out
}

// StatusView 是 GET /status 的返回内容：全部已启用实例的运行状态，实例 key -> 状态。
type StatusView struct {
	Clients map[string]ClientStatus  `json:"clients"`
	Servers map[string]ServerSummary `json:"servers"`
}

// registerStatus 注册运行状态接口。请求 frp 期间不持有模块锁。
func (m *Module) registerStatus(r module.Router) {
	r.HandleFunc("GET /status", func(w http.ResponseWriter, req *http.Request) {
		m.mu.Lock()
		var cts, sts []statusTarget
		for i := range m.cfg.Clients {
			if c := &m.cfg.Clients[i]; c.Enable {
				cts = append(cts, m.clientTargetLocked(c))
			}
		}
		for i := range m.cfg.Servers {
			if s := &m.cfg.Servers[i]; s.Enable {
				sts = append(sts, m.serverTargetLocked(s))
			}
		}
		m.mu.Unlock()
		ctx, cancel := context.WithTimeout(req.Context(), statusTimeout)
		defer cancel()
		out := StatusView{Clients: map[string]ClientStatus{}, Servers: map[string]ServerSummary{}}
		var wg sync.WaitGroup
		var mu sync.Mutex
		for _, t := range cts {
			wg.Add(1)
			go func() {
				defer wg.Done()
				v := clientStatus(ctx, t)
				mu.Lock()
				out.Clients[t.key] = v
				mu.Unlock()
			}()
		}
		for _, t := range sts {
			wg.Add(1)
			go func() {
				defer wg.Done()
				v := serverSummary(ctx, t)
				mu.Lock()
				out.Servers[t.key] = v
				mu.Unlock()
			}()
		}
		wg.Wait()
		httpx.OK(w, out)
	})
	r.HandleFunc("GET /servers/{key}/status", func(w http.ResponseWriter, req *http.Request) {
		m.mu.Lock()
		s := m.findServer(req.PathValue("key"))
		var t statusTarget
		if s != nil {
			t = m.serverTargetLocked(s)
		}
		m.mu.Unlock()
		if s == nil {
			httpx.Error(w, http.StatusNotFound, "实例不存在")
			return
		}
		ctx, cancel := context.WithTimeout(req.Context(), statusTimeout)
		defer cancel()
		httpx.OK(w, serverStatus(ctx, t))
	})
	module.DocOf(r, "GET /status", module.Doc{Summary: "读取全部已启用实例的运行状态（frpc 各代理状态与 frps 概要）", Resp: &StatusView{}})
	module.DocOf(r, "GET /servers/{key}/status", module.Doc{Summary: "读取 frps 实例的代理、客户端与用户连接来源", Resp: &ServerStatus{}})
}

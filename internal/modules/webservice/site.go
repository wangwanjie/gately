package webservice

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	proxyproto "github.com/pires/go-proxyproto"

	"github.com/wangwanjie/gately/internal/geoip"
	"github.com/wangwanjie/gately/internal/httpcompress"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/iplist"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/proxyx"
	"github.com/wangwanjie/gately/internal/resolver"
	"github.com/wangwanjie/gately/internal/webpage"
	"github.com/wangwanjie/gately/internal/webprobe"
)

// 访问被拦截的原因，按原因分别计数。
const (
	// blockBan 为来源地址已被封禁（认证失败自动封禁、入侵防护、手动封禁）
	blockBan = iota
	// blockIP 为 IP 名单（含路径规则的名单与引用的 IP 列表）拒绝
	blockIP
	// blockCountry 为国家过滤拒绝
	blockCountry
	// blockRateLimit 为限流拒绝（429）
	blockRateLimit
	// blockWAF 为 WAF 拦截
	blockWAF
	// blockASN 为 ASN 过滤拒绝
	blockASN
	// blockPreFilter 为请求快筛拒绝
	blockPreFilter
	blockKinds
)

// blockNames 为各拦截原因在接口与 Prometheus 指标中的名称。
var blockNames = [blockKinds]string{"ban", "ip", "country", "rateLimit", "waf", "asn", "preFilter"}

// SiteStats 是站点的请求统计。
type SiteStats struct {
	Requests atomic.Int64
	Active   atomic.Int64
	Errors   atomic.Int64
	// Blocked 为按原因分的拦截次数
	Blocked [blockKinds]atomic.Int64
}

// blocked 返回按原因分的拦截次数。
func (s *SiteStats) blocked() map[string]int64 {
	out := make(map[string]int64, blockKinds)
	for i := range s.Blocked {
		out[blockNames[i]] = s.Blocked[i].Load()
	}
	return out
}

// WAFProvider 提供按实例检查请求的中间件（由 WAF 模块实现）。
type WAFProvider interface {
	Middleware(key string, next http.Handler) http.Handler
}

// siteHandler 是一个站点编译后的处理器。
type siteHandler struct {
	site   Site
	ipList []netip.Prefix
	// ipDenyList 为优先拒绝名单中手填的 IP 与网段
	ipDenyList []netip.Prefix
	// knockLAN 为敲门准入额外视为局域网的网段（Site.KnockLANCIDRs）
	knockLAN []netip.Prefix
	stats    *SiteStats
	log      *logbuf.Logger
	auth     *authenticator
	handler  http.Handler
	// robotsFile 与 faviconFile 为站点自带的 robots.txt 与 favicon.ico 响应，未设置时为 nil
	robotsFile, faviconFile *siteFile
	// pipeline 为 WAF（可选）→ 跨域 → 认证 → 站点处理器
	pipeline http.Handler
	// inner 为不经过 WAF 的跨域 → 认证 → 站点处理器，带本实例管理员登录态的请求走这里（见 ServeHTTP）
	inner http.Handler
	pool  *pool
	// locations 为按路径前缀分流的子后端（最长前缀在前）
	locations []*locationHandler
	// hasDenyLocation 表示分路径规则中有拒绝访问的规则，没有时不为每个请求多做一次匹配
	hasDenyLocation bool
	// servesFiles 表示站点或某条分路径规则直接提供本机文件：文件系统可能不区分大小写，路径规则要按大小写变体再匹配
	servesFiles bool
	// hasPanelLocation、hasContentLocation 表示分路径规则中有显示导航面板、直接输出内容的规则
	hasPanelLocation, hasContentLocation bool
	// userRoutes 为按认证用户分流的后端，顺序与配置一致
	userRoutes []*userRouteHandler
	// fwd 为外部转发认证，未启用时为 nil
	fwd *forwardAuther
	// transports 为站点各反向代理使用的后端连接池及其连接设置（按创建顺序），
	// 站点被替换时新处理器据此沿用设置未变的连接池，旧站点表只关闭不再使用的连接池的空闲连接
	transports []keyedTransport
	// reuse 为构建期间可沿用的旧连接池（来自被替换的同 key 站点），按连接设置分组、按出现顺序取用；构建完成后清空
	reuse map[transportKey][]*http.Transport
	// shared 为同一站点表内各站点共用的连接池（按连接设置索引），构建期间有效、构建完成后清空：
	// 很多站点反代到同一后端时只保留一份空闲连接，避免每个站点各自囤积空闲连接（1000 个站点时内存成倍增长）
	shared  map[transportKey]*http.Transport
	limiter *rateLimiter
	cache   *respCache
	// uncached 为启用响应缓存时缓存内层的处理器，维护计划要求一律显示维护页时直接使用；未启用缓存时为 nil
	uncached http.Handler
	rewrites []compiledRewrite
	metrics  *siteMetrics
	// rules 为预编译的路径规则（最长前缀在前），countries 与 asns 为国家与 ASN 过滤集合，preFilter 为请求快筛
	rules     []compiledRule
	countries map[string]bool
	asns      map[uint32]bool
	preFilter *compiledPreFilter
	// listener 为所属监听的 key，deflt 表示这是监听的默认站点（处理未匹配任何站点域名的请求），供路径探测上报
	listener string
	deflt    bool
	// conns 记录进行中的请求与最近结束的长请求，供实时连接列表与断开使用
	conns *connTracker
	// errPage 为站点的错误页设置（样式与拦截后端错误），nil 表示默认样式且不拦截
	errPage *errorPager
}

// clientAddr 返回请求的客户端地址（PROXY 协议处理后的真实地址）。
func clientAddr(r *http.Request) netip.AddrPort {
	ap, _ := netip.ParseAddrPort(r.RemoteAddr)
	return netip.AddrPortFrom(ap.Addr().Unmap(), ap.Port())
}

// clientPortHeaders 为向后端传递访客源端口的请求头（#83）：X-Real-Port 与 X-Real-IP 成对，
// 是 nginx 常用的写法（proxy_set_header X-Real-Port $remote_port）；X-Forwarded-For-Port 与 X-Forwarded-For 成对。
// 两者取值相同，后端按自己的约定读取其一。X-Forwarded-Port 表示访客访问的端口（本层的监听端口；
// 采信可信代理的 X-Forwarded-Host 时为访客最初访问的端口，见 trustedForwardedPort），与它们不同。
var clientPortHeaders = []string{"X-Real-Port", "X-Forwarded-For-Port"}

// forwardedHeaders 是表示访客来源与访问方式的请求头，只应由 Gately 写入。
var forwardedHeaders = []string{
	"X-Real-Ip", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Forwarded-Port",
	"X-Forwarded-Ssl", "X-Forwarded-Scheme", "X-Forwarded-Server", "Forwarded",
}

// stripForwardedHeaders 删除访客自带的来源类请求头，连同 X_Forwarded_For 等写法变体：
// 部分后端（PHP、WSGI、CGI 一类）把 - 与 _ 映射为同一个变量，访客自带的变体会冒充或覆盖 Gately 写入的值。
func stripForwardedHeaders(h http.Header) {
	for _, k := range forwardedHeaders {
		delHeaderVariants(h, k)
	}
}

// stripClientPort 删除源端口头，连同 X_Real_Port 等写法变体：部分后端把 - 与 _ 映射为同一个变量，
// 访客自带的变体同样可能被当成源端口。
func stripClientPort(h http.Header) {
	for _, k := range clientPortHeaders {
		delHeaderVariants(h, k)
	}
}

// setClientPort 写入访客源端口。端口未知（为 0）时不写：从可信代理的请求头取得访客地址，
// 而代理没有通过端口头告知源端口时就是这种情况（见 realIPSource.apply），这时写任何值都不是访客的真实端口。
// 调用前应已用 stripClientPort 删除访客自带的同名头。
func setClientPort(h http.Header, ap netip.AddrPort) {
	if ap.Port() == 0 {
		return
	}
	port := strconv.Itoa(int(ap.Port()))
	for _, k := range clientPortHeaders {
		h.Set(k, port)
	}
}

// reqLog 返回附带本次请求结构化字段（客户端 IP、国家/ASN、域名、站点、方法、路径）的写入器，日志页可按这些字段过滤。
func (h *siteHandler) reqLog(r *http.Request) *logbuf.Logger {
	// 地址无效（例如经 unix socket 进入）时 String() 会得到 "invalid IP"，留空让 With 忽略该字段
	ip, country, asn := "", "", ""
	if a := clientAddr(r).Addr(); a.IsValid() {
		ip = a.String()
		var res geoip.ASNResult
		country, res = clientGeo(r, a)
		asn = res.Label()
	}
	fields := logbuf.Fields{
		logbuf.FieldIP:      ip,
		logbuf.FieldCountry: country,
		logbuf.FieldASN:     asn,
		logbuf.FieldHost:    hostOnly(r.Host),
		logbuf.FieldSite:    h.site.Name,
		logbuf.FieldMethod:  r.Method,
		logbuf.FieldPath:    r.URL.Path,
		// 同一请求的访问日志、后端错误、WAF 命中与入侵防护记录使用同一个关联 ID
		logbuf.FieldRID: logbuf.RIDFrom(r.Context()),
	}
	if h.auth != nil {
		h.auth.logHeaders.appendTo(r, fields)
	}
	return h.log.With(fields)
}

func newSiteHandler(s Site, log *logbuf.Logger, auth *authenticator, waf WAFProvider) (*siteHandler, error) {
	return buildSiteHandler(s, log, auth, waf, nil)
}

// buildSiteHandler 编译站点。old 为被替换的同 key 站点处理器（热更新时），可为 nil：
// 非 nil 时直接沿用它的请求统计、分钟曲线与连接登记表，不再先分配新的再丢弃；
// 连接设置未变的后端沿用它的连接池，已建立的空闲后端连接继续复用。后端转发统计由 inherit 按地址对应沿用。
func buildSiteHandler(s Site, log *logbuf.Logger, auth *authenticator, waf WAFProvider, old *siteHandler) (*siteHandler, error) {
	return buildSiteHandlerShared(s, log, auth, waf, old, nil)
}

// buildSiteHandlerShared 同 buildSiteHandler，shared 为站点表内共用的连接池索引（见 siteHandler.shared），可为 nil。
func buildSiteHandlerShared(s Site, log *logbuf.Logger, auth *authenticator, waf WAFProvider, old *siteHandler,
	shared map[transportKey]*http.Transport) (*siteHandler, error) {
	h := &siteHandler{site: s, log: log, auth: auth, shared: shared}
	if old != nil {
		h.stats, h.metrics, h.conns = old.stats, old.metrics, old.conns
		h.reuse = old.transportsByKey()
	} else {
		h.stats, h.metrics, h.conns = &SiteStats{}, newSiteMetrics(), newConnTracker()
	}
	// 构建结束（成功或失败）后不再需要旧连接池的索引，避免一直引用
	defer func() {
		h.reuse = nil
		h.shared = nil
	}()
	// 断开连接的站点在 ServeHTTP 中直接断开，其余设置都不生效（保存时也不校验），不再编译重写、名单等规则；
	// 保留一个只会断开的处理器，以防其他调用路径意外写出响应
	if s.Type == TypeClose {
		h.handler = http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			panic(http.ErrAbortHandler)
		})
		h.pipeline = h.handler
		h.inner = h.handler
		return h, nil
	}
	if auth != nil {
		h.errPage = newErrorPager(s, auth.errPages)
	}
	var err error
	if h.rewrites, err = compileRewrites(s.Rewrites); err != nil {
		return nil, err
	}
	if s.RateLimit.siteActive() || s.RateLimit.rulesActive() {
		h.limiter = newRateLimiter(s.RateLimit)
	}
	if h.ipList, err = parsePrefixes(s.IPList); err != nil {
		return nil, err
	}
	if h.ipDenyList, err = parsePrefixes(s.IPDenyList); err != nil {
		return nil, err
	}
	if h.knockLAN, err = parsePrefixes(s.KnockLANCIDRs); err != nil {
		return nil, err
	}
	h.servesFiles = s.Type == TypeStatic || slices.ContainsFunc(s.Locations, func(l Location) bool { return l.Deny == "" && l.Action == TypeStatic })
	if h.rules, err = compileRules(s.Rules); err != nil {
		return nil, err
	}
	h.countries = map[string]bool{}
	for _, c := range s.Countries {
		h.countries[strings.ToUpper(c)] = true
	}
	h.asns = map[uint32]bool{}
	for _, n := range s.ASNs {
		h.asns[n] = true
	}
	h.preFilter = compilePreFilter(s.PreFilter)
	if s.ForwardAuth.URL != "" {
		h.fwd = newForwardAuther(s.ForwardAuth)
	}
	switch s.Type {
	case TypeProxy:
		if h.pool, err = newPool(s, log); err != nil {
			return nil, err
		}
		h.handler = h.newProxy(s, h.pool, "")
	case TypeRedirect:
		h.handler = h.newRedirect(s)
	case TypeStatic:
		h.handler = h.newStatic(s)
	case TypePanel:
		h.handler = h.newPanel(s, "")
	case TypeText:
		h.handler = h.newText(s)
	}
	// 分路径规则先于站点自身的处理方式匹配：命中的路径按规则处理，其余路径（含静态站点的单页应用回退）仍由站点类型决定（#216、#237）
	if len(s.Locations) > 0 {
		if err := h.buildLocations(); err != nil {
			return nil, err
		}
		h.handler = h.dispatchLocations(h.locations, h.handler)
	}
	// 按用户分流：命中规则的用户反向代理到规则的后端，其余请求交给上面按站点类型建好的处理器（#79）
	if len(s.UserRoutes) > 0 {
		if err := h.buildUserRoutes(); err != nil {
			return nil, err
		}
		h.handler = h.dispatchUserRoutes(h.handler)
	}
	// 响应缓存只用于反向代理站点，包在按用户分流外层，缓存键带所选的用户路由
	if s.Type == TypeProxy && s.Cache.Enable {
		h.cache = newRespCache(s.Cache)
		h.cache.gatelyCookie = gatelyCookieMatcher(s, auth)
		h.uncached = h.handler
		h.handler = h.bypassCacheForContent(h.cache.wrap(h.handler))
	}
	// 重定向没有响应体，无需压缩；重定向站点配置了按用户分流或分路径规则时，分流到的后端响应仍可压缩
	if s.Compress && (s.Type != TypeRedirect || len(s.UserRoutes) > 0 || len(s.Locations) > 0) {
		h.handler = httpcompress.Handler(h.handler)
	}
	h.robotsFile, h.faviconFile = compileSiteFiles(&s)
	h.pipeline = http.HandlerFunc(h.serveInner)
	h.inner = h.pipeline
	// WAF 放在认证之前，登录页同样受保护
	if s.WAF != "" && waf != nil {
		h.pipeline = waf.Middleware(s.WAF, h.pipeline)
	}
	return h, nil
}

// newRedirect 返回重定向处理器，站点类型与分路径规则（#237）共用。
func (h *siteHandler) newRedirect(s Site) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 目标中的 {host}、{path}、{1}、{STUN_规则名_PORT} 等变量按本次请求替换，见 redirectvars.go
		to, err := redirectTarget(&s, r)
		if errors.Is(err, errBadHost) {
			writeErrorPage(h.errPage, w, r, http.StatusBadRequest, "请求无效", "请求的域名不合法")
			return
		}
		if err != nil {
			// 引用的 STUN 规则暂无公网地址，或变量展开后缺少主机，跳到半成品地址没有意义。
			// 原因（含规则名）只写日志，不展示给访客
			h.reqLog(r).Warnf("重定向目标暂不可用: %v", err)
			writeErrorPage(h.errPage, w, r, http.StatusServiceUnavailable, "重定向目标暂不可用", "跳转地址暂时无法确定，请稍后重试。")
			return
		}
		applyHeaders(w.Header(), s.ResponseHeaders)
		http.Redirect(w, r, to, s.RedirectCode)
	})
}

// newText 返回固定文本处理器，站点类型与分路径规则（#237）共用。
func (h *siteHandler) newText(s Site) http.Handler {
	escape := textEscaper(s.ContentType)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 正文与响应头中的变量按本次请求展开（{host}、{1}、{path}、{ClientIP} 等），见 redirectvars.go
		body, err := expandRequestVars(&s, r, s.Text, escape)
		if errors.Is(err, errBadHost) {
			writeErrorPage(h.errPage, w, r, http.StatusBadRequest, "请求无效", "请求的域名不合法")
			return
		}
		if err != nil {
			h.reqLog(r).Warnf("固定文本暂不可用: %v", err)
			writeErrorPage(h.errPage, w, r, http.StatusServiceUnavailable, "内容暂不可用", "页面内容暂时无法确定，请稍后重试。")
			return
		}
		applyHeadersVars(w.Header(), s.ResponseHeaders, &s, r)
		w.Header().Set("Content-Type", s.ContentType)
		w.WriteHeader(s.StatusCode)
		_, _ = w.Write([]byte(body))
	})
}

type ctxKeyUpstream struct{}

// upstreamBody 统计后端响应体的字节数。
type upstreamBody struct {
	io.ReadCloser
	st *upstreamStats
}

func (b *upstreamBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		b.st.bytes.Add(int64(n))
		b.st.rate.add(time.Now().Unix(), 0, int64(n))
	}
	return n, err
}

// upstreamReqBody 统计发给后端的请求体字节数，计入当前后端的秒级上行速率。
// 由 Transport 的写协程读取，后端选择用原子量读取（换后端重试时请求体还没读过，不会记错后端）。
type upstreamReqBody struct {
	io.ReadCloser
	att *proxyAttempt
}

func (b *upstreamReqBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		if up := b.att.current(); up != nil {
			up.stats.rate.addUp(time.Now().Unix(), int64(n))
		}
	}
	return n, err
}

// pools 返回站点的全部后端组：站点后端、自带后端的分路径规则、按用户分流规则，顺序固定，同一组只出现一次。
func (h *siteHandler) pools() []*pool {
	var out []*pool
	if h.pool != nil {
		out = append(out, h.pool)
	}
	for _, l := range h.locations {
		if l.pool != nil {
			out = append(out, l.pool)
		}
	}
	for _, u := range h.userRoutes {
		out = append(out, u.pool)
	}
	return out
}

// upstreamStatus 返回站点全部后端组的状态（含分路径与按用户分流的后端），非代理站点为空。
func (h *siteHandler) upstreamStatus() []UpstreamStatus {
	var out []UpstreamStatus
	for _, p := range h.pools() {
		out = append(out, p.status()...)
	}
	return out
}

// startBackground 启动站点的后台任务（主动健康检查）。
func (h *siteHandler) startBackground(ctx context.Context) {
	if h.pool != nil {
		h.pool.startChecks(ctx)
	}
	for _, l := range h.locations {
		if l.pool != nil {
			l.pool.startChecks(ctx)
		}
	}
	for _, u := range h.userRoutes {
		u.pool.startChecks(ctx)
	}
}

// transportKey 为决定一个后端连接池行为的全部设置（见 newTransport）：两次构建中这些设置相同的后端可以沿用同一个连接池。
// 拨号目标由 scheme 与 host 决定；h2c 为实际生效的明文 HTTP/2（协议升级另备的 HTTP/1.1 连接池为 false）。
type transportKey struct {
	scheme, host string
	timeouts     BackendTimeouts
	insecure     bool
	sendProxy    bool
	disableKA    bool
	h2c          bool
	// proxy 为站点配置的后端代理设置（原样，update 在拨号时才解析）
	proxy string
}

// keyedTransport 是一个后端连接池与它的连接设置。
type keyedTransport struct {
	key transportKey
	tr  *http.Transport
}

func newTransportKey(s Site, up *upstream) transportKey {
	return transportKey{
		scheme: up.url.Scheme, host: up.url.Host, timeouts: s.Timeouts, insecure: s.InsecureSkipVerify,
		sendProxy: s.SendProxyProtocol, disableKA: s.DisableKeepAlives, h2c: s.UpstreamH2C && up.url.Scheme == "http",
		proxy: s.UpstreamProxy,
	}
}

// transportFor 返回后端 up 使用的连接池：站点表内已有同一连接设置的连接池时共用；
// 否则有可沿用的旧连接池时取出（同一设置出现多次时按顺序一一对应），再否则新建。
// 连接设置（transportKey）包含拨号地址、TLS、超时、PROXY 协议等全部影响连接的选项，设置相同的后端共用连接池不会串用连接；
// 开启“使用访问域名作为 SNI”时 Transport 按请求 URL 的主机名（访问域名）分别维护连接，同样安全。
func (h *siteHandler) transportFor(s Site, up *upstream) *http.Transport {
	k := newTransportKey(s, up)
	tr := h.shared[k]
	if tr == nil {
		if list := h.reuse[k]; len(list) > 0 {
			tr = list[0]
			h.reuse[k] = list[1:]
		} else {
			tr = newTransport(s, up)
		}
		if h.shared != nil {
			h.shared[k] = tr
		}
	}
	// 同一站点内同一连接池只登记一次，热更新时按出现顺序沿用
	for _, kt := range h.transports {
		if kt.tr == tr {
			return tr
		}
	}
	h.transports = append(h.transports, keyedTransport{key: k, tr: tr})
	return tr
}

// transportsByKey 按连接设置分组返回站点的连接池，供替换它的新处理器沿用。返回新建的表，不修改 h。
func (h *siteHandler) transportsByKey() map[transportKey][]*http.Transport {
	if len(h.transports) == 0 {
		return nil
	}
	out := map[transportKey][]*http.Transport{}
	for _, kt := range h.transports {
		out[kt.key] = append(out[kt.key], kt.tr)
	}
	return out
}

// closeIdle 关闭站点各反向代理的空闲后端连接。
func (h *siteHandler) closeIdle() {
	h.closeIdleExcept(nil)
}

// closeIdleExcept 关闭站点各反向代理的空闲后端连接；keep 中的连接池仍被新站点表使用，跳过。
func (h *siteHandler) closeIdleExcept(keep map[*http.Transport]bool) {
	for _, kt := range h.transports {
		if !keep[kt.tr] {
			kt.tr.CloseIdleConnections()
		}
	}
}

// inherit 在热更新站点时沿用旧处理器的后端转发统计，避免修改配置后累计数与速率清零。
// 请求统计、分钟曲线与连接登记表已在 buildSiteHandler 中直接沿用。
func (h *siteHandler) inherit(old *siteHandler) {
	// 同一分流下地址相同的后端沿用转发统计，修改其他设置后累计数与速率不清零。
	// 同一组里同一地址写了多次（如一条普通、一条备用）时按出现顺序一一对应，不合并成一份统计
	key := func(p *pool, u *upstream, seen map[string]int) string {
		k := p.scope + "\x00" + p.match + "\x00" + u.url.String()
		seen[k]++
		return k + "\x00" + strconv.Itoa(seen[k])
	}
	prev := map[string]*upstreamStats{}
	seen := map[string]int{}
	for _, p := range old.pools() {
		for _, u := range p.ups {
			prev[key(p, u, seen)] = u.stats
		}
	}
	seen = map[string]int{}
	for _, p := range h.pools() {
		for _, u := range p.ups {
			if st := prev[key(p, u, seen)]; st != nil {
				u.stats = st
			}
		}
	}
	// 由 Gately 直接处理的分路径规则同样沿用统计：前缀与处理方式都没变才算同一条
	for _, l := range h.locations {
		for _, o := range old.locations {
			if l.stats != nil && o.stats != nil && o.prefix == l.prefix && o.deny == l.deny && o.action == l.action {
				l.stats = o.stats
				break
			}
		}
	}
}

// proxyFlushInterval 为反向代理转发带 Content-Length 的响应时的刷新间隔。
//
// 标准库对 text/event-stream 与长度未知（分块传输、gRPC、HTTP/1.0 读到关闭为止）的响应总是写一块刷一块，
// 不受这里影响；协议升级（WebSocket）后是双向直接拷贝，也不经过刷新逻辑。这里只决定定长响应：
//   - 原先的 -1 让每个定长响应都立即起一个协程单独刷出响应头，之后每次写出都再刷一次，
//     小响应因此多出两次系统调用和若干分配（剖析中约占代理路径 12% 的 CPU），响应头和响应体也被拆成两个 TCP 段；
//   - 取 0 最省，但带 Content-Length 又先发响应头、再慢慢吐出响应体的后端（进度输出、慢速生成的下载），
//     访客要等写满缓冲（约 4 KB）或响应结束才能看到内容；
//   - 取 100 毫秒：在 100 毫秒内完成的响应只多一个定时器，不额外刷新，与 0 基本相同；
//     慢速吐出的定长响应最多晚 100 毫秒送达（响应头同样在 100 毫秒内送出）。
const proxyFlushInterval = 100 * time.Millisecond

// proxyBufferPool 复用反向代理的拷贝缓冲区，避免每个请求分配 32 KB 带来的 GC 压力。
type proxyBufferPool struct{ p sync.Pool }

func (b *proxyBufferPool) Get() []byte {
	if v, ok := b.p.Get().(*[]byte); ok {
		return *v
	}
	return make([]byte, 32*1024)
}

func (b *proxyBufferPool) Put(buf []byte) {
	if cap(buf) < 32*1024 {
		return
	}
	buf = buf[:32*1024]
	b.p.Put(&buf)
}

var sharedBufferPool = &proxyBufferPool{}

// sharedSessionCache 缓存到 HTTPS 后端的 TLS 会话，新连接可以复用会话，省去完整握手。
var sharedSessionCache = tls.NewLRUClientSessionCache(512)

// newTransport 为一个后端创建连接池。每个后端独立一个 Transport：
// 开启“使用访问域名作为 SNI”时请求 URL 的主机名会换成访问域名，独立的连接池保证连接不会被串用到别的后端。
func newTransport(s Site, up *upstream) *http.Transport {
	dialer := &net.Dialer{Timeout: s.Timeouts.connect(), KeepAlive: 30 * time.Second}
	// 实际拨号地址始终是后端配置的地址，与请求 URL 中的主机名无关
	target := up.url.Host
	if up.url.Port() == "" {
		port := "80"
		if up.url.Scheme == "https" {
			port = "443"
		}
		target = net.JoinHostPort(up.url.Hostname(), port)
	}
	tr := &http.Transport{
		Proxy:             nil,
		TLSClientConfig:   &tls.Config{InsecureSkipVerify: s.InsecureSkipVerify, ClientSessionCache: sharedSessionCache},
		ForceAttemptHTTP2: !s.SendProxyProtocol,
		// 本机后端的并发可能很高，空闲连接上限放宽到与 nginx keepalive 常用值相当，减少突发时的重复建连
		MaxIdleConnsPerHost: 256,
		IdleConnTimeout:     90 * time.Second,
		// TLS 握手单独计时（拨号超时不含握手），避免卡在握手的后端无限占用连接
		TLSHandshakeTimeout: s.Timeouts.tlsHandshake(),
		// 0 表示不限；只限制请求发完到收到响应头之间的等待
		ResponseHeaderTimeout: s.Timeouts.responseHeader(),
		// 发送 PROXY 头时每个连接只对应一个客户端，必须禁用连接复用
		DisableKeepAlives: s.DisableKeepAlives || s.SendProxyProtocol,
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			// 每次拨号取带当前解析器的副本：后端写域名时会解析，避免与保存 DNS 设置竞争
			var c net.Conn
			var err error
			if u, _ := proxyx.Resolve(s.UpstreamProxy); u != nil {
				// 经代理建连：拨号超时与直连一致；代理解析域名，目标地址仍是后端配置的地址
				c, err = proxyx.DialUpstream(ctx, s.UpstreamProxy, target, s.Timeouts.connect())
			} else {
				c, err = resolver.Dialer(dialer).DialContext(ctx, network, target)
			}
			if err != nil || !s.SendProxyProtocol {
				return c, err
			}
			var src netip.AddrPort
			if att := attemptFrom(ctx); att != nil {
				src = att.clientAP
			}
			if !src.IsValid() {
				return c, nil
			}
			header := proxyproto.HeaderProxyFromAddrs(2, net.TCPAddrFromAddrPort(src), c.LocalAddr())
			if _, err := header.WriteTo(c); err != nil {
				c.Close()
				return nil, err
			}
			return c, nil
		},
	}
	if s.UpstreamH2C && up.url.Scheme == "http" {
		// 明文 HTTP/2：只对 http:// 后端生效；Protocols 不含 HTTP1 时 Transport 对 http:// 直接发 h2c 连接前言。
		// 同一后端的全部请求复用一条 h2c 连接多路并发，DisableKeepAlives 时每个请求仍独占一条连接
		var p http.Protocols
		p.SetUnencryptedHTTP2(true)
		tr.Protocols = &p
	}
	return tr
}

// upstreamRoundTripper 按请求选中的后端使用对应的连接池；与后端建连失败时换下一个后端重试（见 proxyAttempt）。
type upstreamRoundTripper struct {
	trs map[*upstream]*http.Transport
	// h1 为开启明文 HTTP/2 的后端另备的 HTTP/1.1 连接池：协议升级（WebSocket）只能走 HTTP/1.1，
	// h2 Transport 遇到 Upgrade 请求直接报错，访客会收到 502
	h1   map[*upstream]*http.Transport
	pool *pool
	// target 把请求改写为发往指定后端（去路径前缀、URL、Host 与 SNI），重试换后端时使用
	target func(pr *httputil.ProxyRequest, up *upstream)
	log    func(r *http.Request) *logbuf.Logger
	// site 为站点 key，发往本实例管理后台的请求据此说明访问路径
	site string
	// forwardAdmin 为站点的转发后台 Cookie 设置，见 Site.ForwardAdminCookies
	forwardAdmin bool
	// proxy 为站点的后端代理设置，决定后端地址指向哪台机器，归还后台 Cookie 时据此区分后端
	proxy string
	// cors 表示站点开启了跨域许可，其他来源的页面发起的请求不归还后台 Cookie
	cors bool
}

func (rt *upstreamRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	att := attemptFrom(req.Context())
	if att == nil {
		return nil, errors.New("缺少后端选择")
	}
	out := req
	var body *retryBody
	if req.Body != nil && req.Body != http.NoBody && len(rt.pool.ups) > 1 {
		// 失败时 Transport 会关闭请求体，重试需要它保持可读；读过的请求体不能重发，此时不再重试。
		// 访客请求体最终由 net/http 在请求结束时关闭
		body = &retryBody{ReadCloser: req.Body}
		out = shallowRequest(req)
		out.Body = body
	}
	if out.Body != nil && out.Body != http.NoBody {
		// 统计发给后端的请求体字节数（后端的上行速率），换后端重试时记到当时使用的后端
		if out == req {
			out = shallowRequest(req)
		}
		out.Body = &upstreamReqBody{ReadCloser: out.Body, att: att}
	}
	// 剥离后台 Cookie 会改写请求头，换后端重试时从原始 Cookie 重新判断，否则首个后端连不上时下一个后端收不到会话
	var cookies []string
	if len(rt.pool.ups) > 1 && !rt.forwardAdmin {
		cookies = slices.Clone(out.Header["Cookie"])
	}
	for {
		up := att.current()
		tr := rt.trs[up]
		if h1 := rt.h1[up]; h1 != nil && out.Header.Get("Upgrade") != "" {
			tr = h1
		}
		// 后台登录 Cookie 只交给本实例的管理后台，按实际发往的后端判断（换后端重试时重新判断）；
		// 发往管理后台（或本实例的另一个 Web 服务监听器）时附带访问路径（经过的监听与站点），管理界面据此识别保存会不会影响当前访问
		rule := returnRule{in: att.in, up: up.url, proxy: rt.proxy, cors: rt.cors}
		dest := stripAdminCookies(out, rule, rt.forwardAdmin)
		markAdminHop(out, dest, up.url, rt.site, att)
		resp, err := tr.RoundTrip(out)
		if err == nil && !rt.forwardAdmin {
			// 后端的响应签发了本实例的后台 Cookie 时写入归还凭证，之后只对这个后端转发它（见 admincookieret.go）
			issueAdminReturns(resp, out, rule)
		}
		if err == nil || !dialFailed(err) || req.Context().Err() != nil || (body != nil && body.read.Load()) {
			return resp, err
		}
		next := att.next()
		if next == nil {
			return resp, err
		}
		rt.pool.fail(up, err)
		logf := rt.log(att.in).Warnf
		if rt.pool.maintained(up) != nil {
			// 计划维护中的后端连不上是预期内的
			logf = rt.log(att.in).Debugf
		}
		logf("%s %s%s 连接后端 %s 失败（%v），改用 %s", req.Method, req.Host, req.URL.Path, up.url.Host, err, next.url.Host)
		att.use(next)
		retry := shallowRequest(out)
		if len(cookies) > 0 {
			retry.Header = out.Header.Clone()
			retry.Header["Cookie"] = slices.Clone(cookies)
		}
		pr := &httputil.ProxyRequest{In: att.in, Out: retry}
		// 从访客请求的地址重新拼接，避免叠加上一个后端的路径前缀
		u := *att.in.URL
		retry.URL = &u
		rt.target(pr, next)
		out = retry
	}
}

// upstreamSNIName 返回开启 upstreamSniFromHost 时用作 SNI 的主机名；Host 为空或是 IP 地址时返回空串（沿用后端地址）。
// 转发与健康检查共用，两处的取名规则一致。
func upstreamSNIName(host string) string {
	// 站点域名里的 IPv6 不带方括号，先判断整串，否则 hostOnly 会把末段当成端口去掉
	if net.ParseIP(host) != nil {
		return ""
	}
	h := hostOnly(host)
	if h == "" || net.ParseIP(h) != nil {
		return ""
	}
	return h
}

// newProxy 创建反向代理处理器，s 为生效的站点配置（分路径规则会传入合并后的配置），p 为其后端集合。
// strip 非空时在转发前去掉该路径前缀（分路径后端的 stripPrefix）。
func (h *siteHandler) newProxy(s Site, p *pool, strip string) http.Handler {
	if h.auth != nil {
		p.maint = h.auth.maint
	}
	// target 把发往后端的请求指向 up：URL 改为后端地址，按设置保留访客的 Host，按设置用访问域名作 SNI
	target := func(pr *httputil.ProxyRequest, up *upstream) {
		pr.SetURL(up.url)
		if !s.UseTargetHost {
			// SetURL 会改写 Host，这里恢复客户端请求的 Host
			pr.Out.Host = pr.In.Host
		}
		if s.UpstreamSNIFromHost && up.url.Scheme == "https" {
			// 把 URL 主机名换成访问域名，TLS 握手的 SNI 与证书校验都使用它；拨号地址仍是后端地址（见 newTransport）
			if host := upstreamSNIName(pr.In.Host); host != "" {
				port := up.url.Port()
				if port == "" {
					port = "443"
				}
				pr.Out.URL.Host = net.JoinHostPort(host, port)
			}
		}
	}
	// retarget 先去前缀再指向后端；首次转发与建连失败换后端重试都走它，重试时才不会把前缀带给下一个后端
	retarget := func(pr *httputil.ProxyRequest, up *upstream) {
		// 后端地址自带的路径接在去掉前缀后的路径前面
		stripLocationPrefix(pr.Out.URL, strip)
		target(pr, up)
	}
	rt := &upstreamRoundTripper{trs: map[*upstream]*http.Transport{}, pool: p, target: retarget, log: h.reqLog, site: s.Key, forwardAdmin: s.ForwardAdminCookies, proxy: s.UpstreamProxy, cors: h.site.CORS}
	for _, up := range p.ups {
		tr := h.transportFor(s, up)
		rt.trs[up] = tr
		if tr.Protocols != nil && !tr.Protocols.HTTP1() {
			// 明文 HTTP/2 后端：协议升级请求另用 HTTP/1.1 连接（同一端口通常两种协议都接受，如 gRPC 服务旁的 WebSocket）
			s1 := s
			s1.UpstreamH2C = false
			h1 := h.transportFor(s1, up)
			if rt.h1 == nil {
				rt.h1 = map[*upstream]*http.Transport{}
			}
			rt.h1[up] = h1
		}
	}
	rp := &httputil.ReverseProxy{
		Transport:  rt,
		BufferPool: sharedBufferPool,
		Rewrite: func(pr *httputil.ProxyRequest) {
			// 标准库在调用 Rewrite 前会重新解析查询串，含分号或无效转义的参数被整段丢弃、其余参数重排；
			// 后端（如 a=1;b=2 写法的过滤参数）需要访客的原始查询串，这里恢复后原样转发
			pr.Out.URL.RawQuery = pr.In.URL.RawQuery
			retarget(pr, attemptFrom(pr.In.Context()).current())
			// 客户端自带的 X-Real-IP、X-Forwarded-* 与源端口头不可信（含下划线写法的变体），只在开启转发头时由 Gately 写入
			stripForwardedHeaders(pr.Out.Header)
			stripClientPort(pr.Out.Header)
			if s.ForwardedHeaders {
				pr.SetXForwarded()
				// SetXForwarded 只看本连接是否为 TLS；访客经可信反向代理以 HTTPS 访问时，向后端如实写 https
				if pr.In.TLS == nil && requestIsHTTPS(pr.In) {
					pr.Out.Header.Set("X-Forwarded-Proto", "https")
				}
				// 多层反向代理：上层是可信代理时，向后端写访客最初访问的域名，而非上层转来的后端 Host；
				// 端口随之改为访客最初访问的端口，否则 X-Forwarded-Host 与 X-Forwarded-Port 指向不同的地址
				port := localPort(pr.In)
				if fh := trustedForwardedHost(pr.In); fh != "" {
					pr.Out.Header.Set("X-Forwarded-Host", fh)
					port = trustedForwardedPort(pr.In, fh)
				}
				pr.Out.Header.Set("X-Real-Ip", clientAddr(pr.In).Addr().String())
				if port != "" {
					pr.Out.Header.Set("X-Forwarded-Port", port)
				}
				setClientPort(pr.Out.Header, clientAddr(pr.In))
			}
			// 站点会话 Cookie 只用于 Gately 自身认证，不转发给后端；后端是负责认证的另一台 Gately 时按站点设置原样转发
			if !s.PassAuthCookies {
				stripCookie(pr.Out, cookieName(s), oauthNonceCookie, ssoCookie, adminBridgeCookie)
			} else {
				// 本实例签发的后台登录免认证凭据等同于管理员身份，任何情况下都不交给后端；
				// 本实例校验不过的同名凭据由后端（负责认证的另一台 Gately）签发，原样转发，否则双层部署时内层的后台登录免认证失效
				stripCookieFunc(pr.Out, func(c *http.Cookie) bool {
					return c.Name == adminBridgeCookie && httpx.OwnAdminBridge(c.Value)
				})
			}
			// 请求头值中的 {host}、{1}、{ClientIP} 等变量按本次访客请求展开，见 redirectvars.go
			applyHeadersVars(pr.Out.Header, s.RequestHeaders, &s, pr.In)
		},
		ModifyResponse: func(resp *http.Response) error {
			// 101 协议升级时反向代理接管连接后直接写出后端响应头，不经过 WriteHeader，认证标记钩子不会执行；
			// 配置了认证标记密钥时在这里去掉后端写出的标记，避免传给访客（升级响应不签发、也不据此信任凭据）
			if resp.StatusCode == http.StatusSwitchingProtocols && h.auth != nil && h.auth.marker.get() != nil {
				resp.Header.Del(authMarkerHeader)
			}
			att := attemptFrom(resp.Request.Context())
			if att != nil {
				fixRedirectScheme(resp.Header, att.in)
			}
			applyHeaders(resp.Header, s.ResponseHeaders)
			if att != nil {
				up := att.current()
				p.ok(up)
				// 统计后端返回的响应体字节数。101 协议升级时 ReverseProxy 要求响应体是可读写的连接，包装会破坏升级，不统计
				if resp.StatusCode != http.StatusSwitchingProtocols && resp.Body != nil && resp.Body != http.NoBody {
					resp.Body = &upstreamBody{ReadCloser: resp.Body, st: up.stats}
				}
			}
			// 拦截后端返回的错误状态码，换成站点设置的错误页（只替换浏览器打开页面的请求）
			if h.errPage.intercepts(resp) {
				h.errPage.replace(resp)
			}
			// 放在自定义响应头与错误页之后：它们都可能写入 Content-Type
			if att != nil {
				keepMissingContentType(att.out, resp.Header)
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			// 管理员在实时连接中断开的请求不算后端错误，也不写出响应（写出会被丢弃）
			if errors.Is(context.Cause(r.Context()), errConnClosed) {
				return
			}
			// 访客发送请求体时空闲超时：不是后端的错，不计入被动检查，返回 408（与 nginx 的 client_body_timeout 一致）
			if clientDeadlinesFrom(r.Context()).readTimedOut() {
				h.reqLog(r).Warnf("%s %s%s 读取请求体超时: %v", r.Method, r.Host, r.URL.Path, err)
				writeErrorPage(h.errPage, w, r, http.StatusRequestTimeout, "请求超时", "请求没有在规定时间内完成，请重试。")
				return
			}
			// 访客在后端响应前断开（关闭页面、浏览器中止轮询等）或监听器正在停止：请求上下文已取消，
			// 代理随之报 context canceled。这不是后端的错：不计入错误数与被动检查，只记调试日志；
			// 与 nginx 一致按 499 记入访问日志（连接已断，写出的状态码访客收不到）。
			// 后端自身的超时由 Transport 的超时设置触发，不会取消访客请求的上下文，仍按后端错误处理
			if r.Context().Err() != nil {
				h.reqLog(r).Debugf("%s %s%s 访客已断开，请求中止: %v", r.Method, r.Host, r.URL.Path, err)
				w.WriteHeader(statusClientClosed)
				return
			}
			// 计划维护期间连不上后端是预期内的：显示维护页，不计入错误数，只记调试日志
			if att := attemptFrom(r.Context()); att != nil {
				if span := p.maintained(att.current()); span != nil {
					p.fail(att.current(), err)
					h.reqLog(r).Debugf("%s %s%s 后端处于计划维护中: %v", r.Method, r.Host, r.URL.Path, err)
					h.writeMaintenance(w, r, span)
					return
				}
			}
			h.stats.Errors.Add(1)
			if att := attemptFrom(r.Context()); att != nil {
				p.fail(att.current(), err)
			}
			el := h.reqLog(r)
			if att := attemptFrom(r.Context()); att != nil {
				if up := att.current(); up != nil && up.url != nil {
					el = el.With(logbuf.Fields{logbuf.FieldUpstream: up.url.Host})
				}
			}
			el.Warnf("%s %s%s 后端错误: %v", r.Method, r.Host, r.URL.Path, err)
			// 连接、TLS 握手或等待响应头超时返回 504（与 nginx 一致），其余错误返回 502
			if isUpstreamTimeout(err) {
				writeErrorPage(h.errPage, w, r, http.StatusGatewayTimeout, "后端服务响应超时", "站点的后端服务没有在规定时间内响应，请稍后重试。")
				return
			}
			writeErrorPage(h.errPage, w, r, http.StatusBadGateway, "无法连接到后端服务", "站点的后端服务没有响应，可能未启动或网络不可达。请稍后重试。")
		},
		// 见 proxyFlushInterval：SSE 与长度未知的流式响应由标准库立即刷新，定长响应最多延迟这么久送达
		FlushInterval: proxyFlushInterval,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		client := clientAddr(r)
		active, _ := r.Context().Value(ctxKeyActiveReq{}).(*activeReq)
		att := &proxyAttempt{pool: p, client: client.Addr(), clientAP: client, active: active, out: w}
		if h.errPage != nil && h.errPage.codes != nil {
			att.visitor = r
		}
		up := p.pick(client.Addr())
		if span := p.forced(up); span != nil {
			// 维护计划要求该后端一律显示维护页：有其他后端时改用其他后端
			if up = p.unforced(); up == nil {
				h.writeMaintenance(w, r, span)
				return
			}
		}
		att.use(up)
		defer att.release()
		in := r
		if active != nil && active.att == nil && attemptFrom(r.Context()) == nil {
			// 常见路径：后端选择挂在实时连接登记项上，不再新建上下文、不再复制一次请求（每个请求省下约 400 字节的分配）。
			// 登记项只属于这一个请求，处理结束后也不清空：后端拨号在其他协程进行，可能在请求结束后仍读取它（见 newTransport）
			active.att = att
		} else {
			in = r.WithContext(context.WithValue(r.Context(), ctxKeyUpstream{}, att))
		}
		att.in = in
		rp.ServeHTTP(w, in)
	})
}

// keepMissingContentType 在后端响应没有 Content-Type 时，阻止标准库按内容猜测并补上：
// 样式表等文本会被猜成 text/plain，浏览器在标准模式下据此拒绝使用；原样省略时由浏览器按用途识别。
// net/http 与 quic-go 约定响应头中键存在但值为 nil 表示不猜测。反向代理复制响应头时会丢掉没有值的键，
// 所以直接写到访客的响应头；须在收到最终响应后调用，反向代理转发 1xx 响应后会清空响应头。
func keepMissingContentType(w http.ResponseWriter, h http.Header) {
	if w == nil || len(h["Content-Type"]) > 0 {
		return
	}
	w.Header()["Content-Type"] = nil
}

// statusClientClosed 为访客在响应前断开时记入访问日志的状态码（nginx 的 499 Client Closed Request）。
const statusClientClosed = 499

// isUpstreamTimeout 判断代理错误是否为连接后端时的超时：拨号、TLS 握手与等待响应头超时都实现 net.Error 的 Timeout。
// 访客断开导致的 context.Canceled 不算超时。
func isUpstreamTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

// localPort 返回请求到达的本地端口。经 PROXY 协议转入时为原始目的端口。
func localPort(r *http.Request) string {
	if a, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
		if _, port, err := net.SplitHostPort(a.String()); err == nil {
			return port
		}
	}
	return ""
}

// gatelyCookieMatcher 返回判断 Cookie 是否只用于 Gately 自身认证的函数，缓存据此不把它们当作后端凭据。
// 与反向代理转发前剥离的 Cookie 保持一致：本实例签发的后台登录免认证凭据始终不会转发给后端，
// 开启转发登录 Cookie 时本实例校验不过的同名凭据会交给后端（内层 Gately 签发），按凭据处理；
// 站点会话、单点登录与 OIDC nonce 在站点开启转发登录 Cookie 时会交给后端（后端可能是另一台 Gately），此时仍按凭据处理。
// 其他 gately_site_ 前缀的 Cookie 不会被剥离、会原样到达后端：后端是另一台 Gately 时它就是后端的登录会话，
// 忽略它会把后端按登录状态返回的内容缓存下来交给未登录的访客。只有值为本实例签发的站点会话时（同主机其他端口、
// 其他监听器的站点）才对后端没有意义，可以忽略；名称伪造或来自其他实例的一律按凭据处理。
func gatelyCookieMatcher(s Site, a *authenticator) func(*http.Cookie) bool {
	own := cookieName(s)
	return func(c *http.Cookie) bool {
		if c.Name == adminBridgeCookie {
			return !s.PassAuthCookies || httpx.OwnAdminBridge(c.Value)
		}
		if s.PassAuthCookies {
			return false
		}
		if c.Name == ssoCookie || c.Name == oauthNonceCookie || c.Name == own {
			return true
		}
		if !strings.HasPrefix(c.Name, "gately_site_") || a == nil {
			return false
		}
		var sess siteSession
		return a.verifyBlob("session", c.Value, &sess) == nil
	}
}

// stripCookie 从请求中删除指定名称的 Cookie。
func stripCookie(r *http.Request, names ...string) {
	stripCookieFunc(r, func(c *http.Cookie) bool {
		return slices.Contains(names, c.Name)
	})
}

// stripCookieFunc 从请求中删除 drop 返回 true 的 Cookie。
func stripCookieFunc(r *http.Request, drop func(*http.Cookie) bool) {
	cookies := r.Cookies()
	if len(cookies) == 0 {
		return
	}
	var kept []string
	for _, c := range cookies {
		if !drop(c) {
			kept = append(kept, c.Name+"="+c.Value)
		}
	}
	if len(kept) == len(cookies) {
		return
	}
	r.Header.Del("Cookie")
	if len(kept) > 0 {
		r.Header.Set("Cookie", strings.Join(kept, "; "))
	}
}

// applyHeaders 按 "Key: Value" 设置头，值为空时删除。
func applyHeaders(h http.Header, list []string) {
	for _, line := range list {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if v == "" {
			h.Del(k)
		} else {
			h.Set(k, v)
		}
	}
}

// allowedIP 按访问控制模式判断客户端是否允许访问。
// 命中的路径规则设置了 IP 模式时，以规则的名单为准。
// 引用的订阅 IP 列表尚未下载成功时视为空列表：白名单因此拒绝访问，黑名单不额外拦截。
// 路径有多种理解时（见 ruleMatch），每一种都允许才放行。
func (h *siteHandler) allowedIP(a netip.Addr, m ruleMatch) bool {
	// 优先拒绝名单先于白名单、黑名单判断，且不受路径规则覆盖
	if (len(h.ipDenyList) > 0 || len(h.site.IPDenySets) > 0) && iplist.Default.Match(a, h.ipDenyList, h.site.IPDenySets) {
		return false
	}
	for _, rule := range m.rules[:m.n] {
		mode, list, sets := h.site.IPMode, h.ipList, h.site.IPSets
		if rule != nil && rule.ipMode != IPModeOff {
			mode, list, sets = rule.ipMode, rule.ipList, rule.ipSets
		}
		if !iplist.Default.Allowed(mode, a, list, sets) {
			return false
		}
	}
	return true
}

// statusRecorder 记录响应状态码，用于访问日志。
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int64
	// denied 表示请求被访问控制拒绝并断开连接（记为 444）
	denied bool
	// deny 为请求被拦截的原因（blockNames 中的名称），写入访问日志的 deny 字段，日志页据此隐藏被封禁来源的请求
	deny string
	// req 为该请求在实时连接列表中的登记项，可为 nil
	req *activeReq
	// wroteHeader 表示已写出响应头
	wroteHeader bool
	// rate 为站点的秒级速率，写出时登记字节数（大文件下载的吞吐随写出实时体现）
	rate *rateRing
	// firstByte 为首次写出响应头（或响应体）的时间，零值表示尚未写出，用于首字节延迟统计
	firstByte time.Time
	// dl 为访客写出空闲超时，每次写出前设置截止时间，写完清除；nil 表示不限制
	dl *clientDeadlines
	// beforeHeaders 在最终响应头写出前调用一次，用于签发、校验并清理认证标记头（见 authmarker.go）；nil 表示不需要
	beforeHeaders func(http.Header)
}

// runBeforeHeaders 在写出最终响应头前执行 beforeHeaders（只执行一次）。
func (s *statusRecorder) runBeforeHeaders() {
	if f := s.beforeHeaders; f != nil {
		s.beforeHeaders = nil
		f(s.ResponseWriter.Header())
	}
}

// countsForLatency 判断这次请求是否计入首字节延迟：必须写出过响应，且不是协议升级、断开连接、访客中途断开或被管理员断开的请求。
func (s *statusRecorder) countsForLatency() bool {
	if s.firstByte.IsZero() || s.status == http.StatusSwitchingProtocols || s.status == statusClosed || s.status == statusClientClosed {
		return false
	}
	return s.req == nil || !s.req.killed.Load()
}

// markFirstByte 记录首次写出响应的时间。
func (s *statusRecorder) markFirstByte() {
	if s.firstByte.IsZero() {
		s.firstByte = time.Now()
	}
}

func (s *statusRecorder) Write(p []byte) (int, error) {
	// 被管理员断开后不再写出任何内容，让正在拷贝响应体的处理器（静态文件、反向代理）尽快结束
	if s.req != nil && s.req.killed.Load() {
		return 0, errConnClosed
	}
	if !s.wroteHeader {
		s.runBeforeHeaders()
	}
	s.wroteHeader = true
	s.markFirstByte()
	armed := s.dl != nil && s.dl.armWrite()
	n, err := s.ResponseWriter.Write(p)
	if armed {
		s.dl.clearWrite()
	}
	s.bytes += int64(n)
	if s.req != nil {
		s.req.down.Add(int64(n))
		if st := s.req.locStats.Load(); st != nil && n > 0 {
			st.bytes.Add(int64(n))
			st.rate.add(time.Now().Unix(), 0, int64(n))
		}
	}
	if s.rate != nil && n > 0 {
		s.rate.add(time.Now().Unix(), 0, int64(n))
	}
	return n, err
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.req != nil && s.req.killed.Load() {
		return
	}
	s.status = code
	// 1xx 是中间响应，之后还会写出最终的响应头
	if code >= 200 || code == http.StatusSwitchingProtocols {
		s.runBeforeHeaders()
		s.wroteHeader = true
		s.markFirstByte()
	}
	s.ResponseWriter.WriteHeader(code)
}

// orDash 把空的请求头记为 "-"，与 nginx 访问日志一致。
func orDash(v string) string {
	if v == "" {
		return "-"
	}
	return v
}

// statusClosed 是断开连接时记入访问日志与统计的状态码，沿用 nginx 的 444。
const statusClosed = 444

// 访问日志中 URI、Referer、User-Agent 的最大字节数。请求头最长可达 1 MB，%q 转义后还会变长，
// 不截断时一条日志就可能有数 MB，同时写入内存日志、落盘文件与标准输出。
const (
	maxLogURI    = 2048
	maxLogHeader = 512
)

// clip 把 s 截断到最多 n 字节（不截断多字节字符），截断时末尾加 "…"。
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// Unwrap 让 http.ResponseController 能访问底层连接（WebSocket 升级等需要）。
func (s *statusRecorder) Unwrap() http.ResponseWriter {
	return s.ResponseWriter
}

func (h *siteHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.stats.Requests.Add(1)
	h.stats.Active.Add(1)
	defer h.stats.Active.Add(-1)
	start := time.Now()
	// 关联 ID 由服务端为每个请求生成，放进请求上下文，访问日志、WAF 与入侵防护的记录据此关联到同一个请求
	r = r.WithContext(logbuf.WithRID(r.Context(), logbuf.NewRID()))
	client := clientAddr(r)
	// 秒级速率按到达计数，近期活动 IP 在到达时记录（WebSocket 等长请求进行中也能看到）
	h.metrics.rate.add(start.Unix(), 1, 0)
	h.metrics.recent.touch(client.Addr(), start.Unix())
	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK, rate: &h.metrics.rate}
	// 重写规则会原地改写 r.URL，访问日志与路径探测要用访客实际请求的路径
	origPath, origURI := r.URL.Path, r.URL.RequestURI()
	// 带本实例管理后台登录态的请求（管理员经这个站点访问后台，例如日志页的轮询）在访问日志中标记用户名，
	// 日志页可以隐藏它们，访客审计据此标记管理员。在处理前取得：之后请求头可能被改写；
	// 只在记录访问日志、访客审计或站点挂了 WAF（管理员请求跳过 WAF，见下方 pipeline 的选择）时校验
	admin := ""
	if h.site.AccessLog || h.auth.recordsVisits() || h.site.WAF != "" {
		admin = httpx.SessionUser(r)
	}
	// trusted 表示请求带有本站点 Gately 认证的有效凭据且站点开启了信任已认证用户（#81），
	// 在访问控制通过后、WAF 之前判断，见下方 pipeline 的选择与 defer 中的路径探测上报
	trusted := false

	defer func() {
		// 分路径规则断开连接的请求没有写出响应，状态码按 444 记录
		if rec.req != nil && rec.req.pathDenied.Load() == statusClosed {
			rec.status = statusClosed
		}
		// 首字节延迟：协议升级（长连接）、被管理员断开与未写出响应（断开连接）的请求不计入（-1）
		lat := time.Duration(-1)
		if rec.countsForLatency() {
			lat = rec.firstByte.Sub(start)
		}
		h.metrics.recordReq(client.Addr(), rec.status, rec.bytes, lat, time.Now(), rec.req != nil && rec.req.maint.Load())
		h.recordVisit(r, client.Addr(), rec, origPath, adminTag(admin, rec.deny))
		if h.site.AccessLog {
			uri := origURI
			// 认证路径的查询串含票据、授权码等敏感信息，不写入日志
			if strings.HasPrefix(origPath, authPath) {
				uri = origPath
			}
			// 分享链接的令牌先脱敏再截断：凭它即可通过站点认证
			uri, referer := logbuf.MaskShareToken(uri), logbuf.MaskShareToken(r.Referer())
			// 末尾按 nginx combined 格式附上 Referer 与 User-Agent，便于区分同一出口 IP 后面的不同设备；
			// %q 会转义换行等控制字符，防止伪造日志行；三者都由访客控制，先截断再写入
			// 耗时与实际使用的后端写成字段，日志页据此筛选慢请求、按后端区分；后端地址只记主机与端口
			dur := time.Since(start)
			upstreamHost := ""
			if rec.req != nil {
				if up := rec.req.upstream.Load(); up != nil && up.url != nil {
					upstreamHost = up.url.Host
				}
			}
			h.reqLog(r).With(logbuf.Fields{logbuf.FieldStatus: strconv.Itoa(rec.status), logbuf.FieldDeny: rec.deny, logbuf.FieldAdmin: adminTag(admin, rec.deny),
				logbuf.FieldDur: strconv.FormatInt(dur.Milliseconds(), 10), logbuf.FieldUpstream: upstreamHost}).
				Infof("%s %s %s%s %d %dms %q %q", client.Addr(), r.Method, r.Host, clip(uri, maxLogURI), rec.status, dur.Milliseconds(),
					orDash(clip(referer, maxLogHeader)), orDash(clip(r.UserAgent(), maxLogHeader)))
		}
		// 交给入侵防护的路径探测规则计数（444 断开连接同样经过这里）。普通站点上访问控制拒绝后断开的请求按 403 上报，
		// 与未开启“拒绝时断开连接”时一致：它们是被名单或国家过滤挡下的访客，不是在探测不存在的路径。
		// 默认站点例外，仍按 444 上报：访问未知域名的名单外访客与「断开连接」类型默认站点处理的请求是同一类，
		// 默认站点改用“反向代理 + 白名单 + 拒绝时断开连接”放行自家 IP 后，未知域名扫描仍能被统计
		// 管理员手动断开的请求不是访客行为，不计入路径探测
		if rec.req != nil && rec.req.killed.Load() {
			return
		}
		// 信任的已认证用户（#81）的请求不计入路径探测：开启该选项的站点上，登录用户访问不存在的页面或命中诱饵路径
		// 规则多半是误报。在 WAF 之前已识别出的凭据，或本次请求经 Gately 认证通过（首次带基本认证凭据）都算。
		// 默认站点例外：它处理的是未知域名的请求，扫描未知域名照常计数
		if !h.deflt && (trusted || (rec.req != nil && rec.req.authed.Load())) {
			return
		}
		// 站点体检自己的请求不计入（见 diagconns.go）
		if isDiagPeer(r.RemoteAddr) {
			return
		}
		status := rec.status
		// 分路径规则拒绝的请求同样按 403 上报：路径是站点主动屏蔽的，普通访客点到页面里的链接不算在探测不存在的路径；
		// 不限状态码的诱饵路径规则仍会统计
		if (rec.denied || (rec.req != nil && rec.req.pathDenied.Load() != 0)) && !h.deflt {
			status = http.StatusForbidden
		}
		webprobe.Report(webprobe.Hit{Addr: client.Addr(), Listener: h.listener, Site: h.site.Key, Unknown: h.deflt,
			Method: r.Method, Host: r.Host, Path: origPath, Status: status, RID: logbuf.RIDFrom(r.Context())})
	}()

	// 断开连接的站点不经过访问控制、WAF、跨域、认证与重写，直接断开，与 nginx server 级 return 444 在 rewrite 阶段生效一致。
	// 只改记录的状态码、不写出响应；net/http 遇到 ErrAbortHandler 不写响应：HTTP/1.x 直接断开连接，HTTP/2、HTTP/3 重置这个请求流。
	// 访问日志与统计在上面的 defer 中照常记录为 444
	if h.site.Type == TypeClose {
		rec.status = statusClosed
		panic(http.ErrAbortHandler)
	}

	// 登记到实时连接列表：断开时取消请求上下文，后续写出被丢弃，处理结束后在这里中断连接（HTTP/2、HTTP/3 重置请求流）。
	// 注销放在最后注册的 defer 中，先于访问日志执行，历史记录与计数及时回落
	ctx, ar := h.conns.beginCtx(w, r, client)
	defer h.conns.end(ar)
	rec.req = ar
	// 访客空闲超时：读取请求体与写出响应时一次卡住超过设置的秒数即放弃，防止极慢的访客长期占住连接
	dl := newClientDeadlines(w, h.site.ClientTimeouts)
	// 处理函数返回后，仍在读取请求体的转发协程不能再设置截止时间（见 clientDeadlines）
	defer dl.finish()
	rec.dl = dl
	// 登记项与访客超时一起放进上下文，只复制一次请求
	r = r.WithContext(context.WithValue(ctx, ctxKeyClientDeadlines{}, dl))
	if r.Body != nil && r.Body != http.NoBody {
		r.Body = &idleBody{ReadCloser: &trackedBody{ReadCloser: r.Body, req: ar, rate: &h.metrics.rate}, d: dl}
	}
	defer func() {
		// 已接管的连接由 close 直接关闭，无需再中断
		if !ar.killed.Load() || ar.upgraded.Load() {
			return
		}
		// 处理过程中的其他 panic 原样向上传递
		if p := recover(); p != nil {
			panic(p)
		}
		// 还没写出响应头时，访问日志与统计按 444 记录（与断开连接站点一致）
		if !rec.wroteHeader {
			rec.status = statusClosed
		}
		panic(http.ErrAbortHandler)
	}()

	release, ok := h.accessCheck(rec, r, h.exemptReserved(r))
	if !ok {
		return
	}
	defer release()
	// WAF（Coraza 规则组或雷池）拦截时在请求上下文中置位标记，认证、后端等返回的 403 不算 WAF 拦截
	// 带本实例有效管理员登录态的请求不经过 WAF：管理后台经站点反代时，保存配置的请求体里常有文件路径
	// （nginx 导入写入的备注、证书路径）、HTML（自定义错误页、拒绝页）、脚本（证书部署、Webhook）等内容，
	// 会被 CRS 的 LFI、XSS、RCE 规则误拦成 403。登录态由服务端签名，只认管理员角色，访客无法伪造；
	// 管理员本就能修改 WAF 设置与执行命令，放行不扩大权限。只读账号的请求仍经过 WAF
	// 开启信任已认证用户的站点上，带本站点 Gately 认证有效凭据的请求同样不经过 WAF（#81）：
	// 只认 Gately 签发的会话与验证过的基本认证凭据，访客无法伪造；转发认证与分享链接不算
	// 外层 Gately 开启信任后端 Gately 的认证标记时，凭据近期得到后端带签名的认证标记的请求同样不经过 WAF（见 authmarker.go）
	pipeline := h.pipeline
	switch {
	case h.site.TrustAuthUsers:
		if cred := h.trustedCred(r); cred != "" {
			trusted = true
			ar.markCred.Store(&cred)
		}
	case h.site.TrustBackendAuth:
		trusted = h.trustedBackend(r)
	}
	// 响应头写出前签发或校验认证标记，只在配置了认证标记密钥时启用
	if f := h.markerHook(r, ar); f != nil {
		rec.beforeHeaders = f
	}
	var wafBlocked *httpx.WAFFlag
	if h.site.WAF != "" {
		if admin != "" || trusted {
			pipeline = h.inner
		} else {
			r, wafBlocked = httpx.WithWAFFlag(r)
		}
	}
	pipeline.ServeHTTP(rec, r)
	if wafBlocked != nil && wafBlocked.Blocked() && !ar.killed.Load() {
		h.block(rec, blockWAF)
		// drop 等动作下 WAF 没有写出响应：按站点的拒绝方式返回 403 或断开连接
		if wafBlocked.Dropped() {
			h.deny(rec)
		}
	}
}

// accessCheck 执行站点的访问控制：封禁、IP 名单、国家过滤、ASN 过滤、请求快筛与限流。不通过时已写出 403 或 429（开启拒绝时断开连接则直接断开）并返回 false；
// 通过时返回的 release 需在请求结束后调用，以释放限流的并发计数。签发者域名上的 OIDC 协议路径同样经过这里。
// reserved 表示请求由 Gately 自己应答（登录页、OIDC 协议等），不校验请求快筛的必带请求头。
func (h *siteHandler) accessCheck(w http.ResponseWriter, r *http.Request, reserved bool) (release func(), ok bool) {
	client := clientAddr(r)
	noop := func() {}
	if h.auth.banned(client.Addr()) {
		h.block(w, blockBan)
		h.deny(w)
		return noop, false
	}
	if !h.allowedIP(client.Addr(), h.matchRule(r.URL.Path)) {
		h.block(w, blockIP)
		h.reqLog(r).Warnf("拒绝 %s 访问 %s（访问控制）", client.Addr(), r.Host)
		h.deny(w)
		return noop, false
	}
	// 敲门准入：来源地址没有所选规则的有效授权时按访问控制拒绝（计入 IP 访问控制的拦截次数）
	if h.site.Knock != "" && !h.knockAdmitted(client.Addr()) {
		h.block(w, blockIP)
		h.reqLog(r).Warnf("拒绝 %s 访问 %s（未放行）", client.Addr(), r.Host)
		h.deny(w)
		return noop, false
	}
	if !h.countryAllowedReq(r, client.Addr()) {
		h.block(w, blockCountry)
		code, _ := clientGeo(r, client.Addr())
		h.reqLog(r).Warnf("拒绝 %s 访问 %s（国家过滤：%s）", client.Addr(), r.Host, code)
		h.deny(w)
		return noop, false
	}
	if !h.asnAllowedReq(r, client.Addr()) {
		h.block(w, blockASN)
		_, res := clientGeo(r, client.Addr())
		h.reqLog(r).Warnf("拒绝 %s 访问 %s（ASN 过滤：%s）", client.Addr(), r.Host, res)
		h.deny(w)
		return noop, false
	}
	if h.preFilter != nil {
		if reason, probe := h.preFilter.match(r, !reserved); reason != "" {
			h.rejectPreFilter(w, r, reason, probe)
			return noop, false
		}
	}
	if h.limiter != nil {
		rel, retry, ok := h.limiter.acquire(r, client.Addr())
		if !ok {
			h.block(w, blockRateLimit)
			w.Header().Set("Retry-After", retryAfterSeconds(retry))
			http.Error(w, "429 Too Many Requests", http.StatusTooManyRequests)
			return noop, false
		}
		return rel, true
	}
	return noop, true
}

// block 按原因计入拦截次数，并把原因记到 statusRecorder 上供访问日志使用；
// 签发者域名上的 OIDC 协议路径直接传入原始 ResponseWriter，只计数。
func (h *siteHandler) block(w http.ResponseWriter, kind int) {
	h.stats.Blocked[kind].Add(1)
	if rec, ok := w.(*statusRecorder); ok {
		rec.deny = blockNames[kind]
	}
}

// deny 拒绝一次访问控制未通过的请求：站点开启了“拒绝时断开连接”时不写响应直接断开，
// 访问日志与统计记为 444（与断开连接站点相同，HTTP/2、HTTP/3 下重置这个请求流）；否则返回 403。
func (h *siteHandler) deny(w http.ResponseWriter) {
	if h.site.DenyClose {
		// 经 ServeHTTP 进来时 w 是 statusRecorder，改记录的状态码供 defer 中的访问日志使用；
		// 签发者域名上的 OIDC 协议路径直接传入原始 ResponseWriter，无需记录
		if rec, ok := w.(*statusRecorder); ok {
			rec.status = statusClosed
			rec.denied = true
		}
		panic(http.ErrAbortHandler)
	}
	http.Error(w, "403 Forbidden", http.StatusForbidden)
}

// adminTag 返回访问日志中的后台用户字段：被拦截（封禁、名单、WAF 等）的请求不标记，
// 带后台登录态也不能让被拦截的请求在“隐藏后台自身请求”时消失。
func adminTag(admin, deny string) string {
	if deny != "" {
		return ""
	}
	return admin
}

// serveInner 处理跨域、认证并交给站点处理器。
func (h *siteHandler) serveInner(rec http.ResponseWriter, r *http.Request) {
	// 管理员经本站点访问后台时，向单点登录域签发后台登录免认证的桥接凭据（见 adminpass.go）
	h.auth.issueAdminBridge(rec, r)
	if h.site.CORS {
		if origin := r.Header.Get("Origin"); origin != "" && h.corsAllowed(origin) {
			rec.Header().Set("Access-Control-Allow-Origin", origin)
			rec.Header().Set("Access-Control-Allow-Credentials", "true")
			rec.Header().Set("Vary", "Origin")
			if r.Method == http.MethodOptions {
				rec.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				if req := r.Header.Get("Access-Control-Request-Headers"); req != "" {
					rec.Header().Set("Access-Control-Allow-Headers", req)
				}
				rec.WriteHeader(http.StatusNoContent)
				return
			}
		}
	}
	// 放行入口的页面与探测地址（站点开启了放行入口时）
	if h.handleKnock(rec, r) {
		return
	}
	// 站点自带的 robots.txt 与 favicon.ico 直接响应，不需要认证（爬虫与浏览器不会带登录凭据）
	if h.serveSiteFile(rec, r) {
		return
	}
	// 导航面板的主屏幕图标与 manifest 同样不需要认证（iOS 添加到主屏幕时的图标请求不带 Cookie）
	if h.servePanelHome(rec, r) {
		return
	}
	// 登录页等认证保留路径始终交给认证器处理，其余路径按规则决定是否需要认证
	if h.site.WebAuth && strings.HasPrefix(r.URL.Path, authPath) {
		h.auth.check(rec, r, h.site)
		return
	}
	if h.fwd != nil {
		// 无论该路径是否需要认证，都不允许访客自带身份头
		h.fwd.stripIdentity(r)
	}
	h.stripIdentityHeaders(r)
	// 跳转类重写不返回任何内容，先于认证执行，与 nginx 中 location = / { return 302 ...; } 不经认证的行为一致
	if len(h.rewrites) > 0 && h.redirectBeforeAuth(rec, r) {
		return
	}
	// id 为认证识别出的访客身份，用于按用户分流与传递身份信息
	var id visitor
	// authed 为访客已通过本站点的认证（分享链接放行不算），导航面板据此显示“登录后可见”的链接
	authed := false
	if h.needAuth(h.matchRule(r.URL.Path)) {
		handled, allowed := h.tryShare(rec, r)
		if handled {
			return
		}
		if !allowed {
			if h.fwd != nil {
				if !h.fwd.check(rec, r, h) {
					return
				}
				id = h.fwd.forwardIdentity(r)
				authed = true
			} else {
				var ok bool
				if id, ok = h.auth.checkUser(rec, r, h.site); !ok {
					return
				}
				authed = true
				// 放行入口：通过认证的访客为来源地址登记（续期）敲门授权，地址不能放行时忽略，见放行页面的说明
				if h.site.KnockGrant.Rule != "" {
					_, _, _ = h.grantKnock(r, id)
				}
				// 经 Gately 认证通过：开启信任已认证用户时，受信任的凭据（首次带基本认证凭据的请求在 checkUser 中
				// 刚记下，这里已能识别）不计入路径探测，并给外层 Gately 签发认证标记（见 ServeHTTP）。
				// 只按允许列表通配放行的第三方登录身份不受信任，照常计入
				if h.site.TrustAuthUsers {
					if a, ok := r.Context().Value(ctxKeyActiveReq{}).(*activeReq); ok {
						if cred := h.trustedCred(r); cred != "" {
							a.authed.Store(true)
							a.markCred.Store(&cred)
						}
					}
				}
			}
		}
	} else if (h.usesIdentity() || h.showsPanel(r.URL.Path)) && h.fwd == nil {
		// 无需认证的路径上，已网页登录的访客仍按身份分流，同一应用的页面不会落到不同后端；
		// 导航面板也靠它识别已登录的访客
		id = h.auth.sessionIdentity(r, h.site)
		authed = len(id.names) > 0
	}
	if h.showsPanel(r.URL.Path) {
		ctx := context.WithValue(r.Context(), ctxKeyPanelAuthed{}, authed)
		if len(id.names) > 0 {
			ctx = context.WithValue(ctx, ctxKeyPanelUser{}, id.names[0])
		}
		r = r.WithContext(ctx)
	}
	// 认证识别出的身份记到实时连接登记项上，请求结束时随访客审计一并记录
	if len(id.names) > 0 {
		if a, ok := r.Context().Value(ctxKeyActiveReq{}).(*activeReq); ok {
			name := id.names[0]
			a.user.Store(&name)
		}
	}
	if h.usesIdentity() {
		r = h.withIdentity(r, id)
	}
	if len(h.rewrites) > 0 && h.applyRewrite(rec, r) {
		return
	}
	if h.serveDenied(rec, r) {
		return
	}
	if h.serveForcedMaintenance(rec, r) {
		return
	}
	h.handler.ServeHTTP(rec, r)
}

// corsAllowed 判断是否向该来源开放带凭据的跨域访问。
// 站点限制了访问者（见 restrictsVisitors）时只允许站点自身域名作为来源，否则任意网页都能借访客的登录态
// 或网络位置（白名单内的地址）读取内容。
func (h *siteHandler) corsAllowed(origin string) bool {
	if !h.site.restrictsVisitors() {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	host := hostOnly(u.Host)
	for _, d := range h.site.Domains {
		if ownedDomain(d) && matchDomain(d, host) > 0 {
			return true
		}
	}
	return false
}

// restrictsVisitors 判断站点是否只对特定访客开放内容：Gately 自己的认证（基本认证、网页认证）、转发认证、
// 交给后端 Gately 认证（转发登录 Cookie、信任后端认证标记）、IP 白名单（站点或路径规则）与敲门准入。
func (s Site) restrictsVisitors() bool {
	if s.BasicAuth || s.WebAuth || s.ForwardAuth.URL != "" || s.PassAuthCookies || s.TrustBackendAuth {
		return true
	}
	if s.IPMode == IPModeWhitelist || s.Knock != "" {
		return true
	}
	for _, r := range s.Rules {
		if r.IPMode == IPModeWhitelist {
			return true
		}
	}
	return false
}

// snapshot 返回统计快照。
func (s *SiteStats) snapshot() map[string]int64 {
	return map[string]int64{"requests": s.Requests.Load(), "active": s.Active.Load(), "errors": s.Errors.Load()}
}

func (h *siteHandler) String() string {
	return fmt.Sprintf("%s %v", h.site.Type, h.site.Domains)
}

// writeErrorPage 浏览器访问时输出样式化的错误页（404 与 5xx 按站点设置的样式），其他客户端输出纯文本。
// e 为站点的错误页设置，nil 表示默认样式。
func writeErrorPage(e *errorPager, w http.ResponseWriter, r *http.Request, code int, title, detail string) {
	e.write(w, r, webpage.Problem{Code: code, Title: title, Detail: detail})
}

// writeNotFound 输出 404：浏览器看到错误页，其他客户端与 http.NotFound 一致。
func writeNotFound(e *errorPager, w http.ResponseWriter, r *http.Request, title, detail string) {
	if !webpage.WantsHTML(r) {
		http.NotFound(w, r)
		return
	}
	e.write(w, r, webpage.Problem{Code: http.StatusNotFound, Title: title, Detail: detail, Home: r.URL.Path != "/"})
}

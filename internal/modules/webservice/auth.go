package webservice

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/wangwanjie/gately/internal/banlist"
	"github.com/wangwanjie/gately/internal/fileusers"
	"github.com/wangwanjie/gately/internal/i18n"
	"github.com/wangwanjie/gately/internal/thirdauth"
	"github.com/wangwanjie/gately/internal/visitors"
	"github.com/wangwanjie/gately/internal/webauthn"
	"github.com/wangwanjie/gately/internal/webpage"
)

// 网页认证使用的保留路径与会话时长
const (
	authPath     = "/__gately_auth"
	sessionTTL   = 7 * 24 * time.Hour
	maxFailures  = 10
	failureReset = 15 * time.Minute
)

// authenticator 处理站点的基本认证与网页认证（登录页 + 签名 Cookie）。
type authenticator struct {
	secret []byte
	mu     sync.Mutex
	fails  map[string]*failCount
	// lastFailSweep 为最近一次清理过期失败记录的时间
	lastFailSweep time.Time
	// used 记录已使用的一次性令牌（OAuth state 与票据）及其过期时间
	used map[string]int64
	// oauth 为第三方登录配置，设置变更时整体替换
	oauthMu sync.RWMutex
	oauth   oauthEnv

	// bans 为共享封禁表；banMu 保护自动封禁时长；shareUses 记录分享链接已兑换次数（受 mu 保护）
	bans      *banlist.Store
	banMu     sync.Mutex
	autoBan   time.Duration
	shareUses map[string]int
	// visits 为访客审计数据，站点处理请求后上报；为 nil 时不记录（测试中单独创建的认证器）
	visits *visitors.Store

	// shared 为共享认证用户与单点登录域，设置变更时整体替换
	shared sharedStore
	// oidc 为内置 OIDC 身份提供方的配置，未启用时为空
	oidc oidcHolder

	// selfAuth 为是否允许共享认证用户自助修改密码；files 为文件服务共享用户（自助改密开关保存在 fileusers.json）
	selfAuth atomic.Bool
	files    fileUserStore
	// passkeyOn 为是否允许共享用户使用 Passkey；pkChal 为已下发的挑战，见 passkey.go
	passkeyOn atomic.Bool
	// passkeyOnly 为共享用户只能用 Passkey 登录，判断时用 sharedPasswordOff
	passkeyOnly atomic.Bool
	// lanNets 为全局额外内网网段（Settings.LANCIDRs），设置保存时整体替换，见 lan.go
	lanNets atomic.Pointer[[]netip.Prefix]
	// logHeaders 为额外写入访问日志的请求头设置（Settings.LogRequestHeaders），设置保存时整体替换，见 logheaders.go
	logHeaders logHeaderHolder
	pkChal     passkeyChallenges
	// look 为认证页面的外观设置，见 loginpage.go
	look lookHolder
	// savePasskeys 在配置锁内修改用户的 Passkey 列表：mutate 收到全部共享用户与目标用户下标，返回新的列表（不得修改传入的列表）；
	// 返回 errNoPasskeyChange 表示无需保存。onPasskeyEvent 记录 Passkey 相关日志
	savePasskeys   func(userID string, mutate func(all []AuthUser, i int) ([]webauthn.Credential, error)) error
	onPasskeyEvent func(msg string)
	// changeShared 保存共享认证用户的新密码哈希（u 为校验通过时的用户），由模块设置
	changeShared func(u AuthUser, hash string) error
	// onPasswordChanged 在自助修改密码成功后调用，用于记录日志
	onPasswordChanged func(kind, name, ip string)
	// onPasswordFailed 在当前密码校验通过、但保存失败时调用，记录详细原因
	onPasswordFailed func(kind, name, ip string, err error)
	// pwChangedAt 记录各账号最近一次自助修改密码的时间（键见 cooldownKey），用于冷却
	pwChangedAt sync.Map
	// errPages 为自定义错误页面库，全部监听的站点共用；页面库修改后整体替换，站点无需重建
	errPages *errorPageStore
	// panels 为导航面板库，全部监听的站点共用；面板修改后整体替换，站点无需重建
	panels *panelStore
	// maint 为维护计划，全部监听的站点共用；计划修改后整体替换，站点无需重建
	maint *maintStore
	// trustBasic 缓存开启了信任已认证用户的站点上验证通过的基本认证凭据，见 trustauth.go
	trustBasic basicTrust
	// adminPass 表示配置中有站点开启了后台登录免认证，为 true 时站点才会向单点登录域签发桥接凭据，见 adminpass.go
	adminPass atomic.Bool
	// oauthHosts 为默认站点发起第三方登录时可接受的访问域名来源，见 oauthOrigin
	oauthHosts oauthHosts
	// marker 为认证标记密钥，backends 记录得到后端 Gately 认证标记的凭据，见 authmarker.go
	marker   markerKey
	backends backendTrust
}

func (a *authenticator) setOAuth(env oauthEnv) {
	a.oauthMu.Lock()
	a.oauth = env
	a.oauthMu.Unlock()
}

func (a *authenticator) oauthEnv() oauthEnv {
	a.oauthMu.RLock()
	defer a.oauthMu.RUnlock()
	return a.oauth
}

type failCount struct {
	n        int
	inflight int
	// queue 为按到达顺序排队等待校验空位的请求，每个通道接收放行（reserveOK）或锁定（reserveLocked）结果
	queue []chan reserveResult
	first time.Time
}

// idle 表示没有进行中或排队的校验，可以安全删除
func (f *failCount) idle() bool {
	return f.inflight == 0 && len(f.queue) == 0
}

func newAuthenticator(secret string) *authenticator {
	return &authenticator{secret: []byte(secret), fails: map[string]*failCount{}, used: map[string]int64{},
		bans: banlist.Default, shareUses: map[string]int{}, files: fileusers.Default, errPages: newErrorPageStore(), panels: newPanelStore(), maint: &maintStore{}}
}

// verifyUser 校验用户名密码，密码支持明文（导入的配置）与 bcrypt 哈希。
func verifyUser(users []string, name, pass string) bool {
	ok := false
	for _, u := range users {
		un, up, _ := strings.Cut(u, ":")
		if subtle.ConstantTimeCompare([]byte(un), []byte(name)) != 1 {
			continue
		}
		if strings.HasPrefix(up, "$2") {
			ok = bcrypt.CompareHashAndPassword([]byte(up), []byte(pass)) == nil
		} else {
			ok = subtle.ConstantTimeCompare([]byte(up), []byte(pass)) == 1
		}
		if ok {
			return true
		}
	}
	return false
}

// limitKey 返回限流键：IPv6 按 /64 聚合，避免攻击者轮换同一网段内的地址绕过限制。
func limitKey(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	a = a.Unmap()
	if a.Is6() {
		p, _ := a.Prefix(64)
		return p.String()
	}
	return a.String()
}

// reserveResult 为一次密码校验占位的结果
type reserveResult int

const (
	// reserveOK 表示已占位，校验结束后须调用 release
	reserveOK reserveResult = iota
	// reserveLocked 表示该来源失败次数已达上限，处于锁定期
	reserveLocked
	// reserveBusy 表示该来源同时校验的请求过多，排队超时或队列已满；不计入失败次数
	reserveBusy
)

// 同一来源的并发密码校验限制：bcrypt 每次约 90 毫秒 CPU，需限制同一来源同时进行的校验数，
// 超出的请求排队等待空位，等待过久或排队过多时返回「请求过多」
const (
	maxInflight    = 8
	maxAuthWaiting = 64
	authWaitMax    = 5 * time.Second
)

// reserveDenyText 返回占位被拒时给访客的提示：锁定期为失败次数过多，并发过多为请求过多（不是密码错误）。
func reserveDenyText(res reserveResult) string {
	if res == reserveLocked {
		return "失败次数过多，请稍后再试"
	}
	return "请求过多，请稍后重试"
}

// reserve 为一次密码校验占位。失败次数达到上限时返回 reserveLocked；
// 失败次数加上进行中的校验达到上限（防止并发绕过失败上限），或进行中的校验达到并发上限时按先来先到排队，
// 进行中的校验结束（可能是正确登录，不计失败）时由 release 按顺序放行；等待超时、请求取消或排队过多时返回 reserveBusy。
func (a *authenticator) reserve(ctx context.Context, key string) reserveResult {
	a.mu.Lock()
	now := time.Now()
	// 表过大时清理过期项，防止大量来源地址撑大内存；最多每秒清理一次，
	// 否则来源很多时每次密码校验都要遍历整张表（上万项时单次约 0.2 毫秒，且持有认证器的锁）
	if len(a.fails) > 4096 && now.Sub(a.lastFailSweep) >= time.Second {
		a.lastFailSweep = now
		for k, f := range a.fails {
			if f.idle() && now.Sub(f.first) > failureReset {
				delete(a.fails, k)
			}
		}
	}
	f := a.fails[key]
	if f == nil {
		f = &failCount{first: now}
		a.fails[key] = f
	}
	f.resetIfExpired(now)
	if f.n >= maxFailures {
		a.mu.Unlock()
		return reserveLocked
	}
	// 已有请求在排队时新请求排到队尾，不插队
	if len(f.queue) == 0 && f.admissible() {
		f.inflight++
		a.mu.Unlock()
		return reserveOK
	}
	if len(f.queue) >= maxAuthWaiting {
		a.mu.Unlock()
		return reserveBusy
	}
	// 结果由 release 放行或锁定时写入，缓冲 1 个，写入方不阻塞
	w := make(chan reserveResult, 1)
	f.queue = append(f.queue, w)
	a.mu.Unlock()

	timer := time.NewTimer(authWaitMax)
	defer timer.Stop()
	select {
	case res := <-w:
		return res
	case <-timer.C:
	case <-ctx.Done():
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, q := range f.queue {
		if q == w {
			// 仍在队列中：移出并返回请求过多
			f.queue = append(f.queue[:i], f.queue[i+1:]...)
			return reserveBusy
		}
	}
	// 超时的同时已被放行或锁定：结果已写入，照常返回（放行时调用方会 release）
	return <-w
}

// resetIfExpired 在没有进行中的校验且计数已过期时原地清零，排队中的请求仍持有同一条记录
func (f *failCount) resetIfExpired(now time.Time) {
	if f.inflight == 0 && now.Sub(f.first) > failureReset {
		f.n, f.first = 0, now
	}
}

// admissible 表示可以再开始一次校验：失败数加进行中的校验低于失败上限，且进行中的校验低于并发上限
func (f *failCount) admissible() bool {
	return f.n+f.inflight < maxFailures && f.inflight < maxInflight
}

// dispatch 按先来先到处理排队的请求：已锁定时全部返回 reserveLocked，否则在有空位时依次放行。调用方持有 a.mu。
func (f *failCount) dispatch(now time.Time) {
	f.resetIfExpired(now)
	if f.n >= maxFailures {
		for _, w := range f.queue {
			w <- reserveLocked
		}
		f.queue = nil
		return
	}
	for len(f.queue) > 0 && f.admissible() {
		f.inflight++
		f.queue[0] <- reserveOK
		f.queue = f.queue[1:]
	}
	if len(f.queue) == 0 {
		// 释放底层数组，避免长期持有已放行的通道
		f.queue = nil
	}
}

// release 结束占位并记录结果；成功不清零计数，避免交替使用正确密码重置限流。
func (a *authenticator) release(key string, ok bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	f := a.fails[key]
	if f == nil {
		return
	}
	if f.inflight > 0 {
		f.inflight--
	}
	if !ok {
		f.n++
		// 恰好达到上限时触发一次自动封禁
		if f.n == maxFailures {
			a.autoBanFor(key)
		}
	}
	// 腾出空位后按顺序放行排队的请求
	f.dispatch(time.Now())
}

// consumeOnce 标记一次性令牌已使用，重复使用返回 false。
func (a *authenticator) consumeOnce(token string, ttl time.Duration) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now().Unix()
	for k, exp := range a.used {
		if exp < now {
			delete(a.used, k)
		}
	}
	if _, seen := a.used[token]; seen {
		return false
	}
	a.used[token] = now + int64(ttl/time.Second) + 1
	return true
}

// cookieName 按 监听器/站点 区分 Cookie，避免同域名下不同站点或端口共享登录态。
func cookieName(s Site) string {
	scope := s.scope
	if scope == "" {
		scope = s.Key
	}
	sum := sha256.Sum256([]byte(scope))
	return "gately_site_" + hex.EncodeToString(sum[:6])
}

// siteSession 是网页认证会话 Cookie 的内容。
type siteSession struct {
	User  string `json:"u"`
	Host  string `json:"h"`
	Scope string `json:"s"`
	// Cred 为密码用户的凭据指纹，修改密码后旧会话失效
	Cred string `json:"c,omitempty"`
	// Aliases 为第三方登录身份的其他标识，校验允许列表时与 User 一起匹配
	Aliases []string `json:"a,omitempty"`
	// Shared 表示共享认证用户的会话（Cred 为共享用户凭据指纹，Scope 为 sso 时跨站有效）
	Shared bool `json:"sh,omitempty"`
}

// credVersion 返回用户当前凭据的指纹（HMAC，Cookie 中不暴露密码哈希）。
func (a *authenticator) credVersion(users []string, name string) string {
	for _, u := range users {
		if un, _, _ := strings.Cut(u, ":"); un == name {
			m := hmac.New(sha256.New, a.secret)
			m.Write([]byte("cred|" + u))
			return hex.EncodeToString(m.Sum(nil)[:8])
		}
	}
	return ""
}

// issueSession 写出站点会话 Cookie。
func (a *authenticator) issueSession(w http.ResponseWriter, r *http.Request, s Site, user string, aliases ...string) {
	exp := time.Now().Add(sessionTTL)
	sess := siteSession{User: user, Host: hostOnly(r.Host), Scope: s.scope, Cred: a.credVersion(s.Users, user), Aliases: aliases}
	http.SetCookie(w, &http.Cookie{
		Name: cookieName(s), Value: a.signBlob("session", sess, sessionTTL),
		Path: "/", Expires: exp, HttpOnly: true, Secure: requestIsHTTPS(r), SameSite: http.SameSiteLaxMode,
	})
}

// validCookie 校验会话 Cookie；用户被删除或密码修改后会话立即失效。
func (a *authenticator) validCookie(r *http.Request, s Site) bool {
	_, ok := a.cookieSession(r, s)
	return ok
}

// cookieSession 返回站点会话 Cookie 中通过校验的会话。
func (a *authenticator) cookieSession(r *http.Request, s Site) (*siteSession, bool) {
	c, err := r.Cookie(cookieName(s))
	if err != nil {
		return nil, false
	}
	var sess siteSession
	if err := a.verifyBlob("session", c.Value, &sess); err != nil {
		return nil, false
	}
	if sess.Shared {
		return &sess, s.SharedUsers && a.validShared(r, s, &sess)
	}
	if sess.Host != hostOnly(r.Host) || sess.Scope != s.scope {
		return nil, false
	}
	for _, u := range s.Users {
		if name, _, _ := strings.Cut(u, ":"); name == sess.User {
			return &sess, sess.Cred != "" && hmac.Equal([]byte(sess.Cred), []byte(a.credVersion(s.Users, sess.User)))
		}
	}
	// 第三方登录的会话用户为 提供方:标识，允许列表变化后立即失效
	if provider, id, ok := strings.Cut(sess.User, ":"); ok && sess.Cred == "" {
		return &sess, identityAllowed(s, thirdauth.Identity{Provider: provider, Primary: id, Aliases: sess.Aliases})
	}
	return nil, false
}

// sessionNames 返回会话对应的身份标识：第一项为主标识（用户名或 提供方:标识），第三方登录另附 提供方:其他标识
func sessionNames(sess *siteSession) []string {
	names := []string{sess.User}
	if provider, _, ok := strings.Cut(sess.User, ":"); ok && !sess.Shared && sess.Cred == "" {
		for _, alias := range sess.Aliases {
			names = append(names, provider+":"+alias)
		}
	}
	return names
}

// sessionVisitor 返回会话对应的访客身份。只有共享用户会话带邮箱、显示名与分组，取当前配置中的值，修改后立即生效；
// 站点用户与第三方登录只有身份标识
func (a *authenticator) sessionVisitor(sess *siteSession) visitor {
	if sess.Shared {
		if u, ok := a.shared.get().users[sess.User]; ok {
			return sharedVisitor(u)
		}
	}
	return visitor{names: sessionNames(sess)}
}

// sessionIdentity 只读取已登录的会话（站点 Cookie 或单点登录 Cookie），不要求登录，用于无需认证的路径识别用户
func (a *authenticator) sessionIdentity(r *http.Request, s Site) visitor {
	if !s.WebAuth {
		return visitor{}
	}
	if sess, ok := a.cookieSession(r, s); ok {
		return a.sessionVisitor(sess)
	}
	if s.SharedUsers {
		if sess, ok := a.ssoSession(r, s); ok {
			return a.sessionVisitor(sess)
		}
	}
	return visitor{}
}

// isBrowser 粗略判断是否为浏览器访问，非浏览器回退到基本认证。
func isBrowser(r *http.Request) bool {
	ua := r.UserAgent()
	return strings.Contains(ua, "Mozilla/") && strings.Contains(r.Header.Get("Accept"), "text/html")
}

// check 执行认证，返回 true 表示放行；否则已写出响应。
func (a *authenticator) check(w http.ResponseWriter, r *http.Request, s Site) bool {
	_, ok := a.checkUser(w, r, s)
	return ok
}

// checkUser 与 check 相同，放行时同时返回访客的身份（见 visitor），基本认证为用户名。
func (a *authenticator) checkUser(w http.ResponseWriter, r *http.Request, s Site) (visitor, bool) {
	ip := clientAddr(r).Addr().String()
	// 已登录后台的管理员免认证（站点开启后台登录免认证时）；网页认证的登录页与第三方登录回调路径仍交给下面处理
	if s.AdminPass && !(s.WebAuth && (r.URL.Path == oauthStart || r.URL.Path == oauthFinish || strings.HasPrefix(r.URL.Path, authPath))) {
		if v, ok := a.adminPassVisitor(r, s); ok {
			return v, true
		}
	}
	if s.WebAuth {
		switch r.URL.Path {
		case oauthStart:
			a.handleOAuthStart(w, r, s, a.oauthEnv())
			return visitor{}, false
		case oauthFinish:
			a.handleOAuthFinish(w, r, s)
			return visitor{}, false
		}
		if strings.HasPrefix(r.URL.Path, authPath) {
			a.handleLogin(w, r, s, ip)
			return visitor{}, false
		}
		if sess, ok := a.cookieSession(r, s); ok {
			return a.sessionVisitor(sess), true
		}
		if s.SharedUsers {
			if sess, ok := a.ssoSession(r, s); ok {
				return a.sessionVisitor(sess), true
			}
		}
		if isBrowser(r) {
			target := authPath + "/login?next=" + url.QueryEscape(r.URL.RequestURI())
			http.Redirect(w, r, target, http.StatusFound)
			return visitor{}, false
		}
	}
	// 基本认证（网页认证对非浏览器的回退）；只配置了第三方身份时非浏览器无法登录。
	// 共享用户只能用 Passkey 登录时不接受其密码（基本认证无法完成 Passkey 验证），站点用户不受影响
	sharedBasic := s.SharedUsers && !a.sharedPasswordOff()
	if len(s.Users) == 0 && !sharedBasic {
		http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
		return visitor{}, false
	}
	if name, pass, ok := r.BasicAuth(); ok {
		// 近期验证通过的凭据直接放行，不再逐个请求做 bcrypt
		if v, hit := a.cachedBasic(s, name, pass); hit {
			return v, true
		}
		key := limitKey(ip)
		if a.reserve(r.Context(), key) != reserveOK {
			w.Header().Set("Retry-After", "1")
			http.Error(w, "429 Too Many Requests", http.StatusTooManyRequests)
			return visitor{}, false
		}
		valid := verifyUser(s.Users, name, pass)
		v := visitor{names: []string{name}}
		// shared 表示按共享用户通过
		shared := false
		if !valid && sharedBasic {
			// 基本认证无法输入动态验证码，启用了 TOTP 的共享用户只能通过网页登录
			if u, ok := a.shared.get().checkPassword(name, pass); ok && u.TOTPSecret == "" {
				valid, shared = true, true
				// 只有按共享用户通过时才带邮箱等信息：与共享用户同名的站点用户优先，不能拿到共享用户的信息
				v = sharedVisitor(u)
			}
		}
		a.release(key, valid)
		if valid {
			// 记下验证通过的凭据，之后同一凭据的请求可在 WAF 之前识别为已认证用户（站点开启信任已认证用户时）
			a.rememberBasic(s, name, pass, shared)
			return v, true
		}
	}
	w.Header().Set("WWW-Authenticate", `Basic realm="Gately", charset="UTF-8"`)
	http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
	return visitor{}, false
}

// loginSrc 是网页认证登录页的主体（外壳与样式见 webpage 包）。设置了 Pending 时在登录卡片上弹出动态验证码对话框。
// 模板内不写中文（包括脚本注释），否则整段会被 i18nsync 当作翻译键；脚本依次处理：显示/隐藏密码、
// 提交后禁用按钮防止重复提交、验证码只保留数字且输满 6 位自动提交。页面不依赖脚本也能正常登录。
// Look 为外观（见 loginpage.go）：设置了 Logo、标题或说明时替换锁形图标与默认文案；OIDC 登录页的副标题仍显示应用名。
// 验证码对话框打开时锁定页面滚动（body:has(.modal)），滚轮和触摸滑动不穿透到下方的登录卡片；屏幕过矮时对话框自身可滚动。
const loginSrc = `{{define "body"}}<section class="card login"{{if .Pending}} aria-hidden="true"{{end}}>
{{if and .Look .Look.Logo}}<div class="icon logo"><img src="{{.Look.Logo}}" alt=""></div>{{else}}<div class="icon"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="16" r="1"/><rect x="3" y="10" width="18" height="12" rx="2"/><path d="M7 10V7a5 5 0 0 1 10 0v3"/></svg></div>{{end}}
<h1>{{if and .Look .Look.Title}}{{.Look.Title}}{{else}}{{.T.title}}{{end}}</h1>
<p class="sub">{{if .Client}}{{printf .T.clientSubtitle .Client}}{{else if and .Look .Look.Subtitle}}{{.Look.Subtitle}}{{else}}{{.T.subtitle}}{{end}}</p>
<div class="chip"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/></svg><span>{{.Host}}</span></div>
{{if and .Error (not .Pending)}}<div class="alert" role="alert"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 8v4"/><path d="M12 16h.01"/></svg><span>{{.Error}}</span></div>{{end}}
{{if .HasPassword}}<form method="post" action="{{.Action}}" data-once>
<div class="fields">
<label class="f"><span>{{.T.username}}</span><div class="ctl"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="5"/><path d="M20 21a8 8 0 0 0-16 0"/></svg><input name="username" value="{{.Username}}" placeholder="{{.T.usernamePh}}" autocomplete="username" autocapitalize="none" spellcheck="false" required{{if not .Username}} autofocus{{end}}></div></label>
<label class="f"><span>{{.T.password}}</span><div class="ctl"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="11" x="3" y="11" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg><input id="pw" name="password" type="password" placeholder="{{.T.passwordPh}}" autocomplete="current-password" required{{if .Username}} autofocus{{end}}><button type="button" class="eye" id="eye" title="{{.T.showPassword}}" aria-label="{{.T.showPassword}}"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2.06 12.35a1 1 0 0 1 0-.7 10.75 10.75 0 0 1 19.88 0 1 1 0 0 1 0 .7 10.75 10.75 0 0 1-19.88 0"/><circle cx="12" cy="12" r="3"/></svg></button></div></label>
</div>
<input type="hidden" name="next" value="{{.Next}}">
<button class="btn primary" type="submit">{{.T.submit}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="m12 5 7 7-7 7"/></svg></button>
</form>{{end}}
{{if .PasswordURL}}<a class="back" href="{{.PasswordURL}}"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2.586 17.414A2 2 0 0 0 2 18.828V21a1 1 0 0 0 1 1h3a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h1a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h.172a2 2 0 0 0 1.414-.586l.814-.814a6.5 6.5 0 1 0-4-4z"/><circle cx="16.5" cy="7.5" r=".5" fill="currentColor"/></svg>{{.T.changePassword}}</a>{{end}}
{{if .Providers}}{{if .HasPassword}}<div class="or">{{.T.or}}</div>{{else}}<div class="gap"></div>{{end}}
<div class="oauth">{{range .Providers}}<a class="btn ghost" href="{{$.StartURL}}?p={{.Key}}&next={{$.Next}}"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2.586 17.414A2 2 0 0 0 2 18.828V21a1 1 0 0 0 1 1h3a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h1a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h.172a2 2 0 0 0 1.414-.586l.814-.814a6.5 6.5 0 1 0-4-4z"/><circle cx="16.5" cy="7.5" r=".5" fill="currentColor"/></svg>{{printf $.T.loginWith .Name}}</a>{{end}}</div>{{end}}
{{if .Passkey}}<div class="pk" id="pk-box" hidden>{{if not .Providers}}{{if .HasPassword}}<div class="or">{{.T.or}}</div>{{else}}<div class="gap"></div>{{end}}{{end}}
<div class="alert" id="pk-err" role="alert" hidden><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 8v4"/><path d="M12 16h.01"/></svg><span id="pk-msg"></span></div>
<button type="button" class="btn {{if and .PasskeyOnly (not .HasPassword)}}primary{{else}}ghost{{end}}" id="pk-login" data-base="{{.PasskeyBase}}" data-next="{{.Next}}" data-fail="{{if .PasskeyOnly}}{{.T.passkeyOnlyFail}}{{else}}{{.T.passkeyFail}}{{end}}" data-cancel="{{.T.passkeyCancel}}"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 10a2 2 0 0 0-2 2c0 1.02-.1 2.51-.26 4"/><path d="M14 13.12c0 2.38 0 6.38-1 8.88"/><path d="M17.29 21.02c.12-.6.43-2.3.5-3.02"/><path d="M2 12a10 10 0 0 1 18-6"/><path d="M2 16h.01"/><path d="M21.8 16c.2-2 .131-5.354 0-6"/><path d="M5 19.5C5.5 18 6 15 6 12a6 6 0 0 1 .34-2"/><path d="M8.65 22c.21-.66.45-1.32.57-2"/><path d="M9 6.8a6 6 0 0 1 9 5.2v2"/></svg>{{.T.passkeyLogin}}</button>
<a class="back" href="{{.PasskeyBase}}"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 10a2 2 0 0 0-2 2c0 1.02-.1 2.51-.26 4"/><path d="M14 13.12c0 2.38 0 6.38-1 8.88"/><path d="M17.29 21.02c.12-.6.43-2.3.5-3.02"/><path d="M2 12a10 10 0 0 1 18-6"/><path d="M2 16h.01"/><path d="M21.8 16c.2-2 .131-5.354 0-6"/><path d="M5 19.5C5.5 18 6 15 6 12a6 6 0 0 1 .34-2"/><path d="M8.65 22c.21-.66.45-1.32.57-2"/><path d="M9 6.8a6 6 0 0 1 9 5.2v2"/></svg>{{if .PasskeyOnly}}{{.T.passkeyFirst}}{{else}}{{.T.passkeyManage}}{{end}}</a></div>
{{if and .PasskeyOnly (not .HasPassword)}}<div class="alert" id="pk-none" role="alert"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 8v4"/><path d="M12 16h.01"/></svg><span>{{.T.passkeyUnsupported}}</span></div>{{end}}{{end}}
</section>
{{if .Pending}}<div class="modal" role="dialog" aria-modal="true" aria-labelledby="totp-title">
<form class="card sheet" method="post" action="{{.Action}}" data-once>
<div class="icon"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/><path d="m9 12 2 2 4-4"/></svg></div>
<h1 id="totp-title">{{.T.totpTitle}}</h1>
<p class="sub">{{.T.totpPrompt}}</p>
<div class="chip"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="5"/><path d="M20 21a8 8 0 0 0-16 0"/></svg><span>{{.Username}}</span></div>
{{if .Error}}<div class="alert" role="alert"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 8v4"/><path d="M12 16h.01"/></svg><span>{{.Error}}</span></div>{{end}}
<input class="otp{{if .Error}} shake{{end}}" id="otp" name="code" inputmode="numeric" pattern="[0-9]{6}" autocomplete="one-time-code" maxlength="6" placeholder="000000" required autofocus aria-label="{{.T.code}}">
<input type="hidden" name="pending" value="{{.Pending}}">
<input type="hidden" name="next" value="{{.Next}}">
<button class="btn primary" type="submit">{{.T.verify}}</button>
<p class="tip">{{.T.totpAuto}}</p>
<a class="back" href="{{.Action}}?next={{.Next}}&amp;u={{.Username}}"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m12 19-7-7 7-7"/><path d="M19 12H5"/></svg>{{.T.back}}</a>
</form></div>{{end}}
<style>
.login .gap{height:24px}
[hidden]{display:none!important}
.pk{margin-top:12px}
.pk .alert{margin:0 0 10px}
.pk .btn.ghost{width:100%}
.pk .back{display:flex;justify-content:center;margin-top:10px}
body:has(.modal){overflow:hidden}
.modal{position:fixed;inset:0;z-index:10;display:grid;place-items:center;padding:16px;overflow:auto;overscroll-behavior:contain;background:rgba(8,18,16,.42);-webkit-backdrop-filter:blur(8px);backdrop-filter:blur(8px);animation:fade .2s ease-out both}
@keyframes fade{from{opacity:0}to{opacity:1}}
.sheet{max-width:380px;text-align:center;animation:pop .25s cubic-bezier(.2,.9,.3,1.2) both}
@keyframes pop{from{opacity:0;transform:scale(.94)}to{opacity:1;transform:none}}
.sheet .icon{margin:0 auto}
.sheet .sub{text-wrap:balance}
.sheet .alert{text-align:left}
.otp{display:block;width:100%;height:60px;margin-top:22px;padding:0 0 0 .55em;border:1px solid var(--line);border-radius:14px;background:var(--input);color:var(--text);text-align:center;font:650 30px/1 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;letter-spacing:.55em;outline:none;transition:border-color .15s,box-shadow .15s}
.otp::placeholder{color:var(--line)}
.otp:focus{border-color:var(--brand);background:var(--card);box-shadow:0 0 0 4px var(--brand-soft)}
.otp.shake{border-color:var(--danger);animation:shake .4s}
@keyframes shake{20%,60%{transform:translateX(-6px)}40%,80%{transform:translateX(6px)}}
.sheet .btn.primary{margin-top:16px}
.tip{margin:12px 0 0;color:var(--faint);font-size:12.5px}
.back{display:inline-flex;align-items:center;gap:6px;margin-top:14px;padding:4px 8px;border-radius:8px;color:var(--muted);text-decoration:none;font-size:13px}
.back:hover{color:var(--text);background:var(--brand-soft)}
.back svg{width:15px;height:15px}
</style>
<script>
(function(){
` + passkeyHelpersJS + `
  var pkb=document.getElementById('pk-login');
  if(pkb&&pk.ok()){
    document.getElementById('pk-box').hidden=false;
    var none=document.getElementById('pk-none');if(none){none.hidden=true;}
    pkb.addEventListener('click',function(){
      var box=document.getElementById('pk-err'),msg=document.getElementById('pk-msg'),base=pkb.dataset.base;
      box.hidden=true;pkb.disabled=true;
      pk.post(base+'/login/begin',{}).then(function(o){
        return pk.get(o).then(function(c){return pk.post(base+'/login/finish',{challenge:o.challenge,next:pkb.dataset.next,credential:c});});
      }).then(function(j){location.replace(j.next||'/');}).catch(function(e){
        pkb.disabled=false;
        msg.textContent=e&&e.server&&e.message?e.message:(e&&e.name==='NotAllowedError'?pkb.dataset.cancel:pkb.dataset.fail);
        box.hidden=false;
      });
    });
  }
  var eye=document.getElementById('eye'),pw=document.getElementById('pw');
  if(eye&&pw){eye.addEventListener('click',function(){pw.type=pw.type==='password'?'text':'password';pw.focus();});}
  document.querySelectorAll('form[data-once]').forEach(function(f){
    f.addEventListener('submit',function(){var b=f.querySelector('button[type=submit]');if(b){setTimeout(function(){b.disabled=true;},0);}});
  });
  var otp=document.getElementById('otp');
  if(otp){
    otp.focus();
    otp.addEventListener('input',function(){
      otp.classList.remove('shake');
      var v=otp.value.replace(/\D/g,'').slice(0,6);
      if(v!==otp.value){otp.value=v;}
      if(v.length===6){otp.form.requestSubmit?otp.form.requestSubmit():otp.form.submit();}
    });
  }
})();
</script>{{end}}`

// loginTexts 为登录页文案，中文为翻译键。
var loginTexts = map[string]string{
	"pageTitle":      "登录",
	"title":          "登录以继续访问",
	"subtitle":       "此站点已开启访问保护，请先验证身份",
	"clientSubtitle": "验证身份后将继续登录 %s",
	"username":       "用户名",
	"usernamePh":     "请输入用户名",
	"password":       "密码",
	"passwordPh":     "请输入密码",
	"showPassword":   "显示或隐藏密码",
	"submit":         "登录",
	"or":             "或使用以下方式",
	"loginWith":      "使用 %s 登录",
	"totpTitle":      "两步验证",
	"totpPrompt":     "打开验证器应用，输入当前显示的 6 位动态验证码",
	"code":           "动态验证码",
	"verify":         "验证",
	"totpAuto":       "输满 6 位后自动提交",
	"back":           "返回重新登录",
	"changePassword": "修改密码",
	"passkeyLogin":   "使用 Passkey 登录",
	"passkeyManage":  "管理 Passkey",
	"passkeyFail":    "Passkey 登录失败，请重试或改用密码登录",
	"passkeyCancel":  "已取消 Passkey 验证",
	// 以下用于共享用户只能用 Passkey 登录时
	"passkeyOnlyFail":    "Passkey 登录失败，请重试",
	"passkeyFirst":       "首次使用？注册 Passkey",
	"passkeyUnsupported": "此站点只能使用 Passkey 登录。当前浏览器不支持 Passkey，请换用较新的浏览器，并通过 HTTPS 访问",
}

func init() {
	webpage.MustRegister("ws-login", loginSrc)
}

// safeNext 只允许站内相对路径，防止开放重定向。
func safeNext(next string) string {
	if next == "" || next[0] != '/' || strings.ContainsRune(next, '\\') {
		return "/"
	}
	if len(next) > 1 && next[1] == '/' {
		return "/"
	}
	for _, c := range next {
		if c < 0x20 || c == 0x7f {
			return "/"
		}
	}
	u, err := url.Parse(next)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil || strings.HasPrefix(u.Path, authPath) {
		return "/"
	}
	return next
}

// loginProvider 是登录页展示的第三方登录入口。
type loginProvider struct{ Key, Name string }

// siteProviders 返回站点允许、且已配置的第三方登录提供方。
func (a *authenticator) siteProviders(s Site) []loginProvider {
	env := a.oauthEnv()
	if env.callbackBase == "" {
		return nil
	}
	var out []loginProvider
	for _, p := range thirdauth.Providers(s.OAuthUsers, env.providers) {
		out = append(out, loginProvider{Key: p.Key, Name: p.DisplayName()})
	}
	return out
}

// totpStep 是密码校验通过、等待输入动态验证码时签发的凭据：验证码步骤无需再次提交密码。
// 绑定用户凭据指纹、域名与站点，修改密码或 TOTP 后立即失效。
type totpStep struct {
	User  string `json:"u"`
	Cred  string `json:"c"`
	Host  string `json:"h"`
	Scope string `json:"s"`
}

// totpStepTTL 为输入动态验证码的时限。
const totpStepTTL = 5 * time.Minute

func (a *authenticator) handleLogin(w http.ResponseWriter, r *http.Request, s Site, ip string) {
	host := hostOnly(r.Host)
	base := s.authPrefix()
	if a.serveLookAsset(w, r, base) {
		return
	}
	if r.URL.Path == base+passwordSuffix {
		a.handlePassword(w, r, s, ip)
		return
	}
	if r.URL.Path == base+passkeyPath || strings.HasPrefix(r.URL.Path, base+passkeyPath+"/") {
		a.handlePasskey(w, r, s, ip)
		return
	}
	// 站点用户始终可用密码登录；共享用户只能用 Passkey 登录时不提供密码表单
	hasPassword := len(s.Users) > 0 || (s.SharedUsers && !a.sharedPasswordOff())
	providers := a.siteProviders(s)
	data := map[string]any{
		"Host": host, "Action": base + "/login", "Next": safeNext(r.URL.Query().Get("next")), "Client": s.loginClient,
		"HasPassword": hasPassword, "Providers": providers, "StartURL": oauthStart,
		// 从验证码对话框返回时带回用户名，免得重新输入
		"Username": r.URL.Query().Get("u"),
	}
	if authKind, _ := a.selfServiceKinds(s); authKind {
		data["PasswordURL"] = base + passwordSuffix
	}
	if a.passkeyOffered(r, s) {
		data["Passkey"], data["PasskeyBase"] = true, base+passkeyPath
		data["PasskeyOnly"] = a.sharedPasswordOff()
	} else if s.SharedUsers && a.sharedPasswordOff() && !hasPassword && len(providers) == 0 {
		// 用 IP 访问，或默认站点、通配域名站点：不能使用 Passkey，登录页没有任何可用的登录方式，说明原因
		data["Error"] = "此站点只能使用 Passkey 登录，当前访问地址不支持 Passkey，请联系管理员"
	}
	if r.URL.Path == base+"/logout" {
		// 放行入口：退出登录时一并撤销该用户为当前地址登记的放行
		if s.KnockGrant.Rule != "" {
			if v := a.sessionIdentity(r, s); len(v.names) > 0 {
				a.revokeKnockOnLogout(s, clientAddr(r).Addr(), v.names[0])
			}
		}
		http.SetCookie(w, &http.Cookie{Name: cookieName(s), Value: "", Path: "/", MaxAge: -1})
		if domain := a.shared.get().ssoFor(host); domain != "" && s.SharedUsers {
			// 单点登录的会话写在父域，退出时一并清除
			http.SetCookie(w, &http.Cookie{Name: ssoCookie, Value: "", Path: "/", Domain: domain, MaxAge: -1})
		}
		http.Redirect(w, r, base+"/login", http.StatusFound)
		return
	}
	status := http.StatusOK
	if r.Method == http.MethodPost && !hasPassword {
		// 登录页没有密码表单（只能用 Passkey 或第三方登录）：不校验提交的密码与验证码步骤，也不计入失败次数
		data["Error"], status = "此站点不支持密码登录", http.StatusForbidden
	} else if r.Method == http.MethodPost {
		_ = r.ParseForm()
		data["Next"] = safeNext(r.PostForm.Get("next"))
		next, _ := data["Next"].(string)
		key := limitKey(ip)
		if !sameOriginPost(r) {
			// 其他网站代为提交的登录表单（登录 CSRF）：不校验密码，也不计入失败次数
			data["Error"] = "请求来源无效，请刷新登录页后重试"
			status = http.StatusForbidden
		} else if res := a.reserve(r.Context(), key); res != reserveOK {
			data["Error"] = reserveDenyText(res)
			if res == reserveBusy {
				// 同一来源同时登录的请求过多：不是密码错误，也不计入失败次数
				status = http.StatusTooManyRequests
				w.Header().Set("Retry-After", "1")
			}
		} else if token := r.PostForm.Get("pending"); token != "" && s.SharedUsers && !a.sharedPasswordOff() {
			// 第二步：校验动态验证码
			u, msg, expired := a.finishTOTPStep(token, host, s, r.PostForm.Get("code"))
			a.release(key, msg == "")
			if msg == "" {
				a.issueSharedSession(w, r, s, u)
				http.Redirect(w, r, next, http.StatusFound)
				return
			}
			data["Error"] = msg
			if !expired {
				// 验证码错误时保持在验证码对话框，凭据仍在有效期内可继续输入
				data["Pending"], data["Username"] = token, u.Name
			}
		} else {
			user := r.PostForm.Get("username")
			pass := r.PostForm.Get("password")
			valid := len(s.Users) > 0 && verifyUser(s.Users, user, pass)
			msg := "用户名或密码错误"
			var shared AuthUser
			needCode := false
			if !valid && s.SharedUsers && !a.sharedPasswordOff() {
				var errMsg string
				shared, errMsg, needCode = a.loginShared(user, pass, r.PostForm.Get("code"))
				valid = errMsg == ""
				if !valid {
					msg = errMsg
				}
			}
			// 密码正确但需要验证码：本次校验不计入失败次数，转入验证码对话框
			a.release(key, valid || needCode)
			switch {
			case valid:
				if shared.Name != "" {
					a.issueSharedSession(w, r, s, shared)
				} else {
					a.issueSession(w, r, s, user)
				}
				http.Redirect(w, r, next, http.StatusFound)
				return
			case needCode:
				data["Pending"] = a.signBlob("totp-step", totpStep{User: shared.Name, Cred: a.sharedCred(shared), Host: host, Scope: s.scope}, totpStepTTL)
				data["Username"] = shared.Name
			default:
				data["Error"] = msg
				data["Username"] = user
			}
		}
	}
	if _, failed := data["Error"]; failed && r.Method == http.MethodPost && status == http.StatusOK {
		status = http.StatusUnauthorized
	}
	lang := i18n.RequestLang(r)
	if msg, ok := data["Error"].(string); ok {
		data["Error"] = i18n.Tr(lang, msg)
	}
	data["PageTitle"] = i18n.Tr(lang, loginTexts["pageTitle"]) + " · " + host
	data["Look"] = a.pageLook(s, host, lang)
	webpage.Render(w, status, "ws-login", lang, loginTexts, data)
}

// sameOriginPost 判断表单是否由本域名的页面提交：有 Origin 头时其域名需与请求的域名一致（Origin: null 视为跨站），
// 没有 Origin 时再看 Referer；两者都没有（老旧客户端、脚本）时放行，以免影响非浏览器的登录。
func sameOriginPost(r *http.Request) bool {
	src := r.Header.Get("Origin")
	if src == "" {
		src = r.Header.Get("Referer")
		if src == "" {
			return true
		}
	}
	u, err := url.Parse(src)
	if err != nil || u.Host == "" {
		return false
	}
	return hostOnly(u.Host) == hostOnly(r.Host)
}

// finishTOTPStep 校验验证码步骤的凭据与动态验证码；expired 为 true 表示凭据无效或已过期，需要重新输入密码。
func (a *authenticator) finishTOTPStep(token, host string, s Site, code string) (u AuthUser, msg string, expired bool) {
	var st totpStep
	if err := a.verifyBlob("totp-step", token, &st); err != nil || st.Host != host || st.Scope != s.scope {
		return AuthUser{}, "验证已超时，请重新登录", true
	}
	u, ok := a.shared.get().users[st.User]
	if !ok || u.TOTPSecret == "" || !hmac.Equal([]byte(st.Cred), []byte(a.sharedCred(u))) {
		return AuthUser{}, "验证已超时，请重新登录", true
	}
	if msg := a.checkTOTP(u, code); msg != "" {
		return u, msg, false
	}
	return u, "", false
}

// hostOnly 去掉 Host 中的端口、IPv6 方括号与末尾的点，并转为小写。
func hostOnly(h string) string {
	h = strings.ToLower(h)
	if i := strings.LastIndexByte(h, ':'); i > 0 && !strings.HasSuffix(h, "]") {
		h = h[:i]
	}
	// 完全限定写法 example.com. 与 example.com 是同一个域名，去掉尾点后再匹配站点，
	// 与 TLS SNI 的处理一致，避免带尾点的请求落到默认站点
	return strings.TrimSuffix(strings.Trim(h, "[]"), ".")
}

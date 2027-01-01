package webservice

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/webauthn/webauthntest"
)

// 仅 Passkey 登录（passkeyOnly，issue #252）：共享用户的密码只能用来在当前域名下注册第一个 Passkey。

var pkBrowser = map[string]string{"User-Agent": "Mozilla/5.0", "Accept": "text/html"}

// formLogin 向 host 的登录页提交表单，返回状态码与是否得到会话 Cookie。
func (e *pkEnv) formLogin(host string, form url.Values) (int, bool) {
	e.t.Helper()
	req, _ := http.NewRequest("POST", "http://"+e.addr+authPath+"/login", strings.NewReader(form.Encode()))
	req.Host = host
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := noRedirect().Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp.StatusCode, len(resp.Cookies()) > 0
}

// basic 以基本认证（非浏览器）访问 host，返回响应。
func (e *pkEnv) basic(host, user, pass string) *http.Response {
	e.t.Helper()
	req, _ := http.NewRequest("GET", "http://"+e.addr+"/", nil)
	req.Host = host
	req.SetBasicAuth(user, pass)
	resp, err := noRedirect().Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	resp.Body.Close()
	return resp
}

// verify 用 key 在 host 的管理页验证身份。
func (e *pkEnv) verify(host string, key *webauthntest.SoftKey) (*http.Response, map[string]any) {
	e.t.Helper()
	resp, opts := e.post(host, "/manage/verify/begin", "http://"+host, map[string]string{})
	if resp.StatusCode != 200 {
		return resp, opts
	}
	ch := opts["challenge"].(string)
	return e.post(host, "/manage/verify/finish", "http://"+host, map[string]any{"challenge": ch, "credential": key.Assert(opts["rpId"].(string), ch, "http://"+host)})
}

// 开启后登录页、基本认证（含此前缓存的凭据）、验证码步骤与自助改密都不再接受共享用户的密码；关闭后恢复。
func TestPasskeyOnlyRejectsPassword(t *testing.T) {
	secret := auth.NewTOTPSecret()
	e := newPKEnv(t, []AuthUser{pkAlice, {Name: "bob", Password: "bob-password", TOTPSecret: secret}}, "")
	e.a.selfAuth.Store(true)
	if r := e.basic("a.test", "alice", "alice-password"); r.StatusCode != 200 {
		t.Fatalf("开启前基本认证应通过: %d", r.StatusCode)
	}
	site := Site{SharedUsers: true, TrustAuthUsers: true}
	e.a.rememberBasic(site, "alice", "alice-password", true)
	trusted := httptest.NewRequest("GET", "/", nil)
	trusted.SetBasicAuth("alice", "alice-password")
	if !e.a.trustedBasic(trusted, site) {
		t.Fatal("开启前缓存的凭据应受信任")
	}
	// 开启前签发的验证码步骤凭据
	bob := e.a.shared.get().users["bob"]
	_, page := get(t, noRedirect(), e.addr, "a.test", authPath+"/login", pkBrowser)
	if !strings.Contains(page, `name="password"`) {
		t.Fatal("开启前登录页应有密码表单")
	}

	e.a.passkeyOnly.Store(true)
	for name, form := range map[string]url.Values{
		"密码":     {"username": {"alice"}, "password": {"alice-password"}},
		"密码与验证码": {"username": {"bob"}, "password": {"bob-password"}, "code": {totpNow(secret)}},
		"验证码步骤":  {"pending": {e.a.signBlob("totp-step", totpStep{User: "bob", Cred: e.a.sharedCred(bob), Host: "a.test"}, totpStepTTL)}, "code": {totpNow(secret)}},
	} {
		if code, cookie := e.formLogin("a.test", form); code != http.StatusForbidden || cookie {
			t.Fatalf("%s登录应被拒绝: %d cookie=%v", name, code, cookie)
		}
	}
	if r := e.basic("a.test", "alice", "alice-password"); r.StatusCode != 401 || r.Header.Get("WWW-Authenticate") != "" {
		t.Fatalf("基本认证（含缓存的凭据）应被拒绝且不再提示输入: %d", r.StatusCode)
	}
	if e.a.trustedBasic(trusted, site) {
		t.Fatal("缓存的基本认证凭据不应再受信任")
	}
	resp, page := get(t, noRedirect(), e.addr, "a.test", authPath+"/login", pkBrowser)
	if resp.StatusCode != 200 || strings.Contains(page, `name="password"`) || strings.Contains(page, authPath+passwordSuffix) {
		t.Fatal("登录页不应有密码表单与改密入口")
	}
	if !strings.Contains(page, `class="btn primary" id="pk-login"`) || !strings.Contains(page, `id="pk-none"`) || strings.Contains(page, "改用密码") {
		t.Fatal("登录页应以 Passkey 为主按钮，并带有浏览器不支持时的说明")
	}
	if resp, _ := get(t, noRedirect(), e.addr, "a.test", authPath+passwordSuffix, pkBrowser); resp.StatusCode != 404 {
		t.Fatalf("改密页应返回 404: %d", resp.StatusCode)
	}

	// 只留下 passkeyOnly（手工编辑配置）时不生效，避免所有人都无法登录
	e.a.passkeyOn.Store(false)
	if code, cookie := e.formLogin("a.test", url.Values{"username": {"alice"}, "password": {"alice-password"}}); code != 302 || !cookie {
		t.Fatalf("Passkey 登录关闭时应仍可用密码登录: %d", code)
	}
}

// 首个 Passkey 凭密码注册，之后密码不能再进入管理页；已有 Passkey 与密码错误的响应相同，不泄露密码是否正确。
func TestPasskeyOnlyEnrolment(t *testing.T) {
	e := newPKEnv(t, []AuthUser{pkAlice}, "")
	e.a.passkeyOnly.Store(true)
	host, origin := "a.test", "http://a.test"
	tok := e.token(host, "alice", "alice-password", "")
	k1 := webauthntest.New()
	resp, out := e.register(host, tok, "first", k1)
	if resp.StatusCode != 200 {
		t.Fatalf("首个 Passkey 应可凭密码注册: %d %v", resp.StatusCode, out)
	}
	fresh, _ := out["token"].(string)
	// 原密码令牌不能再注册或删除
	if resp, _ := e.register(host, tok, "attacker", webauthntest.New()); resp.StatusCode != 401 {
		t.Fatalf("密码令牌注册首个后应失效: %d", resp.StatusCode)
	}
	if resp, _ := e.post(host, "/manage/delete", origin, map[string]string{"token": tok, "id": k1.ID()}); resp.StatusCode != 401 {
		t.Fatalf("密码令牌不能删除: %d", resp.StatusCode)
	}
	good, goodOut := e.post(host, "/manage/auth", origin, map[string]string{"username": "alice", "password": "alice-password"})
	bad, badOut := e.post(host, "/manage/auth", origin, map[string]string{"username": "alice", "password": "wrong"})
	if good.StatusCode != 401 || bad.StatusCode != 401 || goodOut["error"] != badOut["error"] {
		t.Fatalf("已有 Passkey 时密码应被拒绝，且与密码错误无法区分: %v / %v", goodOut, badOut)
	}
	// 换发的令牌与用 Passkey 验证得到的令牌都可以继续管理
	k2 := webauthntest.New()
	if resp, out := e.register(host, fresh, "second", k2); resp.StatusCode != 200 {
		t.Fatalf("换发的令牌应可继续添加: %d %v", resp.StatusCode, out)
	}
	resp, out = e.verify(host, k2)
	if resp.StatusCode != 200 || len(out["passkeys"].([]any)) != 2 {
		t.Fatalf("用 Passkey 验证身份失败: %d %v", resp.StatusCode, out)
	}
	byKey := out["token"].(string)
	if resp, _ := e.post(host, "/manage/delete", origin, map[string]string{"token": byKey, "id": k1.ID()}); resp.StatusCode != 200 {
		t.Fatalf("应可删除其他 Passkey: %d", resp.StatusCode)
	}
	// fresh 由 k1 签发，k1 删除后失效；最后一个不能删除
	if resp, _ := e.post(host, "/manage/begin", origin, map[string]string{"token": fresh}); resp.StatusCode != 401 {
		t.Fatalf("Passkey 删除后由它签发的令牌应失效: %d", resp.StatusCode)
	}
	if resp, _ := e.post(host, "/manage/delete", origin, map[string]string{"token": byKey, "id": k2.ID()}); resp.StatusCode != 400 || len(e.stored("alice")) != 1 {
		t.Fatalf("最后一个 Passkey 不能删除: %d", resp.StatusCode)
	}
	if resp, _ := e.login(host, k2); resp.StatusCode != 200 || !e.cookieWorks(host, resp) {
		t.Fatal("Passkey 应可登录")
	}
}

// 没有单点登录域时各站点分别注册：在 a.test 已有 Passkey 的用户仍能在 b.test 凭密码注册首个，
// 但该密码令牌不能删除 a.test 的 Passkey；同一单点登录域下则不能再凭密码注册。
func TestPasskeyOnlyPerDomain(t *testing.T) {
	e := newPKEnv(t, []AuthUser{pkAlice}, "example.test")
	e.a.passkeyOnly.Store(true)
	ka := webauthntest.New()
	if resp, out := e.register("a.test", e.token("a.test", "alice", "alice-password", ""), "a", ka); resp.StatusCode != 200 {
		t.Fatalf("注册失败: %v", out)
	}
	tokB := e.token("b.test", "alice", "alice-password", "")
	if resp, _ := e.post("b.test", "/manage/delete", "http://b.test", map[string]string{"token": tokB, "id": ka.ID()}); resp.StatusCode != 400 {
		t.Fatalf("密码令牌不能删除其他域名的 Passkey: %d", resp.StatusCode)
	}
	if resp, out := e.register("b.test", tokB, "b", webauthntest.New()); resp.StatusCode != 200 {
		t.Fatalf("应可在 b.test 注册首个: %v", out)
	}
	sso := webauthntest.New()
	if resp, out := e.register("a.example.test", e.token("a.example.test", "alice", "alice-password", ""), "sso", sso); resp.StatusCode != 200 {
		t.Fatalf("单点登录域下注册失败: %v", out)
	}
	if resp, _ := e.post("b.example.test", "/manage/auth", "http://b.example.test", map[string]string{"username": "alice", "password": "alice-password"}); resp.StatusCode != 401 {
		t.Fatalf("同一单点登录域下已有 Passkey，密码应被拒绝: %d", resp.StatusCode)
	}
	if resp, _ := e.verify("b.example.test", sso); resp.StatusCode != 200 {
		t.Fatalf("同一单点登录域下应可用 Passkey 验证: %d", resp.StatusCode)
	}
}

// 同一密码令牌并发注册时只有一个成功，不能抢先下发挑战绕过首个限制。
func TestPasskeyOnlyConcurrentFirst(t *testing.T) {
	e := newPKEnv(t, []AuthUser{pkAlice}, "")
	e.a.passkeyOnly.Store(true)
	host, origin := "a.test", "http://a.test"
	tok := e.token(host, "alice", "alice-password", "")
	bodies := make([]any, 6)
	for i := range bodies {
		_, opts := e.post(host, "/manage/begin", origin, map[string]string{"token": tok})
		ch := opts["challenge"].(string)
		bodies[i] = map[string]any{"token": tok, "challenge": ch, "credential": webauthntest.New().Register(host, ch, origin)}
	}
	var wg sync.WaitGroup
	for _, b := range bodies {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e.post(host, "/manage/finish", origin, b)
		}()
	}
	wg.Wait()
	if n := len(e.stored("alice")); n != 1 {
		t.Fatalf("只应注册成功一个: %d", n)
	}
}

// 管理页的 Passkey 验证只在开启后提供，挑战与登录不通用。
func TestPasskeyOnlyVerifyChallengeKind(t *testing.T) {
	e := newPKEnv(t, []AuthUser{pkAlice}, "")
	host, origin := "a.test", "http://a.test"
	key := webauthntest.New()
	e.register(host, e.token(host, "alice", "alice-password", ""), "k", key)
	if resp, _ := e.verify(host, key); resp.StatusCode != 404 {
		t.Fatalf("未开启时应返回 404: %d", resp.StatusCode)
	}
	e.a.passkeyOnly.Store(true)
	_, opts := e.post(host, "/login/begin", origin, map[string]string{})
	ch := opts["challenge"].(string)
	if resp, _ := e.post(host, "/manage/verify/finish", origin, map[string]any{"challenge": ch, "credential": key.Assert(host, ch, origin)}); resp.StatusCode != 401 {
		t.Fatalf("登录挑战不能用于管理页: %d", resp.StatusCode)
	}
	_, opts = e.post(host, "/manage/verify/begin", origin, map[string]string{})
	ch = opts["challenge"].(string)
	if resp, _ := e.post(host, "/login/finish", origin, map[string]any{"challenge": ch, "credential": key.Assert(host, ch, origin)}); resp.StatusCode != 401 {
		t.Fatalf("管理页挑战不能用于登录: %d", resp.StatusCode)
	}
}

// 站点用户不受影响：同一站点上站点用户仍可用密码与基本认证登录，共享用户不行；不支持 Passkey 的地址说明原因。
func TestPasskeyOnlyKeepsSiteUsers(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("backend")) }))
	defer backend.Close()
	l := Listener{
		Sites:   []Site{{Enable: true, Key: "m", Domains: []string{"m.test"}, Targets: []string{backend.URL}, WebAuth: true, SharedUsers: true, Users: []string{"local:local-pass"}}},
		Default: Site{Enable: true, Targets: []string{backend.URL}, WebAuth: true, SharedUsers: true},
	}
	addr, r := startRunner(t, l, nil, nil)
	users, _ := normalizeAuthUsers([]AuthUser{pkAlice}, nil)
	r.auth.shared.set(users, nil)
	r.auth.passkeyOn.Store(true)
	r.auth.passkeyOnly.Store(true)
	e := &pkEnv{t: t, addr: addr, a: r.auth}
	if code, cookie := e.formLogin("m.test", url.Values{"username": {"local"}, "password": {"local-pass"}}); code != 302 || !cookie {
		t.Fatalf("站点用户应可用密码登录: %d", code)
	}
	if code, cookie := e.formLogin("m.test", url.Values{"username": {"alice"}, "password": {"alice-password"}}); code != 401 || cookie {
		t.Fatalf("共享用户的密码应被拒绝: %d", code)
	}
	if r := e.basic("m.test", "local", "local-pass"); r.StatusCode != 200 {
		t.Fatalf("站点用户应可用基本认证: %d", r.StatusCode)
	}
	if r := e.basic("m.test", "alice", "alice-password"); r.StatusCode != 401 {
		t.Fatalf("共享用户的基本认证应被拒绝: %d", r.StatusCode)
	}
	resp, page := get(t, noRedirect(), addr, "other.test", authPath+"/login", pkBrowser)
	if resp.StatusCode != 200 || !strings.Contains(page, `class="alert"`) || strings.Contains(page, `id="pk-login"`) {
		t.Fatalf("默认站点应说明不支持 Passkey: %d", resp.StatusCode)
	}
}

// 设置接口：passkeyOnly 省略时保留，未同时开启 passkeyLogin 时拒绝且不改动配置。
func TestPasskeyOnlySetting(t *testing.T) {
	m := pkModule(t)
	call := func(h http.HandlerFunc, body map[string]any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		rec := httptest.NewRecorder()
		r := httptest.NewRequest("PUT", "/", strings.NewReader(string(raw)))
		r.Header.Set("Content-Type", "application/json")
		h(rec, r)
		return rec
	}
	users := func(extra map[string]any) *httptest.ResponseRecorder {
		body := map[string]any{"authUsers": maskAuthUsers(m.cfg.Settings.AuthUsers), "passkeyLogin": true}
		for k, v := range extra {
			body[k] = v
		}
		return call(m.handlePutUsers, body)
	}
	rec := users(map[string]any{"passkeyOnly": true})
	var view struct {
		PasskeyOnly bool `json:"passkeyOnly"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil || rec.Code != 200 || !view.PasskeyOnly || !m.auth.sharedPasswordOff() {
		t.Fatalf("开启后应立即生效并在响应中返回: %d %s", rec.Code, rec.Body.String())
	}
	if rec := users(nil); rec.Code != 200 || !m.auth.sharedPasswordOff() {
		t.Fatalf("PUT /users 省略时应保留: %d", rec.Code)
	}
	settings := func(extra map[string]any) *httptest.ResponseRecorder {
		body := map[string]any{"trustedProxies": []string{}, "oauthProviders": []string{}}
		for k, v := range extra {
			body[k] = v
		}
		return call(m.handlePutSettings, body)
	}
	if rec := settings(nil); rec.Code != 200 || !m.auth.sharedPasswordOff() {
		t.Fatalf("PUT /settings 省略时应保留: %d %s", rec.Code, rec.Body.String())
	}
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"users":    users(map[string]any{"passkeyLogin": false}),
		"settings": settings(map[string]any{"passkeyLogin": false}),
	} {
		if rec.Code != 400 || !m.auth.sharedPasswordOff() || !m.cfg.Settings.PasskeyLogin {
			t.Fatalf("%s: 只关闭 Passkey 登录应被拒绝: %d", name, rec.Code)
		}
	}
	if rec := users(map[string]any{"passkeyLogin": false, "passkeyOnly": false}); rec.Code != 200 || m.auth.sharedPasswordOff() {
		t.Fatalf("同时关闭应成功: %d", rec.Code)
	}
}

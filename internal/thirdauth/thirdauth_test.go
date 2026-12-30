package thirdauth

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAllowed(t *testing.T) {
	entries := []string{"github:15172899 # VanJay", "Google:A@B.c", "qq:*"}
	cases := []struct {
		id   Identity
		want bool
	}{
		{Identity{Provider: "github", Primary: "renamed", Aliases: []string{"15172899"}}, true},
		{Identity{Provider: "github", Primary: "VanJay"}, false},
		{Identity{Provider: "google", Primary: "a@b.c"}, true},
		{Identity{Provider: "google", Primary: "sub1", Aliases: []string{}}, false},
		{Identity{Provider: "qq", Primary: "anything"}, true},
		{Identity{Provider: "weibo", Primary: "x"}, false},
	}
	for _, c := range cases {
		if got := Allowed(entries, c.id); got != c.want {
			t.Errorf("%+v: got %v want %v", c.id, got, c.want)
		}
	}
	if err := ValidateEntries([]string{"github"}); err == nil {
		t.Error("缺少标识应校验失败")
	}
	if p, v, ok := ParseEntry("qq:UID_X  # 备注"); !ok || p != "qq" || v != "UID_X" {
		t.Errorf("备注应被忽略: %q %q %v", p, v, ok)
	}
}

func TestLuckyResolve(t *testing.T) {
	ids := LuckyIdentities{List: []LuckyIdentity{
		{Key: "a", Enable: true, Type: "GitHub", ID: "1", Name: "me"},
		{Key: "b", Enable: false, Type: "qq", ID: "2"},
		{Key: "c", Enable: true, Type: "google", ID: "3", Name: "n", EMail: "e@x.y"},
	}}
	got, missing := ids.Resolve([]string{"a", "b", "zzz", "c"}, false)
	if strings.Join(got, "|") != "github:1 # me|google:3 # n e@x.y" || missing != 1 {
		t.Errorf("按 Key 解析: %q missing=%d", got, missing)
	}
	all, _ := ids.Resolve(nil, true)
	if len(all) != 2 {
		t.Errorf("全部身份应只含启用项: %q", all)
	}
}

func TestQQExchange(t *testing.T) {
	var gotRedirect string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			gotRedirect = r.URL.Query().Get("redirect_uri")
			if r.URL.Query().Get("client_secret") != "sec" || r.URL.Query().Get("code") != "c1" {
				_ = json.NewEncoder(w).Encode(map[string]any{"error": 100010, "error_description": "bad"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "AT", "expires_in": 7776000})
		case "/me":
			if r.URL.Query().Get("access_token") != "AT" {
				_ = json.NewEncoder(w).Encode(map[string]any{"error": 100016})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"client_id": "id", "openid": "UID_ABC"})
		}
	}))
	defer srv.Close()
	old := Endpoints
	Endpoints.QQ.Authorize, Endpoints.QQ.Token, Endpoints.QQ.Me = srv.URL+"/authorize", srv.URL+"/token", srv.URL+"/me"
	defer func() { Endpoints = old }()

	p := Provider{Key: "qq", Type: TypeQQ, ClientID: "id", ClientSecret: "sec"}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	au, err := p.AuthorizeURL(context.Background(), "https://x/cb", "st")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(au)
	if u.Query().Get("response_type") != "code" || u.Query().Get("scope") != "get_user_info" || u.Query().Get("state") != "st" {
		t.Errorf("QQ 授权地址参数错误: %s", au)
	}
	id, err := p.Exchange(context.Background(), "c1", "https://x/cb")
	if err != nil || id.String() != "qq:UID_ABC" || gotRedirect != "https://x/cb" {
		t.Fatalf("QQ 换取身份: %+v %v", id, err)
	}
	if _, err := p.Exchange(context.Background(), "bad", "https://x/cb"); err == nil {
		t.Error("授权码错误应失败")
	}
}

func TestGoogleDefaultsIssuer(t *testing.T) {
	p := Provider{Key: "google", Type: TypeGoogle, ClientID: "i", ClientSecret: "s"}
	if err := p.Validate(); err != nil || p.Issuer != GoogleIssuer {
		t.Errorf("Google 应自动使用固定 Issuer: %v %q", err, p.Issuer)
	}
}

func TestGoogleUsesBuiltinEndpoints(t *testing.T) {
	p := Provider{Key: "google", Type: TypeGoogle, ClientID: "i", ClientSecret: "s"}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	// 校验后 Issuer 已被填充，仍应使用内置端点而不访问发现文档
	u, err := p.AuthorizeURL(context.Background(), "https://g.example.com/cb", "st")
	if err != nil || !strings.HasPrefix(u, googleConfig.AuthorizationEndpoint+"?") || !strings.Contains(u, "prompt=select_account") {
		t.Errorf("Google 应使用内置授权端点: %v %q", err, u)
	}
}

func TestProviderProxy(t *testing.T) {
	// 代理服务器直接应答：提供方地址使用不可解析的域名，只有经过代理才能成功
	var proxied []string
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxied = append(proxied, r.URL.Host+r.URL.Path)
		switch r.URL.Path {
		case "/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "AT"})
		case "/me":
			_ = json.NewEncoder(w).Encode(map[string]string{"openid": "UID_P"})
		}
	}))
	defer proxy.Close()
	old := Endpoints
	Endpoints.QQ.Token, Endpoints.QQ.Me = "http://qq.invalid/token", "http://qq.invalid/me"
	defer func() { Endpoints = old }()

	p := Provider{Key: "qq", Type: TypeQQ, ClientID: "id", ClientSecret: "sec", Proxy: " " + proxy.URL + " "}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	id, err := p.Exchange(context.Background(), "c1", "https://x/cb")
	if err != nil || id.String() != "qq:UID_P" || strings.Join(proxied, ",") != "qq.invalid/token,qq.invalid/me" {
		t.Fatalf("应经代理换取身份: %+v %v %q", id, err, proxied)
	}

	bad := Provider{Key: "qq", Type: TypeQQ, ClientID: "id", ClientSecret: "sec", Proxy: "127.0.0.1:7890"}
	if err := bad.Validate(); err == nil {
		t.Error("缺少协议的代理地址应校验失败")
	}
}

// TestLoginSecrets 验证 Secrets 按登录方式标识返回 Client Secret 明文，Masked 不影响原配置。
func TestLoginSecrets(t *testing.T) {
	c := LoginConfig{Providers: []Provider{{Key: "github", ClientSecret: "s1"}, {Key: "corp", ClientSecret: "s2"}}}
	if c.Masked().Providers[0].ClientSecret != "********" {
		t.Fatal("Masked 应脱敏 Client Secret")
	}
	got := c.Secrets()
	if len(got) != 2 || got["github"] != "s1" || got["corp"] != "s2" {
		t.Fatalf("应按标识返回 Client Secret 明文: %v", got)
	}
}

// 身份表来自导入的文件：通配、空标识以及会被当成备注或拆成多项的写法都不能转换为允许列表项。
func TestLuckyEntryRejectsWildcard(t *testing.T) {
	for _, id := range []LuckyIdentity{
		{Type: "github", ID: "*"},
		{Type: "github", ID: ""},
		{Type: "", ID: "1"},
		{Type: "github", ID: " * "},
		{Type: "github", ID: "1 2"},
		{Type: "github", ID: "1\ngithub:*"},
		{Type: "github", ID: "1\t"},
		{Type: "github", ID: "1#x"},
		{Type: "github:*", ID: "1"},
		{Type: "git hub", ID: "1"},
	} {
		if e, ok := id.Entry(); ok {
			t.Errorf("%+v 不应转换为允许列表项，实际 %q", id, e)
		}
	}
	e, ok := LuckyIdentity{Type: "GitHub", ID: "15172899", Name: "a\nb", EMail: "x@y.z"}.Entry()
	if !ok || e != "github:15172899 # a b x@y.z" {
		t.Fatalf("有效身份: %q %v", e, ok)
	}
	// 含 * 的普通标识（不是单独一个 *）不受影响
	if e, ok := (LuckyIdentity{Type: "qq", ID: "UID*X"}).Entry(); !ok || e != "qq:UID*X" {
		t.Fatalf("含星号的标识: %q %v", e, ok)
	}
	ids := LuckyIdentities{List: []LuckyIdentity{
		{Key: "a", Enable: true, Type: "github", ID: "1"},
		{Key: "b", Enable: true, Type: "github", ID: "*"},
		{Key: "c", Enable: false, Type: "github", ID: "*"},
	}}
	got, missing := ids.Resolve(nil, true)
	if strings.Join(got, "|") != "github:1" || missing != 1 {
		t.Fatalf("解析全部身份应跳过通配: %q missing=%d", got, missing)
	}
	got, missing = ids.Resolve([]string{"a", "b", "c", "zz"}, false)
	if strings.Join(got, "|") != "github:1" || missing != 2 {
		t.Fatalf("按 Key 解析应跳过通配: %q missing=%d", got, missing)
	}
}

func TestBuildOIDCIdentity(t *testing.T) {
	const sub = "5b60cd4f-eaf6-4000-825e-603a69ac4914"
	cases := []struct {
		name, claim, sub, email, verified, username string
		primary                                     string
		aliases                                     []string
		wantErr                                     bool
	}{
		{"auto 邮箱已验证", "", sub, "A@QQ.com", "true", "alice", "a@qq.com", []string{sub}, false},
		{"auto 字符串 true", "auto", sub, "a@qq.com", `"true"`, "", "a@qq.com", []string{sub}, false},
		{"auto 未验证退回 sub", "auto", sub, "a@qq.com", "", "", sub, nil, false},
		{"email 固定邮箱", "email", sub, "a@qq.com", "true", "alice", "a@qq.com", []string{sub}, false},
		{"email 未验证拒绝", "email", sub, "a@qq.com", "false", "", "", nil, true},
		{"sub 固定 sub 且已验证邮箱作别名", "sub", sub, "a@qq.com", "true", "alice", sub, []string{"a@qq.com"}, false},
		{"sub 未验证邮箱不作别名", "sub", sub, "a@qq.com", "", "", sub, nil, false},
		{"用户名固定且 sub 作别名", "preferred_username", sub, "", "", "alice", "alice", []string{sub}, false},
		{"用户名缺失拒绝", "preferred_username", sub, "", "", "", "", nil, true},
		{"全部缺失拒绝", "", "", "", "", "", "", nil, true},
	}
	for _, c := range cases {
		id, err := buildOIDCIdentity("oidc", c.claim, c.sub, c.email, c.verified, c.username)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err=%v", c.name, err)
			continue
		}
		if c.wantErr {
			continue
		}
		if id.Primary != c.primary || strings.Join(id.Aliases, ",") != strings.Join(c.aliases, ",") {
			t.Errorf("%s: 得到 %q %v，期望 %q %v", c.name, id.Primary, id.Aliases, c.primary, c.aliases)
		}
	}
	// 用户名不作别名：用户名被改成他人邮箱时不能匹配该邮箱的允许项
	id, _ := buildOIDCIdentity("oidc", "sub", sub, "", "", "boss@qq.com")
	if Allowed([]string{"oidc:boss@qq.com"}, id) {
		t.Error("preferred_username 不应作为别名参与匹配")
	}
}

func TestValidateIdentityClaim(t *testing.T) {
	p := Provider{Key: "sso", Type: TypeOIDC, ClientID: "a", ClientSecret: "b", Issuer: "https://idp.example.com", IdentityClaim: " Email "}
	if err := p.Validate(); err != nil || p.IdentityClaim != ClaimEmail {
		t.Errorf("应规范化为 email: %v %q", err, p.IdentityClaim)
	}
	p.IdentityClaim = "name"
	if err := p.Validate(); err == nil {
		t.Error("未知字段应被拒绝")
	}
}

// fakeOIDC 起一个模拟 OIDC 提供方：授权码换令牌，userinfo 返回 info 的当前值；发现文档预先写入缓存。
func fakeOIDC(t *testing.T, issuer string, info *map[string]any) {
	t.Helper()
	idp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "AT"})
		case "/userinfo":
			if r.Header.Get("Authorization") != "Bearer AT" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(*info)
		}
	}))
	oidcCacheMu.Lock()
	oidcCache[issuer] = oidcConfig{AuthorizationEndpoint: idp.URL + "/authorize", TokenEndpoint: idp.URL + "/token", UserinfoEndpoint: idp.URL + "/userinfo"}
	oidcCacheMu.Unlock()
	t.Cleanup(func() {
		oidcCacheMu.Lock()
		delete(oidcCache, issuer)
		oidcCacheMu.Unlock()
		idp.Close()
	})
}

// TestOIDCIdentityStable 复现 issue 152：提供方返回的 email_verified 时有时无，默认（auto）下身份会在邮箱与 sub 间变化，
// 选定身份字段后固定不变；允许列表写 sub 或已验证邮箱都能放行。
func TestOIDCIdentityStable(t *testing.T) {
	const issuer = "https://idp-stable.example.com"
	const sub = "5b60cd4f-eaf6-4000-825e-603a69ac4914"
	info := map[string]any{"sub": sub, "email": "Boss@QQ.com", "email_verified": true, "preferred_username": "boss"}
	fakeOIDC(t, issuer, &info)
	exchange := func(claim string) (Identity, error) {
		p := Provider{Key: "oidc", Type: TypeOIDC, ClientID: "i", ClientSecret: "s", Issuer: issuer, IdentityClaim: claim}
		if err := p.Validate(); err != nil {
			t.Fatal(err)
		}
		return p.Exchange(context.Background(), "code", "https://g.example.com/cb")
	}

	// auto：验证状态变化时主标识跟着变（原有行为），但 sub 始终能匹配
	id1, _ := exchange("auto")
	info["email_verified"] = false
	id2, _ := exchange("auto")
	if id1.Primary != "boss@qq.com" || id2.Primary != sub {
		t.Fatalf("auto 应随邮箱验证状态变化: %q %q", id1.Primary, id2.Primary)
	}
	for _, id := range []Identity{id1, id2} {
		if !Allowed([]string{"oidc:" + sub}, id) {
			t.Errorf("允许列表写 sub 应始终放行 %+v", id)
		}
	}
	if !Allowed([]string{"oidc:boss@qq.com"}, id1) || Allowed([]string{"oidc:boss@qq.com"}, id2) {
		t.Error("未验证的邮箱不可信：写邮箱的允许项只在邮箱已验证时放行")
	}

	// 固定为 sub：不论验证状态，主标识都是 sub
	for _, verified := range []any{true, false, "true", nil} {
		info["email_verified"] = verified
		id, err := exchange("sub")
		if err != nil || id.Primary != sub || id.String() != "oidc:"+sub {
			t.Fatalf("sub 模式主标识应固定: %+v %v (email_verified=%v)", id, err, verified)
		}
	}
	// 固定为邮箱：验证通过时稳定，没通过时拒绝（不退回 sub）
	info["email_verified"] = "true"
	if id, err := exchange("email"); err != nil || id.String() != "oidc:boss@qq.com" {
		t.Fatalf("email 模式: %+v %v", id, err)
	}
	info["email_verified"] = false
	if _, err := exchange("email"); err == nil {
		t.Fatal("email 模式下邮箱未验证应拒绝登录")
	}
	// 固定为用户名
	if id, err := exchange("preferred_username"); err != nil || id.String() != "oidc:boss" {
		t.Fatalf("preferred_username 模式: %+v %v", id, err)
	}
	// 用户名可被用户改成别人的邮箱：它不是别名，不能借此匹配别人的允许项
	info["preferred_username"] = "boss@qq.com"
	info["email"], info["email_verified"] = "evil@qq.com", true
	idEvil, _ := exchange("auto")
	if Allowed([]string{"oidc:boss@qq.com"}, idEvil) {
		t.Fatalf("改用户名不应冒用他人的允许项: %+v", idEvil)
	}
}

// TestOIDCIdentityUnsafeValues 含空白、#、控制字符或单独 * 的标识不能进入身份：否则会与允许列表语法冲突
// （用户名为 * 时在「只认明确列出」的判断里会被当成通配项）。
func TestOIDCIdentityUnsafeValues(t *testing.T) {
	for _, bad := range []string{"*", "a b", "a#b", "a\nb", "a\tb", strings.Repeat("x", 257)} {
		if _, err := buildOIDCIdentity("oidc", ClaimPreferredUsername, "s1", "", "", bad); err == nil {
			t.Errorf("用户名 %q 作主标识应拒绝", bad)
		}
		// 不安全的 sub/邮箱直接丢弃，不进入主标识与别名
		id, err := buildOIDCIdentity("oidc", ClaimAuto, "s1", bad, "true", "")
		if err != nil || id.Primary != "s1" || len(id.Aliases) != 0 {
			t.Errorf("邮箱 %q 应被丢弃: %+v %v", bad, id, err)
		}
	}
	if _, err := buildOIDCIdentity("oidc", ClaimAuto, "*", "", "", ""); err == nil {
		t.Error("sub 为 * 应拒绝")
	}
}

// TestGoogleRejectsUsernameClaim Google 不返回 preferred_username，不能选用户名作身份字段。
func TestGoogleRejectsUsernameClaim(t *testing.T) {
	p := Provider{Key: "google", Type: TypeGoogle, ClientID: "a", ClientSecret: "b", IdentityClaim: ClaimPreferredUsername}
	if err := p.Validate(); err == nil {
		t.Error("Google + preferred_username 应被拒绝")
	}
	for _, c := range []string{"", ClaimAuto, ClaimEmail, ClaimSub} {
		p := Provider{Key: "google", Type: TypeGoogle, ClientID: "a", ClientSecret: "b", IdentityClaim: c}
		if err := p.Validate(); err != nil {
			t.Errorf("Google + %q 应允许: %v", c, err)
		}
	}
}

// TestUsernameClaimImpersonation 复现：按用户名识别时，用户把用户名改成他人的邮箱或他人的数字 sub，
// 不能因此命中允许列表里他人的条目。
func TestUsernameClaimImpersonation(t *testing.T) {
	allow := []string{"oidc:boss@qq.com", "oidc:1"}
	// 用户名改成管理员邮箱，本人邮箱未验证或不同：拒绝登录
	for _, email := range []string{"", "me@qq.com"} {
		id, err := buildOIDCIdentity("oidc", ClaimPreferredUsername, "42", email, "true", "boss@qq.com")
		if err == nil {
			t.Errorf("邮箱 %q：用户名冒充他人邮箱应拒绝，得到 %+v（命中=%v）", email, id, Allowed(allow, id))
		}
	}
	// 用户名改成管理员的数字 sub：拒绝登录
	if id, err := buildOIDCIdentity("oidc", ClaimPreferredUsername, "42", "", "", "1"); err == nil {
		t.Errorf("用户名冒充他人 sub 应拒绝，得到 %+v（命中=%v）", id, Allowed(allow, id))
	}
	// 用户名等于本人已验证邮箱、或纯数字用户名等于本人 sub：照常登录
	if id, err := buildOIDCIdentity("oidc", ClaimPreferredUsername, "1", "Boss@qq.com", "true", "boss@qq.com"); err != nil || !Allowed(allow, id) {
		t.Errorf("本人邮箱作用户名应放行: %+v %v", id, err)
	}
	if id, err := buildOIDCIdentity("oidc", ClaimPreferredUsername, "1", "", "", "1"); err != nil || id.Primary != "1" {
		t.Errorf("纯数字用户名等于本人 sub 应放行: %+v %v", id, err)
	}
	// 普通用户名照常
	if id, err := buildOIDCIdentity("oidc", ClaimPreferredUsername, "42", "", "", "alice"); err != nil || Allowed(allow, id) {
		t.Errorf("普通用户名应登录且不命中他人条目: %+v %v", id, err)
	}
}

// TestSubClaimUnsafeSubError 按 sub 识别时，sub 含非法字符给出专门的错误。
func TestSubClaimUnsafeSubError(t *testing.T) {
	_, err := buildOIDCIdentity("oidc", ClaimSub, "a b", "", "", "")
	if err == nil || !strings.Contains(err.Error(), "含空白") {
		t.Errorf("应报 sub 含非法字符: %v", err)
	}
}

// GitHub 用户名可以是纯数字：把用户名改成他人的数字 ID 不能命中允许列表里他人的 ID 条目，按自己的 ID 列出时仍可登录。
func TestGitHubNumericLogin(t *testing.T) {
	old := Endpoints
	t.Cleanup(func() { Endpoints = old })
	body := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }))
	defer srv.Close()
	Endpoints.GitHub.User = srv.URL
	p := Provider{Key: "github", Type: "github"}
	for _, c := range []struct {
		user, entry string
		want        bool
	}{
		{`{"login":"octo-owner","id":900000123}`, "github:900000123", true},
		{`{"login":"octo-owner","id":900000123}`, "github:octo-owner", true},
		{`{"login":"900000123","id":900000789}`, "github:900000123", false},
		{`{"login":"900000123","id":900000789}`, "github:900000789", true},
		{`{"login":"900000123","id":900000789}`, "github:*", true},
	} {
		body = c.user
		id, err := p.githubIdentity(t.Context(), "t")
		if err != nil {
			t.Fatal(err)
		}
		if Allowed([]string{c.entry}, id) != c.want {
			t.Errorf("%s 对 %s 应为 %v", c.user, c.entry, c.want)
		}
	}
	body = `{"login":"900000123"}`
	if _, err := p.githubIdentity(t.Context(), "t"); err == nil {
		t.Error("没有 ID 的纯数字用户名应拒绝")
	}
}

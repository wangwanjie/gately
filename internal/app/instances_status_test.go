package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/apitoken"
)

const statusBody = `{"version":"v1","os":"linux","arch":"amd64","serverName":"hk\u202e<b>","modules":[
 {"id":"easytier","enabled":true,"summary":[{"level":"error"}]},{"id":"tailscale","enabled":true},{"id":"../x","enabled":true,"summary":[{"level":"error"}]}],
 "host":{"bootTime":5,"cpu":{"usage":250},"memory":{"used":5,"total":10},"disk":{"used":9,"total":3},
 "interfaces":[{"rxRate":1,"txRate":2},{"rxRate":3},{}]}}`

func jsonReply(w http.ResponseWriter, code int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(body))
}

// makeToken 在 app 上创建令牌并返回明文。
func makeToken(t *testing.T, a *App, scopes ...string) string {
	t.Helper()
	_, secret, err := a.tokens.Create(apitoken.Input{Name: strings.Join(scopes, "+"), Scopes: scopes})
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

func saveInstances(t *testing.T, c *http.Client, base string, items ...map[string]any) instancesFile {
	t.Helper()
	code, body := doJSON(t, c, "PUT", base+"/api/instances", map[string]any{"instances": items})
	if code != 200 {
		t.Fatalf("save %d %s", code, body)
	}
	var f instancesFile
	if err := json.Unmarshal(body, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// 两台真实实例：绑定只读令牌后能汇总状态；令牌不出现在任何响应里；带写权限的令牌被拒绝；
// 对方设置了安全入口也能读取；地址改变后自动解除绑定。
func TestInstanceBindingEndToEnd(t *testing.T) {
	a, srv, admin := loginApp(t)
	child, childSrv, _ := loginApp(t)
	child.settingsMu.Lock()
	child.settings.SafePath = "/entry"
	child.settingsMu.Unlock()

	f := saveInstances(t, admin, srv.URL, map[string]any{"key": "hk", "alias": "HK", "url": childSrv.URL + "/entry"}, map[string]any{"key": "b", "alias": "B", "url": "https://b.example"})
	bind := srv.URL + "/api/instances/hk/binding"
	for _, scopes := range [][]string{{"*"}, {"*:write"}, {"status:read", "dnscreds:write"}, {"logs:read"}} {
		if code, body := doJSON(t, admin, "PUT", bind, map[string]any{"token": makeToken(t, child, scopes...)}); code != 400 {
			t.Fatalf("scopes %v accepted: %d %s", scopes, code, body)
		}
	}
	if code, _ := doJSON(t, admin, "PUT", bind, map[string]any{"token": "gtl_wrong"}); code != 400 {
		t.Fatal("invalid token accepted")
	}
	if code, _ := doJSON(t, admin, "PUT", srv.URL+"/api/instances/none/binding", map[string]any{"token": "gtl_x"}); code != 404 {
		t.Fatal("unknown key accepted")
	}
	secret := makeToken(t, child, "status:read", "logs:read")
	code, body := doJSON(t, admin, "PUT", bind, map[string]any{"token": secret})
	if code != 200 || !bytes.Contains(body, []byte(`"scopesVerified":true`)) {
		t.Fatalf("bind %d %s", code, body)
	}

	code, body = doJSON(t, admin, "GET", srv.URL+"/api/instances/status", nil)
	var st instanceStatusResponse
	_ = json.Unmarshal(body, &st)
	if code != 200 || len(st.Statuses) != 1 || st.Statuses[0].Key != "hk" || st.Statuses[0].State != instOnline || st.Statuses[0].Version == "" {
		t.Fatalf("status %d %s", code, body)
	}
	if bytes.Contains(body, []byte(secret)) || bytes.Contains(body, []byte(childSrv.URL)) {
		t.Fatalf("status leaks token or address: %s", body)
	}
	code, body = doJSON(t, admin, "GET", srv.URL+"/api/instances", nil)
	var got instancesFile
	_ = json.Unmarshal(body, &got)
	if code != 200 || bytes.Contains(body, []byte(secret)) || bytes.Contains(body, []byte("binding")) || !got.Instances[0].Bound || got.Instances[1].Bound {
		t.Fatalf("list %d %s", code, body)
	}
	if raw, _ := os.ReadFile(filepath.Join(a.store.Dir(), "instances.json")); !bytes.Contains(raw, []byte(secret)) || bytes.Contains(raw, []byte(`"bound"`)) {
		t.Fatalf("stored file: %s", raw)
	}

	// 读回的列表原样保存、改别名和入口路径都保留绑定；请求里夹带的 binding 不生效
	got.Instances[0].Alias, got.Instances[0].URL = "HK2", childSrv.URL+"/other"
	got.Instances[1].Binding = &InstanceBinding{Token: "injected"}
	code, body = doJSON(t, admin, "PUT", srv.URL+"/api/instances", got)
	f = instancesFile{}
	_ = json.Unmarshal(body, &f)
	if code != 200 || !f.Instances[0].Bound || f.Instances[1].Bound {
		t.Fatalf("resave %d %s", code, body)
	}
	// 主机改变时解除绑定
	f = saveInstances(t, admin, srv.URL, map[string]any{"key": "hk", "alias": "HK", "url": "http://127.0.0.1:1"})
	if f.Instances[0].Bound {
		t.Fatal("binding kept after address change")
	}

	// 手动解除绑定
	saveInstances(t, admin, srv.URL, map[string]any{"key": "hk", "alias": "HK", "url": childSrv.URL})
	if code, body := doJSON(t, admin, "PUT", bind, map[string]any{"token": secret}); code != 200 {
		t.Fatalf("rebind %d %s", code, body)
	}
	if code, _ := doJSON(t, admin, "DELETE", bind, nil); code != 200 {
		t.Fatal("unbind failed")
	}
	if raw, _ := os.ReadFile(filepath.Join(a.store.Dir(), "instances.json")); bytes.Contains(raw, []byte(secret)) {
		t.Fatal("token left after unbind")
	}
}

// 旧版本的会话接口不返回权限：全部写权限的令牌被拒绝，其余接受并标明未核实；登录会话凭据被拒绝。
func TestInstanceBindOldVersion(t *testing.T) {
	var user atomic.Value
	var full atomic.Bool
	user.Store("api-token:x")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/session":
			jsonReply(w, 200, `{"username":"`+user.Load().(string)+`"}`)
		case "/api/status":
			jsonReply(w, 200, statusBody)
		default:
			if full.Load() {
				jsonReply(w, 404, `{}`)
			} else {
				jsonReply(w, 403, `{}`)
			}
		}
	}))
	defer srv.Close()
	target := instanceTarget{instanceBase(srv.URL), InstanceBinding{Token: "t"}}
	if scopes, _, err := verifyInstanceBinding(context.Background(), target); err != nil || scopes != nil {
		t.Fatalf("read token: %v %v", scopes, err)
	}
	full.Store(true)
	if _, _, err := verifyInstanceBinding(context.Background(), target); err == nil {
		t.Fatal("full access token accepted")
	}
	full.Store(false)
	user.Store("admin")
	if _, _, err := verifyInstanceBinding(context.Background(), target); err == nil {
		t.Fatal("session credential accepted")
	}
}

// 对方返回的内容按固定字段整理：异常数值被限制，控制字符被去掉，非法模块 ID 被忽略，各组网模块分别给出读取结果。
func TestPullInstanceSanitizes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/status":
			jsonReply(w, 200, statusBody)
		case "/api/easytier/status":
			jsonReply(w, 200, `[{"name":"net","enable":true,"status":"running","peers":[{},{}]},{"name":"off","enable":false}]`)
		default:
			jsonReply(w, 403, `{}`)
		}
	}))
	defer srv.Close()
	s := pullInstance(context.Background(), "k", instanceTarget{srv.URL, InstanceBinding{Token: "t"}}, nil)
	if s.State != instOnline || s.ServerName != "hk<b>" || *s.CPU != 100 || s.Disk.Used != 3 || *s.RxRate != 4 || *s.TxRate != 2 {
		t.Fatalf("%+v", s)
	}
	if len(s.ErrorModules) != 1 || s.ErrorModules[0] != "easytier" {
		t.Fatalf("modules %v", s.ErrorModules)
	}
	if len(s.Tunnels) != 1 || s.Tunnels[0] != (InstanceTunnel{"easytier", "net", "running", 2, 2}) || s.TunnelAccess["easytier"] != tunnelsOK || s.TunnelAccess["tailscale"] != tunnelsForbidden {
		t.Fatalf("tunnels %+v %v", s.Tunnels, s.TunnelAccess)
	}
	ts := InstanceStatus{}
	ts.addTunnels("tailscale", []remoteTunnel{{Enable: true, BackendState: "NeedsLogin"}, {Enable: true, BackendState: "Stopped"}})
	if ts.Tunnels[0].State != "login" || ts.Tunnels[1].State != "stopped" {
		t.Fatalf("%+v", ts.Tunnels)
	}
}

func TestPullInstanceFailures(t *testing.T) {
	var leaked atomic.Bool
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { leaked.Store(true) }))
	defer other.Close()
	cases := map[string]http.HandlerFunc{
		instUnauthorized: func(w http.ResponseWriter, r *http.Request) { jsonReply(w, 401, `{}`) },
		instForbidden:    func(w http.ResponseWriter, r *http.Request) { jsonReply(w, 403, `{}`) },
		instRedirect:     func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, other.URL, http.StatusFound) },
	}
	for want, h := range cases {
		srv := httptest.NewServer(h)
		if s := pullInstance(context.Background(), "k", instanceTarget{srv.URL, InstanceBinding{Token: "t"}}, nil); s.State != want {
			t.Errorf("want %s got %s", want, s.State)
		}
		srv.Close()
	}
	if leaked.Load() {
		t.Error("followed a redirect")
	}
	for name, body := range map[string]string{"html": "<html>", "other json": `{"a":1}`, "huge": `{"version":"` + strings.Repeat("a", instanceMaxBody) + `","modules":[]}`} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { jsonReply(w, 200, body) }))
		if s := pullInstance(context.Background(), "k", instanceTarget{srv.URL, InstanceBinding{Token: "t"}}, nil); s.State != instInvalid {
			t.Errorf("%s: %s", name, s.State)
		}
		srv.Close()
	}
	closed := httptest.NewServer(nil)
	closed.Close()
	if s := pullInstance(context.Background(), "k", instanceTarget{closed.URL, InstanceBinding{Token: "t"}}, nil); s.State != instRefused {
		t.Errorf("closed: %s", s.State)
	}
	// 自签证书：默认拒绝，内网地址可以跳过校验
	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { jsonReply(w, 200, `{"version":"v","modules":[]}`) }))
	defer tlsSrv.Close()
	if s := pullInstance(context.Background(), "k", instanceTarget{tlsSrv.URL, InstanceBinding{Token: "t"}}, nil); s.State != instTLS {
		t.Errorf("tls: %s", s.State)
	}
	if s := pullInstance(context.Background(), "k", instanceTarget{tlsSrv.URL, InstanceBinding{Token: "t", SkipVerify: true}}, nil); s.State != instOnline {
		t.Errorf("skip verify: %s", s.State)
	}
}

// 公网地址要求证书有效的 HTTPS 并经确认；链路本地（云元数据）一律拒绝；组网与内网地址放行。
func TestCheckInstanceAddr(t *testing.T) {
	cases := []struct {
		origin, addr string
		b            InstanceBinding
		want         string
	}{
		{"http://x", "100.64.1.2:80", InstanceBinding{}, ""},
		{"http://x", "10.126.126.2:80", InstanceBinding{}, ""},
		{"https://x", "[fd7a:115c:a1e0::1]:443", InstanceBinding{SkipVerify: true}, ""},
		{"http://x", "169.254.169.254:80", InstanceBinding{AllowPublic: true}, instUnreachable},
		{"http://x", "8.8.8.8:80", InstanceBinding{AllowPublic: true}, instPublicInsecure},
		{"https://x", "8.8.8.8:443", InstanceBinding{AllowPublic: true, SkipVerify: true}, instPublicInsecure},
		{"https://x", "[2606:4700::1]:443", InstanceBinding{}, instPublic},
		{"https://x", "8.8.8.8:443", InstanceBinding{AllowPublic: true}, ""},
	}
	for _, c := range cases {
		got := ""
		if err := checkInstanceAddr(instanceTarget{c.origin, c.b}, c.addr); err != nil {
			got = instanceCode(err)
		}
		if got != c.want {
			t.Errorf("%s %s %+v: got %q want %q", c.origin, c.addr, c.b, got, c.want)
		}
	}
}

// 公网地址未确认时绑定返回 409，令牌没有发出（拨号前拒绝，不产生网络连接）。
func TestInstanceBindPublicNeedsConfirm(t *testing.T) {
	_, srv, admin := loginApp(t)
	saveInstances(t, admin, srv.URL, map[string]any{"key": "p", "alias": "P", "url": "https://8.8.8.8"}, map[string]any{"key": "q", "alias": "Q", "url": "http://8.8.8.8"})
	if code, body := doJSON(t, admin, "PUT", srv.URL+"/api/instances/p/binding", map[string]any{"token": "gtl_x"}); code != http.StatusConflict {
		t.Fatalf("public %d %s", code, body)
	}
	if code, body := doJSON(t, admin, "PUT", srv.URL+"/api/instances/q/binding", map[string]any{"token": "gtl_x", "allowPublic": true}); code != 400 {
		t.Fatalf("public http %d %s", code, body)
	}
}

// 并发查询合并为一次拉取，缓存期内不重复请求，凭据改变后立即重新拉取。
func TestInstancePullerCoalesces(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		time.Sleep(50 * time.Millisecond)
		jsonReply(w, 200, `{"version":"v","modules":[]}`)
	}))
	defer srv.Close()
	p := newInstancePuller()
	query := func(token string) {
		got, err := p.pull(context.Background(), []string{"k"}, map[string]instanceTarget{"k": {srv.URL, InstanceBinding{Token: token}}})
		if err != nil || len(got) != 1 || got[0].State != instOnline {
			t.Errorf("%v %+v", err, got)
		}
	}
	done := make(chan struct{})
	for range 5 {
		go func() { query("a"); done <- struct{}{} }()
	}
	for range 5 {
		<-done
	}
	query("a")
	if n := hits.Load(); n != 1 {
		t.Fatalf("hits %d", n)
	}
	query("b")
	if n := hits.Load(); n != 2 {
		t.Fatalf("hits after token change %d", n)
	}
	if _, err := p.pull(context.Background(), nil, nil); err != nil || len(p.entries) != 0 {
		t.Fatal("removed instance still cached")
	}
}

// 绑定接口不接受 API 令牌，否则令牌能让本机向任意地址发请求。
func TestInstanceBindingSessionOnly(t *testing.T) {
	for _, m := range []string{"PUT", "DELETE"} {
		if got := apitoken.Required(m, "/api/instances/k/binding"); got != apitoken.Denied {
			t.Errorf("%s: %q", m, got)
		}
	}
	if got := apitoken.Required("GET", "/api/instances/status"); got != "instances:read" {
		t.Errorf("status: %q", got)
	}
}

// 对方拒绝访问时放慢重试，不在它的日志里每 10 秒留一条警告；凭据更换后立即重试。
func TestInstancePullerBacksOffWhenDenied(t *testing.T) {
	var status, tunnel atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer bad" {
			status.Add(1)
			jsonReply(w, 401, `{}`)
		} else if r.URL.Path == "/api/status" {
			status.Add(1)
			jsonReply(w, 200, `{"version":"v","modules":[{"id":"easytier","enabled":true}]}`)
		} else {
			tunnel.Add(1)
			jsonReply(w, 403, `{}`)
		}
	}))
	defer srv.Close()
	p := newInstancePuller()
	// query 查询一次，之前把上次结果的时间往前调 age
	query := func(token string, age time.Duration) InstanceStatus {
		if e := p.entries["k"]; e != nil {
			e.status.CheckedAt = e.status.CheckedAt.Add(-age)
		}
		got, err := p.pull(context.Background(), []string{"k"}, map[string]instanceTarget{"k": {srv.URL, InstanceBinding{Token: token}}})
		if err != nil {
			t.Fatal(err)
		}
		return got[0]
	}
	query("bad", 0)
	query("bad", 30*time.Second)
	if n := status.Load(); n != 1 {
		t.Fatalf("retried a rejected token too soon: %d", n)
	}
	query("bad", time.Minute)
	if n := status.Load(); n != 2 {
		t.Fatalf("not retried after the back-off: %d", n)
	}
	for range 3 {
		if s := query("good", time.Minute); s.State != instOnline || s.TunnelAccess["easytier"] != tunnelsForbidden {
			t.Fatalf("%+v", s)
		}
	}
	if s, n := status.Load(), tunnel.Load(); s != 5 || n != 1 {
		t.Fatalf("status %d tunnel %d", s, n)
	}
	p.entries["k"].denied["easytier"] = time.Now().Add(-tunnelDeniedTTL)
	query("good", time.Minute)
	if n := tunnel.Load(); n != 2 {
		t.Fatalf("tunnel not retried: %d", n)
	}
}

// 对方返回极大的网速时合计值有上限，汇总仍可编码为 JSON，不影响其他实例。
func TestInstanceRateOverflow(t *testing.T) {
	var r remoteStatus
	if err := json.Unmarshal([]byte(`{"host":{"interfaces":[{"rxRate":1.7e308},{"rxRate":1.7e308}]}}`), &r); err != nil {
		t.Fatal(err)
	}
	var s InstanceStatus
	s.fill(&r)
	if s.RxRate == nil || *s.RxRate != instanceMaxRate {
		t.Fatalf("网速应截断到上限: %v", s.RxRate)
	}
	if _, err := json.Marshal(s); err != nil {
		t.Fatal(err)
	}
}

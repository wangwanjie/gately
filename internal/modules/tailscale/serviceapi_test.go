package tailscale

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

// fakeServiceAPI 模拟 Tailscale 管理接口：校验凭据与令牌，保存 Service 定义并记录请求。
type fakeServiceAPI struct {
	mu   sync.Mutex
	defs map[string]map[string]any
	// calls 为收到的请求，形如 PUT svc:app
	calls []string
	// deny 中的 Service 返回 403
	deny map[string]bool
}

func (f *fakeServiceAPI) take() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.calls
	f.calls = nil
	return out
}

func newFakeServiceAPI(t *testing.T) *fakeServiceAPI {
	t.Helper()
	f := &fakeServiceAPI{defs: map[string]map[string]any{}, deny: map[string]bool{}}
	fail := func(w http.ResponseWriter, code int, msg string) {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": msg})
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v2/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.calls = append(f.calls, "token")
		if r.FormValue("client_id") != "cid" || r.FormValue("client_secret") != "csecret" || r.FormValue("scope") != "services" || r.FormValue("grant_type") != "client_credentials" {
			fail(w, 401, "API token invalid")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "tok"})
	})
	mux.HandleFunc("/api/v2/tailnet/{tailnet}/services/{name}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		name := r.PathValue("name")
		f.calls = append(f.calls, r.Method+" "+name)
		if r.Header.Get("Authorization") != "Bearer tok" || r.PathValue("tailnet") != "me@example.com" || f.deny[name] {
			fail(w, 403, "not allowed")
			return
		}
		if r.Method == http.MethodPut {
			def := map[string]any{}
			if json.NewDecoder(r.Body).Decode(&def) != nil || def["name"] != name {
				fail(w, 400, "bad body")
				return
			}
			f.defs[name] = def
		}
		if f.defs[name] == nil {
			fail(w, 404, "not found")
			return
		}
		_ = json.NewEncoder(w).Encode(f.defs[name])
	})
	srv := httptest.NewServer(mux)
	old := serviceAPIBase
	serviceAPIBase = srv.URL
	t.Cleanup(func() {
		serviceAPIBase = old
		srv.Close()
	})
	return f
}

// TestEnsureService 验证定义的创建与更新：一致时不写，更新时保留后台的备注、地址与未知字段，标签只补充。
func TestEnsureService(t *testing.T) {
	f := newFakeServiceAPI(t)
	ctx := context.Background()
	api, err := newServiceAPI(ctx, http.DefaultClient, "me@example.com", "cid", "csecret")
	if err != nil {
		t.Fatal(err)
	}
	s := &Service{Name: "app", Remark: "备注", Tags: []string{"tag:web"}, Endpoints: []ServiceEndpoint{{Proto: "https", Port: 443}, {Proto: "tcp", Port: 22}}}
	ensure := func(want ...string) {
		t.Helper()
		f.take()
		if err := api.ensureService(ctx, s); err != nil {
			t.Fatal(err)
		}
		if got := f.take(); !slices.Equal(got, want) {
			t.Errorf("请求应为 %v: %v", want, got)
		}
	}
	str := func(key string) string { b, _ := json.Marshal(f.defs["svc:app"][key]); return string(b) }

	ensure("GET svc:app", "PUT svc:app")
	if str("ports") != `["tcp:22","tcp:443"]` || str("tags") != `["tag:web"]` || str("comment") != `"备注"` {
		t.Errorf("新建的定义错误: %v", f.defs["svc:app"])
	}
	ensure("GET svc:app") // 已一致，不再写

	// 后台改过备注、标签与其他字段，端口顺序不同：不应写
	f.defs["svc:app"] = map[string]any{"id": "vrf1", "name": "svc:app", "comment": "后台备注", "addrs": []string{"100.1.1.1", "fd7a::1"},
		"ports": []string{"tcp:443", "tcp:22"}, "tags": []string{"tag:prod", "tag:web"}, "annotations": map[string]string{"k": "v"}, "future": 1}
	ensure("GET svc:app")

	// 端口与标签变化：只改这两项
	s.Endpoints, s.Tags = s.Endpoints[:1], []string{"tag:web", "tag:new"}
	ensure("GET svc:app", "PUT svc:app")
	if str("ports") != `["tcp:443"]` || str("tags") != `["tag:prod","tag:web","tag:new"]` {
		t.Errorf("端口或标签错误: %v", f.defs["svc:app"])
	}
	if str("comment") != `"后台备注"` || str("addrs") != `["100.1.1.1","fd7a::1"]` || str("annotations") != `{"k":"v"}` || str("future") != "1" || str("id") != "null" {
		t.Errorf("其他字段应保留、只读的 id 应去掉: %v", f.defs["svc:app"])
	}

	// 其他工具设为不校验端口的定义不改端口
	f.defs["svc:app"]["ports"] = []string{portsNotValidated}
	ensure("GET svc:app")

	f.deny["svc:app"] = true
	if err := api.ensureService(ctx, s); err == nil || !strings.Contains(err.Error(), "403") || !strings.Contains(err.Error(), "not allowed") {
		t.Errorf("应返回接口的错误说明: %v", err)
	}
	f.defs["svc:app"], f.deny["svc:app"] = map[string]any{"name": "svc:app", "ports": "oops"}, false
	if err := api.ensureService(ctx, s); err == nil {
		t.Error("无法识别的定义不应被覆盖")
	}
}

// TestServiceAPINoRedirect 验证不跟随重定向，凭据不会发到其他主机。
func TestServiceAPINoRedirect(t *testing.T) {
	hit := false
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit = true }))
	defer other.Close()
	srv := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
	defer srv.Close()
	old := serviceAPIBase
	serviceAPIBase = srv.URL
	defer func() { serviceAPIBase = old }()
	if _, err := newServiceAPI(context.Background(), http.DefaultClient, "t", "cid", "csecret"); err == nil || hit {
		t.Errorf("不应跟随重定向: %v %v", err, hit)
	}
}

func TestSyncDefinitionsUnreachable(t *testing.T) {
	old := serviceAPIBase
	serviceAPIBase = "http://" + freeAddr(t)
	defer func() { serviceAPIBase = old }()
	_, err := newServiceAPI(context.Background(), http.DefaultClient, "t", "cid", "csecret")
	if !errors.Is(err, errServiceAPIUnreachable) || strings.Contains(err.Error(), "csecret") {
		t.Errorf("应为连接失败且不含凭据: %v", err)
	}
	if msg, _ := syncDefinitions(context.Background(), http.DefaultClient, "", apiCredentials{}, nil, func() bool { return false }); msg == "" {
		t.Error("不知道 tailnet 时应说明原因")
	}
}

func TestValidateAPICredentials(t *testing.T) {
	ok := Options{APIClientID: " cid ", APIClientSecret: " csecret "}
	if err := ok.Validate(); err != nil || ok.APIClientID != "cid" || ok.APIClientSecret != "csecret" {
		t.Errorf("应去掉首尾空白: %+v %v", ok, err)
	}
	for name, o := range map[string]Options{
		"缺少密钥":      {APIClientID: "cid"},
		"缺少 ID":     {APIClientSecret: "csecret"},
		"自建控制服务器":   {APIClientID: "cid", APIClientSecret: "csecret", LoginServer: "https://hs.example.com"},
		"额外参数指定服务器": {APIClientID: "cid", APIClientSecret: "csecret", ExtraUpArgs: "--login-server=https://hs.example.com"},
	} {
		if err := o.Validate(); err == nil {
			t.Errorf("%s 应被拒绝", name)
		}
	}
}

// TestServicesAutoDefine 走完整流程：凭据错误时本机的发布与撤销照常，修正凭据后不重启 tailscaled 立即重新同步。
func TestServicesAutoDefine(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	f := newFakeServiceAPI(t)
	state := filepath.Join(t.TempDir(), "serve.json")
	if err := os.WriteFile(state, []byte(`{"Services":{"svc:old":{"TCP":{"443":{"HTTPS":true}}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	m, url, calls := startServeModule(t, `case "$*" in
*"serve status --json"*) cat `+state+`; exit 0;;
*"status --json"*) echo '{"BackendState":"Running","MagicDNSSuffix":"tail1.ts.net","CurrentTailnet":{"Name":"me@example.com"},"Self":{"HostName":"n","DNSName":"n.tail1.ts.net.","Tags":["tag:server"]}}';;
esac
exit 0`, false)
	m.mu.Lock()
	in := &m.cfg.Instances[0]
	in.APIClientID, in.APIClientSecret, in.RetiredServices = "cid", "wrong", []string{"old"}
	in.Services = []Service{{ID: "1", Name: "app", Enable: true, Endpoints: []ServiceEndpoint{{Proto: "https", Port: 443, Target: "http://127.0.0.1:80"}}}, {ID: "2", Name: "deny", Enable: true, Endpoints: []ServiceEndpoint{{Proto: "http", Port: 80, Target: "http://127.0.0.1:81"}}}, {ID: "3", Name: "off", Endpoints: []ServiceEndpoint{{Proto: "http", Port: 80, Target: "http://127.0.0.1:82"}}}}
	m.mu.Unlock()
	f.deny["svc:deny"] = true
	if code := doJSON(t, "PUT", url+"/enable", map[string]bool{"enable": true}, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "发布", func() bool { return strings.Contains(strings.Join(serveCalls(calls), "\n"), "--service=svc:deny") })
	waitServices(t, m)
	all := strings.Join(serveCalls(calls), "\n")
	if !strings.Contains(all, "serve clear svc:old") || !strings.Contains(all, "--service=svc:app --https=443") {
		t.Errorf("凭据无效时本机的撤销与发布应照常:\n%s", all)
	}
	var v ServicesView
	doJSON(t, "GET", url+"/services", nil, &v)
	if !v.AutoDefine || !strings.Contains(v.DefinitionError, "401") || v.Error != "" || v.Services[0].Error != "" {
		t.Errorf("应只记录定义同步失败: %+v", v)
	}

	ra := runOf(m, "a")
	f.take()
	inst := *m.findInstance("a")
	inst.APIClientSecret = "csecret"
	if code := doJSON(t, "PUT", url, inst, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "重新同步", func() bool {
		f.mu.Lock()
		defer f.mu.Unlock()
		return f.defs["svc:app"] != nil
	})
	waitServices(t, m)
	if runOf(m, "a") != ra {
		t.Error("修改 OAuth 凭据不应重启 tailscaled")
	}
	if got := f.take(); !slices.Equal(got, []string{"token", "GET svc:app", "PUT svc:app", "GET svc:deny"}) {
		t.Errorf("请求错误，停用的 Service 不应同步: %v", got)
	}
	v = ServicesView{}
	doJSON(t, "GET", url+"/services", nil, &v)
	if v.DefinitionError != "" || v.Services[0].DefinitionError != "" || !strings.Contains(v.Services[1].DefinitionError, "not allowed") {
		t.Errorf("单个 Service 的失败应只记在该条: %+v", v)
	}
	// 视图中密钥脱敏；带占位符保存时沿用原密钥
	m.mu.Lock()
	masked := m.instanceView(m.findInstance("a"))
	m.mu.Unlock()
	if masked.APIClientSecret == "csecret" || masked.APIClientID != "cid" {
		t.Errorf("密钥应脱敏: %+v", masked.Options)
	}
	inst.APIClientSecret, inst.Remark = masked.APIClientSecret, "x"
	if code := doJSON(t, "PUT", url, inst, nil); code != 200 || m.findInstance("a").APIClientSecret != "csecret" {
		t.Errorf("占位符应沿用原密钥: %d", code)
	}
	if got := f.take(); len(got) != 0 {
		t.Errorf("凭据未变时不应重新同步: %v", got)
	}
	for _, e := range m.logs.Since(0) {
		if strings.Contains(e.Message, "csecret") {
			t.Errorf("日志不应包含密钥: %q", e.Message)
		}
	}
}

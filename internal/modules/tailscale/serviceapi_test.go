package tailscale

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	// seq 用于给新建的定义分配 id
	seq int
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
	mux.HandleFunc("GET /api/v2/tailnet/{tailnet}/services", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.calls = append(f.calls, "LIST")
		list := []map[string]any{}
		for _, d := range f.defs {
			list = append(list, d)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"vipServices": list})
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
			// 同真实接口：新建时分配 id，更新时保持不变
			if old := f.defs[name]; old != nil {
				def["id"] = old["id"]
			} else {
				f.seq++
				def["id"] = fmt.Sprintf("vrf%d", f.seq)
			}
			f.defs[name] = def
		}
		if f.defs[name] == nil {
			fail(w, 404, "not found")
			return
		}
		_ = json.NewEncoder(w).Encode(f.defs[name])
		if r.Method == http.MethodDelete {
			delete(f.defs, name)
		}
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

// TestEnsureService 验证定义的创建、归属与更新：外部创建的不改动，接管后只改端口与标签，其他字段保留。
func TestEnsureService(t *testing.T) {
	f := newFakeServiceAPI(t)
	ctx := context.Background()
	api, err := newServiceAPI(ctx, http.DefaultClient, "me@example.com", "cid", "csecret")
	if err != nil {
		t.Fatal(err)
	}
	s := &Service{Name: "app", Remark: "备注", Tags: []string{"tag:web"}, Endpoints: []ServiceEndpoint{{Proto: "https", Port: 443}, {Proto: "tcp", Port: 22}}}
	claim := false
	var info definitionInfo
	ensure := func(state string, mismatch bool, want ...string) {
		t.Helper()
		f.take()
		var err error
		info, err = api.ensureService(ctx, s, "k1", claim, managedDefinition{})
		if err != nil || info.state != state || info.mismatch != mismatch {
			t.Fatalf("结果错误: %+v %v", info, err)
		}
		if calls := f.take(); !slices.Equal(calls, want) {
			t.Errorf("请求应为 %v: %v", want, calls)
		}
	}
	str := func(key string) string { b, _ := json.Marshal(f.defs["svc:app"][key]); return string(b) }
	owners := func() string {
		a, _ := f.defs["svc:app"]["annotations"].(map[string]any)
		v, _ := a[ownerAnnotation].(string)
		return v
	}

	ensure(definitionManaged, false, "GET svc:app", "PUT svc:app")
	if str("ports") != `["tcp:22","tcp:443"]` || str("tags") != `["tag:web"]` || str("comment") != `"备注"` || owners() != `{"k1":["tag:web"]}` {
		t.Errorf("新建的定义错误: %v", f.defs["svc:app"])
	}
	ensure(definitionManaged, false, "GET svc:app") // 已一致，不再写

	// 后台加了标签后，在 Gately 中更换标签：只移除 Gately 管理的，后台加的列为外部标签
	f.defs["svc:app"]["tags"] = []string{"tag:prod", "tag:web"}
	s.Tags = []string{"tag:new"}
	ensure(definitionManaged, false, "GET svc:app", "PUT svc:app")
	if str("tags") != `["tag:prod","tag:new"]` || owners() != `{"k1":["tag:new"]}` || !slices.Equal(info.externalTags, []string{"tag:prod"}) {
		t.Errorf("标签错误: %v", f.defs["svc:app"])
	}
	s.Tags = nil
	ensure(definitionManaged, false, "GET svc:app", "PUT svc:app")
	if str("tags") != `["tag:prod"]` || owners() != `{"k1":[]}` {
		t.Errorf("没有在 Gately 中填写过的标签应保留: %v", f.defs["svc:app"])
	}
	// 后台已有的标签在 Gately 中填写后归 Gately 管理，去掉时移除
	s.Tags = []string{"tag:prod"}
	ensure(definitionManaged, false, "GET svc:app", "PUT svc:app")
	if owners() != `{"k1":["tag:prod"]}` || len(info.externalTags) != 0 {
		t.Errorf("填写的标签应归 Gately 管理: %v %+v", f.defs["svc:app"], info)
	}
	s.Tags = nil
	ensure(definitionManaged, false, "GET svc:app", "PUT svc:app")
	if str("tags") != `[]` {
		t.Errorf("去掉后应移除: %v", f.defs["svc:app"])
	}
	// 没有本地记录时，后台编辑清掉归属注解后视为外部创建（#246 反馈）：重新接管后，Gately 加过的标签仍能去掉，后台新加的保留
	s.Tags = []string{"tag:web"}
	ensure(definitionManaged, false, "GET svc:app", "PUT svc:app")
	f.defs["svc:app"]["tags"] = []string{"tag:web", "tag:console"}
	delete(f.defs["svc:app"], "annotations")
	ensure(definitionExternal, false, "GET svc:app")
	if !slices.Equal(info.externalTags, []string{"tag:console"}) {
		t.Errorf("外部标签错误: %+v", info)
	}
	claim = true
	ensure(definitionManaged, false, "GET svc:app", "PUT svc:app")
	claim, s.Tags = false, nil
	ensure(definitionManaged, false, "GET svc:app", "PUT svc:app")
	if str("tags") != `["tag:console"]` || !slices.Equal(info.externalTags, []string{"tag:console"}) {
		t.Errorf("重新接管后标签错误: %v %+v", f.defs["svc:app"], info)
	}
	f.defs["svc:app"]["tags"], s.Tags = nil, []string{"tag:web"}
	ensure(definitionManaged, false, "GET svc:app", "PUT svc:app")
	s.Tags = nil
	ensure(definitionManaged, false, "GET svc:app", "PUT svc:app")
	if str("tags") != `[]` {
		t.Errorf("最后一个标签应能移除: %v", f.defs["svc:app"])
	}

	// 外部创建的定义不改动，并报告端口是否一致；归属注解无法识别时同样按外部处理
	external := func(annotations map[string]string) {
		f.defs["svc:app"] = map[string]any{"id": "vrf1", "name": "svc:app", "comment": "后台备注", "addrs": []string{"100.1.1.1", "fd7a::1"},
			"ports": []string{"tcp:443", "tcp:22"}, "tags": []string{"tag:prod"}, "annotations": annotations, "future": 1}
	}
	s.Tags = []string{"tag:web"}
	for _, a := range []map[string]string{nil, {ownerAnnotation: "oops"}, {ownerAnnotation: `{"k2":[]}`}, {"k": "v"}} {
		external(a)
		ensure(definitionExternal, false, "GET svc:app")
	}
	s.Endpoints = s.Endpoints[:1]
	ensure(definitionExternal, true, "GET svc:app")

	// 接管后更新端口与标签，其他内容保留
	claim = true
	ensure(definitionManaged, false, "GET svc:app", "PUT svc:app")
	claim = false
	if str("ports") != `["tcp:443"]` || str("tags") != `["tag:prod","tag:web"]` || owners() != `{"k1":["tag:web"]}` {
		t.Errorf("接管后的定义错误: %v", f.defs["svc:app"])
	}
	if a := f.defs["svc:app"]["annotations"].(map[string]any); str("comment") != `"后台备注"` || str("addrs") != `["100.1.1.1","fd7a::1"]` || a["k"] != "v" || str("future") != "1" || str("id") != `"vrf1"` {
		t.Errorf("其他字段应保留: %v", f.defs["svc:app"])
	}

	// 不校验端口的定义不改端口
	f.defs["svc:app"]["ports"] = []string{portsNotValidated}
	ensure(definitionManaged, false, "GET svc:app")

	f.deny["svc:app"] = true
	if _, err := api.ensureService(ctx, s, "k1", false, managedDefinition{}); err == nil || !strings.Contains(err.Error(), "403") || !strings.Contains(err.Error(), "not allowed") {
		t.Errorf("应返回接口的错误说明: %v", err)
	}
	f.defs["svc:app"], f.deny["svc:app"] = map[string]any{"name": "svc:app", "ports": "oops"}, false
	if _, err := api.ensureService(ctx, s, "k1", true, managedDefinition{}); err == nil {
		t.Error("无法识别的定义不应被覆盖")
	}
}

// TestRestoreOwner 验证在管理后台编辑定义丢掉注解后，按 id 恢复归属；重建的定义与由其他实例管理的不恢复。
func TestRestoreOwner(t *testing.T) {
	f := newFakeServiceAPI(t)
	ctx := context.Background()
	api, err := newServiceAPI(ctx, http.DefaultClient, "me@example.com", "cid", "csecret")
	if err != nil {
		t.Fatal(err)
	}
	s := &Service{Name: "app", Tags: []string{"tag:web"}, Endpoints: []ServiceEndpoint{{Proto: "https", Port: 443}}}
	st, err := api.ensureService(ctx, s, "k1", false, managedDefinition{})
	rec := st.record
	if err != nil || rec.ID != "vrf1" || !slices.Equal(rec.Tags, []string{"tag:web"}) || len(st.externalTags) != 0 {
		t.Fatalf("新建后应返回记录: %+v %v", st, err)
	}
	// 后台加了标签，注解丢失
	edit := func(id string, annotations map[string]any) {
		f.defs["svc:app"] = map[string]any{"id": id, "name": "svc:app", "ports": []string{"tcp:443"}, "tags": []string{"tag:web", "tag:prod"}, "annotations": annotations}
	}
	edit("vrf1", nil)
	s.Tags = nil
	st, err = api.ensureService(ctx, s, "k1", false, rec)
	b, _ := json.Marshal(f.defs["svc:app"])
	if err != nil || st.state != definitionManaged || !slices.Equal(st.externalTags, []string{"tag:prod"}) ||
		!strings.Contains(string(b), `"tags":["tag:prod"]`) || !strings.Contains(string(b), ownerAnnotation) {
		t.Errorf("应恢复归属，并能移除自己加的标签: %+v %v %s", st, err, b)
	}
	for name, set := range map[string]func(){
		"重建的定义":    func() { edit("vrf9", nil) },
		"已由其他实例管理": func() { edit("vrf1", map[string]any{ownerAnnotation: `{"k2":[]}`}) },
		"没有 id":    func() { edit("", nil) },
	} {
		set()
		f.take()
		st, err := api.ensureService(ctx, s, "k1", false, rec)
		if err != nil || st.state != definitionExternal || !slices.Equal(st.externalTags, []string{"tag:web", "tag:prod"}) {
			t.Errorf("%s 应视为外部创建: %+v %v", name, st, err)
		}
		if kept, err := api.deleteService(ctx, "svc:app", "k1", rec); !kept || err != nil {
			t.Errorf("%s 不应被删除: %v", name, err)
		}
		if got := f.take(); !slices.Equal(got, []string{"GET svc:app", "GET svc:app"}) {
			t.Errorf("%s 不应被改动: %v", name, got)
		}
	}
	edit("vrf1", nil)
	if kept, err := api.deleteService(ctx, "svc:app", "k1", rec); kept || err != nil || f.defs["svc:app"] != nil {
		t.Errorf("注解丢失但 id 相同的定义应能删除: %v %v", kept, err)
	}
}

// TestDeleteService 验证只删除自己管理的定义，多个实例共用时只去掉自己的记录与标签。
func TestDeleteService(t *testing.T) {
	f := newFakeServiceAPI(t)
	ctx := context.Background()
	api, err := newServiceAPI(ctx, http.DefaultClient, "me@example.com", "cid", "csecret")
	if err != nil {
		t.Fatal(err)
	}
	def := func(owners string) map[string]any {
		return map[string]any{"name": "svc:app", "ports": []string{"tcp:443"}, "tags": []string{"tag:admin", "tag:a", "tag:both"}, "annotations": map[string]string{ownerAnnotation: owners}}
	}
	check := func(what string, wantKept bool, want ...string) {
		t.Helper()
		f.take()
		kept, err := api.deleteService(ctx, "svc:app", "k1", managedDefinition{})
		if got := f.take(); err != nil || kept != wantKept || !slices.Equal(got, want) {
			t.Errorf("%s: kept=%v err=%v 请求 %v", what, kept, err, got)
		}
	}
	check("已不存在", false, "GET svc:app")
	f.defs["svc:app"] = map[string]any{"name": "svc:app", "ports": []string{"tcp:443"}}
	check("外部创建", true, "GET svc:app")
	f.defs["svc:app"] = def(`{"k2":[]}`)
	check("其他实例的", true, "GET svc:app")
	f.defs["svc:app"] = def(`{"k1":["tag:a","tag:both"],"k2":["tag:both"]}`)
	check("共用", true, "GET svc:app", "PUT svc:app")
	b, _ := json.Marshal(f.defs["svc:app"])
	if !strings.Contains(string(b), `"tags":["tag:admin","tag:both"]`) || strings.Contains(string(b), "k1") || !strings.Contains(string(b), "k2") {
		t.Errorf("应只去掉自己的记录与标签: %s", b)
	}
	f.defs["svc:app"] = def(`{"k1":[]}`)
	check("自己管理", false, "GET svc:app", "DELETE svc:app")
	if f.defs["svc:app"] != nil {
		t.Error("定义应已删除")
	}
	f.defs["svc:app"], f.deny["svc:app"] = def(`{"k1":[]}`), true
	if _, err := api.deleteService(ctx, "svc:app", "k1", managedDefinition{}); err == nil || f.defs["svc:app"] == nil {
		t.Errorf("没有权限时应报错并保留: %v", err)
	}
}

func TestDeletedServices(t *testing.T) {
	list := func(names ...string) (out []Service) {
		for _, n := range names {
			out = append(out, Service{Name: n})
		}
		return
	}
	// b 删除，c 改名为 d，e 停用（仍在列表中），x 上次未删除成功，y 重新添加
	got := deletedServices([]string{"x", "y"}, list("a", "b", "c", "e"), list("a", "d", "e", "y"))
	if !slices.Equal(got, []string{"x", "b", "c"}) {
		t.Errorf("待删除列表错误: %v", got)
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
	if res := syncDefinitions(context.Background(), http.DefaultClient, "", definitionSync{}); res.err == "" {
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
	if got := f.take(); !slices.Equal(got, []string{"token", "GET svc:app", "PUT svc:app", "GET svc:deny", "LIST"}) {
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

// TestServicesDefinitionLifecycle 走完整流程：外部定义不改动、接管、标签建议、停用保留、删除失败后重试与放弃。
func TestServicesDefinitionLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	f := newFakeServiceAPI(t)
	f.defs["svc:app"] = map[string]any{"id": "vrfapp", "name": "svc:app", "ports": []string{"tcp:8443"}, "tags": []string{"tag:prod"}}
	m, url, _ := startServeModule(t, `case "$*" in
*"serve status --json"*) echo '{}'; exit 0;;
*"status --json"*) echo '{"BackendState":"Running","MagicDNSSuffix":"tail1.ts.net","CurrentTailnet":{"Name":"me@example.com"},"Self":{"HostName":"n","DNSName":"n.tail1.ts.net.","Tags":["tag:server"]}}';;
esac
exit 0`, false)
	m.mu.Lock()
	in := &m.cfg.Instances[0]
	in.APIClientID, in.APIClientSecret, in.AdvertiseTags = "cid", "csecret", []string{"tag:server"}
	m.mu.Unlock()
	svc := func(id, name string, enable bool, tags ...string) Service {
		return Service{ID: id, Name: name, Enable: enable, Tags: tags, Endpoints: []ServiceEndpoint{{Proto: "https", Port: 443, Target: "http://127.0.0.1:80"}}}
	}
	put := func(list ...Service) {
		t.Helper()
		if code := doJSON(t, "PUT", url+"/services", map[string]any{"services": append([]Service{}, list...)}, nil); code != 200 {
			t.Fatal(code)
		}
	}
	view := func() (v ServicesView) {
		doJSON(t, "GET", url+"/services", nil, &v)
		return
	}
	until := func(what string, cond func(v ServicesView) bool) {
		t.Helper()
		waitFor(t, what, func() bool { v := view(); return !v.Busy && cond(v) })
	}
	put(svc("1", "app", true, "tag:web"), svc("2", "own", true, "tag:own"))
	if code := doJSON(t, "POST", url+"/services/app/claim", nil, nil); code != 409 {
		t.Errorf("实例未运行时不能接管: %d", code)
	}
	if code := doJSON(t, "PUT", url+"/enable", map[string]bool{"enable": true}, nil); code != 200 {
		t.Fatal(code)
	}
	until("首次同步", func(v ServicesView) bool { return v.Services[1].Definition == definitionManaged })
	v := view()
	if v.Services[0].Definition != definitionExternal || !v.Services[0].DefinitionMismatch {
		t.Errorf("已有定义应视为外部创建且端口不同: %+v", v.Services[0])
	}
	if !slices.Equal(v.TagSuggestions, []string{"tag:own", "tag:prod", "tag:server", "tag:web"}) {
		t.Errorf("标签建议错误: %v", v.TagSuggestions)
	}
	if slices.Contains(f.take(), "PUT svc:app") {
		t.Error("外部创建的定义不应被修改")
	}
	if code := doJSON(t, "POST", url+"/services/none/claim", nil, nil); code != 404 {
		t.Errorf("不存在的 Service 不能接管: %d", code)
	}
	if code := doJSON(t, "POST", url+"/services/app/claim", nil, nil); code != 200 {
		t.Fatal(code)
	}
	until("接管", func(v ServicesView) bool { return v.Services[0].Definition == definitionManaged })
	// 后台原有的标签列为外部标签；读回视图原样保存后不会混进 Service 自己的标签
	v = view()
	if !slices.Equal(v.Services[0].ExternalTags, []string{"tag:prod"}) || len(v.Services[1].ExternalTags) != 0 {
		t.Errorf("外部标签错误: %+v", v.Services)
	}
	if code := doJSON(t, "PUT", url+"/services", map[string]any{"services": v.Services}, nil); code != 200 || !slices.Equal(m.findInstance("a").Services[0].Tags, []string{"tag:web"}) {
		t.Errorf("读回视图保存错误: %d %+v", code, m.findInstance("a").Services[0])
	}

	// 记录写入配置，修改实例时保留；后台编辑丢掉注解后重新同步即恢复
	saved := func() map[string]managedDefinition {
		m.mu.Lock()
		defer m.mu.Unlock()
		return m.findInstance("a").ManagedDefinitions
	}
	waitFor(t, "保存记录", func() bool { return saved()["own"].ID != "" && saved()["app"].Tags != nil })
	f.mu.Lock()
	delete(f.defs["svc:own"], "annotations")
	f.mu.Unlock()
	if code := doJSON(t, "POST", url+"/services/sync", nil, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "恢复归属", func() bool {
		f.mu.Lock()
		defer f.mu.Unlock()
		return f.defs["svc:own"]["annotations"] != nil
	})
	until("恢复后的状态", func(v ServicesView) bool { return v.Services[1].Definition == definitionManaged })

	// 停用后保留定义；删除 own 时接口拒绝，留待重试
	put(svc("1", "app", false, "tag:web"), svc("2", "own", true))
	waitServices(t, m)
	f.mu.Lock()
	f.deny["svc:own"] = true
	f.mu.Unlock()
	put(svc("1", "app", false, "tag:web"))
	until("删除失败", func(v ServicesView) bool {
		return len(v.PendingDefinitions) == 1 && v.PendingDefinitions[0].Name == "own" && strings.Contains(v.PendingDefinitions[0].Error, "not allowed")
	})
	f.mu.Lock()
	if f.defs["svc:app"] == nil || f.defs["svc:own"] == nil {
		t.Errorf("停用的与删除失败的定义都应还在: %v", f.defs)
	}
	f.deny["svc:own"] = false
	f.mu.Unlock()
	// 待删除列表已写入配置，修改实例时保留
	inst := *m.findInstance("a")
	inst.Remark, inst.DeletedServices, inst.ManagedDefinitions = "x", nil, nil
	if code := doJSON(t, "PUT", url, inst, nil); code != 200 {
		t.Fatal(code)
	}
	if code := doJSON(t, "POST", url+"/services/sync", nil, nil); code != 200 {
		t.Fatal(code)
	}
	until("重试删除", func(v ServicesView) bool { return len(v.PendingDefinitions) == 0 })
	f.mu.Lock()
	if f.defs["svc:own"] != nil {
		t.Error("own 的定义应已删除")
	}
	f.deny["svc:app"] = true
	f.mu.Unlock()

	// 删除停用的 Service 也删除定义；失败后可以放弃
	put()
	until("删除失败", func(v ServicesView) bool {
		return len(v.PendingDefinitions) == 1 && v.PendingDefinitions[0].Error != ""
	})
	if code := doJSON(t, "POST", url+"/services/app/keep-definition", nil, nil); code != 200 {
		t.Fatal(code)
	}
	if v := view(); len(v.PendingDefinitions) != 0 {
		t.Errorf("放弃后不应再有待删除的定义: %+v", v)
	}
	if code := doJSON(t, "POST", url+"/services/app/keep-definition", nil, nil); code != 404 {
		t.Errorf("没有待删除的定义时应返回 404: %d", code)
	}
	waitFor(t, "清理记录", func() bool { return len(saved()) == 0 })
}

// TestDeletedServicesNeedCredentials 验证清除凭据后不保留待删除的记录。
func TestDeletedServicesNeedCredentials(t *testing.T) {
	in := Instance{Name: "a", Options: Options{ManageDaemon: true, APIClientID: "cid", APIClientSecret: "s"}, DeletedServices: []string{"app", "--bad"}}
	if err := in.Validate(); err != nil || !slices.Equal(in.DeletedServices, []string{"app"}) {
		t.Errorf("应只保留有效名称: %v %v", in.DeletedServices, err)
	}
	in.APIClientID, in.APIClientSecret = "", ""
	if err := in.Validate(); err != nil || in.DeletedServices != nil {
		t.Errorf("没有凭据时应清空: %v %v", in.DeletedServices, err)
	}
}

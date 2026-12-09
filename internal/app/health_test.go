package app

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/wangwanjie/gately/internal/apitoken"
	"github.com/wangwanjie/gately/internal/module"
)

// healthStub 是带总览摘要的测试模块，failing 为 true 时摘要含 error 级别的项。
type healthStub struct {
	id      string
	failing *atomic.Bool
}

func (s healthStub) ID() string                  { return s.id }
func (s healthStub) Title() string               { return s.id }
func (s healthStub) Init(module.Env) error       { return nil }
func (s healthStub) Start(context.Context) error { return nil }
func (s healthStub) Stop() error                 { return nil }
func (s healthStub) Routes(module.Router)        {}
func (s healthStub) Summary() []module.SummaryItem {
	if s.failing.Load() {
		return []module.SummaryItem{{Label: "监听", Value: "0 / 1", Level: "error"}}
	}
	return []module.SummaryItem{{Label: "监听", Value: "1 / 1", Level: "ok"}}
}

// 健康检查免登录：默认检查数据面模块，任一监听失败返回 503；modules 参数指定检查范围；
// 响应只有状态；安全入口照常拦截，带有效 API 令牌可越过；接口文档标明免登录。
func TestHealth(t *testing.T) {
	web, pf, ddns := &atomic.Bool{}, &atomic.Bool{}, &atomic.Bool{}
	a, err := New(Options{ConfigDir: t.TempDir(), Modules: []module.Module{
		healthStub{id: "webservice", failing: web},
		healthStub{id: "portforward", failing: pf},
		healthStub{id: "ddns", failing: ddns},
	}})
	if err != nil {
		t.Fatal(err)
	}
	a.logger = log.New(io.Discard, "", 0)
	if err := a.auth.ChangeCredentials(mustInitialPassword(t, a), "admin", "test-password"); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.Handler())
	t.Cleanup(srv.Close)
	get := func(query, token string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest("GET", srv.URL+"/api/health"+query, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, strings.TrimSpace(string(b))
	}
	const okBody, badBody = `{"status":"ok"}`, `{"status":"unavailable"}`

	if code, body := get("", ""); code != 200 || body != okBody {
		t.Fatalf("正常时应返回 200 ok: %d %s", code, body)
	}
	// 默认检查范围之外的模块出错不影响健康状态
	ddns.Store(true)
	if code, body := get("", ""); code != 200 || body != okBody {
		t.Fatalf("非数据面模块出错不应影响默认检查: %d %s", code, body)
	}
	// 数据面模块监听失败：503，响应体不含模块名称与原因
	pf.Store(true)
	if code, body := get("", ""); code != http.StatusServiceUnavailable || body != badBody {
		t.Fatalf("端口转发出错应返回 503: %d %s", code, body)
	}
	// HEAD 同样可用，keepalived、负载均衡器常用
	resp, err := http.Head(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("HEAD 应与 GET 一致: %d", resp.StatusCode)
	}
	pf.Store(false)
	// 默认检查跳过未开启的模块
	a.moduleEntry("webservice").enabled = false
	web.Store(true)
	if code, _ := get("", ""); code != 200 {
		t.Fatalf("未开启的模块应跳过: %d", code)
	}

	// modules 参数：只检查列出的模块；列出的模块未开启时不可用
	if code, _ := get("?modules=webservice", ""); code != http.StatusServiceUnavailable {
		t.Fatalf("指定的模块未开启应返回 503: %d", code)
	}
	if code, _ := get("?modules=portforward", ""); code != 200 {
		t.Fatalf("指定的数据面模块正常应返回 200: %d", code)
	}
	// 免登录请求只能指定数据面模块：其他模块（无论存在、开启与否）一律 400，不能借此逐个探测本机开了哪些模块
	for _, q := range []string{"?modules=ddns", "?modules=nope", "?modules=portforward,ddns"} {
		if code, _ := get(q, ""); code != http.StatusBadRequest {
			t.Fatalf("免登录请求指定非数据面模块 %s 应返回 400: %d", q, code)
		}
	}
	// 无效令牌视同免登录
	if code, _ := get("?modules=ddns", "gtl_invalid"); code != http.StatusBadRequest {
		t.Fatalf("无效令牌指定非数据面模块应返回 400: %d", code)
	}
	// 带有效 API 令牌时可以检查任意模块
	_, tok, err := a.tokens.Create(apitoken.Input{Name: "health-any", Scopes: []string{"metrics:read"}})
	if err != nil {
		t.Fatal(err)
	}
	if code, _ := get("?modules=ddns", tok); code != http.StatusServiceUnavailable {
		t.Fatalf("带令牌时指定的模块出错应返回 503: %d", code)
	}
	ddns.Store(false)
	if code, _ := get("?modules=ddns,%20portforward", tok); code != 200 {
		t.Fatalf("带令牌时指定的模块都正常应返回 200: %d", code)
	}
	if code, _ := get("?modules=nope", tok); code != http.StatusServiceUnavailable {
		t.Fatalf("带令牌时指定的模块不存在应返回 503: %d", code)
	}
	// 参数为空时只检查进程能否响应
	pf.Store(true)
	if code, _ := get("?modules=", ""); code != 200 {
		t.Fatalf("modules 为空时只检查进程: %d", code)
	}
	pf.Store(false)
	if code, _ := get("?modules="+strings.Repeat("x,", healthMaxModules+1), tok); code != http.StatusBadRequest {
		t.Fatalf("模块数量超限应返回 400: %d", code)
	}

	// 接口文档标明免登录、不使用令牌，并列出 503
	cj, _ := cookiejar.New(nil)
	c := &http.Client{Jar: cj}
	if code, body := doJSON(t, c, "POST", srv.URL+"/api/login", map[string]string{"username": "admin", "password": "test-password"}); code != 200 {
		t.Fatalf("登录失败 %d %s", code, body)
	}
	// 带登录会话时同样可以检查任意模块
	if code, _ := doJSON(t, c, "GET", srv.URL+"/api/health?modules=ddns", nil); code != 200 {
		t.Fatalf("带登录会话时应可检查任意模块: %d", code)
	}
	_, doc := doJSON(t, c, "GET", srv.URL+"/api/openapi.json", nil)
	var spec struct {
		Paths map[string]map[string]map[string]any `json:"paths"`
	}
	_ = json.Unmarshal(doc, &spec)
	op := spec.Paths["/api/health"]["get"]
	if op == nil {
		t.Fatalf("健康检查应出现在接口文档中")
	}
	responses, _ := op["responses"].(map[string]any)
	if _, ok := op["security"]; ok || op["x-required-scope"] != scopeOpen || responses["503"] == nil || responses["401"] != nil {
		t.Fatalf("接口文档应标明免登录并列出 503: %v", op)
	}

	// 设置安全入口后：未经入口的请求被拦截，带任意有效 API 令牌可越过入口
	_, body := doJSON(t, c, "GET", srv.URL+"/api/system/settings", nil)
	var s settingsView
	_ = json.Unmarshal(body, &s)
	s.SafePath = "my-entry"
	if code, body := doJSON(t, c, "PUT", srv.URL+"/api/system/settings", s); code != 200 {
		t.Fatalf("保存设置失败 %d %s", code, body)
	}
	if code, _ := get("", ""); code != http.StatusNotFound {
		t.Fatalf("未经安全入口应被拦截: %d", code)
	}
	if code, _ := get("", "gtl_invalid"); code != http.StatusNotFound {
		t.Fatalf("无效令牌应被安全入口拦截: %d", code)
	}
	_, raw, err := a.tokens.Create(apitoken.Input{Name: "health", Scopes: []string{"metrics:read"}})
	if err != nil {
		t.Fatal(err)
	}
	if code, body := get("", raw); code != 200 || body != okBody {
		t.Fatalf("有效令牌应越过安全入口: %d %s", code, body)
	}
}

package ctl

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// 覆盖任意令牌可用、单项权限、需要多项权限、仅登录会话可用四类接口。
const scopedSpecJSON = `{"paths": {
  "/api/session": {"get": {"summary": "身份", "x-required-scope": "", "x-token-allowed": true}},
  "/api/ddns/tasks": {
    "get": {"summary": "任务列表", "x-required-scope": "ddns:read", "x-token-allowed": true},
    "post": {"summary": "新增任务", "x-required-scope": "ddns:write", "x-token-allowed": true}
  },
  "/api/docker/containers": {"get": {"summary": "容器列表", "x-required-scope": "docker:read", "x-token-allowed": true}},
  "/api/wol/devices": {"post": {"summary": "新增设备", "x-required-scope": "wol:write,webterminal:write", "x-token-allowed": true}},
  "/api/account": {"put": {"summary": "改密码", "x-required-scope": "!denied", "x-token-allowed": false}}
}}`

// scopedServer 模拟实例；session 为 /api/session 的响应，空串表示返回 500。
func scopedServer(t *testing.T, session string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/openapi.json":
			_, _ = w.Write([]byte(scopedSpecJSON))
		case "/api/session":
			if session == "" {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte(session))
		default:
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	t.Cleanup(srv.Close)
	c, err := NewClient(Config{URL: srv.URL, Token: "gtl_x"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// 接口清单按令牌自身的权限过滤（issue #259）。
func TestFetchOperationsFiltersByTokenScopes(t *testing.T) {
	const (
		session  = "GET /api/session"
		ddnsGet  = "GET /api/ddns/tasks"
		ddnsPost = "POST /api/ddns/tasks"
		docker   = "GET /api/docker/containers"
		wol      = "POST /api/wol/devices"
	)
	all := []string{ddnsGet, ddnsPost, docker, session, wol}
	for _, tc := range []struct {
		name, session string
		want          []string
	}{
		{"只读", `{"scopes":["ddns:read"]}`, []string{ddnsGet, session}},
		{"写权限包含读权限", `{"scopes":["ddns:write"]}`, []string{ddnsGet, ddnsPost, session}},
		{"多项权限缺一项", `{"scopes":["wol:write"]}`, []string{session}},
		{"多项权限齐全", `{"scopes":["webterminal:write","wol:write"]}`, []string{session, wol}},
		{"全部模块只读", `{"scopes":["*:read"]}`, []string{ddnsGet, docker, session}},
		{"全部权限", `{"scopes":["*"]}`, all},
		{"空权限列表", `{"scopes":[]}`, []string{session}},
		{"旧版本不返回权限时不过滤", `{"username":"api-token:x"}`, all},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ops, err := scopedServer(t, tc.session).FetchOperations(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, o := range ops {
				got = append(got, o.Method+" "+o.Path)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("接口清单不符:\n got %v\nwant %v", got, tc.want)
			}
		})
	}
}

func TestFetchOperationsSessionError(t *testing.T) {
	for _, body := range []string{"", "not json"} {
		if ops, err := scopedServer(t, body).FetchOperations(t.Context()); err == nil {
			t.Fatalf("读取权限失败时应报错，实际返回 %d 个接口", len(ops))
		}
	}
}

func TestMCPToolsFollowTokenScopes(t *testing.T) {
	c := scopedServer(t, `{"scopes":["ddns:write"]}`)
	res := rpc(t, c, MCPOptions{AllowWrite: true},
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"get_docker_containers"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_ddns_tasks"}}`)
	if tools := res[0]["result"].(map[string]any)["tools"].([]any); len(tools) != 3 {
		t.Fatalf("应只有令牌可用的 3 个工具: %v", tools)
	}
	if res[1]["error"] == nil {
		t.Fatalf("令牌无权访问的工具不应存在: %v", res[1])
	}
	if res[2]["error"] != nil {
		t.Fatalf("令牌可用的工具应能调用: %v", res[2])
	}
}

func TestBuildToolsEmptyIsArray(t *testing.T) {
	if tools := BuildTools(nil, MCPOptions{}); tools == nil {
		t.Fatal("没有工具时应为空数组，否则 tools/list 会输出 null")
	}
}

func TestCtlListFollowsTokenScopes(t *testing.T) {
	c := scopedServer(t, `{"scopes":["ddns:read"]}`)
	var out, errb bytes.Buffer
	if code := RunCtl([]string{"-url", c.base.String(), "-token", "gtl_x", "ls"}, &out, &errb); code != 0 {
		t.Fatalf("ls 失败 %d: %s", code, errb.String())
	}
	if s := out.String(); !strings.Contains(s, "/api/ddns/tasks") || strings.Contains(s, "POST") || strings.Contains(s, "docker") {
		t.Fatalf("ls 应只列出令牌可访问的接口:\n%s", s)
	}
}

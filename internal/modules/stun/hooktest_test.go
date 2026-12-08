package stun

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/hooktest"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

func newHookTestModule(t *testing.T) (*Module, *http.ServeMux) {
	t.Helper()
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := New()
	if err := m.Init(module.Env{Store: st, Logs: logbuf.New(100, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	m.Routes(stunTestRouter{mux})
	return m, mux
}

func postHookTest(t *testing.T, mux *http.ServeMux, body string) (int, hooktest.Result, string) {
	t.Helper()
	req := httptest.NewRequest("POST", "/api/stun/test-hook", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var res hooktest.Result
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	return w.Code, res, w.Body.String()
}

func varMap(vars []hooktest.Var) map[string]hooktest.Var {
	out := map[string]hooktest.Var{}
	for _, v := range vars {
		out[v.Name] = v
	}
	return out
}

// 规则还没有公网地址时用示例地址并标记；规则已有公网地址时用真实地址；未指定规则时取第一条有地址的规则。
func TestTestHookWebhookVars(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.RawQuery)
	}))
	defer srv.Close()
	m, mux := newHookTestModule(t)
	m.cfg.Rules = []Rule{{Key: "r1", Name: "nas"}, {Key: "r2", Name: "ssh"}}

	hook := `"webhook":{"url":"` + srv.URL + `/?a={ipAddr}&p={port}&n={ruleName}"}`
	code, res, body := postHookTest(t, mux, `{"key":"r1","name":"nas-edit","target":"webhook",`+hook+`}`)
	if code != 200 || res.Webhook == nil || !res.Webhook.OK {
		t.Fatalf("测试应成功: %d %s", code, body)
	}
	vars := varMap(res.Vars)
	if vars["ipAddr"].Value != sampleAddr.String() || !vars["ipAddr"].Sample || !vars["port"].Sample || vars["ruleName"].Value != "nas-edit" || vars["ruleName"].Sample {
		t.Fatalf("没有公网地址时应使用示例地址，规则名取表单: %+v", res.Vars)
	}

	m.runners["r2"] = &runner{state: RuleState{PublicAddr: "198.51.100.2:40000"}}
	code, res, body = postHookTest(t, mux, `{"target":"webhook",`+hook+`}`)
	vars = varMap(res.Vars)
	if code != 200 || vars["ipAddr"].Value != "198.51.100.2:40000" || vars["ipAddr"].Sample || vars["ruleName"].Value != "ssh" {
		t.Fatalf("全局 Webhook 应取第一条已有地址的规则: %d %s", code, body)
	}
	if len(got) != 2 || !strings.Contains(got[1], "a=198.51.100.2%3A40000&p=40000&n=ssh") {
		t.Fatalf("实际请求应带替换后的变量: %v", got)
	}

	// 指定的规则没有地址时不借用其他规则的地址
	_, res, _ = postHookTest(t, mux, `{"key":"r1","target":"webhook",`+hook+`}`)
	if v := varMap(res.Vars)["ip"]; !v.Sample {
		t.Fatalf("指定规则无地址时应为示例值: %+v", res.Vars)
	}
}

// 参数校验：未知对象、无效地址、空脚本返回 400。
func TestTestHookValidation(t *testing.T) {
	_, mux := newHookTestModule(t)
	for _, body := range []string{
		`{"target":"x"}`,
		`{"target":"webhook","webhook":{"url":"ftp://a"}}`,
		`{"target":"script","script":"  "}`,
	} {
		if code, _, _ := postHookTest(t, mux, body); code != http.StatusBadRequest {
			t.Errorf("%s 应返回 400，实际 %d", body, code)
		}
	}
}

// 脚本按正式执行相同的环境变量运行并返回输出。
func TestTestHookScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh 脚本")
	}
	m, mux := newHookTestModule(t)
	m.cfg.Rules = []Rule{{Key: "r1", Name: "nas"}}
	m.runners["r1"] = &runner{state: RuleState{PublicAddr: "198.51.100.3:41000"}}
	code, res, body := postHookTest(t, mux, `{"key":"r1","name":"nas","target":"script","script":"echo $ruleName $GATELY_PORT; exit 2"}`)
	if code != 200 || res.Script == nil || res.Script.OK || res.Script.ExitCode != 2 || !strings.Contains(res.Script.Output, "nas 41000") {
		t.Fatalf("脚本结果不对: %d %s", code, body)
	}
}

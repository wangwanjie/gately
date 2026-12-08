package cron

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/hooktest"
)

// 测试执行使用对话框中的配置，返回请求与响应或命令输出，不写入执行历史。
func TestTestRun(t *testing.T) {
	m := newModule(t)
	mux := http.NewServeMux()
	m.Routes(testRouter{mux})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	var gotQuery string
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte("pong"))
	}))
	defer hook.Close()

	code, body := post(t, srv.URL+"/api/cron/test", `{"name":"备份","type":"http","http":{"url":"`+hook.URL+`/?n={taskName}"}}`)
	var res hooktest.Result
	_ = json.Unmarshal([]byte(body), &res)
	if code != 200 || res.Webhook == nil || !res.Webhook.OK || res.Webhook.Response != "pong" || gotQuery != "n=%E5%A4%87%E4%BB%BD" {
		t.Fatalf("HTTP 任务测试结果不对: %d %s / %q", code, body, gotQuery)
	}
	if len(res.Vars) != 2 || res.Vars[0].Name != "taskName" || res.Vars[0].Value != "备份" {
		t.Fatalf("变量不对: %+v", res.Vars)
	}

	if runtime.GOOS != "windows" {
		code, body = post(t, srv.URL+"/api/cron/test", `{"name":"x","type":"command","command":"echo $GATELY_TASKNAME"}`)
		res = hooktest.Result{}
		_ = json.Unmarshal([]byte(body), &res)
		if code != 200 || res.Script == nil || !res.Script.OK || strings.TrimSpace(res.Script.Output) != "x" {
			t.Fatalf("命令任务测试结果不对: %d %s", code, body)
		}
	}
	if code, _ := post(t, srv.URL+"/api/cron/test", `{"type":"command","command":" "}`); code != http.StatusBadRequest {
		t.Fatalf("空命令应返回 400: %d", code)
	}
	if code, _ := post(t, srv.URL+"/api/cron/test", `{"type":"http","http":{"url":"x"}}`); code != http.StatusBadRequest {
		t.Fatalf("无效地址应返回 400: %d", code)
	}
	m.mu.Lock()
	n := len(m.history)
	m.mu.Unlock()
	if n != 0 {
		t.Fatalf("测试执行不应写入历史: %d", n)
	}
}

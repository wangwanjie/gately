package cron

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// 三档日志输出 × 成功 / 失败 / 重试后成功 / 重试用尽，定时与手动执行一致；历史与上次状态不受影响。
func TestLogOutputModes(t *testing.T) {
	fastRetry(t)
	const (
		done    = "执行完成"
		retry   = "次尝试失败"
		failed  = "执行失败"
		retried = "次尝试成功"
	)
	cases := []struct {
		name    string
		command string
		retries int
		ok      bool
		// want 为各档应依次出现的日志片段
		want map[string][]string
	}{
		{"成功", "true", 0, true, map[string][]string{"": {done}, LogAll: {done}, LogFailure: nil, LogNone: nil}},
		{"失败", "exit 1", 0, false, map[string][]string{"": {failed}, LogAll: {failed}, LogFailure: {failed}, LogNone: nil}},
		{"重试后成功", "FLAKY", 1, true, map[string][]string{"": {retry, retried}, LogAll: {retry, retried}, LogFailure: {retry, retried}, LogNone: nil}},
		{"重试用尽", "exit 1", 1, false, map[string][]string{"": {retry, failed}, LogAll: {retry, failed}, LogFailure: {retry, failed}, LogNone: nil}},
	}
	for _, c := range cases {
		for output, want := range c.want {
			for _, manual := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/manual=%v", c.name, output, manual), func(t *testing.T) {
					m := newModule(t)
					command := c.command
					if command == "FLAKY" {
						// 第一次失败并留下标记，第二次成功
						flag := filepath.Join(t.TempDir(), "flag")
						command = fmt.Sprintf(`[ -e %q ] || { touch %q; exit 1; }`, flag, flag)
					}
					m.cfg.Tasks = []Task{{Key: "k", Name: "job", Spec: "@daily", Command: command, Retries: c.retries, RetryInterval: 1, LogOutput: output}}
					m.execute("k", manual)
					logs := m.logs.Since(0)
					if len(logs) != len(want) {
						t.Fatalf("应有 %d 条日志: %+v", len(want), logs)
					}
					h := m.history["k"]
					if len(h) != 1 || h[0].OK != c.ok || h[0].Manual != manual || h[0].Attempts != c.retries+1 || h[0].RID == "" {
						t.Fatalf("执行历史不应受日志设置影响: %+v", h)
					}
					if h[0].Logged != (len(want) > 0) {
						t.Fatalf("logged 应反映是否写过日志: %+v", h[0])
					}
					for i, part := range want {
						if !strings.Contains(logs[i].Message, part) || logs[i].Fields[logbuf.FieldRID] != h[0].RID {
							t.Fatalf("第 %d 条日志应含 %q 并带执行 ID: %+v", i, part, logs[i])
						}
					}
				})
			}
		}
	}
}

// 不输出日志的任务失败时仍发通知。
func TestLogOutputNoneStillNotifies(t *testing.T) {
	ev := collectEvents(t)
	m := newModule(t)
	m.cfg.Tasks = []Task{{Key: "k", Name: "silent", Spec: "@daily", Command: "exit 1", LogOutput: LogNone}}
	m.execute("k", false)
	select {
	case e := <-ev:
		if e.Source != "silent" {
			t.Fatalf("事件来源不对: %+v", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("日志设置不应影响失败通知")
	}
}

// 调度失败属于配置错误，「不输出」的任务也要记录。
func TestLogOutputNoneKeepsScheduleError(t *testing.T) {
	m := newModule(t)
	m.cfg.Tasks = []Task{{Key: "k", Name: "broken", Enable: true, Spec: "bad", Command: "true", LogOutput: LogNone}}
	if err := m.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer m.Stop()
	if logs := m.logs.Since(0); len(logs) != 1 || !strings.Contains(logs[0].Message, "调度失败") {
		t.Fatalf("调度失败应始终记录: %+v", logs)
	}
}

// 全局日志级别把成功日志丢弃时，logged 也应为 false；失败日志仍在。
func TestLoggedFollowsGlobalLevel(t *testing.T) {
	m := newModule(t)
	m.logs.SetMinLevel(logbuf.LevelWarn)
	m.cfg.Tasks = []Task{{Key: "a", Name: "a", Spec: "@daily", Command: "true"}, {Key: "b", Name: "b", Spec: "@daily", Command: "exit 1"}}
	m.execute("a", false)
	m.execute("b", false)
	if m.history["a"][0].Logged || !m.history["b"][0].Logged {
		t.Fatalf("logged 应按实际写入情况: %+v", m.history)
	}
}

// 接口：缺省补 all、三个取值原样保存、非法值返回 400；旧配置读回为 all。
func TestAPILogOutput(t *testing.T) {
	m := newModule(t)
	// 旧配置：磁盘上没有 logOutput 字段
	if err := json.Unmarshal([]byte(`{"tasks":[{"key":"old","name":"old","spec":"@daily","type":"command","command":"true"}]}`), &m.cfg); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	m.Routes(testRouter{mux})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/cron/tasks")
	if err != nil {
		t.Fatal(err)
	}
	var list []TaskView
	err = json.NewDecoder(resp.Body).Decode(&list)
	resp.Body.Close()
	if err != nil || len(list) != 1 || list[0].LogOutput != LogAll {
		t.Fatalf("旧配置应读回 all: %v %+v", err, list)
	}
	for in, want := range map[string]string{"": LogAll, LogAll: LogAll, LogFailure: LogFailure, LogNone: LogNone} {
		code, body := post(t, srv.URL+"/api/cron/tasks", fmt.Sprintf(`{"name":"n","spec":"@daily","type":"command","command":"true","logOutput":%q}`, in))
		var v TaskView
		if err := json.Unmarshal([]byte(body), &v); code != 200 || err != nil || v.LogOutput != want {
			t.Fatalf("%q 应保存为 %q: %d %s", in, want, code, body)
		}
	}
	before := len(m.cfg.Tasks)
	for _, bad := range []string{"error", "ALL", " none"} {
		code, body := post(t, srv.URL+"/api/cron/tasks", fmt.Sprintf(`{"name":"n","spec":"@daily","type":"command","command":"true","logOutput":%q}`, bad))
		if code != 400 {
			t.Fatalf("非法值 %q 应返回 400: %d %s", bad, code, body)
		}
	}
	if len(m.cfg.Tasks) != before {
		t.Fatal("非法值不应写入配置")
	}
}

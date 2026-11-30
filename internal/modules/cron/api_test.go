package cron

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type testRouter struct{ mux *http.ServeMux }

func (tr testRouter) HandleFunc(p string, h http.HandlerFunc) {
	method, path, _ := strings.Cut(p, " ")
	tr.mux.HandleFunc(method+" /api/cron"+path, h)
}

func post(t *testing.T, url, body string) (int, string) {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var b strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		b.Write(buf[:n])
		if err != nil {
			break
		}
	}
	return resp.StatusCode, b.String()
}

// 重试字段经接口创建、读回、更新、重启后保留；越界值返回 400。
func TestAPIRetryFields(t *testing.T) {
	m := newModule(t)
	mux := http.NewServeMux()
	m.Routes(testRouter{mux})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	code, body := post(t, srv.URL+"/api/cron/tasks", `{"name":"a","spec":"@daily","type":"command","command":"true","retries":3,"muteFail":true}`)
	if code != 200 {
		t.Fatalf("创建失败: %d %s", code, body)
	}
	var created TaskView
	if err := json.Unmarshal([]byte(body), &created); err != nil || created.Retries != 3 || created.RetryInterval != defaultRetryInterval || !created.MuteFail {
		t.Fatalf("应保存重试次数并补默认间隔: %v %+v", err, created)
	}

	resp, err := http.Get(srv.URL + "/api/cron/tasks")
	if err != nil {
		t.Fatal(err)
	}
	var list []TaskView
	_ = json.NewDecoder(resp.Body).Decode(&list)
	resp.Body.Close()
	if len(list) != 1 || list[0].Retries != 3 || list[0].RetryInterval != defaultRetryInterval || !list[0].MuteFail {
		t.Fatalf("读回字段不对: %+v", list)
	}

	// 读回的视图（含运行状态字段）原样提交更新必须成功
	back, _ := json.Marshal(list[0])
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/cron/tasks/"+created.Key, strings.NewReader(string(back)))
	req.Header.Set("Content-Type", "application/json")
	r2, err := http.DefaultClient.Do(req)
	if err != nil || r2.StatusCode != 200 {
		t.Fatalf("读回对象原样保存失败: %v %v", err, r2)
	}
	r2.Body.Close()

	for _, bad := range []string{`"retries":6`, `"retries":-1`, `"retries":1,"retryInterval":3601`, `"retries":1,"retryInterval":-5`} {
		code, body := post(t, srv.URL+"/api/cron/tasks", `{"name":"b","spec":"@daily","type":"command","command":"true",`+bad+`}`)
		if code != 400 {
			t.Errorf("%s 应返回 400，实际 %d %s", bad, code, body)
		}
	}

	// 重新加载配置后字段仍在
	m2 := New()
	m2.store, m2.logs = m.store, m.logs
	if _, err := m2.store.Load(ID, &m2.cfg); err != nil {
		t.Fatal(err)
	}
	if len(m2.cfg.Tasks) != 1 || m2.cfg.Tasks[0].Retries != 3 || m2.cfg.Tasks[0].RetryInterval != defaultRetryInterval || !m2.cfg.Tasks[0].MuteFail {
		t.Fatalf("重启后配置丢失: %+v", m2.cfg.Tasks)
	}
}

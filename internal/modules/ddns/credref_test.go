package ddns

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/dnscreds"
	"github.com/wangwanjie/gately/internal/dnsprovider"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

type credsRouter struct{ mux *http.ServeMux }

func (tr credsRouter) HandleFunc(p string, h http.HandlerFunc) {
	method, path, _ := strings.Cut(p, " ")
	tr.mux.HandleFunc(method+" /api/dnscreds"+path, h)
}

// initCreds 以新的配置目录初始化进程内的凭据注册表，并新增一份阿里云凭据。
func initCreds(t *testing.T) dnscreds.Credential {
	t.Helper()
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := dnscreds.Default.Init(st); err != nil {
		t.Fatal(err)
	}
	c, err := dnscreds.Default.Create(dnscreds.Credential{Name: "阿里云", Provider: "alidns", Credentials: dnsprovider.Credentials{ID: "ak", Secret: "shared"}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func send(t *testing.T, method, url string, body any) (int, string) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		rd = bytes.NewReader(data)
	}
	req, _ := http.NewRequest(method, url, rd)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(data)
}

// 任务引用已保存的凭据：保存时服务商取自凭据、不保存就地填写的凭据；同步时使用凭据中的密钥，
// 修改凭据后任务重启并改用新密钥；被引用的凭据不能删除，删除任务后可以删除；引用不存在的凭据时拒绝保存。
func TestTaskCredentialRef(t *testing.T) {
	cred := initCreds(t)
	setupFakes(t)
	fp := &fakeProvider{state: map[string]string{}}
	var mu sync.Mutex
	var used []dnsprovider.Credentials
	var usedProvider []string
	providerFactory = func(name string, c dnsprovider.Credentials, _ *http.Client) (dnsprovider.Provider, error) {
		mu.Lock()
		used = append(used, c)
		usedProvider = append(usedProvider, name)
		mu.Unlock()
		return fp, nil
	}
	lastSecret := func() string {
		mu.Lock()
		defer mu.Unlock()
		if len(used) == 0 {
			return ""
		}
		return used[len(used)-1].Secret + "@" + usedProvider[len(usedProvider)-1]
	}
	oldDelay := startupDelay
	startupDelay = 0
	t.Cleanup(func() { startupDelay = oldDelay })

	m := newTestModule(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := m.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer m.Stop()
	mux := http.NewServeMux()
	m.Routes(testRouter{mux})
	dnscreds.Default.Routes(credsRouter{mux})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	task := sampleTask()
	task.Key = ""
	task.Provider = "cloudflare"
	task.Credentials = dnsprovider.Credentials{ID: "inline", Secret: "inline-secret"}
	task.CredentialKey = cred.Key
	code, body := send(t, "POST", srv.URL+"/api/ddns/tasks", task)
	if code != 200 {
		t.Fatalf("保存任务失败: %d %s", code, body)
	}
	var view TaskView
	_ = json.Unmarshal([]byte(body), &view)
	if view.Provider != "alidns" || view.CredentialKey != cred.Key || view.Credentials.ID != "" || view.Credentials.Secret != "" {
		t.Fatalf("引用凭据时服务商应取自凭据、不保存就地凭据: %+v", view.Task)
	}

	waitFor := func(want string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for lastSecret() != want && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		if got := lastSecret(); got != want {
			t.Fatalf("同步应使用 %s，实际 %s", want, got)
		}
	}
	waitFor("shared@alidns")

	if code, body := send(t, "DELETE", srv.URL+"/api/dnscreds/credentials/"+cred.Key, nil); code != 409 || !strings.Contains(body, "home") {
		t.Fatalf("被任务引用的凭据应拒绝删除: %d %s", code, body)
	}

	upd := cred
	upd.Credentials.Secret = "rotated"
	if code, body := send(t, "PUT", srv.URL+"/api/dnscreds/credentials/"+cred.Key, upd); code != 200 {
		t.Fatalf("修改凭据失败: %d %s", code, body)
	}
	waitFor("rotated@alidns")

	bad := sampleTask()
	bad.Key, bad.Name = "", "bad"
	bad.CredentialKey = "missing"
	if code, body := send(t, "POST", srv.URL+"/api/ddns/tasks", bad); code != 400 || !strings.Contains(body, "不存在") {
		t.Fatalf("引用不存在的凭据应拒绝保存: %d %s", code, body)
	}

	if code, body := send(t, "DELETE", srv.URL+"/api/ddns/tasks/"+view.Key, nil); code != 200 {
		t.Fatalf("删除任务失败: %d %s", code, body)
	}
	if code, body := send(t, "DELETE", srv.URL+"/api/dnscreds/credentials/"+cred.Key, nil); code != 200 {
		t.Fatalf("没有引用后应能删除凭据: %d %s", code, body)
	}
}

// 加载配置时登记已有任务对凭据的引用；凭据已不存在（手工编辑或恢复了旧备份）的任务标记为无效、不启动。
func TestTaskCredentialRefOnLoad(t *testing.T) {
	cred := initCreds(t)
	setupFakes(t)
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ok := sampleTask()
	ok.CredentialKey = cred.Key
	ok.Credentials = dnsprovider.Credentials{}
	missing := sampleTask()
	missing.Key, missing.Name, missing.CredentialKey = "t2", "gone", "missing"
	if err := st.Save(ID, fileConfig{Settings: Settings{Enable: true}, Tasks: []Task{ok, missing}}); err != nil {
		t.Fatal(err)
	}
	m := New()
	if err := m.Init(module.Env{Store: st, Logs: logbuf.New(100, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	if m.cfg.Tasks[0].loadErr != "" || m.cfg.Tasks[1].loadErr == "" {
		t.Fatalf("凭据不存在的任务应标记无效: %q %q", m.cfg.Tasks[0].loadErr, m.cfg.Tasks[1].loadErr)
	}
	mux := http.NewServeMux()
	dnscreds.Default.Routes(credsRouter{mux})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	if code, _ := send(t, "DELETE", srv.URL+"/api/dnscreds/credentials/"+cred.Key, nil); code != 409 {
		t.Fatalf("加载时应登记引用: %d", code)
	}
}

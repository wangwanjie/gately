package notify

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/hooktest"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

// Webhook 渠道测试用未保存的配置发送测试通知，返回变量与请求，不写入推送记录。
func TestTestWebhookChannel(t *testing.T) {
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := New()
	if err := m.Init(module.Env{Store: st, Logs: logbuf.New(100, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	m.Routes(testRouter{mux})
	var gotBody string
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
	}))
	defer hook.Close()
	post := func(body string) (int, hooktest.Result, string) {
		req := httptest.NewRequest("POST", "/channels/test-webhook", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		var res hooktest.Result
		_ = json.Unmarshal(w.Body.Bytes(), &res)
		return w.Code, res, w.Body.String()
	}
	code, res, body := post(`{"proxy":"direct","webhook":{"url":"` + hook.URL + `","method":"POST","body":"{\"t\":\"{title}\",\"l\":\"{level}\"}"}}`)
	if code != 200 || res.Webhook == nil || !res.Webhook.OK || gotBody != res.Webhook.Body || !strings.HasSuffix(gotBody, `","l":"info"}`) {
		t.Fatalf("测试结果不对: %d %s / %s", code, body, gotBody)
	}
	if len(res.Vars) == 0 || res.Vars[0].Name != "title" || !strings.Contains(gotBody, res.Vars[0].Value) {
		t.Fatalf("变量顺序不对: %+v", res.Vars)
	}
	if code, _, _ := post(`{"webhook":{"url":"bad"}}`); code != http.StatusBadRequest {
		t.Fatalf("无效地址应返回 400: %d", code)
	}
	m.mu.Lock()
	n := len(m.history)
	m.mu.Unlock()
	if n != 0 {
		t.Fatalf("测试不应写入推送记录: %d", n)
	}
}

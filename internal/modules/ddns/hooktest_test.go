package ddns

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/hooktest"
	"github.com/wangwanjie/gately/internal/stunaddr"
)

func postTestWebhook(t *testing.T, mux *http.ServeMux, task Task) (int, hooktest.Result, string) {
	t.Helper()
	b, _ := json.Marshal(task)
	req := httptest.NewRequest("POST", "/api/ddns/test-webhook", strings.NewReader(string(b)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var res hooktest.Result
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	return w.Code, res, w.Body.String()
}

// 按表单里的 IP 来源现取地址；成功域名为已启用记录（示例值）；引用的 STUN 变量取到值或标为未取到；
// 未启用 Webhook 也可以测试；IP 获取失败时用示例地址。
func TestTestWebhook(t *testing.T) {
	_, ips := setupFakes(t)
	m := newTestModule(t)
	mux := http.NewServeMux()
	m.Routes(testRouter{mux})
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
	}))
	defer srv.Close()
	stunaddr.Set("k-hooktest", "hooktest-rule", netip.MustParseAddrPort("203.0.113.9:40009"))
	defer stunaddr.Delete("k-hooktest")

	task := sampleTask()
	task.Webhook.URL = srv.URL
	task.Webhook.Method = "POST"
	task.Webhook.Body = `{"ip":"{ipAddr}","ok":"{successDomains}","p":"{STUN_hooktest-rule_PORT}","x":"{STUN_nope_PORT}"}`
	code, res, body := postTestWebhook(t, mux, task)
	if code != 200 || res.Webhook == nil || !res.Webhook.OK {
		t.Fatalf("测试应成功: %d %s", code, body)
	}
	if gotBody != `{"ip":"203.0.113.1","ok":"example.com,nas.example.com","p":"40009","x":"{STUN_nope_PORT}"}` {
		t.Fatalf("请求正文不对: %s", gotBody)
	}
	vars := map[string]hooktest.Var{}
	for _, v := range res.Vars {
		vars[v.Name] = v
	}
	if vars["ipv4Addr"].Sample || vars["ipAddr"].Sample || !vars["successDomains"].Sample || vars["STUN_hooktest-rule_PORT"].Value != "40009" || strings.Join(res.MissingStunRules, ",") != "nope" {
		t.Fatalf("变量标记不对: %+v", res.Vars)
	}
	// 记录只用到 IPv4（AAAA 记录值为空），IPv6 与正式同步一样为空
	if vars["ipv6Addr"].Value != "" {
		t.Fatalf("用不到的地址族应为空: %+v", vars["ipv6Addr"])
	}

	ips.mu.Lock()
	ips.err = errors.New("down")
	ips.mu.Unlock()
	_, res, _ = postTestWebhook(t, mux, task)
	for _, v := range res.Vars {
		if (v.Name == "ipv4Addr" || v.Name == "ipAddr") && (v.Value != sampleIPv4 || !v.Sample) {
			t.Fatalf("取不到地址时应使用示例地址: %+v", v)
		}
	}

	task.Webhook.URL = "not a url"
	if code, _, _ := postTestWebhook(t, mux, task); code != http.StatusBadRequest {
		t.Fatalf("无效地址应返回 400: %d", code)
	}
}

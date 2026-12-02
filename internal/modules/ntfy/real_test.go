package ntfy

import (
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// 设置环境变量 NTFY_BIN 指向真实的 ntfy 程序时，验证 Gately 生成的配置能被 ntfy 接受：
// 匿名访问被拒绝，管理员令牌与账号密码都能发布并读取消息，重启后令牌保持有效。
func TestRealNtfy(t *testing.T) {
	bin := os.Getenv("NTFY_BIN")
	if bin == "" {
		t.Skip("未设置 NTFY_BIN，跳过真实 ntfy 验证")
	}
	_, srv, _ := newTestModule(t)
	doJSON(t, "PUT", srv.URL+"/api/ntfy/settings", map[string]string{"binPath": bin}, nil)
	var v ServerView
	if code := doJSON(t, "PUT", srv.URL+"/api/ntfy/server", map[string]any{"enable": true, "listenIp": "127.0.0.1", "port": 25997, "baseUrl": "http://127.0.0.1:25997", "adminUser": "boss", "adminPassword": "Passw0rd-xyz"}, &v); code != 200 {
		t.Fatalf("启用失败: %d", code)
	}
	base := v.LocalURL
	waitFor(t, "ntfy 就绪", func() bool {
		resp, err := http.Get(base + "/v1/health")
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode == 200
	})
	var sec map[string]string
	doJSON(t, "GET", srv.URL+"/api/ntfy/server/secrets", nil, &sec)

	do := func(method, path, body string, hdr map[string]string, user, pass string) (int, string) {
		req, _ := http.NewRequest(method, base+path, strings.NewReader(body))
		for k, val := range hdr {
			req.Header.Set(k, val)
		}
		if user != "" {
			req.SetBasicAuth(user, pass)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		buf := make([]byte, 4096)
		n, _ := resp.Body.Read(buf)
		return resp.StatusCode, string(buf[:n])
	}
	if code, _ := do("POST", "/gately", "anon", nil, "", ""); code != 401 && code != 403 {
		t.Fatalf("匿名发布应被拒绝: %d", code)
	}
	if code, body := do("POST", "/gately", "via token", map[string]string{"Authorization": "Bearer " + sec["token"]}, "", ""); code != 200 {
		t.Fatalf("令牌发布失败: %d %s", code, body)
	}
	if code, body := do("POST", "/gately", "via password", nil, "boss", "Passw0rd-xyz"); code != 200 {
		t.Fatalf("账号密码发布失败: %d %s", code, body)
	}
	if code, body := do("GET", "/gately/json?poll=1", "", map[string]string{"Authorization": "Bearer " + sec["token"]}, "", ""); code != 200 || !strings.Contains(body, "via token") || !strings.Contains(body, "via password") {
		t.Fatalf("读取消息失败: %d %s", code, body)
	}
	// 重启后令牌仍然有效
	doJSON(t, "POST", srv.URL+"/api/ntfy/restart", nil, nil)
	time.Sleep(500 * time.Millisecond)
	waitFor(t, "重启后令牌有效", func() bool {
		code, _ := do("POST", "/gately", "again", map[string]string{"Authorization": "Bearer " + sec["token"]}, "", "")
		return code == 200
	})
}

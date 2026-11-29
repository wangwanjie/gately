package app

import (
	"encoding/json"
	"strings"
	"testing"
)

// 「转发后台 Cookie」会把管理员会话交给站点后端：拥有 Web 服务写权限的令牌不能借它拿到会话，
// 新建、复制开启该开关的监听，或改动已开启站点的后端都应 403；登录会话不受限，令牌改其他站点、关闭开关不受影响。
func TestTokenCannotForwardAdminCookies(t *testing.T) {
	_, srv, c := fullApp(t, t.TempDir(), nil)
	_, tok := createToken(t, srv.URL, c, map[string]any{"name": "web", "scopes": []string{"webservice:write"}})

	site := func(target string, forward bool) map[string]any {
		return map[string]any{"enable": true, "domains": []string{"admin.example.com"}, "type": "proxy",
			"targets": []string{target}, "forwardAdminCookies": forward}
	}
	listener := func(sites ...map[string]any) map[string]any {
		return map[string]any{"name": "fw", "enable": false, "network": "tcp4", "listenIp": "127.0.0.1",
			"port": freeTCPPort(t), "sites": sites}
	}
	if code, body := tokenRequest(t, srv.URL, "POST", "/api/webservice/listeners", tok, listener(site("http://203.0.113.9:80", true))); code != 403 {
		t.Fatalf("令牌新建开启转发后台 Cookie 的站点应 403: %d %s", code, body)
	}
	def := listener()
	def["default"] = site("http://203.0.113.9:80", true)
	if code, body := tokenRequest(t, srv.URL, "POST", "/api/webservice/listeners", tok, def); code != 403 {
		t.Fatalf("令牌新建开启转发后台 Cookie 的默认站点应 403: %d %s", code, body)
	}

	// 登录会话可以开启
	code, out := doJSON(t, c, "POST", srv.URL+"/api/webservice/listeners", listener(site("http://127.0.0.1:9", true)))
	if code != 200 {
		t.Fatalf("登录会话应能开启: %d %s", code, out)
	}
	var l map[string]any
	if err := json.Unmarshal(out, &l); err != nil {
		t.Fatal(err)
	}
	key := l["key"].(string)
	path := "/api/webservice/listeners/" + key

	// 令牌原样保存（读回对象）可以；改名称等监听级设置也可以
	get := func() string {
		t.Helper()
		code, body := tokenRequest(t, srv.URL, "GET", "/api/webservice/listeners", tok, nil)
		var all []json.RawMessage
		if code != 200 || json.Unmarshal([]byte(body), &all) != nil {
			t.Fatalf("读取失败: %d %s", code, body)
		}
		for _, raw := range all {
			if strings.Contains(string(raw), `"key":"`+key+`"`) {
				return string(raw)
			}
		}
		t.Fatalf("找不到监听 %s", key)
		return ""
	}
	body := get()
	if code, body := tokenRequest(t, srv.URL, "PUT", path, tok, json.RawMessage(body)); code != 200 {
		t.Fatalf("令牌原样保存应成功: %d %s", code, body)
	}
	var cur map[string]any
	_ = json.Unmarshal([]byte(body), &cur)
	cur["name"] = "renamed"
	if code, body := tokenRequest(t, srv.URL, "PUT", path, tok, cur); code != 200 {
		t.Fatalf("令牌修改监听名称应成功: %d %s", code, body)
	}

	// 把已开启站点的后端改成别的服务器：403，配置不变
	sites := cur["sites"].([]any)
	s0 := sites[0].(map[string]any)
	s0["targets"] = []string{"http://203.0.113.9:80"}
	if code, body := tokenRequest(t, srv.URL, "PUT", path, tok, cur); code != 403 {
		t.Fatalf("令牌改动已开启站点的后端应 403: %d %s", code, body)
	}
	// 复制该监听：副本按新条目处理，同样 403
	s0["targets"] = []string{"http://127.0.0.1:9"}
	origPort := cur["port"]
	cur["port"] = freeTCPPort(t)
	if code, body := tokenRequest(t, srv.URL, "POST", path+"/copy", tok, cur); code != 403 {
		t.Fatalf("令牌复制开启转发后台 Cookie 的监听应 403: %d %s", code, body)
	}
	// 再加一个开启该开关的新站点：403
	cur["port"] = origPort
	cur["sites"] = append(sites, site("http://203.0.113.9:80", true))
	if code, body := tokenRequest(t, srv.URL, "PUT", path, tok, cur); code != 403 {
		t.Fatalf("令牌添加开启转发后台 Cookie 的站点应 403: %d %s", code, body)
	}
	// 关闭开关可以
	s0["forwardAdminCookies"] = false
	cur["sites"] = []any{s0}
	if code, body := tokenRequest(t, srv.URL, "PUT", path, tok, cur); code != 200 || strings.Contains(body, `"forwardAdminCookies":true`) {
		t.Fatalf("令牌关闭转发后台 Cookie 应成功: %d %s", code, body)
	}
	if body := get(); strings.Contains(body, "203.0.113.9") {
		t.Fatalf("被拒绝的改动不应保存: %s", body)
	}
}

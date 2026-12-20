package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"testing"

	"github.com/wangwanjie/gately/internal/crud"
)

// 实例收藏只接受不带凭据与查询参数的 http(s) 地址，保留已有 key、为新条目分配随机 key；只读账号只能查看。
func TestInstancesValidation(t *testing.T) {
	_, srv, admin := loginApp(t)
	bad := []map[string]string{
		{"alias": "", "url": "https://a.example"},
		{"alias": "a", "url": "ftp://a.example"},
		{"alias": "a", "url": "https://user:pw@a.example"},
		{"alias": "a", "url": "https://a.example/?token=x"},
		{"alias": "a", "url": "a.example"},
	}
	for _, it := range bad {
		if code, body := doJSON(t, admin, "PUT", srv.URL+"/api/instances", map[string]any{"instances": []any{it}}); code != 400 {
			t.Fatalf("accepted %v: %d %s", it, code, body)
		}
	}
	dup := []any{map[string]string{"alias": "a", "url": "https://a.example/"}, map[string]string{"alias": "b", "url": "https://A.example"}}
	if code, _ := doJSON(t, admin, "PUT", srv.URL+"/api/instances", map[string]any{"instances": dup}); code != 400 {
		t.Fatal("duplicate url accepted")
	}
	good := []any{
		map[string]string{"alias": " 家里路由器 ", "url": "https://router.example:16601/entry#/overview", "group": "家"},
		map[string]string{"alias": "NAS", "url": "http://192.168.1.5:16601"},
	}
	code, body := doJSON(t, admin, "PUT", srv.URL+"/api/instances", map[string]any{"instances": good})
	if code != 200 {
		t.Fatalf("save %d %s", code, body)
	}
	var got instancesFile
	_ = json.Unmarshal(body, &got)
	if len(got.Instances) != 2 || got.Instances[0].Alias != "家里路由器" || got.Instances[0].Key == "" || got.Instances[0].Key == got.Instances[1].Key {
		t.Fatalf("%+v", got)
	}
	// 保留已有 key，新增条目分配新 key
	keep := got.Instances[0].Key
	next := []any{got.Instances[0], map[string]string{"alias": "新", "url": "https://n.example"}}
	_, body = doJSON(t, admin, "PUT", srv.URL+"/api/instances", map[string]any{"instances": next})
	_ = json.Unmarshal(body, &got)
	if got.Instances[0].Key != keep || got.Instances[1].Key == got.Instances[0].Key {
		t.Fatalf("keys %+v", got)
	}
	// 只读账号可以查看，不能修改
	if code, body := doJSON(t, admin, "POST", srv.URL+"/api/account/users", map[string]string{"username": "viewer", "password": "tide-Lamp-47-oak"}); code != 200 {
		t.Fatalf("add user %d %s", code, body)
	}
	jar, _ := cookiejar.New(nil)
	ro := &http.Client{Jar: jar}
	doJSON(t, ro, "POST", srv.URL+"/api/login", map[string]string{"username": "viewer", "password": "tide-Lamp-47-oak"})
	code, body = doJSON(t, ro, "GET", srv.URL+"/api/instances", nil)
	if code != 200 || !bytes.Contains(body, []byte("n.example")) {
		t.Fatalf("readonly get %d %s", code, body)
	}
	// 只读身份看不到地址路径（可能是对方实例的安全入口）
	var roGot instancesFile
	_ = json.Unmarshal(body, &roGot)
	if bytes.Contains(body, []byte("entry")) || roGot.Instances[0].URL != "https://router.example:16601/"+crud.SecretMask || roGot.Instances[1].URL != "https://n.example/" {
		t.Fatalf("readonly urls not reduced to origin: %s", body)
	}
	if code, _ := doJSON(t, ro, "PUT", srv.URL+"/api/instances", map[string]any{"instances": []any{}}); code != http.StatusForbidden {
		t.Fatalf("readonly put %d", code)
	}
}

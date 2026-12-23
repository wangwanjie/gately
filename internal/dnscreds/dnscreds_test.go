package dnscreds

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/dnsprovider"
)

type testRouter struct{ mux *http.ServeMux }

func (tr testRouter) HandleFunc(p string, h http.HandlerFunc) {
	method, path, _ := strings.Cut(p, " ")
	tr.mux.HandleFunc(method+" /api/dnscreds"+path, h)
}

func newTestRegistry(t *testing.T) (*Registry, *config.Store, *httptest.Server) {
	t.Helper()
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := New()
	if err := r.Init(st); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	r.Routes(testRouter{mux})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return r, st, srv
}

func do(t *testing.T, method, url string, body any) (int, string) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		rd = strings.NewReader(string(data))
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

func sample() Credential {
	return Credential{Name: "阿里云主账号", Provider: "alidns", Credentials: dnsprovider.Credentials{ID: "ak", Secret: "sk"}}
}

// 新增、列表脱敏、查看明文、修改时占位符保留原密钥，并写入 dnscreds.json；重新加载后内容不变。
func TestCRUDAndSecrets(t *testing.T) {
	r, st, srv := newTestRegistry(t)
	code, body := do(t, "POST", srv.URL+"/api/dnscreds/credentials", sample())
	if code != 200 {
		t.Fatalf("新增失败: %d %s", code, body)
	}
	var v View
	_ = json.Unmarshal([]byte(body), &v)
	if v.Key == "" || v.Credentials.Secret != crud.SecretMask || !v.Enable || v.Users == nil {
		t.Fatalf("响应应脱敏并分配 key: %+v", v)
	}

	_, body = do(t, "GET", srv.URL+"/api/dnscreds/credentials", nil)
	if strings.Contains(body, `"sk"`) {
		t.Fatalf("列表泄露了密钥: %s", body)
	}
	_, body = do(t, "GET", srv.URL+"/api/dnscreds/credentials/"+v.Key+"/secrets", nil)
	if !strings.Contains(body, `"secret":"sk"`) {
		t.Fatalf("查看明文失败: %s", body)
	}

	upd := v.Credential
	upd.Name = "阿里云"
	upd.Credentials.ID = "ak2"
	if code, body := do(t, "PUT", srv.URL+"/api/dnscreds/credentials/"+v.Key, upd); code != 200 {
		t.Fatalf("修改失败: %d %s", code, body)
	}
	provider, cred, err := r.Resolve(v.Key)
	if err != nil || provider != "alidns" || cred.ID != "ak2" || cred.Secret != "sk" {
		t.Fatalf("占位符应保留原密钥: %v %s %+v", err, provider, cred)
	}

	r2 := New()
	if err := r2.Init(st); err != nil {
		t.Fatal(err)
	}
	if name, p, ok := r2.Lookup(v.Key); !ok || name != "阿里云" || p != "alidns" {
		t.Fatalf("重新加载后应能找到凭据: %v %q %q", ok, name, p)
	}

	_, body = do(t, "GET", srv.URL+"/api/dnscreds/providers", nil)
	if !strings.Contains(body, `"name":"cloudflare"`) {
		t.Fatalf("服务商列表缺少 cloudflare: %.200s", body)
	}
}

// 名称必填且不重复（不区分大小写），服务商必须存在、密钥必填；附加参数只保留服务商定义的字段。
func TestValidate(t *testing.T) {
	r, _, srv := newTestRegistry(t)
	if _, err := r.Create(sample()); err != nil {
		t.Fatal(err)
	}
	cases := []func(*Credential){
		func(c *Credential) { c.Name = "  " },
		func(c *Credential) { c.Name = "阿里云主账号" },
		func(c *Credential) { c.Provider = "nope" },
		func(c *Credential) { c.Credentials.Secret = " " },
		func(c *Credential) { c.Name = strings.Repeat("长", maxNameLen+1) },
	}
	for i, mod := range cases {
		c := sample()
		c.Name = "其他"
		mod(&c)
		if code, body := do(t, "POST", srv.URL+"/api/dnscreds/credentials", c); code != 400 {
			t.Fatalf("第 %d 个用例应被拒绝: %d %s", i, code, body)
		}
	}

	cf := Credential{Name: "CF", Provider: "cloudflare", Credentials: dnsprovider.Credentials{Secret: "tok", Extra: map[string]string{"proxied": "true", "bogus": "x"}}}
	got, err := r.Create(cf)
	if err != nil {
		t.Fatal(err)
	}
	if got.Credentials.Extra["proxied"] != "true" || got.Credentials.Extra["bogus"] != "" {
		t.Fatalf("附加参数应只保留服务商定义的字段: %+v", got.Credentials.Extra)
	}
	// Resolve 返回副本，调用方修改不影响注册表
	_, cred, _ := r.Resolve(got.Key)
	cred.Extra["proxied"] = "false"
	if _, again, _ := r.Resolve(got.Key); again.Extra["proxied"] != "true" {
		t.Fatal("Resolve 应返回附加参数的副本")
	}
}

// 被引用的凭据不能删除、不能更换服务商；改名、改密钥不受影响，修改后通知订阅者。引用解除后可以删除。
func TestInUse(t *testing.T) {
	r, _, srv := newTestRegistry(t)
	c, err := r.Create(sample())
	if err != nil {
		t.Fatal(err)
	}
	changed := make(chan string, 4)
	r.Subscribe(func(key string) { changed <- key })
	r.SetUsers("ddns", map[string][]User{c.Key: {{Module: "ddns", Key: "t1", Name: "home"}}})

	code, body := do(t, "DELETE", srv.URL+"/api/dnscreds/credentials/"+c.Key, nil)
	if code != 409 || !strings.Contains(body, "home") {
		t.Fatalf("被引用的凭据应拒绝删除并列出引用方: %d %s", code, body)
	}
	if code, _ := do(t, "POST", srv.URL+"/api/dnscreds/credentials-delete", map[string]any{"keys": []string{c.Key}}); code == 200 {
		t.Fatal("批量删除也应拒绝被引用的凭据")
	}

	upd := c
	upd.Provider = "cloudflare"
	upd.Credentials = dnsprovider.Credentials{Secret: "tok"}
	if code, body := do(t, "PUT", srv.URL+"/api/dnscreds/credentials/"+c.Key, upd); code != 400 {
		t.Fatalf("被引用的凭据不应能更换服务商: %d %s", code, body)
	}

	upd = c
	upd.Credentials.Secret = "sk2"
	if code, body := do(t, "PUT", srv.URL+"/api/dnscreds/credentials/"+c.Key, upd); code != 200 {
		t.Fatalf("修改密钥失败: %d %s", code, body)
	}
	select {
	case k := <-changed:
		if k != c.Key {
			t.Fatalf("通知的 key 不对: %s", k)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("修改后应通知订阅者")
	}

	_, body = do(t, "GET", srv.URL+"/api/dnscreds/credentials", nil)
	if !strings.Contains(body, `"module":"ddns"`) {
		t.Fatalf("列表应带上引用方: %s", body)
	}

	r.SetUsers("ddns", map[string][]User{})
	if code, body := do(t, "DELETE", srv.URL+"/api/dnscreds/credentials/"+c.Key, nil); code != 200 {
		t.Fatalf("引用解除后应能删除: %d %s", code, body)
	}
	if _, _, err := r.Resolve(c.Key); err != ErrNotFound {
		t.Fatalf("删除后解析应返回 ErrNotFound: %v", err)
	}
}

// 复制凭据时占位符沿用模板密钥，名称须不同。
func TestCopy(t *testing.T) {
	r, _, srv := newTestRegistry(t)
	c, _ := r.Create(sample())
	draft := c
	draft.Name = "副本"
	draft.Credentials.Secret = crud.SecretMask
	code, body := do(t, "POST", srv.URL+"/api/dnscreds/credentials/"+c.Key+"/copy", draft)
	if code != 200 {
		t.Fatalf("复制失败: %d %s", code, body)
	}
	var v View
	_ = json.Unmarshal([]byte(body), &v)
	if _, cred, _ := r.Resolve(v.Key); cred.Secret != "sk" {
		t.Fatalf("副本应沿用模板密钥: %+v", cred)
	}
}

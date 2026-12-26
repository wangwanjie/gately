package app

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"

	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/modules/portforward"
	"github.com/wangwanjie/gately/internal/modules/webservice"
)

// oneCert 对任何域名都返回同一张自签名证书。
type oneCert struct{ cert *tls.Certificate }

func (c oneCert) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return c.cert, nil
}

func newOneCert(t *testing.T) oneCert {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "h3.test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return oneCert{&tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}}
}

// h3Admin 是经 Web 服务站点访问管理界面的测试环境：管理界面、Web 服务与端口转发模块都在运行。
type h3Admin struct {
	t   *testing.T
	a   *App
	srv *httptest.Server
	c   *http.Client
}

func newH3Admin(t *testing.T) *h3Admin {
	t.Helper()
	a, err := New(Options{ConfigDir: t.TempDir(), Modules: []module.Module{portforward.New(), webservice.New(newOneCert(t), nil)}})
	if err != nil {
		t.Fatal(err)
	}
	a.logger = log.New(io.Discard, "", 0)
	if err := a.auth.ChangeCredentials(mustInitialPassword(t, a), "admin", "test-password"); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.Handler())
	t.Cleanup(srv.Close)
	// 站点后端指向管理界面时才会附带访问路径，正式运行时由监听成功后登记
	httpx.SetAdminListen([]string{srv.Listener.Addr().String()})
	t.Cleanup(func() { httpx.SetAdminListen(nil) })
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	for _, e := range a.modules {
		if err := e.mod.Start(ctx); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = e.mod.Stop() })
	}
	jar, _ := cookiejar.New(nil)
	e := &h3Admin{t: t, a: a, srv: srv, c: &http.Client{Jar: jar}}
	e.call("POST", "/api/login", map[string]string{"username": "admin", "password": "test-password"})
	return e
}

// call 直接访问管理界面，返回响应对象。
func (e *h3Admin) call(method, path string, body any) map[string]any {
	e.t.Helper()
	code, raw := doJSON(e.t, e.c, method, e.srv.URL+path, body)
	if code != 200 {
		e.t.Fatalf("%s %s: %d %s", method, path, code, raw)
	}
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return out
}

// client 返回以 HTTP/3 访问 https://host 的客户端：连接实际拨到 127.0.0.1:port，并带着管理界面的登录 Cookie。
func (e *h3Admin) client(host string, port int) *http.Client {
	e.t.Helper()
	tr := &http3.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		Dial: func(ctx context.Context, _ string, tc *tls.Config, qc *quic.Config) (*quic.Conn, error) {
			return quic.DialAddr(ctx, "127.0.0.1:"+strconv.Itoa(port), tc, qc)
		}}
	e.t.Cleanup(func() { _ = tr.Close() })
	jar, _ := cookiejar.New(nil)
	admin, _ := url.Parse(e.srv.URL)
	entry, _ := url.Parse("https://" + host)
	jar.SetCookies(entry, e.c.Jar.Cookies(admin))
	return &http.Client{Transport: tr, Jar: jar, Timeout: 10 * time.Second}
}

// path 经 HTTP/3 读取访问路径。
func (e *h3Admin) path(c *http.Client, host string) []pathHop {
	e.t.Helper()
	code, raw := doJSON(e.t, c, "GET", "https://"+host+"/api/system/access-path", nil)
	var p accessPath
	if code != 200 || json.Unmarshal(raw, &p) != nil {
		e.t.Fatalf("%d %s", code, raw)
	}
	return p.Hops
}

// risks 经 HTTP/3 检查一次写请求的风险。
func (e *h3Admin) risks(c *http.Client, host, method, path string, body any) []pathRisk {
	e.t.Helper()
	raw, _ := json.Marshal(body)
	code, out := doJSON(e.t, c, "POST", "https://"+host+"/api/system/access-path/check",
		map[string]any{"method": method, "path": path, "body": json.RawMessage(raw)})
	var res accessCheckResult
	if code != 200 || json.Unmarshal(out, &res) != nil {
		e.t.Fatalf("%d %s", code, out)
	}
	return res.Risks
}

func (e *h3Admin) site(name, domain, target string) map[string]any {
	s := map[string]any{"enable": true, "name": name, "type": "proxy", "targets": []string{target}}
	if domain != "" {
		s["domains"] = []string{domain}
	}
	return s
}

// clone 复制 JSON 对象，修改副本不影响原对象。
func clone(m map[string]any) map[string]any {
	raw, _ := json.Marshal(m)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return out
}

func wantKinds(t *testing.T, got []pathHop, kinds ...string) {
	t.Helper()
	var ks []string
	for _, h := range got {
		ks = append(ks, h.Kind)
	}
	if strings.Join(ks, " ") != strings.Join(kinds, " ") {
		t.Fatalf("路径应为 %v: %+v", kinds, got)
	}
}

// 经 HTTP/3 访问管理界面：路径给出监听、站点、接入的本地地址与访客地址，保存前的检查同样提醒。
// 覆盖命名站点、默认站点、两层站点与监听、站点被删除。
func TestAccessPathHTTP3(t *testing.T) {
	e := newH3Admin(t)
	innerPort, port := freeTCPPort(t), freeTCPPort(t)
	inner := e.call("POST", "/api/webservice/listeners", map[string]any{
		"name": "inner", "enable": true, "network": "tcp4", "listenIp": "127.0.0.1", "port": innerPort,
		"sites":   []any{e.site("inner-panel", "two.test", e.srv.URL)},
		"default": map[string]any{"enable": false},
	})
	entry := e.call("POST", "/api/webservice/listeners", map[string]any{
		"name": "entry", "enable": true, "network": "tcp4", "listenIp": "127.0.0.1", "port": port, "tls": true, "http3": true,
		"sites": []any{
			e.site("panel", "admin.test", e.srv.URL),
			e.site("two", "two.test", "http://127.0.0.1:"+strconv.Itoa(innerPort)),
		},
		"default": e.site("", "", e.srv.URL),
	})
	key, innerKey := entry["key"].(string), inner["key"].(string)
	siteKey := entry["sites"].([]any)[0].(map[string]any)["key"].(string)
	listen := "127.0.0.1:" + strconv.Itoa(port)
	url := "/api/webservice/listeners/" + key

	// 命名站点
	c := e.client("admin.test", port)
	hs := e.path(c, "admin.test")
	wantKinds(t, hs, hopLocal, "webservice", hopAdmin)
	if h := hs[1]; h.Rule != key || h.Name != "entry" || h.Site != siteKey || h.SiteName != "panel" || h.Listen != listen || h.Missing {
		t.Fatalf("HTTP/3 应识别出监听与站点: %+v", h)
	}
	if !strings.HasPrefix(hs[0].Addr, "127.0.0.1:") {
		t.Fatalf("应给出访客地址: %+v", hs[0])
	}

	// 修改、停用、删除路径上的监听或站点都要提醒，只改名称不提醒
	edit := func(f func(l map[string]any)) map[string]any {
		l := clone(entry)
		f(l)
		return l
	}
	site0 := func(l map[string]any) map[string]any { return l["sites"].([]any)[0].(map[string]any) }
	for _, tc := range []struct {
		name, method string
		body         any
		kind         string
	}{
		{"只改名称", "PUT", edit(func(l map[string]any) { l["name"] = "x"; site0(l)["name"] = "y" }), ""},
		{"改端口", "PUT", edit(func(l map[string]any) { l["port"] = 1 }), riskEdit},
		{"关闭 HTTP/3", "PUT", edit(func(l map[string]any) { l["http3"] = false }), riskEdit},
		{"改站点后端", "PUT", edit(func(l map[string]any) { site0(l)["targets"] = []string{"http://127.0.0.1:1"} }), riskEdit},
		{"停用站点", "PUT", edit(func(l map[string]any) { site0(l)["enable"] = false }), riskDisable},
		{"删除站点", "PUT", edit(func(l map[string]any) { l["sites"] = l["sites"].([]any)[1:] }), riskDelete},
		{"删除监听", "DELETE", nil, riskDelete},
	} {
		got := e.risks(c, "admin.test", tc.method, url, tc.body)
		if tc.kind == "" {
			if len(got) != 0 {
				t.Fatalf("%s：不应报风险: %+v", tc.name, got)
			}
			continue
		}
		if len(got) != 1 || got[0].Kind != tc.kind || got[0].Hop != 1 {
			t.Fatalf("%s：应报 %s: %+v", tc.name, tc.kind, got)
		}
	}

	// 默认站点
	dc := e.client("other.test", port)
	hs = e.path(dc, "other.test")
	wantKinds(t, hs, hopLocal, "webservice", hopAdmin)
	if h := hs[1]; h.Rule != key || h.Site != "default" || h.SiteName != "" || h.Missing {
		t.Fatalf("应识别为默认站点: %+v", h)
	}

	// 两层站点：外层经 HTTP/3 接入，内层是本实例的另一个监听
	tc := e.client("two.test", port)
	hs = e.path(tc, "two.test")
	wantKinds(t, hs, hopLocal, "webservice", "webservice", hopAdmin)
	if hs[1].Rule != key || hs[1].SiteName != "two" || hs[1].Listen != listen ||
		hs[2].Rule != innerKey || hs[2].SiteName != "inner-panel" || hs[2].Listen != "127.0.0.1:"+strconv.Itoa(innerPort) {
		t.Fatalf("两层站点应逐层识别: %+v", hs)
	}
	if r := e.risks(tc, "two.test", "DELETE", "/api/webservice/listeners/"+innerKey, nil); len(r) != 1 || r[0].Hop != 2 {
		t.Fatalf("删除内层监听应提醒: %+v", r)
	}
	if r := e.risks(tc, "two.test", "DELETE", url, nil); len(r) != 1 || r[0].Hop != 1 {
		t.Fatalf("删除外层监听应提醒: %+v", r)
	}
}

// UDP 端口转发 → 站点（HTTP/3）→ 管理界面：路径从转发规则继续追溯到访客，修改转发规则时提醒
func TestAccessPathHTTP3ThroughUDPForward(t *testing.T) {
	e := newH3Admin(t)
	webPort, port := freeTCPPort(t), freeTCPPort(t)
	e.call("POST", "/api/webservice/listeners", map[string]any{
		"name": "entry", "enable": true, "network": "tcp4", "listenIp": "127.0.0.1", "port": webPort, "tls": true, "http3": true,
		"sites": []any{e.site("panel", "admin.test", e.srv.URL)}, "default": map[string]any{"enable": false},
	})
	rule := e.call("POST", "/api/portforward/rules", map[string]any{
		"name": "quic", "enable": true, "protocols": []string{"udp4"}, "listenAddress": "127.0.0.1", "listenPorts": strconv.Itoa(port),
		"targetAddresses": []string{"127.0.0.1"}, "targetPorts": strconv.Itoa(webPort),
	})
	c := e.client("admin.test", port)
	hs := e.path(c, "admin.test")
	wantKinds(t, hs, hopLocal, "portforward", "webservice", hopAdmin)
	if h := hs[1]; h.Rule != rule["key"] || h.Name != "quic" || h.Listen != "127.0.0.1:"+strconv.Itoa(port) {
		t.Fatalf("应识别出 UDP 转发规则: %+v", h)
	}
	if r := e.risks(c, "admin.test", "DELETE", "/api/portforward/rules/"+rule["key"].(string), nil); len(r) != 1 || r[0].Kind != riskDelete || r[0].Hop != 1 {
		t.Fatalf("删除 UDP 转发规则应提醒: %+v", r)
	}
}

// 站点、监听在保存后被删除，而请求仍走着旧配置（批量修改期间暂缓生效）时：站点标为已删除，不能当成默认站点；
// 监听标为已删除；没有识别出监听时两者都不标
func TestAccessPathMissingListenerAndSite(t *testing.T) {
	e := newH3Admin(t)
	l := e.call("POST", "/api/webservice/listeners", map[string]any{
		"name": "entry", "enable": false, "network": "tcp4", "port": 8443,
		"sites": []any{e.site("panel", "admin.test", e.srv.URL)}, "default": e.site("", "", e.srv.URL),
	})
	key := l["key"].(string)
	siteKey := l["sites"].([]any)[0].(map[string]any)["key"].(string)
	fill := func(rule, site string) pathHop {
		p := accessPath{Hops: []pathHop{{Kind: "webservice", Rule: rule, Site: site}}}
		e.a.fillNames(&p)
		return p.Hops[0]
	}
	if h := fill(key, siteKey); h.SiteName != "panel" || h.Missing || h.SiteMissing {
		t.Fatalf("站点存在: %+v", h)
	}
	if h := fill("", siteKey); h.Missing || h.SiteMissing || h.Name != "" {
		t.Fatalf("没有识别出监听时不应标为已删除: %+v", h)
	}
	edited := clone(l)
	edited["sites"] = []any{}
	e.call("PUT", "/api/webservice/listeners/"+key, edited)
	if h := fill(key, siteKey); h.Name != "entry" || h.Missing || !h.SiteMissing || h.SiteName != "" {
		t.Fatalf("站点已删除: %+v", h)
	}
	if h := fill(key, "default"); h.SiteMissing || h.Missing {
		t.Fatalf("默认站点仍在: %+v", h)
	}
	e.call("DELETE", "/api/webservice/listeners/"+key, nil)
	if h := fill(key, siteKey); !h.Missing || h.SiteMissing {
		t.Fatalf("监听已删除: %+v", h)
	}
}

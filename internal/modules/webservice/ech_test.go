package webservice

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/wangwanjie/gately/internal/applyhold"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/quic-go/quic-go/http3"
)

// sniCerts 记录握手时证书模块看到的 SNI：ECH 被接受时它是内层（真实）域名，被拒绝时是外层公开域名。
type sniCerts struct {
	cert *tls.Certificate
	mu   sync.Mutex
	seen []string
}

func (s *sniCerts) GetCertificate(h *tls.ClientHelloInfo) (*tls.Certificate, error) {
	s.mu.Lock()
	s.seen = append(s.seen, h.ServerName)
	s.mu.Unlock()
	return s.cert, nil
}

func (s *sniCerts) last() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.seen) == 0 {
		return ""
	}
	return s.seen[len(s.seen)-1]
}

func echListener(t *testing.T) Listener {
	t.Helper()
	l := Listener{TLS: true, MinTLS: "1.2",
		ECH:   &ECHSettings{Enable: true, PublicName: "public.example.com"},
		Sites: []Site{{Enable: true, Domains: []string{"secret.test"}, Type: TypeText, Text: "inner-site", StatusCode: 200}},
	}
	if err := prepareECH(nil, &l); err != nil {
		t.Fatal(err)
	}
	return l
}

// echGet 带着 ECHConfigList 向 addr 发起 HTTPS 请求，返回响应体与 TLS 状态。
func echGet(t *testing.T, addr string, list []byte, sni string) (string, tls.ConnectionState, error) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	c := tls.Client(conn, &tls.Config{
		ServerName:                     sni,
		MinVersion:                     tls.VersionTLS13,
		InsecureSkipVerify:             true,
		EncryptedClientHelloConfigList: list,
		// 被拒绝时用外层证书完成握手并取得重试配置，测试里不校验证书链
		EncryptedClientHelloRejectionVerify: func(tls.ConnectionState) error { return nil },
	})
	if err := c.Handshake(); err != nil {
		return "", c.ConnectionState(), err
	}
	_, _ = io.WriteString(c, "GET / HTTP/1.1\r\nHost: "+sni+"\r\nConnection: close\r\n\r\n")
	resp, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil {
		return "", c.ConnectionState(), err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return string(b), c.ConnectionState(), nil
}

func listOf(t *testing.T, k ECHKey) []byte {
	t.Helper()
	cfg, err := base64.StdEncoding.DecodeString(k.Config)
	if err != nil {
		t.Fatal(err)
	}
	return echConfigListOf(cfg)
}

// 开启 ECH 后，用 Go 客户端按生成的 ECHConfigList 完成真实握手：内层 SNI 命中站点，证书模块只看到内层域名。
func TestECHHandshakeAccepted(t *testing.T) {
	l := echListener(t)
	certs := &sniCerts{cert: selfSigned(t, "secret.test")}
	addr, _ := startRunner(t, l, certs, nil)

	body, st, err := echGet(t, addr, listOf(t, l.ECH.Keys[0]), "secret.test")
	if err != nil {
		t.Fatal(err)
	}
	if !st.ECHAccepted {
		t.Fatal("ECH 应被接受")
	}
	if body != "inner-site" {
		t.Fatalf("响应 %q，期望内层域名命中的站点", body)
	}
	if got := certs.last(); got != "secret.test" {
		t.Fatalf("证书模块看到的 SNI 为 %q，期望内层域名 secret.test", got)
	}
	for _, s := range certs.seen {
		if s == "public.example.com" {
			t.Fatal("ECH 被接受时外层公开域名不应进入证书选择")
		}
	}
}

// 未开启 ECH 的监听器忽略 ECH 扩展：握手以外层域名完成，客户端得到「被拒绝」且没有重试配置。
func TestECHDisabledRejects(t *testing.T) {
	on := echListener(t)
	off := Listener{TLS: true, MinTLS: "1.2", Sites: on.Sites}
	addr, _ := startRunner(t, off, &sniCerts{cert: selfSigned(t, "public.example.com")}, nil)

	_, _, err := echGet(t, addr, listOf(t, on.ECH.Keys[0]), "secret.test")
	var rej *tls.ECHRejectionError
	if !errors.As(err, &rej) {
		t.Fatalf("期望 ECH 被拒绝，得到 %v", err)
	}
	if len(rej.RetryConfigList) != 0 {
		t.Fatal("未开启 ECH 不应下发重试配置")
	}
}

// 密钥不匹配（客户端配置过期）时握手落到外层域名，服务端下发当前配置，客户端据此重试成功。
func TestECHRetryConfig(t *testing.T) {
	l := echListener(t)
	certs := &sniCerts{cert: selfSigned(t, "public.example.com")}
	addr, _ := startRunner(t, l, certs, nil)

	stale, err := newECHKey("public.example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = echGet(t, addr, listOf(t, stale), "secret.test")
	var rej *tls.ECHRejectionError
	if !errors.As(err, &rej) {
		t.Fatalf("期望 ECH 被拒绝，得到 %v", err)
	}
	if got := certs.last(); got != "public.example.com" {
		t.Fatalf("被拒绝时应以外层公开域名选证书，得到 %q", got)
	}
	want := echConfigListOf(mustDecode(t, l.ECH.Keys[0].Config))
	if string(rej.RetryConfigList) != string(want) {
		t.Fatal("重试配置应为当前密钥的 ECHConfigList")
	}
	body, st, err := echGet(t, addr, rej.RetryConfigList, "secret.test")
	if err != nil || !st.ECHAccepted || body != "inner-site" {
		t.Fatalf("按重试配置重连应成功: %v %v %q", err, st.ECHAccepted, body)
	}
}

func mustDecode(t *testing.T, s string) []byte {
	t.Helper()
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// 轮换：新密钥立即生效，上一把密钥继续被接受，再轮换一次后最老的密钥失效；热更新不需要重启监听。
func TestECHRotateHotReload(t *testing.T) {
	l := echListener(t)
	certs := &sniCerts{cert: selfSigned(t, "secret.test")}
	addr, r := startRunner(t, l, certs, nil)
	k1 := l.ECH.Keys[0]

	rotate := func() {
		t.Helper()
		if err := rotateECH(&l); err != nil {
			t.Fatal(err)
		}
		if err := r.reload(l, nil); err != nil {
			t.Fatal(err)
		}
	}
	accepted := func(k ECHKey) bool {
		t.Helper()
		_, st, err := echGet(t, addr, listOf(t, k), "secret.test")
		var rej *tls.ECHRejectionError
		if err != nil && !errors.As(err, &rej) {
			t.Fatal(err)
		}
		return err == nil && st.ECHAccepted
	}

	rotate()
	k2 := l.ECH.Keys[0]
	if k2.ID == k1.ID || k2.Config == k1.Config {
		t.Fatal("轮换应生成新密钥")
	}
	if len(l.ECH.Keys) != 2 {
		t.Fatalf("应保留当前与上一把共 2 把密钥，得到 %d", len(l.ECH.Keys))
	}
	if !accepted(k2) || !accepted(k1) {
		t.Fatal("轮换后新旧密钥都应被接受")
	}
	rotate()
	k3 := l.ECH.Keys[0]
	if len(l.ECH.Keys) != 2 {
		t.Fatalf("密钥数应保持 2，得到 %d", len(l.ECH.Keys))
	}
	if !accepted(k3) || !accepted(k2) {
		t.Fatal("新密钥与上一把应被接受")
	}
	if accepted(k1) {
		t.Fatal("最老的密钥应已失效")
	}
}

// ECH 与普通握手共存：不带 ECH 的客户端照常以真实域名访问，TLS 1.2 客户端同样可用。
func TestECHPlainClientsStillWork(t *testing.T) {
	l := echListener(t)
	addr, _ := startRunner(t, l, &sniCerts{cert: selfSigned(t, "secret.test")}, nil)
	for _, v := range []uint16{tls.VersionTLS12, tls.VersionTLS13} {
		tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: "secret.test", MinVersion: v, MaxVersion: v}}
		req, _ := http.NewRequest("GET", "https://"+addr+"/", nil)
		req.Host = "secret.test"
		resp, err := tr.RoundTrip(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		tr.CloseIdleConnections()
		if string(b) != "inner-site" {
			t.Fatalf("TLS %x 响应 %q", v, b)
		}
	}
}

func TestPrepareECH(t *testing.T) {
	mk := func(enable bool, name string, tlsOn bool) Listener {
		return Listener{TLS: tlsOn, ECH: &ECHSettings{Enable: enable, PublicName: name}}
	}
	t.Run("未开启 HTTPS 时自动关闭并丢弃密钥", func(t *testing.T) {
		l := mk(true, "public.example.com", false)
		if err := prepareECH(nil, &l); err != nil || l.ECH.Enable || len(l.ECH.Keys) != 0 {
			t.Fatalf("应自动关闭 ECH: %v %+v", err, l.ECH)
		}
		old := mk(true, "public.example.com", true)
		if err := prepareECH(nil, &old); err != nil {
			t.Fatal(err)
		}
		off := mk(true, "public.example.com", false)
		if err := prepareECH(&old, &off); err != nil || off.ECH.Enable || len(off.ECH.Keys) != 0 {
			t.Fatalf("关闭 HTTPS 应同时关闭 ECH 并丢弃密钥: %v %+v", err, off.ECH)
		}
	})
	t.Run("公开域名校验", func(t *testing.T) {
		for _, bad := range []string{"", "localhost", "1.2.3.4", "::1", "-a.example.com", "a..com", "a_b.example.com", strings.Repeat("a", 64) + ".com"} {
			l := mk(true, bad, true)
			if err := prepareECH(nil, &l); err == nil {
				t.Fatalf("%q 应被拒绝", bad)
			}
		}
		l := mk(true, "  Public.Example.COM ", true)
		if err := prepareECH(nil, &l); err != nil || l.ECH.PublicName != "public.example.com" {
			t.Fatalf("应规范为小写: %v %q", err, l.ECH.PublicName)
		}
	})
	t.Run("关闭时丢弃密钥且不校验域名", func(t *testing.T) {
		old := mk(true, "public.example.com", true)
		if err := prepareECH(nil, &old); err != nil {
			t.Fatal(err)
		}
		l := mk(false, "", true)
		if err := prepareECH(&old, &l); err != nil || len(l.ECH.Keys) != 0 {
			t.Fatalf("关闭应清空密钥: %v %d", err, len(l.ECH.Keys))
		}
	})
	t.Run("提交的密钥被忽略，沿用已保存的", func(t *testing.T) {
		old := mk(true, "public.example.com", true)
		if err := prepareECH(nil, &old); err != nil {
			t.Fatal(err)
		}
		l := mk(true, "public.example.com", true)
		l.ECH.Keys = []ECHKey{{ID: 7, PublicName: "evil.example.com", Config: "AA==", PrivateKey: "AA=="}}
		l.ECH.ConfigList = "forged"
		if err := prepareECH(&old, &l); err != nil {
			t.Fatal(err)
		}
		if len(l.ECH.Keys) != 1 || l.ECH.Keys[0] != old.ECH.Keys[0] || l.ECH.ConfigList != "" {
			t.Fatal("应沿用已保存的密钥并清除提交的展示字段")
		}
	})
	t.Run("新增时提交的密钥被忽略", func(t *testing.T) {
		l := mk(true, "public.example.com", true)
		l.ECH.Keys = []ECHKey{{ID: 7, Config: "AA==", PrivateKey: "AA=="}}
		if err := prepareECH(nil, &l); err != nil {
			t.Fatal(err)
		}
		if len(l.ECH.Keys) != 1 || l.ECH.Keys[0].ID == 7 && l.ECH.Keys[0].Config == "AA==" {
			t.Fatal("新增监听应生成自己的密钥")
		}
	})
	t.Run("改公开域名生成新密钥并保留上一把", func(t *testing.T) {
		old := mk(true, "a.example.com", true)
		if err := prepareECH(nil, &old); err != nil {
			t.Fatal(err)
		}
		l := mk(true, "b.example.com", true)
		if err := prepareECH(&old, &l); err != nil {
			t.Fatal(err)
		}
		if len(l.ECH.Keys) != 2 || l.ECH.Keys[0].PublicName != "b.example.com" || l.ECH.Keys[1] != old.ECH.Keys[0] {
			t.Fatalf("密钥列表不符: %+v", l.ECH.Keys)
		}
		// 再改一次仍只保留 2 把
		l2 := mk(true, "c.example.com", true)
		if err := prepareECH(&l, &l2); err != nil || len(l2.ECH.Keys) != 2 || l2.ECH.Keys[1] != l.ECH.Keys[0] {
			t.Fatalf("应只保留当前与上一把: %v %+v", err, l2.ECH.Keys)
		}
	})
	t.Run("省略 ech 字段时沿用已保存的设置", func(t *testing.T) {
		old := mk(true, "public.example.com", true)
		if err := prepareECH(nil, &old); err != nil {
			t.Fatal(err)
		}
		l := Listener{TLS: true}
		if err := prepareECH(&old, &l); err != nil {
			t.Fatal(err)
		}
		if l.ECH == nil || !l.ECH.Enable || len(l.ECH.Keys) != 1 || l.ECH.Keys[0] != old.ECH.Keys[0] {
			t.Fatalf("应沿用已保存的 ECH: %+v", l.ECH)
		}
		if l.ECH == old.ECH {
			t.Fatal("不应与已保存的设置共用指针")
		}
		// 没有已保存设置时保持未设置
		n := Listener{TLS: true}
		if err := prepareECH(nil, &n); err != nil || n.ECH != nil {
			t.Fatalf("新增且未提交 ech 应保持为空: %v %+v", err, n.ECH)
		}
	})
	t.Run("复制不沿用模板密钥", func(t *testing.T) {
		src := mk(true, "public.example.com", true)
		if err := prepareECH(nil, &src); err != nil {
			t.Fatal(err)
		}
		dst := mk(true, "public.example.com", true)
		dst.ECH.fresh = true
		if err := prepareECH(&src, &dst); err != nil {
			t.Fatal(err)
		}
		if dst.ECH.Keys[0].Config == src.ECH.Keys[0].Config || dst.ECH.Keys[0].PrivateKey == src.ECH.Keys[0].PrivateKey {
			t.Fatal("副本应有独立的密钥")
		}
	})
}

// 接口视图不含私钥，带当前配置列表，且不改动内存中的配置。
func TestECHViewHidesPrivateKey(t *testing.T) {
	l := echListener(t)
	l.ECH.Keys = append(l.ECH.Keys, mustKey(t, "old.example.com"))
	v := maskECH(l)
	raw, _ := json.Marshal(v)
	for _, k := range l.ECH.Keys {
		if k.PrivateKey == "" {
			t.Fatal("测试密钥应有私钥")
		}
		if strings.Contains(string(raw), k.PrivateKey) {
			t.Fatal("视图中不应出现私钥")
		}
	}
	want := base64.StdEncoding.EncodeToString(echConfigListOf(mustDecode(t, l.ECH.Keys[0].Config)))
	if v.ECH.ConfigList != want {
		t.Fatal("视图应带当前密钥的 ECHConfigList")
	}
	if l.ECH.Keys[0].PrivateKey == "" || l.ECH.ConfigList != "" {
		t.Fatal("输出视图不应改动配置本身")
	}
	l.ECH.Enable = false
	if maskECH(l).ECH.ConfigList != "" {
		t.Fatal("未开启时不输出配置列表")
	}
}

func mustKey(t *testing.T, name string) ECHKey {
	t.Helper()
	k, err := newECHKey(name, nil)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// 损坏的私钥不会让监听崩溃：按未开启处理，普通访问照常。
func TestECHBrokenKeysDisable(t *testing.T) {
	l := echListener(t)
	l.ECH.Keys[0].PrivateKey = "!!!not-base64"
	addr, _ := startRunner(t, l, &sniCerts{cert: selfSigned(t, "secret.test")}, nil)
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: "secret.test"}}
	defer tr.CloseIdleConnections()
	req, _ := http.NewRequest("GET", "https://"+addr+"/", nil)
	req.Host = "secret.test"
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("状态码 %d", resp.StatusCode)
	}
}

// 通过接口新增、修改、复制、轮换：密钥由服务端生成，接口响应不含私钥，提交的密钥被忽略，副本有独立密钥。
func TestECHAPIFlow(t *testing.T) {
	m, do := newCopyModule(t)
	body := func(v map[string]any) Listener {
		raw, _ := json.Marshal(v)
		var l Listener
		_ = json.Unmarshal(raw, &l)
		return l
	}
	ech := func(enable bool, name string) *ECHSettings { return &ECHSettings{Enable: enable, PublicName: name} }
	base := Listener{Name: "HTTPS", Port: 18443, TLS: true, ECH: ech(true, "public.example.com")}

	forged := base
	forged.ECH.Keys = []ECHKey{{ID: 9, Config: "AA==", PrivateKey: "AA=="}}
	code, out := do("POST", "/api/webservice/listeners", forged)
	if code != 200 {
		t.Fatalf("新增失败: %d %v", code, out)
	}
	raw, _ := json.Marshal(out)
	if strings.Contains(string(raw), "privateKey") {
		t.Fatalf("接口响应不应含私钥: %s", raw)
	}
	m.mu.Lock()
	key := m.cfg.Listeners[0].Key
	k1 := m.cfg.Listeners[0].ECH.Keys[0]
	m.mu.Unlock()
	if k1.PrivateKey == "" || k1.Config == "AA==" {
		t.Fatal("服务端应生成自己的密钥")
	}
	view := body(out)
	if view.ECH.ConfigList == "" || len(view.ECH.Keys) != 1 || view.ECH.Keys[0].PrivateKey != "" {
		t.Fatalf("视图应带配置列表且不含私钥: %+v", view.ECH)
	}

	// 修改其他字段不改变密钥；提交伪造的密钥无效
	upd := view
	upd.Name = "改名"
	upd.ECH.Keys = []ECHKey{{ID: 1, PublicName: "x.example.com", Config: "AA==", PrivateKey: "AA=="}}
	if code, out := do("PUT", "/api/webservice/listeners/"+key, upd); code != 200 {
		t.Fatalf("修改失败: %d %v", code, out)
	}
	m.mu.Lock()
	got := m.cfg.Listeners[0].ECH
	m.mu.Unlock()
	if len(got.Keys) != 1 || got.Keys[0] != k1 || got.ConfigList != "" {
		t.Fatalf("修改后密钥应保持不变: %+v", got)
	}

	// 新增时请求体带上已有监听的 key：不能借此继承它的 ECH 私钥
	steal := view
	steal.Name, steal.Port = "借用", 18445
	steal.ECH = nil
	if code, out := do("POST", "/api/webservice/listeners", steal); code != 200 {
		t.Fatalf("新增失败: %d %v", code, out)
	}
	m.mu.Lock()
	sl := m.cfg.Listeners[len(m.cfg.Listeners)-1]
	m.mu.Unlock()
	if sl.Key == key || (sl.ECH != nil && len(sl.ECH.Keys) > 0 && sl.ECH.Keys[0].PrivateKey == k1.PrivateKey) {
		t.Fatalf("新增监听不应沿用已有监听的 ECH 私钥: %+v", sl.ECH)
	}
	if code, _ := do("DELETE", "/api/webservice/listeners/"+sl.Key, nil); code != 200 {
		t.Fatal("删除失败")
	}

	// 复制：副本有独立密钥
	cp := view
	cp.Key, cp.Name, cp.Port = "", "副本", 18444
	cp.ECH.Keys = nil
	if code, out := do("POST", "/api/webservice/listeners/"+key+"/copy", cp); code != 200 {
		t.Fatalf("复制失败: %d %v", code, out)
	}
	m.mu.Lock()
	ck := m.cfg.Listeners[1].ECH.Keys
	m.mu.Unlock()
	if len(ck) != 1 || ck[0].PrivateKey == k1.PrivateKey || ck[0].Config == k1.Config {
		t.Fatal("副本应有独立的密钥")
	}

	// 轮换
	code, out = do("POST", "/api/webservice/listeners/"+key+"/ech/rotate", nil)
	if code != 200 {
		t.Fatalf("轮换失败: %d %v", code, out)
	}
	raw, _ = json.Marshal(out)
	if strings.Contains(string(raw), "privateKey") {
		t.Fatalf("轮换响应不应含私钥: %s", raw)
	}
	m.mu.Lock()
	rk := m.cfg.Listeners[0].ECH.Keys
	m.mu.Unlock()
	if len(rk) != 2 || rk[1] != k1 || rk[0].Config == k1.Config {
		t.Fatalf("轮换后应有新的当前密钥并保留上一把: %+v", rk)
	}
	if code, _ := do("POST", "/api/webservice/listeners/nope/ech/rotate", nil); code != 404 {
		t.Fatalf("不存在的监听应 404，得到 %d", code)
	}

	// 关闭后丢弃全部密钥，未开启时不能轮换
	off := view
	off.ECH = ech(false, "")
	if code, out := do("PUT", "/api/webservice/listeners/"+key, off); code != 200 {
		t.Fatalf("关闭失败: %d %v", code, out)
	}
	m.mu.Lock()
	left := len(m.cfg.Listeners[0].ECH.Keys)
	m.mu.Unlock()
	if left != 0 {
		t.Fatalf("关闭后应丢弃密钥，剩 %d", left)
	}
	if code, _ := do("POST", "/api/webservice/listeners/"+key+"/ech/rotate", nil); code != 400 {
		t.Fatalf("未开启 ECH 轮换应 400，得到 %d", code)
	}
}

// ECH 与 HTTP/3 同开：HTTP/3 仍可正常访问（ECH 只作用于 TCP 上的 TLS）。
func TestECHWithHTTP3(t *testing.T) {
	l := echListener(t)
	l.HTTP3 = true
	addr, _ := startRunner(t, l, &sniCerts{cert: selfSigned(t, "secret.test")}, nil)
	tr := &http3.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: "secret.test"}}
	defer tr.Close()
	req, _ := http.NewRequest("GET", "https://"+addr+"/", nil)
	req.Host = "secret.test"
	resp, err := (&http.Client{Transport: tr, Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "inner-site" || resp.ProtoMajor != 3 {
		t.Fatalf("HTTP/3 访问异常: proto=%d body=%q", resp.ProtoMajor, body)
	}
}

// 握手开销对比（只记录不断言）：普通客户端访问未开启 / 已开启 ECH 的监听，以及 ECH 客户端。
// ECH 密钥只在握手带 ECH 扩展时才读取，普通握手不应有可见差别；运行 go test -run ECHHandshakeCost -v 查看。
func TestECHHandshakeCost(t *testing.T) {
	if testing.Short() {
		t.Skip("short")
	}
	const rounds = 300
	run := func(name string, enable, useECH bool) {
		l := Listener{TLS: true, MinTLS: "1.2", Sites: []Site{{Enable: true, Domains: []string{"secret.test"}, Type: TypeText, Text: "x", StatusCode: 200}}}
		if enable {
			l.ECH = &ECHSettings{Enable: true, PublicName: "public.example.com"}
			if err := prepareECH(nil, &l); err != nil {
				t.Fatal(err)
			}
		}
		addr, _ := startRunner(t, l, &sniCerts{cert: selfSigned(t, "secret.test")}, nil)
		var list []byte
		if useECH {
			list = echConfigListOf(mustDecode(t, l.ECH.Keys[0].Config))
		}
		start := time.Now()
		for i := 0; i < rounds; i++ {
			conn, err := net.Dial("tcp", addr)
			if err != nil {
				t.Fatal(err)
			}
			c := tls.Client(conn, &tls.Config{ServerName: "secret.test", MinVersion: tls.VersionTLS13, InsecureSkipVerify: true,
				EncryptedClientHelloConfigList: list, EncryptedClientHelloRejectionVerify: func(tls.ConnectionState) error { return nil }})
			if err := c.Handshake(); err != nil {
				t.Fatal(err)
			}
			conn.Close()
		}
		t.Logf("%-14s %v/次握手", name, time.Since(start)/rounds)
	}
	run("普通/未开启", false, false)
	run("普通/已开启", true, false)
	run("ECH 客户端", true, true)
}

// 轮换接口直接替换运行中监听的 ECH 密钥（不经整表重载），返回的配置列表就是握手实际使用的当前密钥；
// 批量修改期间暂缓生效。
func TestECHRotateUpdatesRunnerKeys(t *testing.T) {
	m, do := newCopyModule(t)
	l := Listener{Name: "HTTPS", Port: 18446, TLS: true, ECH: &ECHSettings{Enable: true, PublicName: "public.example.com"}}
	if code, out := do("POST", "/api/webservice/listeners", l); code != 200 {
		t.Fatalf("新增失败: %d %v", code, out)
	}
	m.mu.Lock()
	key := m.cfg.Listeners[0].Key
	r := &listenerRunner{}
	r.setECH(m.cfg.Listeners[0].echOf())
	m.runners[key] = r
	m.mu.Unlock()
	code, out := do("POST", "/api/webservice/listeners/"+key+"/ech/rotate", nil)
	if code != 200 {
		t.Fatalf("轮换失败: %d %v", code, out)
	}
	m.mu.Lock()
	cur := m.cfg.Listeners[0].ECH.Keys
	m.mu.Unlock()
	got := *r.echKeys.Load()
	cfg0, _ := base64.StdEncoding.DecodeString(cur[0].Config)
	if len(got) != 2 || !bytes.Equal(got[0].Config, cfg0) || !got[0].SendAsRetry {
		t.Fatalf("运行中的监听应立即使用新的当前密钥: %d", len(got))
	}

	// 批量修改期间：配置已保存，运行中的密钥暂不变
	applyhold.Begin()
	defer applyhold.Drop()
	if code, _ := do("POST", "/api/webservice/listeners/"+key+"/ech/rotate", nil); code != 200 {
		t.Fatal("轮换失败")
	}
	if after := *r.echKeys.Load(); !bytes.Equal(after[0].Config, cfg0) {
		t.Fatal("批量修改期间不应立即替换密钥")
	}
	m.mu.Lock()
	delete(m.runners, key)
	m.mu.Unlock()
}

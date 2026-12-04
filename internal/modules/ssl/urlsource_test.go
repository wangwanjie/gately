package ssl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/module"
)

// URL 来源：下载证书与私钥、携带请求头、更新、失败时保留旧证书。
func TestURLSourceFetch(t *testing.T) {
	now := time.Now()
	var mu sync.Mutex
	certPEM, keyPEM := selfSigned(t, []string{"u1.example.com"}, now, now.Add(24*time.Hour))
	status := http.StatusOK
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		gotAuth = r.Header.Get("Authorization")
		if status != http.StatusOK {
			w.WriteHeader(status)
			return
		}
		switch r.URL.Path {
		case "/c.pem":
			_, _ = w.Write([]byte(certPEM))
		case "/k.pem":
			_, _ = w.Write([]byte(keyPEM))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	m := newTestModule(t)
	m.cfg.Certs = []Cert{{Key: "u", Enable: true, Source: SourceURL,
		CertURL: srv.URL + "/c.pem?sign=abc", KeyURL: srv.URL + "/k.pem", URLHeaders: "Authorization: Bearer tok"}}
	if err := m.cfg.Certs[0].Validate(m.cfg.Settings); err != nil {
		t.Fatal(err)
	}
	m.refreshURLCert("u")
	if !m.HasCertificate("u1.example.com") || m.cfg.Certs[0].CertPEM != certPEM {
		t.Fatalf("应下载并加载证书: err=%q", m.stateLocked("u").LastError)
	}
	if gotAuth != "Bearer tok" {
		t.Fatalf("请求头未带上: %q", gotAuth)
	}

	// 上游更新证书后重新拉取
	certPEM, keyPEM = selfSigned(t, []string{"u2.example.com"}, now, now.Add(48*time.Hour))
	m.refreshURLCert("u")
	if !m.HasCertificate("u2.example.com") {
		t.Fatal("上游更新后应加载新证书")
	}

	// 上游暂时不可用：保留旧证书并记录错误
	mu.Lock()
	status = http.StatusBadGateway
	mu.Unlock()
	m.refreshURLCert("u")
	if !m.HasCertificate("u2.example.com") || !strings.Contains(m.stateLocked("u").LastError, "502") {
		t.Fatalf("上游失败时应保留旧证书并报错: %q", m.stateLocked("u").LastError)
	}
	if strings.Contains(m.stateLocked("u").LastError, "sign=") {
		t.Fatalf("错误信息不应带下载地址: %q", m.stateLocked("u").LastError)
	}
}

// 下载内容不合格（私钥不匹配、证书已过期）时不替换已有证书。
func TestURLSourceRejectsBadContent(t *testing.T) {
	now := time.Now()
	good, goodKey := selfSigned(t, []string{"ok.example.com"}, now, now.Add(24*time.Hour))
	_, otherKey := selfSigned(t, []string{"x.example.com"}, now, now.Add(24*time.Hour))
	expired, expiredKey := selfSigned(t, []string{"old.example.com"}, now.Add(-48*time.Hour), now.Add(-time.Hour))
	cert, key := good, goodKey
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/c" {
			_, _ = w.Write([]byte(cert))
		} else {
			_, _ = w.Write([]byte(key))
		}
	}))
	defer srv.Close()

	m := newTestModule(t)
	m.cfg.Certs = []Cert{{Key: "u", Enable: true, Source: SourceURL, CertURL: srv.URL + "/c", KeyURL: srv.URL + "/k"}}
	m.refreshURLCert("u")
	if !m.HasCertificate("ok.example.com") {
		t.Fatalf("初次下载应成功: %q", m.stateLocked("u").LastError)
	}

	key = otherKey
	m.refreshURLCert("u")
	if m.cfg.Certs[0].CertPEM != good || m.stateLocked("u").LastError == "" {
		t.Fatal("私钥不匹配时应保留旧证书并报错")
	}
	cert, key = expired, expiredKey
	m.refreshURLCert("u")
	if m.cfg.Certs[0].CertPEM != good || !strings.Contains(m.stateLocked("u").LastError, "过期") {
		t.Fatalf("证书已过期时应保留旧证书并报错: %q", m.stateLocked("u").LastError)
	}
}

func TestURLSourceValidate(t *testing.T) {
	s := defaultSettings()
	base := Cert{Key: "u", Remark: "u", Source: SourceURL, CertURL: "https://a/c", KeyURL: "https://a/k"}
	if err := base.Validate(s); err != nil {
		t.Fatalf("合法配置应通过: %v", err)
	}
	for name, mod := range map[string]func(*Cert){
		"缺私钥地址": func(c *Cert) { c.KeyURL = "" },
		"协议不对":  func(c *Cert) { c.CertURL = "ftp://a/c" },
		"请求头格式": func(c *Cert) { c.URLHeaders = "no-colon" },
	} {
		c := base
		mod(&c)
		if err := c.Validate(s); err == nil {
			t.Errorf("%s应校验失败", name)
		}
	}
}

// 请求头在视图中脱敏，保存时占位符沿用旧值。
func TestURLSourceHeadersMasked(t *testing.T) {
	m := newTestModule(t)
	c := &Cert{Key: "u", Source: SourceURL, CertURL: "https://a/c", KeyURL: "https://a/k", URLHeaders: "Authorization: Bearer tok"}
	m.mu.Lock()
	v := m.viewLocked(c).(CertView)
	m.mu.Unlock()
	if v.URLHeaders != crud.SecretMask {
		t.Fatalf("请求头应脱敏: %q", v.URLHeaders)
	}
	dst := Cert{Source: SourceURL, CertURL: "https://a/c", KeyURL: "https://a/k", URLHeaders: crud.SecretMask}
	copyCert(c, &dst)
	if dst.URLHeaders != c.URLHeaders {
		t.Fatalf("复制时占位符应沿用: %q", dst.URLHeaders)
	}
}

// 重定向到其他主机时不转发自定义请求头；同主机跳转保留。
func TestURLSourceRedirectDropsHeaders(t *testing.T) {
	now := time.Now()
	certPEM, keyPEM := selfSigned(t, []string{"r.example.com"}, now, now.Add(24*time.Hour))
	var mu sync.Mutex
	var otherAuth, sameAuth string
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		otherAuth = r.Header.Get("X-Token")
		mu.Unlock()
		if r.URL.Path == "/c" {
			_, _ = w.Write([]byte(certPEM))
		} else {
			_, _ = w.Write([]byte(keyPEM))
		}
	}))
	defer other.Close()
	// 把 127.0.0.1 换成 localhost，使两个服务端的 Host 不同
	otherURL := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		sameAuth = r.Header.Get("X-Token")
		mu.Unlock()
		http.Redirect(w, r, otherURL+r.URL.Path, http.StatusFound)
	}))
	defer first.Close()
	c := Cert{Source: SourceURL, CertURL: first.URL + "/c", KeyURL: first.URL + "/k", URLHeaders: "X-Token: secret"}
	if _, _, err := fetchURLCert(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if sameAuth != "secret" || otherAuth != "" {
		t.Fatalf("首跳应带请求头、跨主机跳转不带: first=%q other=%q", sameAuth, otherAuth)
	}
}

// 地址中的签名参数与密码在视图中隐藏，保存时占位形式沿用旧地址，新填写的地址原样保存。
func TestURLSourceMaskURL(t *testing.T) {
	raw := "https://u:pw@dav.example.com/d/c.pem?sign=abc"
	m := maskURL(raw)
	if strings.Contains(m, "abc") || strings.Contains(m, "pw") || !strings.Contains(m, crud.SecretMask) {
		t.Fatalf("应隐藏签名与密码: %q", m)
	}
	if maskURL("https://a/c.pem") != "https://a/c.pem" {
		t.Fatal("没有敏感内容时原样返回")
	}
	got := m
	keepURL(raw, &got)
	if got != raw {
		t.Fatalf("占位形式应沿用旧地址: %q", got)
	}
	got = "https://other/c.pem?sign=new"
	keepURL(raw, &got)
	if got != "https://other/c.pem?sign=new" {
		t.Fatalf("新地址应保留: %q", got)
	}
}

// 同一证书同时只下载一次。
func TestURLSourceNoConcurrentFetch(t *testing.T) {
	var mu sync.Mutex
	hits := 0
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		<-release
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	m := newTestModule(t)
	m.cfg.Certs = []Cert{{Key: "u", Enable: true, Source: SourceURL, CertURL: srv.URL + "/c", KeyURL: srv.URL + "/k"}}
	done := make(chan struct{})
	go func() { m.refreshURLCert("u"); close(done) }()
	for i := 0; i < 100; i++ {
		mu.Lock()
		n := hits
		mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	// 第一个尚未结束：直接返回，只记下重跑标记；多次触发合并为一次重跑
	m.refreshURLCert("u")
	m.refreshURLCert("u")
	close(release)
	<-done
	mu.Lock()
	defer mu.Unlock()
	if hits != 2 {
		t.Fatalf("重叠的拉取应不并发、结束后合并重跑一次，实际请求 %d 次", hits)
	}
}

// 旧地址下载进行中修改了地址：保存后的拉取不会丢失，旧下载结束后按新地址再拉一次。
func TestURLSourceRefetchAfterAddressChange(t *testing.T) {
	now := time.Now()
	certPEM, keyPEM := selfSigned(t, []string{"new.example.com"}, now, now.Add(24*time.Hour))
	release := make(chan struct{})
	started := make(chan struct{}, 1)
	oldSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		w.WriteHeader(http.StatusNotFound)
	}))
	defer oldSrv.Close()
	newSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/c" {
			_, _ = w.Write([]byte(certPEM))
		} else {
			_, _ = w.Write([]byte(keyPEM))
		}
	}))
	defer newSrv.Close()
	m := newTestModule(t)
	m.cfg.Certs = []Cert{{Key: "u", Enable: true, Source: SourceURL, CertURL: oldSrv.URL + "/c", KeyURL: oldSrv.URL + "/k"}}
	done := make(chan struct{})
	go func() { m.refreshURLCert("u"); close(done) }()
	<-started
	m.mu.Lock()
	m.cfg.Certs[0].CertURL, m.cfg.Certs[0].KeyURL = newSrv.URL+"/c", newSrv.URL+"/k"
	m.mu.Unlock()
	m.refreshURLCert("u")
	close(release)
	<-done
	if !m.HasCertificate("new.example.com") {
		t.Fatalf("应按新地址重新拉取: %q", m.stateLocked("u").LastError)
	}
}

// 响应超过大小上限时拒绝。
func TestURLSourceSizeLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("A", urlMaxBytes+10)))
	}))
	defer srv.Close()
	if _, _, err := fetchURLCert(t.Context(), Cert{CertURL: srv.URL, KeyURL: srv.URL}); err == nil || !strings.Contains(err.Error(), "过大") {
		t.Fatalf("超限应报错: %v", err)
	}
}

// 编辑或复制时改了下载地址的协议或主机，请求头仍为占位符：不沿用旧请求头（防止令牌发往新主机），校验报错。
func TestURLSourceHeadersNotKeptOnHostChange(t *testing.T) {
	s := defaultSettings()
	old := Cert{Key: "u", Source: SourceURL, CertURL: "https://a.example.com/c", KeyURL: "https://a.example.com/k",
		URLHeaders: "Authorization: Bearer tok"}
	for name, mod := range map[string]func(*Cert){
		"证书改主机":   func(c *Cert) { c.CertURL = "https://evil.example.com/c" },
		"私钥改主机":   func(c *Cert) { c.KeyURL = "https://evil.example.com/k" },
		"改为 http": func(c *Cert) { c.CertURL = "http://a.example.com/c" },
		"改端口":     func(c *Cert) { c.KeyURL = "https://a.example.com:8443/k" },
	} {
		for _, via := range []string{"编辑", "复制"} {
			up := old
			up.URLHeaders = crud.SecretMask
			mod(&up)
			if via == "编辑" {
				keepURLSecrets(&old, &up)
			} else {
				copyCert(&old, &up)
			}
			if up.URLHeaders == old.URLHeaders {
				t.Fatalf("%s/%s: 不应沿用旧请求头", name, via)
			}
			if err := up.Validate(s); err == nil {
				t.Fatalf("%s/%s: 应要求重新填写请求头", name, via)
			}
		}
	}
	// 只改路径：沿用旧请求头
	up := old
	up.URLHeaders = crud.SecretMask
	up.CertURL = "https://a.example.com/other"
	keepURLSecrets(&old, &up)
	if up.URLHeaders != old.URLHeaders || up.Validate(s) != nil {
		t.Fatalf("同主机改路径应沿用请求头: %q", up.URLHeaders)
	}
	// 地址带签名时改了主机：占位地址不会被沿用，校验报错
	old.CertURL = "https://a.example.com/c?sign=abc"
	up = old
	up.CertURL = strings.Replace(maskURL(old.CertURL), "a.example.com", "evil.example.com", 1)
	keepURLSecrets(&old, &up)
	if err := up.Validate(s); err == nil || strings.Contains(up.CertURL, "abc") {
		t.Fatalf("改主机后的占位地址应报错: %q %v", up.CertURL, err)
	}
}

// 带请求头或地址密码时，明文 http:// 只允许内网地址；不带凭据的 http:// 不受限制。
func TestURLSourcePlainHTTPCredentials(t *testing.T) {
	s := defaultSettings()
	for _, tc := range []struct {
		cert, key, headers string
		ok                 bool
	}{
		{"http://dav.example.com/c", "http://dav.example.com/k", "", true},
		{"http://dav.example.com/c", "http://dav.example.com/k", "Authorization: Bearer t", false},
		{"http://u:p@dav.example.com/c", "https://dav.example.com/k", "", false},
		{"https://dav.example.com/c", "https://dav.example.com/k", "Authorization: Bearer t", true},
		{"http://192.168.1.2:16601/c", "http://192.168.1.2:16601/k", "Authorization: Bearer t", true},
		{"http://[fd00::2]/c", "http://[fd00::2]/k", "Authorization: Bearer t", true},
		{"http://nas.lan/c", "http://nas/k", "Authorization: Bearer t", true},
		{"http://100.100.1.1/c", "http://127.0.0.1/k", "Authorization: Bearer t", true},
		{"http://8.8.8.8/c", "http://8.8.8.8/k", "Authorization: Bearer t", false},
	} {
		c := Cert{Source: SourceURL, CertURL: tc.cert, KeyURL: tc.key, URLHeaders: tc.headers}
		if err := c.Validate(s); (err == nil) != tc.ok {
			t.Errorf("%s %s %q: ok=%v err=%v", tc.cert, tc.key, tc.headers, tc.ok, err)
		}
	}
}

// 不跟随 https 到 http 的降级跳转。
func TestURLSourceRejectsHTTPSDowngrade(t *testing.T) {
	var mu sync.Mutex
	plainHits := 0
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		plainHits++
		mu.Unlock()
	}))
	defer plain.Close()
	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL+r.URL.Path, http.StatusFound)
	}))
	defer tlsSrv.Close()
	client := tlsSrv.Client()
	client.CheckRedirect = urlRedirectPolicy(http.Header{"X-Token": {"secret"}})
	_, err := fetchURLPEM(t.Context(), client, tlsSrv.URL+"/c", http.Header{"X-Token": {"secret"}})
	if err == nil || !strings.Contains(err.Error(), "HTTP") {
		t.Fatalf("降级跳转应报错: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if plainHits != 0 {
		t.Fatal("不应请求 http 地址")
	}
}

// 证书与私钥合并的 PEM：拉取、上传、读文件与加载旧配置后，证书内容、视图与映射文件中都不含私钥。
func TestCertPEMDropsPrivateKeyBlocks(t *testing.T) {
	now := time.Now()
	certPEM, keyPEM := selfSigned(t, []string{"merged.example.com"}, now, now.Add(24*time.Hour))
	merged := certPEM + keyPEM
	noKey := func(where, s string) {
		t.Helper()
		if strings.Contains(s, "PRIVATE KEY") {
			t.Fatalf("%s 含私钥", where)
		}
		if !strings.Contains(s, "BEGIN CERTIFICATE") {
			t.Fatalf("%s 缺少证书", where)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(merged))
	}))
	defer srv.Close()
	m := newTestModule(t)
	dir := t.TempDir()
	m.cfg.Certs = []Cert{{Key: "u", Remark: "u", Enable: true, Source: SourceURL, CertURL: srv.URL + "/c", KeyURL: srv.URL + "/k",
		Mapping: Mapping{Enable: true, Dir: dir}}}
	m.refreshURLCert("u")
	noKey("拉取的证书", m.cfg.Certs[0].CertPEM)
	m.mu.Lock()
	noKey("视图", m.viewLocked(&m.cfg.Certs[0]).(CertView).CertPEM)
	m.mu.Unlock()
	b, err := os.ReadFile(filepath.Join(dir, "u.crt"))
	if err != nil {
		t.Fatal(err)
	}
	noKey("映射文件", string(b))

	up := Cert{Source: SourceUpload, CertPEM: merged, KeyPEM: keyPEM}
	if err := up.Validate(defaultSettings()); err != nil {
		t.Fatal(err)
	}
	noKey("上传的证书", up.CertPEM)

	f := filepath.Join(dir, "merged.pem")
	if err := os.WriteFile(f, []byte(merged), 0o600); err != nil {
		t.Fatal(err)
	}
	m.cfg.Certs = append(m.cfg.Certs, Cert{Key: "f", Enable: true, Source: SourceFile, CertFile: f, KeyFile: f})
	m.mu.Lock()
	m.reloadFileLocked(&m.cfg.Certs[1])
	m.mu.Unlock()
	noKey("读取的证书文件", m.cfg.Certs[1].CertPEM)

	// 旧配置中保存的合并 PEM 在加载时清理
	m.cfg.Certs[1].CertPEM = merged
	if err := m.saveLocked(); err != nil {
		t.Fatal(err)
	}
	m2 := New()
	if err := m2.Init(module.Env{Store: m.store, Logs: m.logs}); err != nil {
		t.Fatal(err)
	}
	noKey("加载的旧配置", m2.cfg.Certs[1].CertPEM)
}

// 编辑 URL 来源证书（例如开启映射）后，即使上游离线，已有证书也立即写到映射目录。
func TestURLSourceEditAppliesMappingOffline(t *testing.T) {
	now := time.Now()
	certPEM, keyPEM := selfSigned(t, []string{"map.example.com"}, now, now.Add(24*time.Hour))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	m := newTestModule(t)
	dir := t.TempDir()
	m.cfg.Certs = []Cert{{Key: "u", Remark: "u", Enable: true, Source: SourceURL, CertURL: srv.URL + "/c", KeyURL: srv.URL + "/k",
		CertPEM: certPEM, KeyPEM: keyPEM, Mapping: Mapping{Enable: true, Dir: dir}}}
	m.mu.Lock()
	m.changedLocked("u")
	m.mu.Unlock()
	if _, err := os.Stat(filepath.Join(dir, "u.key")); err != nil {
		t.Fatalf("编辑后应立即写出映射文件: %v", err)
	}
	m.wg.Wait()
}

// URL 来源的证书临近到期（上游长期离线未更新）时同样发出到期提醒。
func TestURLSourceExpiryWarning(t *testing.T) {
	now := time.Now()
	certPEM, keyPEM := selfSigned(t, []string{"soon.example.com"}, now.Add(-80*24*time.Hour), now.Add(3*24*time.Hour))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	m := newTestModule(t)
	m.cfg.Certs = []Cert{{Key: "u", Enable: true, Source: SourceURL, CertURL: srv.URL + "/c", KeyURL: srv.URL + "/k", CertPEM: certPEM, KeyPEM: keyPEM}}
	m.checkAll(false)
	if m.stateLocked("u").lastExpiryWarn.IsZero() {
		t.Fatal("URL 来源证书临近到期应发出提醒")
	}
}

// 保存后触发的拉取计入模块生命周期：Stop 等它结束后才返回，停止后不再有下载在写配置。
func TestURLSourceStopWaitsForFetch(t *testing.T) {
	started := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-r.Context().Done()
	}))
	defer srv.Close()
	m := newTestModule(t)
	m.cfg.Certs = []Cert{{Key: "u", Enable: true, Source: SourceURL, CertURL: srv.URL + "/c", KeyURL: srv.URL + "/k"}}
	ctx, cancel := context.WithCancel(context.Background())
	if err := m.Start(ctx); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.changedLocked("u")
	m.mu.Unlock()
	<-started
	cancel()
	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	busy := m.fetching["u"]
	m.mu.Unlock()
	if busy {
		t.Fatal("Stop 返回时拉取应已结束")
	}
	// 停止后再保存不再发起拉取
	m.mu.Lock()
	m.changedLocked("u")
	busy = m.fetching["u"]
	m.mu.Unlock()
	m.wg.Wait()
	if busy {
		t.Fatal("模块停止后不应再拉取")
	}
}

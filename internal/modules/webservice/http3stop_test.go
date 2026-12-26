package webservice

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/quic-go/quic-go/http3"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/module"
)

func h3Client(t *testing.T) *http.Client {
	t.Helper()
	tr := &http3.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: "secure.test"}}
	t.Cleanup(func() { _ = tr.Close() })
	return &http.Client{Transport: tr, Timeout: 30 * time.Second}
}

// 监听停止时 HTTP/3 上的长请求（流式响应）立即结束，后端连接随之断开
func TestHTTP3StopEndsLongRequests(t *testing.T) {
	gone := make(chan struct{})
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: 1\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(gone)
	}))
	defer backend.Close()
	addr, run := startRunner(t, Listener{TLS: true, HTTP3: true, Sites: []Site{
		{Enable: true, Key: "s1", Domains: []string{"secure.test"}, Targets: []string{backend.URL}},
	}}, fakeCerts{selfSigned(t, "secure.test")}, nil)
	req, _ := http.NewRequest("GET", "https://"+addr+"/events", nil)
	req.Host = "secure.test"
	resp, err := h3Client(t).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if _, err := io.ReadFull(resp.Body, make([]byte, 9)); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	run.stop()
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("停止监听用了 %s", d)
	}
	if _, err := io.ReadAll(resp.Body); err == nil {
		t.Fatal("监听停止后流式响应应中断")
	}
	select {
	case <-gone:
	case <-time.After(5 * time.Second):
		t.Fatal("监听停止后后端请求应结束")
	}
}

// 停止监听时持有模块锁，而 HTTP/3 请求的处理函数可能正等着同一把锁（访客自助修改密码、登记 Passkey 时保存配置）。
// 停止不能无限等待这样的请求，否则两边互相等待，整个 Web 服务模块卡死
func TestHTTP3StopDoesNotWaitForModuleLock(t *testing.T) {
	store, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := New(fakeCerts{selfSigned(t, "secure.test")}, nil)
	if err := m.Init(module.Env{Store: store, Logs: testLogs()}); err != nil {
		t.Fatal(err)
	}
	users, err := normalizeAuthUsers([]AuthUser{{Name: "alice", Password: "old-password"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	l := Listener{Key: "lk", Enable: true, Network: "tcp4", ListenIP: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port, TLS: true, HTTP3: true,
		Sites: []Site{{Enable: true, Key: "s1", Domains: []string{"secure.test"}, Type: TypeText, Text: "ok", WebAuth: true, SharedUsers: true}}}
	ln.Close()
	if err := l.Validate(); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.cfg.Listeners = []Listener{l}
	m.cfg.Settings.Enable = true
	m.cfg.Settings.AuthUsers = users
	m.mu.Unlock()
	m.auth.shared.set(users, nil)
	m.auth.selfAuth.Store(true)
	saving := make(chan struct{})
	m.auth.changeShared = func(u AuthUser, hash string) error {
		close(saving)
		return m.changeSharedPassword(u, hash)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := m.Start(ctx); err != nil {
		t.Fatal(err)
	}
	c := h3Client(t)
	form := url.Values{"kind": {kindAuth}, "username": {"alice"}, "current": {"old-password"}, "next": {"new-password-1"}, "confirm": {"new-password-1"}}
	req, _ := http.NewRequest("POST", "https://"+addr+authPath+passwordSuffix, strings.NewReader(form.Encode()))
	req.Host = "secure.test"
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")

	// 与 restartLocked 相同：持锁停止监听
	m.mu.Lock()
	go func() {
		resp, err := c.Do(req)
		if err == nil {
			resp.Body.Close()
		}
	}()
	select {
	case <-saving:
	case <-time.After(10 * time.Second):
		m.mu.Unlock()
		t.Fatal("改密请求没有走到保存")
	}
	done := make(chan struct{})
	go func() {
		m.stopLocked("lk")
		m.mu.Unlock()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("停止监听与等待模块锁的 HTTP/3 请求互相等待")
	}
	// 端口已释放，可以立即按同一地址重新监听
	pc, err := net.ListenPacket("udp4", addr)
	if err != nil {
		t.Fatalf("停止后 UDP 端口应已释放: %v", err)
	}
	pc.Close()
	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
}

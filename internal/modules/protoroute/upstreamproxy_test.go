package protoroute

import (
	"bufio"
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/crud"
)

// connectProxy 启动一个 HTTP CONNECT 代理，返回其地址与收到的 CONNECT 目标通道。
func connectProxy(t *testing.T) (string, <-chan string) {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	seen := make(chan string, 8)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				br := bufio.NewReader(c)
				req, err := http.ReadRequest(br)
				if err != nil || req.Method != http.MethodConnect {
					return
				}
				seen <- req.Host
				up, err := net.DialTimeout("tcp", req.Host, time.Second)
				if err != nil {
					_, _ = io.WriteString(c, "HTTP/1.1 502 Bad Gateway\r\n\r\n")
					return
				}
				defer up.Close()
				_, _ = io.WriteString(c, "HTTP/1.1 200 OK\r\n\r\n")
				go func() { _, _ = io.Copy(up, br) }()
				_, _ = io.Copy(c, up)
			}()
		}
	}()
	return "http://" + ln.Addr().String(), seen
}

// 命中路由与默认目标的连接都经代理连接后端。
func TestForwardViaUpstreamProxy(t *testing.T) {
	portA := selfSignedTLS(t, "routeA", false, nil)
	portDefault := selfSignedTLS(t, "fallback", false, nil)
	proxy, seen := connectProxy(t)
	listenPort := freePort(t)
	rule := Rule{
		Protocols: []string{"tcp4"}, ListenAddress: "127.0.0.1", ListenPorts: strconv.Itoa(listenPort),
		TargetAddresses: []string{"127.0.0.1"}, TargetPorts: strconv.Itoa(portDefault),
		UpstreamProxy: proxy,
		Routes:        []Route{{Name: "a", Domains: []string{"a.example.com"}, TargetAddresses: []string{"127.0.0.1"}, TargetPort: portA}},
	}
	if err := rule.Validate(); err != nil {
		t.Fatal(err)
	}
	r := testRunner(rule)
	if err := r.start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer r.stop()
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(listenPort))
	for sni, want := range map[string]struct {
		name string
		port int
	}{"a.example.com": {"routeA", portA}, "other.example.org": {"fallback", portDefault}} {
		conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 3 * time.Second}, "tcp4", addr, &tls.Config{ServerName: sni, InsecureSkipVerify: true})
		if err != nil {
			t.Fatalf("%s 握手失败: %v", sni, err)
		}
		_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
		buf := make([]byte, 64)
		n, err := conn.Read(buf)
		conn.Close()
		if err != nil || strings.TrimSpace(string(buf[:n])) != want.name {
			t.Fatalf("%s 得到 %q, %v，期望 %q", sni, buf[:n], err, want.name)
		}
		select {
		case got := <-seen:
			if exp := "127.0.0.1:" + strconv.Itoa(want.port); got != exp {
				t.Fatalf("%s CONNECT 目标 = %q，期望 %q", sni, got, exp)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s 没有经过代理", sni)
		}
	}
}

// 校验：非法代理地址被拒绝，direct 存为空，掩码密码找不到原值时拒绝。
func TestUpstreamProxyValidate(t *testing.T) {
	base := Rule{Protocols: []string{"tcp"}, ListenPorts: "1", TargetAddresses: []string{"127.0.0.1"}, TargetPorts: "2"}
	r := base
	r.UpstreamProxy = "ftp://1.2.3.4"
	if err := r.Validate(); err == nil {
		t.Fatal("非法代理地址应被拒绝")
	}
	r = base
	r.UpstreamProxy = "direct"
	if err := r.Validate(); err != nil || r.UpstreamProxy != "" {
		t.Fatalf("direct 应存为空: %q, %v", r.UpstreamProxy, err)
	}
	r = base
	r.UpstreamProxy = "socks5://u:" + crud.SecretMask + "@127.0.0.1:1080"
	if err := r.Validate(); err == nil {
		t.Fatal("掩码密码找不到原值应被拒绝")
	}
}

// 输出时密码掩码，原样提交掩码时沿用已保存的密码。
func TestUpstreamProxyMaskAndKeep(t *testing.T) {
	saved := Rule{Key: "k", UpstreamProxy: "socks5://u:secret@127.0.0.1:1080"}
	m := New()
	v := m.viewLocked(saved)
	if strings.Contains(v.UpstreamProxy, "secret") || !strings.Contains(v.UpstreamProxy, crud.SecretMask) {
		t.Fatalf("输出未掩码: %q", v.UpstreamProxy)
	}
	updated := Rule{Key: "k", UpstreamProxy: v.UpstreamProxy}
	keepProxyPass(&saved, &updated)
	if updated.UpstreamProxy != saved.UpstreamProxy {
		t.Fatalf("沿用后 = %q", updated.UpstreamProxy)
	}
}

package portforward

import (
	"bufio"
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

// TCP 转发设置代理后经代理连接目标，数据正常往返。
func TestForwardViaUpstreamProxy(t *testing.T) {
	echoPort, closeEcho := tcpEcho(t)
	defer closeEcho()
	proxy, seen := connectProxy(t)
	listen := freePort(t, "tcp")
	rule := Rule{
		Key: "k", Enable: true, Protocols: []string{"tcp"}, ListenAddress: "127.0.0.1",
		ListenPorts: strconv.Itoa(listen), TargetAddresses: []string{"127.0.0.1"}, TargetPorts: strconv.Itoa(echoPort),
		UpstreamProxy: proxy,
	}
	startedModule(t, rule)
	c, err := net.DialTimeout("tcp", "127.0.0.1:"+strconv.Itoa(listen), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := echoOnce(t, c, []byte("hello")); err != nil {
		t.Fatalf("经代理应能连通: %v", err)
	}
	select {
	case got := <-seen:
		if want := "127.0.0.1:" + strconv.Itoa(echoPort); got != want {
			t.Fatalf("CONNECT 目标 = %q，期望 %q", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("代理没有收到连接")
	}
}

// 不设置代理时直连，不经任何代理。
func TestForwardWithoutProxyIsDirect(t *testing.T) {
	echoPort, closeEcho := tcpEcho(t)
	defer closeEcho()
	_, seen := connectProxy(t)
	listen := freePort(t, "tcp")
	rule := Rule{
		Key: "k", Enable: true, Protocols: []string{"tcp"}, ListenAddress: "127.0.0.1",
		ListenPorts: strconv.Itoa(listen), TargetAddresses: []string{"127.0.0.1"}, TargetPorts: strconv.Itoa(echoPort),
	}
	startedModule(t, rule)
	if !tcpEchoes(t, listen) {
		t.Fatal("直连应能连通")
	}
	select {
	case got := <-seen:
		t.Fatalf("不应经过代理，代理收到 %q", got)
	default:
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
	r.UpstreamProxy = " direct "
	if err := r.Validate(); err != nil || r.UpstreamProxy != "" {
		t.Fatalf("direct 应存为空: %q, %v", r.UpstreamProxy, err)
	}
	r = base
	r.UpstreamProxy = "socks5://u:" + crud.SecretMask + "@127.0.0.1:1080"
	if err := r.Validate(); err == nil {
		t.Fatal("掩码密码找不到原值应被拒绝")
	}
}

// 输出时密码掩码，原样提交掩码时沿用已保存的密码；复制同理。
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

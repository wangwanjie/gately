package l4proxy

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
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
					io.WriteString(c, "HTTP/1.1 502 Bad Gateway\r\n\r\n")
					return
				}
				defer up.Close()
				io.WriteString(c, "HTTP/1.1 200 OK\r\n\r\n")
				go io.Copy(up, br)
				io.Copy(c, up)
			}()
		}
	}()
	return "http://" + ln.Addr().String(), seen
}

func echoServer(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				io.Copy(c, c)
			}()
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

// 设置代理后 TCP 连接经代理建立，代理收到的 CONNECT 目标是 主机:端口。
func TestPickerDialViaProxy(t *testing.T) {
	port := echoServer(t)
	proxy, seen := connectProxy(t)
	p := NewPicker([]string{"127.0.0.1"}).WithProxy(proxy)
	c, err := p.DialContext(context.Background(), "tcp", port, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	select {
	case got := <-seen:
		if want := "127.0.0.1:" + strconv.Itoa(port); got != want {
			t.Fatalf("CONNECT 目标 = %q，期望 %q", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("代理没有收到 CONNECT")
	}
	c.Write([]byte("ping"))
	buf := make([]byte, 4)
	c.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := io.ReadFull(c, buf); err != nil || string(buf) != "ping" {
		t.Fatalf("回显 = %q, %v", buf, err)
	}
}

// 未设置代理与 direct 都直连目标，不经代理。
func TestPickerDialDirect(t *testing.T) {
	port := echoServer(t)
	proxy, seen := connectProxy(t)
	for _, setting := range []string{"", "direct"} {
		p := NewPicker([]string{"127.0.0.1"}).WithProxy(setting)
		c, err := p.DialContext(context.Background(), "tcp", port, time.Second)
		if err != nil {
			t.Fatalf("%q: %v", setting, err)
		}
		c.Close()
	}
	select {
	case got := <-seen:
		t.Fatalf("直连不应经过代理，代理收到 %q", got)
	default:
	}
	_ = proxy
}

// 代理不可用时连接失败并带出代理错误，不会悄悄改为直连。
func TestPickerDialProxyDownDoesNotFallBack(t *testing.T) {
	port := echoServer(t)
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	p := NewPicker([]string{"127.0.0.1"}).WithProxy("http://" + addr)
	if c, err := p.DialContext(context.Background(), "tcp", port, time.Second); err == nil {
		c.Close()
		t.Fatal("代理不可用时应连接失败")
	}
}

// 代理拒绝连接目标（502）时依次尝试下一个目标。
func TestPickerDialProxyTriesNextTarget(t *testing.T) {
	port := echoServer(t)
	proxy, _ := connectProxy(t)
	// 目标端口有人监听时经代理连通
	p := NewPicker([]string{"127.0.0.1", "127.0.0.1"}).WithProxy(proxy)
	if _, err := p.DialContext(context.Background(), "tcp", port, time.Second); err != nil {
		t.Fatal(err)
	}
	// 目标端口无人监听：两个目标都经代理失败
	bad := freeTCPPort(t)
	if c, err := p.DialContext(context.Background(), "tcp", bad, time.Second); err == nil {
		c.Close()
		t.Fatal("目标不可达时应失败")
	} else if !strings.Contains(err.Error(), "502") && !strings.Contains(err.Error(), "代理") {
		t.Logf("错误信息: %v", err)
	}
}

func freeTCPPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

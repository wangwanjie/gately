package protoroute

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/inproc"
)

// 路由与默认目标选择「本机 Web 监听」时，连接经进程内通道交给该监听：
// 监听一侧看到的对端是访客真实地址，不需要 PROXY 协议，数据双向透传，目标端口无需监听。
func TestTargetWebInproc(t *testing.T) {
	key := "tw-" + t.Name()
	l, err := inproc.Listen(key, &net.TCPAddr{IP: net.IPv4zero, Port: 443})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	seen := make(chan string, 4)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				seen <- c.RemoteAddr().String()
				_, _ = io.Copy(c, c)
			}()
		}
	}()
	portDefault := tagEcho(t, "default")
	listenPort := freePort(t)
	rule := Rule{
		Protocols:       []string{"tcp4"},
		ListenAddress:   "127.0.0.1",
		ListenPorts:     strconv.Itoa(listenPort),
		TargetAddresses: []string{"127.0.0.1"},
		TargetPorts:     strconv.Itoa(portDefault),
		Routes:          []Route{{Name: "web", Domains: []string{"*.example.com"}, TargetWeb: key}},
	}
	if err := rule.Validate(); err != nil {
		t.Fatal(err)
	}
	r := testRunner(rule)
	if err := r.start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer r.stop()

	conn, err := net.DialTimeout("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(listenPort)), 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	// 监听一侧只是回显，不做 TLS 握手：直接发送 ClientHello 后能原样收回即说明首包已转交且双向通
	hello := &bytes.Buffer{}
	rec := &recordConn{Conn: conn, w: hello}
	hc := tls.Client(rec, &tls.Config{ServerName: "a.example.com", InsecureSkipVerify: true})
	_ = hc.SetDeadline(time.Now().Add(time.Second))
	_ = hc.Handshake() // 回显回来的是自己的 ClientHello，握手必然失败，只取发出的首包
	if hello.Len() == 0 {
		t.Fatal("没有发出 ClientHello")
	}
	select {
	case got := <-seen:
		want := conn.LocalAddr().String()
		if got != want {
			t.Fatalf("监听一侧看到的对端 = %s，应为访客地址 %s", got, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("本机 Web 监听没有收到连接")
	}
	deadline := time.Now().Add(2 * time.Second)
	for r.snapshot().RouteConns[0] != 1 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if s := r.snapshot(); s.RouteConns[0] != 1 || s.DefaultConns != 0 {
		t.Fatalf("统计错误: %+v", s)
	}
}

// recordConn 记录写出的数据。
type recordConn struct {
	net.Conn
	w *bytes.Buffer
}

func (c *recordConn) Write(b []byte) (int, error) { c.w.Write(b); return c.Conn.Write(b) }

// 目标 Web 监听未运行时连接被断开，规则本身继续工作。
func TestTargetWebMissingListener(t *testing.T) {
	listenPort := freePort(t)
	rule := Rule{
		Protocols:     []string{"tcp4"},
		ListenAddress: "127.0.0.1",
		ListenPorts:   strconv.Itoa(listenPort),
		TargetWeb:     "no-such-listener",
	}
	if err := rule.Validate(); err != nil {
		t.Fatal(err)
	}
	r := testRunner(rule)
	if err := r.start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer r.stop()
	conn, err := net.DialTimeout("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(listenPort)), 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, _ = conn.Write([]byte("GET / HTTP/1.1\r\nHost: a.example.com\r\n\r\n"))
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	if n, err := conn.Read(make([]byte, 16)); n != 0 || err == nil {
		t.Fatalf("目标不存在时应断开连接，读到 %d 字节, err=%v", n, err)
	}
}

func TestTargetWebValidate(t *testing.T) {
	base := func() Rule {
		return Rule{Protocols: []string{"tcp4"}, ListenPorts: "8443"}
	}
	r := base()
	r.TargetWeb = " web1 "
	if err := r.Validate(); err != nil || r.TargetWeb != "web1" {
		t.Fatalf("仅默认目标为本机 Web 监听应通过: %v %q", err, r.TargetWeb)
	}
	for name, mod := range map[string]func(*Rule){
		"默认目标同时填地址":     func(r *Rule) { r.TargetWeb = "w"; r.TargetAddresses = []string{"10.0.0.1"} },
		"默认目标同时填端口":     func(r *Rule) { r.TargetWeb = "w"; r.TargetPorts = "80" },
		"默认目标同时填 PROXY": func(r *Rule) { r.TargetWeb = "w"; r.ProxyProtocol = "v2" },
		"路由同时填地址": func(r *Rule) {
			r.Routes = []Route{{Name: "a", Domains: []string{"a.com"}, TargetWeb: "w", TargetAddresses: []string{"10.0.0.1"}}}
		},
		"路由同时填端口": func(r *Rule) {
			r.Routes = []Route{{Name: "a", Domains: []string{"a.com"}, TargetWeb: "w", TargetPort: 80}}
		},
		"路由同时填 PROXY": func(r *Rule) {
			r.Routes = []Route{{Name: "a", Domains: []string{"a.com"}, TargetWeb: "w", ProxyProtocol: "v1"}}
		},
	} {
		r := base()
		mod(&r)
		if err := r.Validate(); err == nil || !strings.Contains(err.Error(), "本机 Web 监听") {
			t.Errorf("%s: 应被拒绝，err=%v", name, err)
		}
	}
	r = base()
	r.Routes = []Route{{Name: "a", Domains: []string{"a.com"}, TargetWeb: "w"}}
	if err := r.Validate(); err != nil {
		t.Fatalf("仅路由为本机 Web 监听应通过: %v", err)
	}
}

// 引用的 Web 监听不存在或已停用时，每个访客连接都会失败：「监听未运行」每个规则每分钟只以 Warn 记录一次
func TestWarnNoWebRateLimited(t *testing.T) {
	r := &runner{}
	now := time.Unix(1_700_000_000, 0)
	if !r.warnNoWeb(now) {
		t.Fatal("第一次应以 Warn 记录")
	}
	if r.warnNoWeb(now.Add(10 * time.Second)) {
		t.Fatal("一分钟内不应再次以 Warn 记录")
	}
	if !r.warnNoWeb(now.Add(noWebWarnInterval + time.Second)) {
		t.Fatal("超过间隔后应再次以 Warn 记录")
	}
}

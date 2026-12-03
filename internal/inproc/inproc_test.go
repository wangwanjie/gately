package inproc

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func tcpAddr(s string) net.Addr {
	a, _ := net.ResolveTCPAddr("tcp", s)
	return a
}

func TestDialAcceptAddrsAndHalfClose(t *testing.T) {
	l, err := Listen("k1", tcpAddr("0.0.0.0:443"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if _, err := Listen("k1", nil); err == nil {
		t.Fatal("重复登记应失败")
	}
	client := tcpAddr("203.0.113.9:5555")
	got := make(chan net.Conn, 1)
	go func() {
		c, _ := l.Accept()
		got <- c
	}()
	c, err := Dial(context.Background(), "k1", client, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	s := <-got
	defer s.Close()
	if s.RemoteAddr().String() != client.String() {
		t.Fatalf("监听一侧对端 = %v，应为访客地址", s.RemoteAddr())
	}
	if s.LocalAddr().String() != "0.0.0.0:443" {
		t.Fatalf("监听一侧本地地址 = %v", s.LocalAddr())
	}
	// 半关闭：调用方写完后 CloseWrite，监听一侧读到 EOF，仍可回写
	go func() {
		_, _ = c.Write([]byte("ping"))
		_ = c.(interface{ CloseWrite() error }).CloseWrite()
	}()
	data, err := io.ReadAll(s)
	if err != nil || string(data) != "ping" {
		t.Fatalf("ReadAll = %q, %v", data, err)
	}
	go func() { _, _ = s.Write([]byte("pong")); _ = s.Close() }()
	back, _ := io.ReadAll(c)
	if string(back) != "pong" {
		t.Fatalf("回写 = %q", back)
	}
}

func TestDialNoListenerAndClose(t *testing.T) {
	if _, err := Dial(context.Background(), "none", nil, nil); err != ErrNoListener {
		t.Fatalf("err = %v", err)
	}
	l, _ := Listen("k2", tcpAddr("127.0.0.1:1"))
	if !Has("k2") {
		t.Fatal("应已登记")
	}
	// 没人 Accept 时 Dial 阻塞，监听关闭后失败
	errc := make(chan error, 1)
	go func() { _, err := Dial(context.Background(), "k2", nil, nil); errc <- err }()
	time.Sleep(50 * time.Millisecond)
	l.Close()
	if err := <-errc; err != ErrNoListener {
		t.Fatalf("err = %v", err)
	}
	if Has("k2") {
		t.Fatal("关闭后应撤销登记")
	}
	if _, err := l.Accept(); err != net.ErrClosed {
		t.Fatalf("Accept err = %v", err)
	}
	// 同 key 可重新登记
	l2, err := Listen("k2", nil)
	if err != nil {
		t.Fatal(err)
	}
	l2.Close()
}

func TestDialContextCancel(t *testing.T) {
	l, _ := Listen("k3", tcpAddr("127.0.0.1:1"))
	defer l.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := Dial(ctx, "k3", nil, nil); err != context.DeadlineExceeded {
		t.Fatalf("err = %v", err)
	}
}

func TestDeadline(t *testing.T) {
	l, _ := Listen("k4", tcpAddr("127.0.0.1:1"))
	defer l.Close()
	go func() { c, _ := l.Accept(); _ = c }()
	c, err := Dial(context.Background(), "k4", tcpAddr("1.2.3.4:5"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetReadDeadline(time.Now().Add(30 * time.Millisecond))
	_, err = c.Read(make([]byte, 1))
	if ne, ok := err.(net.Error); !ok || !ne.Timeout() {
		t.Fatalf("err = %v", err)
	}
}

// http.Server 直接在内存监听上提供服务，请求看到的 RemoteAddr 是访客地址。
func TestHTTPServeOverInproc(t *testing.T) {
	l, _ := Listen("k5", tcpAddr("127.0.0.1:443"))
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(r.RemoteAddr))
	})}
	go srv.Serve(l)
	defer srv.Close()
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return Dial(ctx, "k5", tcpAddr("198.51.100.7:4242"), nil)
	}}
	resp, err := (&http.Client{Transport: tr}).Get("http://x/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if string(b) != "198.51.100.7:4242" {
		t.Fatalf("RemoteAddr = %q", b)
	}
}

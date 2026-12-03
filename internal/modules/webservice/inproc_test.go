package webservice

import (
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"testing"

	"github.com/wangwanjie/gately/internal/inproc"
	"github.com/wangwanjie/gately/internal/logbuf"
)

// 监听运行时登记进程内监听：连接经内存通道到达，站点看到的来源是 Dial 给定的访客地址，
// 来源 IP 白名单照常按它判断；监听停止后登记撤销，重新启动后恢复。
func TestInprocListenerServesWithClientAddr(t *testing.T) {
	l := Listener{Key: "inproc-l1", Network: "tcp4", ListenIP: "127.0.0.1",
		Default: Site{Enable: true, Type: TypeText, Text: "hello", StatusCode: 200, IPMode: IPModeWhitelist, IPList: []string{"198.51.100.7"}}}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l.Port = ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	if err := l.Validate(); err != nil {
		t.Fatal(err)
	}
	start := func() *listenerRunner {
		r, err := newListenerRunner(l, logbuf.New(50, log.New(io.Discard, "", 0)).Logger("t"), newAuthenticator("s"), nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.start(nil, nil); err != nil {
			t.Fatal(err)
		}
		return r
	}
	get := func(client string) int {
		t.Helper()
		tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			a, _ := net.ResolveTCPAddr("tcp", client)
			return inproc.Dial(ctx, "inproc-l1", a, nil)
		}}
		defer tr.CloseIdleConnections()
		resp, err := (&http.Client{Transport: tr}).Get("http://any.test/")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, resp.Body)
		return resp.StatusCode
	}
	r := start()
	if !inproc.Has("inproc-l1") {
		t.Fatal("监听启动后应登记进程内监听")
	}
	if got := get("198.51.100.7:4000"); got != 200 {
		t.Fatalf("白名单内的访客状态码 = %d", got)
	}
	if got := get("203.0.113.5:4000"); got == 200 {
		t.Fatalf("白名单外的访客不应通过，状态码 = %d", got)
	}
	r.stop()
	if inproc.Has("inproc-l1") {
		t.Fatal("监听停止后应撤销进程内监听登记")
	}
	r = start()
	defer r.stop()
	if got := get("198.51.100.7:4001"); got != 200 {
		t.Fatalf("重启后状态码 = %d", got)
	}
}

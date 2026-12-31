package webservice

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/http2"
)

// h2cBackend 启动只接受明文 HTTP/2 的后端（与 grpc-go 服务端一致，HTTP/1.1 请求会被拒绝）。
// conns 统计后端接受过的 TCP 连接数。
func h2cBackend(t *testing.T, h http.Handler) (url string, conns *atomic.Int64) {
	t.Helper()
	var protos http.Protocols
	protos.SetUnencryptedHTTP2(true)
	conns = &atomic.Int64{}
	srv := httptest.NewUnstartedServer(h)
	srv.Config.Protocols = &protos
	srv.Config.ConnState = func(_ net.Conn, st http.ConnState) {
		if st == http.StateNew {
			conns.Add(1)
		}
	}
	srv.Start()
	t.Cleanup(srv.Close)
	return srv.URL, conns
}

// grpcLikeHandler 模拟 gRPC 双向流：读到一行回一行并立即刷新，结束时写出尾部 Grpc-Status。
func grpcLikeHandler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			w.WriteHeader(200)
			return
		}
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Trailer", "Grpc-Status")
		w.Header().Set("X-Backend-Proto", fmt.Sprint(r.ProtoMajor))
		w.Header().Set("X-Backend-TE", r.Header.Get("Te"))
		w.WriteHeader(200)
		rc := http.NewResponseController(w)
		// 立即发出响应头，客户端无需等第一条消息就能开始双向收发
		_ = rc.Flush()
		br := bufio.NewReader(r.Body)
		for {
			line, err := br.ReadString('\n')
			if line != "" {
				_, _ = io.WriteString(w, "echo:"+line)
				_ = rc.Flush()
			}
			if err != nil {
				break
			}
		}
		w.Header().Set("Grpc-Status", "0")
	})
}

func TestH2CBackendGRPCStreaming(t *testing.T) {
	url, _ := h2cBackend(t, grpcLikeHandler(t))
	l := Listener{TLS: true, MinTLS: "1.2", Sites: []Site{
		{Enable: true, Domains: []string{"secure.test"}, Targets: []string{url}, UpstreamH2C: true, ForwardedHeaders: true},
	}}
	addr, _ := startRunner(t, l, fakeCerts{selfSigned(t, "secure.test")}, nil)
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: "secure.test"}, ForceAttemptHTTP2: true}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr}

	pr, pw := io.Pipe()
	req, _ := http.NewRequest("POST", "https://"+addr+"/svc/Method", pr)
	req.Host = "secure.test"
	req.Header.Set("Content-Type", "application/grpc")
	req.Header.Set("Te", "trailers")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("状态码 %d", resp.StatusCode)
	}
	if resp.ProtoMajor != 2 || resp.Header.Get("X-Backend-Proto") != "2" {
		t.Fatalf("前后端都应为 HTTP/2: 前端 %d 后端 %s", resp.ProtoMajor, resp.Header.Get("X-Backend-Proto"))
	}
	if resp.Header.Get("X-Backend-Te") != "trailers" {
		t.Fatalf("gRPC 依赖的 TE: trailers 应转给后端: %q", resp.Header.Get("X-Backend-Te"))
	}
	// 双向流：发一行必须立刻收到回显（不能被缓冲到请求结束）
	br := bufio.NewReader(resp.Body)
	for i := 0; i < 3; i++ {
		msg := fmt.Sprintf("m%d\n", i)
		if _, err := io.WriteString(pw, msg); err != nil {
			t.Fatal(err)
		}
		done := make(chan string, 1)
		go func() {
			s, _ := br.ReadString('\n')
			done <- s
		}()
		select {
		case got := <-done:
			if got != "echo:"+msg {
				t.Fatalf("第 %d 条回显错误: %q", i, got)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("第 %d 条回显超时，双向流被缓冲", i)
		}
	}
	_ = pw.Close()
	if rest, _ := io.ReadAll(br); len(rest) != 0 {
		t.Fatalf("多余数据: %q", rest)
	}
	if resp.Trailer.Get("Grpc-Status") != "0" {
		t.Fatalf("尾部 Grpc-Status 丢失: %v", resp.Trailer)
	}
}

// 未开启时 http:// 后端走 HTTP/1.1，只讲 h2c 的后端会拒绝；开启后正常
func TestH2CBackendOptIn(t *testing.T) {
	url, _ := h2cBackend(t, grpcLikeHandler(t))
	l := Listener{Sites: []Site{
		{Enable: true, Domains: []string{"off.test"}, Targets: []string{url}},
		{Enable: true, Domains: []string{"on.test"}, Targets: []string{url}, UpstreamH2C: true},
	}}
	addr, _ := startRunner(t, l, nil, nil)
	if resp, _ := get(t, http.DefaultClient, addr, "off.test", "/x", nil); resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("未开启 h2c 时应返回 502，实际 %d", resp.StatusCode)
	}
	if resp, _ := get(t, http.DefaultClient, addr, "on.test", "/x", nil); resp.StatusCode != 200 || resp.Header.Get("X-Backend-Proto") != "2" {
		t.Fatalf("开启 h2c 后应成功: %d %s", resp.StatusCode, resp.Header.Get("X-Backend-Proto"))
	}
}

// 并发请求复用后端的同一条 h2c 连接，不会为每个请求新建连接；开启“禁用连接复用”时每个请求独占连接
func TestH2CBackendMultiplexAndNoKeepAlive(t *testing.T) {
	var inflight, peak atomic.Int64
	url, conns := h2cBackend(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := inflight.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
		inflight.Add(-1)
		_, _ = w.Write([]byte("ok"))
	}))
	run := func(s Site, n int, parallel bool) {
		s.Enable, s.Domains, s.Targets, s.UpstreamH2C = true, []string{"m.test"}, []string{url}, true
		addr, _ := startRunner(t, Listener{Sites: []Site{s}}, nil, nil)
		// 先单独发一个请求建好连接，之后的并发请求才会复用它
		get(t, http.DefaultClient, addr, "m.test", "/", nil)
		conns.Store(0)
		var wg sync.WaitGroup
		one := func() {
			if resp, body := get(t, http.DefaultClient, addr, "m.test", "/", nil); resp.StatusCode != 200 || body != "ok" {
				t.Errorf("请求失败: %d %q", resp.StatusCode, body)
			}
		}
		for i := 0; i < n; i++ {
			if !parallel {
				one()
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				one()
			}()
		}
		wg.Wait()
	}
	run(Site{}, 20, true)
	if c := conns.Load(); c != 0 {
		t.Fatalf("20 个并发请求应全部复用已建好的 h2c 连接，实际 %d", c)
	}
	if peak.Load() < 10 {
		t.Fatalf("请求应在同一连接上并发处理，峰值并发仅 %d", peak.Load())
	}
	run(Site{DisableKeepAlives: true}, 5, false)
	if c := conns.Load(); c != 5 {
		t.Fatalf("禁用连接复用时 5 个请求应各用 1 条连接，实际 %d", c)
	}
}

// 访客中断请求时后端的请求上下文随之取消（流式 RPC 不会残留在后端）
func TestH2CBackendCancelPropagates(t *testing.T) {
	cancelled := make(chan struct{})
	url, _ := h2cBackend(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_ = http.NewResponseController(w).Flush()
		<-r.Context().Done()
		close(cancelled)
	}))
	addr, _ := startRunner(t, Listener{Sites: []Site{{Enable: true, Domains: []string{"c.test"}, Targets: []string{url}, UpstreamH2C: true}}}, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://"+addr+"/", nil)
	req.Host = "c.test"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	resp.Body.Close()
	select {
	case <-cancelled:
	case <-time.After(3 * time.Second):
		t.Fatal("访客断开后后端请求未被取消")
	}
}

// https:// 后端不受 h2c 开关影响：仍按 ALPN 协商，只讲 HTTP/1.1 的 HTTPS 后端照常可用
func TestH2CIgnoredForHTTPSBackend(t *testing.T) {
	b := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(r.Proto))
	}))
	defer b.Close()
	addr, _ := startRunner(t, Listener{Sites: []Site{{Enable: true, Domains: []string{"s.test"}, Targets: []string{b.URL}, InsecureSkipVerify: true, UpstreamH2C: true}}}, nil, nil)
	if resp, body := get(t, http.DefaultClient, addr, "s.test", "/", nil); resp.StatusCode != 200 || !strings.HasPrefix(body, "HTTP/") {
		t.Fatalf("HTTPS 后端异常: %d %q", resp.StatusCode, body)
	}
}

// HTTP 健康检查对 h2c 后端也按 h2c 发送；未开启时对只讲 h2c 的后端检查失败
func TestH2CHealthProbe(t *testing.T) {
	url, _ := h2cBackend(t, grpcLikeHandler(t))
	for _, h2c := range []bool{true, false} {
		p := mustPool(t, Site{Targets: []string{url}, UpstreamH2C: h2c, Health: HealthCheck{Enable: true, Mode: "http", Path: "/healthz", Timeout: 2}})
		err := p.probe(context.Background(), p.ups[0])
		if h2c && err != nil {
			t.Fatalf("h2c 健康检查应通过: %v", err)
		}
		if !h2c && err == nil {
			t.Fatal("未开启 h2c 时 HTTP/1.1 检查应失败")
		}
	}
}

var _ = http2.ErrNoCachedConn

// 开启明文 HTTP/2 的站点上，WebSocket 等协议升级请求改用 HTTP/1.1 连接（h2 Transport 不支持 Upgrade，会返回 502），
// 普通请求仍走 h2c。后端与 NetBird 等服务一样在同一端口同时接受两种协议。
func TestH2CBackendWebSocketUpgrade(t *testing.T) {
	var protos http.Protocols
	protos.SetHTTP1(true)
	protos.SetUnencryptedHTTP2(true)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") != "websocket" {
			w.Header().Set("X-Backend-Proto", fmt.Sprint(r.ProtoMajor))
			return
		}
		conn, brw, err := http.NewResponseController(w).Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = brw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n")
		_ = brw.Flush()
		line, _ := brw.ReadString('\n')
		_, _ = brw.WriteString("echo:" + line)
		_ = brw.Flush()
	}))
	srv.Config.Protocols = &protos
	srv.Start()
	defer srv.Close()
	addr, _ := startRunner(t, Listener{Sites: []Site{{Enable: true, Domains: []string{"ws.test"}, Targets: []string{srv.URL}, UpstreamH2C: true}}}, nil, nil)

	if resp, _ := get(t, noRedirect(), addr, "ws.test", "/", nil); resp.StatusCode != 200 || resp.Header.Get("X-Backend-Proto") != "2" {
		t.Fatalf("普通请求应经 h2c 转发: %d proto=%s", resp.StatusCode, resp.Header.Get("X-Backend-Proto"))
	}
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = c.Write([]byte("GET /ws HTTP/1.1\r\nHost: ws.test\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n"))
	br := bufio.NewReader(c)
	resp, err := http.ReadResponse(br, nil)
	if err != nil || resp.StatusCode != 101 {
		t.Fatalf("协议升级应改走 HTTP/1.1: %v %v", resp, err)
	}
	_, _ = c.Write([]byte("hi\n"))
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	if line, _ := br.ReadString('\n'); line != "echo:hi\n" {
		t.Fatalf("升级后数据转发失败: %q", line)
	}
}

// 站点开启 upstreamSniFromHost 时，HTTPS 后端的健康检查与转发一样用站点域名作 SNI；
// 后端按 SNI 拒绝 IP 的场景（反代到本机管理口）否则恒报 TLS 失败
func TestHealthProbeUsesSiteSNI(t *testing.T) {
	b := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	b.EnableHTTP2 = false
	b.StartTLS()
	defer b.Close()
	b.TLS.GetConfigForClient = func(h *tls.ClientHelloInfo) (*tls.Config, error) {
		if h.ServerName != "s.test" {
			return nil, errors.New("sni " + h.ServerName)
		}
		return nil, nil
	}
	for _, on := range []bool{true, false} {
		p := mustPool(t, Site{Domains: []string{"*.x.test", "s.test"}, Targets: []string{b.URL}, InsecureSkipVerify: true, UpstreamSNIFromHost: on, Health: HealthCheck{Enable: true, Mode: "http", Path: "/", Timeout: 2}})
		err := p.probe(context.Background(), p.ups[0])
		if on && err != nil {
			t.Fatalf("应以站点域名作 SNI: %v", err)
		}
		if !on && err == nil {
			t.Fatal("未开启时应沿用后端 IP 作 SNI")
		}
	}
}

// 站点体检（diagBackends）与主动健康检查走同一条探测路径；指定了体检域名时用该域名，
// 没有确定域名（IP、兜底的 *）时沿用后端地址
func TestDiagBackendsUsesSiteSNI(t *testing.T) {
	b := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	b.EnableHTTP2 = false
	b.StartTLS()
	defer b.Close()
	b.TLS.GetConfigForClient = func(h *tls.ClientHelloInfo) (*tls.Config, error) {
		if h.ServerName != "s.test" {
			return nil, errors.New("sni " + h.ServerName)
		}
		return nil, nil
	}
	site := Site{Type: TypeProxy, Targets: []string{b.URL}, InsecureSkipVerify: true, UpstreamSNIFromHost: true}
	for _, c := range []struct {
		domains []string
		domain  string
		ok      bool
	}{
		{[]string{"*.x.test", "s.test"}, "", true},
		{[]string{"127.0.0.1", "s.test"}, "", true},
		{[]string{"*.x.test"}, "", false},
		{[]string{"127.0.0.1"}, "", false},
		{[]string{"*"}, "", false},
		// 体检第二个域名：后端只认这个域名，不能用站点的第一个域名去探测
		{[]string{"a.test", "s.test"}, "s.test", true},
		{[]string{"s.test", "a.test"}, "a.test", false},
		// 通配站点选择实际使用的子域名
		{[]string{"*.test"}, "s.test", true},
	} {
		site.Domains = c.domains
		res := diagBackends(t.Context(), site, c.domain)
		if len(res) != 1 || (res[0].err == nil) != c.ok {
			t.Errorf("域名 %v（体检 %q）: 期望成功=%v，得到 %+v", c.domains, c.domain, c.ok, res)
		}
	}
}

// 健康检查代替访客域名的取名规则：具体域名优先，只有通配域名时换成具体子域名
func TestProbeSNIName(t *testing.T) {
	for _, c := range []struct {
		domains []string
		want    string
	}{
		{nil, ""},
		{[]string{"*"}, ""},
		{[]string{"192.168.1.2", "fd00::1"}, ""},
		{[]string{"audiobook.*"}, ""},
		{[]string{"*.example.com"}, "gately-check.example.com"},
		{[]string{"api-*.example.com"}, "api-x.example.com"},
		{[]string{"*.example.com", "s.test"}, "s.test"},
		{[]string{"*", "192.168.1.2", "S.Test"}, "s.test"},
	} {
		if got := probeSNIName(c.domains); got != c.want {
			t.Errorf("probeSNIName(%v) = %q，期望 %q", c.domains, got, c.want)
		}
	}
}

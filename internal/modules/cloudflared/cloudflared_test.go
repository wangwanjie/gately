package cloudflared

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

func TestTunnelArgs(t *testing.T) {
	tok := Tunnel{Name: "a", Mode: ModeToken, Token: "abc", Protocol: "http2", EdgeIPVersion: "4"}
	args, env := tok.Args()
	if !slices.Equal(args, []string{"tunnel", "--no-autoupdate", "--protocol", "http2", "--edge-ip-version", "4", "run"}) {
		t.Errorf("令牌隧道参数错误: %v", args)
	}
	if !slices.Equal(env, []string{"TUNNEL_TOKEN=abc"}) {
		t.Errorf("令牌应通过环境变量传递: %v", env)
	}
	for _, a := range args {
		if strings.Contains(a, "abc") {
			t.Error("令牌不应出现在命令行")
		}
	}

	quick := Tunnel{Name: "q", Mode: ModeQuick, Service: "http://localhost:8080", Protocol: "auto"}
	args, env = quick.Args()
	if !slices.Equal(args, []string{"tunnel", "--no-autoupdate", "--url", "http://localhost:8080"}) || env != nil {
		t.Errorf("临时隧道参数错误: %v %v", args, env)
	}
}

// 附加参数作为 tunnel 命令的选项插在 run / --url 之前，引号内的空格保留；由 Gately 管理的参数被拒绝。
func TestTunnelExtraArgs(t *testing.T) {
	tok := Tunnel{Name: "a", Mode: ModeToken, Token: "abc", ExtraArgs: ` --retries 10  --grace-period 60s --tag "env=home lab" `}
	if err := tok.Validate(); err != nil {
		t.Fatal(err)
	}
	args, _ := tok.Args()
	if !slices.Equal(args, []string{"tunnel", "--no-autoupdate", "--retries", "10", "--grace-period", "60s", "--tag", "env=home lab", "run"}) {
		t.Errorf("令牌隧道附加参数位置错误: %v", args)
	}
	quick := Tunnel{Name: "q", Mode: ModeQuick, Service: "http://localhost:8080", ExtraArgs: "--ha-connections 2"}
	if err := quick.Validate(); err != nil {
		t.Fatal(err)
	}
	if args, _ = quick.Args(); !slices.Equal(args, []string{"tunnel", "--no-autoupdate", "--ha-connections", "2", "--url", "http://localhost:8080"}) {
		t.Errorf("临时隧道附加参数位置错误: %v", args)
	}
	for _, bad := range []string{"--token x", "--TOKEN-FILE=/x", "--url http://a", "--config /etc/x.yml", "--protocol http2", "-p quic", "--loglevel warn", `--tag "a`} {
		tn := Tunnel{Name: "a", Mode: ModeToken, Token: "x", ExtraArgs: bad}
		if err := tn.Validate(); err == nil {
			t.Errorf("%q 应被拒绝", bad)
		}
	}
	// cloudflared 用 urfave/cli（Go flag 包）解析选项，长选项写一个 - 与写两个 - 等价，-p 也可写成 --p
	for _, bad := range []string{"-token x", "-url=http://a", "-config /etc/x.yml", "-credentials-file /x", "--p quic", "-loglevel warn"} {
		tn := Tunnel{Name: "a", Mode: ModeToken, Token: "x", ExtraArgs: bad}
		if err := tn.Validate(); err == nil {
			t.Errorf("%q 应被拒绝", bad)
		}
	}
}

func TestTunnelValidate(t *testing.T) {
	bad := []Tunnel{
		{Mode: ModeToken, Token: "x"},
		{Name: "a", Mode: ModeToken},
		{Name: "a", Mode: ModeQuick, Service: "localhost:8080"},
		{Name: "a", Mode: ModeQuick, Service: "ftp://x"},
		{Name: "a", Mode: "other"},
		{Name: "a", Mode: ModeToken, Token: "x", Protocol: "udp"},
		{Name: "a", Mode: ModeToken, Token: "x", EdgeIPVersion: "5"},
	}
	for i, tn := range bad {
		if err := tn.Validate(); err == nil {
			t.Errorf("用例 %d 应被拒绝: %+v", i, tn)
		}
	}
	good := Tunnel{Name: " a ", Mode: ModeQuick, Service: "http://localhost:80", Token: "leftover"}
	if err := good.Validate(); err != nil || good.Name != "a" || good.Token != "" {
		t.Errorf("规范化失败: %v %+v", err, good)
	}
}

// 断线重连不应让连接数累加：使用真实 cloudflared 日志格式
func TestRuntimeConnReconnect(t *testing.T) {
	rt := &runtime{}
	for i := 0; i < 4; i++ {
		rt.onLine("2026-12-10T11:18:32Z INF Registered tunnel connection connIndex=" + string(rune('0'+i)) + " connection=x event=0 ip=1.1.1.1 location=hkg11 protocol=quic")
	}
	if rt.conns != 4 {
		t.Fatalf("初始应为 4，实际 %d", rt.conns)
	}
	// 连接 2 断开：终止与重试两行都出现，只减一次
	rt.onLine(`WRN Connection terminated error="datagram manager error: timeout" connIndex=2`)
	rt.onLine("INF Retrying connection in up to 2s connIndex=2 event=0 ip=1.1.1.1")
	if rt.conns != 3 {
		t.Fatalf("断开后应为 3，实际 %d", rt.conns)
	}
	// 重连成功回到 4，重复注册同一序号不累加
	rt.onLine("INF Registered tunnel connection connIndex=2 connection=y event=0 ip=1.1.1.1 location=hkg11 protocol=quic")
	rt.onLine("INF Registered tunnel connection connIndex=2 connection=y event=0 ip=1.1.1.1 location=hkg11 protocol=quic")
	if rt.conns != 4 {
		t.Fatalf("重连后应为 4，实际 %d", rt.conns)
	}
	rt.reset()
	rt.onLine("INF Registered tunnel connection connIndex=0 connection=z")
	if rt.conns != 1 {
		t.Fatalf("重置后重新计数应为 1，实际 %d", rt.conns)
	}
}

func TestRuntimeOnLine(t *testing.T) {
	rt := &runtime{}
	rt.onLine("INF |  https://random-words-here.trycloudflare.com  |")
	rt.onLine("INF Registered tunnel connection connIndex=0")
	rt.onLine("INF Registered tunnel connection connIndex=1")
	if rt.url != "https://random-words-here.trycloudflare.com" || rt.conns != 2 {
		t.Errorf("解析结果错误: %q %d", rt.url, rt.conns)
	}
	rt.reset()
	if rt.url != "" || rt.conns != 0 {
		t.Error("reset 未清空")
	}
}

// TestTunnelSecrets 验证查看隧道令牌明文接口返回真实令牌，隧道不存在时返回 404。
func TestTunnelSecrets(t *testing.T) {
	store, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := New()
	if err := m.Init(module.Env{Store: store, Logs: logbuf.New(100, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	m.cfg.Tunnels = []Tunnel{{Key: "k", Name: "t", Mode: ModeToken, Token: "tok"}}
	mux := http.NewServeMux()
	m.Routes(testRouter{mux})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/cloudflared/tunnels/k/secrets", nil))
	var got map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if rec.Code != 200 || got["token"] != "tok" {
		t.Fatalf("应返回令牌明文: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/cloudflared/tunnels/missing/secrets", nil))
	if rec.Code != 404 {
		t.Fatalf("隧道不存在应返回 404，实际 %d", rec.Code)
	}
}

// /ready 无连接时返回 503，响应体格式相同，仍应解析出连接数
func TestFetchReady(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   int
		fail   bool
	}{
		{"正常", 200, `{"status":200,"readyConnections":4,"connectorId":"x"}`, 4, false},
		{"无连接", 503, `{"status":503,"readyConnections":0,"connectorId":"x"}`, 0, false},
		{"缺字段", 200, `{"status":200}`, 0, true},
		{"非 JSON", 200, `ok`, 0, true},
	}
	for _, c := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		}))
		n, err := fetchReady(context.Background(), srv.Client(), strings.TrimPrefix(srv.URL, "http://"))
		srv.Close()
		if (err != nil) != c.fail || n != c.want {
			t.Errorf("%s: 得到 %d, %v", c.name, n, err)
		}
	}
}

// 监控接口可用时优先使用，不可用时回退到日志计数
func TestRuntimeConnectionsSource(t *testing.T) {
	rt := &runtime{}
	rt.onLine("INF Registered tunnel connection connIndex=0 connection=x")
	if rt.connections() != 1 {
		t.Fatalf("回退到日志计数应为 1，实际 %d", rt.connections())
	}
	rt.ready, rt.readyOK = 4, true
	if rt.connections() != 4 {
		t.Fatalf("接口可用时应为 4，实际 %d", rt.connections())
	}
	rt.readyOK = false
	if rt.connections() != 1 {
		t.Fatalf("接口失败后应回退为 1，实际 %d", rt.connections())
	}
	rt.reset()
	if rt.ready != 0 || rt.readyOK {
		t.Error("reset 未清空接口状态")
	}
}

func TestHasMetricsArg(t *testing.T) {
	for arg, want := range map[string]bool{"": false, "--metrics 127.0.0.1:1": true, "-metrics=0.0.0.0:2": true, "--loglevel x": false} {
		if hasMetricsArg(arg) != want {
			t.Errorf("%q 应为 %v", arg, want)
		}
	}
}

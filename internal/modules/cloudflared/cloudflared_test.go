package cloudflared

import (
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

package tailscale

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	xproxy "golang.org/x/net/proxy"

	"github.com/wangwanjie/gately/internal/proc"
)

// 以下测试使用真实的 tailscale 与 tailscaled 接入真实的 tailnet，设置环境变量后才会运行：
//
//	TS_TEST_DIR=/path/to/dir            # 含 tailscale 与 tailscaled 的目录
//	TS_TEST_AUTHKEY=tskey-... / hskey-...  # 可重复使用的认证密钥，建议设为临时节点（ephemeral）
//	TS_TEST_LOGIN_SERVER=https://hs...  # 可选，Headscale 等自建控制服务器的地址，留空为 Tailscale 官方
//	TS_TEST_PROTO=http|https            # 可选，默认 http；官方 tailnet 开启 HTTPS 证书后可测 https
//	TS_TEST_FUNNEL=1                    # 可选，仅官方 tailnet：同时验证 Funnel 能从公网访问
//
//	go test ./internal/modules/tailscale -run TestRealServe -v -timeout 10m
//
// 测试启动两个用户态实例：srv 发布规则，cli 开启 SOCKS5 代理，经 tailnet 访问 srv 的规则地址，验证完整数据路径。
func TestRealServe(t *testing.T) {
	dir, key := os.Getenv("TS_TEST_DIR"), os.Getenv("TS_TEST_AUTHKEY")
	if dir == "" || key == "" {
		t.Skip("未设置 TS_TEST_DIR 与 TS_TEST_AUTHKEY")
	}
	proto := os.Getenv("TS_TEST_PROTO")
	if proto == "" {
		proto = "http"
	}
	funnel := os.Getenv("TS_TEST_FUNNEL") == "1"
	login := os.Getenv("TS_TEST_LOGIN_SERVER")

	// 两个后端：根路径与子路径返回不同内容，便于确认路由到了正确的规则
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "gately-real-serve path=%s", r.URL.Path)
	}))
	defer backend.Close()
	backendPort := backend.Listener.Addr().(*net.TCPAddr).Port

	socksAddr := freeAddr(t)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano()%100000)
	m := newModule(t, t.TempDir())
	m.cfg.Settings.TailscaledPath = filepath.Join(dir, "tailscaled")
	m.cfg.Settings.TailscalePath = filepath.Join(dir, "tailscale")
	opts := func(host string) Options {
		o := DefaultOptions()
		o.AuthKey, o.LoginServer, o.Hostname = key, login, host
		return o
	}
	cliOpts := opts("gately-rt-cli-" + suffix)
	cliOpts.Socks5 = socksAddr
	m.cfg.Instances = []Instance{
		{Key: "srv", Name: "srv", Enable: true, Options: opts("gately-rt-srv-" + suffix)},
		{Key: "cli", Name: "cli", Enable: true, Options: cliOpts},
	}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer func() {
		// 退出登录，临时节点立即从 tailnet 移除
		m.mu.Lock()
		for _, rt := range m.runs {
			m.logoutLocked(rt)
		}
		m.mu.Unlock()
		_ = m.Stop()
	}()
	srv := serve(t, m)
	url := srv.URL + "/api/tailscale/instances/srv"

	waitLong(t, "两个实例连接到 tailnet", 90*time.Second, func() bool {
		a, _ := m.status("srv")
		b, _ := m.status("cli")
		return a.BackendState == "Running" && b.BackendState == "Running" && a.Self != nil && a.Self.DNSName != ""
	})

	port := 80
	if proto == "https" {
		port = 443
	}
	rules := []ServeRule{
		{Enable: true, Proto: proto, Funnel: funnel, Port: port, Path: "/", Target: fmt.Sprintf("%d", backendPort)},
		{Enable: true, Proto: proto, Funnel: funnel, Port: port, Path: "/sub", Target: fmt.Sprintf("http://127.0.0.1:%d/inner", backendPort)},
	}
	// 节点上先有一条命令行添加的配置，应用规则时应被清除
	srvInst := m.findInstance("srv")
	cliPath := m.cfg.Settings.TailscalePath
	if out, err := proc.Output(30*time.Second, cliPath, append(srvInst.CLIArgs(m.store.Dir()), "serve", "--bg", "--http=9999", "http://127.0.0.1:1"), nil); err != nil {
		t.Fatalf("命令行添加配置失败: %v %s", err, out)
	}
	var v ServeView
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": rules}, &v); code != 200 {
		t.Fatalf("保存规则失败: %d", code)
	}
	waitLong(t, "规则生效", 60*time.Second, func() bool {
		doJSON(t, "GET", url+"/serve", nil, &v)
		return !v.Busy && len(v.Rules) == 2 && v.Rules[0].Active && v.Rules[1].Active
	})
	if v.Error != "" || v.Rules[0].Error != "" {
		t.Fatalf("应用出错: %+v", v)
	}
	for _, a := range v.Applied {
		if a.Port == 9999 {
			t.Errorf("命令行添加的配置应被清除: %+v", v.Applied)
		}
	}
	root, sub := v.Rules[0].URL, v.Rules[1].URL
	if !strings.HasPrefix(root, proto+"://") || !strings.HasSuffix(sub, "/sub") {
		t.Fatalf("访问地址错误: %s %s", root, sub)
	}

	// 经 cli 实例的 SOCKS5 代理在 tailnet 内访问
	dialer, err := xproxy.SOCKS5("tcp", socksAddr, nil, &net.Dialer{Timeout: 15 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) { return dialer.Dial(network, addr) },
	}}
	get := func(u string) (int, string) {
		resp, err := client.Get(u)
		if err != nil {
			return 0, err.Error()
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	var code int
	var body string
	waitLong(t, "经 tailnet 访问根路径", 60*time.Second, func() bool {
		code, body = get(root + "/")
		return code == 200
	})
	if body != "gately-real-serve path=/" {
		t.Errorf("根路径内容错误: %d %q", code, body)
	}
	if code, body = get(sub + "/x"); code != 200 || body != "gately-real-serve path=/inner/x" {
		t.Errorf("子路径应转发到后端的 /inner: %d %q", code, body)
	}

	if funnel {
		// 公网访问：不经 tailnet，直接用默认客户端
		pub := &http.Client{Timeout: 30 * time.Second}
		waitLong(t, "Funnel 公网访问", 120*time.Second, func() bool {
			resp, err := pub.Get(root + "/")
			if err != nil {
				return false
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			return resp.StatusCode == 200 && string(b) == "gately-real-serve path=/"
		})
	}

	// 停用子路径规则：节点上只剩根路径
	rules = []ServeRule{v.Rules[0].ServeRule, v.Rules[1].ServeRule}
	rules[1].Enable = false
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": rules}, &v); code != 200 {
		t.Fatal(code)
	}
	waitLong(t, "停用后只剩一条", 60*time.Second, func() bool {
		doJSON(t, "GET", url+"/serve", nil, &v)
		return !v.Busy && len(v.Applied) == 1 && v.Rules[0].Active && !v.Rules[1].Active
	})
	if code, body = get(sub + "/x"); code == 200 && strings.Contains(body, "/inner/x") {
		t.Errorf("停用后子路径不应再转发到 /inner: %d %q", code, body)
	}

	// 删除全部规则：节点上的配置被清空
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": []ServeRule{}}, &v); code != 200 {
		t.Fatal(code)
	}
	waitLong(t, "清空配置", 60*time.Second, func() bool {
		doJSON(t, "GET", url+"/serve", nil, &v)
		return !v.Busy && len(v.Applied) == 0
	})
	if code, _ = get(root + "/"); code == 200 {
		t.Errorf("清空后不应再能访问: %d", code)
	}
}

// waitLong 与 waitFor 相同，但超时可调，真实网络操作需要更长时间。
func waitLong(t *testing.T, what string, d time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("等待超时: %s", what)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// freeAddr 返回一个当前空闲的本机回环地址。
func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	return addr
}

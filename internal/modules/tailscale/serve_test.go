package tailscale

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestNormalizeServeTarget(t *testing.T) {
	ok := map[string]string{
		"8080":                          "http://127.0.0.1:8080",
		"localhost:3000":                "http://localhost:3000",
		"192.168.1.5:5000":              "http://192.168.1.5:5000",
		"http://127.0.0.1:8080":         "http://127.0.0.1:8080",
		"https://nas.lan:5001":          "https://nas.lan:5001",
		"https+insecure://127.0.0.1:81": "https+insecure://127.0.0.1:81",
		" http://[::1]:8080 ":           "http://[::1]:8080",
	}
	for in, want := range ok {
		if got, err := normalizeServeTarget(in); err != nil || got != want {
			t.Errorf("%q 应规范化为 %q: %q %v", in, want, got, err)
		}
	}
	for _, in := range []string{"", "0", "70000", "ftp://x:21", "http://", "http://u:p@host:80", "http://host:99999", "http://host/a?b=1", "http://host#x", "a b", "tcp://127.0.0.1:22"} {
		if got, err := normalizeServeTarget(in); err == nil {
			t.Errorf("%q 应被拒绝，得到 %q", in, got)
		}
	}
}

func TestNormalizeServePath(t *testing.T) {
	for in, want := range map[string]string{"": "/", " ": "/", "/": "/", "/app": "/app", "/a/b/": "/a/b/"} {
		if got, err := normalizeServePath(in); err != nil || got != want {
			t.Errorf("%q 应规范化为 %q: %q %v", in, want, got, err)
		}
	}
	for _, in := range []string{"app", "/a b", "/a?x=1", "/a#b", "/" + strings.Repeat("a", 250), "/a//b", "/a/../b", "/./a", "/a/.", "//"} {
		if _, err := normalizeServePath(in); err == nil {
			t.Errorf("%q 应被拒绝", in)
		}
	}
}

func TestValidateServes(t *testing.T) {
	got, err := validateServes([]ServeRule{
		{Enable: true, Target: "8080"},
		{Enable: true, Funnel: true, Port: 8443, Path: "/x", Target: "3000"},
		{Enable: false, Port: 443, Target: "9000"}, // 停用的规则不参与冲突检查
	})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Port != 443 || got[0].Path != "/" || got[0].Target != "http://127.0.0.1:8080" {
		t.Errorf("默认值错误: %+v", got[0])
	}
	ids := map[string]bool{}
	for _, r := range got {
		if r.ID == "" || ids[r.ID] {
			t.Errorf("规则 ID 应非空且唯一: %+v", got)
		}
		ids[r.ID] = true
	}

	bad := map[string][]ServeRule{
		"Funnel 端口":      {{Enable: true, Funnel: true, Port: 8080, Target: "80"}},
		"路径重复":           {{Enable: true, Target: "80"}, {Enable: true, Target: "81"}},
		"同端口 Funnel 不一致": {{Enable: true, Funnel: true, Path: "/a", Target: "80"}, {Enable: true, Path: "/b", Target: "81"}},
		"端口越界":           {{Enable: true, Port: 70000, Target: "80"}},
		"缺少后端":           {{Enable: true}},
		"路径无效":           {{Enable: true, Path: "x", Target: "80"}},
	}
	for name, list := range bad {
		if _, err := validateServes(list); err == nil {
			t.Errorf("%s 应被拒绝", name)
		}
	}
	many := make([]ServeRule, maxServeRules+1)
	for i := range many {
		many[i] = ServeRule{Port: 1000 + i, Path: "/", Target: "80"}
	}
	if _, err := validateServes(many); err == nil {
		t.Error("规则数量超限应被拒绝")
	}
}

func TestServeArgs(t *testing.T) {
	global := []string{"--socket=/s"}
	r := ServeRule{Port: 443, Path: "/", Target: "http://127.0.0.1:8080"}
	if got := r.serveArgs(global); !slices.Equal(got, []string{"--socket=/s", "serve", "--bg", "--https=443", "http://127.0.0.1:8080"}) {
		t.Errorf("serve 参数错误: %v", got)
	}
	r = ServeRule{Funnel: true, Port: 8443, Path: "/app", Target: "https+insecure://nas:5001"}
	if got := r.serveArgs(nil); !slices.Equal(got, []string{"funnel", "--bg", "--https=8443", "--set-path=/app", "https+insecure://nas:5001"}) {
		t.Errorf("funnel 参数错误: %v", got)
	}
}

func TestParseServeStatus(t *testing.T) {
	raw := `{"TCP":{"443":{"HTTPS":true},"8443":{"HTTPS":true}},
	"Web":{"gately.tail1.ts.net:443":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:8080"},"/api":{"Proxy":"http://127.0.0.1:9000"}}},
	       "gately.tail1.ts.net:8443":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:3000"}}}},
	"AllowFunnel":{"gately.tail1.ts.net:443":true}}`
	got := parseServeStatus([]byte(raw))
	if len(got) != 3 || got[0].Port != 443 || got[0].Path != "/" || !got[0].Funnel || got[1].Path != "/api" || got[2].Port != 8443 || got[2].Funnel {
		t.Errorf("解析错误: %+v", got)
	}
	if got := parseServeStatus([]byte("No serve config\n")); got == nil || len(got) != 0 {
		t.Errorf("非 JSON 输出应得到空列表: %+v", got)
	}
}

// TestServeApply 用假的 tailscale 命令验证规则的保存、应用与撤销：保存接口触发 reset 加逐条添加，
// 停用的规则不应用，修改实例表单不带规则时沿用原有规则且不重启 tailscaled，清空规则时再次 reset。
func TestServeApply(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	m := newModule(t, t.TempDir())
	bin := t.TempDir()
	logFile := filepath.Join(bin, "calls.log")
	m.cfg.Settings.TailscaledPath = writeScript(t, filepath.Join(bin, "tailscaled"), "exec sleep 60")
	m.cfg.Settings.TailscalePath = writeScript(t, filepath.Join(bin, "tailscale"), `
echo "$@" >> `+logFile+`
case "$*" in
*"serve status --json"*) echo '{"Web":{"gately.tail1.ts.net:443":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:8080"}}}},"AllowFunnel":{"gately.tail1.ts.net:443":true}}';;
*"status --json"*) echo '{"BackendState":"Running","Self":{"HostName":"gately","DNSName":"gately.tail1.ts.net.","Online":true}}';;
*"serve --bg --https=9999"*) echo "boom: bad target"; exit 1;;
esac
exit 0`)
	m.cfg.Instances = []Instance{{Key: "a", Name: "hk", Enable: true, Options: Options{ManageDaemon: true, Userspace: true}}}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer m.Stop()
	srv := serve(t, m)
	url := srv.URL + "/api/tailscale/instances/a"
	ra := runOf(m, "a")
	calls := func() []string {
		b, _ := os.ReadFile(logFile)
		var out []string
		for _, l := range strings.Split(string(b), "\n") {
			if strings.Contains(l, "serve") || strings.Contains(l, "funnel") {
				if !strings.Contains(l, "status") {
					out = append(out, l)
				}
			}
		}
		return out
	}
	// 没有规则时启动不会触碰 serve 配置
	waitFor(t, "tailscale up 完成", func() bool {
		b, _ := os.ReadFile(logFile)
		return strings.Contains(string(b), " up ")
	})
	if len(calls()) != 0 {
		t.Fatalf("没有规则时不应执行 serve 命令: %v", calls())
	}

	body := map[string]any{"rules": []ServeRule{
		{Enable: true, Funnel: true, Port: 443, Target: "8080", Remark: "web"},
		{Enable: true, Port: 8443, Path: "/api", Target: "https+insecure://127.0.0.1:9000"},
		{Enable: false, Port: 10000, Target: "1234"},
		{Enable: true, Port: 9999, Target: "1"},
	}}
	var v ServeView
	if code := doJSON(t, "PUT", url+"/serve", body, &v); code != 200 || len(v.Rules) != 4 || v.Rules[0].ID == "" {
		t.Fatalf("保存规则失败: %d %+v", code, v)
	}
	waitFor(t, "规则应用完成", func() bool {
		rt := runOf(m, "a")
		rt.serveMu.Lock()
		defer rt.serveMu.Unlock()
		return !rt.serve.at.IsZero() && !rt.serve.busy
	})
	want := []string{
		"serve reset",
		"funnel --bg --https=443 http://127.0.0.1:8080",
		"serve --bg --https=8443 --set-path=/api https+insecure://127.0.0.1:9000",
		"serve --bg --https=9999 http://127.0.0.1:1",
	}
	got := calls()
	if len(got) != len(want) {
		t.Fatalf("命令数量错误: %v", got)
	}
	for i := range want {
		if !strings.HasSuffix(got[i], want[i]) {
			t.Errorf("第 %d 条命令应为 %q: %q", i, want[i], got[i])
		}
	}
	if runOf(m, "a") != ra {
		t.Error("修改规则不应重启 tailscaled")
	}

	// 视图：URL、生效情况与单条失败原因
	if code := doJSON(t, "GET", url+"/serve", nil, &v); code != 200 || !v.Running || v.DNSName != "gately.tail1.ts.net" {
		t.Fatalf("读取规则失败: %d %+v", code, v)
	}
	if !v.Rules[0].Active || v.Rules[0].URL != "https://gately.tail1.ts.net" || v.Rules[1].Active || v.Rules[1].URL != "https://gately.tail1.ts.net:8443/api" {
		t.Errorf("规则视图错误: %+v", v.Rules)
	}
	if v.Rules[2].Error != "" || !strings.Contains(v.Rules[3].Error, "boom") || v.Error != "" {
		t.Errorf("失败原因应只记在第 4 条: %+v", v)
	}
	if len(v.Applied) != 1 || !v.Applied[0].Funnel {
		t.Errorf("实际生效配置错误: %+v", v.Applied)
	}

	// 实例表单不带规则：沿用原有规则
	inst := m.cfg.Instances[0]
	inst.Serves = nil
	inst.Remark = "改备注"
	if code := doJSON(t, "PUT", url, inst, nil); code != 200 {
		t.Fatal(code)
	}
	if n := len(m.cfg.Instances[0].Serves); n != 4 {
		t.Errorf("修改实例应保留规则: %d", n)
	}

	// 非法规则被拒绝，原规则不变
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": []ServeRule{{Enable: true, Funnel: true, Port: 8080, Target: "80"}}}, nil); code != 400 {
		t.Errorf("非法规则应被拒绝: %d", code)
	}
	if n := len(m.cfg.Instances[0].Serves); n != 4 {
		t.Errorf("被拒绝的保存不应改动规则: %d", n)
	}
	if code := doJSON(t, "PUT", srv.URL+"/api/tailscale/instances/zzz/serve", body, nil); code != 404 {
		t.Errorf("不存在的实例应返回 404: %d", code)
	}

	// 清空规则：再次 reset 撤销已添加的配置
	before := len(calls())
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": []ServeRule{}}, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "撤销完成", func() bool { return len(calls()) > before })
	if got := calls(); !strings.HasSuffix(got[len(got)-1], "serve reset") || len(got) != before+1 {
		t.Errorf("清空规则应只执行一次 reset: %v", got[before:])
	}
}

func TestValidateServesProto(t *testing.T) {
	got, err := validateServes([]ServeRule{
		{Enable: true, Proto: "HTTP", Target: "8080"},
		{Enable: true, Proto: " https ", Path: "/a", Target: "8081"},
		{Enable: true, Target: "8082", Port: 8443},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Proto != "http" || got[0].Port != 80 {
		t.Errorf("http 规则默认端口应为 80: %+v", got[0])
	}
	if got[1].Proto != "https" || got[1].Port != 443 {
		t.Errorf("https 规则默认端口应为 443: %+v", got[1])
	}
	if got[2].Proto != "https" {
		t.Errorf("协议留空应为 https: %+v", got[2])
	}
	bad := map[string][]ServeRule{
		"未知协议":           {{Enable: true, Proto: "tcp", Target: "80"}},
		"Funnel 使用 http": {{Enable: true, Proto: "http", Funnel: true, Port: 443, Target: "80"}},
		"同端口协议不一致":       {{Enable: true, Proto: "http", Port: 8080, Path: "/a", Target: "80"}, {Enable: true, Proto: "https", Port: 8080, Path: "/b", Target: "81"}},
		"同端口同路径 http 重复": {{Enable: true, Proto: "http", Target: "80"}, {Enable: true, Proto: "http", Target: "81"}},
	}
	for name, list := range bad {
		if _, err := validateServes(list); err == nil {
			t.Errorf("%s 应被拒绝", name)
		}
	}
	// 停用的规则不参与端口与协议冲突
	if _, err := validateServes([]ServeRule{{Enable: true, Proto: "http", Port: 8080, Target: "80"}, {Proto: "https", Port: 8080, Target: "81"}}); err != nil {
		t.Errorf("停用的规则不应参与冲突检查: %v", err)
	}
}

func TestServeArgsHTTP(t *testing.T) {
	r := ServeRule{Proto: "http", Port: 8081, Path: "/x", Target: "http://127.0.0.1:8080"}
	if got := r.serveArgs([]string{"--socket=/s"}); !slices.Equal(got, []string{"--socket=/s", "serve", "--bg", "--http=8081", "--set-path=/x", "http://127.0.0.1:8080"}) {
		t.Errorf("http 参数错误: %v", got)
	}
}

// realServeStatus 是 tailscale 1.106.4 接入 Headscale 0.29.7 后，依次执行
// serve --bg --http=80、serve --bg --http=8081 --set-path=/x、serve --bg --tcp=2222 tcp://127.0.0.1:22 得到的 serve status --json。
const realServeStatus = `{
  "TCP": {
    "2222": {"TCPForward": "127.0.0.1:22"},
    "80": {"HTTP": true},
    "8081": {"HTTP": true}
  },
  "Web": {
    "gately-serve-test.ts.vanjay.cn:80": {"Handlers": {"/": {"Proxy": "http://127.0.0.1:8080"}}},
    "gately-serve-test.ts.vanjay.cn:8081": {"Handlers": {"/x": {"Proxy": "http://127.0.0.1:8080"}}}
  }
}`

func TestParseRealServeStatus(t *testing.T) {
	got := parseServeStatus([]byte(realServeStatus))
	want := []ServeApplied{
		{Host: "gately-serve-test.ts.vanjay.cn", Proto: "http", Port: 80, Path: "/", Target: "http://127.0.0.1:8080"},
		{Proto: "tcp", Port: 2222, Target: "127.0.0.1:22"},
		{Host: "gately-serve-test.ts.vanjay.cn", Proto: "http", Port: 8081, Path: "/x", Target: "http://127.0.0.1:8080"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("解析真实输出错误:\n got %+v\nwant %+v", got, want)
	}
	// 空配置时 serve status --json 输出 {}
	if got := parseServeStatus([]byte("{}\n")); len(got) != 0 || got == nil {
		t.Errorf("空配置应得到空列表: %+v", got)
	}
}

func TestServeURL(t *testing.T) {
	cases := []struct {
		r    ServeRule
		want string
	}{
		{ServeRule{Proto: "https", Port: 443, Path: "/"}, "https://n.ts.net"},
		{ServeRule{Proto: "https", Port: 8443, Path: "/a"}, "https://n.ts.net:8443/a"},
		{ServeRule{Proto: "http", Port: 80, Path: "/"}, "http://n.ts.net"},
		{ServeRule{Proto: "http", Port: 443, Path: "/b"}, "http://n.ts.net:443/b"},
	}
	for _, c := range cases {
		if got := serveURL("n.ts.net", &c.r); got != c.want {
			t.Errorf("%+v 的地址应为 %s: %s", c.r, c.want, got)
		}
	}
	if got := serveURL("", &ServeRule{Proto: "https", Port: 443, Path: "/"}); got != "" {
		t.Errorf("没有 MagicDNS 名称时不应生成地址: %s", got)
	}
}

// startServeModule 启动只有一个用户态实例的模块，tailscale 命令为给定的脚本；返回模块与接口地址。
func startServeModule(t *testing.T, script string, enable bool) (*Module, string, string) {
	t.Helper()
	m := newModule(t, t.TempDir())
	bin := t.TempDir()
	calls := filepath.Join(bin, "calls.log")
	m.cfg.Settings.TailscaledPath = writeScript(t, filepath.Join(bin, "tailscaled"), "exec sleep 60")
	m.cfg.Settings.TailscalePath = writeScript(t, filepath.Join(bin, "tailscale"), `echo "$@" >> `+calls+"\n"+script)
	m.cfg.Instances = []Instance{{Key: "a", Name: "hk", Enable: enable, Options: Options{ManageDaemon: true, Userspace: true}}}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Stop() })
	return m, serve(t, m).URL + "/api/tailscale/instances/a", calls
}

// serveCalls 返回已执行的 serve / funnel 命令（不含 status 查询）。
func serveCalls(path string) []string {
	b, _ := os.ReadFile(path)
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if (strings.Contains(l, "serve") || strings.Contains(l, "funnel")) && !strings.Contains(l, "status") {
			out = append(out, l)
		}
	}
	return out
}

const runningStatus = `*"status --json"*) echo '{"BackendState":"Running","Self":{"HostName":"gately","DNSName":"gately.tail1.ts.net.","Online":true}}';;`

// TestServeDisabledInstance 验证实例停用时规则只保存、不执行命令，启用并完成 up 后自动应用。
func TestServeDisabledInstance(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	m, url, calls := startServeModule(t, "case \"$*\" in\n"+runningStatus+"\nesac\nexit 0", false)
	var v ServeView
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": []ServeRule{{Enable: true, Proto: "http", Target: "8080"}}}, &v); code != 200 {
		t.Fatal(code)
	}
	if v.Running || len(v.Rules) != 1 || v.Rules[0].Active || v.Rules[0].URL != "" {
		t.Errorf("停用实例的规则应只保存: %+v", v)
	}
	if got := serveCalls(calls); len(got) != 0 {
		t.Fatalf("停用时不应执行 serve 命令: %v", got)
	}
	// 规则落盘
	data, _ := os.ReadFile(filepath.Join(m.store.Dir(), "tailscale.json"))
	if !strings.Contains(string(data), `"serves"`) || !strings.Contains(string(data), `"proto": "http"`) {
		t.Errorf("规则应保存到配置文件: %s", data)
	}
	if code := doJSON(t, "PUT", url+"/enable", map[string]bool{"enable": true}, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "启用后应用规则", func() bool { return len(serveCalls(calls)) >= 2 })
	got := serveCalls(calls)
	if !strings.HasSuffix(got[0], "serve reset") || !strings.HasSuffix(got[1], "serve --bg --http=80 http://127.0.0.1:8080") {
		t.Errorf("启用后应 reset 并应用规则: %v", got)
	}
}

// TestServeTimeout 验证命令等待授权超时：记录整体错误、跳过后面的规则，错误信息里的链接对只读身份隐藏路径。
func TestServeTimeout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	old := serveCmdTimeout
	serveCmdTimeout = 500 * time.Millisecond
	t.Cleanup(func() { serveCmdTimeout = old })
	m, url, calls := startServeModule(t, "case \"$*\" in\n"+runningStatus+`
*"funnel --bg"*) echo "Funnel is not enabled on your tailnet."; echo "To enable, visit: https://login.tailscale.com/f/funnel?node=abc123"; exec sleep 30;;
esac
exit 0`, true)
	waitFor(t, "tailscale up 完成", func() bool {
		b, _ := os.ReadFile(calls)
		return strings.Contains(string(b), " up ")
	})
	rules := []ServeRule{{Enable: true, Funnel: true, Target: "8080"}, {Enable: true, Port: 8443, Target: "9000"}}
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": rules}, nil); code != 200 {
		t.Fatal(code)
	}
	rt := runOf(m, "a")
	waitFor(t, "应用结束", func() bool {
		rt.serveMu.Lock()
		defer rt.serveMu.Unlock()
		return !rt.serve.at.IsZero()
	})
	if got := serveCalls(calls); len(got) != 2 || !strings.Contains(got[1], "funnel --bg --https=443") {
		t.Errorf("超时后应跳过后面的规则: %v", got)
	}
	// 测试服务没有身份，按无写权限处理：链接只保留主机部分
	var v ServeView
	doJSON(t, "GET", url+"/serve", nil, &v)
	if !strings.Contains(v.Error, "等待超时") || v.Rules[0].Error == "" {
		t.Fatalf("应记录超时与该规则的输出: %+v", v)
	}
	if strings.Contains(v.Rules[0].Error, "abc123") || !strings.Contains(v.Rules[0].Error, "https://login.tailscale.com/********") {
		t.Errorf("无写权限时应隐藏链接路径: %q", v.Rules[0].Error)
	}
	// 日志对只读账号与令牌可见，失败原因里的链接同样只保留主机部分
	for _, e := range m.logs.Since(0) {
		if strings.Contains(e.Message, "abc123") {
			t.Errorf("日志不应包含授权链接路径: %q", e.Message)
		}
	}
	// 有写权限时返回完整链接
	full, _ := m.serveView("a", true)
	if !strings.Contains(full.Rules[0].Error, "abc123") {
		t.Errorf("有写权限时应返回完整链接: %q", full.Rules[0].Error)
	}
}

// TestServeSuperseded 验证应用过程中再次保存时，旧的应用提前结束，最终只按最新的规则应用。
func TestServeSuperseded(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	m, url, calls := startServeModule(t, "case \"$*\" in\n"+runningStatus+`
*"8001"*) sleep 1;;
esac
exit 0`, true)
	waitFor(t, "tailscale up 完成", func() bool {
		b, _ := os.ReadFile(calls)
		return strings.Contains(string(b), " up ")
	})
	first := []ServeRule{{Enable: true, Proto: "http", Port: 81, Target: "8001"}, {Enable: true, Proto: "http", Port: 82, Target: "8002"}}
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": first}, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "第一次应用开始", func() bool { return len(serveCalls(calls)) >= 2 })
	second := []ServeRule{{Enable: true, Proto: "http", Port: 83, Target: "8003"}}
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": second}, nil); code != 200 {
		t.Fatal(code)
	}
	rt := runOf(m, "a")
	waitFor(t, "第二次应用完成", func() bool {
		got := serveCalls(calls)
		return len(got) > 0 && strings.HasSuffix(got[len(got)-1], "http://127.0.0.1:8003")
	})
	got := serveCalls(calls)
	for _, l := range got {
		if strings.Contains(l, "8002") {
			t.Errorf("被取代的应用不应继续执行后面的规则: %v", got)
		}
	}
	waitFor(t, "状态为最新", func() bool {
		rt.serveMu.Lock()
		defer rt.serveMu.Unlock()
		return !rt.serve.busy && !rt.serve.at.IsZero()
	})
}

// TestServeStopCancels 验证模块停止时终止进行中的 serve 命令，不会等到命令超时。
func TestServeStopCancels(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	m, url, calls := startServeModule(t, "case \"$*\" in\n"+runningStatus+`
*"serve --bg"*) exec sleep 30;;
esac
exit 0`, true)
	waitFor(t, "tailscale up 完成", func() bool {
		b, _ := os.ReadFile(calls)
		return strings.Contains(string(b), " up ")
	})
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": []ServeRule{{Enable: true, Target: "8080"}}}, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "命令开始", func() bool { return len(serveCalls(calls)) >= 2 })
	start := time.Now()
	_ = m.Stop()
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("停止应终止进行中的命令，耗时 %s", d)
	}
}

// TestServeInstanceFields 验证实例接口与规则的关系：视图里规则为 [] 而非 null，复制实例不带规则，
// 新建实例时请求体里的非法规则被拒绝。
func TestServeInstanceFields(t *testing.T) {
	m := newModule(t, t.TempDir())
	srv := serve(t, m)
	base := srv.URL + "/api/tailscale/instances"
	var a InstanceView
	if code := doJSON(t, "POST", base, Instance{Name: "a", Options: DefaultOptions()}, &a); code != 200 {
		t.Fatal(code)
	}
	var list []map[string]any
	doJSON(t, "GET", base, nil, &list)
	if s, ok := list[0]["serves"].([]any); len(list) != 1 || !ok || len(s) != 0 {
		t.Errorf("视图中的规则应为空数组: %#v", list)
	}
	if code := doJSON(t, "PUT", base+"/"+a.Key+"/serve", map[string]any{"rules": []ServeRule{{Enable: true, Target: "8080"}}}, nil); code != 200 {
		t.Fatal(code)
	}
	// 复制时前端提交模板的实例字段（含规则也一样），副本不带规则
	body := *m.findInstance(a.Key)
	body.Key, body.Name = "", "a-copy"
	var c InstanceView
	if code := doJSON(t, "POST", base+"/"+a.Key+"/copy", body, &c); code != 200 || c.Key == "" {
		t.Fatalf("复制失败: %d", code)
	}
	if n := len(m.findInstance(c.Key).Serves); n != 0 {
		t.Errorf("复制的实例不应带规则: %d", n)
	}
	if n := len(m.findInstance(a.Key).Serves); n != 1 {
		t.Errorf("模板的规则不应受影响: %d", n)
	}
	bad := Instance{Name: "b", Options: DefaultOptions(), Serves: []ServeRule{{Enable: true, Funnel: true, Port: 22, Target: "80"}}}
	if code := doJSON(t, "POST", base, bad, nil); code != 400 {
		t.Errorf("请求体中的非法规则应被拒绝: %d", code)
	}
}

func TestServeHint(t *testing.T) {
	// tailscale 1.106.4 接入 Headscale 0.29.7 执行 serve --https 的真实输出
	real := "error enabling https feature: error 501 Not Implemented: Not implemented yet:"
	if got := serveHint(real); !strings.Contains(got, real) || !strings.Contains(got, "改为 HTTP") {
		t.Errorf("Headscale 不支持 HTTPS 时应提示改用 HTTP: %q", got)
	}
	if got := serveHint("boom"); got != "boom" {
		t.Errorf("其他错误不应改动: %q", got)
	}
}

// TestServeSaveReadBack 验证 GET 读回的视图（含 active、url、error 等展示字段）可以原样 PUT 保存，规则不变。
func TestServeSaveReadBack(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	// serve status 要排在 runningStatus 的 "status --json" 之前，否则先被它匹配
	m, url, calls := startServeModule(t, `case "$*" in
*"serve status --json"*) echo '{"TCP":{"80":{"HTTP":true}},"Web":{"gately.tail1.ts.net:80":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:8080"}}}}}';;
*"9999"*) echo "boom"; exit 1;;
`+runningStatus+`
esac
exit 0`, true)
	waitFor(t, "tailscale up 完成", func() bool {
		b, _ := os.ReadFile(calls)
		return strings.Contains(string(b), " up ")
	})
	rules := []ServeRule{{Enable: true, Proto: "http", Target: "8080"}, {Enable: true, Proto: "http", Port: 9999, Target: "1"}}
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": rules}, nil); code != 200 {
		t.Fatal(code)
	}
	rt := runOf(m, "a")
	waitFor(t, "应用结束", func() bool {
		rt.serveMu.Lock()
		defer rt.serveMu.Unlock()
		return !rt.serve.at.IsZero() && !rt.serve.busy
	})
	var v ServeView
	doJSON(t, "GET", url+"/serve", nil, &v)
	if !v.Rules[0].Active || v.Rules[0].URL == "" || v.Rules[1].Error == "" {
		t.Fatalf("读回视图应带展示字段: %+v", v.Rules)
	}
	before := m.findInstance("a").Serves
	var out ServeView
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": v.Rules}, &out); code != 200 {
		t.Fatalf("读回视图原样保存应成功: %d", code)
	}
	if after := m.findInstance("a").Serves; !slices.Equal(after, before) {
		t.Errorf("原样保存不应改动规则:\n%+v\n%+v", before, after)
	}
}

// TestServeRemarkRunes 验证备注按字符计数：200 个中文字符可以保存，201 个被拒绝。
func TestServeRemarkRunes(t *testing.T) {
	ok := []ServeRule{{Enable: true, Target: "8080", Remark: strings.Repeat("中", 200)}}
	if _, err := validateServes(ok); err != nil {
		t.Errorf("200 个中文字符的备注应可保存: %v", err)
	}
	bad := []ServeRule{{Enable: true, Target: "8080", Remark: strings.Repeat("中", 201)}}
	if _, err := validateServes(bad); err == nil {
		t.Error("超过 200 个字符的备注应被拒绝")
	}
}

// TestServeResetOnDisableAndDelete 验证有规则的实例停用或删除时撤销节点上的 Serve / Funnel 配置，
// 没有规则的实例停用时不动手工配置。
func TestServeResetOnDisableAndDelete(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	for _, op := range []string{"disable", "delete", "no-rules"} {
		t.Run(op, func(t *testing.T) {
			_, url, calls := startServeModule(t, "case \"$*\" in\n"+runningStatus+"\nesac\nexit 0", true)
			waitFor(t, "tailscale up 完成", func() bool {
				b, _ := os.ReadFile(calls)
				return strings.Contains(string(b), " up ")
			})
			want := 0
			if op != "no-rules" {
				rules := []ServeRule{{Enable: true, Funnel: true, Target: "8080"}}
				if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": rules}, nil); code != 200 {
					t.Fatal(code)
				}
				waitFor(t, "规则应用", func() bool { return len(serveCalls(calls)) >= 2 })
				want = 3
			}
			switch op {
			case "delete":
				if code := doJSON(t, "DELETE", url, nil, nil); code != 200 {
					t.Fatal(code)
				}
			default:
				if code := doJSON(t, "PUT", url+"/enable", map[string]bool{"enable": false}, nil); code != 200 {
					t.Fatal(code)
				}
			}
			got := serveCalls(calls)
			if len(got) != want {
				t.Fatalf("%s 后的 serve 命令应为 %d 条: %v", op, want, got)
			}
			if want > 0 && !strings.HasSuffix(got[2], "serve reset") {
				t.Errorf("%s 时应撤销 Serve 配置: %v", op, got)
			}
		})
	}
}

// TestServeKeepsForeignServices 是 issue 231 的回归用例：节点上有其他工具创建的 Service 时，
// 应用 Serve 规则与停用实例都不能执行 serve reset（会清掉全部 Service），改为逐个端口移除。
func TestServeKeepsForeignServices(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	_, url, calls := startServeModule(t, `case "$*" in
*"serve status --json"*) echo '{"TCP":{"9999":{"TCPForward":"127.0.0.1:1"},"81":{"HTTP":true}},"Web":{"old.ts.net:81":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:1"}}}},"Services":{"svc:docktail":{"TCP":{"443":{"HTTPS":true}}}}}'; exit 0;;
*"--http=81 off"*) echo "error: failed to remove web serve: handler does not exist"; exit 1;;
`+runningStatus+`
esac
exit 0`, true)
	waitUp(t, calls)
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": []ServeRule{{Enable: true, Proto: "http", Target: "8080"}}}, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "规则应用", func() bool { return strings.Contains(strings.Join(serveCalls(calls), "\n"), "--bg --http=80") })
	if code := doJSON(t, "PUT", url+"/enable", map[string]bool{"enable": false}, nil); code != 200 {
		t.Fatal(code)
	}
	all := strings.Join(serveCalls(calls), "\n")
	if strings.Contains(all, "reset") || strings.Contains(all, "docktail") {
		t.Errorf("不应影响其他工具的 Service:\n%s", all)
	}
	if strings.Count(all, "serve --yes --tcp=9999 off") != 2 {
		t.Errorf("应用与停用时都应逐个端口移除:\n%s", all)
	}
}

func waitUp(t *testing.T, calls string) {
	t.Helper()
	waitFor(t, "tailscale up 完成", func() bool {
		b, _ := os.ReadFile(calls)
		return strings.Contains(string(b), " up ")
	})
}

// TestUpRestoresAdvertised 验证 tailscale up --reset 清掉的宣告会恢复，包括其他工具发布的 Service；待撤销的不恢复。
func TestUpRestoresAdvertised(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	flag := filepath.Join(t.TempDir(), "up-done")
	m, url, calls := startServeModule(t, `case "$*" in
*"debug prefs"*) if [ -f `+flag+` ]; then echo '{"AdvertiseServices":["svc:kept"]}'; else echo '{"AdvertiseServices":["svc:docktail","svc:kept","svc:gone"]}'; fi;;
*" up "*) touch `+flag+`;;
`+runningStatus+`
esac
exit 0`, false)
	m.mu.Lock()
	m.cfg.Instances[0].RetiredServices = []string{"gone"}
	m.mu.Unlock()
	if code := doJSON(t, "PUT", url+"/enable", map[string]bool{"enable": true}, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "启动完成", func() bool { return strings.Contains(strings.Join(serveCalls(calls), "\n"), "drain svc:gone") })
	all := strings.Join(serveCalls(calls), "\n")
	if !strings.Contains(all, "serve advertise svc:docktail") || strings.Contains(all, "advertise svc:kept") || strings.Contains(all, "advertise svc:gone") {
		t.Errorf("只应恢复丢失且未撤销的宣告:\n%s", all)
	}
}

func TestSameTarget(t *testing.T) {
	if !sameTarget("http://[::1]:3000/", "http://::1:3000") || sameTarget("http://a:1", "http://a:2") {
		t.Error("后端地址比较错误")
	}
}

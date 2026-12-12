package tailscale

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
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
	for _, in := range []string{"app", "/a b", "/a?x=1", "/a#b", "/" + strings.Repeat("a", 250)} {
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

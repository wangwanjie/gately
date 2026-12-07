package frp

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// issue #171 的写法：表单没有的参数写在附加配置中合并进 frpc 配置，表单已管理的参数被拒绝并逐个列出。
func TestClientExtraConfig(t *testing.T) {
	c := ClientSettings{ServerAddr: "1.2.3.4", Token: "t", Protocol: "quic", QUICTuning: QUICTuning{QUICKeepalivePeriod: 8},
		ExtraConfig: "loginFailExit = true\n\n[transport]\npoolCount = 5\ntcpMux = true\ntcpMuxKeepaliveInterval = 20\nheartbeatInterval = 20\nheartbeatTimeout = 90\ndialServerTimeout = 15\ndialServerKeepalive = 30\n"}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	out, err := c.render([]Proxy{{Name: "ssh", Type: TypeTCP, Enable: true, LocalIP: "127.0.0.1", LocalPort: 22, RemotePort: 6022}})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := toml.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("合并后的配置不是有效 TOML: %v\n%s", err, out)
	}
	tr := got["transport"].(map[string]any)
	if got["loginFailExit"] != true || tr["poolCount"] != int64(5) || tr["protocol"] != "quic" || tr["quic"].(map[string]any)["keepalivePeriod"] != int64(8) {
		t.Fatalf("合并结果不符:\n%s", out)
	}
	if px := got["proxies"].([]any); len(px) != 1 || got["auth"].(map[string]any)["token"] != "t" {
		t.Fatalf("代理或令牌丢失:\n%s", out)
	}

	c.ExtraConfig = "transport.protocol = \"quic\"\ntransport.poolCount = 5\ntransport.quic.keepalivePeriod = 8\n"
	err = c.Validate()
	if err == nil || !strings.Contains(err.Error(), "transport.protocol") || !strings.Contains(err.Error(), "transport.quic.keepalivePeriod") {
		t.Fatalf("表单管理的参数应被拒绝并列出: %v", err)
	}
	for _, bad := range []string{"[[proxies]]\nname = \"x\"\n", "includes = [\"/etc/x\"]\n", "auth.token = \"x\"\n", "auth.method = \"oidc\"\n", "serverAddr = \"x\"\n"} {
		c.ExtraConfig = bad
		if err := c.Validate(); err == nil {
			t.Errorf("%q 应被拒绝", bad)
		}
	}
	// 没有填写令牌时可以改用 oidc 认证
	c.Token, c.ExtraConfig = "", "auth.method = \"oidc\"\nauth.oidc.clientID = \"a\"\n"
	if err := c.Validate(); err != nil {
		t.Fatalf("未填令牌时应允许 auth.method: %v", err)
	}
	c.ExtraConfig = "poolCount = "
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "TOML") {
		t.Fatalf("语法错误应被拒绝: %v", err)
	}
}

// frps 附加配置合并后仍追加 Gately 的登录插件，httpPlugins 与表单管理的端口不能写在附加配置中。
func TestServerExtraConfig(t *testing.T) {
	s := ServerSettings{BindPort: 7000, Token: "t", ExtraConfig: "[transport]\nmaxPoolCount = 10\n[log]\nlevel = \"debug\"\n"}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	out, err := s.render()
	if err != nil {
		t.Fatal(err)
	}
	out += "\n[[httpPlugins]]\nname = \"gately\"\naddr = \"127.0.0.1:1\"\npath = \"/x\"\nops = [\"Login\"]\n"
	var got map[string]any
	if err := toml.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("追加登录插件后不是有效 TOML: %v\n%s", err, out)
	}
	if got["bindPort"] != int64(7000) || got["transport"].(map[string]any)["maxPoolCount"] != int64(10) || len(got["httpPlugins"].([]any)) != 1 {
		t.Fatalf("合并结果不符:\n%s", out)
	}
	for _, bad := range []string{"[[httpPlugins]]\nname = \"x\"\n", "bindPort = 1\n", "vhostHTTPPort = 80\n", "webServer.port = 7500\n", "allowPorts = []\n"} {
		s.ExtraConfig = bad
		if err := s.Validate(); err == nil {
			t.Errorf("%q 应被拒绝", bad)
		}
	}
	s.ExtraConfig = "webServer.tls.certFile = \"/x.crt\"\n"
	if err := s.Validate(); err != nil {
		t.Fatalf("控制台 TLS 等表单没有的参数应允许: %v", err)
	}
}

// 保存时用 frp 的 verify 子命令检查合并后的配置，写错的键名在保存时就被拒绝，运行中的 frpc 不受影响。
func TestExtraConfigVerify(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("依赖 sh")
	}
	dir := t.TempDir()
	frpc := filepath.Join(dir, "fake-frpc")
	// 假的 frpc：verify 时配置含 heartbeatTimeot 就报未知字段并非零退出，其余情况常驻
	script := "#!/bin/sh\nif [ \"$1\" = verify ]; then\n  if grep -q heartbeatTimeot \"$3\"; then echo 'json: unknown field \"heartbeatTimeot\"'; exit 1; fi\n  echo ok; exit 0\nfi\nexec sleep 30\n"
	if err := os.WriteFile(frpc, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	m, srv, _ := newTestModule(t, dir)
	api := srv.URL + "/api/frp"
	if code := doJSON(t, "PUT", api+"/settings", Settings{FrpcPath: frpc}, nil); code != 200 {
		t.Fatalf("保存设置失败 %d", code)
	}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer m.Stop()

	var out map[string]any
	bad := Client{Name: "a", Enable: true, ClientSettings: ClientSettings{ServerAddr: "a.example.com", ExtraConfig: "transport.heartbeatTimeot = 90"}}
	if code := doJSON(t, "POST", api+"/clients", bad, &out); code != 400 || !strings.Contains(strings.ToLower(toString(out)), "heartbeattimeot") {
		t.Fatalf("frpc verify 失败时应拒绝保存并给出原因，实际 %d %v", code, out)
	}
	var v ClientView
	good := bad
	good.ExtraConfig = "transport.heartbeatTimeout = 90"
	if code := doJSON(t, "POST", api+"/clients", good, &v); code != 200 || v.ExtraConfig != good.ExtraConfig {
		t.Fatalf("正确的附加配置应保存成功，实际 %d %+v", code, v)
	}
	// 临时文件用后删除
	matches, _ := filepath.Glob(filepath.Join(dir, "frp", "verify-*"))
	if len(matches) != 0 {
		t.Fatalf("verify 临时文件未删除: %v", matches)
	}
	waitFor(t, "frpc 运行", func() bool {
		data, err := os.ReadFile(filepath.Join(dir, "frp", "frpc-"+v.Key+".toml"))
		return err == nil && strings.Contains(string(data), "heartbeatTimeout = 90")
	})
}

// 用真实的 frpc / frps 检查合并后的配置能被 frp 接受；设置 GATELY_TEST_FRP_DIR 指向含 frpc 与 frps 的目录时运行。
func TestExtraConfigRealFrp(t *testing.T) {
	bin := os.Getenv("GATELY_TEST_FRP_DIR")
	if bin == "" {
		t.Skip("未设置 GATELY_TEST_FRP_DIR")
	}
	dir := t.TempDir()
	check := func(exe, content string) error {
		path := filepath.Join(dir, "c.toml")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(filepath.Join(bin, exe), "verify", "-c", path).CombinedOutput()
		if err != nil {
			return &verifyErr{string(out)}
		}
		return nil
	}
	c := ClientSettings{ServerAddr: "1.2.3.4", ServerPort: 7000, Token: "t", Protocol: "quic", QUICTuning: QUICTuning{QUICKeepalivePeriod: 8},
		ExtraConfig: "loginFailExit = true\n[transport]\npoolCount = 5\ntcpMux = true\ntcpMuxKeepaliveInterval = 20\nheartbeatInterval = 20\nheartbeatTimeout = 90\ndialServerTimeout = 15\ndialServerKeepalive = 30\n"}
	out, err := c.render([]Proxy{{Name: "ssh", Type: TypeTCP, Enable: true, LocalIP: "127.0.0.1", LocalPort: 22, RemotePort: 6022, UseEncryption: true}})
	if err != nil {
		t.Fatal(err)
	}
	if err := check("frpc", out); err != nil {
		t.Fatalf("frpc 不接受合并后的配置: %v\n%s", err, out)
	}
	s := ServerSettings{BindPort: 7000, QUICBindPort: 7000, Token: "t", DashboardPort: 7500, DashboardUser: "a", DashboardPwd: "b",
		ExtraConfig: "[transport]\nmaxPoolCount = 10\ntcpKeepalive = 30\n"}
	sout, err := s.render()
	if err != nil {
		t.Fatal(err)
	}
	sout += "\n[[httpPlugins]]\nname = \"gately\"\naddr = \"127.0.0.1:1\"\npath = \"/x\"\nops = [\"Login\", \"NewProxy\"]\n"
	if err := check("frps", sout); err != nil {
		t.Fatalf("frps 不接受合并后的配置: %v\n%s", err, sout)
	}
	if err := check("frpc", "serverAddr = \"x\"\n[transport]\nheartbeatTimeot = 1\n"); err == nil {
		t.Fatal("真实 frpc 应拒绝未知字段")
	}
}

type verifyErr struct{ out string }

func (e *verifyErr) Error() string { return e.out }

func toString(v any) string {
	if m, ok := v.(map[string]any); ok {
		if s, ok := m["error"].(string); ok {
			return s
		}
	}
	return ""
}

// 导入 TOML 配置时，表单没有的字段放进附加配置；proxies 由代理列表处理，includes 等保留键作为已忽略提示。
func TestImportExtraConfig(t *testing.T) {
	content := `serverAddr = "a.example.com"
loginFailExit = true
includes = ["./conf.d/*.toml"]

[transport]
tls.enable = false
poolCount = 5
heartbeatTimeout = 90

[log]
level = "debug"

[[proxies]]
name = "ssh"
type = "tcp"
localPort = 22
remotePort = 6022
`
	res, err := ParseImport(RoleClient, content)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := toml.Unmarshal([]byte(res.Client.ExtraConfig), &got); err != nil {
		t.Fatalf("附加配置不是有效 TOML: %v\n%s", err, res.Client.ExtraConfig)
	}
	tr := got["transport"].(map[string]any)
	if got["loginFailExit"] != true || tr["poolCount"] != int64(5) || tr["heartbeatTimeout"] != int64(90) || tr["tls"].(map[string]any)["enable"] != false || got["log"].(map[string]any)["level"] != "debug" {
		t.Fatalf("附加配置内容不符:\n%s", res.Client.ExtraConfig)
	}
	if _, ok := got["includes"]; ok || got["proxies"] != nil || got["serverAddr"] != nil {
		t.Fatalf("保留键与已映射字段不应进入附加配置:\n%s", res.Client.ExtraConfig)
	}
	all := strings.Join(res.Warnings, "\n")
	if !strings.Contains(all, "附加配置") || !strings.Contains(all, "includes") {
		t.Fatalf("应提示放入附加配置与忽略的字段: %v", res.Warnings)
	}
	if len(res.Proxies) != 1 {
		t.Fatalf("代理应正常导入: %+v", res.Proxies)
	}

	sres, err := ParseImport(RoleServer, "bindPort = 7000\n[transport]\ntls.force = true\nmaxPoolCount = 10\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sres.Server.ExtraConfig, "maxPoolCount = 10") || !strings.Contains(sres.Server.ExtraConfig, "force = true") || strings.Contains(sres.Server.ExtraConfig, "bindPort") {
		t.Fatalf("frps 附加配置不符:\n%s", sres.Server.ExtraConfig)
	}
}

// Gately 的解析器比标准 TOML 宽松（如未加引号的字符串值），这类内容无法转为附加配置；
// 未映射的字段仍应作为已忽略提示，不能悄悄丢掉。
func TestImportExtraConfigNonStandardTOML(t *testing.T) {
	res, err := ParseImport(RoleClient, "serverAddr = \"1.2.3.4\"\nserverPort = 7000\nlog.level = debug\n")
	if err != nil {
		t.Fatal(err)
	}
	if res.Client.ExtraConfig != "" {
		t.Fatalf("无法解析时不应生成附加配置: %q", res.Client.ExtraConfig)
	}
	if all := strings.Join(res.Warnings, "\n"); !strings.Contains(all, "log.level") {
		t.Fatalf("未映射的字段应提示已忽略: %v", res.Warnings)
	}
}

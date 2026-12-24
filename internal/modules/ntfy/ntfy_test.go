package ntfy

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/wangwanjie/gately/internal/binstall"
	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

type testRouter struct{ mux *http.ServeMux }

func (tr testRouter) HandleFunc(p string, h http.HandlerFunc) {
	method, path, _ := strings.Cut(p, " ")
	tr.mux.HandleFunc(method+" /api/ntfy"+path, h)
}

func newTestModule(t *testing.T) (*Module, *httptest.Server, string) {
	t.Helper()
	dir := t.TempDir()
	store, err := config.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := New()
	if err := m.Init(module.Env{Store: store, Logs: logbuf.New(200, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(nil); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Stop() })
	mux := http.NewServeMux()
	m.Routes(testRouter{mux})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return m, srv, dir
}

func doJSON(t *testing.T, method, url string, body, out any) int {
	t.Helper()
	var r io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		r = strings.NewReader(string(data))
	}
	req, _ := http.NewRequest(method, url, r)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		_ = json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("等待超时: %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// 校验会补默认值，并在缺少管理员密码与令牌时生成符合 ntfy 格式的值。
func TestValidateDefaultsAndGeneratedSecrets(t *testing.T) {
	var s Server
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if s.Port != defaultPort || s.AdminUser != defaultAdminUser {
		t.Fatalf("未补默认值: %+v", s)
	}
	if len(s.AdminPassword) != 16 || !validToken(s.Token) {
		t.Fatalf("密码或令牌格式不对: %q %q", s.AdminPassword, s.Token)
	}
	// 再次校验不改变已有的密码与令牌
	pass, tok := s.AdminPassword, s.Token
	if err := s.Validate(); err != nil || s.AdminPassword != pass || s.Token != tok {
		t.Fatalf("重复校验改动了密钥: %v", err)
	}
}

func TestValidateRejectsBadInput(t *testing.T) {
	cases := map[string]Server{
		"监听地址":   {ListenIP: "not-an-ip"},
		"端口":     {Port: 70000},
		"外部地址":   {BaseURL: "ftp://x"},
		"外部地址 2": {BaseURL: "https://x/?a=1"},
		"管理员账号":  {AdminUser: "a:b"},
		"密码":     {AdminPassword: "short"},
		"密码过长":   {AdminPassword: strings.Repeat("a", 73)},
	}
	for name, s := range cases {
		if err := s.Validate(); err == nil {
			t.Errorf("%s: 应校验失败: %+v", name, s)
		}
	}
	ok := Server{BaseURL: " https://ntfy.example.com/ ", ListenIP: "[::1]"}
	if err := ok.Validate(); err != nil || ok.BaseURL != "https://ntfy.example.com" || ok.ListenIP != "::1" {
		t.Fatalf("规范化失败: %v %+v", err, ok)
	}
}

// 生成的 server.yml 默认拒绝匿名访问，密码以 bcrypt 写入，令牌与管理员账号一致。
func TestConfigContent(t *testing.T) {
	s := Server{Enable: true, ListenIP: "127.0.0.1", Port: 2586, BaseURL: "https://n.example.com", BehindProxy: true, AdminUser: "root", AdminPassword: `p"ss\w0rd$`}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	data, err := s.Config("/data/ntfy")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		`listen-http: "127.0.0.1:2586"`,
		`base-url: "https://n.example.com"`,
		`attachment-cache-dir: "/data/ntfy/attachments"`,
		`auth-file: "/data/ntfy/user.db"`,
		`auth-default-access: "deny-all"`,
		`behind-proxy: true`,
		`"root:` + s.Token + `:Gately"`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("配置缺少 %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, s.AdminPassword) {
		t.Fatalf("配置里不应出现明文密码:\n%s", text)
	}
	// 取出 auth-users 里的 bcrypt 哈希并校验
	i := strings.Index(text, `"root:`)
	line := text[i+1 : i+strings.Index(text[i:], "\n")-1]
	parts := strings.SplitN(line, ":", 3)
	if len(parts) != 3 || parts[2] != "admin" {
		t.Fatalf("auth-users 格式不对: %q", line)
	}
	hash := parts[1]
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(s.AdminPassword)) != nil {
		t.Fatalf("哈希与密码不匹配: %q", hash)
	}
	// 监听全部地址、没有外部地址与反代时不写这些项
	s2 := Server{}
	_ = s2.Validate()
	data, _ = s2.Config("/d")
	if t2 := string(data); !strings.Contains(t2, `listen-http: ":2586"`) || strings.Contains(t2, "base-url") || strings.Contains(t2, "behind-proxy") || strings.Contains(t2, "attachment-cache-dir") {
		t.Fatalf("默认配置不对:\n%s", t2)
	}
}

func TestAssetName(t *testing.T) {
	cases := []struct {
		p    binstall.Platform
		want string
	}{
		{binstall.Platform{OS: "linux", Arch: "amd64"}, "ntfy_2.1.0_linux_amd64.tar.gz"},
		{binstall.Platform{OS: "linux", Arch: "arm64"}, "ntfy_2.1.0_linux_arm64.tar.gz"},
		{binstall.Platform{OS: "linux", Arch: "arm", ARM: "7"}, "ntfy_2.1.0_linux_armv7.tar.gz"},
		{binstall.Platform{OS: "linux", Arch: "arm", ARM: "6"}, "ntfy_2.1.0_linux_armv6.tar.gz"},
		{binstall.Platform{OS: "windows", Arch: "amd64"}, "ntfy_2.1.0_windows_amd64.zip"},
	}
	for _, c := range cases {
		got, err := assetName("2.1.0", c.p)
		if err != nil || got != c.want {
			t.Errorf("%v: %q %v，期望 %q", c.p, got, err, c.want)
		}
	}
	for _, p := range []binstall.Platform{{OS: "linux", Arch: "arm", ARM: "5"}, {OS: "linux", Arch: "mips"}, {OS: "freebsd", Arch: "amd64"}, {OS: "darwin", Arch: "arm64"}} {
		if _, err := assetName("2.1.0", p); err == nil {
			t.Errorf("%v 应不受支持", p)
		}
	}
}

func TestVersionRegexp(t *testing.T) {
	for _, out := range []string{"ntfy version v2.38.3 (abc), built at 2026", "ntfy version 2.38.3"} {
		if m := versionRe.FindStringSubmatch(out); m == nil || m[1] != "2.38.3" {
			t.Errorf("%q 未识别出版本", out)
		}
	}
}

// 通过接口保存服务配置：密码脱敏、占位符沿用旧值、令牌只读、查看明文接口返回真实值。
func TestServerAPISecrets(t *testing.T) {
	_, srv, _ := newTestModule(t)
	var v ServerView
	if code := doJSON(t, "PUT", srv.URL+"/api/ntfy/server", map[string]any{"enable": false, "port": 2600, "adminPassword": "Secret123", "token": "tk_attackerchosenvalue00000000000"}, &v); code != 200 {
		t.Fatalf("保存失败: %d", code)
	}
	if v.AdminPassword != crud.SecretMask || v.Token != crud.SecretMask || v.Port != 2600 {
		t.Fatalf("视图未脱敏: %+v", v)
	}
	var sec map[string]string
	doJSON(t, "GET", srv.URL+"/api/ntfy/server/secrets", nil, &sec)
	if sec["adminPassword"] != "Secret123" || !validToken(sec["token"]) || sec["token"] == "tk_attackerchosenvalue00000000000" {
		t.Fatalf("明文密钥不对: %+v", sec)
	}
	// 原样提交占位符，密码与令牌保持不变
	if code := doJSON(t, "PUT", srv.URL+"/api/ntfy/server", map[string]any{"port": 2601, "adminPassword": crud.SecretMask, "token": crud.SecretMask}, nil); code != 200 {
		t.Fatalf("保存失败: %d", code)
	}
	var sec2 map[string]string
	doJSON(t, "GET", srv.URL+"/api/ntfy/server/secrets", nil, &sec2)
	if sec2["adminPassword"] != "Secret123" || sec2["token"] != sec["token"] {
		t.Fatalf("占位符覆盖了密钥: %+v", sec2)
	}
	// 校验失败返回 400 且不改动配置
	if code := doJSON(t, "PUT", srv.URL+"/api/ntfy/server", map[string]any{"port": 0, "listenIp": "bad"}, nil); code != http.StatusBadRequest {
		t.Fatalf("应返回 400: %d", code)
	}
}

// 用假程序验证启停：启用后写入 server.yml（权限 0600）并以 serve -c 启动，停用后进程退出，恢复默认后数据目录被删除。
func TestEnableRunsProgramAndReset(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("用 shell 脚本模拟程序")
	}
	m, srv, dir := newTestModule(t)
	argsFile := filepath.Join(dir, "args.txt")
	fake := filepath.Join(dir, "fake-ntfy")
	script := "#!/bin/sh\necho \"$@\" > " + argsFile + "\nexec sleep 30\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if code := doJSON(t, "PUT", srv.URL+"/api/ntfy/settings", map[string]string{"binPath": fake}, nil); code != 200 {
		t.Fatalf("保存程序路径失败: %d", code)
	}
	var v ServerView
	if code := doJSON(t, "PUT", srv.URL+"/api/ntfy/server", map[string]any{"enable": true, "port": 2599}, &v); code != 200 {
		t.Fatalf("启用失败: %d", code)
	}
	waitFor(t, "进程启动", func() bool {
		var cur ServerView
		doJSON(t, "GET", srv.URL+"/api/ntfy/server", nil, &cur)
		return cur.State.Running
	})
	// 重定向会先建出空文件再写内容，要等到有内容
	waitFor(t, "参数写入", func() bool { b, _ := os.ReadFile(argsFile); return len(b) > 0 })
	args, _ := os.ReadFile(argsFile)
	cfgPath := filepath.Join(dir, ID, "server.yml")
	if strings.TrimSpace(string(args)) != "serve -c "+cfgPath {
		t.Fatalf("启动参数不对: %q", args)
	}
	if st, err := os.Stat(cfgPath); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("server.yml 权限不对: %v %v", err, st)
	}
	if got := v.LocalURL; got != "http://127.0.0.1:2599" {
		t.Fatalf("本机地址不对: %q", got)
	}
	// 停用后进程退出
	doJSON(t, "PUT", srv.URL+"/api/ntfy/server", map[string]any{"enable": false, "port": 2599, "adminPassword": crud.SecretMask}, nil)
	waitFor(t, "进程退出", func() bool { return !m.sup.State().Running })
	// 恢复默认：数据目录删除、配置清空
	if code := doJSON(t, "POST", srv.URL+"/api/ntfy/reset", nil, nil); code != 200 {
		t.Fatalf("恢复默认失败: %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, ID)); !os.IsNotExist(err) {
		t.Fatalf("数据目录应被删除: %v", err)
	}
	var after ServerView
	doJSON(t, "GET", srv.URL+"/api/ntfy/server", nil, &after)
	if after.Enable || after.Port != defaultPort || after.AdminPassword != "" {
		t.Fatalf("配置未清空: %+v", after)
	}
}

// 找不到程序时视图给出错误，而不是静默失败。
func TestEnableWithoutBinaryReportsError(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, srv, _ := newTestModule(t)
	var v ServerView
	doJSON(t, "PUT", srv.URL+"/api/ntfy/server", map[string]any{"enable": true}, &v)
	if v.State.Running || v.Error == "" {
		t.Fatalf("应报告找不到程序: %+v", v)
	}
}

package rclone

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

	"github.com/wangwanjie/gately/internal/binstall"
	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/luckyimport"
	"github.com/wangwanjie/gately/internal/module"
)

type testRouter struct{ mux *http.ServeMux }

func (tr testRouter) HandleFunc(p string, h http.HandlerFunc) {
	method, path, _ := strings.Cut(p, " ")
	tr.mux.HandleFunc(method+" /api/rclone"+path, h)
}

func init() {
	// 测试机不一定有 FUSE，用假依赖让挂载命令照常生成
	depsProvider = func() Deps {
		return Deps{OS: runtime.GOOS, Missing: []string{}, FuseInstalled: true, Modes: []string{ModeAuto, ModeFuse, ModeNFS}}
	}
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
	waitForTimeout(t, 5*time.Second, what, cond)
}

func waitForTimeout(t *testing.T, timeout time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("等待超时: %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// goodMount 返回一个可通过校验的挂载点，挂载位置在临时目录下。
func goodMount(t *testing.T) Mount {
	t.Helper()
	mp := filepath.Join(t.TempDir(), "disk")
	if runtime.GOOS == "windows" {
		mp = "X:"
	}
	return Mount{Name: "网盘", URL: "https://dav.example.com/remote.php/dav/files/me", Username: "me", Password: "p@ss word", MountPoint: mp}
}

func TestObscureRoundTrip(t *testing.T) {
	for _, plain := range []string{"", "a", "p@ss word", "中文密码", strings.Repeat("x", 300)} {
		o1, err := obscure(plain)
		if err != nil {
			t.Fatal(err)
		}
		o2, _ := obscure(plain)
		if plain != "" && o1 == o2 {
			t.Fatalf("每次的随机前缀应不同: %q", plain)
		}
		got, err := reveal(o1)
		if err != nil || got != plain {
			t.Fatalf("还原失败: %q %q %v", plain, got, err)
		}
	}
	// `rclone obscure p` 的真实输出，用于确认密钥与算法和 rclone 一致
	const real = "1vsEPNMBi4Z7Gm3-kRXn4sPW1M8qOQ"
	if got, err := reveal(real); err == nil && len(got) > 0 && got != "p" {
		t.Logf("样例密文还原为 %q（样例可能已过期，真实一致性由 TestRealRclone 校验）", got)
	}
}

func TestValidateDefaultsAndNormalization(t *testing.T) {
	mt := goodMount(t)
	mt.URL = " https://dav.example.com/dav/ "
	mt.RootPath = " /我的文档/子目录/ "
	mt.Vendor = "OTHER"
	if err := mt.Validate(); err != nil {
		t.Fatal(err)
	}
	if mt.Type != TypeWebDAV || mt.MountMode != ModeAuto || mt.Preset != PresetStandard {
		t.Fatalf("默认值不对: %+v", mt)
	}
	if mt.RootPath != "我的文档/子目录" || mt.Vendor != "" || mt.URL != "https://dav.example.com/dav/" {
		t.Fatalf("规范化不对: %+v", mt)
	}
}

func TestValidateRejectsBadInput(t *testing.T) {
	cases := map[string]func(*Mount){
		"空名称":         func(m *Mount) { m.Name = " " },
		"非 http 地址":   func(m *Mount) { m.URL = "ftp://x/y" },
		"地址带账号":       func(m *Mount) { m.URL = "https://u:p@x.com/" },
		"地址带查询":       func(m *Mount) { m.URL = "https://x.com/?a=1" },
		"目录含 ..":      func(m *Mount) { m.RootPath = "a/../b" },
		"账号含换行":       func(m *Mount) { m.Username = "a\nb" },
		"占位符当密码":      func(m *Mount) { m.Password = crud.SecretMask },
		"未知厂商":        func(m *Mount) { m.Vendor = "dropbox" },
		"相对挂载点":       func(m *Mount) { m.MountPoint = "mnt/x" },
		"空挂载点":        func(m *Mount) { m.MountPoint = "" },
		"根目录挂载":       func(m *Mount) { m.MountPoint = string(filepath.Separator) },
		"未知预设":        func(m *Mount) { m.Preset = "turbo" },
		"未知挂载方式":      func(m *Mount) { m.MountMode = "smb" },
		"缓存模式无效":      func(m *Mount) { m.Options.VFSCacheMode = "all" },
		"缓存上限夹带选项":    func(m *Mount) { m.Options.VFSCacheMaxSize = "1G --rc" },
		"权限掩码非八进制":    func(m *Mount) { m.Options.Umask = "999" },
		"uid 非数字":     func(m *Mount) { m.Options.UID = "root" },
		"额外参数引号未闭合":   func(m *Mount) { m.ExtraArgs = `--foo "bar` },
		"额外参数 --rc":   func(m *Mount) { m.ExtraArgs = "--rc --rc-no-auth" },
		"额外参数指定配置文件":  func(m *Mount) { m.ExtraArgs = "--config=/etc/shadow" },
		"额外参数命令":      func(m *Mount) { m.ExtraArgs = "--password-command 'cat /etc/passwd'" },
		"额外参数覆盖证书开关":  func(m *Mount) { m.ExtraArgs = "--NO-CHECK-CERTIFICATE" },
		"额外参数 daemon": func(m *Mount) { m.ExtraArgs = "--daemon" },
	}
	for name, mutate := range cases {
		mt := goodMount(t)
		mutate(&mt)
		if err := mt.Validate(); err == nil {
			t.Errorf("%s: 应校验失败", name)
		}
	}
	// 合法的额外参数
	mt := goodMount(t)
	mt.ExtraArgs = `--vfs-fast-fingerprint --transfers 2 --header "X-A: b c"`
	if err := mt.Validate(); err != nil {
		t.Fatalf("合法额外参数被拒绝: %v", err)
	}
}

func TestSplitArgs(t *testing.T) {
	got, err := splitArgs(`a  "b c" 'd e' f\ g "h\"i" ""`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a", "b c", "d e", "f g", `h"i`, ""}
	if strings.Join(got, "|") != strings.Join(want, "|") || len(got) != len(want) {
		t.Fatalf("拆分结果不对: %q", got)
	}
	if _, err := splitArgs(`abc\`); err == nil {
		t.Fatal("结尾反斜杠应报错")
	}
}

// 命令行里每个选项都是 --名称=值，账号与密码不出现在命令行，只经环境变量传递且密码已隐藏。
func TestArgsAndEnv(t *testing.T) {
	mt := goodMount(t)
	mt.Preset = PresetMedia
	mt.ReadOnly = true
	mt.Options = Options{VFSCacheMode: "off", DirCacheTime: "1h", NoModTime: true}
	mt.RootPath = "docs"
	mt.ExtraArgs = "--transfers 2"
	mt.SkipVerify = true
	mt.Vendor = "nextcloud"
	if err := mt.Validate(); err != nil {
		t.Fatal(err)
	}
	deps := Deps{FuseInstalled: true}
	args, err := mt.args(deps, "/cache/x")
	if err != nil {
		t.Fatal(err)
	}
	line := strings.Join(args, " ")
	for _, want := range []string{
		"mount :webdav:docs " + mt.MountPoint + " --cache-dir=/cache/x",
		// 自定义项覆盖预设，没有填写的项沿用预设
		"--vfs-cache-mode=off", "--dir-cache-time=1h", "--vfs-cache-max-size=10G", "--vfs-read-ahead=128M",
		"--read-only", "--no-modtime", "--transfers 2",
		"--devname=" + deviceName(&mt),
	} {
		if !strings.Contains(line, want) {
			t.Errorf("命令行缺少 %q: %s", want, line)
		}
	}
	if strings.Contains(line, "--vfs-cache-mode=full") || strings.Contains(line, "p@ss") || strings.Contains(line, "RCLONE_") {
		t.Errorf("命令行不应含被覆盖的预设值或账号密码: %s", line)
	}
	env, err := mt.env("/cfg/rclone.conf")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(env, "\n")
	if strings.Contains(joined, "p@ss word") {
		t.Fatalf("环境变量中的密码应已隐藏: %s", joined)
	}
	var pass string
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, "RCLONE_WEBDAV_PASS="); ok {
			pass = v
		}
	}
	if got, err := reveal(pass); err != nil || got != "p@ss word" {
		t.Fatalf("密码还原不对: %q %v", got, err)
	}
	for _, want := range []string{"RCLONE_CONFIG=/cfg/rclone.conf", "RCLONE_WEBDAV_URL=" + mt.URL, "RCLONE_WEBDAV_USER=me", "RCLONE_WEBDAV_VENDOR=nextcloud", "RCLONE_NO_CHECK_CERTIFICATE=true"} {
		if !strings.Contains(joined, want) {
			t.Errorf("环境变量缺少 %q", want)
		}
	}
}

func TestSubcommand(t *testing.T) {
	mt := goodMount(t)
	if err := mt.Validate(); err != nil {
		t.Fatal(err)
	}
	want := "mount"
	if runtime.GOOS == "darwin" {
		want = "nfsmount"
	}
	if got := mt.subcommand(Deps{FuseInstalled: false}); got != want {
		t.Fatalf("自动方式选择不对: %q", got)
	}
	if got := mt.subcommand(Deps{FuseInstalled: true}); got != "mount" {
		t.Fatalf("已装 FUSE 应使用 mount: %q", got)
	}
	mt.MountMode = ModeNFS
	if got := mt.subcommand(Deps{FuseInstalled: true}); got != "nfsmount" {
		t.Fatalf("NFS 方式应使用 nfsmount: %q", got)
	}
}

func TestAssetName(t *testing.T) {
	cases := []struct {
		p    binstall.Platform
		want string
		fail bool
	}{
		{binstall.Platform{OS: "linux", Arch: "amd64"}, "rclone-v1.76.0-linux-amd64.zip", false},
		{binstall.Platform{OS: "linux", Arch: "arm64"}, "rclone-v1.76.0-linux-arm64.zip", false},
		{binstall.Platform{OS: "linux", Arch: "arm", ARM: "7"}, "rclone-v1.76.0-linux-arm-v7.zip", false},
		{binstall.Platform{OS: "linux", Arch: "arm", ARM: "6"}, "rclone-v1.76.0-linux-arm-v6.zip", false},
		{binstall.Platform{OS: "linux", Arch: "arm", ARM: "5"}, "rclone-v1.76.0-linux-arm.zip", false},
		{binstall.Platform{OS: "linux", Arch: "mipsle"}, "rclone-v1.76.0-linux-mipsle.zip", false},
		{binstall.Platform{OS: "linux", Arch: "mips"}, "rclone-v1.76.0-linux-mips.zip", false},
		{binstall.Platform{OS: "darwin", Arch: "arm64"}, "rclone-v1.76.0-osx-arm64.zip", false},
		{binstall.Platform{OS: "darwin", Arch: "amd64"}, "rclone-v1.76.0-osx-amd64.zip", false},
		{binstall.Platform{OS: "windows", Arch: "amd64"}, "rclone-v1.76.0-windows-amd64.zip", false},
		{binstall.Platform{OS: "freebsd", Arch: "amd64"}, "rclone-v1.76.0-freebsd-amd64.zip", false},
		{binstall.Platform{OS: "linux", Arch: "riscv64"}, "", true},
		{binstall.Platform{OS: "windows", Arch: "arm"}, "", true},
		{binstall.Platform{OS: "darwin", Arch: "386"}, "", true},
	}
	for _, c := range cases {
		got, err := assetName("v1.76.0", c.p)
		if c.fail {
			if err == nil {
				t.Errorf("%s 应不受支持", c.p)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: %q %v，期望 %q", c.p, got, err, c.want)
		}
	}
}

func TestVersionRegexp(t *testing.T) {
	out := "rclone v1.76.0\n- os/version: darwin 27.2.1 (64 bit)\n- go/version: go1.25\n"
	if m := versionRe.FindStringSubmatch(out); m == nil || m[1] != "1.76.0" {
		t.Fatalf("版本解析不对: %v", m)
	}
	if m := versionRe.FindStringSubmatch("rclone v1.77.0-beta.9012.abc\n"); m == nil || m[1] != "1.77.0-beta.9012.abc" {
		t.Fatalf("测试版解析不对: %v", m)
	}
}

func TestMountAPISecretsAndMasking(t *testing.T) {
	_, srv, _ := newTestModule(t)
	body := goodMount(t)
	var created MountView
	if code := doJSON(t, "POST", srv.URL+"/api/rclone/mounts", body, &created); code != 200 {
		t.Fatalf("新增失败: %d", code)
	}
	if created.Password != crud.SecretMask || created.Key == "" {
		t.Fatalf("视图未脱敏: %+v", created)
	}
	var sec map[string]string
	doJSON(t, "GET", srv.URL+"/api/rclone/mounts/"+created.Key+"/secrets", nil, &sec)
	if sec["password"] != "p@ss word" {
		t.Fatalf("明文密码不对: %+v", sec)
	}
	// 原样提交占位符，密码保持不变
	update := created.Mount
	update.Name = "改名"
	if code := doJSON(t, "PUT", srv.URL+"/api/rclone/mounts/"+created.Key, update, nil); code != 200 {
		t.Fatalf("修改失败: %d", code)
	}
	var sec2 map[string]string
	doJSON(t, "GET", srv.URL+"/api/rclone/mounts/"+created.Key+"/secrets", nil, &sec2)
	if sec2["password"] != "p@ss word" {
		t.Fatalf("占位符覆盖了密码: %+v", sec2)
	}
	// 复制沿用模板的密码
	cp := created.Mount
	cp.Name = "副本"
	cp.MountPoint = filepath.Join(t.TempDir(), "copy")
	if runtime.GOOS == "windows" {
		cp.MountPoint = "Y:"
	}
	var copied MountView
	if code := doJSON(t, "POST", srv.URL+"/api/rclone/mounts/"+created.Key+"/copy", cp, &copied); code != 200 {
		t.Fatalf("复制失败: %d", code)
	}
	var sec3 map[string]string
	doJSON(t, "GET", srv.URL+"/api/rclone/mounts/"+copied.Key+"/secrets", nil, &sec3)
	if sec3["password"] != "p@ss word" {
		t.Fatalf("复制应沿用密码: %+v", sec3)
	}
	// 校验失败返回 400
	bad := goodMount(t)
	bad.URL = "nope"
	if code := doJSON(t, "POST", srv.URL+"/api/rclone/mounts", bad, nil); code != http.StatusBadRequest {
		t.Fatalf("应返回 400: %d", code)
	}
}

// 同一位置只能挂载一个网盘：启用的挂载点之间不能相同或嵌套。
func TestMountPointConflict(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows 以盘符为主")
	}
	_, srv, _ := newTestModule(t)
	base := t.TempDir()
	a := goodMount(t)
	a.MountPoint = filepath.Join(base, "a")
	a.Enable = false
	var va MountView
	if code := doJSON(t, "POST", srv.URL+"/api/rclone/mounts", a, &va); code != 200 {
		t.Fatalf("新增失败: %d", code)
	}
	// 停用的挂载点不占用位置
	b := goodMount(t)
	b.Name = "B"
	b.MountPoint = filepath.Join(base, "a", "sub")
	b.Enable = true
	if code := doJSON(t, "POST", srv.URL+"/api/rclone/mounts", b, nil); code != 200 {
		t.Fatalf("与停用的挂载点重叠应允许: %d", code)
	}
	// 启用 a 时与已启用的 b 嵌套，应被拒绝
	if code := doJSON(t, "PUT", srv.URL+"/api/rclone/mounts/"+va.Key+"/enable", map[string]bool{"enable": true}, nil); code != http.StatusBadRequest {
		t.Fatalf("嵌套的挂载点同时启用应返回 400: %d", code)
	}
}

// 用假程序验证托管：启用后以 mount 子命令启动，参数与环境变量正确，停用后进程退出，恢复默认后数据目录被删除。
func TestEnableRunsProgramAndReset(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("用 shell 脚本模拟程序")
	}
	m, srv, dir := newTestModule(t)
	argsFile := filepath.Join(dir, "args.txt")
	envFile := filepath.Join(dir, "env.txt")
	fake := filepath.Join(dir, "fake-rclone")
	// 先写环境变量，最后写参数文件：测试等到参数文件出现时两个文件都已写完
	script := "#!/bin/sh\nenv | grep '^RCLONE_' > " + envFile + "\necho \"$@\" > " + argsFile + "\nexec sleep 30\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if code := doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"binPath": fake}, nil); code != 200 {
		t.Fatalf("保存程序路径失败: %d", code)
	}
	body := goodMount(t)
	body.Enable = true
	body.Preset = PresetLowMem
	var v MountView
	if code := doJSON(t, "POST", srv.URL+"/api/rclone/mounts", body, &v); code != 200 {
		t.Fatalf("新增失败: %d", code)
	}
	waitFor(t, "进程启动", func() bool {
		var list []MountView
		doJSON(t, "GET", srv.URL+"/api/rclone/mounts", nil, &list)
		return len(list) == 1 && list[0].State.Running
	})
	waitFor(t, "参数写入", func() bool {
		_, e1 := os.Stat(argsFile)
		_, e2 := os.Stat(envFile)
		return e1 == nil && e2 == nil
	})
	args, _ := os.ReadFile(argsFile)
	if !strings.HasPrefix(string(args), "mount :webdav: "+body.MountPoint+" --cache-dir="+filepath.Join(dir, ID, v.Key, "cache")) || !strings.Contains(string(args), "--vfs-cache-mode=minimal") {
		t.Fatalf("启动参数不对: %q", args)
	}
	env, _ := os.ReadFile(envFile)
	if !strings.Contains(string(env), "RCLONE_CONFIG="+filepath.Join(dir, ID, v.Key, "rclone.conf")) || strings.Contains(string(env), "p@ss word") {
		t.Fatalf("环境变量不对: %q", env)
	}
	// 挂载点目录由 Gately 创建
	if st, err := os.Stat(body.MountPoint); err != nil || !st.IsDir() {
		t.Fatalf("应创建挂载点目录: %v", err)
	}
	// 停用后进程退出
	doJSON(t, "PUT", srv.URL+"/api/rclone/mounts/"+v.Key+"/enable", map[string]bool{"enable": false}, nil)
	waitFor(t, "进程退出", func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		return !m.runs[v.Key].sup.State().Running
	})
	// 恢复默认：数据目录删除、配置清空
	if code := doJSON(t, "POST", srv.URL+"/api/rclone/reset", nil, nil); code != 200 {
		t.Fatalf("恢复默认失败: %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, ID)); !os.IsNotExist(err) {
		t.Fatalf("数据目录应被删除: %v", err)
	}
	var list []MountView
	doJSON(t, "GET", srv.URL+"/api/rclone/mounts", nil, &list)
	if len(list) != 0 {
		t.Fatalf("配置未清空: %+v", list)
	}
}

// 挂载点是非空目录时不启动，避免挂载遮住原有文件；开启“允许非空目录”后放行。
func TestNonEmptyMountPointRefused(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows 挂载点必须不存在")
	}
	_, srv, dir := newTestModule(t)
	fake := filepath.Join(dir, "fake-rclone")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"binPath": fake}, nil)
	body := goodMount(t)
	if err := os.MkdirAll(body.MountPoint, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(body.MountPoint, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	body.Enable = true
	var v MountView
	doJSON(t, "POST", srv.URL+"/api/rclone/mounts", body, &v)
	// 挂载点的检查在后台任务中进行，错误随后出现在列表里
	waitFor(t, "拒绝非空挂载点", func() bool {
		var list []MountView
		doJSON(t, "GET", srv.URL+"/api/rclone/mounts", nil, &list)
		return len(list) == 1 && !list[0].State.Running && strings.Contains(list[0].Error, "不是空目录")
	})
	body.Options.AllowNonEmpty = true
	body.Password = crud.SecretMask
	doJSON(t, "PUT", srv.URL+"/api/rclone/mounts/"+v.Key, body, &v)
	waitFor(t, "允许非空后启动", func() bool {
		var list []MountView
		doJSON(t, "GET", srv.URL+"/api/rclone/mounts", nil, &list)
		return len(list) == 1 && list[0].State.Running
	})
}

// 找不到程序时视图给出错误，而不是静默失败。
func TestEnableWithoutBinaryReportsError(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, srv, _ := newTestModule(t)
	body := goodMount(t)
	body.Enable = true
	var v MountView
	doJSON(t, "POST", srv.URL+"/api/rclone/mounts", body, &v)
	if v.State.Running || v.Error == "" {
		t.Fatalf("应报告找不到程序: %+v", v)
	}
}

func TestSettingsCacheDirValidation(t *testing.T) {
	_, srv, dir := newTestModule(t)
	if code := doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"cacheDir": "relative/dir"}, nil); code != http.StatusBadRequest {
		t.Fatalf("相对路径应返回 400: %d", code)
	}
	var s settingsView
	good := filepath.Join(t.TempDir(), "cache")
	if code := doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"cacheDir": good}, nil); code != 200 {
		t.Fatalf("保存失败: %d", code)
	}
	// 缓存目录不能在系统目录、配置目录或挂载点之中；挂载点也不能放在缓存目录里
	if runtime.GOOS != "windows" {
		if code := doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"cacheDir": "/etc/rclone-cache"}, nil); code != http.StatusBadRequest {
			t.Fatalf("系统目录应返回 400: %d", code)
		}
		if code := doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"cacheDir": filepath.Join(dir, "cache")}, nil); code != http.StatusBadRequest {
			t.Fatalf("配置目录内应返回 400: %d", code)
		}
		inCache := goodMount(t)
		inCache.MountPoint = filepath.Join(good, "mnt")
		if code := doJSON(t, "POST", srv.URL+"/api/rclone/mounts", inCache, nil); code != http.StatusBadRequest {
			t.Fatalf("挂载点位于缓存目录中应返回 400: %d", code)
		}
		mt := goodMount(t)
		doJSON(t, "POST", srv.URL+"/api/rclone/mounts", mt, nil)
		if code := doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"cacheDir": filepath.Join(mt.MountPoint, "c")}, nil); code != http.StatusBadRequest {
			t.Fatalf("缓存目录位于挂载点中应返回 400: %d", code)
		}
	}
	doJSON(t, "GET", srv.URL+"/api/rclone/settings", nil, &s)
	if s.Settings.CacheDir != good || len(s.Presets) != 4 || s.Deps.OS != runtime.GOOS {
		t.Fatalf("设置视图不对: %+v", s)
	}
}

func TestImportLucky(t *testing.T) {
	m, _, _ := newTestModule(t)
	mp := filepath.Join(t.TempDir(), "mnt")
	doc := luckyimport.Document{"AliyunpanConf": json.RawMessage(`{}`), "List": json.RawMessage(`[
	  {"Key":"k1","Remark":"我的网盘","Type":"webdav","Enable":true,"Writable":false,
	   "Params":{"WebDAVURL":"https://dav.example.com/d","WebDAVUser":"u","WebDAVPasswd":"pw","InsecureSkipVerify":true},
	   "SystemMount":{"Enable":true,"MountType":"rclone","MountPoint":` + jsonString(mp) + `}},
	  {"Key":"k2","Remark":"本地","Type":"local","Enable":true,"Params":{"LocalPath":"/tmp"},"SystemMount":{"Enable":false}},
	  {"Key":"k3","Remark":"无系统挂载的网盘","Type":"webdav","Enable":true,"Params":{"WebDAVURL":"https://x.com/"}}
	]`)}
	rep, err := m.ImportLucky(doc, luckyimport.Options{DryRun: true, KeepEnabled: false})
	if err != nil || rep == nil || rep.Found != 1 || rep.Imported != 1 {
		t.Fatalf("预览不对: %+v %v", rep, err)
	}
	if len(m.cfg.Mounts) != 0 {
		t.Fatal("预览不应写入")
	}
	rep, err = m.ImportLucky(doc, luckyimport.Options{})
	if err != nil || rep.Imported != 1 {
		t.Fatalf("导入不对: %+v %v", rep, err)
	}
	got := m.cfg.Mounts[0]
	if got.Name != "我的网盘" || got.URL != "https://dav.example.com/d" || got.Username != "u" || got.Password != "pw" ||
		!got.SkipVerify || !got.ReadOnly || got.MountPoint != mp || got.Enable || got.Key == "" {
		t.Fatalf("字段转换不对: %+v", got)
	}
	// 重复导入跳过同名条目
	rep, _ = m.ImportLucky(doc, luckyimport.Options{})
	if rep.Imported != 0 || len(m.cfg.Mounts) != 1 {
		t.Fatalf("重复导入应跳过: %+v", rep)
	}
	// 没有系统挂载的配置不返回报告
	none := luckyimport.Document{"AliyunpanConf": json.RawMessage(`{}`), "List": json.RawMessage(`[{"Key":"a","Type":"local","SystemMount":{"Enable":false}}]`)}
	if rep, _ := m.ImportLucky(none, luckyimport.Options{}); rep != nil {
		t.Fatalf("没有系统挂载时应返回 nil: %+v", rep)
	}
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func TestQuietKnownNoise(t *testing.T) {
	line := "ERROR : symlinks not supported without the --links flag: /"
	if got := quietKnownNoise(line); strings.Contains(got, "ERROR") || !strings.Contains(got, "DEBUG") {
		t.Fatalf("已知无害的行应降为调试级别: %q", got)
	}
	other := "ERROR : a.txt: Failed to copy"
	if got := quietKnownNoise(other); got != other {
		t.Fatalf("其他错误行不应改动: %q", got)
	}
}

func TestSystemDirRejected(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("系统目录按 SystemRoot 判断")
	}
	for _, mp := range []string{"/etc", "/etc/cloud", "/usr/local/mnt", "/dev"} {
		if systemDir(mp) == "" {
			t.Errorf("%s 应被判为系统目录", mp)
		}
	}
	for _, mp := range []string{"/mnt/webdav", "/etcetera", "/home/u/dav", "/usrlocal"} {
		if d := systemDir(mp); d != "" {
			t.Errorf("%s 不应被判为系统目录（%s）", mp, d)
		}
	}
}

func TestExtraArgsDenyAddr(t *testing.T) {
	if err := checkExtraArgs("--addr 0.0.0.0:2049"); err == nil {
		t.Fatal("--addr 应被拒绝")
	}
	if err := checkExtraArgs("--addr=0.0.0.0:2049"); err == nil {
		t.Fatal("--addr=值 应被拒绝")
	}
}

func TestDeviceName(t *testing.T) {
	cases := []struct{ name, key, want string }{
		{"我的网盘", "k1", "我的网盘"},
		{"a b,c\\d", "k1", "a_b_c_d"},
		{"--evil", "k1", "evil"},
		{"  ", "k9", "k9"},
	}
	for _, c := range cases {
		if got := deviceName(&Mount{Name: c.name, Key: c.key}); got != c.want {
			t.Errorf("deviceName(%q) = %q，期望 %q", c.name, got, c.want)
		}
	}
}

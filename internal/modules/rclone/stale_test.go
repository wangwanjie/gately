package rclone

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/luckyimport"
)

// blockPaths 把对指定路径的 stat、列目录、重叠与配置目录检查替换为一直阻塞的桩，模拟失联的挂载点；
// 返回各桩被调用的次数。测试结束时放行全部阻塞的调用并恢复原函数。
func blockPaths(t *testing.T, paths ...string) *atomic.Int64 {
	t.Helper()
	release := make(chan struct{})
	var calls atomic.Int64
	hit := func(p string) bool {
		for _, b := range paths {
			if p == b || strings.HasPrefix(p, b+string(filepath.Separator)) {
				return true
			}
		}
		return false
	}
	oldStat, oldRead, oldOverlap, oldWhole, oldTimeout := osStat, osReadDir, overlapFn, checkWholeDirFn, fsTimeout
	osStat = func(p string) (os.FileInfo, error) {
		if hit(p) {
			calls.Add(1)
			<-release
		}
		return oldStat(p)
	}
	osReadDir = func(p string) ([]os.DirEntry, error) {
		if hit(p) {
			calls.Add(1)
			<-release
		}
		return oldRead(p)
	}
	overlapFn = func(a, b string) bool {
		if hit(a) || hit(b) {
			calls.Add(1)
			<-release
		}
		return oldOverlap(a, b)
	}
	checkWholeDirFn = func(p string) error {
		if hit(p) {
			calls.Add(1)
			<-release
		}
		return oldWhole(p)
	}
	fsTimeout = 100 * time.Millisecond
	t.Cleanup(func() {
		close(release)
		osStat, osReadDir, overlapFn, checkWholeDirFn, fsTimeout = oldStat, oldRead, oldOverlap, oldWhole, oldTimeout
	})
	return &calls
}

// within 要求 fn 在 d 内返回。
func within(t *testing.T, d time.Duration, what string, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s 被阻塞超过 %s", what, d)
	}
}

// 同一路径上一次 stat 还没返回时不再派发新的调用：失联挂载点每轮询一次泄漏一个线程的问题不再出现。
func TestFsDoSingleFlight(t *testing.T) {
	dir := t.TempDir()
	calls := blockPaths(t, dir)
	for i := 0; i < 5; i++ {
		if _, err := statTimeout(dir); !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatalf("第 %d 次应超时: %v", i, err)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("挂起期间只应派发 1 次 stat，实际 %d 次", got)
	}
	// 不同路径各自派发
	other := t.TempDir()
	if _, err := statTimeout(other); err != nil {
		t.Fatalf("其他路径不受影响: %v", err)
	}
	// 失联的挂载点被判为 Stale
	if st := checkMount(dir); runtime.GOOS != "windows" && !st.Stale {
		t.Fatalf("超时应判为失联: %+v", st)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("checkMount 也应复用在途的调用，实际 %d 次", got)
	}
}

// 失联挂载点下：新增、编辑、启停、列表、概览、恢复默认与模块停止都不阻塞。
func TestStaleMountDoesNotBlock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("用 shell 脚本模拟程序")
	}
	m, srv, dir := newTestModule(t)
	fake := filepath.Join(dir, "fake-rclone")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"binPath": fake}, nil)
	stale := goodMount(t)
	stale.Enable = true
	var vs MountView
	if code := doJSON(t, "POST", srv.URL+"/api/rclone/mounts", stale, &vs); code != 200 {
		t.Fatalf("新增失败: %d", code)
	}
	waitFor(t, "进程启动", func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		return m.runs[vs.Key].sup.State().Running
	})
	// 挂载点失联：之后对它的一切文件系统访问都卡住
	blockPaths(t, stale.MountPoint)
	const limit = 3 * time.Second
	other := goodMount(t)
	other.Name = "另一个"
	other.Enable = true
	var vo MountView
	within(t, limit, "新增挂载点（与失联挂载点比较冲突）", func() {
		if code := doJSON(t, "POST", srv.URL+"/api/rclone/mounts", other, &vo); code != 200 {
			t.Errorf("新增失败: %d", code)
		}
	})
	edit := vs.Mount
	edit.ReadOnly = true
	within(t, limit, "编辑失联的挂载点", func() {
		if code := doJSON(t, "PUT", srv.URL+"/api/rclone/mounts/"+vs.Key, edit, nil); code != 200 {
			t.Errorf("编辑失败: %d", code)
		}
	})
	within(t, limit, "列表", func() { doJSON(t, "GET", srv.URL+"/api/rclone/mounts", nil, nil) })
	within(t, limit, "概览", func() { m.Summary() })
	within(t, limit, "停用", func() {
		doJSON(t, "PUT", srv.URL+"/api/rclone/mounts/"+vs.Key+"/enable", map[string]bool{"enable": false}, nil)
	})
	within(t, limit, "启用", func() {
		doJSON(t, "PUT", srv.URL+"/api/rclone/mounts/"+vs.Key+"/enable", map[string]bool{"enable": true}, nil)
	})
	// 失联的挂载点启动失败并给出原因，不会一直停在挂载中
	waitFor(t, "失联挂载点报错", func() bool {
		var list []MountView
		doJSON(t, "GET", srv.URL+"/api/rclone/mounts", nil, &list)
		for _, v := range list {
			if v.Key == vs.Key {
				return v.Error != "" && !v.State.Running
			}
		}
		return false
	})
	within(t, limit+stopGrace, "模块停止", func() { _ = m.Stop() })
}

// 停止旧进程要等它写完缓存（最长 stopGrace），期间模块锁不被占用；重启全部挂载点时等待时间不叠加。
func TestStopGraceOutsideLock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("用 shell 脚本模拟程序")
	}
	old := stopGrace
	stopGrace = 2 * time.Second
	t.Cleanup(func() { stopGrace = old })
	m, srv, dir := newTestModule(t)
	// 忽略 SIGTERM 的程序：停止时要等满 stopGrace 才被强制结束
	fake := filepath.Join(dir, "fake-rclone")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\ntrap '' TERM\nwhile :; do sleep 1; done\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"binPath": fake}, nil)
	var keys []string
	for i := 0; i < 3; i++ {
		body := goodMount(t)
		body.Name = "m" + string(rune('a'+i))
		body.Enable = true
		var v MountView
		doJSON(t, "POST", srv.URL+"/api/rclone/mounts", body, &v)
		keys = append(keys, v.Key)
	}
	running := func() int {
		m.mu.Lock()
		defer m.mu.Unlock()
		n := 0
		for _, k := range keys {
			if rt := m.runs[k]; rt != nil && rt.sup.State().Running {
				n++
			}
		}
		return n
	}
	waitFor(t, "三个进程启动", func() bool { return running() == 3 })
	// 保存设置会重启全部挂载点：接口立即返回，期间列表与概览照常响应
	within(t, time.Second, "保存设置", func() {
		doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"binPath": fake}, nil)
	})
	within(t, 500*time.Millisecond, "停止期间的列表", func() { doJSON(t, "GET", srv.URL+"/api/rclone/mounts", nil, nil) })
	within(t, 500*time.Millisecond, "停止期间的概览", func() { m.Summary() })
	// 三个挂载点并行停止，约 stopGrace 后全部重新运行，而不是 3×stopGrace
	start := time.Now()
	waitForTimeout(t, 3*stopGrace, "全部重新启动", func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		for _, k := range keys {
			if rt := m.runs[k]; rt == nil || !rt.sup.State().Running || rt.sup.State().PID == 0 {
				return false
			}
		}
		return true
	})
	if d := time.Since(start); d > 2*stopGrace {
		t.Fatalf("重启耗时 %s，等待时间被叠加", d)
	}
}

// 只改名称、备注、分组时不重新挂载；改影响启动的字段时重新挂载。
func TestCosmeticEditKeepsMount(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("用 shell 脚本模拟程序")
	}
	m, srv, dir := newTestModule(t)
	fake := filepath.Join(dir, "fake-rclone")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	doJSON(t, "PUT", srv.URL+"/api/rclone/settings", map[string]string{"binPath": fake}, nil)
	body := goodMount(t)
	body.Enable = true
	var v MountView
	doJSON(t, "POST", srv.URL+"/api/rclone/mounts", body, &v)
	pid := func() int {
		m.mu.Lock()
		defer m.mu.Unlock()
		return m.runs[v.Key].sup.State().PID
	}
	waitFor(t, "进程启动", func() bool { return pid() > 0 })
	first := pid()
	edit := v.Mount
	edit.Name, edit.Remark, edit.Group = "新名称", "新备注", "新分组"
	if code := doJSON(t, "PUT", srv.URL+"/api/rclone/mounts/"+v.Key, edit, nil); code != 200 {
		t.Fatalf("修改失败: %d", code)
	}
	time.Sleep(300 * time.Millisecond)
	if got := pid(); got != first {
		t.Fatalf("只改名称备注不应重新挂载: %d -> %d", first, got)
	}
	edit.ReadOnly = true
	doJSON(t, "PUT", srv.URL+"/api/rclone/mounts/"+v.Key, edit, nil)
	waitFor(t, "改只读后重新挂载", func() bool { p := pid(); return p > 0 && p != first })
	// 手动重启即使配置不变也重新挂载
	second := pid()
	doJSON(t, "POST", srv.URL+"/api/rclone/mounts/"+v.Key+"/restart", nil, nil)
	waitFor(t, "手动重启", func() bool { p := pid(); return p > 0 && p != second })
}

// 失联的挂载点只有确认是 rclone 自己的文件系统才卸载：别的网络盘暂时无响应、Docker 传入的目录出错时不动。
func TestCleanLeftoverOnlyUnmountsRclone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows 上 WinFsp 自动卸载")
	}
	dir := t.TempDir()
	blockPaths(t, dir)
	var unmounted []string
	var mu sync.Mutex
	oldIs, oldUn := isRcloneMountFn, unmountFn
	t.Cleanup(func() { isRcloneMountFn, unmountFn = oldIs, oldUn })
	unmountFn = func(p string) error {
		mu.Lock()
		defer mu.Unlock()
		unmounted = append(unmounted, p)
		return nil
	}
	isRcloneMountFn = func(string) bool { return false }
	m, _, _ := newTestModule(t)
	cleanLeftover(dir, m.logs.Logger(ID))
	if len(unmounted) != 0 {
		t.Fatalf("非 rclone 的失联挂载不应卸载: %v", unmounted)
	}
	isRcloneMountFn = func(string) bool { return true }
	cleanLeftover(dir, m.logs.Logger(ID))
	if len(unmounted) != 1 || unmounted[0] != dir {
		t.Fatalf("rclone 的失联挂载应卸载: %v", unmounted)
	}
}

// Windows 的“*”每次分配一个空闲盘符，多个“*”可以同时启用；同一盘符与嵌套目录冲突。
func TestMountPointsConflict(t *testing.T) {
	if mountPointsConflict("*", "*") {
		t.Fatal("两个 * 不应冲突")
	}
	if !mountPointsConflict("X:", "X:") {
		t.Fatal("同一盘符应冲突")
	}
	if runtime.GOOS != "windows" {
		base := t.TempDir()
		if !mountPointsConflict(filepath.Join(base, "a"), filepath.Join(base, "a", "b")) {
			t.Fatal("嵌套目录应冲突")
		}
		if mountPointsConflict(filepath.Join(base, "a"), filepath.Join(base, "ab")) {
			t.Fatal("同前缀的兄弟目录不应冲突")
		}
		// 失联挂载点上解析路径超时时按路径文本比较
		blockPaths(t, filepath.Join(base, "s"))
		if !mountPointsConflict(filepath.Join(base, "s"), filepath.Join(base, "s", "x")) {
			t.Fatal("超时后仍应按文本判断嵌套")
		}
	}
}

// 一次导入中两个条目挂到同一位置时，只有第一个保持启用。
func TestImportLuckySameMountPoint(t *testing.T) {
	m, _, _ := newTestModule(t)
	mp := filepath.Join(t.TempDir(), "mnt")
	item := func(key, name string) string {
		return `{"Key":"` + key + `","Remark":"` + name + `","Type":"webdav","Enable":true,"Writable":true,
		  "Params":{"WebDAVURL":"https://dav.example.com/d"},
		  "SystemMount":{"Enable":true,"MountType":"rclone","MountPoint":` + jsonString(mp) + `}}`
	}
	doc := luckyimport.Document{"AliyunpanConf": json.RawMessage(`{}`), "List": json.RawMessage(`[` + item("k1", "甲") + `,` + item("k2", "乙") + `]`)}
	rep, err := m.ImportLucky(doc, luckyimport.Options{DryRun: true, KeepEnabled: true})
	if err != nil || rep.Imported != 2 {
		t.Fatalf("导入不对: %+v %v", rep, err)
	}
	if !strings.Contains(strings.Join(rep.Warnings, "\n"), "乙") {
		t.Fatalf("第二个条目应提示重叠: %v", rep.Warnings)
	}
	rep, _ = m.ImportLucky(doc, luckyimport.Options{KeepEnabled: true})
	enabled := 0
	m.mu.Lock()
	for _, mt := range m.cfg.Mounts {
		if mt.Enable {
			enabled++
		}
	}
	m.mu.Unlock()
	if enabled != 1 {
		t.Fatalf("同一挂载点只应启用一个，实际 %d 个", enabled)
	}
}

// 额外参数中开放网络服务、读写任意文件、执行命令或泄露认证信息的选项一律拒绝。
func TestExtraArgsDenyList(t *testing.T) {
	bad := []string{
		"--rc", "--rc-addr=:5572", "--RC-NO-AUTH", "--addr 0.0.0.0:2049", "--addr=0.0.0.0:2049", "--metrics-addr=:9000",
		"--cpuprofile /etc/cron.d/x", "--memprofile=/root/x", "--sudo", "--temp-dir /tmp/x", "--nfs-cache-dir=/x",
		"--ca-cert /etc/shadow", "--client-cert=/x", "--client-key /x", "--dump auth", "--dump-headers", "--dump-bodies",
		"--log-file=/tmp/x", "--config /etc/rclone.conf", "--password-command id", "--exclude-from /etc/shadow",
		"--files-from=/x", "--cache-dir=/x", "--webdav-pass x", "--bearer-token-command id",
	}
	for _, a := range bad {
		if err := checkExtraArgs(a); err == nil {
			t.Errorf("%s: 应被拒绝", a)
		}
	}
	good := []string{"--vfs-fast-fingerprint", "--transfers 2", `--header "X-A: b"`, "--no-modtime", "--vfs-read-wait=20ms", "--log-level DEBUG"}
	for _, a := range good {
		if err := checkExtraArgs(a); err != nil {
			t.Errorf("%s: 不应被拒绝: %v", a, err)
		}
	}
}

// 挂载点不能是系统目录或位于其中，也不能是 .ssh 等会被当作公钥、开机启动项读取的目录。
func TestMountPointSystemDirs(t *testing.T) {
	if runtime.GOOS == "windows" {
		for _, mp := range []string{`C:\Windows\x`, `C:\Program Files\rclone`, `C:\Users\a\AppData\Roaming\Microsoft\Windows\Start Menu\Programs\Startup\x`} {
			mt := goodMount(t)
			mt.MountPoint = mp
			if err := mt.Validate(); err == nil {
				t.Errorf("%s: 应被拒绝", mp)
			}
		}
		return
	}
	bad := []string{"/etc", "/etc/cron.d", "/usr/local/bin", "/bin/x", "/lib/systemd", "/boot", "/proc/x", "/sys/x", "/dev/shm",
		"/var/spool/cron/crontabs", "/root/.ssh", "/home/alice/.ssh"}
	if runtime.GOOS == "darwin" {
		bad = append(bad, "/Library/LaunchDaemons", "/Users/a/Library/LaunchAgents")
	}
	for _, mp := range bad {
		mt := goodMount(t)
		mt.MountPoint = mp
		err := mt.Validate()
		if err == nil || !strings.Contains(err.Error(), "系统目录") {
			t.Errorf("%s: 应以系统目录拒绝: %v", mp, err)
		}
	}
	for _, mp := range []string{"/mnt/cloud", "/media/dav", "/srv/cloud", "/home/alice/cloud", "/var/mnt/x"} {
		mt := goodMount(t)
		mt.MountPoint = mp
		if err := mt.Validate(); err != nil {
			t.Errorf("%s: 不应被拒绝: %v", mp, err)
		}
	}
	// 经符号链接指向系统目录同样拒绝
	link := filepath.Join(t.TempDir(), "etc-link")
	if err := os.Symlink("/etc", link); err == nil {
		mt := goodMount(t)
		mt.MountPoint = filepath.Join(link, "sub")
		if err := mt.Validate(); err == nil {
			t.Error("经符号链接指向 /etc 应被拒绝")
		}
	}
}

var _ = http.StatusOK

// 视图的 nfs 字段给出挂载方式：只读身份查看时 command 按命令脱敏，界面靠它区分 NFS 与 FUSE。
func TestViewNFSField(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows 不支持 NFS")
	}
	_, srv, _ := newTestModule(t)
	body := goodMount(t)
	body.MountMode = ModeNFS
	var v MountView
	doJSON(t, "POST", srv.URL+"/api/rclone/mounts", body, &v)
	if !v.NFS || v.Command != "nfsmount" {
		t.Fatalf("NFS 方式应标记 nfs: %+v", v)
	}
	fuse := goodMount(t)
	fuse.Name = "fuse"
	fuse.MountMode = ModeFuse
	doJSON(t, "POST", srv.URL+"/api/rclone/mounts", fuse, &v)
	if v.NFS || v.Command != "mount" {
		t.Fatalf("FUSE 方式不应标记 nfs: %+v", v)
	}
}

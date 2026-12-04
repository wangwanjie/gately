// Package rclone 托管 rclone：把远端 WebDAV 网盘挂载为本机的磁盘或目录。
// 界面中维护挂载点（远端地址、账号、挂载位置与常用参数预设），Gately 生成命令行并守护 rclone 进程，
// 启用、停用与删除时自动挂载和卸载，程序本身可以在线安装与更新。
//
// Linux 与 FreeBSD 通过 FUSE 挂载，Windows 通过 WinFsp，macOS 默认使用不依赖第三方驱动的 NFS 方式。
package rclone

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/binstall"
	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/fsperm"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/outbound"
	"github.com/wangwanjie/gately/internal/proc"
)

// ID 是模块标识。
const ID = "rclone"

// stopGrace 是停止 rclone 时等待它退出的时间。
const stopGrace = 30 * time.Second

// binName 是可执行文件名（Windows 下查找与安装时自动加 .exe）。
const binName = "rclone"

// Settings 是模块级配置。
type Settings struct {
	// BinPath 为空时依次在配置目录 bin 与 PATH 下查找 rclone
	BinPath string `json:"binPath"`
	// CacheDir 为 VFS 缓存的根目录，留空使用配置目录下的 rclone；每个挂载点在其中使用以 key 命名的独立子目录。
	// 路由器等闪存很小的设备应指向外接磁盘
	CacheDir string `json:"cacheDir"`
}

type fileConfig struct {
	Settings Settings `json:"settings"`
	// Install 为在线安装设置
	Install binstall.Config `json:"install"`
	Mounts  []Mount         `json:"mounts"`
}

// mountRuntime 是挂载点的运行时信息。
type mountRuntime struct {
	sup *proc.Supervisor
	err string
	// mountPoint 记录启动时使用的挂载点，配置改路径后仍能卸载旧挂载
	mountPoint string
	// state 为后台轮询得到的挂载状态，界面读取它而不是现场检查，避免失联的挂载点卡住请求
	state mountState
}

// Module 是 rclone 模块。
type Module struct {
	mu       sync.Mutex
	store    *config.Store
	logs     *logbuf.Buffer
	cfg      fileConfig
	runs     map[string]*mountRuntime
	started  bool
	stopPoll chan struct{}
	// version 缓存已探测的程序版本
	version     string
	versionPath string
	client      func() *http.Client
	install     *binstall.Installer
}

// New 创建模块。
func New() *Module {
	return &Module{
		runs:   map[string]*mountRuntime{},
		client: func() *http.Client { return outbound.DefaultClient() },
	}
}

// ID 实现 module.Module。
func (m *Module) ID() string { return ID }

// Title 实现 module.Module。
func (m *Module) Title() string { return "rclone 挂载" }

// SetHTTPClient 实现 module.HTTPClientAware。
func (m *Module) SetHTTPClient(fn func() *http.Client) {
	if fn != nil {
		m.client = fn
	}
}

// Init 实现 module.Module。
func (m *Module) Init(env module.Env) error {
	m.store, m.logs = env.Store, env.Logs
	m.install = m.newInstaller()
	if _, err := m.store.Load(ID, &m.cfg); err != nil {
		return err
	}
	// 加载后补全留空参数的默认值；只改内存，不回写文件
	for i := range m.cfg.Mounts {
		m.cfg.Mounts[i].fillDefaults()
	}
	return nil
}

// Start 实现 module.Module。
func (m *Module) Start(context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.started = true
	for i := range m.cfg.Mounts {
		m.applyLocked(m.cfg.Mounts[i].Key)
	}
	m.stopPoll = make(chan struct{})
	go m.pollMounts(m.stopPoll)
	return nil
}

// Stop 实现 module.Module。
func (m *Module) Stop() error {
	m.mu.Lock()
	m.started = false
	runs := m.runs
	m.runs = map[string]*mountRuntime{}
	if m.stopPoll != nil {
		close(m.stopPoll)
		m.stopPoll = nil
	}
	m.mu.Unlock()
	// Gately 退出前卸载全部挂载点，不留下失联的目录；各挂载点同时停止，总等待时间不叠加
	var wg sync.WaitGroup
	for _, rt := range runs {
		wg.Add(1)
		go func(rt *mountRuntime) {
			defer wg.Done()
			stopRuntime(rt, m.logs.Logger(ID))
		}(rt)
	}
	wg.Wait()
	return nil
}

func (m *Module) saveLocked() error { return m.store.Save(ID, m.cfg) }

func (m *Module) find(key string) *Mount {
	for i := range m.cfg.Mounts {
		if m.cfg.Mounts[i].Key == key {
			return &m.cfg.Mounts[i]
		}
	}
	return nil
}

// resolveBin 查找可执行文件：优先使用配置的路径，其次是在线安装到配置目录 bin 下的程序，最后才是 PATH。
func (m *Module) resolveBin() (string, error) {
	return proc.Resolve(m.cfg.Settings.BinPath, m.store.Dir(), binName)
}

// dataDir 返回挂载点的数据目录，保存空的 rclone 配置文件与默认位置的缓存。
func (m *Module) dataDir(key string) string {
	return filepath.Join(m.store.Dir(), ID, key)
}

// cacheDir 返回挂载点的 VFS 缓存目录。
func (m *Module) cacheDir(key string) string {
	if root := m.cfg.Settings.CacheDir; root != "" {
		return filepath.Join(root, key)
	}
	return filepath.Join(m.dataDir(key), "cache")
}

// conflictLocked 返回与 mt 同时启用时会冲突的另一个挂载点的名称，没有冲突返回空串。
// 同一位置只能挂载一个网盘，嵌套的挂载点也会互相遮盖。
func (m *Module) conflictLocked(mt *Mount) string {
	for i := range m.cfg.Mounts {
		o := &m.cfg.Mounts[i]
		if o.Key == mt.Key || !o.Enable {
			continue
		}
		if sameMountPoint(o.MountPoint, mt.MountPoint) || (!isDriveLike(mt.MountPoint) && !isDriveLike(o.MountPoint) && fsperm.Overlap(o.MountPoint, mt.MountPoint)) {
			return o.Name
		}
	}
	return ""
}

// isDriveLike 判断挂载点是否是 Windows 盘符（X: 或 *）。
func isDriveLike(mp string) bool {
	return mp == "*" || driveRe.MatchString(mp)
}

// stopRuntime 停止进程并确保挂载点已卸载。
func stopRuntime(rt *mountRuntime, log *logbuf.Logger) {
	rt.sup.Stop()
	if rt.mountPoint == "" {
		return
	}
	cleanLeftover(rt.mountPoint, log)
}

// cleanLeftover 卸载挂载点上遗留的 rclone 挂载（失联的、或 rclone 被强制结束后仍挂着的），其他文件系统不动。
func cleanLeftover(mp string, log *logbuf.Logger) {
	if isDriveLike(mp) {
		return
	}
	st := checkMount(mp)
	if !st.Stale && !(st.Mounted && isRcloneMount(mp)) {
		return
	}
	if err := unmount(mp); err != nil {
		log.Warnf("卸载 %s 失败: %v", mp, err)
		return
	}
	log.Infof("已卸载 %s", mp)
}

// applyLocked 按配置启停指定挂载点；调用方持有 mu。
func (m *Module) applyLocked(key string) {
	mt := m.find(key)
	if mt == nil {
		m.dropLocked(key)
		return
	}
	rt := m.runs[key]
	if rt == nil {
		rt = &mountRuntime{sup: proc.New(m.logs.Logger(mt.Name))}
		m.runs[key] = rt
	}
	stopRuntime(rt, m.logs.Logger(mt.Name))
	rt.err = ""
	rt.state = mountState{}
	if !m.started || !mt.Enable {
		rt.mountPoint = ""
		return
	}
	log := m.logs.Logger(mt.Name)
	fail := func(format string, args ...any) {
		rt.err = fmt.Sprintf(format, args...)
		log.Errorf("%s", rt.err)
	}
	if other := m.conflictLocked(mt); other != "" {
		fail("挂载点与已启用的「%s」重叠", other)
		return
	}
	bin, err := m.resolveBin()
	if err != nil {
		fail("%v", err)
		return
	}
	deps := depsProvider()
	cmd := mt.subcommand(deps)
	if cmd == "mount" && len(deps.Missing) > 0 {
		fail("缺少挂载依赖：%s，安装后重新启用", strings.Join(deps.Missing, "、"))
		return
	}
	if err := prepareMountPoint(mt, log); err != nil {
		fail("%v", err)
		return
	}
	dir := m.dataDir(key)
	if err := fsperm.MkdirAll(dir, 0o700); err != nil {
		fail("创建数据目录失败: %v", err)
		return
	}
	// 配置文件留空：参数全部经命令行与环境变量传入，rclone 不会读取用户自己的 rclone.conf
	conf := filepath.Join(dir, "rclone.conf")
	if _, err := os.Stat(conf); err != nil {
		if err := fsperm.WriteFile(conf, nil, 0o600); err != nil {
			fail("写入配置文件失败: %v", err)
			return
		}
	}
	cache := m.cacheDir(key)
	if err := fsperm.MkdirAll(cache, 0o700); err != nil {
		fail("创建缓存目录失败: %v", err)
		return
	}
	args, err := mt.args(deps, cache)
	if err != nil {
		fail("%v", err)
		return
	}
	env, err := mt.env(conf)
	if err != nil {
		fail("%v", err)
		return
	}
	rt.mountPoint = mt.MountPoint
	// 名称可能被修改，重建托管器以使用新的日志来源
	rt.sup = proc.New(log)
	mp := mt.MountPoint
	rt.sup.Start(proc.Spec{
		Path: bin, Args: args, Env: env, Dir: dir, Module: ID, Name: mt.Name,
		// 收到终止信号后 rclone 先卸载，再把缓存中待上传的内容传完，给它足够的时间
		StopGrace: stopGrace,
		// 每次启动前（含异常退出后的重启）清掉遗留的失联挂载，否则新进程会因挂载点不可用而反复失败
		Before: func() { cleanLeftover(mp, log) },
		// Windows 的资源管理器与 WinFsp 会探测根目录是否为符号链接，rclone 为此输出一条 ERROR，实际无影响，降为调试级别
		LogLine: quietKnownNoise,
	})
}

// prepareMountPoint 为挂载做准备：Linux、macOS 上创建不存在的目录，并确认挂载点可用。
// Windows 的盘符与不存在的目录由 rclone 自己处理。
func prepareMountPoint(mt *Mount, log *logbuf.Logger) error {
	if isDriveLike(mt.MountPoint) || runtime.GOOS == "windows" {
		return nil
	}
	// 失联或遗留的 rclone 挂载先卸载
	cleanLeftover(mt.MountPoint, log)
	// 容器里用 bind 挂载传入的目录本身就是挂载点，此时需要开启“允许非空目录”才会继续
	if st := checkMount(mt.MountPoint); st.Mounted && !mt.merged().AllowNonEmpty {
		return fmt.Errorf("挂载点 %s 已被其他文件系统占用（Docker 中通过 bind 挂载传入的目录请在高级参数中开启“允许非空目录”）", mt.MountPoint)
	}
	fi, err := os.Stat(mt.MountPoint)
	switch {
	case err == nil && !fi.IsDir():
		return fmt.Errorf("挂载点 %s 不是目录", mt.MountPoint)
	case err != nil && !os.IsNotExist(err):
		return fmt.Errorf("无法访问挂载点 %s: %v", mt.MountPoint, err)
	case err != nil:
		if err := os.MkdirAll(mt.MountPoint, 0o755); err != nil {
			return fmt.Errorf("创建挂载点 %s 失败: %v", mt.MountPoint, err)
		}
		return nil
	}
	// 目录已存在时要求为空：挂载会遮住目录里原有的文件，rclone 默认也拒绝
	if !mt.merged().AllowNonEmpty {
		if entries, err := os.ReadDir(mt.MountPoint); err == nil && len(entries) > 0 {
			return fmt.Errorf("挂载点 %s 不是空目录，请换一个空目录，或在高级参数中开启“允许非空目录”", mt.MountPoint)
		}
	}
	return nil
}

// pollMounts 周期性刷新各挂载点的状态，界面读取缓存结果。
func (m *Module) pollMounts(stop chan struct{}) {
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
		}
		m.mu.Lock()
		type target struct{ key, mp string }
		var targets []target
		for key, rt := range m.runs {
			if rt.mountPoint != "" && rt.sup.State().Running {
				targets = append(targets, target{key, rt.mountPoint})
			}
		}
		m.mu.Unlock()
		// 检查可能阻塞（失联的挂载点），在锁外进行
		states := make(map[string]mountState, len(targets))
		for _, tg := range targets {
			states[tg.key] = checkMount(tg.mp)
		}
		m.mu.Lock()
		for key, st := range states {
			if rt := m.runs[key]; rt != nil {
				rt.state = st
			}
		}
		m.mu.Unlock()
	}
}

// dropLocked 停止并移除挂载点的运行时；调用方持有 mu。
func (m *Module) dropLocked(key string) {
	if rt := m.runs[key]; rt != nil {
		stopRuntime(rt, m.logs.Logger(ID))
		delete(m.runs, key)
	}
}

// removeLocked 停止并卸载挂载点，删除其数据目录与缓存。
func (m *Module) removeLocked(key string) {
	m.dropLocked(key)
	if key == "" || strings.ContainsAny(key, `/\.`) {
		return
	}
	for _, dir := range []string{m.dataDir(key), m.cacheDir(key)} {
		if err := os.RemoveAll(dir); err != nil {
			m.logs.Logger(ID).Warnf("删除数据目录失败: %v", err)
		}
	}
}

// restartAllLocked 重启全部已启用的挂载点，用于更换可执行文件之后。
func (m *Module) restartAllLocked() {
	for i := range m.cfg.Mounts {
		if m.cfg.Mounts[i].Enable {
			m.applyLocked(m.cfg.Mounts[i].Key)
		}
	}
}

// MountView 是界面展示的挂载点。
type MountView struct {
	Mount
	State proc.State `json:"state"`
	Error string     `json:"error"`
	// Mounted 为 true 表示挂载点上已有文件系统；Stale 表示挂载点失联需要重新挂载
	Mounted bool `json:"mounted"`
	Stale   bool `json:"stale"`
	// Command 为实际使用的 rclone 子命令（mount 或 nfsmount）
	Command string `json:"command"`
}

func (m *Module) viewLocked(mt *Mount) MountView {
	v := MountView{Mount: *mt}
	v.Password = crud.Mask(v.Password)
	v.Command = mt.subcommand(checkDepsCached())
	if rt := m.runs[mt.Key]; rt != nil {
		v.State = rt.sup.State()
		v.Error = rt.err
		if v.Error == "" {
			v.Error = v.State.Error
		}
		v.Mounted, v.Stale = rt.state.Mounted, rt.state.Stale
	}
	return v
}

// settingsView 是 GET /settings 的返回内容。
type settingsView struct {
	Settings Settings `json:"settings"`
	// Binary 为实际使用的可执行文件路径，Version 为探测到的版本
	Binary  string `json:"binary"`
	Version string `json:"version"`
	// InstallPath 为“下载安装”写入的位置
	InstallPath string `json:"installPath"`
	// DefaultCacheDir 为未设置缓存根目录时使用的位置
	DefaultCacheDir string `json:"defaultCacheDir"`
	Error           string `json:"error"`
	// Deps 为当前系统的挂载依赖，Presets 为各预设对应的参数
	Deps    Deps               `json:"deps"`
	Presets map[string]Options `json:"presets"`
}

// settingsView 返回设置与程序信息。探测版本要执行外部程序（最长数秒），在锁外进行。
func (m *Module) settingsView() settingsView {
	m.mu.Lock()
	out := settingsView{
		Settings: m.cfg.Settings, InstallPath: m.install.MainPath(),
		DefaultCacheDir: filepath.Join(m.store.Dir(), ID, "<key>", "cache"),
		Deps:            depsProvider(), Presets: PresetValues(),
	}
	bin, err := m.resolveBin()
	if err != nil {
		m.mu.Unlock()
		out.Error = err.Error()
		return out
	}
	cached := m.versionPath == bin
	version := m.version
	m.mu.Unlock()
	if !cached {
		version = proc.Version(bin, "version")
		version = strings.TrimPrefix(strings.TrimPrefix(version, "rclone "), "v")
		m.mu.Lock()
		m.versionPath, m.version = bin, version
		m.mu.Unlock()
	}
	out.Binary, out.Version = bin, version
	return out
}

// Routes 实现 module.Module。
func (m *Module) Routes(r module.Router) {
	mounts := &crud.Collection[Mount]{
		Mu:       &m.mu,
		Items:    &m.cfg.Mounts,
		Save:     m.saveLocked,
		Key:      func(i *Mount) *string { return &i.Key },
		Enabled:  func(i *Mount) *bool { return &i.Enable },
		Group:    func(i *Mount) *string { return &i.Group },
		Validate: func(i *Mount) error { return i.Validate() },
		Check: func(i *Mount) error {
			if other := m.conflictLocked(i); i.Enable && other != "" {
				return fmt.Errorf("挂载点与已启用的「%s」重叠", other)
			}
			return nil
		},
		CheckEnable: func(i *Mount) error {
			if other := m.conflictLocked(i); other != "" {
				return fmt.Errorf("挂载点与已启用的「%s」重叠", other)
			}
			return nil
		},
		Merge:   func(old, updated *Mount) { crud.KeepSecret(old.Password, &updated.Password) },
		Copy:    func(src, dst *Mount) { crud.KeepSecret(src.Password, &dst.Password) },
		View:    func(i *Mount) any { return m.viewLocked(i) },
		Secrets: func(i *Mount) map[string]string { return map[string]string{"password": i.Password} },
		Changed: m.applyLocked,
		Removed: m.removeLocked,
	}
	mounts.Register(r, "/mounts")
	r.HandleFunc("POST /mounts/{key}/restart", func(w http.ResponseWriter, req *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		key := req.PathValue("key")
		if m.find(key) == nil {
			httpx.Error(w, http.StatusNotFound, "挂载点不存在")
			return
		}
		m.applyLocked(key)
		httpx.OK(w, map[string]bool{"ok": true})
	})
	r.HandleFunc("GET /settings", func(w http.ResponseWriter, req *http.Request) {
		httpx.OK(w, m.settingsView())
	})
	r.HandleFunc("PUT /settings", func(w http.ResponseWriter, req *http.Request) {
		var s Settings
		if err := httpx.ReadJSON(req, &s); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
		s.BinPath = strings.TrimSpace(s.BinPath)
		s.CacheDir = strings.TrimSpace(s.CacheDir)
		if s.CacheDir != "" {
			if !filepath.IsAbs(s.CacheDir) {
				httpx.Error(w, http.StatusBadRequest, "缓存目录必须是绝对路径")
				return
			}
			s.CacheDir = filepath.Clean(s.CacheDir)
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		old := m.cfg.Settings
		m.cfg.Settings = s
		if err := m.saveLocked(); err != nil {
			m.cfg.Settings = old
			httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
			return
		}
		// 程序路径或缓存目录变化后重启全部已启用的挂载点
		m.versionPath = ""
		m.restartAllLocked()
		httpx.OK(w, map[string]bool{"ok": true})
	})
	m.install.Register(r)
	r.HandleFunc("POST /reset", func(w http.ResponseWriter, req *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		if err := m.resetLocked(); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "%v", err)
			return
		}
		httpx.OK(w, map[string]bool{"ok": true})
	})
}

// resetLocked 恢复默认配置：停止并卸载全部挂载点，删除它们的数据目录与缓存，清空程序路径与安装设置。
// 远端网盘中的文件与安装的程序不受影响。调用方持有 mu。
func (m *Module) resetLocked() error {
	old := m.cfg
	m.cfg = fileConfig{}
	if err := m.saveLocked(); err != nil {
		m.cfg = old
		return fmt.Errorf("保存失败: %v", err)
	}
	for key := range m.runs {
		m.dropLocked(key)
	}
	m.versionPath = ""
	// 缓存目录按旧配置计算，需要在清空前删除
	for _, mt := range old.Mounts {
		if mt.Key == "" || strings.ContainsAny(mt.Key, `/\.`) {
			continue
		}
		if root := old.Settings.CacheDir; root != "" {
			_ = os.RemoveAll(filepath.Join(root, mt.Key))
		}
	}
	if err := os.RemoveAll(filepath.Join(m.store.Dir(), ID)); err != nil {
		return fmt.Errorf("删除挂载点数据失败: %v", err)
	}
	m.logs.Logger(ID).Infof("已恢复默认配置")
	return nil
}

// Summary 实现 module.Summarizer。
func (m *Module) Summary() []module.SummaryItem {
	m.mu.Lock()
	defer m.mu.Unlock()
	enabled, mounted, failed := 0, 0, 0
	for i := range m.cfg.Mounts {
		mt := &m.cfg.Mounts[i]
		if !mt.Enable {
			continue
		}
		enabled++
		if rt := m.runs[mt.Key]; rt != nil {
			if rt.sup.State().Running && (rt.state.Mounted || isDriveLike(mt.MountPoint)) {
				mounted++
			} else if rt.err != "" || rt.sup.State().Error != "" {
				failed++
			}
		}
	}
	level := "ok"
	if failed > 0 {
		level = "error"
	} else if mounted < enabled {
		level = "warn"
	}
	return []module.SummaryItem{{Label: "已挂载", Value: fmt.Sprintf("%d / %d", mounted, enabled), Level: level}}
}

// quietKnownNoise 把 rclone 已知无害的错误行改为调试级别，避免日志里反复出现误导性的错误。
func quietKnownNoise(line string) string {
	if strings.Contains(line, "symlinks not supported without the --links flag") {
		return strings.Replace(line, "ERROR", "DEBUG", 1)
	}
	return line
}

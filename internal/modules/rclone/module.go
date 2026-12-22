// Package rclone 托管 rclone：把远端 WebDAV 网盘挂载为本机的磁盘或目录。
// 界面中维护挂载点（远端地址、账号、挂载位置与常用参数预设），Gately 生成命令行并守护 rclone 进程，
// 启用、停用与删除时自动挂载和卸载，程序本身可以在线安装与更新。
//
// Linux 与 FreeBSD 通过 FUSE 挂载，Windows 通过 WinFsp，macOS 默认使用不依赖第三方驱动的 NFS 方式。
package rclone

import (
	"context"
	"encoding/json"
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

// stopGrace 是停止 rclone 时等待它退出的时间；测试中缩短。
var stopGrace = 30 * time.Second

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
	// gen 在每次重新应用配置时加一，后台任务据此判断自己是否已被更新的配置取代
	gen uint64
	// last 为最近一次后台任务的完成信号：新任务等它结束再开始，同一挂载点的停止、清理与启动按提交顺序进行
	last chan struct{}
	// sig 为最近一次应用的启动参数摘要，只改名称、备注、分组时摘要不变，不重新挂载
	sig string
}

// applyJob 是在模块锁之外执行的启停任务。停止 rclone 要等它写完缓存（最长 stopGrace），
// 清理与检查挂载点可能碰到失联的文件系统，这些都不能占着模块锁，否则列表、概览与 Gately 退出都会被卡住。
type applyJob struct {
	key string
	rt  *mountRuntime
	gen uint64
	log *logbuf.Logger
	// oldSup 与 oldMP 为要停止的旧进程与它使用的挂载点
	oldSup *proc.Supervisor
	oldMP  string
	// mt 与 spec 非空时在清理之后准备挂载点并启动新进程
	mt   *Mount
	spec *proc.Spec
	// dirs 为启动前要创建的目录（数据目录与缓存目录），conf 为要确保存在的空配置文件
	dirs []string
	conf string
	// remove 为停止之后要删除的目录（删除挂载点时的数据目录与缓存）
	remove []string
	prev   chan struct{}
	done   chan struct{}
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
	var waits []chan struct{}
	for key := range m.runs {
		waits = append(waits, m.dropLocked(key, nil))
	}
	if m.stopPoll != nil {
		close(m.stopPoll)
		m.stopPoll = nil
	}
	m.mu.Unlock()
	// Gately 退出前卸载全部挂载点，不留下失联的目录；各挂载点的任务并行执行，总等待时间不叠加，
	// 并设上限：卸载命令卡住时也不能让 Gately 无法退出
	waitAll(waits, stopGrace+30*time.Second)
	return nil
}

// waitAll 等待全部任务结束，最多等 timeout。
func waitAll(waits []chan struct{}, timeout time.Duration) bool {
	deadline := time.After(timeout)
	for _, ch := range waits {
		select {
		case <-ch:
		case <-deadline:
			return false
		}
	}
	return true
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
		if mountPointsConflict(o.MountPoint, mt.MountPoint) {
			return o.Name
		}
	}
	return ""
}

// 以下函数在测试中替换：overlapFn 与 checkWholeDirFn 换成会阻塞的桩模拟失联的挂载点，
// isRcloneMountFn 与 unmountFn 用于确认不会卸载别的文件系统。
var (
	overlapFn       = fsperm.Overlap
	checkWholeDirFn = fsperm.CheckWholeDir
	isRcloneMountFn = isRcloneMount
	unmountFn       = unmount
)

// mountPointsConflict 判断两个挂载点能否同时启用：相同或嵌套即冲突。
// Windows 的“*”每次自动分配一个空闲盘符，多个“*”互不冲突。
func mountPointsConflict(a, b string) bool {
	if a == "*" || b == "*" {
		return false
	}
	if sameMountPoint(a, b) {
		return true
	}
	if isDriveLike(a) || isDriveLike(b) {
		return false
	}
	// 失联的挂载点上解析路径会阻塞，overlapTimeout 超时后改按路径文本比较
	return overlapTimeout(a, b)
}

// isDriveLike 判断挂载点是否是 Windows 盘符（X: 或 *）。
func isDriveLike(mp string) bool {
	return mp == "*" || driveRe.MatchString(mp)
}

// cleanLeftover 卸载挂载点上遗留的 rclone 挂载（失联的、或 rclone 被强制结束后仍挂着的），其他文件系统不动。
func cleanLeftover(mp string, log *logbuf.Logger) {
	if isDriveLike(mp) {
		return
	}
	st := checkMount(mp)
	// 失联（stat 超时、EIO 等）也可能是别的网络文件系统暂时无响应，或 Docker 传入的目录底层出错，
	// 都要确认挂载的是 rclone 自己的文件系统才卸载
	if !(st.Stale || st.Mounted) || !isRcloneMountFn(mp) {
		return
	}
	if err := unmountFn(mp); err != nil {
		log.Warnf("卸载 %s 失败: %v", mp, err)
		return
	}
	log.Infof("已卸载 %s", mp)
}

// applyLocked 按配置启停指定挂载点；调用方持有 mu。只改名称、备注、分组等不影响启动的字段时不重新挂载。
func (m *Module) applyLocked(key string) {
	m.applyKeyLocked(key, false)
}

// applyKeyLocked 按配置启停指定挂载点；force 为 true 时即使启动参数不变也重新挂载（手动重启、更换程序之后）。
// 能立即判断的错误（冲突、找不到程序、缺少依赖、参数错误）在锁内给出；停止旧进程、卸载、准备挂载点与启动
// 在后台任务中进行，不占模块锁。调用方持有 mu。
func (m *Module) applyKeyLocked(key string, force bool) {
	mt := m.find(key)
	if mt == nil {
		m.dropLocked(key, nil)
		return
	}
	rt := m.runs[key]
	sig := m.signatureLocked(mt)
	if rt != nil && !force && rt.sig == sig && rt.err == "" && rt.sup.State().Error == "" {
		return
	}
	if rt == nil {
		rt = &mountRuntime{sup: proc.New(m.logs.Logger(mt.Name).With(logbuf.Fields{logbuf.FieldObj: mt.Key}))}
		m.runs[key] = rt
	}
	log := m.logs.Logger(mt.Name).With(logbuf.Fields{logbuf.FieldObj: mt.Key})
	job := &applyJob{key: key, rt: rt, log: log, oldSup: rt.sup, oldMP: rt.mountPoint}
	rt.gen++
	job.gen = rt.gen
	rt.sig = sig
	rt.err = ""
	rt.state = mountState{}
	rt.mountPoint = ""
	// 新的托管器在后台任务确认可以启动时才 Start；名称可能被修改，用新的日志来源
	rt.sup = proc.New(log)
	defer m.scheduleLocked(job)
	if !m.started || !mt.Enable {
		return
	}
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
	dir := m.dataDir(key)
	// 配置文件留空：参数全部经命令行与环境变量传入，rclone 不会读取用户自己的 rclone.conf
	conf := filepath.Join(dir, "rclone.conf")
	cache := m.cacheDir(key)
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
	cp := *mt
	mp := mt.MountPoint
	job.mt, job.dirs, job.conf = &cp, []string{dir, cache}, conf
	job.spec = &proc.Spec{
		Path: bin, Args: args, Env: env, Dir: dir, Module: ID, Name: mt.Name,
		// 收到终止信号后 rclone 先卸载，再把缓存中待上传的内容传完，给它足够的时间
		StopGrace: stopGrace,
		// 每次启动前（含异常退出后的重启）清掉遗留的失联挂载，否则新进程会因挂载点不可用而反复失败
		Before: func() { cleanLeftover(mp, log) },
		// Windows 的资源管理器与 WinFsp 会探测根目录是否为符号链接，rclone 为此输出一条 ERROR，实际无影响，降为调试级别
		LogLine: quietKnownNoise,
	}
}

// signatureLocked 返回影响挂载进程的配置摘要：挂载点自身除名称、备注、分组之外的字段，以及程序路径、缓存目录与运行状态。
func (m *Module) signatureLocked(mt *Mount) string {
	cp := *mt
	cp.Name, cp.Remark, cp.Group = "", "", ""
	data, _ := json.Marshal(struct {
		Mount    Mount
		Settings Settings
		Started  bool
	}{cp, m.cfg.Settings, m.started})
	return string(data)
}

// scheduleLocked 把任务排在同一挂载点上一个任务之后，在后台执行；调用方持有 mu。
func (m *Module) scheduleLocked(job *applyJob) chan struct{} {
	job.prev, job.done = job.rt.last, make(chan struct{})
	job.rt.last = job.done
	go m.runJob(job)
	return job.done
}

// runJob 在锁外执行启停任务。
func (m *Module) runJob(job *applyJob) {
	defer close(job.done)
	if job.prev != nil {
		<-job.prev
	}
	if job.oldSup != nil {
		job.oldSup.Stop()
	}
	if job.oldMP != "" {
		cleanLeftover(job.oldMP, job.log)
	}
	for _, dir := range job.remove {
		if err := os.RemoveAll(dir); err != nil {
			job.log.Warnf("删除数据目录失败: %v", err)
		}
	}
	if job.spec == nil || !m.current(job) {
		return
	}
	fail := func(err error) {
		m.mu.Lock()
		defer m.mu.Unlock()
		if job.rt.gen == job.gen {
			job.rt.err = err.Error()
			job.log.Errorf("%s", job.rt.err)
		}
	}
	if err := prepareMountPoint(job.mt, job.log); err != nil {
		fail(err)
		return
	}
	for _, dir := range job.dirs {
		if err := fsperm.MkdirAll(dir, 0o700); err != nil {
			fail(fmt.Errorf("创建数据目录失败: %v", err))
			return
		}
	}
	if _, err := os.Stat(job.conf); err != nil {
		if err := fsperm.WriteFile(job.conf, nil, 0o600); err != nil {
			fail(fmt.Errorf("写入配置文件失败: %v", err))
			return
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	// 准备期间配置又被修改、挂载点被删除或模块已停止时放弃启动，由更新的任务处理
	if !m.started || job.rt.gen != job.gen || m.runs[job.key] != job.rt {
		return
	}
	job.rt.mountPoint = job.mt.MountPoint
	job.rt.sup.Start(*job.spec)
}

// current 判断任务是否仍对应挂载点的最新配置。
func (m *Module) current(job *applyJob) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.started && job.rt.gen == job.gen && m.runs[job.key] == job.rt
}

// prepareMountPoint 为挂载做准备：Linux、macOS 上创建不存在的目录，并确认挂载点可用。
// Windows 的盘符与不存在的目录由 rclone 自己处理。
func prepareMountPoint(mt *Mount, log *logbuf.Logger) error {
	if isDriveLike(mt.MountPoint) || runtime.GOOS == "windows" {
		return nil
	}
	// 失联或遗留的 rclone 挂载先卸载
	cleanLeftover(mt.MountPoint, log)
	// 以下检查都可能碰到失联的文件系统，统一带超时
	// 容器里用 bind 挂载传入的目录本身就是挂载点，此时需要开启“允许非空目录”才会继续
	if st := checkMount(mt.MountPoint); st.Mounted && !mt.merged().AllowNonEmpty {
		return fmt.Errorf("挂载点 %s 已被其他文件系统占用（Docker 中通过 bind 挂载传入的目录请在高级参数中开启“允许非空目录”）", mt.MountPoint)
	}
	fi, err := statTimeout(mt.MountPoint)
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
		entries, err := readDirTimeout(mt.MountPoint)
		if err != nil {
			return fmt.Errorf("无法读取挂载点 %s: %v", mt.MountPoint, err)
		}
		if len(entries) > 0 {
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

// dropLocked 停止并移除挂载点的运行时，remove 为停止后要删除的目录；返回后台任务的完成信号。调用方持有 mu。
func (m *Module) dropLocked(key string, remove []string) chan struct{} {
	rt := m.runs[key]
	if rt == nil {
		rt = &mountRuntime{}
	}
	delete(m.runs, key)
	rt.gen++
	job := &applyJob{key: key, rt: rt, gen: rt.gen, log: m.logs.Logger(ID), oldSup: rt.sup, oldMP: rt.mountPoint, remove: remove}
	rt.mountPoint = ""
	return m.scheduleLocked(job)
}

// removeLocked 停止并卸载挂载点，删除其数据目录与缓存。
func (m *Module) removeLocked(key string) {
	m.dropLocked(key, m.dataDirsLocked(key))
}

// dataDirsLocked 返回挂载点的数据目录与缓存目录；key 不合法时返回空，避免删到其他目录。
func (m *Module) dataDirsLocked(key string) []string {
	if key == "" || strings.ContainsAny(key, `/\.`) {
		return nil
	}
	return []string{m.dataDir(key), m.cacheDir(key)}
}

// restartAllLocked 重启全部已启用的挂载点，用于更换可执行文件之后。每个挂载点的停止与启动在各自的后台任务中进行，
// 等待时间不叠加，也不占模块锁。
func (m *Module) restartAllLocked() {
	for i := range m.cfg.Mounts {
		if m.cfg.Mounts[i].Enable {
			m.applyKeyLocked(m.cfg.Mounts[i].Key, true)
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
	// Command 为实际使用的 rclone 子命令（mount 或 nfsmount）。只读身份查看时整段字段名为 command 的值按命令脱敏，
	// 界面改看 NFS
	Command string `json:"command"`
	// NFS 为 true 表示经 nfsmount 挂载，false 为 FUSE（WinFsp）
	NFS bool `json:"nfs"`
}

func (m *Module) viewLocked(mt *Mount) MountView {
	v := MountView{Mount: *mt}
	v.Password = crud.Mask(v.Password)
	v.Command = mt.subcommand(checkDepsCached())
	v.NFS = v.Command == "nfsmount"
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
			if c := m.cfg.Settings.CacheDir; c != "" && !isDriveLike(i.MountPoint) && mountPointsConflict(c, i.MountPoint) {
				return fmt.Errorf("挂载点与缓存目录 %s 重叠", c)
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
		m.applyKeyLocked(key, true)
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
			// 缓存目录交给 rclone 直接读写：不能与配置目录重叠，也不能在系统目录中
			if err := checkWholeDirTimeout(s.CacheDir); err != nil {
				httpx.Error(w, http.StatusBadRequest, "%v", err)
				return
			}
			if dir := systemDir(s.CacheDir); dir != "" {
				httpx.Error(w, http.StatusBadRequest, "缓存目录不能位于系统目录 %s", dir)
				return
			}
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		// 缓存放在挂载点里会把缓存写回网盘，挂载点失联时缓存也随之不可用
		if s.CacheDir != "" {
			for i := range m.cfg.Mounts {
				if mp := m.cfg.Mounts[i].MountPoint; !isDriveLike(mp) && mountPointsConflict(mp, s.CacheDir) {
					httpx.Error(w, http.StatusBadRequest, "缓存目录不能与挂载点「%s」重叠", m.cfg.Mounts[i].Name)
					return
				}
			}
		}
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
		waits, err := m.resetLocked()
		m.mu.Unlock()
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "%v", err)
			return
		}
		// 在锁外等全部挂载点停止并删除数据，再清理模块目录中剩下的内容
		waitAll(waits, stopGrace+30*time.Second)
		m.mu.Lock()
		m.cleanDataDirLocked()
		m.mu.Unlock()
		m.logs.Logger(ID).Infof("已恢复默认配置")
		httpx.OK(w, map[string]bool{"ok": true})
	})
}

// resetLocked 恢复默认配置：停止并卸载全部挂载点，删除它们的数据目录与缓存，清空程序路径与安装设置。
// 远端网盘中的文件与安装的程序不受影响。停止与删除在后台任务中进行，返回各任务的完成信号。调用方持有 mu。
func (m *Module) resetLocked() ([]chan struct{}, error) {
	old := m.cfg
	m.cfg = fileConfig{}
	if err := m.saveLocked(); err != nil {
		m.cfg = old
		return nil, fmt.Errorf("保存失败: %v", err)
	}
	m.versionPath = ""
	// 缓存目录按旧配置计算，需要在清空前确定
	var waits []chan struct{}
	for _, mt := range old.Mounts {
		var dirs []string
		if mt.Key != "" && !strings.ContainsAny(mt.Key, `/\.`) {
			dirs = append(dirs, m.dataDir(mt.Key))
			if root := old.Settings.CacheDir; root != "" {
				dirs = append(dirs, filepath.Join(root, mt.Key))
			}
		}
		waits = append(waits, m.dropLocked(mt.Key, dirs))
	}
	for key := range m.runs {
		waits = append(waits, m.dropLocked(key, nil))
	}
	return waits, nil
}

// cleanDataDirLocked 删除模块数据目录中不属于当前任何挂载点的内容，目录为空时一并删除。调用方持有 mu。
func (m *Module) cleanDataDirLocked() {
	root := filepath.Join(m.store.Dir(), ID)
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, e := range entries {
		if m.find(e.Name()) != nil {
			continue
		}
		if err := os.RemoveAll(filepath.Join(root, e.Name())); err != nil {
			m.logs.Logger(ID).Warnf("删除挂载点数据失败: %v", err)
		}
	}
	_ = os.Remove(root)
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

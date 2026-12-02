// Package ntfy 托管 ntfy（binwiederhier/ntfy）自建推送服务：在界面中配置监听地址与管理员账号，
// 生成 server.yml 并守护 ntfy 进程；通知中心的 ntfy 渠道可直接使用本机服务。
package ntfy

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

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
const ID = "ntfy"

// binName 是可执行文件名（Windows 下查找与安装时自动加 .exe）。
const binName = "ntfy"

// Settings 是模块级配置。
type Settings struct {
	// BinPath 为空时依次在配置目录 bin 与 PATH 下查找 ntfy
	BinPath string `json:"binPath"`
}

type fileConfig struct {
	Settings Settings `json:"settings"`
	// Install 为在线安装设置
	Install binstall.Config `json:"install"`
	Server  Server          `json:"server"`
}

// Module 是 ntfy 模块。
type Module struct {
	mu      sync.Mutex
	store   *config.Store
	logs    *logbuf.Buffer
	cfg     fileConfig
	sup     *proc.Supervisor
	err     string
	started bool
	// version 缓存已探测的程序版本
	version     string
	versionPath string
	client      func() *http.Client
	install     *binstall.Installer
}

// New 创建模块。
func New() *Module {
	return &Module{client: func() *http.Client { return outbound.DefaultClient() }}
}

// ID 实现 module.Module。
func (m *Module) ID() string { return ID }

// Title 实现 module.Module。
func (m *Module) Title() string { return "ntfy" }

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
	m.sup = proc.New(m.logs.Logger("ntfy"))
	if _, err := m.store.Load(ID, &m.cfg); err != nil {
		return err
	}
	// 只改内存，不回写文件；缺失的密码与令牌在保存或启动时补齐
	m.cfg.Server.fillDefaults()
	return nil
}

// Start 实现 module.Module。
func (m *Module) Start(context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.started = true
	m.applyLocked()
	return nil
}

// Stop 实现 module.Module。
func (m *Module) Stop() error {
	m.mu.Lock()
	m.started = false
	sup := m.sup
	m.mu.Unlock()
	sup.Stop()
	return nil
}

func (m *Module) saveLocked() error { return m.store.Save(ID, m.cfg) }

// dataDir 返回 ntfy 的数据目录，保存生成的配置、用户库、消息缓存与附件。
func (m *Module) dataDir() string {
	return filepath.Join(m.store.Dir(), ID)
}

// resolveBin 查找可执行文件：优先使用配置的路径，其次是在线安装到配置目录 bin 下的程序，最后才是 PATH。
func (m *Module) resolveBin() (string, error) {
	return proc.Resolve(m.cfg.Settings.BinPath, m.store.Dir(), binName)
}

// writeConfig 把配置写入数据目录，返回配置文件路径。文件权限 0600，目录 0700。
func (m *Module) writeConfig() (string, error) {
	dir := m.dataDir()
	if err := fsperm.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	data, err := m.cfg.Server.Config(filepath.ToSlash(dir))
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "server.yml")
	tmp := path + ".tmp"
	if err := fsperm.WriteFile(tmp, data, 0o600); err != nil {
		return "", err
	}
	return path, os.Rename(tmp, path)
}

// applyLocked 按配置启停 ntfy；调用方持有 mu。
func (m *Module) applyLocked() {
	m.sup.Stop()
	m.err = ""
	srv := &m.cfg.Server
	if !m.started || !srv.Enable {
		return
	}
	log := m.logs.Logger("ntfy")
	bin, err := m.resolveBin()
	if err != nil {
		m.err = err.Error()
		log.Errorf("%v", err)
		return
	}
	// 配置里缺少管理员密码或令牌（手工编辑过配置文件）时补齐并保存，保证服务始终开启认证
	if srv.AdminPassword == "" || !validToken(srv.Token) {
		if err := srv.Validate(); err != nil {
			m.err = err.Error()
			log.Errorf("%v", err)
			return
		}
		if err := m.saveLocked(); err != nil {
			log.Warnf("保存自动生成的管理员密码失败: %v", err)
		}
	}
	cfgPath, err := m.writeConfig()
	if err != nil {
		m.err = "写入配置文件失败: " + err.Error()
		log.Errorf("%s", m.err)
		return
	}
	m.sup.Start(proc.Spec{Path: bin, Args: []string{"serve", "-c", cfgPath}, Dir: m.dataDir(), Module: ID, Name: "ntfy"})
}

// ServerView 是界面展示的服务配置与运行状态。
type ServerView struct {
	Server
	State proc.State `json:"state"`
	Error string     `json:"error"`
	// LocalURL 为 Gately 所在主机访问 ntfy 的地址，通知中心渠道使用
	LocalURL string `json:"localUrl"`
}

func (m *Module) viewLocked() ServerView {
	v := ServerView{Server: m.cfg.Server}
	v.AdminPassword = crud.Mask(v.AdminPassword)
	v.Token = crud.Mask(v.Token)
	v.State = m.sup.State()
	v.Error = m.err
	if v.Error == "" {
		v.Error = v.State.Error
	}
	host := v.ListenIP
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	v.LocalURL = "http://" + net.JoinHostPort(host, fmt.Sprint(v.Port))
	return v
}

// settingsView 是 GET /settings 的返回内容。
type settingsView struct {
	Settings Settings `json:"settings"`
	// Binary 为实际使用的可执行文件路径
	Binary string `json:"binary"`
	// Version 为探测到的版本
	Version string `json:"version"`
	// InstallPath 为“下载安装”写入的位置
	InstallPath string `json:"installPath"`
	Error       string `json:"error"`
}

// settingsView 返回设置与程序信息。探测版本要执行外部程序，在锁外进行，避免卡住的程序阻塞状态轮询。
func (m *Module) settingsView() settingsView {
	m.mu.Lock()
	out := settingsView{Settings: m.cfg.Settings, InstallPath: m.install.MainPath()}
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
		version, _ = installSpec().Probe(bin)
		m.mu.Lock()
		m.versionPath, m.version = bin, version
		m.mu.Unlock()
	}
	out.Binary, out.Version = bin, version
	return out
}

// Routes 实现 module.Module。
func (m *Module) Routes(r module.Router) {
	r.HandleFunc("GET /server", func(w http.ResponseWriter, req *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		httpx.OK(w, m.viewLocked())
	})
	module.DocOf(r, "GET /server", module.Doc{Summary: "读取 ntfy 服务配置与运行状态"})
	r.HandleFunc("PUT /server", func(w http.ResponseWriter, req *http.Request) {
		var s Server
		if err := httpx.ReadJSON(req, &s); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		old := m.cfg.Server
		// 密码为占位符时沿用旧值；令牌由 Gately 生成，始终沿用旧值
		crud.KeepSecret(old.AdminPassword, &s.AdminPassword)
		s.Token = old.Token
		if err := s.Validate(); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
		m.cfg.Server = s
		if err := m.saveLocked(); err != nil {
			m.cfg.Server = old
			httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
			return
		}
		m.applyLocked()
		httpx.OK(w, m.viewLocked())
	})
	module.DocOf(r, "PUT /server", module.Doc{Summary: "保存 ntfy 服务配置并按需启停", Req: Server{}})
	r.HandleFunc("GET /server/secrets", crud.SecretsHandler(&m.mu, func() map[string]string {
		return map[string]string{"adminPassword": m.cfg.Server.AdminPassword, "token": m.cfg.Server.Token}
	}))
	module.DocOf(r, "GET /server/secrets", module.Doc{Summary: "查看管理员密码与访问令牌明文", Resp: map[string]string{}})
	r.HandleFunc("POST /restart", func(w http.ResponseWriter, req *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.applyLocked()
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
		m.mu.Lock()
		defer m.mu.Unlock()
		old := m.cfg.Settings
		m.cfg.Settings = s
		if err := m.saveLocked(); err != nil {
			m.cfg.Settings = old
			httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
			return
		}
		m.versionPath = ""
		m.applyLocked()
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

// resetLocked 恢复默认配置：停止服务并删除数据目录（用户库、消息缓存、附件），清空程序路径与安装设置。
// 安装的程序不受影响。调用方持有 mu。
func (m *Module) resetLocked() error {
	old := m.cfg
	m.cfg = fileConfig{}
	m.cfg.Server.fillDefaults()
	if err := m.saveLocked(); err != nil {
		m.cfg = old
		return fmt.Errorf("保存失败: %v", err)
	}
	m.sup.Stop()
	m.err = ""
	m.versionPath = ""
	if err := os.RemoveAll(m.dataDir()); err != nil {
		return fmt.Errorf("删除 ntfy 数据失败: %v", err)
	}
	m.logs.Logger("ntfy").Infof("已恢复默认配置")
	return nil
}

// Summary 实现 module.Summarizer。
func (m *Module) Summary() []module.SummaryItem {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.cfg.Server.Enable {
		return []module.SummaryItem{{Label: "服务", Value: "未启用", Level: "ok"}}
	}
	if m.sup.State().Running {
		return []module.SummaryItem{{Label: "服务", Value: "运行中", Level: "ok"}}
	}
	return []module.SummaryItem{{Label: "服务", Value: "未运行", Level: "error"}}
}

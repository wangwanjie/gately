package app

import (
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/syslogfwd"
	"github.com/wangwanjie/gately/internal/sysstat"
)

// 临时调试日志的时长范围（分钟）：到期由服务端自动恢复，重启后不保留
const (
	debugDefaultMinutes = 30
	debugMaxMinutes     = 240
)

// 日志所在分区空间不足的提示阈值：剩余低于 5% 或 200 MB
const (
	lowDiskShare = 20
	lowDiskBytes = 200 << 20
)

// logDebug 管理各模块的临时调试日志：到期时间与定时器。键为模块 ID（system 为系统日志）
type logDebug struct {
	mu     sync.Mutex
	until  map[string]time.Time
	timers map[string]*time.Timer
}

// debugState 返回模块的临时调试到期时间，没有开启时为零值
func (a *App) debugState(id string) time.Time {
	a.logDebug.mu.Lock()
	defer a.logDebug.mu.Unlock()
	return a.logDebug.until[id]
}

// applyLogLevelTo 把生效级别应用到一个缓冲：开启了临时调试的模块保持 debug，其余按设置。
// 判断与设置级别都在 logDebug.mu 内完成，避免与同时结束调试的请求交错后停留在调试级别（之后没有定时器恢复）
func (a *App) applyLogLevelTo(id string, buf *logbuf.Buffer, s Settings) {
	level := effectiveLogLevel(s)
	a.logDebug.mu.Lock()
	defer a.logDebug.mu.Unlock()
	if t := a.logDebug.until[id]; !t.IsZero() && time.Now().Before(t) {
		buf.SetMinLevel(logbuf.LevelDebug)
		return
	}
	buf.SetMinLevel(level)
}

// startDebug 开启模块的临时调试日志，到期自动恢复为设置中的级别；重复开启时按新的时长重新计时。
// 登记到期时间与切换级别在同一把锁内完成，并发的开启、结束与到期不会让登记状态与实际级别不一致
func (a *App) startDebug(id string, buf *logbuf.Buffer, d time.Duration) time.Time {
	until := time.Now().Add(d)
	a.logDebug.mu.Lock()
	if a.logDebug.until == nil {
		a.logDebug.until = map[string]time.Time{}
		a.logDebug.timers = map[string]*time.Timer{}
	}
	if t := a.logDebug.timers[id]; t != nil {
		// 旧定时器可能已触发、正在等锁：它只结束与自己到期时间相同的那一次调试，见 endDebug
		t.Stop()
	}
	a.logDebug.until[id] = until
	a.logDebug.timers[id] = time.AfterFunc(d, func() { a.endDebug(id, buf, until, true) })
	buf.SetMinLevel(logbuf.LevelDebug)
	a.logDebug.mu.Unlock()
	buf.Logger("").Infof("已临时开启调试日志，至 %s 自动恢复", until.Local().Format("15:04:05"))
	return until
}

// stopDebug 结束临时调试日志并恢复设置中的级别；expired 表示到期自动结束
func (a *App) stopDebug(id string, buf *logbuf.Buffer, expired bool) {
	a.endDebug(id, buf, time.Time{}, expired)
}

// endDebug 结束临时调试日志并恢复设置中的级别。only 不为零值时只结束到期时间等于它的那一次调试：
// 到期定时器据此忽略已被重新开启（重新计时）的调试，避免旧定时器提前结束新的一次
func (a *App) endDebug(id string, buf *logbuf.Buffer, only time.Time, expired bool) {
	// 设置快照在加锁前取得，不在 logDebug.mu 内嵌套获取设置锁
	level := effectiveLogLevel(a.settingsSnapshot())
	a.logDebug.mu.Lock()
	cur, had := a.logDebug.until[id]
	if !only.IsZero() && (!had || !cur.Equal(only)) {
		a.logDebug.mu.Unlock()
		return
	}
	if t := a.logDebug.timers[id]; t != nil {
		t.Stop()
	}
	delete(a.logDebug.until, id)
	delete(a.logDebug.timers, id)
	buf.SetMinLevel(level)
	a.logDebug.mu.Unlock()
	if had {
		if expired {
			buf.Logger("").Infof("临时调试日志已到期，恢复为 %s 级别", level)
		} else {
			buf.Logger("").Infof("已结束临时调试日志，恢复为 %s 级别", level)
		}
	}
}

// debugView 是临时调试的状态：until 为到期时间（未开启时缺省），restore 为结束后恢复的级别
type debugView struct {
	Module  string     `json:"module"`
	Until   *time.Time `json:"until,omitempty"`
	Restore string     `json:"restore"`
	Level   string     `json:"level"`
}

func (a *App) debugViewOf(id string, buf *logbuf.Buffer) debugView {
	v := debugView{Module: id, Restore: effectiveLogLevel(a.settingsSnapshot()), Level: buf.StorageInfo().MinLevel}
	if t := a.debugState(id); !t.IsZero() {
		v.Until = &t
	}
	return v
}

// logDebugHandler 查看、开启或结束模块的临时调试日志：
//   - GET 返回状态；POST {"minutes": 30} 开启（1～240 分钟，默认 30），到期由服务端自动恢复，重启后不保留；
//   - DELETE 立即结束。修改日志设置时开启中的模块仍保持调试级别，到期后恢复为新设置的级别。
//
// 调试日志可能包含更多细节，内容照常按只读身份脱敏。
func (a *App) logDebugHandler(id string, buf *logbuf.Buffer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var req struct {
				Minutes int `json:"minutes"`
			}
			if r.ContentLength != 0 {
				if err := httpx.ReadJSON(r, &req); err != nil {
					httpx.Error(w, http.StatusBadRequest, "%v", err)
					return
				}
			}
			if req.Minutes == 0 {
				req.Minutes = debugDefaultMinutes
			}
			if req.Minutes < 1 || req.Minutes > debugMaxMinutes {
				httpx.Error(w, http.StatusBadRequest, "临时调试时长须在 1～%d 分钟之间", debugMaxMinutes)
				return
			}
			a.startDebug(id, buf, time.Duration(req.Minutes)*time.Minute)
		case http.MethodDelete:
			a.stopDebug(id, buf, false)
		}
		httpx.OK(w, a.debugViewOf(id, buf))
	}
}

// storageModule 是一个模块日志的存储状态
type storageModule struct {
	Module string `json:"module"`
	logbuf.StorageInfo
	// DebugUntil 为临时调试日志的到期时间，未开启时缺省
	DebugUntil *time.Time `json:"debugUntil,omitempty"`
}

type storageView struct {
	// Persist 为是否开启落盘，Dir 为日志目录，Level 为设置中的级别（各模块的实际级别见 modules[].minLevel）
	Persist bool   `json:"persist"`
	Dir     string `json:"dir"`
	Level   string `json:"level"`
	// LogLines 为每个模块在内存里保留的条数，FileMB 为普通日志单个文件的上限，AccessDays、AccessBytes 为访问日志归档的保留策略
	LogLines    int   `json:"logLines"`
	FileMB      int   `json:"fileMB"`
	AccessDays  int   `json:"accessDays"`
	AccessBytes int64 `json:"accessBytes"`
	// Disk 为日志所在分区的容量；LowDisk 为剩余空间不足（低于 5% 或 200 MB）
	Disk    *sysstat.Disk   `json:"disk,omitempty"`
	LowDisk bool            `json:"lowDisk"`
	Modules []storageModule `json:"modules"`
	// TotalBytes 为全部日志文件合计
	TotalBytes int64 `json:"totalBytes"`
	// Syslog 为转发到 syslog 服务器的状态，只在有系统日志读权限时返回
	Syslog *syslogfwd.Status `json:"syslog,omitempty"`
}

// handleLogStorage 返回运行日志的实际存储状态：是否落盘、日志目录与分区剩余空间、当前生效级别、
// 每个模块的内存条数、文件与大小、最早与最新的记录、归档与清理策略、写盘失败与临时调试。
// 读取文件信息，按需调用；只列出有读权限且已开启的模块。
func (a *App) handleLogStorage(w http.ResponseWriter, r *http.Request) {
	s := a.settingsSnapshot()
	dir := a.logDirPath(s)
	v := storageView{Persist: !s.DisableLogPersist, Dir: dir, Level: effectiveLogLevel(s), LogLines: s.LogLines, FileMB: s.LogFileMB,
		AccessDays: accessLogDays(s), AccessBytes: accessLogBytes(s, dir)}
	if v.FileMB <= 0 {
		v.FileMB = int(logbuf.DefaultFileBytes >> 20)
	}
	if d := sysstat.DiskUsage(dir); d != nil {
		v.Disk = d
		v.LowDisk = d.Free < lowDiskBytes || (d.Total > 0 && d.Free < d.Total/lowDiskShare)
	}
	add := func(id string, buf *logbuf.Buffer) {
		m := storageModule{Module: id, StorageInfo: buf.StorageInfo()}
		if t := a.debugState(id); !t.IsZero() {
			m.DebugUntil = &t
		}
		v.TotalBytes += m.TotalBytes
		v.Modules = append(v.Modules, m)
	}
	if auth.Allowed(r.Context(), "logs:read") {
		add("system", a.sysLogs)
		st := a.syslog.Status()
		v.Syslog = &st
	}
	for _, e := range a.modules {
		if e.enabled && auth.Allowed(r.Context(), e.mod.ID()+":read") {
			add(e.mod.ID(), e.logs)
		}
	}
	sort.SliceStable(v.Modules, func(i, j int) bool { return v.Modules[i].TotalBytes > v.Modules[j].TotalBytes })
	if v.Modules == nil {
		v.Modules = []storageModule{}
	}
	httpx.OK(w, v)
}

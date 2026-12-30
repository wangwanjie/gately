package app

import (
	"fmt"
	"net/http"
	"time"

	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/i18n"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/syslogfwd"
)

// syslogCloseWait 为退出或重启前等待 syslog 发完积压的最长时间
const syslogCloseWait = 2 * time.Second

// forwardLogs 开启或取消一个日志缓冲的 syslog 转发，id 为模块 ID，系统日志为 system。
func (a *App) forwardLogs(buf *logbuf.Buffer, id string, on bool) {
	if !on {
		buf.SetForward(nil)
		return
	}
	buf.SetForward(func(e *logbuf.Entry) {
		if !a.syslog.Wants(e.Level) {
			return
		}
		// 与标准错误输出的回显一样，按服务端语言转发
		source, msg := echoTranslate(e.Source, e.Message, e.Format, e.Args)
		a.syslog.Send(&syslogfwd.Record{Time: e.Time, Level: e.Level, Module: id, Source: source, Message: msg, Fields: e.Fields})
	})
}

// applySyslog 把 syslog 转发设置应用到系统日志与全部模块日志。
func (a *App) applySyslog(s Settings) {
	on := a.syslog.Configure(s.Syslog)
	a.forwardLogs(a.sysLogs, "system", on)
	for _, e := range a.modules {
		a.forwardLogs(e.logs, e.mod.ID(), on)
	}
}

// reportSyslogError 在发送失败时写一条系统日志，调用频率由 syslogfwd 限制。
func (a *App) reportSyslogError(server string, err error) {
	a.sysLogs.Add(logbuf.LevelWarn, "syslog", fmt.Sprintf("转发日志到 syslog 服务器 %s 失败，将自动重试: %v", server, err))
}

// handleSyslogTest 按请求体中（可以尚未保存）的设置发送一条测试日志。
func (a *App) handleSyslogTest(w http.ResponseWriter, r *http.Request) {
	var cfg syslogfwd.Config
	if err := httpx.ReadJSON(r, &cfg); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	cfg.Normalize()
	// 测试不要求已打开开关，但必须填写地址
	cfg.Enabled = true
	if err := cfg.Validate(); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if err := syslogfwd.Test(r.Context(), cfg, i18n.Tr(i18n.ServerLang(), "这是一条来自 Gately 的 syslog 测试日志")); err != nil {
		httpx.Error(w, http.StatusBadGateway, "发送失败: %v", err)
		return
	}
	httpx.OK(w, map[string]bool{"ok": true})
}

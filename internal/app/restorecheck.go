package app

// 恢复预检（管理体验第 5 阶段 5C）：上传备份后先说明恢复会新增、修改哪些配置文件与其中的对象，管理员确认后再恢复。
// 预检与恢复共用 prepareRestore 解析备份并按 keepAccount 处理账号相关文件，之后只读取当前配置做比对：
// 不写任何文件、不放弃待确认变更、不重启（restorecheck_test.go 断言配置目录在预检前后完全一致）。

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/wangwanjie/gately/internal/backup"
	"github.com/wangwanjie/gately/internal/explain"
	"github.com/wangwanjie/gately/internal/httpx"
)

// prepareRestore 读取上传的备份并解析出要写入的配置文件（文件名含 .json）。keepAccount=1 时去掉账号、令牌，
// 并让系统设置中的第三方登录保持当前值。出错时已写出错误响应并返回 false。不写入任何文件。
func (a *App) prepareRestore(w http.ResponseWriter, r *http.Request) (map[string][]byte, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		httpx.Error(w, http.StatusBadRequest, "读取上传文件失败: %v", err)
		return nil, false
	}
	fhs := r.MultipartForm.File["file"]
	if len(fhs) != 1 {
		httpx.Error(w, http.StatusBadRequest, "请上传一个备份文件")
		return nil, false
	}
	data, err := readUpload(fhs[0])
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return nil, false
	}
	restored, err := backup.Parse(data, r.FormValue("password"))
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, backup.ErrPasswordRequired) {
			status = http.StatusUnprocessableEntity
		}
		httpx.Error(w, status, "%v", err)
		return nil, false
	}
	// keepAccount=1：保留当前管理员账号，不用备份中的 account.json 覆盖（账号、密码、两步验证与只读账号均不变），
	// 适合把别处的备份迁到已改过密码的新实例。此时备份无需包含 account.json。
	keepAccount := r.FormValue("keepAccount") == "1"
	if keepAccount {
		delete(restored, accountName+".json")
		// 管理员凭据不止账号文件：API 令牌与系统设置中的第三方登录（允许登录管理界面的身份）同样保持当前值，
		// 否则恢复另一台实例的备份会让对方的令牌与第三方身份在本机生效
		delete(restored, "tokens.json")
		if b, ok := restored[settingsName+".json"]; ok {
			cur, _ := os.ReadFile(filepath.Join(a.opts.ConfigDir, settingsName+".json"))
			nb, err := keepAdminSettings(b, cur)
			if err != nil {
				httpx.Error(w, http.StatusBadRequest, "%s.json 格式错误: %v", settingsName, err)
				return nil, false
			}
			restored[settingsName+".json"] = nb
		}
		if len(restored) == 0 {
			httpx.Error(w, http.StatusBadRequest, "备份中没有可恢复的配置文件，不像是 Gately 的配置备份")
			return nil, false
		}
	} else if _, ok := restored[accountName+".json"]; !ok {
		httpx.Error(w, http.StatusBadRequest, "备份中缺少 %s.json，不像是 Gately 的配置备份", accountName)
		return nil, false
	}
	return restored, true
}

// restoreCheckResult 是恢复预检的结果。
type restoreCheckResult struct {
	// Files 为按配置名排序的文件变化：added 新增、modified 修改、unchanged 不变、kept 当前有而备份中没有（恢复时不改动）、invalid 备份中的文件不是合法 JSON
	Files   []explain.FileChange `json:"files"`
	Summary explain.Summary      `json:"summary"`
	// SessionsReset 为 true 表示会恢复账号文件，恢复后所有登录会话失效，需要用备份中的账号重新登录
	SessionsReset bool `json:"sessionsReset"`
	// Restart 为 true 表示恢复后会自动重启
	Restart bool `json:"restart"`
}

// handleRestoreCheck 处理 POST /api/system/restore/check：参数与恢复相同，只返回变化说明，不写入、不重启。
func (a *App) handleRestoreCheck(w http.ResponseWriter, r *http.Request) {
	restored, ok := a.prepareRestore(w, r)
	if !ok {
		return
	}
	httpx.OK(w, a.restoreCheck(restored))
}

// restoreCheck 把备份内容与当前配置比对。账号文件只说明是否变化，不列出内容。
func (a *App) restoreCheck(restored map[string][]byte) restoreCheckResult {
	next := map[string][]byte{}
	for name, b := range restored {
		next[strings.TrimSuffix(name, ".json")] = b
	}
	cur := map[string][]byte{}
	files, _ := filepath.Glob(filepath.Join(a.opts.ConfigDir, "*.json"))
	for _, f := range files {
		if b, err := os.ReadFile(f); err == nil {
			cur[strings.TrimSuffix(filepath.Base(f), ".json")] = b
		}
	}
	out := restoreCheckResult{Files: explain.DiffFiles(cur, next), Restart: true}
	for i := range out.Files {
		f := &out.Files[i]
		// 账号与令牌文件只说明是否变化，不列出其中的对象（只读账号名等）
		if f.Name == accountName || f.Name == "tokens" {
			f.Objects = nil
		}
	}
	_, out.SessionsReset = next[accountName]
	out.Summary = explain.Summarize(out.Files)
	return out
}

// handleHistoryChanges 处理 GET /api/history/{name}/{id}/changes：回滚到该历史版本会新增、修改、删除哪些对象。只读。
func (a *App) handleHistoryChanges(w http.ResponseWriter, r *http.Request) {
	name, id := r.PathValue("name"), r.PathValue("id")
	old, err := a.store.ReadVersion(name, id)
	if err != nil {
		a.historyError(w, err)
		return
	}
	cur, err := a.store.ReadRaw(name)
	if err != nil {
		a.historyError(w, err)
		return
	}
	files := explain.DiffFiles(map[string][]byte{name: cur}, map[string][]byte{name: old})
	httpx.OK(w, map[string]any{"file": files[0], "summary": explain.Summarize(files)})
}

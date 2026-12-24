package app

import (
	"net/http"
	"slices"
	"strings"

	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

// selfCheckName 是自检忽略列表的配置名（selfcheck.json）。
const selfCheckName = "selfcheck"

const (
	// maxIgnoredChecks 为忽略列表的上限，防止配置文件无限增长
	maxIgnoredChecks = 1000
	// maxIgnoreKeyLen 为单个检查项标识的长度上限：检查项编号加上最长 253 个字符的域名
	maxIgnoreKeyLen = 320
)

// ignorableChecks 列出允许忽略的检查项编号，标识的写法为“编号|…”；其余问题始终提示。
var ignorableChecks = []string{"ddns.mismatch"}

// selfCheckState 是自检的持久化状态。
type selfCheckState struct {
	// Ignored 为管理员忽略的检查项标识（module.CheckResult.Key）
	Ignored []string `json:"ignored"`
}

type selfCheckIgnoreRequest struct {
	// Key 为自检结果中的 key
	Key string `json:"key"`
	// Ignored 为 true 时忽略，为 false 时恢复提醒
	Ignored bool `json:"ignored"`
}

// validIgnoreKey 判断标识是否属于允许忽略的检查项。
func validIgnoreKey(key string) bool {
	if len(key) > maxIgnoreKeyLen || strings.ContainsFunc(key, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return false
	}
	id, rest, ok := strings.Cut(key, "|")
	return ok && rest != "" && slices.Contains(ignorableChecks, id)
}

// markIgnored 标出管理员已忽略的检查项。状态保持原样，由界面决定怎样展示。
func (a *App) markIgnored(rs []module.CheckResult) []module.CheckResult {
	a.selfCheckMu.Lock()
	defer a.selfCheckMu.Unlock()
	var st selfCheckState
	if _, err := a.store.Load(selfCheckName, &st); err != nil {
		// 读取失败时照常显示全部问题，不影响自检本身
		a.sysLogs.Add(logbuf.LevelWarn, "selfcheck", "读取自检忽略列表失败: "+err.Error())
		return rs
	}
	for i := range rs {
		rs[i].Ignored = rs[i].Key != "" && slices.Contains(st.Ignored, rs[i].Key)
	}
	return rs
}

// handleSelfCheckIgnore 忽略一个检查项或恢复提醒。
func (a *App) handleSelfCheckIgnore(w http.ResponseWriter, r *http.Request) {
	var req selfCheckIgnoreRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if !validIgnoreKey(req.Key) {
		httpx.Error(w, http.StatusBadRequest, "该检查项不能忽略")
		return
	}
	a.selfCheckMu.Lock()
	defer a.selfCheckMu.Unlock()
	var st selfCheckState
	if _, err := a.store.Load(selfCheckName, &st); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	i := slices.Index(st.Ignored, req.Key)
	switch {
	case req.Ignored == (i >= 0):
		// 已经是目标状态，不写配置文件
		httpx.OK(w, req)
		return
	case req.Ignored && len(st.Ignored) >= maxIgnoredChecks:
		httpx.Error(w, http.StatusBadRequest, "忽略的检查项过多")
		return
	case req.Ignored:
		st.Ignored = append(st.Ignored, req.Key)
	default:
		st.Ignored = slices.Delete(st.Ignored, i, i+1)
	}
	if err := a.store.Save(selfCheckName, st); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	httpx.OK(w, req)
}

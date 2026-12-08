package cron

import (
	"net/http"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/hooktest"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/script"
	"github.com/wangwanjie/gately/internal/webhook"
)

// handleTest 处理 POST /test：用对话框中（可以尚未保存的）任务配置执行一次，返回变量、请求与响应或命令输出。
// 测试执行不计入执行历史、不重试、不发失败通知，与「立即执行」（POST /tasks/{key}/run）区分开。
func (m *Module) handleTest(w http.ResponseWriter, r *http.Request) {
	var t Task
	if err := httpx.ReadJSON(r, &t); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	now := time.Now()
	res := hooktest.Result{}
	switch t.Type {
	case TypeHTTP:
		cfg := t.HTTP
		cfg.Enable = true
		if err := cfg.Validate(); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
		vars := map[string]string{"time": now.Format("2006-01-02 15:04:05"), "taskName": t.Name}
		res.Vars = hooktest.NewVars([]string{"taskName", "time"}, vars)
		trial := webhook.Try(r.Context(), cfg, vars)
		res.Webhook = &trial
	default:
		if strings.TrimSpace(t.Command) == "" {
			httpx.Error(w, http.StatusBadRequest, "命令为空")
			return
		}
		vars := map[string]string{"taskName": t.Name}
		res.Vars = hooktest.NewVars([]string{"taskName"}, vars)
		trial := script.Try(r.Context(), t.Command, vars)
		res.Script = &trial
	}
	httpx.OK(w, res)
}

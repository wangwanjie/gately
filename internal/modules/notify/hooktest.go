package notify

import (
	"net/http"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/hooktest"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/servername"
	"github.com/wangwanjie/gately/internal/webhook"
)

// webhookVarOrder 是 Webhook 渠道可用变量的展示顺序。
var webhookVarOrder = []string{"title", "message", "text", "server", "type", "source", "level", "time"}

// testMessage 返回测试通知的内容。
func (m *Module) testMessage(server string) Message {
	return NewMessage(events.Event{
		Type:    events.NotifyTest,
		Source:  "通知中心",
		Level:   events.LevelInfo,
		Title:   "测试通知",
		Message: "这是一条来自 Gately 的测试通知。",
		Time:    m.now(),
	}, server)
}

// testWebhookReq 是测试 Webhook 渠道的请求，取对话框中（可以尚未保存的）渠道代理与 Webhook 设置。
type testWebhookReq struct {
	Proxy   string         `json:"proxy"`
	Webhook webhook.Config `json:"webhook"`
}

// handleTestWebhook 处理 POST /channels/test-webhook：发送一条测试通知并返回请求与响应，
// 不写入推送记录、不补推，与列表上的「测试」（POST /channels/{key}/test）一样只发一次。
func (m *Module) handleTestWebhook(w http.ResponseWriter, r *http.Request) {
	var req testWebhookReq
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	// 与保存渠道时相同的校验：代理由渠道统一决定，Webhook 自身的代理字段不生效
	ch := Channel{Name: "test", Kind: KindWebhook, Proxy: req.Proxy, Webhook: req.Webhook}
	if err := ch.Validate(); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	m.mu.Lock()
	cfg := ch.Webhook
	cfg.Enable = true
	cfg.Proxy = effectiveProxy(ch, m.cfg.Settings)
	m.mu.Unlock()
	vars := m.testMessage(servername.Get()).vars()
	res := hooktest.Result{Vars: hooktest.NewVars(webhookVarOrder, vars)}
	trial := webhook.Try(r.Context(), cfg, vars)
	res.Webhook = &trial
	httpx.OK(w, res)
}

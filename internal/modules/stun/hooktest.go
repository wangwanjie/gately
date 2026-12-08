package stun

import (
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/hooktest"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/script"
	"github.com/wangwanjie/gately/internal/webhook"
)

// hookVarOrder 是 Webhook 与脚本可用变量的展示顺序。
var hookVarOrder = []string{"ruleName", "ipAddr", "ip", "port", "time"}

// sampleAddr 是规则还没有公网地址时测试使用的示例地址（RFC 5737 文档地址段）。
var sampleAddr = netip.MustParseAddrPort("203.0.113.10:34567")

// notifyVars 返回地址变化通知（Webhook、脚本）使用的变量。
func notifyVars(ruleName string, addr netip.AddrPort) map[string]string {
	return map[string]string{
		"ruleName": ruleName,
		"time":     time.Now().Format("2006-01-02 15:04:05"),
		"ip":       addr.Addr().String(),
		"port":     strconv.Itoa(int(addr.Port())),
		"ipAddr":   addr.String(),
	}
}

// testHookReq 是手动测试通知的请求：用对话框中尚未保存的配置实际调用一次 Webhook 或执行一次脚本。
type testHookReq struct {
	// Key 为已保存规则的标识，用于取该规则当前的公网地址；新建规则或全局 Webhook 时为空
	Key  string `json:"key"`
	Name string `json:"name"`
	// Target 为 webhook 或 script
	Target  string         `json:"target"`
	Webhook webhook.Config `json:"webhook"`
	Script  string         `json:"script"`
}

// handleTestHook 处理 POST /test-hook。
// 变量取值：指定规则正在运行且已有公网地址时用真实地址；未指定规则（全局 Webhook）时取第一条已有公网地址的规则；
// 都没有时用示例地址，并在结果中标明哪些变量是示例值。
func (m *Module) handleTestHook(w http.ResponseWriter, r *http.Request) {
	var req testHookReq
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	switch req.Target {
	case "webhook":
		// 测试不要求开关已打开，按启用状态校验地址、方法等
		req.Webhook.Enable = true
		if err := req.Webhook.Validate(); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
	case "script":
		if strings.TrimSpace(req.Script) == "" {
			httpx.Error(w, http.StatusBadRequest, "脚本内容为空")
			return
		}
	default:
		httpx.Error(w, http.StatusBadRequest, "未知的测试对象 %q", req.Target)
		return
	}
	name, addr, live := m.liveAddr(req.Key)
	if strings.TrimSpace(req.Name) != "" {
		name = strings.TrimSpace(req.Name)
	}
	if name == "" {
		name = "example-rule"
	}
	var samples []string
	if !live {
		addr = sampleAddr
		samples = []string{"ipAddr", "ip", "port"}
	}
	vars := notifyVars(name, addr)
	res := hooktest.Result{Vars: hooktest.NewVars(hookVarOrder, vars, samples...)}
	if req.Target == "webhook" {
		t := webhook.Try(r.Context(), req.Webhook, vars)
		res.Webhook = &t
	} else {
		t := script.Try(r.Context(), req.Script, vars)
		res.Script = &t
	}
	httpx.OK(w, res)
}

// liveAddr 返回规则当前的公网地址：key 非空时只看该规则；为空时取列表中第一条已有公网地址的规则。
func (m *Module) liveAddr(key string) (string, netip.AddrPort, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, rule := range m.cfg.Rules {
		if key != "" && rule.Key != key {
			continue
		}
		run, ok := m.runners[rule.Key]
		if !ok {
			continue
		}
		if addr, err := netip.ParseAddrPort(run.snapshot().PublicAddr); err == nil {
			return rule.Name, addr, true
		}
	}
	return "", netip.AddrPort{}, false
}

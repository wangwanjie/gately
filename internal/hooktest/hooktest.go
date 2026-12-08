// Package hooktest 定义 Webhook 与脚本「手动测试」接口的统一返回结构：本次使用的变量（标明哪些是示例值）、
// Webhook 的请求与响应、脚本的退出码与输出。DDNS、STUN、证书、计划任务、通知中心的测试接口共用，界面用同一个对话框展示。
package hooktest

import (
	"slices"
	"sort"

	"github.com/wangwanjie/gately/internal/script"
	"github.com/wangwanjie/gately/internal/webhook"
)

// Var 是一个变量及其本次取值。
type Var struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	// Sample 为 true 表示当前拿不到真实值（例如穿透尚未成功），用示例值代替
	Sample bool `json:"sample,omitempty"`
}

// Result 是一次测试的结果。
type Result struct {
	Vars []Var `json:"vars"`
	// MissingStunRules 为模板中 {STUN_规则名_PORT} 等变量引用、但当前没有公网地址的 STUN 规则名，这些变量发送时原样保留
	MissingStunRules []string       `json:"missingStunRules,omitempty"`
	Webhook          *webhook.Trial `json:"webhook,omitempty"`
	Script           *script.Trial  `json:"script,omitempty"`
}

// NewVars 把变量表整理为列表：先按 order 的顺序，再按名称排列 order 之外的变量（如 {STUN_规则名_PORT}）；
// samples 中的变量标记为示例值。
func NewVars(order []string, vals map[string]string, samples ...string) []Var {
	out := make([]Var, 0, len(vals))
	seen := make(map[string]bool, len(vals))
	add := func(name string) {
		v, ok := vals[name]
		if !ok || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, Var{Name: name, Value: v, Sample: slices.Contains(samples, name)})
	}
	for _, name := range order {
		add(name)
	}
	rest := make([]string, 0, len(vals))
	for name := range vals {
		if !seen[name] {
			rest = append(rest, name)
		}
	}
	sort.Strings(rest)
	for _, name := range rest {
		add(name)
	}
	return out
}

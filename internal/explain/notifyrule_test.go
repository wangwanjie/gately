package explain

import (
	"slices"
	"testing"

	"github.com/wangwanjie/gately/internal/events"
)

// notifyCfgs 组装只含通知配置的输入：c1、c2 启用，c3 停用。
func notifyCfgs(rules string) map[string][]byte {
	return map[string][]byte{
		"notify": []byte(`{"channels":[{"key":"c1","name":"企业微信","enable":true},{"key":"c2","name":"邮件","enable":true},{"key":"c3","name":"停用","enable":false}],
			"rules":` + rules + `}`),
	}
}

// catalogTypes 返回事件目录中命中匹配式、典型级别不低于 min 的事件类型（按目录顺序）。
func catalogTypes(patterns []string, min string) []string {
	var out []string
	for _, ev := range events.Catalog {
		if events.LevelAtLeast(ev.Level, min) && events.MatchType(patterns, ev.Type) {
			out = append(out, ev.Type)
		}
	}
	return out
}

func TestNotifyRuleOnlyRule(t *testing.T) {
	im := Analyze(notifyCfgs(`[{"key":"r1","name":"证书","enable":true,"events":["ssl.*"],"channels":["c1"]}]`), KindNotifyRule, "r1", nil)
	if !im.Found || im.Name != "证书" || !im.Enabled || len(im.Refs) != 0 {
		t.Fatalf("基本信息不对: %+v", im)
	}
	want := []string{events.SSLExpiring, events.SSLRenewFailed, events.SSLDeployFailed}
	if !slices.Equal(im.Uncovered, want) {
		t.Fatalf("uncovered = %v，期望 %v", im.Uncovered, want)
	}
	if Modules(KindNotifyRule)[0] != "notify" {
		t.Fatal("notifyRule 应读取 notify 模块配置")
	}
}

func TestNotifyRuleCoveredByWildcard(t *testing.T) {
	im := Analyze(notifyCfgs(`[
		{"key":"r1","name":"证书","enable":true,"events":["ssl.expiring","ddns.failed"],"channels":["c1"]},
		{"key":"r2","name":"全部","enable":true,"events":["*"],"channels":["c2"]}]`), KindNotifyRule, "r1", nil)
	if len(im.Uncovered) != 0 {
		t.Fatalf("通配规则已覆盖，uncovered 应为空: %v", im.Uncovered)
	}
	// 反过来删除通配规则：只剩 r1 覆盖的两类，其余全部不再推送
	im = Analyze(notifyCfgs(`[
		{"key":"r1","name":"证书","enable":true,"events":["ssl.expiring","ddns.failed"],"channels":["c1"]},
		{"key":"r2","name":"全部","enable":true,"events":["*"],"channels":["c2"]}]`), KindNotifyRule, "r2", nil)
	if len(im.Uncovered) != len(events.Catalog)-2 || slices.Contains(im.Uncovered, events.SSLExpiring) || slices.Contains(im.Uncovered, events.DDNSFailed) {
		t.Fatalf("删除通配规则的 uncovered 不对: %v", im.Uncovered)
	}
}

func TestNotifyRuleHigherMinLevelPartiallyCovers(t *testing.T) {
	// r2 最低级别 error：只覆盖 ssl 中典型级别为 error 的两类，warn 级别的 ssl.expiring 不覆盖
	im := Analyze(notifyCfgs(`[
		{"key":"r1","name":"证书","enable":true,"events":["ssl.*"],"minLevel":"info","channels":["c1"]},
		{"key":"r2","name":"严重","enable":true,"events":["*"],"minLevel":"error","channels":["c2"]}]`), KindNotifyRule, "r1", nil)
	if !slices.Equal(im.Uncovered, []string{events.SSLExpiring}) {
		t.Fatalf("uncovered = %v，期望只有 ssl.expiring", im.Uncovered)
	}
	// 目标规则自身的最低级别同样生效：warn 规则不会推送 info 级别的事件
	im = Analyze(notifyCfgs(`[{"key":"r1","name":"告警","enable":true,"events":["*"],"minLevel":"warn","channels":["c1"]}]`), KindNotifyRule, "r1", nil)
	if !slices.Equal(im.Uncovered, catalogTypes([]string{"*"}, events.LevelWarn)) || slices.Contains(im.Uncovered, events.DDNSChanged) {
		t.Fatalf("warn 规则的 uncovered 不对: %v", im.Uncovered)
	}
}

func TestNotifyRuleInactiveOthersDoNotCover(t *testing.T) {
	// r2 停用、r3 的渠道全部停用（或不存在），都不算覆盖
	im := Analyze(notifyCfgs(`[
		{"key":"r1","name":"动态域名","enable":true,"events":["ddns.*"],"channels":["c1"]},
		{"key":"r2","name":"停用","enable":false,"events":["*"],"channels":["c2"]},
		{"key":"r3","name":"渠道停用","enable":true,"events":["*"],"channels":["c3","gone"]}]`), KindNotifyRule, "r1", nil)
	want := catalogTypes([]string{"ddns.*"}, events.LevelInfo)
	if len(want) == 0 || !slices.Equal(im.Uncovered, want) {
		t.Fatalf("uncovered = %v，期望 %v", im.Uncovered, want)
	}
}

func TestNotifyRuleTargetInactive(t *testing.T) {
	// 目标规则停用或渠道全停用时它现在就不推送，uncovered 为空
	for _, rules := range []string{
		`[{"key":"r1","name":"停用","enable":false,"events":["*"],"channels":["c1"]}]`,
		`[{"key":"r1","name":"渠道停用","enable":true,"events":["*"],"channels":["c3"]}]`,
	} {
		im := Analyze(notifyCfgs(rules), KindNotifyRule, "r1", nil)
		if !im.Found || len(im.Uncovered) != 0 {
			t.Fatalf("目标规则不推送时 uncovered 应为空: %+v", im)
		}
	}
	im := Analyze(notifyCfgs(`[]`), KindNotifyRule, "nope", nil)
	if im.Found || len(im.Uncovered) != 0 {
		t.Fatalf("不存在的规则: %+v", im)
	}
}

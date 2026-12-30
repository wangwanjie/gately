package waf

import (
	"testing"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// 命中日志不含请求结束后的异常分汇总（980170），用户自定义规则里引用它的指令仍能编译。
func TestMatchLogSkipsScoreSummary(t *testing.T) {
	m := newModule(t, Instance{Key: "k", Name: "k", Enable: true, RuleSets: []RuleSet{
		{Enable: true, Type: RuleCRS},
		{Enable: true, Type: RuleCustom, Param: `SecRuleUpdateActionById 980170 "nolog"`},
	}})
	if c := status(t, m.Middleware("k", ok), sqlAttack); c != 403 {
		t.Fatalf("攻击请求应被拦截: %d", c)
	}
	rules := map[string]bool{}
	for _, e := range m.logs.Since(0) {
		rules[e.Fields[logbuf.FieldRule]] = true
	}
	if !rules["949110"] {
		t.Errorf("缺少应有的命中日志: %v", rules)
	}
	if rules["980170"] {
		t.Error("不应记录异常分汇总规则 980170")
	}
}

package waf

import (
	"strings"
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

// 命中日志的路径保持访客发来的原样：编码的字符不解码，换行不会写进日志。
func TestMatchLogKeepsRawPath(t *testing.T) {
	m := newModule(t, Instance{Key: "k", Name: "k", Enable: true, RuleSets: []RuleSet{{Enable: true, Type: RuleCustom,
		Param: `SecRule REQUEST_URI "@beginsWith /admin" "id:10001,phase:1,deny,status:403,msg:'adm'"`}}})
	target := "/%61dmin?a=1%0Ab"
	if c := status(t, m.Middleware("k", ok), target); c != 403 {
		t.Fatalf("编码后的路径也应命中规则: %d", c)
	}
	logs := m.logs.Since(0)
	if len(logs) == 0 {
		t.Fatal("应记录命中日志")
	}
	for _, e := range logs {
		if e.Fields[logbuf.FieldPath] != target {
			t.Errorf("路径应为原始地址: %q", e.Fields[logbuf.FieldPath])
		}
		if strings.Contains(e.Message, "\n") {
			t.Errorf("命中日志不应含换行: %q", e.Message)
		}
	}
}

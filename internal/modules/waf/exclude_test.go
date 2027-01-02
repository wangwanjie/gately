package waf

import (
	"strings"
	"testing"
)

const sqliRulesFile = "REQUEST-942-APPLICATION-ATTACK-SQLI.conf"

// 排除 SQL 注入规则文件后，只有该文件的规则不再生效，其余攻击照常拦截（issue #256）。
func TestExcludeCRSFile(t *testing.T) {
	m := newModule(t,
		Instance{Key: "all", Name: "all", Enable: true, RuleSets: []RuleSet{{Enable: true, Type: RuleCRS}}},
		Instance{Key: "ex", Name: "ex", Enable: true, RuleSets: []RuleSet{{Enable: true, Type: RuleCRS, Param: sqliRulesFile, Exclude: true}}},
	)
	xss := "/?q=%3Cscript%3Ealert(1)%3C/script%3E"
	for _, c := range []struct {
		key, target string
		want        int
	}{
		{"all", sqliTarget, 403},
		{"ex", sqliTarget, 200},
		{"all", xss, 403},
		{"ex", xss, 403},
		{"ex", "/index.html", 200},
	} {
		if got := status(t, m.Middleware(c.key, ok), c.target); got != c.want {
			t.Errorf("%s %s: 状态码 %d，应为 %d", c.key, c.target, got, c.want)
		}
	}
}

// 排除列表为空时启用全部；初始化与阻断判定是 CRS 工作的前提，列入排除也照常加载。
func TestExcludeCRSFileDirectives(t *testing.T) {
	build := func(param string) string {
		t.Helper()
		in := Instance{Name: "x", RuleSets: []RuleSet{{Enable: true, Type: RuleCRS, Param: param, Exclude: true}}}
		if err := in.Validate(); err != nil {
			t.Fatal(err)
		}
		d, err := in.directives()
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	d := build(" \n")
	for _, f := range CRSFiles() {
		if !strings.Contains(d, "/"+f+"\n") {
			t.Errorf("排除列表为空时缺少 %s", f)
		}
	}
	d = build(strings.Join(CRSFiles(), "\n"))
	for _, f := range CRSFiles() {
		required := f == "REQUEST-901-INITIALIZATION.conf" || f == "REQUEST-949-BLOCKING-EVALUATION.conf"
		if strings.Contains(d, "/"+f+"\n") != required {
			t.Errorf("全部排除时 %s 的加载状态错误，应为 %v", f, required)
		}
	}
}

func TestExcludeValidate(t *testing.T) {
	bad := Instance{Name: "x", RuleSets: []RuleSet{{Enable: true, Type: RuleCRS, Param: "NOPE.conf", Exclude: true}}}
	if err := bad.Validate(); err == nil {
		t.Error("排除未知的规则文件应报错")
	}
	custom := Instance{Name: "x", RuleSets: []RuleSet{{Enable: true, Type: RuleCustom, Param: "SecRuleEngine On", Exclude: true}}}
	if err := custom.Validate(); err != nil {
		t.Fatal(err)
	}
	if custom.RuleSets[0].Exclude {
		t.Error("自定义规则组不应保留排除标记")
	}
}

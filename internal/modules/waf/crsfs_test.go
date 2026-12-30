package waf

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

// 内嵌文件系统只认正斜杠：Windows 上 filepath.Join 产生的反斜杠路径必须能被解析。
func TestCRSFSAcceptsBackslash(t *testing.T) {
	data, err := fs.ReadFile(crsFS, `@owasp_crs\REQUEST-901-INITIALIZATION.conf`)
	if err != nil {
		t.Fatalf("反斜杠路径读取失败: %v", err)
	}
	if !strings.Contains(string(data), "901") {
		t.Fatalf("读到的内容不是 REQUEST-901 初始化文件")
	}
}

// 规则文件名会存进实例配置，更换规则包后这些文件仍须存在，否则已有实例编译失败；包外的路径读不到。
func TestCRSFilesStable(t *testing.T) {
	have := map[string]bool{}
	for _, f := range CRSFiles() {
		have[f] = true
	}
	if len(have) != 27 {
		t.Errorf("规则文件应为 27 个: %d", len(have))
	}
	for _, f := range []string{"REQUEST-901-INITIALIZATION.conf", lfiRulesFile, "REQUEST-942-APPLICATION-ATTACK-SQLI.conf",
		"REQUEST-949-BLOCKING-EVALUATION.conf", correlationRulesFile} {
		if !have[f] {
			t.Errorf("缺少规则文件 %s", f)
		}
	}
	for _, name := range []string{"@owasp_crs/../LICENSE", "@owasp_crs_lts/REQUEST-901-INITIALIZATION.conf", "x.conf"} {
		if _, err := fs.ReadFile(crsFS, name); err == nil {
			t.Errorf("%s 不应能读取", name)
		}
	}
}

// 自定义规则可以自行设置各阶段的默认动作，也可以用固定名称引用内置规则文件。
func TestCustomDefaultActionAndInclude(t *testing.T) {
	crs := RuleSet{Enable: true, Type: RuleCRS}
	for _, p := range []string{
		`SecDefaultAction "phase:1,log,auditlog,pass"`,
		`SecDefaultAction "phase:3,log,auditlog,pass"`,
	} {
		in := Instance{Name: "k", RuleSets: []RuleSet{{Enable: true, Type: RuleCustom, Param: p}, crs}}
		if err := in.Validate(); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	in := Instance{Name: "k", RuleSets: []RuleSet{{Enable: true, Type: RuleCustom,
		Param: "Include @crs-setup.conf.example\nInclude @owasp_crs/REQUEST-901-INITIALIZATION.conf"}}}
	if err := in.Validate(); err != nil {
		t.Errorf("引用内置规则文件: %v", err)
	}
}

// application/*+json 是正常的接口类型，CRS 4.25.2 起放行，内容照常检查；GBK 表单在只用自定义规则的实例上放行。
func TestContentTypes(t *testing.T) {
	m := newModule(t,
		Instance{Key: "crs", Name: "crs", Enable: true, RuleSets: []RuleSet{{Enable: true, Type: RuleCRS}}},
		Instance{Key: "cus", Name: "cus", Enable: true, RuleSets: []RuleSet{{Enable: true, Type: RuleCustom,
			Param: `SecRule REQUEST_URI "@beginsWith /admin" "id:10001,phase:1,deny,status:403"`}}},
	)
	h := m.Middleware("crs", ok)
	for _, ct := range []string{"application/json-patch+json", "application/vnd.api+json"} {
		if c := postAs(h, ct, `{"a":"hello"}`); c != 200 {
			t.Errorf("%s 正常内容应放行: %d", ct, c)
		}
		if c := postAs(h, ct, `{"a":"1' UNION SELECT password FROM users--"}`); c != 403 {
			t.Errorf("%s 攻击内容应拦截: %d", ct, c)
		}
	}
	if c := postAs(m.Middleware("cus", ok), "application/x-www-form-urlencoded; charset=GBK", "a=1"); c != 200 {
		t.Errorf("只用自定义规则的实例应放行 GBK 表单: %d", c)
	}
}

func TestSlashFSNormalizes(t *testing.T) {
	m := fstest.MapFS{"a/b.conf": {Data: []byte("x")}}
	s := slashFS{base: m}
	if b, err := fs.ReadFile(s, `a\b.conf`); err != nil || string(b) != "x" {
		t.Fatalf("got %q %v", b, err)
	}
	if b, err := fs.ReadFile(s, "a/b.conf"); err != nil || string(b) != "x" {
		t.Fatalf("正斜杠路径应保持可用: %q %v", b, err)
	}
}

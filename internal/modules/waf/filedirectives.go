package waf

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/wangwanjie/gately/internal/auth"
)

// fileDirectives 是会让 Gately 进程创建、写入服务器上的文件，或把审计日志发到外部地址的 SecLang 指令（小写前缀）。
var fileDirectives = []string{"secauditlog", "secdebuglog", "secdatadir", "secupload", "sectmpdir", "secremoterules"}

// harmlessDirectives 以上述前缀开头、但不涉及文件的指令。
var harmlessDirectives = []string{"secauditlogparts", "secauditlogrelevantstatus", "secauditlogformat", "secuploadfilelimit"}

// hasFileDirective 判断自定义规则是否含有读写文件的指令。指令名可以用行尾的反斜杠拆成多行，中间还可以夹注释，
// 因此先去掉注释并接上续行再查找；宁可多拦（指令名出现在参数里也算），不能漏掉。
func hasFileDirective(param string) bool {
	var b strings.Builder
	for _, l := range strings.Split(param, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "#") {
			continue
		}
		if s, ok := strings.CutSuffix(l, "\\"); ok {
			b.WriteString(s)
			continue
		}
		b.WriteString(l + "\n")
	}
	text := strings.ToLower(b.String())
	for _, d := range harmlessDirectives {
		text = strings.ReplaceAll(text, d+" ", " ")
	}
	return slices.ContainsFunc(fileDirectives, func(d string) bool { return strings.Contains(text, d) })
}

// authorizeFileDirectives 只允许登录会话添加或修改含文件指令的自定义规则：Gately 常以 root 运行，
// 只有 WAF 权限的令牌不应借此在服务器上任意位置创建、追加文件。管理员已写好的规则原样保留时不受影响。
func authorizeFileDirectives(r *http.Request, old, it *Instance) error {
	if !auth.IsToken(r.Context()) {
		return nil
	}
	for _, rs := range it.RuleSets {
		if rs.Type != RuleCustom || !hasFileDirective(rs.Param) {
			continue
		}
		if old != nil && slices.ContainsFunc(old.RuleSets, func(o RuleSet) bool { return o.Type == RuleCustom && o.Param == rs.Param }) {
			continue
		}
		return errors.New("自定义规则含有读写服务器文件的指令（如 SecAuditLog、SecDebugLog），只能在管理界面中由管理员添加或修改")
	}
	return nil
}

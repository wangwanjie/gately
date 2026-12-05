// Package cmdargs 处理托管程序的「额外参数」：按 shell 习惯拆分用户填写的一行参数，并找出被拒绝的选项。
package cmdargs

import (
	"errors"
	"slices"
	"strings"
)

// Split 按 shell 习惯把一行参数拆成列表：空白分隔，支持单引号、双引号与反斜杠转义。
func Split(s string) ([]string, error) {
	var out []string
	var cur strings.Builder
	has := false
	var quote rune
	escaped := false
	for _, r := range s {
		switch {
		case escaped:
			cur.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			// Windows 路径中的反斜杠在引号之外按转义处理，路径请用正斜杠或加引号
			escaped = true
			has = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
			has = true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			if has || cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteRune(r)
		}
	}
	if quote != 0 {
		return nil, errors.New("额外参数中的引号没有闭合")
	}
	if escaped {
		return nil, errors.New("额外参数不能以反斜杠结尾")
	}
	if has || cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out, nil
}

// Denied 返回 args 中第一个被拒绝的选项名，没有时返回空串。选项名统一为小写并去掉 =值 后比较：
// 与 names 中某项相同，或以 prefixes 中某项开头即拒绝。不以 - 开头的参数（选项的值）不检查。
func Denied(args, names, prefixes []string) string {
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name := strings.ToLower(strings.SplitN(a, "=", 2)[0])
		if slices.Contains(names, name) {
			return name
		}
		for _, p := range prefixes {
			if strings.HasPrefix(name, p) {
				return name
			}
		}
	}
	return ""
}

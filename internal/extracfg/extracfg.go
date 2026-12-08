// Package extracfg 把用户粘贴的「附加配置」合并进 Gately 为托管程序生成的配置文件。
//
// 托管程序（frpc / frps 的 TOML、File Browser 与 ntfy 的 YAML）的参数很多，Gately 只在表单中提供常用项；
// 其余参数由用户按程序自己的配置格式粘贴，本包负责：
//   - 解析附加配置，拒绝语法错误、过大的内容与非表格的顶层结构；
//   - 拒绝由表单或 Gately 管理的键（保留键），避免界面显示一个值、程序实际运行另一个值；
//   - 把附加配置深度合并进生成的配置：表格逐层合并，其余值由附加配置覆盖。
//
// 键名比较不区分大小写，且把 _ 与 - 视为相同：frp 用 encoding/json 解码配置（键名不区分大小写），
// ntfy 的配置键同时接受两种分隔符，按原样比较会让保留键检查被绕过，或在合并后出现两个同义的键。
package extracfg

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"
	"github.com/pelletier/go-toml/v2"
)

// MaxSize 是附加配置的长度上限（字节）。
const MaxSize = 32 << 10

// normKey 返回用于比较的键名：按 Unicode 简单大小写折叠统一（与 encoding/json 匹配字段名的规则一致），_ 视为 -。
// 只转小写不够：encoding/json 把 ſ（U+017F）当作 s、K（U+212A）当作 k，
// "ſerverAddr" 转小写后与 serveraddr 不同，却会被 frp 当作 serverAddr 读取。
func normKey(k string) string {
	var b strings.Builder
	b.Grow(len(k))
	for _, r := range k {
		if r == '_' {
			b.WriteByte('-')
			continue
		}
		// 取折叠等价类中码点最小的字符作为代表，同一类的字符得到相同结果
		rep := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			if f < rep {
				rep = f
			}
		}
		b.WriteRune(rep)
	}
	return b.String()
}

// ParseTOML 解析 TOML 附加配置，空白内容返回 nil。
func ParseTOML(s string) (map[string]any, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	if len(s) > MaxSize {
		return nil, fmt.Errorf("附加配置不能超过 %d KB", MaxSize>>10)
	}
	var out map[string]any
	if err := toml.Unmarshal([]byte(s), &out); err != nil {
		return nil, fmt.Errorf("附加配置不是有效的 TOML: %s", tomlError(err))
	}
	return out, nil
}

// tomlError 返回带行号的 TOML 解析错误说明。
func tomlError(err error) string {
	var de *toml.DecodeError
	if errors.As(err, &de) {
		row, col := de.Position()
		return fmt.Sprintf("第 %d 行第 %d 列: %s", row, col, de.Error())
	}
	return err.Error()
}

// ParseYAML 解析 YAML 附加配置，空白内容返回 nil；顶层必须是键值映射。
func ParseYAML(s string) (map[string]any, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	if len(s) > MaxSize {
		return nil, fmt.Errorf("附加配置不能超过 %d KB", MaxSize>>10)
	}
	if err := rejectAliases(s); err != nil {
		return nil, err
	}
	var raw any
	if err := yaml.Unmarshal([]byte(s), &raw); err != nil {
		return nil, fmt.Errorf("附加配置不是有效的 YAML: %s", strings.TrimSpace(yaml.FormatError(err, false, false)))
	}
	if raw == nil {
		return nil, nil
	}
	m, ok := normalize(raw).(map[string]any)
	if !ok {
		return nil, errors.New("附加配置的顶层必须是「键: 值」形式")
	}
	return m, nil
}

// aliasFinder 记录 YAML 语法树中是否出现别名（*name）。
type aliasFinder struct{ found bool }

func (f *aliasFinder) Visit(n ast.Node) ast.Visitor {
	if _, ok := n.(*ast.AliasNode); ok {
		f.found = true
	}
	if f.found {
		return nil
	}
	return f
}

// rejectAliases 拒绝使用别名的 YAML：层层引用的锚点在展开后呈指数增长（billion laughs），
// 几十个字节就能在生成配置时耗尽内存。托管程序的配置用不到锚点与别名。
// 语法错误留给随后的 Unmarshal 报告，这里只检查能解析的内容。
func rejectAliases(s string) error {
	f, err := parser.ParseBytes([]byte(s), 0)
	if err != nil {
		return nil
	}
	finder := &aliasFinder{}
	for _, doc := range f.Docs {
		if doc != nil && doc.Body != nil {
			ast.Walk(finder, doc.Body)
		}
	}
	if finder.found {
		return errors.New("附加配置不能使用 YAML 别名（*name），请直接写出完整内容")
	}
	return nil
}

// normalize 把 YAML 解码出的 map[any]any 等结构统一为 map[string]any，便于合并与输出 JSON。
func normalize(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			t[k] = normalize(x)
		}
		return t
	case map[any]any:
		out := make(map[string]any, len(t))
		for k, x := range t {
			out[fmt.Sprint(k)] = normalize(x)
		}
		return out
	case []any:
		for i, x := range t {
			t[i] = normalize(x)
		}
		return t
	}
	return v
}

// leafPaths 返回映射中全部叶子键的路径（以 . 连接），表格本身不计入；数组整体视为叶子。
func leafPaths(m map[string]any, prefix string, out *[]string) {
	for k, v := range m {
		p := k
		if prefix != "" {
			p = prefix + "." + k
		}
		if sub, ok := v.(map[string]any); ok && len(sub) > 0 {
			leafPaths(sub, p, out)
			continue
		}
		*out = append(*out, p)
	}
}

// pathHit 判断用户写的路径 p 是否触碰保留路径 r：两者相同、p 在 r 之下，
// 或 p 是 r 的上级（例如把整个 auth 写成一个值，会覆盖 auth.token）。
func pathHit(p, r string) bool {
	p, r = normKey(p), normKey(r)
	return p == r || strings.HasPrefix(p, r+".") || strings.HasPrefix(r, p+".")
}

// Lookup 按以 . 连接的键路径读取解析后的附加配置中的值，键名比较规则与 Merge 相同（大小写折叠、_ 视为 -）。
// 路径不存在或中途遇到非表格时返回 false。
func Lookup(m map[string]any, path string) (any, bool) {
	var cur any = m
	for _, seg := range strings.Split(path, ".") {
		tbl, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		found := false
		for k, v := range tbl {
			if normKey(k) == normKey(seg) {
				cur, found = v, true
				break
			}
		}
		if !found {
			return nil, false
		}
	}
	return cur, true
}

// Check 拒绝写了保留键的附加配置，一次列出全部冲突的键。reserved 为以 . 连接的键路径。
func Check(extra map[string]any, reserved []string) error {
	var paths []string
	leafPaths(extra, "", &paths)
	sort.Strings(paths)
	var bad []string
	for _, p := range paths {
		for _, r := range reserved {
			if pathHit(p, r) {
				bad = append(bad, p)
				break
			}
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("附加配置不能设置 %s：这些参数由表单或 Gately 管理，请在表单中填写", strings.Join(bad, "、"))
	}
	return nil
}

// ValidateTOML 校验 TOML 附加配置：语法、大小与保留键。
func ValidateTOML(s string, reserved []string) error {
	m, err := ParseTOML(s)
	if err != nil {
		return err
	}
	return Check(m, reserved)
}

// ValidateYAML 校验 YAML 附加配置：语法、大小与保留键。
func ValidateYAML(s string, reserved []string) error {
	m, err := ParseYAML(s)
	if err != nil {
		return err
	}
	if err := Check(m, reserved); err != nil {
		return err
	}
	// 合并结果以 JSON 输出：.inf、.nan 等 JSON 无法表示的值在这里拒绝，避免保存成功后生成配置失败、实例无法启动
	if _, err := json.Marshal(m); err != nil {
		return fmt.Errorf("生成配置失败: %w", err)
	}
	return nil
}

// Merge 把 extra 深度合并进 base：两边都是表格时逐层合并，否则由 extra 的值替换。
// 键名按 normKey 匹配，替换时采用 extra 的写法，避免同一参数以两种写法同时出现。
func Merge(base, extra map[string]any) {
	for k, v := range extra {
		bk := k
		for existing := range base {
			if normKey(existing) == normKey(k) {
				bk = existing
				break
			}
		}
		if bm, ok := base[bk].(map[string]any); ok {
			if em, ok := v.(map[string]any); ok {
				Merge(bm, em)
				continue
			}
		}
		if bk != k {
			delete(base, bk)
		}
		base[k] = v
	}
}

// MergeTOML 把 TOML 附加配置合并进生成的 TOML 配置。附加配置为空时原样返回 base，
// 否则重新序列化整个配置（键的顺序会变化，内容等价）。
func MergeTOML(base, extra string, reserved []string) (string, error) {
	em, err := ParseTOML(extra)
	if err != nil || em == nil {
		return base, err
	}
	if err := Check(em, reserved); err != nil {
		return base, err
	}
	var bm map[string]any
	if err := toml.Unmarshal([]byte(base), &bm); err != nil {
		return base, fmt.Errorf("解析生成的配置失败: %w", err)
	}
	if bm == nil {
		bm = map[string]any{}
	}
	Merge(bm, em)
	var buf bytes.Buffer
	enc := toml.NewEncoder(&buf)
	enc.SetIndentTables(false)
	if err := enc.Encode(bm); err != nil {
		return base, fmt.Errorf("生成配置失败: %w", err)
	}
	return buf.String(), nil
}

// MergeYAML 把 YAML 附加配置合并进生成的配置（YAML 或 JSON），结果以缩进的 JSON 输出（JSON 是 YAML 的子集）。
// 附加配置为空时原样返回 base。
func MergeYAML(base []byte, extra string, reserved []string) ([]byte, error) {
	em, err := ParseYAML(extra)
	if err != nil || em == nil {
		return base, err
	}
	if err := Check(em, reserved); err != nil {
		return base, err
	}
	var raw any
	if err := yaml.Unmarshal(base, &raw); err != nil {
		return base, fmt.Errorf("解析生成的配置失败: %w", err)
	}
	bm, ok := normalize(raw).(map[string]any)
	if !ok {
		bm = map[string]any{}
	}
	Merge(bm, em)
	out, err := json.MarshalIndent(bm, "", "  ")
	if err != nil {
		return base, fmt.Errorf("生成配置失败: %w", err)
	}
	return append(out, '\n'), nil
}

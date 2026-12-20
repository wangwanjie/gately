package timeline

import (
	"bytes"
	"encoding/json"
	"sort"
	"strings"
)

// 变更动作
const (
	ActionCreate  = "create"
	ActionUpdate  = "update"
	ActionDelete  = "delete"
	ActionEnable  = "enable"
	ActionDisable = "disable"
	// ActionRemoveConfig 为整个配置文件被删除（恢复默认配置等）
	ActionRemoveConfig = "remove-config"
)

// SettingsObject 是模块顶层（不属于任何列表条目）设置的对象 ID。
const SettingsObject = "settings"

// maxFieldNames 限制一条变更记录列出的字段名数量。
const maxFieldNames = 24

// maxChangesPerWrite 限制一次配置写入产生的变更记录数量（例如恢复备份、批量导入），超出部分合并为一条汇总。
const maxChangesPerWrite = 200

// Object 是时间线里的一个对象：模块内的列表条目，以列表名与稳定 key 组成的路径标识。
// 例如 Web 服务监听 lk1 下的站点 s2 为 listeners/lk1/sites/s2；名称只用于展示，同名对象按 ID 区分。
type Object struct {
	Module string `json:"module"`
	// ID 为对象路径，模块顶层设置为 settings
	ID string `json:"id"`
	// Kind 为最内层的列表名（listeners、sites、tasks……），顶层设置为 settings
	Kind string `json:"kind"`
	Name string `json:"name,omitempty"`
	// Parent 为上级对象的名称（例如站点所在监听的名称），便于区分不同监听下的同名站点
	Parent string `json:"parent,omitempty"`
}

// Change 是配置差异中的一项对象变化。只记录字段名，不记录字段值，因此不会泄露密钥。
type Change struct {
	Object Object `json:"object"`
	Action string `json:"action"`
	// Fields 为修改过的字段名（按字母排序，最多 maxFieldNames 个）
	Fields []string `json:"fields,omitempty"`
	// More 为超出 Fields 上限、未列出的字段数量，或超出单次记录上限时合并掉的对象数量
	More int `json:"more,omitempty"`
}

// keyFields 是列表条目的稳定标识字段，按优先级尝试。
var keyFields = []string{"key", "id"}

// nameFields 是用于展示的名称字段，按优先级尝试。
var nameFields = []string{"name", "alias", "remark", "title", "domain", "label", "host"}

// skipFields 是运行时写回配置、不代表用户修改的字段（小写），差异中忽略：排序序号、使用统计等。
var skipFields = map[string]bool{"lastused": true, "lastusedat": true, "lastip": true, "updatedat": true, "usedat": true}

// Diff 比较同一配置文件的新旧内容，返回按对象聚合的变化。next 为 nil 表示文件被删除。
// 无法解析为 JSON 对象的内容（例如非 JSON 配置）返回 nil。
func Diff(module string, prev, next []byte) []Change {
	if next == nil {
		if len(bytes.TrimSpace(prev)) == 0 {
			return nil
		}
		return []Change{{Object: Object{Module: module, ID: SettingsObject, Kind: SettingsObject}, Action: ActionRemoveConfig}}
	}
	var a, b map[string]any
	if len(bytes.TrimSpace(prev)) > 0 {
		if json.Unmarshal(prev, &a) != nil {
			return nil
		}
	}
	if json.Unmarshal(next, &b) != nil {
		return nil
	}
	if a == nil {
		a = map[string]any{}
	}
	// 配置文件首次创建时顶层字段都是默认值，不记为模块设置的修改，只记录新建的条目
	d := differ{module: module, created: len(a) == 0}
	d.walk("", "", a, b)
	if len(d.out) > maxChangesPerWrite {
		rest := len(d.out) - maxChangesPerWrite + 1
		d.out = append(d.out[:maxChangesPerWrite-1], Change{Object: Object{Module: module, ID: SettingsObject, Kind: SettingsObject}, Action: ActionUpdate, More: rest})
	}
	return d.out
}

type differ struct {
	module  string
	created bool
	out     []Change
}

// isCollection 判断 v 是否为带稳定标识的对象列表：至少有一个元素，且全部元素都是带 key 或 id 的对象。
func isCollection(v any) (string, bool) {
	arr, ok := v.([]any)
	if !ok || len(arr) == 0 {
		return "", false
	}
	for _, kf := range keyFields {
		all := true
		for _, it := range arr {
			m, ok := it.(map[string]any)
			if !ok {
				all = false
				break
			}
			if s, ok := m[kf].(string); !ok || s == "" {
				all = false
				break
			}
		}
		if all {
			return kf, true
		}
	}
	return "", false
}

// collectionKey 返回字段 field 在新旧两侧中作为列表时使用的标识字段；任一侧为空列表时以另一侧为准。
func collectionKey(a, b any) (string, bool) {
	ka, okA := isCollection(a)
	kb, okB := isCollection(b)
	switch {
	case okA && okB:
		if ka == kb {
			return ka, true
		}
		return "", false
	case okA:
		if arr, ok := b.([]any); b == nil || ok && len(arr) == 0 {
			return ka, true
		}
	case okB:
		if arr, ok := a.([]any); a == nil || ok && len(arr) == 0 {
			return kb, true
		}
	}
	return "", false
}

// walk 比较一个对象（模块顶层或列表条目）：子列表逐条比较，其余字段汇总为该对象的字段变化。
// prefix 为对象路径（顶层为空），parent 为对象名称，供子条目展示上级。返回本对象自身变化的字段名。
func (d *differ) walk(prefix, parent string, a, b map[string]any) []string {
	keys := make([]string, 0, len(a)+len(b))
	seen := map[string]bool{}
	for k := range a {
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	for k := range b {
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	start := len(d.out)
	var changed []string
	for _, k := range keys {
		va, vb := a[k], b[k]
		if kf, ok := collectionKey(va, vb); ok {
			d.list(joinPath(prefix, k), k, kf, parent, va, vb)
			continue
		}
		if skipFields[strings.ToLower(k)] {
			continue
		}
		if !jsonEqual(va, vb) {
			changed = append(changed, k)
		}
	}
	if prefix == "" && len(changed) > 0 && !d.created {
		c := Change{Object: Object{Module: d.module, ID: SettingsObject, Kind: SettingsObject}, Action: ActionUpdate}
		c.Fields, c.More = clipFields(changed)
		// 模块设置的变化排在各条目变化之前
		d.out = append(d.out[:start], append([]Change{c}, d.out[start:]...)...)
	}
	return changed
}

// list 逐条比较一个对象列表，path 为列表路径（如 listeners/lk1/sites）。
func (d *differ) list(path, kind, kf, parent string, va, vb any) {
	ia := index(va, kf)
	ib := index(vb, kf)
	order := make([]string, 0, len(ia.keys)+len(ib.keys))
	seen := map[string]bool{}
	for _, k := range append(append([]string{}, ib.keys...), ia.keys...) {
		if !seen[k] {
			seen[k] = true
			order = append(order, k)
		}
	}
	for _, key := range order {
		oa, inA := ia.items[key]
		ob, inB := ib.items[key]
		id := path + "/" + key
		switch {
		case !inA:
			obj := Object{Module: d.module, ID: id, Kind: kind, Name: nameOf(ob, key), Parent: parent}
			d.out = append(d.out, Change{Object: obj, Action: ActionCreate})
			// 新建的条目连同其中的子条目视为一次创建，不再逐个列出
		case !inB:
			obj := Object{Module: d.module, ID: id, Kind: kind, Name: nameOf(oa, key), Parent: parent}
			d.out = append(d.out, Change{Object: obj, Action: ActionDelete})
		default:
			name := nameOf(ob, key)
			start := len(d.out)
			fields := d.walk(id, name, oa, ob)
			if len(fields) == 0 {
				continue
			}
			obj := Object{Module: d.module, ID: id, Kind: kind, Name: name, Parent: parent}
			c := Change{Object: obj, Action: ActionUpdate}
			if en, ok := toggled(oa, ob, fields); ok {
				c.Action = en
				fields = without(fields, "enable", "enabled", "disabled", "disable")
			}
			c.Fields, c.More = clipFields(fields)
			// 本条目的变化排在子条目变化之前
			d.out = append(d.out[:start], append([]Change{c}, d.out[start:]...)...)
		}
	}
}

type indexed struct {
	keys  []string
	items map[string]map[string]any
}

func index(v any, kf string) indexed {
	out := indexed{items: map[string]map[string]any{}}
	arr, _ := v.([]any)
	for _, it := range arr {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		k, _ := m[kf].(string)
		if k == "" {
			continue
		}
		if _, dup := out.items[k]; dup {
			continue
		}
		out.keys = append(out.keys, k)
		out.items[k] = m
	}
	return out
}

// toggled 判断启停字段是否变化，返回 enable 或 disable。
func toggled(a, b map[string]any, fields []string) (string, bool) {
	for _, f := range fields {
		switch f {
		case "enable", "enabled":
			if v, ok := b[f].(bool); ok {
				if v {
					return ActionEnable, true
				}
				return ActionDisable, true
			}
		case "disabled", "disable":
			if v, ok := b[f].(bool); ok {
				if v {
					return ActionDisable, true
				}
				return ActionEnable, true
			}
		}
	}
	return "", false
}

func without(fields []string, drop ...string) []string {
	out := fields[:0:0]
	for _, f := range fields {
		skip := false
		for _, d := range drop {
			if f == d {
				skip = true
				break
			}
		}
		if !skip {
			out = append(out, f)
		}
	}
	return out
}

func clipFields(fields []string) ([]string, int) {
	if len(fields) <= maxFieldNames {
		return fields, 0
	}
	return fields[:maxFieldNames], len(fields) - maxFieldNames
}

// nameOf 返回条目的展示名称，没有名称字段时用 key。
func nameOf(m map[string]any, key string) string {
	for _, f := range nameFields {
		if s, ok := m[f].(string); ok && strings.TrimSpace(s) != "" {
			return clipName(s)
		}
	}
	// Web 站点等以域名列表命名
	if arr, ok := m["domains"].([]any); ok && len(arr) > 0 {
		if s, ok := arr[0].(string); ok && s != "" {
			return clipName(s)
		}
	}
	return key
}

func clipName(s string) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) > 80 {
		return string(r[:80]) + "…"
	}
	return s
}

func joinPath(prefix, k string) string {
	if prefix == "" {
		return k
	}
	return prefix + "/" + k
}

func jsonEqual(a, b any) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return bytes.Equal(ja, jb)
}

// Objects 从一份配置内容中列出全部带稳定标识的对象（含嵌套列表中的条目），用于时间线的对象选择。
func Objects(module string, data []byte) []Object {
	var m map[string]any
	if json.Unmarshal(data, &m) != nil {
		return nil
	}
	var out []Object
	var walk func(prefix, parent string, obj map[string]any)
	walk = func(prefix, parent string, obj map[string]any) {
		keys := make([]string, 0, len(obj))
		for k := range obj {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			kf, ok := isCollection(obj[k])
			if !ok {
				continue
			}
			for _, it := range obj[k].([]any) {
				m := it.(map[string]any)
				key, _ := m[kf].(string)
				id := joinPath(prefix, k) + "/" + key
				name := nameOf(m, key)
				out = append(out, Object{Module: module, ID: id, Kind: k, Name: name, Parent: parent})
				walk(id, name, m)
			}
		}
	}
	walk("", "", m)
	return out
}

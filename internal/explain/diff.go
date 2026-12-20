package explain

// 按对象的配置差异（管理体验第 5 阶段 5C）：恢复备份或回滚历史版本前，说明将新增、修改、删除哪些对象。
//
// 对象按配置中现有的结构识别：顶层（以及对象内一层）由带 key 字段的对象组成的数组视为集合（规则、监听、站点、渠道等），
// 按 key 比对；其余顶层字段（全局设置等）按字段整体比对。只输出对象的 key、名称与变化类型，不输出字段取值，
// 差异说明中不会出现密码、令牌等内容。

import (
	"bytes"
	"encoding/json"
	"sort"
)

// 变化类型
const (
	ChangeAdded     = "added"
	ChangeRemoved   = "removed"
	ChangeModified  = "modified"
	ChangeUnchanged = "unchanged"
	// ChangeKept 表示当前有这个配置文件、备份中没有：恢复时不会改动它
	ChangeKept = "kept"
	// ChangeInvalid 表示备份中的文件不是合法的 JSON
	ChangeInvalid = "invalid"
)

// ObjectChange 是一个对象的变化。
type ObjectChange struct {
	// Collection 为对象所在集合（如 rules、listeners）；Field 非空时为顶层的非集合字段（如 settings），此时 Key 为空
	Collection string `json:"collection,omitempty"`
	Field      string `json:"field,omitempty"`
	Key        string `json:"key,omitempty"`
	Name       string `json:"name,omitempty"`
	Change     string `json:"change"`
	// Children 为对象内集合（如监听下的站点）的变化，只在 Change 为 modified 时给出
	Children []ObjectChange `json:"children,omitempty"`
}

// FileChange 是一个配置文件的变化。
type FileChange struct {
	// Name 为配置名（不含 .json）
	Name    string         `json:"name"`
	Change  string         `json:"change"`
	Objects []ObjectChange `json:"objects,omitempty"`
}

// Summary 统计对象级变化数量（含子对象）。
type Summary struct {
	Added    int `json:"added"`
	Modified int `json:"modified"`
	Removed  int `json:"removed"`
}

// DiffFiles 比较当前配置 cur 与将要写入的配置 next（键为配置名，不含 .json），返回按名称排序的文件变化。
// 只出现在 cur 中的文件标为 kept（恢复只写入备份中的文件）。
func DiffFiles(cur, next map[string][]byte) []FileChange {
	names := map[string]bool{}
	for n := range cur {
		names[n] = true
	}
	for n := range next {
		names[n] = true
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	out := []FileChange{}
	for _, n := range sorted {
		c, inCur := cur[n]
		x, inNext := next[n]
		switch {
		case !inNext:
			out = append(out, FileChange{Name: n, Change: ChangeKept})
		case !inCur:
			fc := FileChange{Name: n, Change: ChangeAdded}
			if !json.Valid(x) {
				fc.Change = ChangeInvalid
			} else {
				fc.Objects = DiffObjects(nil, x)
			}
			out = append(out, fc)
		default:
			out = append(out, diffFile(n, c, x))
		}
	}
	return out
}

func diffFile(name string, cur, next []byte) FileChange {
	if !json.Valid(next) {
		return FileChange{Name: name, Change: ChangeInvalid}
	}
	if jsonEqual(cur, next) {
		return FileChange{Name: name, Change: ChangeUnchanged}
	}
	return FileChange{Name: name, Change: ChangeModified, Objects: DiffObjects(cur, next)}
}

// DiffObjects 比较同一配置文件的两份内容，返回对象级变化（不含未变化的对象）。cur 为空表示全部新增。
func DiffObjects(cur, next []byte) []ObjectChange {
	a, b := topLevel(cur), topLevel(next)
	keys := map[string]bool{}
	for k := range a {
		keys[k] = true
	}
	for k := range b {
		keys[k] = true
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	out := []ObjectChange{}
	for _, k := range sorted {
		av, bv := a[k], b[k]
		if jsonEqual(av, bv) {
			continue
		}
		ca, okA := collection(av)
		cb, okB := collection(bv)
		if (okA || av == nil) && (okB || bv == nil) && (okA || okB) {
			out = append(out, diffCollection(k, ca, cb, 1)...)
			continue
		}
		ch := ChangeModified
		switch {
		case av == nil:
			ch = ChangeAdded
		case bv == nil:
			ch = ChangeRemoved
		}
		out = append(out, ObjectChange{Field: k, Change: ch})
	}
	return out
}

// Summarize 统计变化数量：对象与顶层字段各计一次，子对象另计。
func Summarize(files []FileChange) Summary {
	var s Summary
	var walk func([]ObjectChange)
	walk = func(list []ObjectChange) {
		for _, o := range list {
			switch o.Change {
			case ChangeAdded:
				s.Added++
			case ChangeRemoved:
				s.Removed++
			case ChangeModified:
				s.Modified++
			}
			walk(o.Children)
		}
	}
	for _, f := range files {
		walk(f.Objects)
	}
	return s
}

// keyedObj 是集合中的一个对象：key、显示名与原始内容。
type keyedObj struct {
	key, name string
	raw       json.RawMessage
}

// topLevel 解析为顶层字段；不是 JSON 对象时返回空映射。
func topLevel(b []byte) map[string]json.RawMessage {
	m := map[string]json.RawMessage{}
	if len(b) > 0 {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

// collection 判断取值是否为由带非空 key 的对象组成的数组（空数组也算），返回其中的对象。
func collection(raw json.RawMessage) ([]keyedObj, bool) {
	if len(raw) == 0 || raw[0] != '[' {
		return nil, false
	}
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) != nil {
		return nil, false
	}
	out := make([]keyedObj, 0, len(items))
	for _, it := range items {
		var meta struct {
			Key     string   `json:"key"`
			Name    string   `json:"name"`
			Remark  string   `json:"remark"`
			Domains []string `json:"domains"`
		}
		if it[0] != '{' || json.Unmarshal(it, &meta) != nil || meta.Key == "" {
			return nil, false
		}
		name := meta.Name
		if name == "" && len(meta.Domains) > 0 {
			name = meta.Domains[0]
		}
		if name == "" {
			name = meta.Remark
		}
		out = append(out, keyedObj{key: meta.Key, name: name, raw: it})
	}
	return out, true
}

// diffCollection 按 key 比较集合，depth 为当前层级：第一层修改的对象再比较其内部的集合（如监听下的站点、默认站点不计）。
func diffCollection(name string, a, b []keyedObj, depth int) []ObjectChange {
	byKey := map[string]keyedObj{}
	for _, o := range a {
		byKey[o.key] = o
	}
	seen := map[string]bool{}
	var out []ObjectChange
	for _, o := range b {
		seen[o.key] = true
		old, ok := byKey[o.key]
		switch {
		case !ok:
			out = append(out, ObjectChange{Collection: name, Key: o.key, Name: o.name, Change: ChangeAdded})
		case !jsonEqual(old.raw, o.raw):
			ch := ObjectChange{Collection: name, Key: o.key, Name: o.name, Change: ChangeModified}
			if depth == 1 {
				ch.Children = nestedChanges(old.raw, o.raw)
			}
			out = append(out, ch)
		}
	}
	for _, o := range a {
		if !seen[o.key] {
			out = append(out, ObjectChange{Collection: name, Key: o.key, Name: o.name, Change: ChangeRemoved})
		}
	}
	return out
}

// nestedChanges 比较两个对象内部的集合字段（如 sites），返回子对象的变化。
func nestedChanges(a, b json.RawMessage) []ObjectChange {
	ma, mb := topLevel(a), topLevel(b)
	keys := map[string]bool{}
	for k := range ma {
		keys[k] = true
	}
	for k := range mb {
		keys[k] = true
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	var out []ObjectChange
	for _, k := range sorted {
		ca, okA := collection(ma[k])
		cb, okB := collection(mb[k])
		if !(okA || okB) || jsonEqual(ma[k], mb[k]) {
			continue
		}
		out = append(out, diffCollection(k, ca, cb, 2)...)
	}
	return out
}

// jsonEqual 按语义比较两段 JSON（忽略空白与字段顺序）；两者都为空时相等。
func jsonEqual(a, b []byte) bool {
	if len(a) == 0 || len(b) == 0 {
		return len(a) == len(b)
	}
	if bytes.Equal(a, b) {
		return true
	}
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	xb, _ := json.Marshal(x)
	yb, _ := json.Marshal(y)
	return bytes.Equal(xb, yb)
}

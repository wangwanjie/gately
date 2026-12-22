package crud

import (
	"net/http"
	"reflect"
	"slices"
	"sync"
)

// ops 是接口处理逻辑（engine）对条目列表的全部访问，条目以 *T 装在 any 里传递。
//
// 处理逻辑只写一份、与条目类型无关：此前每种条目类型各实例化一整套增删改查处理函数，
// 三十多种条目类型在程序里约占 0.9 MB 代码（另有同量级的函数元数据）。现在每种类型只实例化
// 下面这些一两行的转接方法，处理流程（加锁、校验、保存失败回滚、写响应）都在 engine 中。
// 除 opMu 外，所有方法都要求调用方持有 Mu。
type ops interface {
	opMu() *sync.Mutex
	opLen() int
	// opKeyAt 返回第 i 个条目的 key
	opKeyAt(i int) string
	// opPtrAt 返回指向第 i 个条目的 *T，修改会直接作用于列表
	opPtrAt(i int) any
	// opCopyAt 返回第 i 个条目的副本（新分配的 *T）
	opCopyAt(i int) any
	// opNew 返回新的零值条目 *T
	opNew() any
	// opSetAt 把第 i 个条目替换为 p 指向的值
	opSetAt(i int, p any)
	// opInsertAt 把 p 指向的值插入到第 at 个位置
	opInsertAt(at int, p any)
	opDeleteAt(i int)
	// opSnapshot 返回列表的副本，供 opRestore 回滚
	opSnapshot() any
	opRestore(snapshot any)
	// opReorder 按下标顺序重排列表（idx 为原列表下标的一个排列）
	opReorder(idx []int)
	// opDrop 删除 key 在 drop 中的条目，其余保持顺序
	opDrop(drop map[string]bool)

	opKey(p any) *string
	opEnabled(p any) *bool
	// opGroup 返回分组字段指针；没有提供 Group 时不会被调用
	opGroup(p any) *string
	opHasGroup() bool
	opHasSecrets() bool
	opMax() int

	opSave() error
	opValidate(p any) error
	opCheck(p any) error
	opCheckEnable(p any) error
	opMerge(old, p any)
	opView(p any) any
	opChanged(key string)
	opRemoved(key string)
	opBeforeRemove(p any) error
	opSecrets(p any) map[string]string
	opSecretsGuard(w http.ResponseWriter, r *http.Request) bool
	opCopy(src, dst any)
	opAuthorize(r *http.Request, old, p any) error
	// opViewOnly 返回视图独有的顶层 JSON 键（见 decodeLocked），sample 为 nil 时不计算
	opViewOnly(sample any) map[string]bool
}

func (c *Collection[T]) opMu() *sync.Mutex { return c.Mu }
func (c *Collection[T]) opLen() int        { return len(*c.Items) }

func (c *Collection[T]) opKeyAt(i int) string {
	return *c.Key(&(*c.Items)[i])
}

func (c *Collection[T]) opPtrAt(i int) any { return &(*c.Items)[i] }

func (c *Collection[T]) opCopyAt(i int) any {
	v := (*c.Items)[i]
	return &v
}

func (c *Collection[T]) opNew() any { return new(T) }

func (c *Collection[T]) opSetAt(i int, p any) { (*c.Items)[i] = *p.(*T) }

func (c *Collection[T]) opInsertAt(at int, p any) {
	*c.Items = slices.Insert(*c.Items, at, *p.(*T))
}

func (c *Collection[T]) opDeleteAt(i int) { *c.Items = slices.Delete(*c.Items, i, i+1) }

func (c *Collection[T]) opSnapshot() any { return slices.Clone(*c.Items) }

func (c *Collection[T]) opRestore(snapshot any) { *c.Items = snapshot.([]T) }

func (c *Collection[T]) opReorder(idx []int) {
	out := make([]T, 0, len(idx))
	for _, i := range idx {
		out = append(out, (*c.Items)[i])
	}
	*c.Items = out
}

func (c *Collection[T]) opDrop(drop map[string]bool) {
	kept := make([]T, 0, len(*c.Items))
	for i := range *c.Items {
		if !drop[*c.Key(&(*c.Items)[i])] {
			kept = append(kept, (*c.Items)[i])
		}
	}
	*c.Items = kept
}

func (c *Collection[T]) opKey(p any) *string    { return c.Key(p.(*T)) }
func (c *Collection[T]) opEnabled(p any) *bool  { return c.Enabled(p.(*T)) }
func (c *Collection[T]) opGroup(p any) *string  { return c.Group(p.(*T)) }
func (c *Collection[T]) opHasGroup() bool       { return c.Group != nil }
func (c *Collection[T]) opHasSecrets() bool     { return c.Secrets != nil }
func (c *Collection[T]) opMax() int             { return c.Max }
func (c *Collection[T]) opSave() error          { return c.Save() }
func (c *Collection[T]) opValidate(p any) error { return c.Validate(p.(*T)) }
func (c *Collection[T]) opChanged(key string)   { callKey(c.Changed, key) }
func (c *Collection[T]) opRemoved(key string)   { callKey(c.Removed, key) }
func (c *Collection[T]) opCheck(p any) error    { return callErr(c.Check, p.(*T)) }
func (c *Collection[T]) opCheckEnable(p any) error {
	return callErr(c.CheckEnable, p.(*T))
}

func (c *Collection[T]) opBeforeRemove(p any) error { return callErr(c.BeforeRemove, p.(*T)) }

func (c *Collection[T]) opMerge(old, p any) {
	if c.Merge != nil {
		c.Merge(old.(*T), p.(*T))
	}
}

// opView 把条目转换为输出结构；没有提供 View 时输出条目本身。
func (c *Collection[T]) opView(p any) any {
	if c.View != nil {
		return c.View(p.(*T))
	}
	return p
}

func (c *Collection[T]) opSecrets(p any) map[string]string { return c.Secrets(p.(*T)) }

func (c *Collection[T]) opSecretsGuard(w http.ResponseWriter, r *http.Request) bool {
	return c.SecretsGuard == nil || c.SecretsGuard(w, r)
}

func (c *Collection[T]) opCopy(src, dst any) {
	if c.Copy != nil {
		c.Copy(src.(*T), dst.(*T))
	}
}

// opAuthorize 调用 Authorize；old 为 nil 时（新增、复制）以类型化的 nil 传入，与原先的 *T(nil) 一致。
func (c *Collection[T]) opAuthorize(r *http.Request, old, p any) error {
	if c.Authorize == nil {
		return nil
	}
	var o *T
	if old != nil {
		o = old.(*T)
	}
	return c.Authorize(r, o, p.(*T))
}

// opViewOnly 按 View 对 sample 的输出类型计算一次视图独有的键后缓存。
func (c *Collection[T]) opViewOnly(sample any) map[string]bool {
	if c.viewOnlyDone || c.View == nil || sample == nil {
		return c.viewOnly
	}
	c.viewOnlyDone = true
	c.viewOnly = ViewOnlyKeys(reflect.TypeOf(c.View(sample.(*T))), reflect.TypeFor[T]())
	return c.viewOnly
}

// callKey 在回调非 nil 时调用；callErr 在回调为 nil 时返回 nil。
func callKey(f func(string), key string) {
	if f != nil {
		f(key)
	}
}

func callErr[T any](f func(*T) error, p *T) error {
	if f == nil {
		return nil
	}
	return f(p)
}

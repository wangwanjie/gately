package crud

import (
	"net/http"

	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/module"
)

// engine 实现集合的全部接口处理函数，与条目类型无关，经 ops 访问条目（见 ops.go）。
type engine struct {
	o ops
}

// register 在 path 下注册全部接口；item 为条目零值的 *T，list 为空的 []T，只用于接口文档。
func (e *engine) register(r module.Router, path string, item, list any) {
	r.HandleFunc("GET "+path, e.list)
	r.HandleFunc("POST "+path, e.create)
	r.HandleFunc("POST "+path+"/{key}/copy", e.copyItem)
	r.HandleFunc("PUT "+path+"/{key}", e.update)
	r.HandleFunc("DELETE "+path+"/{key}", e.remove)
	r.HandleFunc("PUT "+path+"/{key}/enable", e.enable)
	r.HandleFunc("PUT "+path+"-order", e.order)
	r.HandleFunc("PUT "+path+"-enable", e.batchEnable)
	r.HandleFunc("POST "+path+"-delete", e.batchDelete)

	// 登记接口文档：列表返回条目数组，新增与修改的请求体为条目本身
	module.DocOf(r, "GET "+path, module.Doc{Summary: "列表", Resp: list})
	module.DocOf(r, "POST "+path, module.Doc{Summary: "新增", Req: item, Resp: item})
	module.DocOf(r, "POST "+path+"/{key}/copy", module.Doc{Summary: "复制", Req: item, Resp: item})
	module.DocOf(r, "PUT "+path+"/{key}", module.Doc{Summary: "修改", Req: item, Resp: item})
	module.DocOf(r, "DELETE "+path+"/{key}", module.Doc{Summary: "删除"})
	module.DocOf(r, "PUT "+path+"/{key}/enable", module.Doc{Summary: "启用或停用", Req: &enableRequest{}})
	module.DocOf(r, "PUT "+path+"-order", module.Doc{Summary: "调整排序", Req: &orderRequest{}})
	module.DocOf(r, "PUT "+path+"-enable", module.Doc{Summary: "批量启用或停用", Req: &batchEnableRequest{}})
	module.DocOf(r, "POST "+path+"-delete", module.Doc{Summary: "批量删除", Req: &batchDeleteRequest{}})
	if e.o.opHasGroup() {
		r.HandleFunc("PUT "+path+"-group", e.setGroup)
		module.DocOf(r, "PUT "+path+"-group", module.Doc{Summary: "批量设置分组", Req: &groupRequest{}})
	}
	if e.o.opHasSecrets() {
		r.HandleFunc("GET "+path+"/{key}/secrets", e.secrets)
		module.DocOf(r, "GET "+path+"/{key}/secrets", module.Doc{Summary: "查看密钥明文", Resp: map[string]string{}})
	}
}

// index 返回 key 对应条目的下标，不存在时返回 -1。调用方需持有 Mu。
func (e *engine) index(key string) int {
	for i, n := 0, e.o.opLen(); i < n; i++ {
		if e.o.opKeyAt(i) == key {
			return i
		}
	}
	return -1
}

// find 返回 key 对应条目的 *T，不存在时返回 nil。调用方需持有 Mu。
func (e *engine) find(key string) any {
	i := e.index(key)
	if i < 0 {
		return nil
	}
	return e.o.opPtrAt(i)
}

func (e *engine) lock() {
	e.o.opMu().Lock()
}

func (e *engine) unlock() {
	e.o.opMu().Unlock()
}

func (e *engine) secrets(w http.ResponseWriter, r *http.Request) {
	if !e.o.opSecretsGuard(w, r) {
		return
	}
	e.lock()
	defer e.unlock()
	it := e.find(r.PathValue("key"))
	if it == nil {
		httpx.Error(w, http.StatusNotFound, "条目不存在")
		return
	}
	httpx.OK(w, e.o.opSecrets(it))
}

func (e *engine) list(w http.ResponseWriter, r *http.Request) {
	e.lock()
	defer e.unlock()
	n := e.o.opLen()
	out := make([]any, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, e.o.opView(e.o.opPtrAt(i)))
	}
	httpx.OK(w, out)
}

func (e *engine) create(w http.ResponseWriter, r *http.Request) {
	data, err := httpx.ReadBody(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	// 与修改、复制一样持锁校验：部分模块的校验会读取模块配置（例如 Web 服务检查引用的 IP 列表是否存在）
	e.lock()
	defer e.unlock()
	// 没有已有条目时无从得知视图结构，此时不忽略任何键（新增的条目通常来自空白表单，不带展示字段）
	var sample any
	if e.o.opLen() > 0 {
		sample = e.o.opPtrAt(0)
	}
	it := e.o.opNew()
	if err := e.decodeLocked(data, it, sample); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	// 新条目的 key 由服务端分配。请求体若带了已有条目的 key，校验时会被当成修改该条目，
	// 例如沿用其服务端密钥（Web 服务监听的 ECH 私钥、站点用户密码），校验前先清空
	*e.o.opKey(it) = ""
	if err := e.o.opValidate(it); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if !e.authorizeLocked(w, r, nil, it) {
		return
	}
	e.insertLocked(w, it, e.o.opLen())
}

// copyItem 以路径中的条目为模板新增：请求体为新条目（通常是在模板基础上修改过的内容），
// 仍为占位符的密钥由 Copy 沿用模板的值。新条目排在模板之后，其余校验与新增相同。
func (e *engine) copyItem(w http.ResponseWriter, r *http.Request) {
	data, err := httpx.ReadBody(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	// 沿用模板的密钥等同于取得密钥的使用权（例如把副本指向别的主机），与查看明文一样先过门禁，
	// 如 Web 终端的二次验证。门禁会读取模块配置，须在加锁前调用
	if !e.o.opSecretsGuard(w, r) {
		return
	}
	key := r.PathValue("key")
	e.lock()
	defer e.unlock()
	src := e.find(key)
	if src == nil {
		httpx.Error(w, http.StatusNotFound, "条目不存在")
		return
	}
	it := e.o.opNew()
	if err := e.decodeLocked(data, it, src); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	e.o.opCopy(src, it)
	if err := e.o.opValidate(it); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if !e.authorizeLocked(w, r, nil, it) {
		return
	}
	e.insertLocked(w, it, e.index(key)+1)
}

// authorizeLocked 调用 Authorize，拒绝时写入 403 并返回 false。调用方需持有 Mu。
func (e *engine) authorizeLocked(w http.ResponseWriter, r *http.Request, old, it any) bool {
	if err := e.o.opAuthorize(r, old, it); err != nil {
		httpx.Error(w, http.StatusForbidden, "%v", err)
		return false
	}
	return true
}

// insertLocked 检查数量上限与引用后，为已校验的条目分配新 key 并插入到 at 位置，保存失败时回滚。调用方需持有 Mu。
func (e *engine) insertLocked(w http.ResponseWriter, it any, at int) {
	if max := e.o.opMax(); max > 0 && e.o.opLen() >= max {
		httpx.Error(w, http.StatusBadRequest, "最多只能添加 %d 条", max)
		return
	}
	// 新条目的 key 由服务端分配，请求体中的 key 不参与检查，免得 Check 把新条目当成已有条目而跳过比较
	*e.o.opKey(it) = ""
	if err := e.o.opCheck(it); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	key := NewKey()
	*e.o.opKey(it) = key
	e.o.opInsertAt(at, it)
	if err := e.o.opSave(); err != nil {
		e.o.opDeleteAt(at)
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	e.o.opChanged(key)
	httpx.OK(w, e.o.opView(e.find(key)))
}

func (e *engine) update(w http.ResponseWriter, r *http.Request) {
	data, err := httpx.ReadBody(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	key := r.PathValue("key")
	e.lock()
	defer e.unlock()
	i := e.index(key)
	if i < 0 {
		httpx.Error(w, http.StatusNotFound, "条目不存在")
		return
	}
	it := e.o.opNew()
	if err := e.decodeLocked(data, it, e.o.opPtrAt(i)); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	old := e.o.opCopyAt(i)
	// 以路径中的 key 为准（请求体通常不带 key），校验与检查时条目已带上自己的 key，可以据此排除自身
	*e.o.opKey(it) = key
	e.o.opMerge(old, it)
	if err := e.o.opValidate(it); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if !e.authorizeLocked(w, r, old, it) {
		return
	}
	if err := e.o.opCheck(it); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	*e.o.opKey(it) = key
	e.o.opSetAt(i, it)
	if err := e.o.opSave(); err != nil {
		e.o.opSetAt(i, old)
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	e.o.opChanged(key)
	httpx.OK(w, e.o.opView(e.o.opPtrAt(i)))
}

func (e *engine) remove(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	e.lock()
	defer e.unlock()
	i := e.index(key)
	if i < 0 {
		httpx.Error(w, http.StatusNotFound, "条目不存在")
		return
	}
	if err := e.o.opBeforeRemove(e.o.opPtrAt(i)); err != nil {
		httpx.Error(w, http.StatusConflict, "%v", err)
		return
	}
	old := e.o.opSnapshot()
	e.o.opDeleteAt(i)
	if err := e.o.opSave(); err != nil {
		e.o.opRestore(old)
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	e.o.opRemoved(key)
	httpx.OK(w, map[string]bool{"ok": true})
}

type enableRequest struct {
	Enable bool `json:"enable"`
}

func (e *engine) enable(w http.ResponseWriter, r *http.Request) {
	var req enableRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	key := r.PathValue("key")
	e.lock()
	defer e.unlock()
	it := e.find(key)
	if it == nil {
		httpx.Error(w, http.StatusNotFound, "条目不存在")
		return
	}
	en := e.o.opEnabled(it)
	prev := *en
	*en = req.Enable
	if req.Enable {
		if err := e.o.opCheckEnable(it); err != nil {
			*en = prev
			httpx.Error(w, http.StatusBadRequest, "%v", err)
			return
		}
	}
	if err := e.o.opSave(); err != nil {
		*en = prev
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	e.o.opChanged(key)
	httpx.OK(w, map[string]bool{"ok": true})
}

type orderRequest struct {
	Keys []string `json:"keys"`
}

func (e *engine) order(w http.ResponseWriter, r *http.Request) {
	var req orderRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	e.lock()
	defer e.unlock()
	if len(req.Keys) != e.o.opLen() {
		httpx.Error(w, http.StatusBadRequest, "排序列表与条目数量不一致")
		return
	}
	idx := make([]int, 0, len(req.Keys))
	seen := map[string]bool{}
	for _, k := range req.Keys {
		i := e.index(k)
		if i < 0 || seen[k] {
			httpx.Error(w, http.StatusBadRequest, "排序列表包含未知或重复条目 %s", k)
			return
		}
		seen[k] = true
		idx = append(idx, i)
	}
	old := e.o.opSnapshot()
	e.o.opReorder(idx)
	if err := e.o.opSave(); err != nil {
		e.o.opRestore(old)
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	httpx.OK(w, map[string]bool{"ok": true})
}

type groupRequest struct {
	Keys []string `json:"keys"`
	// Group 为目标分组名称，留空表示移出分组
	Group string `json:"group"`
}

// setGroup 把多个条目移到同一分组，条目顺序不变
func (e *engine) setGroup(w http.ResponseWriter, r *http.Request) {
	var req groupRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if len(req.Keys) == 0 {
		httpx.Error(w, http.StatusBadRequest, "请选择要设置分组的条目")
		return
	}
	if err := NormalizeGroup(&req.Group); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	e.lock()
	defer e.unlock()
	idx := make([]int, 0, len(req.Keys))
	for _, k := range req.Keys {
		i := e.index(k)
		if i < 0 {
			httpx.Error(w, http.StatusNotFound, "条目 %s 不存在", k)
			return
		}
		idx = append(idx, i)
	}
	old := e.o.opSnapshot()
	for _, i := range idx {
		*e.o.opGroup(e.o.opPtrAt(i)) = req.Group
	}
	if err := e.o.opSave(); err != nil {
		e.o.opRestore(old)
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	httpx.OK(w, map[string]bool{"ok": true})
}

type batchEnableRequest struct {
	Keys   []string `json:"keys"`
	Enable bool     `json:"enable"`
}

// batchEnable 批量启停：先确认全部条目存在，再统一修改并保存一次；只对状态真正变化的条目调用 Changed。
func (e *engine) batchEnable(w http.ResponseWriter, r *http.Request) {
	var req batchEnableRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	keys, err := BatchKeys(req.Keys)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	e.lock()
	defer e.unlock()
	its := make([]any, 0, len(keys))
	for _, k := range keys {
		it := e.find(k)
		if it == nil {
			httpx.Error(w, http.StatusNotFound, "条目 %s 不存在", k)
			return
		}
		its = append(its, it)
	}
	var changed []string
	var prev []bool
	for i, it := range its {
		en := e.o.opEnabled(it)
		if *en != req.Enable {
			changed = append(changed, keys[i])
			prev = append(prev, *en)
			*en = req.Enable
		}
	}
	// restore 撤销本次批量启停
	restore := func() {
		for i, k := range changed {
			*e.o.opEnabled(e.find(k)) = prev[i]
		}
	}
	if req.Enable {
		for _, k := range changed {
			if err := e.o.opCheckEnable(e.find(k)); err != nil {
				restore()
				httpx.Error(w, http.StatusBadRequest, "%v", err)
				return
			}
		}
	}
	if len(changed) > 0 {
		if err := e.o.opSave(); err != nil {
			restore()
			httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
			return
		}
		for _, k := range changed {
			e.o.opChanged(k)
		}
	}
	httpx.OK(w, map[string]int{"changed": len(changed)})
}

type batchDeleteRequest struct {
	Keys []string `json:"keys"`
}

// batchDelete 批量删除：任一条目不存在或被拒绝删除（BeforeRemove 返回错误）时都不删除，错误信息中带上条目 key。
func (e *engine) batchDelete(w http.ResponseWriter, r *http.Request) {
	var req batchDeleteRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	keys, err := BatchKeys(req.Keys)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	e.lock()
	defer e.unlock()
	for _, k := range keys {
		it := e.find(k)
		if it == nil {
			httpx.Error(w, http.StatusNotFound, "条目 %s 不存在", k)
			return
		}
		if err := e.o.opBeforeRemove(it); err != nil {
			httpx.Error(w, http.StatusConflict, "%v", err)
			return
		}
	}
	drop := map[string]bool{}
	for _, k := range keys {
		drop[k] = true
	}
	old := e.o.opSnapshot()
	e.o.opDrop(drop)
	if err := e.o.opSave(); err != nil {
		e.o.opRestore(old)
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	for _, k := range keys {
		e.o.opRemoved(k)
	}
	httpx.OK(w, map[string]int{"deleted": len(keys)})
}

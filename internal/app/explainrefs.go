package app

// 引用与变更影响（管理体验第 5 阶段 5A）：删除或停用 WAF 实例、Web 服务监听、站点、通知渠道前，列出引用它们的对象及影响；
// 删除或停用通知规则前，列出之后不再有任何规则推送的事件类型。
// 计算在 internal/explain 中完成，这里读取各模块的配置文件并标出当前实例未提供的模块（未编译进来或已关闭）。
// 只读：只读账号也可调用；令牌需具备所涉模块的读权限（见 apitoken.Required）。

import (
	"net/http"

	"github.com/wangwanjie/gately/internal/explain"
	"github.com/wangwanjie/gately/internal/httpx"
)

// handleRefs 处理 GET /api/system/refs/{kind}/{key}。
func (a *App) handleRefs(w http.ResponseWriter, r *http.Request) {
	kind, key := r.PathValue("kind"), r.PathValue("key")
	mods := explain.Modules(kind)
	if mods == nil {
		httpx.Error(w, http.StatusBadRequest, "不支持的对象类型 %s", kind)
		return
	}
	httpx.OK(w, a.refsImpact(kind, key))
}

// refsImpact 读取所需模块的配置并计算影响。
func (a *App) refsImpact(kind, key string) explain.Impact {
	mods := explain.Modules(kind)
	cfgs := map[string][]byte{}
	var unavailable []string
	for _, mod := range mods {
		if !explain.SharedConfig(mod) && !a.moduleAvailable(mod) {
			unavailable = append(unavailable, mod)
		}
		// 关闭的模块配置文件仍在，其中的引用照常列出（重新开启后生效）；读取失败按没有配置处理
		if b, err := a.store.ReadRaw(mod); err == nil {
			cfgs[mod] = b
		}
	}
	return explain.Analyze(cfgs, kind, key, unavailable)
}

// moduleAvailable 判断模块是否编译进来且已开启。
func (a *App) moduleAvailable(id string) bool {
	for _, e := range a.modules {
		if e.mod.ID() == id {
			return e.enabled
		}
	}
	return false
}

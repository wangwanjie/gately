package app

import (
	"net/http"
	"strings"

	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/module"
)

// healthDefaultModules 是未指定 modules 参数时检查的模块：承载访问流量的数据面模块，
// 供 keepalived、负载均衡器与容器健康检查判断本机能否继续提供服务。未开启或未编入的模块跳过。
var healthDefaultModules = []string{"webservice", "portforward", "protoroute"}

// healthMaxModules 限制 modules 参数中的模块数量。
const healthMaxModules = 64

// healthResp 是健康检查的响应体。只有状态，不含模块名称、错误原因与版本等信息：接口免登录，不能借此探测本机配置。
type healthResp struct {
	// Status 为 ok 或 unavailable
	Status string `json:"status"`
}

// handleHealth 免登录的健康检查：本机数据面正常时返回 200，否则返回 503。
// 判断依据是各模块总览摘要中有无 error 级别的项（例如监听失败），与总览页的红色状态一致。
// modules 参数为逗号分隔的模块 ID，指定要检查的模块：列出的模块未开启或不存在时视为不可用；
// 参数存在但为空时只检查进程与管理界面能否响应。
// 接口挂在 accessControl 之内，封禁、仅限内网访问、安全入口与隐藏管理端口照常生效；设置了安全入口时，
// 带任意有效 API 令牌即可越过入口。
func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	ids, explicit := healthModules(r)
	ok := true
	if !explicit {
		for _, id := range healthDefaultModules {
			e := a.moduleEntry(id)
			if e == nil || !e.enabled {
				continue
			}
			if summaryHasError(e.mod) {
				ok = false
				break
			}
		}
	} else if len(ids) > healthMaxModules {
		httpx.Error(w, http.StatusBadRequest, "modules 参数最多 %d 个模块", healthMaxModules)
		return
	} else {
		for _, id := range ids {
			e := a.moduleEntry(id)
			// 明确要求检查的模块未开启或不存在，同样说明本机无法提供对应服务
			if e == nil || !e.enabled || summaryHasError(e.mod) {
				ok = false
				break
			}
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	if !ok {
		httpx.WriteJSON(w, http.StatusServiceUnavailable, healthResp{Status: "unavailable"})
		return
	}
	httpx.OK(w, healthResp{Status: "ok"})
}

// healthModules 解析 modules 参数。explicit 为请求是否带了该参数；带了但为空时返回空列表。
func healthModules(r *http.Request) (ids []string, explicit bool) {
	q := r.URL.Query()
	if _, ok := q["modules"]; !ok {
		return nil, false
	}
	for _, part := range strings.Split(q.Get("modules"), ",") {
		if id := strings.TrimSpace(part); id != "" {
			ids = append(ids, id)
		}
	}
	return ids, true
}

// moduleEntry 按 ID 查找已编入的模块，找不到时返回 nil。
func (a *App) moduleEntry(id string) *moduleEntry {
	for _, e := range a.modules {
		if e.mod.ID() == id {
			return e
		}
	}
	return nil
}

// summaryHasError 判断模块总览摘要中是否有 error 级别的项；不提供摘要的模块视为正常。
func summaryHasError(m module.Module) bool {
	sm, ok := m.(module.Summarizer)
	if !ok {
		return false
	}
	for _, it := range sm.Summary() {
		if it.Level == "error" {
			return true
		}
	}
	return false
}

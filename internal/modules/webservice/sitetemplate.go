package webservice

// 以现有站点为模板（管理体验第 5 阶段 5C 的模板复用）：快速建站时选一个已有的反向代理站点，沿用它的访问控制、WAF、
// 超时、请求头、缓存等设置，只换域名与后端。模板就是站点配置本身（Site 的 JSON 结构），去掉标识站点与只属于该站点的字段：
// key、名称、域名、后端、分组、启用状态，以及账号密码、分享链接、分路径与按用户分流（后端地址随应用而变）、
// 站点图标与放行入口等。账号密码等密钥不出现在模板中，管理界面需要时另行设置。

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/wangwanjie/gately/internal/httpx"
)

// templateOmit 是从站点配置生成模板时去掉的字段（JSON 名称），按类别说明：
var templateOmit = []string{
	// 标识与归属：新站点自有
	"key", "name", "enable", "group", "domains", "targets", "remark",
	// 密钥与只属于该站点的凭据
	"users", "shareLinks",
	// 随应用而变的后端：分路径、按用户分流的后端地址；出站代理可能带账号密码
	"locations", "userRoutes", "upstreamProxy",
	// 站点自有的文件与入口
	"favicon", "robots", "robotsText", "knockGrant",
	// 其他站点类型的设置（模板只用于反向代理站点）
	"redirectTo", "redirectCode", "keepPath", "root", "listDir", "cleanUrls", "notFoundPage", "spaFallback", "panel", "text", "contentType", "statusCode",
	// 旧版字段，保存时已并入 identityHeaders
	"userHeader",
}

// SiteTemplateView 是一个可作为模板的现有站点。
type SiteTemplateView struct {
	Listener     string `json:"listener"`
	ListenerName string `json:"listenerName"`
	Key          string `json:"key"`
	Name         string `json:"name"`
	// Site 为可沿用的站点设置，结构与站点配置相同（只含沿用的字段）
	Site map[string]any `json:"site"`
	// Omitted 为模板中去掉、但该站点实际设置了的字段（如 users、locations），管理界面据此提示需要另行设置
	Omitted []string `json:"omitted"`
}

// handleSiteTemplates 处理 GET /site-templates：列出全部反向代理站点（不含默认站点）可沿用的设置。只读。
func (m *Module) handleSiteTemplates(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	listeners := append([]Listener{}, m.cfg.Listeners...)
	m.mu.Unlock()
	out := []SiteTemplateView{}
	for _, l := range listeners {
		for _, s := range l.Sites {
			if s.Type != TypeProxy {
				continue
			}
			v, err := siteTemplate(s)
			if err != nil {
				continue
			}
			v.Listener, v.ListenerName = l.Key, l.Name
			out = append(out, v)
		}
	}
	httpx.OK(w, out)
}

// siteTemplate 把站点配置转换为模板：按 JSON 结构去掉 templateOmit 中的字段，并记下其中实际设置了的字段。
func siteTemplate(s Site) (SiteTemplateView, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return SiteTemplateView{}, err
	}
	var all map[string]any
	if err := json.Unmarshal(b, &all); err != nil {
		return SiteTemplateView{}, err
	}
	v := SiteTemplateView{Key: s.Key, Name: siteLabel(s), Omitted: []string{}}
	for _, k := range templateOmit {
		// 记下该站点实际设置过、模板没有带上的字段（标识类字段与其他站点类型的字段不提示）
		switch k {
		case "users", "shareLinks", "locations", "userRoutes", "upstreamProxy", "favicon", "robots", "robotsText", "knockGrant":
			if setValue(all[k]) {
				v.Omitted = append(v.Omitted, k)
			}
		}
		delete(all, k)
	}
	v.Site = all
	return v, nil
}

// setValue 判断 JSON 取值是否为非空（非零值、非空串、非空数组或含非零字段的对象）。
func setValue(x any) bool {
	switch t := x.(type) {
	case nil:
		return false
	case bool:
		return t
	case float64:
		return t != 0
	case string:
		return strings.TrimSpace(t) != ""
	case []any:
		return len(t) > 0
	case map[string]any:
		for _, v := range t {
			if setValue(v) {
				return true
			}
		}
		return false
	}
	return true
}

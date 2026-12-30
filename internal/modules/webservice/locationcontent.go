package webservice

import (
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// apply 把分路径规则的内容设置套到站点上，得到只用于生成该路径内容的站点：响应头、错误页等沿用站点。
func (l *Location) apply(s Site) Site {
	s.Type = l.Action
	s.Panel = l.Panel
	s.RedirectTo, s.RedirectCode, s.KeepPath = l.RedirectTo, l.RedirectCode, l.KeepPath
	s.Root, s.ListDir, s.CleanURLs, s.SPAFallback, s.NotFoundPage = l.Root, l.ListDir, l.CleanURLs, l.SPAFallback, l.NotFoundPage
	s.Text, s.ContentType, s.StatusCode = l.Text, l.ContentType, l.StatusCode
	return s
}

// validateContent 校验直接输出内容的分路径规则，规则与同类型站点相同；只保留所选处理方式用到的字段。
func (l *Location) validateContent(site *Site) error {
	s := l.apply(*site)
	s.fillDefaults()
	out := Location{Prefix: l.Prefix, Targets: []string{}, RequestHeaders: []string{}}
	var err error
	switch l.Action {
	case TypePanel:
		err = s.validatePanelRef()
		out.LocationContent = LocationContent{Action: l.Action, Panel: s.Panel}
	case TypeRedirect:
		err = s.validateRedirect()
		out.StripPrefix = l.StripPrefix && s.KeepPath
		out.LocationContent = LocationContent{Action: l.Action, RedirectTo: s.RedirectTo, RedirectCode: s.RedirectCode, KeepPath: s.KeepPath}
	case TypeStatic:
		err = s.validateStatic()
		out.LocationContent = LocationContent{Action: l.Action, Root: s.Root, ListDir: s.ListDir, CleanURLs: s.CleanURLs, SPAFallback: s.SPAFallback, NotFoundPage: s.NotFoundPage}
	case TypeText:
		err = s.validateText()
		out.LocationContent = LocationContent{Action: l.Action, Text: s.Text, ContentType: s.ContentType, StatusCode: s.StatusCode}
	default:
		return fmt.Errorf("路径 %s 的处理方式 %q 无效", l.Prefix, l.Action)
	}
	if err != nil {
		return fmt.Errorf("路径 %s：%w", l.Prefix, err)
	}
	*l = out
	return nil
}

// contentLocation 返回直接输出内容的分路径处理器，处理过程与同类型站点共用。
func (h *siteHandler) contentLocation(loc Location) http.Handler {
	h.hasContentLocation = true
	s := loc.apply(h.site)
	// 加载配置不经过校验，手工编辑的配置缺状态码等字段时补默认值
	s.fillDefaults()
	switch loc.Action {
	case TypePanel:
		h.hasPanelLocation = true
		return h.newPanel(s, locationBase(loc.Prefix))
	case TypeRedirect:
		return stripRequestPrefix(stripPrefixOf(loc), h.newRedirect(s))
	case TypeStatic:
		return withTrailingSlash(locationBase(loc.Prefix), stripRequestPrefix(loc.Prefix, h.newStatic(s)))
	case TypeText:
		return h.newText(s)
	}
	// 手工编辑的配置写了未知的处理方式：不猜测，返回 404
	return h.denyLocation(locationDenyNotFound)
}

// stripRequestPrefix 去掉请求路径的前缀后交给 next，prefix 为空时原样返回 next。
func stripRequestPrefix(prefix string, next http.Handler) http.Handler {
	if prefix == "" || prefix == "/" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 复制后再改，访问日志等仍使用访客请求的路径
		r2 := r.Clone(r.Context())
		stripLocationPrefix(r2.URL, prefix)
		next.ServeHTTP(w, r2)
	})
}

// withTrailingSlash 把恰好访问 base 的请求跳转到 base/：静态页面中的相对地址以它为准，少了斜杠会落到上一级路径。
// 与标准库的文件服务一样写相对地址，前面还有反向代理改写路径时也成立。
func withTrailingSlash(base string, next http.Handler) http.Handler {
	if base == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") || cleanReqPath(r.URL.Path) != base {
			next.ServeHTTP(w, r)
			return
		}
		to := "./" + (&url.URL{Path: path.Base(base)}).EscapedPath() + "/"
		if r.URL.RawQuery != "" {
			to += "?" + r.URL.RawQuery
		}
		w.Header().Set("Location", to)
		w.WriteHeader(http.StatusMovedPermanently)
	})
}

func newLocationStats() *upstreamStats {
	return &upstreamStats{recent: newRecentIPs()}
}

// serve 处理命中该规则的请求。由 Gately 直接处理的规则在这里计数，字节数随写出响应登记（见 statusRecorder.Write）；
// 转发到后端的规则统计在后端上。
func (l *locationHandler) serve(w http.ResponseWriter, r *http.Request) {
	if l.stats != nil {
		now := time.Now().Unix()
		l.stats.requests.Add(1)
		l.stats.rate.add(now, 1, 0)
		if a, ok := r.Context().Value(ctxKeyActiveReq{}).(*activeReq); ok {
			a.locStats.Store(l.stats)
			l.stats.recent.touch(a.client.Addr(), now)
		}
	}
	l.handler.ServeHTTP(w, r)
}

// bypassCacheForContent 让直接输出内容的分路径规则不经过响应缓存：导航面板随访客变化，静态文件改动后应立即生效。
func (h *siteHandler) bypassCacheForContent(cached http.Handler) http.Handler {
	if !h.hasContentLocation {
		return cached
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if l := matchLocation(h.locations, r.URL.Path); l != nil && l.action != "" {
			h.uncached.ServeHTTP(w, r)
			return
		}
		cached.ServeHTTP(w, r)
	})
}

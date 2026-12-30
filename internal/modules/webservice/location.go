package webservice

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

// Location 把站点下某个路径前缀的请求分到另一组后端，相当于 nginx 的 location /api/ { proxy_pass ...; }。
// 适用于断开连接以外的全部站点类型：站点类型决定其余路径的处理方式，例如静态文件站点把接口路径转给后端、其余路径返回前端文件
// （issue #216，相当于 location / { root ...; try_files ...; } 加若干 location /api/ { proxy_pass ...; }），
// 导航面板站点在根路径显示面板、各应用挂在自己的路径下（issue #237）。
// 默认路径原样转发；StripPrefix 开启时去掉前缀再转发（nginx 的 proxy_pass 带 URI 的写法）。其余反向代理设置（Host、转发头、TLS 校验等）沿用站点。
type Location struct {
	// Prefix 为路径前缀，按路径段边界匹配：/api 与 /api/ 都匹配 /api 及 /api/x，不匹配 /apix
	Prefix string `json:"prefix"`
	// Targets 为该路径的后端，格式同站点后端；反向代理站点留空时沿用站点后端，只追加请求头；其他类型的站点没有后端可沿用，必须填写
	Targets []string `json:"targets"`
	// StripPrefix 开启时转发前去掉路径前缀：/api/zyqd/abc 发往后端为 /abc，后端地址自带的路径会接在前面
	StripPrefix bool `json:"stripPrefix"`
	// RequestHeaders 追加在站点请求头之后，同名时覆盖站点的设置
	RequestHeaders []string `json:"requestHeaders"`
	// UpstreamH2C 为该路径单独指定 http:// 后端是否按明文 HTTP/2（h2c）连接：nil 沿用站点设置，true/false 覆盖站点设置。
	// 用于同一个站点里 gRPC 路径需要 h2c、网页路径只讲 HTTP/1.1 的场景（如 NetBird 的 Management/Signal 与 Dashboard 共用一个域名）
	UpstreamH2C *bool `json:"upstreamH2c,omitempty"`
	// Deny 非空时拒绝该路径的请求，不连接任何后端：404 或 403 返回对应状态码的错误页（404 使用站点的错误页设置），
	// close 不返回响应直接断开连接。设置后其余字段不生效，保存时清空
	Deny string `json:"deny,omitempty"`
	LocationContent
}

// LocationContent 为分路径规则由 Gately 直接输出的内容（issue #237），各字段的含义与同类型站点的同名设置相同，
// 站点的认证、访问控制、响应头与错误页设置照常生效。
type LocationContent struct {
	// Action 为该路径的处理方式：空为转发到后端，panel、redirect、static、text 与同名的站点类型一致；
	// 设置后 targets、requestHeaders、upstreamH2c 与其他处理方式的字段不生效，保存时清空
	Action string `json:"action,omitempty"`
	// Panel 为导航面板的 key，面板显示在路径前缀处
	Panel string `json:"panel,omitempty"`
	// RedirectTo、RedirectCode、KeepPath 为重定向设置；KeepPath 开启时可用 stripPrefix 先去掉路径前缀再拼接
	RedirectTo   string `json:"redirectTo,omitempty"`
	RedirectCode int    `json:"redirectCode,omitempty"`
	KeepPath     bool   `json:"keepPath,omitempty"`
	// Root 为静态文件目录，请求路径去掉前缀后在其中查找：/files/a.txt 对应 <root>/a.txt（相当于 nginx 的 alias）
	Root         string `json:"root,omitempty"`
	ListDir      bool   `json:"listDir,omitempty"`
	CleanURLs    bool   `json:"cleanUrls,omitempty"`
	SPAFallback  bool   `json:"spaFallback,omitempty"`
	NotFoundPage string `json:"notFoundPage,omitempty"`
	// Text、ContentType、StatusCode 为固定文本设置
	Text        string `json:"text,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	StatusCode  int    `json:"statusCode,omitempty"`
}

// 分路径规则拒绝访问的方式（Location.Deny）。
const (
	locationDenyNotFound  = "404"
	locationDenyForbidden = "403"
	locationDenyClose     = "close"
)

// denyStatus 返回拒绝方式对应的状态码，断开连接为 444。
func denyStatus(deny string) int {
	switch deny {
	case locationDenyForbidden:
		return http.StatusForbidden
	case locationDenyClose:
		return statusClosed
	}
	return http.StatusNotFound
}

// locationHandler 是编译后的分路径规则。
type locationHandler struct {
	prefix string
	// folded 为按不区分大小写的文件系统规范化后的前缀，只在站点直接提供文件时填写（见 siteHandler.servesFiles）
	folded string
	// stripPrefix 为转发前是否去掉前缀，按用户分流为沿用站点后端的路径重建处理器时需要
	stripPrefix bool
	// headers 为该路径追加的请求头，按用户分流时为沿用站点后端的路径重建处理器
	headers []string
	// pool 为该路径自己的连接池：自带后端，或沿用站点后端但 h2c 设置与站点不同时才有；与站点共用时为 nil
	pool *pool
	// ownTargets 为该路径自带后端；沿用站点后端的路径在按用户分流时要换成规则的后端
	ownTargets bool
	// h2c 为该路径对 h2c 的覆盖（nil 沿用站点），按用户分流重建沿用站点后端的路径时需要
	h2c *bool
	// deny 为拒绝方式，非空时 handler 直接拒绝请求
	deny string
	// action 为直接输出内容的处理方式（见 LocationContent.Action），panel 为其中导航面板的 key
	action, panel string
	// stats 为由 Gately 直接处理（拒绝或输出内容）的请求的统计，转发到后端的路径统计在后端上，此处为 nil
	stats   *upstreamStats
	handler http.Handler
}

// base 返回去掉末尾斜杠的规范化前缀，前缀为 / 时为空，用于拼接该路径下的地址。
func (l *locationHandler) base() string {
	return locationBase(l.prefix)
}

func locationBase(prefix string) string {
	return strings.TrimSuffix(cleanReqPath(prefix), "/")
}

// validateLocations 校验分路径规则。
func (s *Site) validateLocations() error {
	if len(s.Locations) == 0 {
		return nil
	}
	if s.Type == TypeClose {
		return errors.New("断开连接站点不能配置分路径规则")
	}
	seen := map[string]bool{}
	for i := range s.Locations {
		l := &s.Locations[i]
		l.Prefix = strings.TrimSpace(l.Prefix)
		if !strings.HasPrefix(l.Prefix, "/") || strings.ContainsAny(l.Prefix, " ?#") {
			return fmt.Errorf("路径前缀 %q 需以 / 开头且不含空格、? 或 #", l.Prefix)
		}
		if seen[l.Prefix] {
			return fmt.Errorf("路径前缀 %s 重复", l.Prefix)
		}
		seen[l.Prefix] = true
		l.Deny = strings.TrimSpace(l.Deny)
		switch l.Deny {
		case "":
		case locationDenyNotFound, locationDenyForbidden, locationDenyClose:
			// 拒绝访问的路径不连接后端，后端、请求头等设置都不生效
			*l = Location{Prefix: l.Prefix, Deny: l.Deny, Targets: []string{}, RequestHeaders: []string{}}
			continue
		default:
			return fmt.Errorf("路径 %s 的拒绝方式 %q 无效", l.Prefix, l.Deny)
		}
		l.Action = strings.TrimSpace(l.Action)
		if l.Action != "" {
			if err := l.validateContent(s); err != nil {
				return err
			}
			continue
		}
		l.LocationContent = LocationContent{}
		l.Targets = cleanList(l.Targets)
		for _, t := range l.Targets {
			if _, err := parseUpstream(t); err != nil {
				return err
			}
		}
		l.RequestHeaders = cleanList(l.RequestHeaders)
		if err := validateHeaderLines(l.RequestHeaders); err != nil {
			return err
		}
		// 只有反向代理站点有后端可沿用，其他类型的站点每条规则都要自带后端
		if s.Type != TypeProxy && len(l.Targets) == 0 {
			return fmt.Errorf("路径 %s 需要填写后端：该类型的站点没有站点后端可沿用", l.Prefix)
		}
		if len(l.Targets) == 0 && len(l.RequestHeaders) == 0 && !l.StripPrefix && l.UpstreamH2C == nil {
			return fmt.Errorf("路径 %s 需要填写后端、请求头、h2c 设置或开启去掉前缀", l.Prefix)
		}
	}
	return nil
}

// buildLocations 为每条分路径规则创建独立的反向代理。
func (h *siteHandler) buildLocations() error {
	for _, loc := range h.site.Locations {
		if loc.Deny != "" {
			// 按自带后端处理：按用户分流时原样沿用，对所有用户都拒绝
			h.locations = append(h.locations, &locationHandler{prefix: loc.Prefix, ownTargets: true, deny: loc.Deny, stats: newLocationStats(), handler: h.denyLocation(loc.Deny)})
			h.hasDenyLocation = true
			continue
		}
		if loc.Action != "" {
			// 同样按自带后端处理：按用户分流的用户也看到同样的内容
			h.locations = append(h.locations, &locationHandler{prefix: loc.Prefix, stripPrefix: loc.StripPrefix, ownTargets: true, action: loc.Action, panel: loc.Panel, stats: newLocationStats(), handler: h.contentLocation(loc)})
			continue
		}
		s := h.site
		// 请求头先应用站点的，再应用路径的，同名时以路径为准
		s.RequestHeaders = append(append([]string{}, h.site.RequestHeaders...), loc.RequestHeaders...)
		if loc.UpstreamH2C != nil {
			s.UpstreamH2C = *loc.UpstreamH2C
		}
		p := h.pool
		// 自带后端，或 h2c 与站点不同（连接方式不同，不能共用站点的连接池）时，该路径用自己的后端组
		if len(loc.Targets) > 0 || s.UpstreamH2C != h.site.UpstreamH2C {
			if len(loc.Targets) > 0 {
				s.Targets = loc.Targets
			}
			var err error
			if p, err = newPool(s, h.log); err != nil {
				return err
			}
			p.site = siteLabel(h.site) + " " + loc.Prefix
			p.scope, p.match = scopeLocation, loc.Prefix
		}
		lh := &locationHandler{prefix: loc.Prefix, headers: loc.RequestHeaders, stripPrefix: loc.StripPrefix, ownTargets: len(loc.Targets) > 0, h2c: loc.UpstreamH2C, handler: h.newProxy(s, p, stripPrefixOf(loc))}
		if p != h.pool {
			lh.pool = p
		}
		h.locations = append(h.locations, lh)
	}
	if h.servesFiles {
		for _, l := range h.locations {
			l.folded = foldFilePath(l.prefix)
		}
	}
	// 最长前缀优先
	sort.SliceStable(h.locations, func(i, j int) bool { return len(h.locations[i].prefix) > len(h.locations[j].prefix) })
	return nil
}

// denyLocation 返回拒绝访问的处理器：返回错误页，或不写响应直接断开连接（HTTP/2、HTTP/3 重置请求流）。
func (h *siteHandler) denyLocation(deny string) http.Handler {
	code := denyStatus(deny)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 经 WAF 时 w 已被包装，拒绝结果记在请求登记项上，供访问日志与路径探测上报使用
		if a, ok := r.Context().Value(ctxKeyActiveReq{}).(*activeReq); ok {
			a.pathDenied.Store(int32(code))
		}
		if deny == locationDenyClose {
			panic(http.ErrAbortHandler)
		}
		h.errPage.write(w, r, statusProblem(code, r))
	})
}

// serveDenied 在请求命中拒绝访问的分路径规则时直接拒绝并返回 true。
// 先于响应缓存与压缩执行，断开连接时不会中断它们的处理过程。
func (h *siteHandler) serveDenied(w http.ResponseWriter, r *http.Request) bool {
	if !h.hasDenyLocation {
		return false
	}
	l := matchLocation(h.locations, r.URL.Path)
	if l == nil || l.deny == "" {
		return false
	}
	l.serve(w, r)
	return true
}

// dispatchLocations 按路径前缀在 locs 中选择后端，未命中时交给 fallback。
func (h *siteHandler) dispatchLocations(locs []*locationHandler, fallback http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if l := matchLocation(locs, r.URL.Path); l != nil {
			l.serve(w, r)
			return
		}
		fallback.ServeHTTP(w, r)
	})
}

// matchLocation 返回 locs（已按前缀长度从长到短排序）中第一条与请求路径匹配的规则，没有时为 nil。
// 运行时分流与管理界面的请求路由试匹配共用这一个函数。
//
// 部分后端（如 Tomcat）忽略路径中 ; 之后的参数，或把 \ 当作 /：按这种理解会命中拒绝规则的请求同样拒绝，
// 避免用 /admin;x 或 /x/..;/admin 绕过。站点直接提供文件时，大小写不同的写法同理。
func matchLocation(locs []*locationHandler, reqPath string) *locationHandler {
	l := firstLocation(locs, cleanReqPath(reqPath))
	if l != nil && l.deny != "" {
		return l
	}
	if hasLooseChars(reqPath) {
		if d := firstLocation(locs, cleanReqPath(loosePath(reqPath))); d != nil && d.deny != "" {
			return d
		}
	}
	if len(locs) > 0 && locs[0].folded != "" {
		p := foldFilePath(cleanReqPath(reqPath))
		for _, f := range locs {
			if !prefixMatch(f.folded, p) {
				continue
			}
			if f.deny != "" {
				return f
			}
			break
		}
	}
	return l
}

// hasLooseChars 判断路径是否含有 ; 或 \，即 loosePath 可能得到不同的结果。
func hasLooseChars(p string) bool {
	return strings.ContainsAny(p, `;\`)
}

func firstLocation(locs []*locationHandler, p string) *locationHandler {
	for _, l := range locs {
		if prefixMatch(l.prefix, p) {
			return l
		}
	}
	return nil
}

// loosePath 把 \ 换成 /，并去掉每一段中 ; 之后的参数。
func loosePath(p string) string {
	segs := strings.Split(strings.ReplaceAll(p, `\`, "/"), "/")
	for i, s := range segs {
		segs[i], _, _ = strings.Cut(s, ";")
	}
	return strings.Join(segs, "/")
}

// stripPrefixOf 返回需要在转发前去掉的路径前缀，未开启时为空。
func stripPrefixOf(l Location) string {
	if !l.StripPrefix {
		return ""
	}
	return l.Prefix
}

// stripLocationPrefix 去掉请求路径的前缀并保留查询串，结果始终以 / 开头。
// 先按与分流匹配相同的方式清理路径（合并 //、解析 . 与 ..），避免用 /api/../x 这类写法越过前缀；
// 去掉前缀后原路径若以 / 结尾则保留，后端对 /dir 与 /dir/ 的处理可能不同。
func stripLocationPrefix(u *url.URL, prefix string) {
	if prefix == "" || prefix == "/" {
		return
	}
	p := cleanReqPath(u.Path)
	if !prefixMatch(prefix, p) {
		return
	}
	rest := strings.TrimPrefix(p, strings.TrimRight(prefix, "/"))
	if rest == "" {
		rest = "/"
	}
	if strings.HasSuffix(u.Path, "/") && !strings.HasSuffix(rest, "/") {
		rest += "/"
	}
	u.Path = rest
	// 路径已按解码后的值重建，原始编码需让标准库重新生成
	u.RawPath = ""
}

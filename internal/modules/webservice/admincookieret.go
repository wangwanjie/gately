package webservice

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/proxyx"
)

// 后台 Cookie 的归还：站点后端不是本实例后台的地址，却经其他程序回到本实例后台时（域名站点 → 飞牛 fnOS 管理端口 →
// 统一网关 → 本实例的 Unix Socket），管理员在这条链路上登录，后台签发的会话随响应经过这个后端再到浏览器；
// 下一个请求却因为后端不是后台地址被剥掉会话，结果是密码正确也一直停在登录页。
//
// 「后端通往本实例后台」无法可靠地自动确认：任何后端都可以把收到的请求连同标记转交给网关，冒充自己通往后台。
// 这里依据另一个事实：某个会话是从某个后端的响应里来的，说明该后端已经见过它，把它再发给同一个后端不增加任何泄露。
// 因此站点在转发后端的响应时，若其中写入了本实例签发的后台 Cookie，就同时写入一个同属性的“归还凭证”，签名绑定
// Cookie 的名称与值、后端、发往后端的主机名与 Cookie 路径；之后的请求带着有效凭证时，才把对应的 Cookie 交给这个后端。
//
// 同一个后端地址后面可能还有别的应用（fnOS 的 /app/<应用>/、nginx 按路径分流），见过会话的只是其中一个，因此还要求
// 访客请求的路径与发往后端的路径都在 Cookie 路径之下，且路径中没有后端解码后会跳出去的 . 与 .. 段，见 returnPathOK。
// 站点开启跨域许可时，其他来源的页面发起的请求不归还，见 crossOrigin。
//
//   - 后端拿不到它没见过的会话：直接访问管理端口、经其他站点登录得到的会话都没有对应它的凭证，照常剥离；
//   - 后端自己写 Set-Cookie 也没有用：值必须是本实例签发且有效的，写得出来说明它已经持有；
//   - 凭证存在浏览器里，不需要服务端状态：签发后的第一个请求就有效，重启后仍然有效，随 Cookie 一起过期或清除；
//   - 站点改了后端、换了域名访问后凭证不再匹配，需要重新登录。

// adminReturnPrefix 加上后台 Cookie 的名称即为归还凭证的名称。名称里含有原 Cookie 名，hasAdminCookie 按子串判断时一并命中，
// 只剩凭证的请求也会走到剥离逻辑。
const adminReturnPrefix = "gately_ret_"

// adminReturn 为归还凭证的内容，字段名从简以缩短 Cookie。
type adminReturn struct {
	// Cookie 为后台 Cookie 名称与值的摘要
	Cookie string `json:"c"`
	// Scope 为后端与主机名的摘要，见 returnScope
	Scope string `json:"s"`
	// Path 为后台 Cookie 的路径，只在该路径下归还
	Path string `json:"p"`
}

func digest(parts ...string) string {
	// 各部分先编码成 JSON 再取摘要，避免拼接产生歧义
	data, _ := json.Marshal(parts)
	sum := sha256.Sum256(data)
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// returnScope 标识请求实际发往的后端：后端地址、经过的代理（代理决定地址指向哪台机器）与发往后端的主机名
// （同一地址上可能有按主机名区分的多个服务）。主机名不含端口，与 Cookie 不区分端口一致。
func returnScope(r *http.Request, up *url.URL, proxy string) string {
	// 设置可能是“跟随更新代理”之类的引用，按实际使用的代理计算
	via := ""
	if u, _ := proxyx.Resolve(proxy); u != nil {
		via = u.String()
	}
	return digest(up.String(), via, strings.ToLower(hostOnly(r.Host)))
}

// encodeAdminReturn 签出归还凭证；没有注册签名函数时返回空串。
func encodeAdminReturn(v adminReturn) string {
	data, _ := json.Marshal(v)
	payload := base64.RawURLEncoding.EncodeToString(data)
	mac := httpx.SignAdminReturn(payload)
	if mac == "" {
		return ""
	}
	return payload + "." + mac
}

// decodeAdminReturn 校验并解出归还凭证，不是本实例签发的返回 false。
func decodeAdminReturn(value string) (v adminReturn, ok bool) {
	payload, mac, found := strings.Cut(value, ".")
	if !found || !httpx.VerifyAdminReturn(payload, mac) {
		return v, false
	}
	data, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil || json.Unmarshal(data, &v) != nil {
		return adminReturn{}, false
	}
	return v, true
}

// cookiePathMatch 按 RFC 6265 5.1.4 判断请求路径是否落在 Cookie 路径下。
func cookiePathMatch(reqPath, cookiePath string) bool {
	if reqPath == cookiePath {
		return true
	}
	return strings.HasPrefix(reqPath, cookiePath) && (strings.HasSuffix(cookiePath, "/") || reqPath[len(cookiePath)] == '/')
}

// maxPathDecode 为检查路径时重复解码的次数上限：链路上每一层都可能解码一次，仍未解完的视为可疑。
const maxPathDecode = 4

// hasDotSegment 判断路径逐层解码后是否含有 . 或 .. 段。\ 当作分隔符、; 之后的矩阵参数与末尾空白忽略，
// 与各种后端中最宽松的理解一致；浏览器会自行消去普通的 ../，但会保留 ..%2f 这类写法，由后端解码后跳到别的应用。
func hasDotSegment(p string) bool {
	for i := 0; ; i++ {
		for _, seg := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
			seg, _, _ = strings.Cut(seg, ";")
			seg = strings.TrimFunc(seg, func(r rune) bool { return r <= ' ' })
			if seg == "." || seg == ".." {
				return true
			}
		}
		next := looseUnescape(p)
		if next == p {
			return false
		}
		if i >= maxPathDecode {
			return true
		}
		p = next
	}
}

// looseUnescape 解码路径中有效的 %XX，不成对的 % 原样保留：有的后端遇到无效转义时仍会解码其余部分。
func looseUnescape(p string) string {
	if !strings.Contains(p, "%") {
		return p
	}
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		if p[i] == '%' && i+2 < len(p) {
			if v, err := strconv.ParseUint(p[i+1:i+3], 16, 8); err == nil {
				b.WriteByte(byte(v))
				i += 2
				continue
			}
		}
		b.WriteByte(p[i])
	}
	return b.String()
}

// returnPathOK 判断请求能否归还路径为 cookiePath 的 Cookie：访客请求的路径与后端收到的路径（扣除后端地址自带的路径）都要在其下。
// 分路径去掉前缀后，两者可能指向后端上的不同应用。
func returnPathOK(visit, out, up *url.URL, cookiePath string) bool {
	rest, ok := strings.CutPrefix(out.Path, strings.TrimRight(up.Path, "/"))
	if !ok || !cookiePathMatch(visit.Path, cookiePath) || !cookiePathMatch(rest, cookiePath) {
		return false
	}
	return !hasDotSegment(visit.EscapedPath()) && !hasDotSegment(out.EscapedPath())
}

// crossOrigin 判断请求是否由其他来源的页面发起。站点开启跨域许可后，同主机其他端口的页面可以带着 Cookie 读取响应、
// 附带任意请求头，会绕过管理界面「自定义请求头只能来自自身页面」的判断（见 app.gatewayOriginHost），此时不归还会话。
func crossOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" || strings.EqualFold(r.Header.Get("Sec-Fetch-Site"), "same-origin") {
		return false
	}
	u, err := url.Parse(origin)
	return err != nil || !strings.EqualFold(u.Host, r.Host)
}

// returnRule 为一次转发能否归还后台 Cookie 的判断依据。
type returnRule struct {
	// in 为访客的请求
	in *http.Request
	// up 为实际发往的后端，proxy 为站点的后端代理设置
	up    *url.URL
	proxy string
	// cors 表示站点开启了跨域许可
	cors bool
}

// stripForeignAdminCookies 剥离本实例签发的后台 Cookie，留下凭证证明是经同一后端签发的；本实例的归还凭证只供这里使用，一并去掉。
// 其他实例签发的同名 Cookie 与凭证原样保留（双层部署时由内层使用）。
func stripForeignAdminCookies(r *http.Request, rule returnRule) {
	var returns []adminReturn
	if !rule.cors || !crossOrigin(rule.in) {
		scope := returnScope(r, rule.up, rule.proxy)
		for _, c := range r.Cookies() {
			if !strings.HasPrefix(c.Name, adminReturnPrefix) {
				continue
			}
			if v, ok := decodeAdminReturn(c.Value); ok && v.Scope == scope && returnPathOK(rule.in.URL, r.URL, rule.up, v.Path) {
				returns = append(returns, v)
			}
		}
	}
	stripCookieFunc(r, func(c *http.Cookie) bool {
		if strings.HasPrefix(c.Name, adminReturnPrefix) {
			_, own := decodeAdminReturn(c.Value)
			return own
		}
		if !slices.Contains(adminCookies, c.Name) || !httpx.OwnAdminCookie(c.Name, c.Value) {
			return false
		}
		if len(returns) == 0 {
			return true
		}
		sum := digest(c.Name, c.Value)
		return !slices.ContainsFunc(returns, func(v adminReturn) bool { return v.Cookie == sum })
	})
}

// issueAdminReturns 检查后端响应写入的 Cookie，为其中本实例签发的后台 Cookie 追加归还凭证；
// 后台清除 Cookie（退出登录）时一并清除凭证。out 为发往后端的请求。
func issueAdminReturns(resp *http.Response, out *http.Request, rule returnRule) {
	list := resp.Header.Values("Set-Cookie")
	// 绝大多数响应不写后台 Cookie，按名称前缀快速跳过
	if !slices.ContainsFunc(list, func(line string) bool {
		name, _, _ := strings.Cut(line, "=")
		return slices.Contains(adminCookies, strings.TrimSpace(name))
	}) {
		return
	}
	// 后端就是本实例后台或本实例的另一个监听器时 Cookie 本来就原样转发，凭证由最后一跳写入
	if upstreamMatches(out.Context(), rule.up, httpx.IsAdminAddr) || upstreamMatches(out.Context(), rule.up, httpx.IsWebListenAddr) {
		return
	}
	scope := returnScope(out, rule.up, rule.proxy)
	for _, line := range list {
		c, err := http.ParseSetCookie(line)
		if err != nil || !slices.Contains(adminCookies, c.Name) {
			continue
		}
		ret := *c
		ret.Name = adminReturnPrefix + c.Name
		ret.Raw, ret.Quoted = "", false
		if c.MaxAge < 0 || c.Value == "" {
			if _, err := rule.in.Cookie(ret.Name); err != nil {
				continue
			}
			ret.Value, ret.MaxAge = "", -1
		} else {
			// 没有写明路径时浏览器按请求路径推断，后台签发的 Cookie 都带路径，这种情况不处理
			if !strings.HasPrefix(c.Path, "/") || !httpx.OwnAdminCookie(c.Name, c.Value) {
				continue
			}
			ret.Value = encodeAdminReturn(adminReturn{Cookie: digest(c.Name, c.Value), Scope: scope, Path: c.Path})
			if ret.Value == "" {
				continue
			}
		}
		// 其余属性（路径、有效期、Secure、HttpOnly、SameSite）与原 Cookie 相同
		if v := ret.String(); v != "" {
			resp.Header.Add("Set-Cookie", v)
		}
	}
}

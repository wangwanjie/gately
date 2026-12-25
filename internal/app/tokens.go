package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/wangwanjie/gately/internal/apitoken"
	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
)

// builtinDomains 是非模块的内置权限域及其显示名称。
var builtinDomains = []scopeDomain{
	{ID: apitoken.DomainStatus, Title: "系统状态", Builtin: true, ReadOnly: true},
	{ID: apitoken.DomainLogs, Title: "系统日志", Builtin: true, ReadOnly: true},
	{ID: apitoken.DomainMetrics, Title: "监控指标（Prometheus）", Builtin: true, ReadOnly: true},
	{ID: apitoken.DomainImport, Title: "Lucky 配置导入", Builtin: true, WriteOnly: true},
	{ID: apitoken.DomainFileUsers, Title: "文件服务共享用户", Builtin: true, CanFiles: true},
	{ID: apitoken.DomainDNSCreds, Title: "DNS 服务商凭据", Builtin: true},
}

// scopeDomain 是一个可授权的权限域（模块或内置域）。
type scopeDomain struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Builtin 为 true 表示不是功能模块
	Builtin bool `json:"builtin"`
	// WriteOnly 表示该域没有只读接口，界面只提供写权限
	WriteOnly bool `json:"writeOnly,omitempty"`
	// ReadOnly 表示该域没有写接口，界面只提供读权限
	ReadOnly bool `json:"readOnly,omitempty"`
	// CanExec 表示该域的写权限可以在服务器上执行命令（命令、脚本或程序路径），界面据此提示风险
	CanExec bool `json:"canExec,omitempty"`
	// CanFiles 表示该域的写权限可以读取或修改服务器上的文件（把目录提供出去，或把配置备份写到其他位置），界面据此提示风险
	CanFiles bool `json:"canFiles,omitempty"`
}

// execDomains 是写权限可以在服务器上执行命令的模块：DDNS 命令取 IP、定时任务、入侵防护命令日志源、
// STUN 规则脚本、证书映射脚本与本机部署命令、Web 终端、Docker 容器内执行与 Compose、
// 可指定程序路径的 frp、File Browser、rclone、Cloudflare Tunnel，以及可给守护进程追加启动参数与环境变量的
// Tailscale、NetBird（例如打开它们自带的 SSH 服务，组网内的设备即可登录本机）。
// 这些模块的写权限等同于 Gately 进程用户的命令执行权限，只应授予完全信任的脚本。
// EasyTier 的程序路径只允许登录会话修改（见 apitoken 的 sessionOnly），附加参数没有执行命令的途径，不在其中。
var execDomains = map[string]bool{
	"ddns": true, "cron": true, "guard": true, "stun": true, "ssl": true, "webterminal": true,
	"docker": true, "frp": true, "filebrowser": true, "cloudflared": true,
	"tailscale": true, "netbird": true, "ntfy": true, "rclone": true,
}

// fileDomains 是写权限可以读取或修改服务器上文件的模块：存储挂载（挂载任意目录后在文件管理中读写）、rclone 挂载（把网盘挂载到任意目录，遮盖原有内容）、
// Web 服务（把任意目录设为静态站点）、WebDAV / FTP / SMB（把任意目录共享给自己创建的用户），
// 以及配置备份（把含全部密钥的备份写到存储挂载点）。文件服务共享用户是内置域，见 builtinDomains。
// 这些功能都拒绝 Gately 自己的配置目录，但其余文件不受限制：Gately 以 root 运行时，能写入系统文件就等于能执行命令。
var fileDomains = map[string]bool{
	"storage": true, "rclone": true, "webservice": true, "webdav": true, "ftp": true, "smb": true, "backup": true,
}

func (a *App) scopeDomains() []scopeDomain {
	out := make([]scopeDomain, 0, len(a.modules)+len(builtinDomains))
	for _, e := range a.modules {
		out = append(out, scopeDomain{ID: e.mod.ID(), Title: e.mod.Title(), CanExec: execDomains[e.mod.ID()], CanFiles: fileDomains[e.mod.ID()]})
	}
	return append(out, builtinDomains...)
}

// initTokens 打开令牌存储，并把旧版全局令牌迁移为遗留令牌。
func (a *App) initTokens() error {
	var ids []string
	for _, d := range a.scopeDomains() {
		ids = append(ids, d.ID)
	}
	// 没有编译进来的模块仍是合法的权限域：已有令牌中针对它们的权限保持有效，编辑令牌时不会因此报错
	for _, m := range a.opts.Absent {
		ids = append(ids, m.ID)
	}
	m, err := apitoken.Open(a.store, ids)
	if err != nil {
		return fmt.Errorf("加载 API 令牌失败: %w", err)
	}
	a.tokens = m
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	if a.settings.LegacyAPIToken == "" {
		return nil
	}
	if err := m.ImportLegacy(a.settings.LegacyAPIToken); err != nil {
		return fmt.Errorf("迁移旧版 API 令牌失败: %w", err)
	}
	next := a.settings
	next.LegacyAPIToken = ""
	if err := a.store.Save(settingsName, a.forFile(next)); err != nil {
		return fmt.Errorf("清除旧版 API 令牌失败: %w", err)
	}
	a.settings.LegacyAPIToken = ""
	a.logger.Printf("已把旧版 API 令牌迁移为“遗留令牌”，可在 API 令牌页调整权限或删除")
	return nil
}

// bearerToken 取 Authorization: Bearer 后的内容。
func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "Bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

// tokenPeek 判断请求是否携带当前有效的 API 令牌（不检查权限、不记录使用）。
func (a *App) tokenPeek(r *http.Request) bool {
	return a.tokens.Peek(bearerToken(r))
}

// tokenScopesKey 是上下文中当前 API 令牌权限列表的键。
type tokenScopesKey struct{}

// requireAuth 接受 API 令牌或登录会话。令牌按路径与方法检查权限，账号与系统级接口永远拒绝令牌。
func (a *App) requireAuth(next http.Handler) http.Handler {
	session := a.auth.Require(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if raw := bearerToken(r); raw != "" {
			ip := httpx.ClientIP(r)
			if t, err := a.tokens.Authenticate(raw, ip); err == nil {
				need := apitoken.Required(r.Method, r.URL.Path)
				if !apitoken.Match(t.Scopes, need) {
					a.sysLogs.Add(logbuf.LevelWarn, "token", fmt.Sprintf("令牌“%s”（来自 %s）无权访问 %s %s，需要权限 %s", t.Name, ip, r.Method, r.URL.Path, need))
					if need == apitoken.Denied {
						httpx.Error(w, http.StatusForbidden, "该接口不允许使用 API 令牌访问，请使用登录会话")
					} else {
						httpx.Error(w, http.StatusForbidden, "令牌缺少权限 %s", need)
					}
					return
				}
				ctx := auth.WithUser(r.Context(), "api-token:"+t.Name)
				// 接口内部按权限决定是否返回敏感字段时（如容器环境变量），按令牌自身权限判定
				scopes := t.Scopes
				ctx = auth.WithScopeCheck(ctx, func(need string) bool {
					return apitoken.Match(scopes, need)
				})
				ctx = context.WithValue(ctx, tokenScopesKey{}, scopes)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
			// 不是有效的 API 令牌时，继续按登录会话令牌校验（Bearer 头同样可携带会话令牌）
		}
		session.ServeHTTP(w, r)
	})
}

type tokenSecretResponse struct {
	Token apitoken.View `json:"token"`
	// Secret 是令牌明文，仅此一次返回
	Secret string `json:"secret"`
}

func (a *App) handleTokenList(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, a.tokens.List())
}

func (a *App) handleTokenScopes(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, a.scopeDomains())
}

func (a *App) tokenError(w http.ResponseWriter, err error) {
	if errors.Is(err, apitoken.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "%v", err)
		return
	}
	httpx.Error(w, http.StatusBadRequest, "%v", err)
}

func (a *App) handleTokenCreate(w http.ResponseWriter, r *http.Request) {
	var in apitoken.Input
	if err := httpx.ReadJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	v, secret, err := a.tokens.Create(in)
	if err != nil {
		a.tokenError(w, err)
		return
	}
	a.sysLogs.Add(logbuf.LevelInfo, "token", fmt.Sprintf("已创建 API 令牌“%s”，权限: %s", v.Name, strings.Join(v.Scopes, ", ")))
	httpx.OK(w, tokenSecretResponse{Token: v, Secret: secret})
}

func (a *App) handleTokenUpdate(w http.ResponseWriter, r *http.Request) {
	var in apitoken.Input
	if err := httpx.ReadJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	v, err := a.tokens.Update(r.PathValue("id"), in)
	if err != nil {
		a.tokenError(w, err)
		return
	}
	a.sysLogs.Add(logbuf.LevelInfo, "token", fmt.Sprintf("已修改 API 令牌“%s”，权限: %s", v.Name, strings.Join(v.Scopes, ", ")))
	httpx.OK(w, v)
}

// tokenKeysRequest 是令牌排序与批量分组的请求体，字段名与通用列表接口一致。
type tokenKeysRequest struct {
	Keys []string `json:"keys"`
	// Group 为目标分组，仅批量分组使用，留空表示移出分组
	Group string `json:"group"`
}

func (a *App) handleTokenOrder(w http.ResponseWriter, r *http.Request) {
	var req tokenKeysRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if err := a.tokens.Order(req.Keys); err != nil {
		a.tokenError(w, err)
		return
	}
	httpx.OK(w, map[string]bool{"ok": true})
}

func (a *App) handleTokenGroup(w http.ResponseWriter, r *http.Request) {
	var req tokenKeysRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if err := a.tokens.SetGroup(req.Keys, req.Group); err != nil {
		a.tokenError(w, err)
		return
	}
	httpx.OK(w, map[string]bool{"ok": true})
}

func (a *App) handleTokenRegenerate(w http.ResponseWriter, r *http.Request) {
	v, secret, err := a.tokens.Regenerate(r.PathValue("id"))
	if err != nil {
		a.tokenError(w, err)
		return
	}
	a.sysLogs.Add(logbuf.LevelWarn, "token", fmt.Sprintf("已重新生成 API 令牌“%s”，旧值立即失效", v.Name))
	httpx.OK(w, tokenSecretResponse{Token: v, Secret: secret})
}

func (a *App) handleTokenDelete(w http.ResponseWriter, r *http.Request) {
	name, err := a.tokens.Delete(r.PathValue("id"))
	if err != nil {
		a.tokenError(w, err)
		return
	}
	a.sysLogs.Add(logbuf.LevelWarn, "token", fmt.Sprintf("已删除 API 令牌“%s”", name))
	httpx.OK(w, map[string]bool{"ok": true})
}

// domainIDs 返回全部权限域 ID，供文档引用。
func (a *App) domainIDs() []string {
	var ids []string
	for _, d := range a.scopeDomains() {
		ids = append(ids, d.ID)
	}
	slices.Sort(ids)
	return ids
}

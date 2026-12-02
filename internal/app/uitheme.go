package app

import (
	"net/http"
	"regexp"

	"github.com/wangwanjie/gately/internal/httpx"
)

// uiThemeName 是管理界面主题偏好的配置名（uitheme.json）。
const uiThemeName = "uitheme"

var (
	// uiThemeFamilyRe 限制色系编号的写法；具体有哪些色系由前端维护，后端只防止写入任意内容
	uiThemeFamilyRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)
	// uiThemeAccentRe 为自定义主色，固定 #rrggbb
	uiThemeAccentRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

// uiTheme 是保存在服务端的管理界面主题偏好，让电脑、手机等多台设备打开同一个管理地址时外观一致。
// 文件不存在（从未保存过）时 Family 为空，各设备继续使用浏览器本地保存的选择。
type uiTheme struct {
	// Family 为色系编号
	Family string `json:"family"`
	// Mode 为亮暗模式：light、dark 或 auto（跟随系统）
	Mode string `json:"mode"`
	// Accent 为自定义主色，空表示使用色系自带主色
	Accent string `json:"accent,omitempty"`
	// Radius 为圆角偏好：空（默认）、sharp 或 round
	Radius string `json:"radius,omitempty"`
}

// validUITheme 校验主题偏好各字段的取值。
func validUITheme(t uiTheme) bool {
	if !uiThemeFamilyRe.MatchString(t.Family) {
		return false
	}
	if t.Mode != "light" && t.Mode != "dark" && t.Mode != "auto" {
		return false
	}
	if t.Accent != "" && !uiThemeAccentRe.MatchString(t.Accent) {
		return false
	}
	return t.Radius == "" || t.Radius == "sharp" || t.Radius == "round"
}

// handleUIThemeGet 返回服务端保存的主题偏好；从未保存过时返回空对象字段（family 为空）。只读账号也可读取。
func (a *App) handleUIThemeGet(w http.ResponseWriter, r *http.Request) {
	var t uiTheme
	if _, err := a.store.Load(uiThemeName, &t); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	httpx.OK(w, t)
}

// handleUIThemePut 保存主题偏好。位于 /api/account 下：API 令牌不能访问，只读账号的写请求同样被拒绝。
func (a *App) handleUIThemePut(w http.ResponseWriter, r *http.Request) {
	var t uiTheme
	if err := httpx.ReadJSON(r, &t); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if !validUITheme(t) {
		httpx.Error(w, http.StatusBadRequest, "主题偏好无效")
		return
	}
	a.uiThemeMu.Lock()
	defer a.uiThemeMu.Unlock()
	if err := a.store.Save(uiThemeName, t); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	httpx.OK(w, t)
}

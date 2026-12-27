package webpage

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// 导航面板与登录、错误页外壳都带有跟随皮肤的滚动条样式，且标准属性只在不支持自绘或触屏时生效。
func TestScrollbarCSS(t *testing.T) {
	page, _ := RenderPanel(httptest.NewRequest("GET", "/", nil), PanelView{Title: "Home"})
	for name, css := range map[string]string{"panel": string(page), "base": baseCSS} {
		if n := strings.Count(css, scrollbarCSS); n != 1 {
			t.Fatalf("%s：滚动条样式出现 %d 次，应为 1 次", name, n)
		}
		// 滑块颜色引用的变量必须在同一页面里定义
		for _, v := range []string{"--brand:", "--muted:"} {
			if !strings.Contains(css, v) {
				t.Errorf("%s：缺少变量 %s", name, v)
			}
		}
	}
	for _, line := range strings.Split(strings.TrimSpace(scrollbarCSS), "\n") {
		if strings.Contains(line, "scrollbar-color") && !strings.HasPrefix(line, "@media not all") && !strings.HasPrefix(line, "@supports not") {
			t.Errorf("scrollbar-color 不能无条件设置，否则 Chrome 会忽略自绘滚动条：%s", line)
		}
	}
}

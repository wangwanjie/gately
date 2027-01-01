package webpage

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// 自定义图片图标（链接与页面标题）只有浅色底，不带边框，与内置图标的外观一致（#253）。
func TestPanelImageIconNoBorder(t *testing.T) {
	icon := PanelIcon{Image: "https://example.com/logo.png"}
	for _, style := range []string{"", "app"} {
		page, _ := RenderPanel(httptest.NewRequest("GET", "/", nil), PanelView{
			Title: "Home", Icon: icon, Layout: PanelLayout{Style: style},
			Groups: []PanelGroup{{Links: []PanelLink{{Name: "NAS", Href: "https://nas.example.com/", Icon: icon}}}},
		})
		html := string(page)
		if !strings.Contains(html, `class="logo img"`) || !strings.Contains(html, `class="ic img"`) {
			t.Fatalf("样式 %q：页面中缺少图片图标", style)
		}
		// 选择器以图标类名结尾的规则即作用在图标方块上的规则
		rules := regexp.MustCompile(`[^{}]*\.(?:ic|logo)(?:\.img)?\{[^}]*\}`).FindAllString(html, -1)
		if len(rules) < 4 {
			t.Fatalf("样式 %q：没有找到图标样式规则: %q", style, rules)
		}
		for _, rule := range rules {
			if regexp.MustCompile(`[{;]border(-width|-style)?:`).MatchString(rule) {
				t.Fatalf("样式 %q：图标不应有边框: %s", style, strings.TrimSpace(rule))
			}
		}
	}
}

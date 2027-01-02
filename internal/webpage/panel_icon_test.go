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

// 自定义图片图标铺满图标位且不画浅色底板，避免看起来像仍有边框、比内置图标小一圈（#257）。
func TestPanelImageIconFillsSlot(t *testing.T) {
	icon := PanelIcon{Image: "https://example.com/logo.png"}
	for _, style := range []string{"", "app"} {
		page, _ := RenderPanel(httptest.NewRequest("GET", "/", nil), PanelView{
			Title: "Home", Icon: icon, Layout: PanelLayout{Style: style},
			Groups: []PanelGroup{{Links: []PanelLink{{Name: "NAS", Href: "https://nas.example.com/", Icon: icon}}}},
		})
		html := string(page)
		if !strings.Contains(html, `.ic.img img{width:100%;height:100%;border-radius:inherit}`) {
			t.Fatalf("样式 %q：图片图标没有铺满图标位", style)
		}
		if !strings.Contains(html, `.logo.img img{width:100%;height:100%;border-radius:inherit}`) {
			t.Fatalf("样式 %q：标题图标没有铺满图标位", style)
		}
		rules := append(
			regexp.MustCompile(`[^{}]*\.ic\.img\{[^}]*\}`).FindAllString(html, -1),
			regexp.MustCompile(`[^{}]*\.logo\.img\{[^}]*\}`).FindAllString(html, -1)...,
		)
		for _, rule := range rules {
			i := strings.Index(rule, "background:")
			if i < 0 {
				continue
			}
			rest := rule[i+len("background:"):]
			j := strings.IndexAny(rest, ";}")

			if j > 0 && rest[:j] != "none" && rest[:j] != "transparent" {
				t.Fatalf("样式 %q：图片图标不应带底色: %s", style, strings.TrimSpace(rule))
			}
		}
	}
}

// 自定义图片设置了颜色时画在该颜色的底色上，没有设置时不带底色；内置图标仍用自己的样式，图形不随图标位裁圆角（#257）。
func TestPanelImageIconPlate(t *testing.T) {
	img := "https://example.com/logo.png"
	page, _ := RenderPanel(httptest.NewRequest("GET", "/", nil), PanelView{
		Title: "Home", Icon: PanelIcon{Image: img},
		Groups: []PanelGroup{{Links: []PanelLink{
			{Name: "plain", Href: "https://a.example.com/", Icon: PanelIcon{Image: img}},
			{Name: "plate", Href: "https://b.example.com/", Icon: PanelIcon{Image: img, Color: "#123456"}},
			{Name: "builtin", Href: "https://c.example.com/", Icon: PanelIcon{Image: img, Color: "#654321", Tile: true}},
		}}},
	})
	html := string(page)
	for _, want := range []string{`<span class="ic img"><img`, `<span class="ic img plate c0"><img`, `<span class="ic tile c1"><img`, "--c:#123456"} {
		if strings.Count(html, want) != 1 {
			t.Fatalf("页面中 %q 应出现一次，实际 %d 次", want, strings.Count(html, want))
		}
	}
	// 铺满与裁圆角只作用于自定义图片，内置图标的图形不受影响
	if regexp.MustCompile(`\.(?:ic|logo)(?:\.tile)? img\{[^}]*border-radius`).MatchString(html) {
		t.Fatal("内置图标的图形不应裁圆角")
	}
}

// “应用图标”样式中透明图片的阴影跟随图形轮廓，不在图标位四周画方块阴影（#257）。
func TestPanelImageIconAppShadow(t *testing.T) {
	icon := PanelIcon{Image: "https://example.com/logo.png"}
	page, _ := RenderPanel(httptest.NewRequest("GET", "/", nil), PanelView{
		Title: "Home", Layout: PanelLayout{Style: "app"},
		Groups: []PanelGroup{{Links: []PanelLink{{Name: "NAS", Href: "https://nas.example.com/", Icon: icon}}}},
	})
	rules := regexp.MustCompile(`[^{}]*\.ic\.img:not\(\.plate\)\{[^}]*\}`).FindAllString(string(page), -1)
	if len(rules) != 3 {
		t.Fatalf("图片图标的阴影规则应有默认、悬停、1×2 大块三条: %q", rules)
	}
	for _, rule := range rules[:2] {
		if !strings.Contains(rule, "box-shadow:none") || !strings.Contains(rule, "filter:drop-shadow(") {
			t.Fatalf("阴影应跟随图形轮廓: %s", rule)
		}
	}
}

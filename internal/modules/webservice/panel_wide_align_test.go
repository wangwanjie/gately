package webservice

import (
	"strings"
	"testing"
)

// App 图标样式下宽块（1×2）的图标要和上下行居中的图标左边缘对齐：
// 块宽为两格加一个间距，左内边距取「(块宽 - 间距) / 4 - 图标/2」，图标容器不收缩。
func TestPanelWideCardAlignsWithIcons(t *testing.T) {
	p := Panel{Key: "p1", Name: "家里", Enable: true, CardStyle: PanelStyleApp, IconSize: 64,
		Links: []PanelLink{
			{Name: "普通", URL: "https://a.example.com"},
			{Name: "Bilibili", URL: "https://www.bilibili.com", Description: "www.bilibili.com", Size: PanelSizeWide},
		}}
	if err := p.validate(); err != nil {
		t.Fatal(err)
	}
	h, _ := panelHandler(t, []Panel{p})
	body := panelGet(h, "/", "203.0.113.9:1").Body.String()
	for _, want := range []string{
		"padding:0 12px 0 max(2px,calc((100% - var(--gap,10px)) / 4 - var(--is,64px) / 2))",
		"html.app .card.wd .icw{width:var(--is,64px);height:100%;flex:none}",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("缺少 %s", want)
		}
	}
	// 旧的贴左规则（左内边距为 0）不再出现
	if strings.Contains(body, "height:var(--is,64px);padding:0 12px 0 0;") {
		t.Error("宽块不应再贴着左边")
	}
	if !strings.Contains(cardOf(t, body, "Bilibili"), "wd") {
		t.Error("宽块应带 wd 类")
	}
}

package webservice

import (
	"strings"
	"testing"
)

// App 图标样式下宽块（1×2）与大块（2×2）的图标要和上下行居中的图标对齐：
//   - 宽块的卡片本身缩进到「第一格图标的左边缘」到「最后一格图标的右边缘」，图标贴着卡片的左、上、下三边，
//     顶部与相邻普通图标的顶部（普通卡片的 6px 上内边距）一致；
//   - 大块的图标左边缘与第一格图标的左边缘一致，顶部同样对齐；
//   - 缩进量 --ins = (块宽 - 间距) / 4 - 图标/2，手机上图标默认 56。
func TestPanelWideCardAlignsWithIcons(t *testing.T) {
	p := Panel{Key: "p1", Name: "家里", Enable: true, CardStyle: PanelStyleApp, IconSize: 64,
		Links: []PanelLink{
			{Name: "普通", URL: "https://a.example.com"},
			{Name: "Bilibili", URL: "https://www.bilibili.com", Description: "www.bilibili.com", Size: PanelSizeWide},
			{Name: "大块", URL: "https://big.example.com", Size: PanelSizeBig},
		}}
	if err := p.validate(); err != nil {
		t.Fatal(err)
	}
	h, _ := panelHandler(t, []Panel{p})
	body := panelGet(h, "/", "203.0.113.9:1").Body.String()
	for _, want := range []string{
		"html.app .grid .card.wd,html.app .grid .card.xl{--ins:max(0px,calc((100% - var(--gap,10px)) / 4 - var(--is,64px) / 2))}",
		"html.app .grid .card.wd,html.app .grid .card.xl{--ins:max(0px,calc((100% - var(--gap,10px)) / 4 - var(--is,56px) / 2))}",
		"height:var(--is,64px);margin:6px var(--ins,0px) 0;padding:0 12px 0 0;",
		"justify-content:flex-start;align-items:flex-start;padding:6px 2px 4px var(--ins,0px)}",
		"html.app .card.wd .icw{width:var(--is,64px);height:100%;flex:none}",
		"html.app .card.xl .lock{left:max(1px,calc(var(--ins,0px) - 6px))}",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("缺少 %s", want)
		}
	}
	// 旧的居中、贴左规则不再出现
	for _, old := range []string{"height:var(--is,64px);padding:0 12px 0 0;", "grid-row:span 2;justify-content:center}"} {
		if strings.Contains(body, old) {
			t.Errorf("不应再出现 %s", old)
		}
	}
	if !strings.Contains(cardOf(t, body, "Bilibili"), "wd") || !strings.Contains(cardOf(t, body, "大块"), "xl") {
		t.Error("宽块应带 wd 类，大块应带 xl 类")
	}
}

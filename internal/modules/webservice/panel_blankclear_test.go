package webservice

import (
	"strings"
	"testing"
)

// 搜索中在面板空白处双击或右键会清空关键词：脚本里有对应处理，
// 并且卡片、页头、输入框、按钮、链接、弹窗、分组折叠按钮不算空白。无关键词时不拦截右键。
func TestPanelBlankClearsSearch(t *testing.T) {
	for _, style := range []string{"", PanelStyleApp} {
		p := Panel{Key: "p1", Name: "家里", Enable: true, CardStyle: style,
			Links: []PanelLink{{Name: "NAS", URL: "https://nas.example.com"}}}
		if err := p.validate(); err != nil {
			t.Fatal(err)
		}
		h, _ := panelHandler(t, []Panel{p})
		body := panelGet(h, "/", "203.0.113.9:1").Body.String()
		for _, want := range []string{
			`document.addEventListener("dblclick",function(e){if(q.value&&blankSpot(e.target)){clearSearch()}})`,
			`document.addEventListener("contextmenu",function(e){if(q.value&&blankSpot(e.target)){e.preventDefault();clearSearch()}})`,
			`t.closest(".card,header,input,textarea,select,button,a,.pop,.chm,.chp,.fold,.empty")`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("样式 %q 缺少 %s", style, want)
			}
		}
	}
}

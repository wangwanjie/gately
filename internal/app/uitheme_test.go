package app

import (
	"encoding/json"
	"testing"
)

// 主题偏好保存在服务端：未保存时 family 为空，保存后重启仍可读取，非法取值被拒绝
func TestUIThemeRoundTrip(t *testing.T) {
	dir := t.TempDir()
	_, srv, c := startAppIn(t, dir)
	code, body := doJSON(t, c, "GET", srv.URL+"/api/account/ui-theme", nil)
	if code != 200 {
		t.Fatalf("读取失败 %d %s", code, body)
	}
	var got uiTheme
	if err := json.Unmarshal(body, &got); err != nil || got.Family != "" {
		t.Fatalf("未保存时 family 应为空: %s", body)
	}
	want := uiTheme{Family: "graphite", Mode: "dark", Accent: "#3b82f6", Radius: "round"}
	if code, body := doJSON(t, c, "PUT", srv.URL+"/api/account/ui-theme", want); code != 200 {
		t.Fatalf("保存失败 %d %s", code, body)
	}
	// 重启后仍保留
	_, srv2, c2 := startAppIn(t, dir)
	code, body = doJSON(t, c2, "GET", srv2.URL+"/api/account/ui-theme", nil)
	if code != 200 {
		t.Fatalf("重启后读取失败 %d %s", code, body)
	}
	if err := json.Unmarshal(body, &got); err != nil || got != want {
		t.Fatalf("重启后应保留: %s", body)
	}
	bad := []uiTheme{
		{Family: "", Mode: "dark"},
		{Family: "Bad Name", Mode: "dark"},
		{Family: "graphite", Mode: "blue"},
		{Family: "graphite", Mode: "auto", Accent: "red"},
		{Family: "graphite", Mode: "auto", Radius: "huge"},
	}
	for _, b := range bad {
		if code, _ := doJSON(t, c2, "PUT", srv2.URL+"/api/account/ui-theme", b); code != 400 {
			t.Fatalf("非法取值应返回 400: %+v 得到 %d", b, code)
		}
	}
}

package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/module"
)

func TestSelfCheckIgnore(t *testing.T) {
	a, srv, c := loginApp(t)
	const url, key = "/api/system/selfcheck/ignore", "ddns.mismatch|ip4|nas.example.com"
	set := func(k string, ignored bool) int {
		code, _ := doJSON(t, c, http.MethodPut, srv.URL+url, map[string]any{"key": k, "ignored": ignored})
		return code
	}
	marked := func() bool {
		rs := a.markIgnored([]module.CheckResult{
			{ID: "ddns.mismatch", Status: module.CheckWarn, Key: key},
			{ID: "ddns.mismatch", Status: module.CheckWarn, Key: "ddns.mismatch|ip6|nas.example.com"},
			{ID: "cert.expired", Status: module.CheckFail},
		})
		if rs[1].Ignored || rs[2].Ignored || rs[0].Status != module.CheckWarn {
			t.Fatalf("只应标记被忽略的那一项，且不改变状态: %+v", rs)
		}
		return rs[0].Ignored
	}
	if marked() {
		t.Fatal("默认不应忽略")
	}
	// 重复提交结果不变
	for range 2 {
		if code := set(key, true); code != 200 || !marked() {
			t.Fatalf("忽略未生效: %d", code)
		}
	}
	for range 2 {
		if code := set(key, false); code != 200 || marked() {
			t.Fatalf("恢复提醒未生效: %d", code)
		}
	}
	for _, bad := range []string{"", "ddns.mismatch", "ddns.mismatch|", "cert.expired|x", "ddns.mismatch|a\nb", "ddns.mismatch|" + strings.Repeat("a", 400)} {
		if code := set(bad, true); code != 400 {
			t.Errorf("无效标识 %q 应返回 400，实际 %d", bad, code)
		}
	}
}

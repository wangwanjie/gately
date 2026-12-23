package app

import (
	"strings"
	"testing"
)

// 时间线跨模块合并运行日志时，与跨模块日志查询一样逐模块脱敏：令牌有系统日志写权限（中间件不脱敏）
// 但只有某模块的读权限时，该模块日志里的凭据不能以明文出现。
func TestTimelineLogsRedactPerModule(t *testing.T) {
	a, srv, c := loginApp(t)
	_, tok := createToken(t, srv.URL, c, map[string]any{"name": "tl", "scopes": []string{"logs:write", "portforward:read"}})
	pf := a.modules[0].logs
	pf.Logger("r").Warnf("回调失败 https://alice:hunter2@203.0.113.5/hook?token=s3cr3tvalue")

	code, body := tokenRequest(t, srv.URL, "GET", "/api/logs/multi?modules=portforward", tok, nil)
	if code != 200 || !strings.Contains(body, "回调失败") || strings.Contains(body, "hunter2") {
		t.Fatalf("跨模块查询应脱敏该模块: %d %s", code, body)
	}
	code, body = tokenRequest(t, srv.URL, "GET", "/api/logs/timeline?kinds=log", tok, nil)
	if code != 200 || !strings.Contains(body, "回调失败") {
		t.Fatalf("时间线应包含该模块的警告: %d %s", code, body)
	}
	if strings.Contains(body, "hunter2") || strings.Contains(body, "s3cr3tvalue") {
		t.Fatalf("时间线中只有读权限的模块日志应脱敏: %s", body)
	}
	// 管理员（有全部写权限）看到原文
	code, raw := doJSON(t, c, "GET", srv.URL+"/api/logs/timeline?kinds=log", nil)
	if code != 200 || !strings.Contains(string(raw), "hunter2") {
		t.Fatalf("管理员应看到原文: %d %s", code, raw)
	}
}

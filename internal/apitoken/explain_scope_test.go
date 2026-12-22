package apitoken

import "testing"

// TestExplainScope 验证配置可解释性接口按所涉模块要求读权限，写方法与未知类型一律拒绝。
func TestExplainScope(t *testing.T) {
	cases := []struct{ method, path, want string }{
		{"GET", "/api/system/refs/waf/w1", "waf:read,webservice:read"},
		{"GET", "/api/system/refs/listener/l1", "webservice:read,protoroute:read,portforward:read"},
		{"GET", "/api/system/refs/channel/c1", "notify:read"},
		{"GET", "/api/system/refs/notifyRule/r1", "notify:read"},
		{"GET", "/api/system/refs/site/l1%2Fs1", "webservice:read,perf:read"},
		{"GET", "/api/system/refs/storage/m1", "storage:read,backup:read,ssl:read,webdav:read,ftp:read,smb:read,fileusers:read,filebrowser:read,webservice:read"},
		{"GET", "/api/system/refs/rclone/m1", "rclone:read,webdav:read,ftp:read,smb:read,fileusers:read,filebrowser:read,webservice:read,ssl:read,storage:read"},
		{"GET", "/api/system/refs/other/x", Denied},
		{"POST", "/api/system/refs/waf/w1", Denied},
		{"GET", "/api/webservice/cert-impact", "webservice:read,ssl:read"},
		{"GET", "/api/webservice/route-match", "webservice:read"},
	}
	for _, c := range cases {
		if got := Required(c.method, c.path); got != c.want {
			t.Errorf("%s %s: %q，预期 %q", c.method, c.path, got, c.want)
		}
	}
	if Match([]string{"webservice:read"}, Required("GET", "/api/system/refs/waf/w1")) {
		t.Error("只有 webservice 读权限不应能查看 WAF 引用")
	}
	if !Match([]string{"waf:read", "webservice:write"}, Required("GET", "/api/system/refs/waf/w1")) {
		t.Error("具备两个模块的读权限（写包含读）应可访问")
	}
}

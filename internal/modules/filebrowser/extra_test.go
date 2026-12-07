package filebrowser

import (
	"encoding/json"
	"testing"
)

// 附加配置深度合并进 FileBrowser Quantum 配置：可以开启 OIDC 登录、改站点名称，
// 共享目录、监听端口、数据库等由 Gately 管理的键被拒绝。
func TestExtraConfig(t *testing.T) {
	inst := Instance{Name: "a", Port: 18080, Sources: []Source{{Path: t.TempDir()}}, AuthMethod: AuthPassword, AdminPassword: "secret-123",
		ExtraConfig: "auth:\n  methods:\n    password:\n      signup: true\n    oidc:\n      enabled: true\n      clientId: gately\nfrontend:\n  name: 家里的文件\n"}
	if err := inst.Validate(); err != nil {
		t.Fatal(err)
	}
	data, err := inst.Config(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("合并后的配置应为 JSON: %v\n%s", err, data)
	}
	methods := got["auth"].(map[string]any)["methods"].(map[string]any)
	pw := methods["password"].(map[string]any)
	if pw["enabled"] != true || pw["signup"] != true || methods["oidc"].(map[string]any)["clientId"] != "gately" {
		t.Fatalf("登录方式合并不符:\n%s", data)
	}
	if got["frontend"].(map[string]any)["name"] != "家里的文件" || got["http"].(map[string]any)["port"] != float64(18080) {
		t.Fatalf("合并结果不符:\n%s", data)
	}
	if srcs := got["server"].(map[string]any)["sources"].([]any); len(srcs) != 1 {
		t.Fatalf("共享目录丢失:\n%s", data)
	}
	for _, bad := range []string{
		"server:\n  sources:\n    - path: /\n",
		"http:\n  port: 80\n",
		"server:\n  database:\n    path: /tmp/x\n",
		"server:\n  port: 9000\n",
		"auth:\n  methods:\n    noauth: true\n",
		"auth:\n  methods:\n    password:\n      enabled: false\n",
	} {
		inst.ExtraConfig = bad
		if err := inst.Validate(); err == nil {
			t.Errorf("%q 应被拒绝", bad)
		}
	}
}

package app

import (
	"encoding/json"
	"testing"

	"github.com/wangwanjie/gately/internal/explain"
)

// TestRefsAPI 验证引用接口：参数校验、读取配置文件并标出未提供的模块。
func TestRefsAPI(t *testing.T) {
	a, srv, c := loginApp(t)
	if err := a.store.WriteRaw("notify", []byte(`{"channels":[{"key":"c1","name":"渠道","enable":true}],"rules":[{"key":"r1","name":"规则","enable":true,"channels":["c1"]}]}`)); err != nil {
		t.Fatal(err)
	}
	code, body := doJSON(t, c, "GET", srv.URL+"/api/system/refs/channel/c1", nil)
	if code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	var im explain.Impact
	_ = json.Unmarshal(body, &im)
	if !im.Found || len(im.Refs) != 1 || im.Refs[0].Effect != explain.EffectRuleSilent || len(im.Unavailable) != 1 || im.Unavailable[0] != "notify" {
		t.Fatalf("引用结果异常（测试实例没有通知模块，应标为未提供）: %s", body)
	}
	if code, _ := doJSON(t, c, "GET", srv.URL+"/api/system/refs/bogus/x", nil); code != 400 {
		t.Fatalf("未知类型应返回 400，实际 %d", code)
	}
	// 监听：只有端口转发模块，webservice/protoroute 标为未提供
	code, body = doJSON(t, c, "GET", srv.URL+"/api/system/refs/listener/l1", nil)
	_ = json.Unmarshal(body, &im)
	if code != 200 || len(im.Unavailable) != 2 {
		t.Fatalf("%d %s", code, body)
	}
}

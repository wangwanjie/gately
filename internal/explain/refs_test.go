package explain

import (
	"sync"
	"testing"
)

func fixtureCfgs() map[string][]byte {
	return map[string][]byte{
		"waf": []byte(`{"instances":[{"key":"w1","name":"主 WAF","enable":true},{"key":"w2","name":"备用","enable":false}]}`),
		"webservice": []byte(`{"listeners":[
			{"key":"l1","name":"HTTPS","enable":true,"listenIp":"","port":443,"httpPort":80,
			 "sites":[{"key":"a","name":"相册","enable":true,"domains":["a.test"],"waf":"w1"},
			          {"key":"b","enable":false,"domains":["b.test"],"waf":"w1"},
			          {"key":"c","enable":true,"domains":["c.test"],"waf":"w2"}],
			 "default":{"key":"default","enable":true,"waf":"w1"}},
			{"key":"l2","name":"内网","enable":false,"listenIp":"192.168.1.2","port":8080,
			 "sites":[{"key":"d","enable":true,"domains":["d.test"],"waf":"w1"}],"default":{"key":"default","enable":false}}]}`),
		"protoroute": []byte(`{"rules":[
			{"key":"p1","name":"分流","enable":true,"listenPorts":"8443","targetWeb":"l1","routes":[
				{"name":"走 Web","targetWeb":"l1"},
				{"name":"按地址","targetAddresses":["127.0.0.1"],"targetPort":443},
				{"name":"同端口","targetAddresses":["::1"]},
				{"name":"外部","targetAddresses":["10.0.0.5"],"targetPort":443},
				{"name":"停用","disabled":true,"targetWeb":"l1"}]},
			{"key":"p2","name":"直连","enable":false,"listenPorts":"80","targetAddresses":["localhost"]}]}`),
		"portforward": []byte(`{"rules":[
			{"key":"f1","name":"映射","enable":true,"listenPorts":"18443","targetAddresses":["127.0.0.1"],"targetPorts":"443"},
			{"key":"f2","name":"别处","enable":true,"listenPorts":"18080","targetAddresses":["192.168.1.2"],"targetPorts":"8080"},
			{"key":"f3","name":"内网监听","enable":true,"listenPorts":"28080","targetAddresses":["127.0.0.1"],"targetPorts":"8080"}]}`),
		"notify": []byte(`{"channels":[{"key":"c1","name":"企业微信","enable":true},{"key":"c2","name":"邮件","enable":true},{"key":"c3","name":"停用","enable":false}],
			"rules":[{"key":"r1","name":"只有一个","enable":true,"channels":["c1"]},
			         {"key":"r2","name":"还有邮件","enable":true,"channels":["c1","c2"]},
			         {"key":"r3","name":"另一个停用","enable":false,"channels":["c1","c3"]},
			         {"key":"r4","name":"无关","enable":true,"channels":["c2"]}]}`),
	}
}

func refKeys(im Impact) []string {
	var out []string
	for _, r := range im.Refs {
		out = append(out, r.Module+"/"+r.Parent+"/"+r.Key)
	}
	return out
}

func TestWAFRefs(t *testing.T) {
	im := Analyze(fixtureCfgs(), KindWAF, "w1", nil)
	if !im.Found || im.Name != "主 WAF" || !im.Enabled {
		t.Fatalf("实例信息异常: %+v", im)
	}
	want := []string{"webservice/l1/a", "webservice/l1/b", "webservice/l1/default", "webservice/l2/d"}
	if got := refKeys(im); len(got) != len(want) {
		t.Fatalf("引用 %v，预期 %v", got, want)
	}
	for i, r := range im.Refs {
		if r.Effect != EffectWAFBypass || r.Field != "waf" {
			t.Fatalf("影响异常: %+v", r)
		}
		enabled := []bool{true, false, true, false}[i]
		if r.Enabled != enabled {
			t.Fatalf("%s 启用状态应为 %v（停用的站点或监听为 false）", r.Key, enabled)
		}
	}
	if im.Refs[2].Type != "defaultSite" {
		t.Fatalf("默认站点类型异常: %+v", im.Refs[2])
	}
	if im := Analyze(fixtureCfgs(), KindWAF, "none", nil); im.Found || len(im.Refs) != 0 {
		t.Fatalf("不存在的实例: %+v", im)
	}
}

func TestListenerRefs(t *testing.T) {
	im := Analyze(fixtureCfgs(), KindListener, "l1", nil)
	if !im.Found || im.Contains != 4 {
		t.Fatalf("监听信息异常（3 个站点 + 已启用的默认站点）: %+v", im)
	}
	got := map[string]Ref{}
	for _, r := range im.Refs {
		got[r.Module+"/"+r.Parent+"/"+r.Key] = r
	}
	expect := map[string]struct {
		field    string
		inferred bool
		enabled  bool
		detail   string
	}{
		"protoroute//p1":      {"targetWeb", false, true, ""},
		"protoroute/p1/走 Web": {"targetWeb", false, true, ""},
		"protoroute/p1/按地址":   {"targetAddresses", true, true, "127.0.0.1:443"},
		"protoroute/p1/停用":    {"targetWeb", false, false, ""},
		"protoroute//p2":      {"targetAddresses", true, false, "localhost:80"},
		"portforward//f1":     {"targetAddresses", true, true, "127.0.0.1:443"},
	}
	if len(got) != len(expect) {
		t.Fatalf("引用 %v，预期 %v 项", refKeys(im), len(expect))
	}
	for k, e := range expect {
		r, ok := got[k]
		if !ok || r.Field != e.field || r.Inferred != e.inferred || r.Enabled != e.enabled || r.Detail != e.detail || r.Effect != EffectTargetLost {
			t.Fatalf("%s: %+v，预期 %+v", k, r, e)
		}
	}
	// 同端口路由：分流监听 8443，目标端口 0 即 8443，不是 l1 的端口，不推断
	if _, ok := got["protoroute/p1/同端口"]; ok {
		t.Fatal("目标端口与监听端口不符时不应推断")
	}
	// l2 只监听 192.168.1.2，发往回环地址的连接到不了它
	if im := Analyze(fixtureCfgs(), KindListener, "l2", nil); len(im.Refs) != 0 || im.Contains != 1 {
		t.Fatalf("绑定具体地址的监听不应按回环地址推断: %+v", im.Refs)
	}
}

func TestChannelRefs(t *testing.T) {
	im := Analyze(fixtureCfgs(), KindChannel, "c1", []string{"notify"})
	if !im.Found || im.Name != "企业微信" || len(im.Unavailable) != 1 {
		t.Fatalf("渠道信息异常: %+v", im)
	}
	effects := map[string]string{}
	for _, r := range im.Refs {
		effects[r.Key] = r.Effect
	}
	want := map[string]string{"r1": EffectRuleSilent, "r2": EffectChannelDropped, "r3": EffectRuleSilent}
	if len(effects) != len(want) {
		t.Fatalf("引用 %v，预期 %v", effects, want)
	}
	for k, v := range want {
		if effects[k] != v {
			t.Fatalf("%s 影响 %s，预期 %s", k, effects[k], v)
		}
	}
}

func TestRevisionAndMissingModules(t *testing.T) {
	cfgs := fixtureCfgs()
	a := Analyze(cfgs, KindWAF, "w1", nil).Revision
	if Analyze(cfgs, KindWAF, "w1", nil).Revision != a {
		t.Fatal("相同配置的摘要应相同")
	}
	// 无关模块变化不影响摘要；所涉模块变化后摘要不同
	cfgs["notify"] = []byte(`{}`)
	if Analyze(cfgs, KindWAF, "w1", nil).Revision != a {
		t.Fatal("无关模块变化不应改变摘要")
	}
	cfgs["webservice"] = []byte(`{"listeners":[]}`)
	im := Analyze(cfgs, KindWAF, "w1", nil)
	if im.Revision == a || len(im.Refs) != 0 {
		t.Fatalf("所涉配置变化后应重新计算: %+v", im)
	}
	// 缺少配置、配置损坏与未知类型都不报错
	if im := Analyze(map[string][]byte{"webservice": []byte("{bad")}, KindListener, "l1", nil); im.Found || im.Refs == nil {
		t.Fatalf("损坏的配置应按没有配置处理: %+v", im)
	}
	if Modules("nope") != nil || Analyze(nil, "nope", "x", nil).Found {
		t.Fatal("未知类型应不支持")
	}
}

// TestAnalyzeConcurrent 并发分析同一份配置，结果一致且无数据竞争。
func TestAnalyzeConcurrent(t *testing.T) {
	cfgs := fixtureCfgs()
	want := Analyze(cfgs, KindListener, "l1", nil).Revision
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, k := range []string{KindWAF, KindListener, KindChannel} {
				im := Analyze(cfgs, k, "l1", nil)
				if k == KindListener && im.Revision != want {
					t.Error("并发结果不一致")
				}
			}
		}()
	}
	wg.Wait()
}

func TestSiteRefs(t *testing.T) {
	cfgs := fixtureCfgs()
	cfgs["perf"] = []byte(`{"rules":[
		{"key":"p1","name":"只看相册","enable":true,"sites":["l1/a"]},
		{"key":"p2","name":"相册和 c","enable":true,"sites":["l1/a","l1/c"]},
		{"key":"p3","name":"全部站点","enable":true,"sites":[]},
		{"key":"p4","name":"停用的","enable":false,"sites":["l1/c"]}]}`)
	im := Analyze(cfgs, KindSite, "l1/a", nil)
	if !im.Found || im.Name != "相册" || im.Contains != 1 {
		t.Fatalf("站点信息异常: %+v", im)
	}
	effects := map[string]string{}
	for _, r := range im.Refs {
		effects[r.Key] = r.Effect
	}
	if len(effects) != 2 || effects["p1"] != EffectPerfRuleIdle || effects["p2"] != EffectSiteUnwatched {
		t.Fatalf("单个站点影响异常: %v", effects)
	}
	// 批量：一起删除 a 与 c 时 p2 也不再对任何站点生效；重复与空白项忽略
	im = Analyze(cfgs, KindSite, "l1/a, l1/c,,l1/a", nil)
	effects = map[string]string{}
	for _, r := range im.Refs {
		effects[r.Key] = r.Effect
	}
	if !im.Found || im.Contains != 2 || effects["p2"] != EffectPerfRuleIdle || effects["p4"] != EffectPerfRuleIdle || len(effects) != 3 {
		t.Fatalf("批量影响异常: %+v %v", im, effects)
	}
	// 规则中其他站点已删除或已停用时不算仍在监控：b 已停用、x 不存在
	cfgs["perf"] = []byte(`{"rules":[{"key":"p5","name":"含失效站点","enable":true,"sites":["l1/a","l1/b","l1/x"]}]}`)
	if im := Analyze(cfgs, KindSite, "l1/a", nil); len(im.Refs) != 1 || im.Refs[0].Effect != EffectPerfRuleIdle {
		t.Fatalf("其他站点都已失效时应为 perfRuleIdle: %+v", im.Refs)
	}
	// 不存在的站点：Found 为 false
	if im := Analyze(cfgs, KindSite, "l1/a,l1/none", nil); im.Found || im.Contains != 1 {
		t.Fatalf("部分不存在: %+v", im)
	}
	// 默认站点可以停用，按「监听key/default」引用
	cfgs["perf"] = []byte(`{"rules":[{"key":"pd","name":"默认站点","enable":true,"sites":["l1/default"]}]}`)
	if im := Analyze(cfgs, KindSite, "l1/default", nil); !im.Found || len(im.Refs) != 1 || im.Refs[0].Effect != EffectPerfRuleIdle {
		t.Fatalf("默认站点应能分析: %+v", im)
	}
	if im := Analyze(cfgs, KindSite, " , ", nil); im.Found || len(im.Refs) != 0 {
		t.Fatalf("空列表: %+v", im)
	}
	if Modules(KindSite)[1] != "perf" {
		t.Fatal("站点分析需要读取 perf 配置")
	}
}

package tailscale

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestNormalizeTCPTarget(t *testing.T) {
	for in, want := range map[string]string{"22": "127.0.0.1:22", "127.0.0.1:2222": "127.0.0.1:2222", "tcp://nas.lan:22": "nas.lan:22", " [::1]:22 ": "[::1]:22"} {
		if got, err := normalizeTCPTarget(in); err != nil || got != want {
			t.Errorf("%q 应规范化为 %q: %q %v", in, want, got, err)
		}
	}
	for _, in := range []string{"", "0", "70000", "nas.lan", ":22", "http://a:80", "u@h:22", "h:22/x", "a b:22"} {
		if got, err := normalizeTCPTarget(in); err == nil {
			t.Errorf("%q 应被拒绝，得到 %q", in, got)
		}
	}
}

func TestValidateServices(t *testing.T) {
	got, err := validateServices([]Service{
		{Enable: true, Name: " svc:Forgejo ", Endpoints: []ServiceEndpoint{{Target: "3000"}, {Proto: "TCP", Port: 22, Target: "2222", ProxyProtocol: 2}, {Proto: "http", Target: "3000"}}},
		{Name: "a", Endpoints: []ServiceEndpoint{{Target: "80"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []ServiceEndpoint{{"https", 443, "http://127.0.0.1:3000", 0}, {"tcp", 22, "127.0.0.1:2222", 2}, {"http", 80, "http://127.0.0.1:3000", 0}}
	if got[0].Name != "forgejo" || !slices.Equal(got[0].Endpoints, want) {
		t.Errorf("规范化错误: %+v", got[0])
	}
	if tagged, err := validateServices([]Service{{Name: "a", Tags: []string{"web", "tag:web"}, Endpoints: []ServiceEndpoint{{Target: "80"}}}}); err != nil || !slices.Equal(tagged[0].Tags, []string{"tag:web"}) {
		t.Errorf("标签应补前缀并去重: %+v %v", tagged, err)
	}
	if got[0].ID == "" || got[0].ID == got[1].ID {
		t.Errorf("ID 应非空且唯一: %+v", got)
	}
	ep := []ServiceEndpoint{{Target: "80"}}
	bad := map[string][]Service{
		"名称为空":          {{Endpoints: ep}},
		"名称含点":          {{Name: "a.b", Endpoints: ep}},
		"连字符开头":         {{Name: "-a", Endpoints: ep}},
		"名称过长":          {{Name: strings.Repeat("a", 64), Endpoints: ep}},
		"名称重复":          {{Name: "a", Endpoints: ep}, {Name: "A", Endpoints: ep}},
		"没有端口":          {{Name: "a"}},
		"端口重复":          {{Name: "a", Endpoints: []ServiceEndpoint{{Port: 80, Target: "1"}, {Proto: "http", Target: "2"}}}},
		"端口越界":          {{Name: "a", Endpoints: []ServiceEndpoint{{Port: 70000, Target: "1"}}}},
		"tcp 缺端口":       {{Name: "a", Endpoints: []ServiceEndpoint{{Proto: "tcp", Target: "1"}}}},
		"未知协议":          {{Name: "a", Endpoints: []ServiceEndpoint{{Proto: "udp", Port: 1, Target: "1"}}}},
		"PROXY 版本":      {{Name: "a", Endpoints: []ServiceEndpoint{{Proto: "tcp", Port: 1, Target: "1", ProxyProtocol: 3}}}},
		"PROXY 用于 http": {{Name: "a", Endpoints: []ServiceEndpoint{{Target: "1", ProxyProtocol: 1}}}},
		"标签无效":          {{Name: "a", Tags: []string{"a b"}, Endpoints: ep}},
		"后端含账号":         {{Name: "a", Endpoints: []ServiceEndpoint{{Target: "http://u:p@h:1"}}}},
		"备注过长":          {{Name: "a", Remark: strings.Repeat("中", 201), Endpoints: ep}},
		"数量超限":          make([]Service, maxServices+1),
		"端口数超限":         {{Name: "a", Endpoints: make([]ServiceEndpoint, maxServiceEndpoints+1)}},
	}
	for name, list := range bad {
		if _, err := validateServices(list); err == nil {
			t.Errorf("%s 应被拒绝", name)
		}
	}
}

func TestRetireServices(t *testing.T) {
	old := []Service{{Name: "a", Enable: true}, {Name: "b", Enable: true}, {Name: "c"}}
	updated := []Service{{Name: "a", Enable: true}, {Name: "b"}, {Name: "d", Enable: true}}
	// b 停用要撤销；d 重新启用，从待撤销中去掉；c 原本就没有发布
	if got := retireServices([]string{"d", "e"}, old, updated); !slices.Equal(got, []string{"e", "b"}) {
		t.Errorf("待撤销列表错误: %v", got)
	}
}

// TestServiceApplyDiff 验证只执行有差异的命令：未变化的只补宣告，后端变化只重设该端口，协议变化与多余端口先移除。
func TestServiceApplyDiff(t *testing.T) {
	s := Service{Name: "app", Endpoints: []ServiceEndpoint{{"https", 443, "http://127.0.0.1:80", 0}, {"tcp", 22, "127.0.0.1:22", 0}}}
	full := func() map[int]ServiceEndpoint {
		return map[int]ServiceEndpoint{443: s.Endpoints[0], 22: s.Endpoints[1]}
	}
	add443, add22 := "serve --service=svc:app --https=443 http://127.0.0.1:80", "serve --service=svc:app --tcp=22 tcp://127.0.0.1:22"
	cases := []struct {
		name string
		edit func(map[int]ServiceEndpoint)
		fail string
		want []string
	}{
		{"无变化", func(map[int]ServiceEndpoint) {}, "", []string{"serve advertise svc:app"}},
		{"缺一个端口", func(c map[int]ServiceEndpoint) { delete(c, 22) }, "", []string{add22}},
		{"后端变化", func(c map[int]ServiceEndpoint) { c[443] = ServiceEndpoint{"https", 443, "http://127.0.0.1:81", 0} }, "", []string{add443}},
		{"PROXY 协议变化", func(c map[int]ServiceEndpoint) { c[22] = ServiceEndpoint{"tcp", 22, "127.0.0.1:22", 2} }, "", []string{add22}},
		{"协议变化", func(c map[int]ServiceEndpoint) { c[443] = ServiceEndpoint{"http", 443, "http://127.0.0.1:80", 0} }, "", []string{"serve --yes --service=svc:app --http=443 off", add443}},
		{"多余端口", func(c map[int]ServiceEndpoint) { c[8080] = ServiceEndpoint{"http", 8080, "http://127.0.0.1:1", 0} }, "", []string{"serve --yes --service=svc:app --http=8080 off", "serve advertise svc:app"}},
		{"移除失败时整个重建", func(c map[int]ServiceEndpoint) { c[443] = ServiceEndpoint{"https", 443, "", 0} }, "off", []string{"serve --yes --service=svc:app --https=443 off", "serve clear svc:app", add443, add22}},
	}
	for _, c := range cases {
		cur := full()
		c.edit(cur)
		var got []string
		msg, _ := s.apply(cur, func(args ...string) (string, bool) {
			l := strings.Join(args, " ")
			got = append(got, l)
			if c.fail != "" && strings.HasSuffix(l, c.fail) {
				return "handler does not exist", false
			}
			return "", false
		})
		if msg != "" || !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q %s", c.name, got, c.want, msg)
		}
	}
}

func TestDecodeServeStatus(t *testing.T) {
	raw, err := decodeServeStatus([]byte("Warning: client version \"1.2\" != tailscaled server version \"1.3\"\n" + `{"Services":{"svc:a":{"TCP":{"22":{"TCPForward":"127.0.0.1:22","ProxyProtocol":2},"443":{"HTTPS":true},"80":{"HTTP":true},"99":{"TCPForward":"127.0.0.1:9","TerminateTLS":"a.t.ts.net"}},
	"Web":{"a.t.ts.net:443":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:1"}}},"a.t.ts.net:80":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:2"},"/x":{"Proxy":"http://127.0.0.1:3"}}}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	got := serviceEndpoints(raw.Services["svc:a"], "a.t.ts.net")
	want := map[int]ServiceEndpoint{22: {"tcp", 22, "127.0.0.1:22", 2}, 443: {"https", 443, "http://127.0.0.1:1", 0}, 80: {"http", 80, "", 0}, 99: {"tcp", 99, "", 0}}
	for p, w := range want {
		if got[p] != w {
			t.Errorf("端口 %d 应为 %+v: %+v", p, w, got[p])
		}
	}
	if _, err := decodeServeStatus([]byte("{bad")); err == nil {
		t.Error("损坏的 JSON 应报错，避免误判为空配置后清空")
	}
	if len(serviceEndpoints(nil, "x")) != 0 {
		t.Error("不存在的 Service 应得到空列表")
	}
}

// waitServices 等待最近一次 Service 应用结束。
func waitServices(t *testing.T, m *Module) {
	t.Helper()
	waitFor(t, "Service 应用完成", func() bool {
		rt := runOf(m, "a")
		rt.serveMu.Lock()
		defer rt.serveMu.Unlock()
		return !rt.serviceState.busy && !rt.serviceState.at.IsZero()
	})
}

// TestServicesLifecycle 用假的 tailscale 命令走完整流程：发布、状态、读回保存、停用撤销、实例表单不丢失、重启后补宣告。
func TestServicesLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	state := filepath.Join(t.TempDir(), "serve.json")
	m, url, calls := startServeModule(t, `case "$*" in
*"serve status --json"*) cat `+state+` 2>/dev/null; exit 0;;
*"status --json"*) echo '{"BackendState":"Running","MagicDNSSuffix":"tail1.ts.net","CertDomains":["n.tail1.ts.net"],"Self":{"HostName":"n","DNSName":"n.tail1.ts.net.","Tags":["tag:server"],"CapMap":{"service-host":[{"svc:git":["100.99.0.1"]}],"https":null}}}';;
*"--service=svc:bad"*) echo "service hosts must be tagged nodes"; exit 1;;
esac
exit 0`, true)
	waitUp(t, calls)
	waitServices(t, m)
	if got := serveCalls(calls); len(got) != 0 {
		t.Fatalf("没有 Service 时不应执行 serve 命令: %v", got)
	}
	body := map[string]any{"services": []Service{
		{Enable: true, Name: "git", Endpoints: []ServiceEndpoint{{Target: "3000"}, {Proto: "tcp", Port: 22, Target: "2222", ProxyProtocol: 1}}},
		{Enable: true, Name: "wait", Endpoints: []ServiceEndpoint{{Proto: "http", Port: 8888, Target: "8081"}}},
		{Enable: true, Name: "bad", Endpoints: []ServiceEndpoint{{Target: "1"}}},
		{Name: "off", Endpoints: []ServiceEndpoint{{Target: "1"}}},
	}}
	if code := doJSON(t, "PUT", url+"/services", body, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "发布完成", func() bool { return strings.Contains(strings.Join(serveCalls(calls), "\n"), "svc:bad") })
	waitServices(t, m)
	all := strings.Join(serveCalls(calls), "\n")
	for _, w := range []string{"serve --service=svc:git --https=443 http://127.0.0.1:3000", "serve --service=svc:git --tcp=22 --proxy-protocol=1 tcp://127.0.0.1:2222", "serve --service=svc:wait --http=8888 http://127.0.0.1:8081"} {
		if !strings.Contains(all, w) {
			t.Errorf("缺少命令 %q:\n%s", w, all)
		}
	}
	if strings.Contains(all, "svc:off") || strings.Contains(all, "reset") {
		t.Errorf("停用的不应发布，也不应 reset:\n%s", all)
	}
	// tailscaled 中已有配置，外加一个其他来源的 Service
	if err := os.WriteFile(state, []byte(`{"Services":{
	"svc:git":{"TCP":{"443":{"HTTPS":true},"22":{"TCPForward":"127.0.0.1:2222","ProxyProtocol":1}},"Web":{"git.tail1.ts.net:443":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:3000"}}}}},
	"svc:wait":{"TCP":{"8888":{"HTTP":true}},"Web":{"wait.tail1.ts.net:8888":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:8081"}}}}},
	"svc:docktail":{"TCP":{"80":{"HTTP":true}}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var v ServicesView
	if code := doJSON(t, "GET", url+"/services", nil, &v); code != 200 {
		t.Fatal(code)
	}
	states := []string{}
	for _, s := range v.Services {
		states = append(states, s.State)
	}
	if !slices.Equal(states, []string{serviceActive, serviceWaiting, serviceError, serviceDisabled}) {
		t.Errorf("状态错误: %v", states)
	}
	if !v.Running || !v.Tagged || !v.HTTPSReady || !slices.Equal(v.Foreign, []string{"docktail"}) {
		t.Errorf("视图错误: %+v", v)
	}
	if g := v.Services[0]; g.Endpoints[0].URL != "https://git.tail1.ts.net" || g.Endpoints[1].URL != "git.tail1.ts.net:22" || !slices.Equal(g.IPs, []string{"100.99.0.1"}) {
		t.Errorf("地址错误: %+v", g)
	}
	if v.Services[1].Endpoints[0].URL != "http://wait.tail1.ts.net:8888" || !strings.Contains(v.Services[2].Error, "标签身份") {
		t.Errorf("视图错误: %+v", v.Services)
	}

	// 读回视图去掉 bad、停用 git 后保存：git 撤销，wait 未改动只补宣告，docktail 不受影响
	n := len(serveCalls(calls))
	v.Services[0].Enable = false
	if code := doJSON(t, "PUT", url+"/services", map[string]any{"services": []ServiceView{v.Services[0], v.Services[1], v.Services[3]}}, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "撤销记录清空", func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		return len(m.findInstance("a").RetiredServices) == 0
	})
	waitServices(t, m)
	var got []string
	for _, l := range serveCalls(calls)[n:] {
		got = append(got, l[strings.Index(l, "serve "):])
	}
	if !slices.Equal(got, []string{"serve clear svc:git", "serve drain svc:bad", "serve advertise svc:wait"}) {
		t.Errorf("命令错误: %q", got)
	}

	// 实例表单不带 Service：保留；非法内容被拒绝且不改动
	inst := *m.findInstance("a")
	inst.Services, inst.Remark = nil, "改备注"
	if code := doJSON(t, "PUT", url, inst, nil); code != 200 || len(m.findInstance("a").Services) != 3 {
		t.Errorf("修改实例应保留 Service: %d", code)
	}
	if code := doJSON(t, "PUT", url+"/services", map[string]any{"services": []Service{{Name: "A B"}}}, nil); code != 400 || len(m.findInstance("a").Services) != 3 {
		t.Errorf("非法 Service 应被拒绝: %d", code)
	}
	// 停用实例：撤销启用中的 Service；重新启用后再次宣告
	if code := doJSON(t, "PUT", url+"/enable", map[string]bool{"enable": false}, nil); code != 200 {
		t.Fatal(code)
	}
	if l := serveCalls(calls); !strings.HasSuffix(l[len(l)-1], "serve clear svc:wait") {
		t.Errorf("停用实例应撤销 Service: %v", l)
	}
	n = len(serveCalls(calls))
	if code := doJSON(t, "PUT", url+"/enable", map[string]bool{"enable": true}, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "启用后宣告", func() bool { return len(serveCalls(calls)) > n })
	if l := serveCalls(calls); !strings.HasSuffix(l[n], "serve advertise svc:wait") {
		t.Errorf("启用后应补宣告: %v", l[n:])
	}
}

// TestServicesRetiredWhileStopped 验证实例停用期间删除 Service 时记录待撤销，下次启动后撤销。
func TestServicesRetiredWhileStopped(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	m, url, calls := startServeModule(t, "case \"$*\" in\n"+runningStatus+"\nesac\nexit 0", false)
	put := func(list []Service) {
		t.Helper()
		if code := doJSON(t, "PUT", url+"/services", map[string]any{"services": list}, nil); code != 200 {
			t.Fatal(code)
		}
	}
	put([]Service{{Enable: true, Name: "app", Endpoints: []ServiceEndpoint{{Target: "80"}}}})
	put([]Service{})
	if got := m.findInstance("a").RetiredServices; !slices.Equal(got, []string{"app"}) {
		t.Fatalf("应记录待撤销: %v", got)
	}
	if code := doJSON(t, "PUT", url+"/enable", map[string]bool{"enable": true}, nil); code != 200 {
		t.Fatal(code)
	}
	waitFor(t, "启动后撤销", func() bool { return strings.Contains(strings.Join(serveCalls(calls), "\n"), "serve drain svc:app") })
	waitFor(t, "记录清空", func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		return len(m.findInstance("a").RetiredServices) == 0
	})
	time.Sleep(50 * time.Millisecond)
}

// 停用实例时先撤销对公网开放的 Funnel：撤销 Service 很慢、用完时限时也不能把它留下。
func TestDisableWithdrawsFunnelFirst(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("使用 shell 脚本模拟程序")
	}
	m, url, calls := startServeModule(t, `case "$*" in
*"serve status --json"*) echo '{"TCP":{"443":{"HTTPS":true}},"AllowFunnel":{"n.tail1.ts.net:443":true},"Services":{"svc:app":{"TCP":{"443":{"HTTPS":true}}}}}'; exit 0;;
*"status --json"*) echo '{"BackendState":"Running","MagicDNSSuffix":"tail1.ts.net","CertDomains":["n.tail1.ts.net"],"Self":{"HostName":"n","DNSName":"n.tail1.ts.net.","Tags":["tag:server"]}}';;
esac
exit 0`, true)
	waitUp(t, calls)
	if code := doJSON(t, "PUT", url+"/serve", map[string]any{"rules": []ServeRule{{Enable: true, Funnel: true, Port: 443, Target: "3000"}}}, nil); code != 200 {
		t.Fatal(code)
	}
	body := map[string]any{"services": []Service{{Enable: true, Name: "app", Endpoints: []ServiceEndpoint{{Proto: "https", Port: 443, Target: "3000"}}}}}
	if code := doJSON(t, "PUT", url+"/services", body, nil); code != 200 {
		t.Fatal(code)
	}
	waitServices(t, m)
	waitFor(t, "规则应用完成", func() bool {
		rt := runOf(m, "a")
		rt.serveMu.Lock()
		defer rt.serveMu.Unlock()
		return !rt.serve.at.IsZero() && !rt.serve.busy
	})
	n := len(serveCalls(calls))
	if code := doJSON(t, "PUT", url+"/enable", map[string]bool{"enable": false}, nil); code != 200 {
		t.Fatal(code)
	}
	all := strings.Join(serveCalls(calls)[n:], "\n")
	off, clear := strings.Index(all, "--https=443 off"), strings.Index(all, "svc:app")
	if off < 0 || clear < 0 || off > clear {
		t.Errorf("应先撤销节点的 Serve / Funnel，再撤销 Service:\n%s", all)
	}
}

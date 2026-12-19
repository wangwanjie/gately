package fwopen

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// 飞牛 fnOS 1.2 的 fw.conf（节选），含用户自己添加的规则与界面写入的精简格式规则
const fnosSample = `[{"profile": "default", "enable": true, "workmode": "auto", "txfallback": true, "rxfallback": false, "allowlan": true, "rules": [` +
	`{"ifname": "ALL", "flowdir": 1, "ports": {"type": 0, "ranges": {"ports": [21, 80, 443], "range": {"from": 0, "to": 0}, "process": []}}, "pro": 0, "ips": {"type": 0, "ip": "[::0.0.0.0]", "cidr": {"net": "", "len": 0}, "country": ""}, "allow": true, "priority": 0, "memo": "System default rule", "enable": true},` +
	`{"ifname": "ALL", "flowdir": 0, "ports": {"type": 0, "ranges": {"ports": [21, 80, 443], "range": {"from": 0, "to": 0}, "process": []}}, "pro": 0, "ips": {"type": 0, "ip": "[::0.0.0.0]", "cidr": {"net": "", "len": 0}, "country": ""}, "allow": true, "priority": 1, "enable": true},` +
	`{"ifname": "ALL", "flowdir": 1, "pro": 1, "ports": {"type": 0, "ranges": {"ports": [4434]}}, "ips": {"type": 0, "ip": "[::0.0.0.0]"}, "priority": 2, "allow": true, "enable": true, "memo": ""},` +
	`{"ifname": "ALL", "flowdir": 0, "pro": 1, "ports": {"type": 0, "ranges": {"ports": [4434]}}, "ips": {"type": 0, "ip": "[::0.0.0.0]"}, "priority": 3, "allow": true, "enable": true, "memo": ""}` +
	`]}]`

// setupFnos 把配置文件与服务程序路径指向临时目录，重启改为计数。
func setupFnos(t *testing.T, conf string) (string, *atomic.Int32) {
	t.Helper()
	dir := t.TempDir()
	confPath := filepath.Join(dir, "fw.conf")
	if err := os.WriteFile(confPath, []byte(conf), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "security_service")
	if err := os.WriteFile(bin, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	var restarts atomic.Int32
	oldConf, oldBin, oldReload := fnosConfPath, fnosServiceBin, fnosReload
	fnosConfPath, fnosServiceBin = confPath, bin
	r := &fnosReloader{gap: 50 * time.Millisecond, coalesce: 10 * time.Millisecond,
		restart: func(context.Context) error { restarts.Add(1); return nil }}
	fnosReload = r
	t.Cleanup(func() {
		// 等待尚未执行的重启，避免影响下一个测试
		for {
			r.mu.Lock()
			p := r.pending
			r.mu.Unlock()
			if !p {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		fnosConfPath, fnosServiceBin, fnosReload = oldConf, oldBin, oldReload
	})
	return confPath, &restarts
}

type fnosRuleView struct {
	Flowdir  int    `json:"flowdir"`
	Pro      int    `json:"pro"`
	Priority int    `json:"priority"`
	Memo     string `json:"memo"`
	Allow    bool   `json:"allow"`
	Enable   bool   `json:"enable"`
	Ports    struct {
		Type   int `json:"type"`
		Ranges struct {
			Ports []int `json:"ports"`
			Range *struct {
				From int `json:"from"`
				To   int `json:"to"`
			} `json:"range"`
		} `json:"ranges"`
	} `json:"ports"`
}

func readFnos(t *testing.T, path string) ([]map[string]any, []fnosRuleView) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var profiles []map[string]any
	if err := json.Unmarshal(b, &profiles); err != nil {
		t.Fatalf("配置不是合法 JSON: %v\n%s", err, b)
	}
	var doc []struct {
		Rules []fnosRuleView `json:"rules"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	return profiles, doc[0].Rules
}

// fnosOnly 只返回飞牛防火墙一个 target 的后端，避免测试读写宿主机的 nftables / iptables。
type fnosOnly struct{ cmdBackend }

func (b *fnosOnly) targets(context.Context) ([]target, map[string][]existing, error) {
	b.fnos = nil
	st, t, rules, err := loadFnos()
	if err != nil {
		return nil, nil, err
	}
	b.fnos = st
	return []target{t}, map[string][]existing{t.String(): rules}, nil
}

func TestFnosAddDelete(t *testing.T) {
	path, restarts := setupFnos(t, fnosSample)
	m := newTestManager(&fnosOnly{})

	status, ok := m.set("pf:a", []Port{{Proto: "tcp", Port: 8080}, {Proto: "udp", Port: 9000, End: 9010}, {Iface: "et0"}}, nil)
	if !ok || !strings.Contains(status, "飞牛系统防火墙") {
		t.Fatalf("status = %q ok=%v", status, ok)
	}
	profiles, rules := readFnos(t, path)
	// 其他字段与用户的规则原样保留
	if profiles[0]["workmode"] != "auto" || profiles[0]["allowlan"] != true {
		t.Fatalf("profile fields changed: %v", profiles[0])
	}
	if len(rules) != 8 {
		t.Fatalf("want 4 old + 4 new rules, got %d: %+v", len(rules), rules)
	}
	if rules[2].Pro != 1 || rules[2].Ports.Ranges.Ports[0] != 4434 || rules[2].Ports.Ranges.Range != nil {
		t.Fatalf("user rule changed: %+v", rules[2])
	}
	for i, r := range rules {
		if r.Priority != i {
			t.Fatalf("priority not sequential: %+v", rules)
		}
	}
	// 新规则排在后面，每个端口一对入站 / 出站规则
	tcp, tcpOut, udp, udpOut := rules[4], rules[5], rules[6], rules[7]
	if tcp.Flowdir != 1 || tcpOut.Flowdir != 0 || tcp.Pro != 1 || tcp.Ports.Type != 0 || tcp.Ports.Ranges.Ports[0] != 8080 ||
		!tcp.Allow || !tcp.Enable || tcp.Memo != comment("pf:a", Port{Proto: "tcp", Port: 8080}) || tcpOut.Memo != tcp.Memo {
		t.Fatalf("tcp rules = %+v %+v", tcp, tcpOut)
	}
	if udp.Pro != 2 || udp.Ports.Type != 1 || udp.Ports.Ranges.Range.From != 9000 || udp.Ports.Ranges.Range.To != 9010 || udpOut.Flowdir != 0 {
		t.Fatalf("udp rules = %+v %+v", udp, udpOut)
	}

	waitRestarts(t, restarts, 1)

	// 再次对账没有变化时不改文件、不重启
	before, _ := os.ReadFile(path)
	m.reconcile(context.Background(), true)
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("unchanged reconcile rewrote fw.conf")
	}
	time.Sleep(100 * time.Millisecond)
	if n := restarts.Load(); n != 1 {
		t.Fatalf("restarts = %d after no-op reconcile", n)
	}

	// 用户在系统设置里删掉了规则：定时对账补回
	_ = os.WriteFile(path, []byte(fnosSample), 0o644)
	m.reconcile(context.Background(), true)
	if _, rules := readFnos(t, path); len(rules) != 8 {
		t.Fatalf("rules not restored: %d", len(rules))
	}

	// 撤销后只删掉 Gately 的规则，优先级重新连续编号
	m.clear("pf:a")
	_, rules = readFnos(t, path)
	if len(rules) != 4 || rules[3].Priority != 3 || rules[2].Ports.Ranges.Ports[0] != 4434 {
		t.Fatalf("after clear = %+v", rules)
	}
	// 补回与撤销接连发生，可能合并为一次重启
	waitRestartsAtLeast(t, restarts, 2)
}

func waitRestartsAtLeast(t *testing.T, n *atomic.Int32, want int32) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for n.Load() < want && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := n.Load(); got < want {
		t.Fatalf("restarts = %d, want >= %d", got, want)
	}
}

func waitRestarts(t *testing.T, n *atomic.Int32, want int32) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for n.Load() < want && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := n.Load(); got != want {
		t.Fatalf("restarts = %d, want %d", got, want)
	}
}

func TestFnosPolicy(t *testing.T) {
	cases := []struct {
		conf   string
		needed bool
	}{
		{fnosSample, true},
		{strings.Replace(fnosSample, `"enable": true, "workmode"`, `"enable": false, "workmode"`, 1), false},
		{strings.Replace(fnosSample, `"rxfallback": false`, `"rxfallback": true`, 1), false},
	}
	for i, c := range cases {
		path, _ := setupFnos(t, c.conf)
		m := newTestManager(&fnosOnly{})
		status, ok := m.set("pf:a", []Port{{Proto: "tcp", Port: 8080}}, nil)
		_, rules := readFnos(t, path)
		if !ok || (len(rules) == 6) != c.needed {
			t.Fatalf("case %d: ok=%v rules=%d status=%q", i, ok, len(rules), status)
		}
	}
}

// 防火墙关闭后遗留的 Gately 规则被删除；其他实例与用户的规则不动
func TestFnosKeepsForeign(t *testing.T) {
	conf := strings.Replace(fnosSample, `"memo": ""}]}]`,
		`"memo": ""},{"flowdir": 1, "priority": 9, "memo": "`+commentPrefix+`ffffffff:pf:b:tcp-1"},{"flowdir": 1, "priority": 10, "memo": "`+comment("pf:old", Port{Proto: "tcp", Port: 1})+`"}]}]`, 1)
	path, restarts := setupFnos(t, conf)
	m := newTestManager(&fnosOnly{})
	m.reconcile(context.Background(), false)
	_, rules := readFnos(t, path)
	if len(rules) != 5 || !strings.Contains(rules[4].Memo, "ffffffff") {
		t.Fatalf("rules = %+v", rules)
	}
	waitRestarts(t, restarts, 1)
}

// 接连的修改合并为一次重启，并与上次重启保持间隔
func TestFnosReloadCoalesce(t *testing.T) {
	_, restarts := setupFnos(t, fnosSample)
	fnosReload.gap = 200 * time.Millisecond
	for range 5 {
		fnosReload.request()
	}
	waitRestarts(t, restarts, 1)
	start := time.Now()
	fnosReload.request()
	waitRestarts(t, restarts, 2)
	if d := time.Since(start); d < 150*time.Millisecond {
		t.Fatalf("second restart after %v, want gap", d)
	}
}

// 规则总数接近上限时不再写入，已写入的规则仍然保存
func TestFnosRuleLimit(t *testing.T) {
	path, _ := setupFnos(t, fnosSample)
	m := newTestManager(&fnosOnly{})
	var ports []Port
	for i := range 50 {
		ports = append(ports, Port{Proto: "tcp", Port: 20000 + i})
	}
	status, ok := m.set("pf:a", ports, nil)
	if ok || !strings.Contains(status, "上限") {
		t.Fatalf("status = %q ok=%v", status, ok)
	}
	if _, rules := readFnos(t, path); len(rules) != fnosMaxRules {
		t.Fatalf("rules = %d, want %d", len(rules), fnosMaxRules)
	}
}

func TestFnosBadConfig(t *testing.T) {
	setupFnos(t, "not json")
	m := newTestManager(&fnosOnly{})
	status, ok := m.set("pf:a", []Port{{Proto: "tcp", Port: 8080}}, nil)
	if ok || !strings.Contains(status, "飞牛防火墙配置") {
		t.Fatalf("status = %q ok=%v", status, ok)
	}
}

// TestFnosLive 在真实的飞牛 fnOS 上验证放行与撤销，仅在设置 GATELY_FWOPEN_FNOS_LIVE 时运行（需要 root）。
// 测试监听 TCP 34997 并放行，打印 OPENED 后等待 /tmp/fnos-live-next 出现（期间从其他主机检查能否连通），
// 删除该文件后撤销放行并打印 CLOSED，再等待它出现后结束。
func TestFnosLive(t *testing.T) {
	if os.Getenv("GATELY_FWOPEN_FNOS_LIVE") == "" {
		t.Skip("未设置 GATELY_FWOPEN_FNOS_LIVE")
	}
	if !fnosAvailable() {
		t.Fatal("不是飞牛 fnOS")
	}
	ln, err := net.Listen("tcp", ":34997")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	waitNext := func(stage string) {
		t.Log(stage)
		fmt.Println(stage)
		for {
			if _, err := os.Stat("/tmp/fnos-live-next"); err == nil {
				_ = os.Remove("/tmp/fnos-live-next")
				return
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
	status, ok := Set("live:fnos", []Port{{Proto: "tcp", Port: 34997}, {Proto: "udp", Port: 34990, End: 34995}}, nil)
	t.Logf("Set: ok=%v %s", ok, status)
	if !ok || !strings.Contains(status, "飞牛系统防火墙") {
		t.Fatal(status)
	}
	time.Sleep(8 * time.Second)
	waitNext("OPENED")
	Clear("live:fnos")
	time.Sleep(8 * time.Second)
	waitNext("CLOSED")
}

// 读取之后配置被系统设置页面改过时放弃写入，用户刚保存的内容不被覆盖
func TestFnosSaveConflict(t *testing.T) {
	path, _ := setupFnos(t, fnosSample)
	st, _, _, err := loadFnos()
	if err != nil {
		t.Fatal(err)
	}
	if err := st.add("c", Port{Proto: "tcp", Port: 8080}); err != nil {
		t.Fatal(err)
	}
	user := strings.Replace(fnosSample, `"memo": ""}]}]`, `"memo": "user-new"}]}]`, 1)
	if err := os.WriteFile(path, []byte(user), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := st.save(); !errors.Is(err, errFnosChanged) {
		t.Fatalf("save err = %v, want errFnosChanged", err)
	}
	if b, _ := os.ReadFile(path); string(b) != user {
		t.Fatalf("user config overwritten: %s", b)
	}
	// 重新读取后可以写入
	st, _, _, err = loadFnos()
	if err != nil {
		t.Fatal(err)
	}
	if err := st.add("c", Port{Proto: "tcp", Port: 8080}); err != nil {
		t.Fatal(err)
	}
	if err := st.save(); err != nil {
		t.Fatal(err)
	}
	if _, rules := readFnos(t, path); len(rules) != 6 || rules[3].Memo != "user-new" {
		t.Fatalf("rules = %+v", rules)
	}
}

// 防火墙未启用时删除遗留规则只改文件，不重启 security_service
func TestFnosDisabledNoRestart(t *testing.T) {
	conf := strings.Replace(fnosSample, `"memo": ""}]}]`,
		`"memo": ""},{"flowdir": 1, "priority": 10, "memo": "`+comment("pf:old", Port{Proto: "tcp", Port: 1})+`"}]}]`, 1)
	conf = strings.Replace(conf, `"enable": true, "workmode"`, `"enable": false, "workmode"`, 1)
	path, restarts := setupFnos(t, conf)
	m := newTestManager(&fnosOnly{})
	m.reconcile(context.Background(), false)
	if _, rules := readFnos(t, path); len(rules) != 4 {
		t.Fatalf("rules = %+v", rules)
	}
	time.Sleep(100 * time.Millisecond)
	if n := restarts.Load(); n != 0 {
		t.Fatalf("restarts = %d, want 0", n)
	}
}

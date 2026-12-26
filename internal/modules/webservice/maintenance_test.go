package webservice

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/events"
)

// maintOnce 返回从一小时前到一小时后的一次性计划。
func maintOnce(sites, backends []string, force bool) Maintenance {
	now := time.Now()
	return Maintenance{Key: "m", Name: "升级", Enable: true, Sites: sites, Backends: backends, Force: force, Kind: "once",
		Start: now.Add(-time.Hour).Format(time.RFC3339), End: now.Add(time.Hour).Format(time.RFC3339)}
}

// maintGet 以浏览器身份访问站点。
func maintGet(t *testing.T, addr, host string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest("GET", "http://"+addr+"/", nil)
	req.Host = host
	req.Header.Set("Accept", "text/html")
	req.Header.Set("Accept-Language", "zh-CN")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func TestParseMaintHost(t *testing.T) {
	good := map[string]string{
		"192.168.1.10":              "192.168.1.10",
		" 192.168.1.10:8080 ":       "192.168.1.10:8080",
		"http://192.168.1.10/app":   "192.168.1.10:80",
		"https://NAS.local":         "nas.local:443",
		"NAS.":                      "nas",
		"2001:DB8::1":               "2001:db8::1",
		"[2001:db8::1]":             "2001:db8::1",
		"[2001:db8::1]:443":         "[2001:db8::1]:443",
		"::ffff:10.0.0.1":           "10.0.0.1",
		"http://user:pw@nas:81/a?b": "nas:81",
	}
	for in, want := range good {
		if h, err := parseMaintHost(in); err != nil || h.String() != want {
			t.Errorf("%q: %v %v，应为 %s", in, h, err, want)
		}
	}
	for _, in := range []string{"", ":80", "a b", "nas:0", "nas:65536", "nas:http", "ftp://nas", "http://", "10.0.0.0/24", "a/b", "-x"} {
		if h, err := parseMaintHost(in); err == nil {
			t.Errorf("%q 应被拒绝，得到 %v", in, h)
		}
	}
}

func TestMaintenanceValidate(t *testing.T) {
	p := maintOnce([]string{"l/a", "l/a"}, []string{"http://10.0.0.1:80", "10.0.0.1:80"}, false)
	p.Name = " 升级 "
	if err := p.Validate(); err != nil || p.Name != "升级" || len(p.Sites) != 1 || !slices.Equal(p.Backends, []string{"10.0.0.1:80"}) {
		t.Fatalf("规范化: %v %+v", err, p)
	}
	for name, edit := range map[string]func(*Maintenance){
		"名称":   func(p *Maintenance) { p.Name = " " },
		"长名称":  func(p *Maintenance) { p.Name = strings.Repeat("名", 65) },
		"后端":   func(p *Maintenance) { p.Backends = []string{"a b"} },
		"重复方式": func(p *Maintenance) { p.Kind = "x" },
		"时间":   func(p *Maintenance) { p.End = p.Start },
	} {
		q := maintOnce(nil, []string{"10.0.0.1"}, false)
		edit(&q)
		if q.Validate() == nil {
			t.Errorf("%s 无效时应被拒绝", name)
		}
	}
}

func TestMaintStoreMatch(t *testing.T) {
	s := &maintStore{}
	if s.match("l/a", "10.0.0.1", "80", false) != nil || (*maintStore)(nil).match("l/a", "", "", false) != nil {
		t.Fatal("没有计划时不应匹配")
	}
	byPort := maintOnce(nil, []string{"10.0.0.1:80"}, false)
	bySite := maintOnce([]string{"l/a"}, nil, true)
	bySite.End = time.Now().Add(3 * time.Hour).Format(time.RFC3339)
	off := maintOnce(nil, []string{"10.0.0.9"}, false)
	off.Enable = false
	s.set([]Maintenance{byPort, bySite, off})
	cases := []struct {
		site, host, port string
		force, want      bool
	}{
		{"l/x", "10.0.0.1", "80", false, true},
		{"l/x", "10.0.0.1", "81", false, false},
		{"l/x", "10.0.0.1", "80", true, false},
		{"l/a", "10.0.0.2", "1", true, true},
		{"l/a", "", "", true, true},
		{"l/x", "10.0.0.9", "80", false, false},
	}
	for _, c := range cases {
		if got := s.match(c.site, c.host, c.port, c.force) != nil; got != c.want {
			t.Errorf("%+v: 得到 %v", c, got)
		}
	}
	// 多条计划同时生效时按最晚的结束时间告知访客
	if span := s.match("l/a", "10.0.0.1", "80", false); span == nil || time.Until(span.to) < 2*time.Hour {
		t.Errorf("应取最晚的结束时间: %+v", span)
	}
	s.now = func() time.Time { return time.Now().Add(5 * time.Hour) }
	if s.match("l/a", "10.0.0.1", "80", false) != nil {
		t.Error("维护结束后不应匹配")
	}
}

// 维护期间连不上后端显示维护页，不计错误；后端恢复后立即正常访问；维护结束后恢复为 502。
func TestMaintenancePageOnBackendDown(t *testing.T) {
	var hits atomic.Int32
	live := retryEchoBackend(t, "live", &hits)
	dead := deadAddr(t)
	addr, run := startRunner(t, Listener{Key: "l", Sites: []Site{
		{Enable: true, Key: "dead", Domains: []string{"dead.test"}, Targets: []string{"http://" + dead}},
		{Enable: true, Key: "live", Domains: []string{"live.test"}, Targets: []string{live.URL}},
	}}, nil, nil)
	h := siteOf(run)
	st := h.auth.maint
	st.set([]Maintenance{maintOnce(nil, []string{"127.0.0.1"}, false)})

	resp, body := maintGet(t, addr, "dead.test")
	if resp.StatusCode != 503 || !strings.Contains(body, "站点正在维护") || !strings.Contains(body, "计划维护时间") {
		t.Fatalf("应显示维护页: %d %s", resp.StatusCode, body)
	}
	if n, _ := strconv.Atoi(resp.Header.Get("Retry-After")); n < 3500 || n > 3601 {
		t.Errorf("Retry-After 应为到维护结束的秒数: %q", resp.Header.Get("Retry-After"))
	}
	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Error("维护页不应被缓存")
	}
	if h.stats.Errors.Load() != 0 {
		t.Error("维护期间不应计入错误数")
	}
	waitConn(t, "请求登记", func() bool { _, n := h.metrics.statusTotals(); return n == 1 })
	if s, n := h.metrics.statusTotals(); s[5] != 1 || n != 1 {
		t.Errorf("维护页计数不符: %v %d", s, n)
	}
	// 非浏览器请求得到纯文本
	if code, text := postBody(t, addr, "dead.test", "/api", "x"); code != 503 || strings.Contains(text, "<html") {
		t.Errorf("接口请求: %d %q", code, text)
	}
	// 同一计划匹配到的其他站点后端可用，照常访问
	if resp, body := maintGet(t, addr, "live.test"); resp.StatusCode != 200 || !strings.HasPrefix(body, "live") {
		t.Errorf("后端可用时应正常访问: %d %q", resp.StatusCode, body)
	}
	// 计划停用后恢复原来的错误页与错误计数
	st.set(nil)
	if resp, _ := maintGet(t, addr, "dead.test"); resp.StatusCode != 502 || h.stats.Errors.Load() != 1 {
		t.Errorf("没有计划时应为 502 并计错误: %d %d", resp.StatusCode, h.stats.Errors.Load())
	}
}

// 分路径规则与按端口匹配：只有计划中的端口显示维护页。
func TestMaintenanceLocationPort(t *testing.T) {
	a, b := deadAddr(t), deadAddr(t)
	addr, run := startRunner(t, Listener{Key: "l", Sites: []Site{{Enable: true, Key: "s", Domains: []string{"a.test"}, Targets: []string{"http://" + a},
		Locations: []Location{{Prefix: "/api", Targets: []string{"http://" + b}}}}}}, nil, nil)
	siteOf(run).auth.maint.set([]Maintenance{maintOnce(nil, []string{b}, false)})
	if code, _ := postBody(t, addr, "a.test", "/api/x", ""); code != 503 {
		t.Errorf("分路径后端在计划中: %d", code)
	}
	if code, _ := postBody(t, addr, "a.test", "/", ""); code != 502 {
		t.Errorf("站点后端不在计划中: %d", code)
	}
}

// 开启 Force：后端可用也显示维护页，且不再访问后端；命中响应缓存的地址同样如此。
func TestMaintenanceForce(t *testing.T) {
	var hits atomic.Int32
	b := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.Header().Set("Cache-Control", "public, max-age=600")
		w.Header().Set("Content-Type", "text/css")
		_, _ = io.WriteString(w, "body{}")
	}))
	t.Cleanup(b.Close)
	l := Listener{Key: "l", Sites: []Site{
		{Enable: true, Key: "s", Domains: []string{"a.test"}, Targets: []string{b.URL}, Cache: CacheConfig{Enable: true, MaxMB: 8}},
		{Enable: true, Key: "t", Domains: []string{"t.test"}, Type: TypeText, Text: "hello", StatusCode: 200, ContentType: "text/plain"},
	}}
	addr, run := startRunner(t, l, nil, nil)
	for range 2 {
		if resp, _ := maintGet(t, addr, "a.test"); resp.StatusCode != 200 {
			t.Fatalf("维护前应正常: %d", resp.StatusCode)
		}
	}
	before := hits.Load()
	st := siteOf(run).auth.maint
	for name, p := range map[string]Maintenance{
		"按后端": maintOnce(nil, []string{strings.TrimPrefix(b.URL, "http://")}, true),
		"按站点": maintOnce([]string{"l/s", "l/t"}, nil, true),
	} {
		st.set([]Maintenance{p})
		if resp, _ := maintGet(t, addr, "a.test"); resp.StatusCode != 503 {
			t.Errorf("%s: 应显示维护页: %d", name, resp.StatusCode)
		}
		// 没有后端的站点只能按站点匹配
		want := 200
		if len(p.Sites) > 0 {
			want = 503
		}
		if resp, _ := maintGet(t, addr, "t.test"); resp.StatusCode != want {
			t.Errorf("%s: 固定文本站点 %d，应为 %d", name, resp.StatusCode, want)
		}
	}
	if hits.Load() != before {
		t.Error("一律显示维护页时不应访问后端")
	}
}

// 负载均衡中只有一个后端在维护：Force 时改用其他后端，访客不受影响。
func TestMaintenanceForceUsesOtherBackend(t *testing.T) {
	var ha, hb atomic.Int32
	a, b := retryEchoBackend(t, "a", &ha), retryEchoBackend(t, "b", &hb)
	addr, run := startRunner(t, Listener{Key: "l", Sites: []Site{{Enable: true, Key: "s", Domains: []string{"a.test"}, Targets: []string{a.URL, b.URL}}}}, nil, nil)
	siteOf(run).auth.maint.set([]Maintenance{maintOnce(nil, []string{strings.TrimPrefix(a.URL, "http://")}, true)})
	for range 6 {
		if code, body := postBody(t, addr, "a.test", "/", ""); code != 200 || !strings.HasPrefix(body, "b ") {
			t.Fatalf("应改用 b: %d %q", code, body)
		}
	}
	if ha.Load() != 0 || hb.Load() != 6 {
		t.Errorf("请求分布: a=%d b=%d", ha.Load(), hb.Load())
	}
}

// 维护期间摘除后端不发事件，恢复也不发；维护结束后仍不可用时补发一次。
func TestMaintenanceQuietUpstreamEvents(t *testing.T) {
	var mu sync.Mutex
	var got []string
	name := "静默站点-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	defer events.Subscribe(func(e events.Event) {
		if e.Source == name {
			mu.Lock()
			got = append(got, e.Type)
			mu.Unlock()
		}
	})()
	count := func() int { mu.Lock(); defer mu.Unlock(); return len(got) }
	st := &maintStore{}
	st.set([]Maintenance{maintOnce([]string{"l/s"}, nil, false)})
	u, _ := url.Parse("http://10.0.0.1:80")
	up := &upstream{url: u, weight: 1, stats: &upstreamStats{recent: newRecentIPs()}}
	p := &pool{ups: []*upstream{up, {url: u, weight: 1}}, site: name, siteRef: "l/s", maint: st, log: testLogs().Logger("t")}
	boom := errors.New("refused")
	for range passiveFailLimit {
		p.fail(up, boom)
	}
	if !up.down.Load() || !up.quietDown.Load() {
		t.Fatal("维护期间仍应摘除后端，并标记为静默")
	}
	p.ok(up)
	if up.down.Load() || up.quietDown.Load() {
		t.Fatal("恢复后应清除标记")
	}
	for range passiveFailLimit {
		p.fail(up, boom)
	}
	time.Sleep(50 * time.Millisecond)
	if count() != 0 {
		t.Fatalf("维护期间不应发布事件: %v", got)
	}
	st.set(nil)
	p.fail(up, boom)
	p.fail(up, boom)
	waitConn(t, "补发故障事件", func() bool { return count() == 1 })
	p.ok(up)
	waitConn(t, "恢复事件", func() bool { return count() == 2 })
	if !slices.Contains(got, events.UpstreamDown) || !slices.Contains(got, events.UpstreamUp) {
		t.Errorf("事件: %v", got)
	}
}

// 性能快照的 5xx 不含维护页，避免触发 5xx 比例告警。
func TestMaintenanceExcludedFromPerf5xx(t *testing.T) {
	m := newSiteMetrics()
	ip := netip.MustParseAddr("192.0.2.1")
	m.recordReq(ip, 503, 10, 0, time.Now(), true)
	m.record(ip, 502, 10, 0, time.Now())
	if s, n := m.statusTotals(); s[5] != 2 || n != 1 {
		t.Errorf("计数: %v %d", s, n)
	}
}

func TestMaintenanceAPI(t *testing.T) {
	m, do := newCopyModule(t)
	m.cfg.Listeners = []Listener{{Key: "l1", Name: "主", Port: 18080, Sites: []Site{
		{Key: "a", Name: "网盘", Enable: true, Domains: []string{"a.example.com"}, Type: TypeProxy, Targets: []string{"http://10.0.0.1:8080"}},
		{Key: "b", Name: "相册", Enable: true, Domains: []string{"b.example.com"}, Type: TypeProxy, Targets: []string{"http://10.0.0.1:9090"}},
		redirectSite("c", "c.example.com"),
	}}}
	const base = "/api/webservice/maintenance"
	if code, out := do("POST", base, Maintenance{Name: "空", Kind: "daily", Start: "03:00", Duration: 30}); code != 400 {
		t.Errorf("没有站点与后端应拒绝: %d %v", code, out)
	}
	if code, _ := do("POST", base, maintOnce([]string{"l1/none"}, nil, false)); code != 400 {
		t.Errorf("只选了不存在的站点应拒绝: %d", code)
	}
	matched := func(out map[string]any) []string {
		var ls []string
		list, _ := out["matched"].([]any)
		for _, x := range list {
			ls = append(ls, x.(map[string]any)["label"].(string))
		}
		return ls
	}
	code, out := do("POST", base, maintOnce([]string{"l1/c", "l1/default"}, []string{"10.0.0.1:8080"}, false))
	if code != 200 {
		t.Fatalf("新增: %d %v", code, out)
	}
	data := out
	if got := matched(out); !slices.Equal(got, []string{"主 / 网盘", "主 / c.example.com", "主 / @default"}) {
		t.Errorf("匹配到的站点: %v", got)
	}
	if data["active"] != true || data["until"] == nil || m.auth.maint.match("l1/c", "", "", false) == nil {
		t.Errorf("保存后应立即生效: %v", data)
	}
	key := data["key"].(string)
	// 读回对象（含展示字段）原样保存，再改为匹配整台主机
	if code, out := do("PUT", base+"/"+key, data); code != 200 {
		t.Fatalf("原样保存: %d %v", code, out)
	}
	data["backends"] = []string{"10.0.0.1"}
	if _, out = do("PUT", base+"/"+key, data); len(matched(out)) != 4 {
		t.Errorf("不带端口应匹配主机的全部站点: %v", matched(out))
	}
	// 站点删除后引用随之移除，之后新建的同 key 站点不受影响
	l := m.cfg.Listeners[0]
	l.Sites = l.Sites[:2]
	if code, out := do("PUT", "/api/webservice/listeners/l1", l); code != 200 {
		t.Fatalf("修改监听: %d %v", code, out)
	}
	if got := m.cfg.Maintenance[0].Sites; !slices.Equal(got, []string{"l1/default"}) {
		t.Errorf("已删除站点的引用应移除: %v", got)
	}
	if m.auth.maint.match("l1/c", "", "", false) != nil {
		t.Error("运行中的计划应同步更新")
	}
	if code, _ := do("PUT", base+"/"+key+"/enable", map[string]any{"enable": false}); code != 200 || m.auth.maint.match("l1/default", "", "", false) != nil {
		t.Errorf("停用后应立即失效: %d", code)
	}
	if code, _ := do("DELETE", base+"/"+key, nil); code != 200 || len(m.cfg.Maintenance) != 0 {
		t.Errorf("删除: %d", code)
	}
}

// 站点移到其他监听后，维护计划的引用随之改写。
func TestMaintenanceFollowsMovedSite(t *testing.T) {
	m := batchModule(t)
	m.cfg.Maintenance = []Maintenance{maintOnce([]string{"l1/a", "l1/c"}, nil, false)}
	old := m.cfg.Maintenance
	code, res, body := m.batch(t, SiteBatchRequest{Action: BatchMove, Sites: refs("l1", "a"), Move: moveTo("l2")})
	if code != 200 || len(res.Moved) != 1 {
		t.Fatalf("移动: %d %s", code, body)
	}
	want := "l2/" + res.Moved[0].To.Site
	if got := m.cfg.Maintenance[0].Sites; !slices.Equal(got, []string{want, "l1/c"}) {
		t.Errorf("引用应改写为 %s: %v", want, got)
	}
	if m.auth.maint.match(want, "", "", false) == nil {
		t.Error("运行中的计划应同步更新")
	}
	if !slices.Equal(old[0].Sites, []string{"l1/a", "l1/c"}) {
		t.Error("改写不应动原切片，保存失败时要用它回滚")
	}
}

// 试匹配说明一律显示维护页的计划：按站点时确定返回 503，按后端时取决于选中的后端；拒绝访问的路径不受影响。
func TestMaintenanceRouteMatch(t *testing.T) {
	const target = "http://127.0.0.1:9"
	_, run := startRunner(t, Listener{Key: "l", Sites: []Site{{Enable: true, Key: "s", Domains: []string{"a.test"}, Targets: []string{target},
		Locations: []Location{{Prefix: "/deny", Deny: "404"}}}}}, nil, nil)
	h := siteOf(run)
	explain := func(path string) (int, *RouteMatchStep) {
		var out RouteMatchListener
		explainSite(&out, h, httptest.NewRequest("GET", "http://a.test"+path, nil), netip.Addr{})
		for i := range out.Steps {
			if out.Steps[i].Code == "maintenance" {
				return out.Status, &out.Steps[i]
			}
		}
		return out.Status, nil
	}
	if _, st := explain("/"); st != nil {
		t.Fatal("没有计划时不应出现维护说明")
	}
	h.auth.maint.set([]Maintenance{maintOnce([]string{"l/s"}, nil, true)})
	if code, st := explain("/"); st == nil || st.Runtime || code != 503 {
		t.Fatalf("按站点: %d %+v", code, st)
	}
	if code, st := explain("/deny"); st != nil || code != 404 {
		t.Fatalf("拒绝访问的路径: %d %+v", code, st)
	}
	h.auth.maint.set([]Maintenance{maintOnce(nil, []string{"127.0.0.1:9"}, true)})
	if _, st := explain("/"); st == nil || !st.Runtime {
		t.Fatalf("按后端: %+v", st)
	}
}

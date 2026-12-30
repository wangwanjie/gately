package webservice

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/banlist"
	"github.com/wangwanjie/gately/internal/geoip"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
)

// TestAccessLogFields 验证访问日志与访问控制拒绝日志带上结构化字段，日志页可按站点、域名、状态码与 IP 过滤。
func TestAccessLogFields(t *testing.T) {
	logs := logbuf.New(50, log.New(io.Discard, "", 0))
	l := Listener{
		Sites: []Site{
			{Enable: true, Name: "博客", Domains: []string{"blog.test"}, Type: TypeText, Text: "gone", StatusCode: 404, AccessLog: true},
			{Enable: true, Name: "内网", Domains: []string{"lan.test"}, Type: TypeText, Text: "x", AccessLog: true, IPMode: IPModeWhitelist, IPList: []string{"10.0.0.0/8"}},
		},
	}
	addr, _ := startRunnerLogs(t, l, nil, nil, logs)
	c := noRedirect()
	get(t, c, addr, "blog.test:8080", "/post?id=1", nil)
	get(t, c, addr, "lan.test", "/", nil)

	f := &logbuf.Filter{Status: []logbuf.StatusRange{{Min: 404, Max: 404}}}
	got := logs.Query(0, 0, 0, f)
	if len(got) != 1 {
		t.Fatalf("按状态码过滤应得到 1 条访问日志，得到 %+v", got)
	}
	want := logbuf.Fields{"ip": "127.0.0.1", "host": "blog.test", "site": "博客", "method": "GET", "path": "/post", "status": "404"}
	for k, v := range want {
		if got[0].Fields[k] != v {
			t.Errorf("字段 %s = %q，期望 %q（%+v）", k, got[0].Fields[k], v, got[0].Fields)
		}
	}
	denied := logs.Query(0, 0, 0, &logbuf.Filter{Host: "内网", MinLevel: logbuf.LevelWarn})
	if len(denied) != 1 || denied[0].Fields["ip"] != "127.0.0.1" {
		t.Fatalf("访问控制拒绝日志应带站点与 IP 字段: %+v", denied)
	}
}

// TestAccessLogDenyAndAdmin 验证访问日志记录拦截原因（封禁、IP 访问控制、限流）与后台登录态用户名，
// 日志页据此隐藏被封禁来源的请求与管理员自己的请求；关闭访问日志的站点不校验登录态。
func TestAccessLogDenyAndAdmin(t *testing.T) {
	var checks atomic.Int32
	httpx.SetSessionCheck(func(r *http.Request) string {
		checks.Add(1)
		if c, err := r.Cookie("gately_token"); err == nil && c.Value == "valid" {
			return "admin"
		}
		return ""
	})
	t.Cleanup(func() { httpx.SetSessionCheck(nil) })

	logs := logbuf.New(100, log.New(io.Discard, "", 0))
	l := Listener{
		Sites: []Site{
			{Enable: true, Name: "开放", Domains: []string{"open.test"}, Type: TypeText, Text: "ok", AccessLog: true},
			{Enable: true, Name: "断开", Domains: []string{"close.test"}, Type: TypeText, Text: "ok", AccessLog: true, DenyClose: true},
			{Enable: true, Name: "内网", Domains: []string{"lan.test"}, Type: TypeText, Text: "x", AccessLog: true, IPMode: IPModeWhitelist, IPList: []string{"10.0.0.0/8"}},
			{Enable: true, Name: "限流", Domains: []string{"rl.test"}, Type: TypeText, Text: "x", AccessLog: true, RateLimit: RateLimit{Enable: true, Rate: 0.001, Burst: 1}},
			{Enable: true, Name: "无日志", Domains: []string{"quiet.test"}, Type: TypeText, Text: "x"},
		},
	}
	addr, _ := startRunnerLogs(t, l, nil, nil, logs)
	c := noRedirect()
	last := func() logbuf.Entry {
		t.Helper()
		es := logs.Query(0, 0, 1, &logbuf.Filter{Status: []logbuf.StatusRange{{Min: 100, Max: 599}}})
		if len(es) != 1 {
			t.Fatalf("应有访问日志: %+v", es)
		}
		return es[0]
	}

	// 管理员的请求带用户名，伪造的 Cookie 不带
	get(t, c, addr, "open.test", "/api/webservice/logs?since=1", map[string]string{"Cookie": "gately_token=valid"})
	if e := last(); e.Fields[logbuf.FieldAdmin] != "admin" || e.Fields[logbuf.FieldDeny] != "" {
		t.Errorf("管理员请求应带 admin 字段且没有拦截原因: %+v", e.Fields)
	}
	get(t, c, addr, "open.test", "/", map[string]string{"Cookie": "gately_token=forged"})
	if e := last(); e.Fields[logbuf.FieldAdmin] != "" {
		t.Errorf("无效登录态不应带 admin 字段: %+v", e.Fields)
	}

	// 关闭访问日志的站点不必校验登录态
	before := checks.Load()
	get(t, c, addr, "quiet.test", "/", map[string]string{"Cookie": "gately_token=valid"})
	if checks.Load() != before {
		t.Error("未开启访问日志的站点不应校验登录态")
	}

	// IP 访问控制与限流
	get(t, c, addr, "lan.test", "/", nil)
	if e := last(); e.Fields[logbuf.FieldDeny] != "ip" || e.Fields[logbuf.FieldStatus] != "403" {
		t.Errorf("IP 访问控制拒绝应记 deny=ip: %+v", e.Fields)
	}
	get(t, c, addr, "rl.test", "/", nil)
	get(t, c, addr, "rl.test", "/", nil)
	if e := last(); e.Fields[logbuf.FieldDeny] != "rateLimit" || e.Fields[logbuf.FieldStatus] != "429" {
		t.Errorf("限流拒绝应记 deny=rateLimit: %+v", e.Fields)
	}

	// 封禁：返回 403 与断开连接（444）两种拒绝方式都记 deny=ban；被拦截的请求即使带后台登录态也不标记后台用户，
	// 避免拦截记录在“隐藏后台自身请求”时被一并隐藏
	key := banlist.KeyFor(netip.MustParseAddr("127.0.0.1"))
	if _, _, err := banlist.Default.Ban(key, banlist.Options{Duration: time.Minute, Force: true, Source: banlist.SourceManual}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { banlist.Default.Unban(key) })
	if resp, _ := get(t, c, addr, "open.test", "/", map[string]string{"Cookie": "gately_token=valid"}); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("被封禁的来源应返回 403，得到 %d", resp.StatusCode)
	}
	if e := last(); e.Fields[logbuf.FieldDeny] != logbuf.DenyBan || e.Fields[logbuf.FieldStatus] != "403" || e.Fields[logbuf.FieldAdmin] != "" {
		t.Errorf("被封禁的请求应记 deny=ban: %+v", e.Fields)
	}
	req, _ := http.NewRequest("GET", "http://"+addr+"/", nil)
	req.Host = "close.test"
	// 新连接发出：复用的连接被断开时 http.Client 会自动重试一次，多记一条
	fresh := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	if resp, err := fresh.Do(req); err == nil {
		resp.Body.Close()
		t.Fatal("拒绝时断开连接的站点不应返回响应")
	}
	if e := last(); e.Fields[logbuf.FieldDeny] != logbuf.DenyBan || e.Fields[logbuf.FieldStatus] != "444" {
		t.Errorf("断开连接的封禁请求应记 deny=ban、444: %+v", e.Fields)
	}

	// 隐藏被封禁来源后，只剩其他请求；日志本身仍在
	all := logs.Query(0, 0, 0, &logbuf.Filter{Status: []logbuf.StatusRange{{Min: 100, Max: 599}}})
	shown := logs.Query(0, 0, 0, &logbuf.Filter{Status: []logbuf.StatusRange{{Min: 100, Max: 599}}, Hide: []logbuf.FieldCond{{Key: logbuf.FieldDeny, Value: logbuf.DenyBan}, {Key: logbuf.FieldAdmin}}})
	if len(all) != 7 || len(shown) != 4 {
		t.Errorf("全部访问日志 %d 条（期望 7），隐藏封禁与后台请求后 %d 条（期望 4）", len(all), len(shown))
	}
}

// TestAccessLogGeoFields 验证已加载 GeoIP/ASN 库时，公网请求的日志附加 country/asn 字段，内网地址留空省略，且同一请求内缓存查询结果。
func TestAccessLogGeoFields(t *testing.T) {
	testCountryDB(t)
	loadTestASNDB(t)
	logs := logbuf.New(10, log.New(io.Discard, "", 0))
	h := &siteHandler{
		site: Site{Name: "测试站"},
		log:  logs.Logger("测试站"),
	}
	pub := httptest.NewRequest("GET", "https://demo.test/hello", nil)
	pub.Host = "demo.test"
	pub.RemoteAddr = "1.0.0.1:44321"
	h.reqLog(pub).Infof("public")

	lan := httptest.NewRequest("GET", "https://demo.test/local", nil)
	lan.Host = "demo.test"
	lan.RemoteAddr = "127.0.0.1:44322"
	h.reqLog(lan).Infof("local")

	got := logs.Query(0, 0, 0, nil)
	if len(got) != 2 {
		t.Fatalf("期望 2 条日志，实际 %d", len(got))
	}
	// Query 返回按新到旧或旧到新？按 message 匹配最稳
	byMsg := map[string]logbuf.Fields{}
	for _, e := range got {
		byMsg[e.Message] = e.Fields
	}
	if f := byMsg["public"]; f[logbuf.FieldCountry] != "AU" || f[logbuf.FieldASN] != "" {
		// 1.0.0.1 在 testCountryDB 中为 AU，在 loadTestASNDB 中未收录（仅收录 8.8.8.0/24、1.1.1.0/24）
		t.Fatalf("1.0.0.1 字段不符: %+v", f)
	}
	pubASN := httptest.NewRequest("GET", "https://demo.test/asn", nil)
	pubASN.Host = "demo.test"
	pubASN.RemoteAddr = "8.8.8.8:44323"
	h.reqLog(pubASN).Infof("google")
	got = logs.Query(0, 0, 0, nil)
	for _, e := range got {
		byMsg[e.Message] = e.Fields
	}
	if f := byMsg["google"]; f[logbuf.FieldASN] != "AS15169" || f["asnOrg"] != "" {
		t.Fatalf("8.8.8.8 ASN 字段不符（不应写入 asnOrg）: %+v", f)
	}
	if f := byMsg["local"]; f[logbuf.FieldCountry] != "" || f[logbuf.FieldASN] != "" {
		t.Fatalf("内网地址不应附加国家/ASN 字段: %+v", f)
	}

	// 验证请求上下文中的 activeReq 在多次调用时只查一次库并保持一致结果
	cachedReq := httptest.NewRequest("GET", "https://demo.test/cached", nil)
	cachedReq.Host = "demo.test"
	cachedReq.RemoteAddr = "8.8.8.8:44324"
	ar := &activeReq{}
	cachedReq = cachedReq.WithContext(context.WithValue(cachedReq.Context(), ctxKeyActiveReq{}, ar))
	c1, a1 := clientGeo(cachedReq, netip.MustParseAddr("8.8.8.8"))
	if a1.Number != 15169 || a1.Org != "GOOGLE" {
		t.Fatalf("首次 clientGeo 结果不符: country=%q asn=%+v", c1, a1)
	}
	// 关闭 ASN 库后再次通过同一请求读取，必须命中 activeReq 缓存
	geoip.DefaultASN.Close()
	c2, a2 := clientGeo(cachedReq, netip.MustParseAddr("8.8.8.8"))
	if c2 != c1 || a2 != a1 {
		t.Fatalf("activeReq 缓存未命中: got (%q, %+v), want (%q, %+v)", c2, a2, c1, a1)
	}
}

// 分享链接的令牌不写入访问日志：只读账号能看日志，凭令牌就能通过站点认证。
func TestAccessLogMasksShareToken(t *testing.T) {
	logs := logbuf.New(50, log.New(io.Discard, "", 0))
	l := Listener{Sites: []Site{{Enable: true, Name: "s", Domains: []string{"s.test"}, Type: TypeText, Text: "ok", AccessLog: true, BasicAuth: true, Users: []string{"a:b"},
		ShareLinks: []ShareLink{{Key: "k", Name: "l", Token: "0123456789abcdef-secret"}}}}}
	addr, _ := startRunnerLogs(t, l, nil, nil, logs)
	if resp, _ := get(t, noRedirect(), addr, "s.test", "/?x=1&_gs=0123456789abcdef-secret", map[string]string{"Referer": "https://s.test/?_gs=0123456789abcdef-secret"}); resp.StatusCode != http.StatusFound {
		t.Fatalf("兑换应跳转: %d", resp.StatusCode)
	}
	found := false
	for _, e := range logs.Query(0, 0, 0, nil) {
		found = found || strings.Contains(e.Message, "/?x=1&_gs=***")
		if strings.Contains(e.Message, "abcdef-secret") {
			t.Errorf("日志含令牌: %s", e.Message)
		}
	}
	if !found {
		t.Error("应有脱敏后的访问日志")
	}
}

package webservice

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/logbuf"
)

func TestPreFilterValidation(t *testing.T) {
	bad := []PreFilter{
		{Enable: true, Action: "500"},
		{Enable: true, DenyPaths: []string{"no-leading-slash"}},
		{Enable: true, DenyPaths: []string{"/"}},
		{Enable: true, DenyPaths: []string{"//"}},
		{Enable: true, DenyPaths: []string{"/.."}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: "api", RequiredHeaders: []string{"X-Client-Id"}}}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: "/api%20x", RequiredHeaders: []string{"X-Client-Id"}}}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: "/api//v1", RequiredHeaders: []string{"X-Client-Id"}}}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: "/api/../v1", RequiredHeaders: []string{"X-Client-Id"}}}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: "/api/./v1", RequiredHeaders: []string{"X-Client-Id"}}}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: `/api\v1`, RequiredHeaders: []string{"X-Client-Id"}}}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: "/api;v=1", RequiredHeaders: []string{"X-Client-Id"}}}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: "/api"}}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: "/api", Methods: []string{"GET1"}, RequiredHeaders: []string{"X-Client-Id"}}}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: "/api", RequiredHeaders: []string{"Bad:Header"}}}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: "/api", ExemptPaths: []string{"relative"}, RequiredHeaders: []string{"X-Client-Id"}}}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: "/api", ExemptPaths: []string{"/api/..;/secret"}, RequiredHeaders: []string{"X-Client-Id"}}}},
		{Enable: true, HeaderRules: []HeaderCheckRule{{Path: "/api", ExemptPaths: []string{"/api/%2e/secret"}, RequiredHeaders: []string{"X-Client-Id"}}}},
	}
	for i, pf := range bad {
		if err := pf.normalizeAndValidate(); err == nil {
			t.Errorf("case %d: 期望校验失败，实际通过: %+v", i, pf)
		}
	}

	ok := PreFilter{
		Enable:         true,
		DenyPaths:      []string{" /.env ", "/.env", "/.git/"},
		DenySubstrings: []string{"..;", "%2eenv"},
		DenyUserAgents: []string{"sqlmap"},
		HeaderRules: []HeaderCheckRule{{
			Path:            "/api",
			Methods:         []string{"get", "POST", "post"},
			ExemptPaths:     []string{"/api/media"},
			ExemptMethods:   []string{"get"},
			RequiredHeaders: []string{"x-client-id", "X-Client-Id"},
		}},
		Action: "close",
	}
	if err := ok.normalizeAndValidate(); err != nil {
		t.Fatalf("合法配置不应失败: %v", err)
	}
	if len(ok.DenyPaths) != 2 {
		t.Fatalf("DenyPaths 应去重: %v", ok.DenyPaths)
	}
	if got := ok.HeaderRules[0].RequiredHeaders; len(got) != 1 || got[0] != "X-Client-Id" {
		t.Fatalf("RequiredHeaders 应规范化去重: %v", got)
	}
	if got := ok.HeaderRules[0].Methods; len(got) != 2 || got[0] != "GET" || got[1] != "POST" {
		t.Fatalf("Methods 应大写去重: %v", got)
	}
}

func TestPreFilterShortCircuitsBeforeWAF(t *testing.T) {
	evCh := make(chan events.Event, 32)
	unsub := events.Subscribe(func(e events.Event) {
		if e.Type == events.WAFBlocked {
			evCh <- e
		}
	})
	t.Cleanup(unsub)

	logs := logbuf.New(50, log.New(io.Discard, "", 0))
	l := Listener{
		Sites: []Site{{
			Enable:    true,
			Name:      "app",
			Domains:   []string{"app.test"},
			Type:      TypeText,
			Text:      "ok",
			AccessLog: true,
			PreFilter: PreFilter{
				Enable:         true,
				DenyPaths:      []string{"/.env", "/.git/", "/wp-login.php", "/api/actuator/"},
				DenySubstrings: []string{"..;", "%2eenv", "169.254.169.254"},
				DenyUserAgents: []string{"sqlmap", "nuclei"},
				HeaderRules: []HeaderCheckRule{{
					Path:            "/api",
					ExemptPaths:     []string{"/api/tg-workbench/media", "/api/resource/file"},
					ExemptMethods:   []string{"GET"},
					RequiredHeaders: []string{"X-Client-Id"},
				}},
				Action: "403",
			},
		}},
	}
	addr, rt := startRunnerLogs(t, l, nil, nil, logs)
	c := noRedirect()
	cid := map[string]string{"X-Client-Id": "abc123"}

	cases := []struct {
		name   string
		method string
		path   string
		hdrs   map[string]string
		want   int
	}{
		{"正常 /api 带头", "GET", "/api/ping", cid, 200},
		{"路径段边界 /apix 无需头", "GET", "/apix/ping", nil, 200},
		{"缺失 X-Client-Id", "GET", "/api/ping", nil, 403},
		{"空白 X-Client-Id", "GET", "/api/ping", map[string]string{"X-Client-Id": "   "}, 403},
		{"豁免 GET 媒体无头", "GET", "/api/tg-workbench/media/a.jpg", nil, 200},
		{"豁免 GET 文件无头", "GET", "/api/resource/file/a.png", nil, 200},
		{"非 GET 媒体无头被拦", "POST", "/api/tg-workbench/media/a.jpg", nil, 403},
		{"禁止路径 /.env", "GET", "/.env", cid, 403},
		{"禁止路径 /.env.prod", "GET", "/.env.prod", cid, 403},
		{"禁止路径 /.git/config", "GET", "/.git/config", cid, 403},
		{"禁止路径 /wp-login.php", "GET", "/wp-login.php", cid, 403},
		{"禁止路径 /api/actuator/health", "GET", "/api/actuator/health", cid, 403},
		{"字面特征 ..; 穿越", "GET", "/api/foo/..;/bar", cid, 403},
		{"字面特征 %2eenv 编码", "GET", "/backend/%2eenv", cid, 403},
		{"字面特征 SSRF 169.254.169.254", "GET", "/api/fetch?url=http://169.254.169.254/", cid, 403},
		{"扫描器 UA sqlmap", "GET", "/api/ping", map[string]string{"X-Client-Id": "abc123", "User-Agent": "sqlmap/1.8"}, 403},
		{"正常 node UA 放行", "GET", "/api/ping", map[string]string{"X-Client-Id": "abc123", "User-Agent": "node"}, 200},
	}

	for _, tc := range cases {
		req, err := http.NewRequest(tc.method, "http://"+addr+tc.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = "app.test"
		for k, v := range tc.hdrs {
			req.Header.Set(k, v)
		}
		resp, err := c.Do(req)
		if err != nil {
			t.Fatalf("%s: 请求失败: %v", tc.name, err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Errorf("%s: got %d want %d", tc.name, resp.StatusCode, tc.want)
		}
	}

	// 验证确实发布了 waf.blocked 事件给入侵防护
	select {
	case ev := <-evCh:
		if ev.Source != "app" || ev.Fields["reason"] == "" || ev.Fields["ip"] == "" {
			t.Fatalf("WAFBlocked 事件字段异常: %+v", ev)
		}
	default:
		t.Fatal("请求快筛拦截应发布 waf.blocked 事件")
	}

	// 验证拦截单独计入 blockPreFilter，而不污染 blockWAF
	h := rt.table.Load().sites[0]
	if got := h.stats.Blocked[blockPreFilter].Load(); got == 0 {
		t.Fatalf("请求快筛拦截应计入 blockPreFilter")
	}
	if gotWAF := h.stats.Blocked[blockWAF].Load(); gotWAF != 0 {
		t.Fatalf("请求快筛拦截不应计入 blockWAF，实际 %d", gotWAF)
	}
}

// TestPreFilterTraversalAndObfuscationBypass 验证路径回退、矩阵参数、反斜杠、双斜杠与大小写变形均无法绕过快筛。
func TestPreFilterTraversalAndObfuscationBypass(t *testing.T) {
	logs := logbuf.New(50, log.New(io.Discard, "", 0))
	l := Listener{
		Sites: []Site{{
			Enable:  true,
			Name:    "sec",
			Domains: []string{"sec.test"},
			Type:    TypeText,
			Text:    "ok",
			PreFilter: PreFilter{
				Enable:    true,
				DenyPaths: []string{"/.env", "/.git/"},
				HeaderRules: []HeaderCheckRule{{
					Path:            "/api",
					ExemptPaths:     []string{"/api/public"},
					ExemptMethods:   []string{"GET"},
					RequiredHeaders: []string{"X-Client-Id"},
				}},
				Action: "403",
			},
		}},
	}
	addr, _ := startRunnerLogs(t, l, nil, nil, logs)

	blockedTargets := []struct {
		name   string
		target string
	}{
		// DenyPaths 穿越与变形
		{"DenyPaths 相对回退 /public/../.env", "/public/../.env"},
		{"DenyPaths 矩阵参数 /.env;jsessionid=1", "/.env;jsessionid=1"},
		{"DenyPaths 分号穿越 /..;/.env", "/..;/.env"},
		{"DenyPaths 反斜杠 /\\.env", `/\.env`},
		{"DenyPaths 反斜杠编码 /%5c.env", "/%5c.env"},
		{"DenyPaths 大小写 /.ENV", "/.ENV"},
		{"DenyPaths 双斜杠 //.env", "//.env"},
		{"DenyPaths 尾斜杠目录穿越 /public/../.git/", "/public/../.git/"},
		{"DenyPaths 尾斜杠目录文件 /public/../.git/config", "/public/../.git/config"},
		{"DenyPaths 矩阵参数目录 /.git;v=1/config", "/.git;v=1/config"},
		{"DenyPaths 反斜杠目录 /\\.git\\config", `/\.git\config`},
		{"DenyPaths 反斜杠编码目录 /%5c.git%5cconfig", "/%5c.git%5cconfig"},
		// HeaderRules 路径穿越与变形（不带 X-Client-Id）
		{"HeaderRules 相对回退 /public/../api/ping", "/public/../api/ping"},
		{"HeaderRules 矩阵参数 /api;v=1/ping", "/api;v=1/ping"},
		{"HeaderRules 大小写 /API/ping", "/API/ping"},
		{"HeaderRules 反斜杠 /api\\ping", `/api\ping`},
		{"HeaderRules 反斜杠编码 /%5capi%5cping", "/%5capi%5cping"},
		{"HeaderRules 双斜杠 //api/ping", "//api/ping"},
		// 豁免前缀借道穿越（严格校验）
		{"豁免借道分号穿越 /api/public/..;/secret", "/api/public/..;/secret"},
		{"豁免借道回退穿越 /api/public/../secret", "/api/public/../secret"},
		{"豁免带分号参数 /api/public;x=1/a.jpg", "/api/public;x=1/a.jpg"},
		{"豁免大小写不精确 /API/public/a.jpg", "/API/public/a.jpg"},
	}

	for _, tc := range blockedTargets {
		code := rawHTTPStatus(t, addr, "sec.test", "GET", tc.target, nil)
		if code != http.StatusForbidden {
			t.Errorf("%s (%q): got %d want 403", tc.name, tc.target, code)
		}
	}

	// 正常豁免路径应放行
	if code := rawHTTPStatus(t, addr, "sec.test", "GET", "/api/public/a.jpg", nil); code != http.StatusOK {
		t.Errorf("正常豁免路径 /api/public/a.jpg: got %d want 200", code)
	}
	// 带必带头的正常受保护路径应放行
	if code := rawHTTPStatus(t, addr, "sec.test", "GET", "/api/ping", map[string]string{"X-Client-Id": "ok"}); code != http.StatusOK {
		t.Errorf("带头正常请求 /api/ping: got %d want 200", code)
	}

	// 无 RequestURI 的内部构造请求也能命中 DenySubstrings，裸反斜杠路径同样命中
	pf := compilePreFilter(PreFilter{
		Enable:         true,
		DenyPaths:      []string{"/.env"},
		DenySubstrings: []string{"169.254.169.254"},
		HeaderRules:    []HeaderCheckRule{{Path: "/api", RequiredHeaders: []string{"X-Client-Id"}}},
	})
	req := httptest.NewRequest("GET", "http://sec.test/fetch?url=http://169.254.169.254/", nil)
	req.RequestURI = ""
	if got, _ := pf.match(req, true); got == "" {
		t.Fatalf("无 RequestURI 时也应命中 DenySubstrings")
	}
	for _, p := range []string{`\.env`, `\api\ping`} {
		r2 := httptest.NewRequest("GET", "http://sec.test/", nil)
		r2.URL.Path = p
		if got, _ := pf.match(r2, true); got == "" {
			t.Fatalf("裸反斜杠路径 %q 应命中快筛", p)
		}
	}
}

func rawHTTPStatus(t *testing.T, addr, host, method, target string, hdrs map[string]string) int {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial %s: %v", addr, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))

	var b strings.Builder
	fmt.Fprintf(&b, "%s %s HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n", method, target, host)
	for k, v := range hdrs {
		fmt.Fprintf(&b, "%s: %s\r\n", k, v)
	}
	b.WriteString("\r\n")
	if _, err := io.WriteString(conn, b.String()); err != nil {
		t.Fatalf("write request %s: %v", target, err)
	}
	br := bufio.NewReader(conn)
	line, err := br.ReadString('\n')
	if err != nil {
		t.Fatalf("read status %s: %v", target, err)
	}
	fields := strings.Fields(line)
	if len(fields) < 2 {
		t.Fatalf("invalid status line %q", line)
	}
	code, err := strconv.Atoi(fields[1])
	if err != nil {
		t.Fatalf("parse status code %q: %v", line, err)
	}
	return code
}

func TestSafeEventText(t *testing.T) {
	got := safeEventText("a\nb\rc\u2028d\u2029e")
	if strings.ContainsAny(got, "\n\r\u2028\u2029") {
		t.Fatalf("控制字符与行分隔符未转义: %q", got)
	}
	if !strings.Contains(got, `\n`) || !strings.Contains(got, `\u2028`) || !strings.Contains(got, `\u2029`) {
		t.Fatalf("转义格式不符合预期: %q", got)
	}
	long := strings.Repeat("x", maxPreFilterTextLen+10)
	trunc := safeEventText(long)
	if !strings.HasSuffix(trunc, "…") {
		t.Fatalf("超长文本应以 … 截断: %q", trunc)
	}
}

func TestPreFilterActionClose(t *testing.T) {
	l := Listener{
		Sites: []Site{{
			Enable:  true,
			Name:    "close",
			Domains: []string{"close.test"},
			Type:    TypeText,
			Text:    "ok",
			PreFilter: PreFilter{
				Enable:    true,
				DenyPaths: []string{"/.env"},
				Action:    "close",
			},
		}},
	}
	logs := logbuf.New(10, log.New(io.Discard, "", 0))
	addr, _ := startRunnerLogs(t, l, nil, nil, logs)
	fresh := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	req, _ := http.NewRequest("GET", "http://"+addr+"/.env", nil)
	req.Host = "close.test"
	if resp, err := fresh.Do(req); err == nil {
		resp.Body.Close()
		t.Fatalf("Action=close 应直接断开连接，实际返回 %d", resp.StatusCode)
	}
}

func TestPreFilterAction404AndDefaultFollowsDenyClose(t *testing.T) {
	logs := logbuf.New(10, log.New(io.Discard, "", 0))
	l := Listener{
		Sites: []Site{
			{
				Enable: true, Name: "nf", Domains: []string{"nf.test"}, Type: TypeText, Text: "ok",
				PreFilter: PreFilter{Enable: true, DenyPaths: []string{"/secret"}, Action: "404"},
			},
			{
				Enable: true, Name: "follow", Domains: []string{"follow.test"}, Type: TypeText, Text: "ok", DenyClose: true,
				PreFilter: PreFilter{Enable: true, DenyPaths: []string{"/secret"}},
			},
		},
	}
	addr, _ := startRunnerLogs(t, l, nil, nil, logs)
	c := noRedirect()
	req, _ := http.NewRequest("GET", "http://"+addr+"/secret", nil)
	req.Host = "nf.test"
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("Action=404 请求失败: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Action=404 期望 404，实际 %d", resp.StatusCode)
	}
	fresh := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	req2, _ := http.NewRequest("GET", "http://"+addr+"/secret", nil)
	req2.Host = "follow.test"
	if resp2, err := fresh.Do(req2); err == nil {
		resp2.Body.Close()
		t.Fatalf("Action='' 且 DenyClose=true 应断开连接，实际返回 %d", resp2.StatusCode)
	}
}

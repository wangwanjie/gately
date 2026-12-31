package webservice

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/wangwanjie/gately/internal/logbuf"
)

func TestNormalizeLogRequestHeaders(t *testing.T) {
	bad := [][]string{
		{"Bad Header"},
		{"Bad:Name"},
		{"Authorization"},
		{"authorization"},
		{"Proxy-Authorization"},
		{"Cookie"},
		{"Set-Cookie"},
		{"X-Api-Key"},
		{"Api-Key"},
		{"X-Auth-Token"},
		{"Sec-WebSocket-Key"},
		{"Sec-WebSocket-Protocol"},
		{"Transfer-Encoding"},
		{"Trailer"},
		{strings.Repeat("X", 29)}, // "req." + 29 = 33 > 32
	}
	for _, list := range bad {
		if _, err := normalizeLogRequestHeaders(list); err == nil {
			t.Errorf("%v 应被拒绝", list)
		}
	}

	var tooMany []string
	for i := 0; i < maxLogRequestHeaders+1; i++ {
		tooMany = append(tooMany, fmt.Sprintf("X-Custom-%d", i))
	}
	if _, err := normalizeLogRequestHeaders(tooMany); err == nil {
		t.Fatal("超过数量上限应被拒绝")
	}

	got, err := normalizeLogRequestHeaders([]string{"", "  ", "X-Client-Id", "x-client-id", "x-Tenant-Code", "X-Trace-Id"})
	if err != nil {
		t.Fatalf("合法头名不应报错: %v", err)
	}
	if strings.Join(got, ",") != "X-Client-Id,x-Tenant-Code,X-Trace-Id" {
		t.Fatalf("应保留首次大小写并不区分大小写去重: %v", got)
	}
}

func TestLogRequestHeadersRecordedOnAllowAndDeny(t *testing.T) {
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
				Enable:    true,
				DenyPaths: []string{"/.env"},
				Action:    "403",
			},
		}},
	}
	addr, rt := startRunnerLogs(t, l, nil, nil, logs)
	rt.auth.logHeaders.set([]string{"X-Client-Id", "x-Tenant-Code", "X-Trace-Id"})
	c := noRedirect()

	// 1. 正常放行请求（包含多值头、控制字符、超长头与空白头）
	req, err := http.NewRequest("GET", "http://"+addr+"/api/hello", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "app.test"
	req.Header.Add("X-Client-Id", "cid-001\tinjected")
	req.Header.Add("X-Tenant-Code", "tenantA")
	req.Header.Add("X-Tenant-Code", "tenantB")
	req.Header.Set("X-Trace-Id", "   ")
	req.Header.Set("Authorization", "Bearer top-secret")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("got %d want 200", resp.StatusCode)
	}

	// 2. PreFilter 拦截请求：拦截警告与访问日志都应带上 req.x-client-id，且超长值被安全截断
	longVal := strings.Repeat("测", 300)
	req2, err := http.NewRequest("GET", "http://"+addr+"/.env", nil)
	if err != nil {
		t.Fatal(err)
	}
	req2.Host = "app.test"
	req2.Header.Set("X-Client-Id", longVal)
	resp2, err := c.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusForbidden {
		t.Fatalf("got %d want 403", resp2.StatusCode)
	}

	entries := logs.Query(0, 0, 0, nil)
	var allowEntry, denyWarnEntry, denyAccessEntry *logbuf.Entry
	for i := range entries {
		e := &entries[i]
		switch {
		case e.Fields[logbuf.FieldPath] == "/api/hello" && e.Fields[logbuf.FieldStatus] == "200":
			allowEntry = e
		case e.Fields[logbuf.FieldPath] == "/.env" && e.Level == logbuf.LevelWarn:
			denyWarnEntry = e
		case e.Fields[logbuf.FieldPath] == "/.env" && e.Fields[logbuf.FieldStatus] == "403":
			denyAccessEntry = e
		}
	}
	if allowEntry == nil || denyWarnEntry == nil || denyAccessEntry == nil {
		t.Fatalf("缺少期望的日志记录: %+v", entries)
	}
	if got := allowEntry.Fields["req.x-client-id"]; got != "cid-001 injected" {
		t.Fatalf("控制字符应被清洗为空格: got %q", got)
	}
	if got := safeLogHeaderValue("a\r\nb\x7fc"); got != "a  b c" {
		t.Fatalf("safeLogHeaderValue 应清洗换行与控制字符: got %q", got)
	}
	if got := allowEntry.Fields["req.x-tenant-code"]; got != "tenantA, tenantB" {
		t.Fatalf("多值头应合并: got %q", got)
	}
	if _, exists := allowEntry.Fields["req.x-trace-id"]; exists {
		t.Fatal("空白头值不应写入 Fields")
	}
	if _, exists := allowEntry.Fields["req.authorization"]; exists {
		t.Fatal("敏感头绝不应写入 Fields")
	}

	for _, e := range []*logbuf.Entry{denyWarnEntry, denyAccessEntry} {
		got := e.Fields["req.x-client-id"]
		if got == "" || !utf8.ValidString(got) || utf8.RuneCountInString(got) > maxLogCustomHeaderLen+1 {
			t.Fatalf("超长 UTF-8 头应被安全截断: len=%d val=%q", utf8.RuneCountInString(got), got)
		}
	}

	// 3. 热更新清空配置后不再记录附加头
	rt.auth.logHeaders.set(nil)
	req3, _ := http.NewRequest("GET", "http://"+addr+"/api/after-clear", nil)
	req3.Host = "app.test"
	req3.Header.Set("X-Client-Id", "cid-002")
	resp3, err := c.Do(req3)
	if err != nil {
		t.Fatal(err)
	}
	resp3.Body.Close()
	for _, e := range logs.Query(0, 0, 0, nil) {
		if e.Fields[logbuf.FieldPath] == "/api/after-clear" {
			if v := e.Fields["req.x-client-id"]; v != "" {
				t.Fatalf("清空设置后不应再记录附加请求头: %q", v)
			}
		}
	}
}

// 凭据头无法逐一列举：响应缓存认定的凭据头必须全部拒绝，另按名称中的单词识别
func TestLogRequestHeadersRejectCredentials(t *testing.T) {
	bad := append([]string{"Cf-Access-Jwt-Assertion", "X-Forwarded-Access-Token", "X-Amz-Security-Token", "X_Api_Key",
		"X-ApiKey", "X-Client-Secret", "X-Goog-Api-Key", "Cookie2", "x-vault-token"}, credentialHeaders...)
	for _, h := range bad {
		if _, err := normalizeLogRequestHeaders([]string{h}); err == nil {
			t.Errorf("%s 应被拒绝", h)
		}
	}
	// 名称相近但不是凭据的头仍可记录
	good := []string{"Idempotency-Key", "X-Tokenizer", "X-Keyboard", "Referer", "Host", "Traceparent"}
	if got, err := normalizeLogRequestHeaders(good); err != nil || len(got) != len(good) {
		t.Errorf("应全部接受: %v %v", got, err)
	}
}

// 分享链接的令牌凭它即可通过站点认证，经 Referer 等头写入日志时必须脱敏，截断处也不能留下半截令牌
func TestSafeLogHeaderValueMasksAndValidates(t *testing.T) {
	if got := safeLogHeaderValue("https://a.test/x?_gs=secret-token&b=1"); got != "https://a.test/x?_gs=***&b=1" {
		t.Errorf("令牌未脱敏: %q", got)
	}
	long := "https://a.test/" + strings.Repeat("p", 220) + "?_gs=" + strings.Repeat("s", 200)
	if got := safeLogHeaderValue(long); strings.Contains(got, "sss") {
		t.Errorf("截断后残留令牌: %q", got)
	}
	if got := safeLogHeaderValue("a\xff\xfeb"); !utf8.ValidString(got) || !strings.HasPrefix(got, "a?") {
		t.Errorf("无效 UTF-8 未替换: %q", got)
	}
}

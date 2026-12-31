package app

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/apitoken"
	"github.com/wangwanjie/gately/internal/diag"
	"github.com/wangwanjie/gately/internal/logbuf"
)

// 脱敏复制：同一批次里相同的地址、站点、用户、路径用同一个代号，不同的值不同；
// 凭据、Cookie、Authorization、嵌套 JSON 中的密钥字段、URL 与查询串值都不出现在结果里。
func TestRedactShareEntries(t *testing.T) {
	red := diag.NewRedactor(tempDir(t)).WithAliases()
	es := []shareEntry{
		{Level: "info", Source: "web-v4", Message: `203.0.113.5 GET nas.home.example/photos/a.jpg?token=abc123 403 2ms "-" "curl"`,
			Fields: map[string]string{"ip": "203.0.113.5", "host": "nas.home.example", "site": "family-nas", "path": "/photos/a.jpg?token=abc123", "status": "403", "deny": "ip", "user": "alice"}},
		{Level: "warn", Source: "web-v4", Message: `alice from 203.0.113.5 again; Authorization: Bearer sk-live-XYZ; Cookie: sid=s3cr3t; body={"password":"hunter2","nested":{"api_key":"k-998877"}}`,
			Fields: map[string]string{"ip": "203.0.113.5", "user": "alice"}},
		{Level: "info", Message: "198.51.100.7 GET other.example.org/ 200", Fields: map[string]string{"ip": "198.51.100.7", "host": "other.example.org"}},
	}
	out := make([]shareEntry, len(es))
	for i, e := range es {
		out[i] = redactShareEntry(red, e)
	}
	all, _ := json.Marshal(out)
	for _, secret := range []string{"203.0.113.5", "198.51.100.7", "nas.home.example", "family-nas", "alice", "abc123", "sk-live-XYZ", "s3cr3t", "hunter2", "k-998877", "photos/a.jpg", "other.example.org"} {
		if strings.Contains(string(all), secret) {
			t.Errorf("脱敏结果里仍有 %q: %s", secret, all)
		}
	}
	if out[0].Fields["ip"] != out[1].Fields["ip"] || out[0].Fields["ip"] == out[2].Fields["ip"] {
		t.Errorf("同一地址应同一代号、不同地址不同: %q %q %q", out[0].Fields["ip"], out[1].Fields["ip"], out[2].Fields["ip"])
	}
	if out[0].Fields["user"] != out[1].Fields["user"] || !strings.HasPrefix(out[0].Fields["user"], "<user#") {
		t.Errorf("用户代号: %v / %v", out[0].Fields, out[1].Fields)
	}
	if !strings.Contains(out[0].Fields["path"], "?token=<redacted>") {
		t.Errorf("查询串应只保留参数名: %q", out[0].Fields["path"])
	}
	if !strings.Contains(out[0].Message, out[0].Fields["ip"]) || !strings.Contains(out[0].Message, out[0].Fields["path"][:strings.Index(out[0].Fields["path"], "?")]) {
		t.Errorf("消息里的地址与路径应与字段代号一致: %q / %v", out[0].Message, out[0].Fields)
	}
	if out[0].Fields["status"] != "403" || out[0].Fields["deny"] != "ip" || out[0].Source != "web-v4" {
		t.Errorf("状态码、拦截原因与来源应保留: %+v", out[0])
	}
}

// 脱敏接口：只读账号可以调用（只处理请求带来的文本）；条数超限 400。
// 附加请求头的值是客户端、租户等业务标识：脱敏后不含原值，相同的值代号相同，正文里的同一个值一并替换
func TestRedactShareEntryRequestHeaders(t *testing.T) {
	red := diag.NewRedactor(t.TempDir()).WithAliases()
	entry := func(id string) shareEntry {
		return redactShareEntry(red, shareEntry{Message: "请求 " + id, Fields: map[string]string{"req.x-client-id": id}})
	}
	a, b, c := entry("client-0001"), entry("client-0001"), entry("client-0002")
	if strings.Contains(a.Fields["req.x-client-id"]+a.Message, "client-0001") {
		t.Errorf("原值未脱敏: %+v", a)
	}
	if a.Fields["req.x-client-id"] != b.Fields["req.x-client-id"] || a.Fields["req.x-client-id"] == c.Fields["req.x-client-id"] {
		t.Errorf("代号应与原值一一对应: %+v %+v %+v", a, b, c)
	}
}

func TestLogRedactAPI(t *testing.T) {
	_, srv, admin := loginApp(t)
	if need := apitoken.Required(http.MethodPost, "/api/logs/redact"); need != "logs:read" {
		t.Fatalf("脱敏接口所需权限 = %q", need)
	}
	if need := apitoken.Required(http.MethodGet, "/api/portforward/logs/context"); need != "portforward:read" {
		t.Fatalf("前后文接口所需权限 = %q", need)
	}
	if code, body := doJSON(t, admin, "POST", srv.URL+"/api/account/users", map[string]string{"username": "viewer", "password": "tide-Lamp-47-oak"}); code != 200 {
		t.Fatalf("创建只读账号失败 %d %s", code, body)
	}
	jar, _ := cookiejar.New(nil)
	ro := &http.Client{Jar: jar}
	if code, body := doJSON(t, ro, "POST", srv.URL+"/api/login", map[string]string{"username": "viewer", "password": "tide-Lamp-47-oak"}); code != 200 {
		t.Fatalf("只读账号登录失败 %d %s", code, body)
	}
	code, body := doJSON(t, ro, "POST", srv.URL+"/api/logs/redact", map[string]any{"entries": []map[string]any{{"level": "info", "message": "10.0.0.8 says hi", "fields": map[string]string{"ip": "10.0.0.8"}}}})
	var got shareResponse
	_ = json.Unmarshal(body, &got)
	if code != 200 || strings.Contains(string(body), "10.0.0.8") || len(got.Entries) != 1 || got.Entries[0].Message != "<ipv4:private#1> says hi" {
		t.Fatalf("只读账号脱敏: %d %s", code, body)
	}
	big := make([]map[string]any, maxShareEntries+1)
	for i := range big {
		big[i] = map[string]any{"message": "x"}
	}
	if code, _ := doJSON(t, admin, "POST", srv.URL+"/api/logs/redact", map[string]any{"entries": big}); code != 400 {
		t.Fatalf("条数超限应 400，实际 %d", code)
	}
}

// 前后文接口：目标与前后各取若干条，过滤条件只作用于前后文；seq 无效 400。
func TestLogContextAPI(t *testing.T) {
	a, srv, c := loginApp(t)
	pf := a.modules[0].logs
	pf.Clear()
	for i := 0; i < 10; i++ {
		lv := logbuf.LevelInfo
		if i%2 == 0 {
			lv = logbuf.LevelError
		}
		pf.Add(lv, "r", "line")
	}
	target := pf.Head() - 4
	code, body := doJSON(t, c, "GET", srv.URL+"/api/portforward/logs/context?seq="+u64(target)+"&before=2&after=2&level=error", nil)
	var res logbuf.AroundResult
	if code != 200 || json.Unmarshal(body, &res) != nil || !res.Found || len(res.Entries) != 5 {
		t.Fatalf("前后文: %d %s", code, body)
	}
	for i, e := range res.Entries {
		if e.Seq != target && e.Level != logbuf.LevelError {
			t.Errorf("第 %d 条不应出现（级别 %s）", i, e.Level)
		}
	}
	// after 是向后取的条数，不能同时被当成查看边界（只看序号大于它的条目），否则目标之前的前后文会被滤掉
	if pf.Head() > maxContextLines {
		t.Fatalf("测试需要序号小于 %d，实际 head=%d", maxContextLines, pf.Head())
	}
	code, body = doJSON(t, c, "GET", srv.URL+"/api/portforward/logs/context?seq="+u64(target)+"&before=2&after="+u64(maxContextLines), nil)
	res = logbuf.AroundResult{}
	if code != 200 || json.Unmarshal(body, &res) != nil || !res.Found || len(res.Entries) == 0 || res.Entries[0].Seq != target-2 {
		t.Fatalf("after 条数不应作为边界过滤: %d %s", code, body)
	}
	if code, _ := doJSON(t, c, "GET", srv.URL+"/api/portforward/logs/context?seq=0", nil); code != 400 {
		t.Fatalf("seq=0 应 400，实际 %d", code)
	}
	if code, _ := doJSON(t, c, "GET", srv.URL+"/api/portforward/logs/context?seq=3&before=-1", nil); code != 400 {
		t.Fatalf("before 无效应 400，实际 %d", code)
	}
}

func u64(v uint64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

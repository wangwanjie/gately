package waf

import (
	"bytes"
	"encoding/json"
	"github.com/wangwanjie/gately/internal/auth"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/luckyimport"
	"github.com/wangwanjie/gately/internal/module"
)

func newModule(t *testing.T, insts ...Instance) *Module {
	t.Helper()
	st, _ := config.Open(t.TempDir())
	m := New()
	if err := m.Init(module.Env{Store: st, Logs: logbuf.New(200, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	for _, in := range insts {
		if err := in.Validate(); err != nil {
			t.Fatal(err)
		}
		m.cfg.Instances = append(m.cfg.Instances, in)
		m.buildLocked(in.Key)
	}
	return m
}

func status(t *testing.T, h http.Handler, target string) int {
	t.Helper()
	req := httptest.NewRequest("GET", target, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Accept", "text/html")
	req.RemoteAddr = "203.0.113.7:4000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

var ok = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("ok")) })

func TestCRSBlocksAttacks(t *testing.T) {
	m := newModule(t, Instance{Key: "full", Name: "full", Enable: true, RuleSets: []RuleSet{{Enable: true, Type: RuleCRS}}})
	h := m.Middleware("full", ok)
	if c := status(t, h, "/index.html?page=2"); c != 200 {
		t.Fatalf("正常请求不应被拦截: %d", c)
	}
	attacks := []string{
		"/?file=" + url.QueryEscape("../../../../etc/passwd"),
		"/?id=" + url.QueryEscape("1' OR '1'='1' UNION SELECT password FROM users--"),
		"/?q=" + url.QueryEscape("<script>alert(document.cookie)</script>"),
	}
	for _, a := range attacks {
		if c := status(t, h, a); c != 403 {
			t.Errorf("攻击请求应被拦截 %s: %d", a, c)
		}
	}
	v := m.viewLocked(&m.cfg.Instances[0]).(InstanceView)
	if v.Blocked != int64(len(attacks)) {
		t.Fatalf("拦截计数错误: %d", v.Blocked)
	}
	logs := m.logs.Since(0)
	if len(logs) == 0 || !strings.Contains(logs[0].Message, "203.0.113.7") {
		t.Fatalf("应记录命中日志并包含客户端 IP: %v", logs)
	}
	// 命中日志带有结构化字段：Coraza 的命中信息里没有域名，要从登记的请求信息中补上
	f := logs[0].Fields
	if f[logbuf.FieldIP] != "203.0.113.7" || f[logbuf.FieldHost] == "" || f[logbuf.FieldRule] == "" || f[logbuf.FieldPath] == "" {
		t.Fatalf("命中日志字段不完整: %+v", f)
	}
	n := 0
	pending.Range(func(any, any) bool { n++; return true })
	if n != 0 {
		t.Fatalf("请求结束后应清理登记的请求信息，剩余 %d 条", n)
	}
}

func TestCRSSubset(t *testing.T) {
	// 只启用 LFI 规则子集
	m := newModule(t, Instance{Key: "lfi", Name: "lfi", Enable: true, InboundThreshold: 6, OutboundThreshold: 4,
		RuleSets: []RuleSet{{Enable: true, Type: RuleCRS, Param: "REQUEST-901-INITIALIZATION.conf\nREQUEST-930-APPLICATION-ATTACK-LFI.conf\nREQUEST-949-BLOCKING-EVALUATION.conf"}}})
	h := m.Middleware("lfi", ok)
	if c := status(t, h, "/?f="+url.QueryEscape("../../../etc/shadow")); c != 403 {
		t.Fatalf("LFI 应被拦截: %d", c)
	}
	// 未启用 SQL 注入规则，不拦截
	if c := status(t, h, "/?id="+url.QueryEscape("1' UNION SELECT 1--")); c != 200 {
		t.Fatalf("未启用的规则不应拦截: %d", c)
	}
}

func TestDetectModeCustomRuleAndPassThrough(t *testing.T) {
	m := newModule(t,
		Instance{Key: "det", Name: "det", Enable: true, Mode: ModeDetect, RuleSets: []RuleSet{{Enable: true, Type: RuleCRS}}},
		Instance{Key: "cus", Name: "cus", Enable: true, RuleSets: []RuleSet{{Enable: true, Type: RuleCustom,
			Param: `SecRule REQUEST_URI "@beginsWith /admin" "id:10001,phase:1,deny,status:403,msg:'禁止访问后台'"`}}},
		Instance{Key: "off", Name: "off", Enable: false, RuleSets: []RuleSet{{Enable: true, Type: RuleCustom, Param: `SecRule REQUEST_URI "@rx ." "id:10002,phase:1,deny,status:403"`}}},
	)
	if c := status(t, m.Middleware("det", ok), "/?f="+url.QueryEscape("../../etc/passwd")); c != 200 {
		t.Fatalf("仅检测模式不应拦截: %d", c)
	}
	if v := m.viewLocked(&m.cfg.Instances[0]).(InstanceView); v.Matched == 0 {
		t.Fatal("仅检测模式应记录命中")
	}
	if c := status(t, m.Middleware("cus", ok), "/admin/login"); c != 403 {
		t.Fatalf("自定义规则应拦截: %d", c)
	}
	if c := status(t, m.Middleware("off", ok), "/x"); c != 200 {
		t.Fatalf("停用实例应放行: %d", c)
	}
	if c := status(t, m.Middleware("missing", ok), "/x"); c != 200 {
		t.Fatalf("不存在的实例应放行: %d", c)
	}
}

func TestValidate(t *testing.T) {
	bad := []Instance{
		{Name: ""},
		{Name: "a", Mode: "x"},
		{Name: "a", Paranoia: 5},
		{Name: "a", RuleSets: []RuleSet{{Enable: true, Type: RuleCRS, Param: "NOPE.conf"}}},
		{Name: "a", RuleSets: []RuleSet{{Enable: true, Type: RuleCustom, Param: "SecRule BROKEN"}}},
	}
	for i, in := range bad {
		if err := in.Validate(); err == nil {
			t.Errorf("第 %d 个非法实例未报错", i)
		}
	}
	if len(CRSFiles()) < 20 {
		t.Fatal("内置 CRS 规则文件数量异常")
	}
}

// TestImportRealSample 仅在设置 GATELY_LUCKY_WAF_SAMPLE 时运行。
func TestImportRealSample(t *testing.T) {
	path := os.Getenv("GATELY_LUCKY_WAF_SAMPLE")
	if path == "" {
		t.Skip("未设置 GATELY_LUCKY_WAF_SAMPLE")
	}
	data, _ := os.ReadFile(path)
	doc, err := luckyimport.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	m := newModule(t)
	rep, err := m.ImportLucky(doc, luckyimport.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("found=%d imported=%d %v", rep.Found, rep.Imported, rep.Warnings)
	if rep.Imported != rep.Found {
		t.Fatal("有实例未能导入")
	}
	for _, in := range m.cfg.Instances {
		h := m.Middleware(in.Key, ok)
		t.Logf("%s(%s) LFI 拦截=%v", in.Name, in.Key, status(t, h, "/?f="+url.QueryEscape("../../etc/passwd")) == 403)
	}
}

// postJSON 以 JSON 请求体提交，返回状态码。
func postJSON(t *testing.T, h http.Handler, body string) int {
	t.Helper()
	req := httptest.NewRequest("PUT", "/api/x", strings.NewReader(body))
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "203.0.113.7:4000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestJSONFieldNamesNotLFI(t *testing.T) {
	// 与 hk_main 的 waf-main 一样只启用 LFI 规则，阈值取 CRS 默认的 5：命中一条严重规则即拦截
	m := newModule(t, Instance{Key: "lfi", Name: "lfi", Enable: true, InboundThreshold: 5, OutboundThreshold: 4,
		RuleSets: []RuleSet{{Enable: true, Type: RuleCRS, Param: "REQUEST-901-INITIALIZATION.conf\nREQUEST-930-APPLICATION-ATTACK-LFI.conf\nREQUEST-949-BLOCKING-EVALUATION.conf"}}})
	h := m.Middleware("lfi", ok)
	// 字段名展开后为 json.credentials.secret、json.default.forwardAuth.url 等，曾被 930120 误判
	benign := []string{
		`{"name":"ddns","credentials":{"id":"LTAI","secret":"xxx"}}`,
		`{"port":443,"default":{"forwardedHeaders":true,"forwardAuth":{"url":"http://127.0.0.1:9091","loginUrl":""}}}`,
		`{"history":[1,2],"profile":{"secrets":"a"},"bash_alias":"x"}`,
	}
	for _, b := range benign {
		if c := postJSON(t, h, b); c != 200 {
			t.Errorf("普通 JSON 不应被拦截 %s: %d", b, c)
		}
	}
	// 字段值中的攻击载荷照常拦截
	if c := postJSON(t, h, `{"file":"../../../../etc/passwd"}`); c != 403 {
		t.Fatalf("JSON 值中的 LFI 应被拦截: %d", c)
	}
	// 非 JSON 参数名不受排除影响
	if c := status(t, h, "/?"+url.QueryEscape(".bash_history")+"=1"); c != 403 {
		t.Fatalf("查询参数名中的敏感文件名应被拦截: %d", c)
	}
}

// post 以 POST 提交请求体，并确认后端收到的请求体完整无缺。
func post(t *testing.T, h http.Handler, target, body string) int {
	t.Helper()
	req := httptest.NewRequest("POST", target, strings.NewReader(body))
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.RemoteAddr = "203.0.113.7:4000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code == http.StatusOK && rec.Body.String() != body {
		t.Fatalf("后端收到的请求体不完整: %d / %d 字节", rec.Body.Len(), len(body))
	}
	return rec.Code
}

// echo 原样返回请求体，用于检查经过 WAF 后请求体是否完整。
var echo = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.Copy(w, r.Body) })

func TestRequestBodyLimit(t *testing.T) {
	crs := []RuleSet{{Enable: true, Type: RuleCRS}}
	big := "data=" + strings.Repeat("a", 2<<20)
	attack := "q=" + url.QueryEscape("1' OR '1'='1' UNION SELECT password FROM users--") + "&"
	m := newModule(t,
		Instance{Key: "reject", Name: "reject", Enable: true, BodyLimitMB: 1, RuleSets: crs},
		Instance{Key: "partial", Name: "partial", Enable: true, BodyLimitMB: 1, BodyLimitAction: BodyLimitPartial, RuleSets: crs},
		Instance{Key: "skip", Name: "skip", Enable: true, BodyLimitMB: 1, SkipBodyPaths: "/upload\n/dav/", RuleSets: crs},
	)
	if c := post(t, m.Middleware("reject", echo), "/", big); c != http.StatusRequestEntityTooLarge {
		t.Fatalf("超过上限且为 reject 时应返回 413: %d", c)
	}
	h := m.Middleware("partial", echo)
	if c := post(t, h, "/", big); c != http.StatusOK {
		t.Fatalf("partial 模式应放行超过上限的请求体: %d", c)
	}
	if c := post(t, h, "/", attack+big); c != http.StatusForbidden {
		t.Fatalf("partial 模式仍应检查前面的部分: %d", c)
	}
	h = m.Middleware("skip", echo)
	if c := post(t, h, "/upload/file", attack+big); c != http.StatusOK {
		t.Fatalf("跳过路径下不应检查请求体: %d", c)
	}
	if c := post(t, h, "/other", attack); c != http.StatusForbidden {
		t.Fatalf("其他路径仍应检查请求体: %d", c)
	}
	if c := status(t, h, "/upload/?id="+url.QueryEscape("1' OR '1'='1' UNION SELECT password FROM users--")); c != http.StatusForbidden {
		t.Fatalf("跳过路径下仍应检查 URL 参数: %d", c)
	}
}

// 以跳过路径开头、但含 .. 的地址实际指向别处，请求体照常检查。
func TestSkipBodyDotDot(t *testing.T) {
	m := newModule(t, Instance{Key: "skip", Name: "skip", Enable: true, SkipBodyPaths: "/upload", RuleSets: []RuleSet{
		{Enable: true, Type: RuleCustom, Param: `SecRule ARGS_POST "@contains attack" "id:9001,phase:2,deny,status:403"`}}})
	h := m.Middleware("skip", echo)
	for path, want := range map[string]int{
		"/upload/a": 200, "/upload/a..b": 200, "/other": 403,
		"/upload/../login": 403, "/upload/..;/login": 403, "/upload/%2e%2e/login": 403, "/upload%2f..%2flogin": 403, "/upload/..%5clogin": 403, "/upload%5c..%5clogin": 403,
	} {
		if c := post(t, h, path, "q=attack"); c != want {
			t.Errorf("%s 应 %d，实际 %d", path, want, c)
		}
	}
}

func TestBodyLimitValidate(t *testing.T) {
	bad := []Instance{
		{Name: "a", BodyLimitMB: -1},
		{Name: "a", BodyLimitMB: maxBodyLimitMB + 1},
		{Name: "a", BodyLimitAction: "drop"},
		{Name: "a", SkipBodyPaths: "upload"},
		{Name: "a", SkipBodyPaths: "/a\"b"},
	}
	for _, in := range bad {
		if err := in.Validate(); err == nil {
			t.Errorf("应拒绝无效配置: %+v", in)
		}
	}
	in := Instance{Name: "a", SkipBodyPaths: "  /upload \n\n/dav/"}
	if err := in.Validate(); err != nil || in.SkipBodyPaths != "/upload\n/dav/" || in.BodyLimitAction != BodyLimitReject {
		t.Fatalf("应整理路径并补全默认值: %v %+v", err, in)
	}
}

// do 发送指定方法、请求头与请求体，返回状态码。
func do(t *testing.T, h http.Handler, method, target string, hdr map[string]string, body string) int {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Accept", "*/*")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	req.RemoteAddr = "203.0.113.7:4000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestExpectAndWebDAV(t *testing.T) {
	crs := []RuleSet{{Enable: true, Type: RuleCRS}}
	m := newModule(t,
		Instance{Key: "plain", Name: "plain", Enable: true, RuleSets: crs},
		Instance{Key: "dav", Name: "dav", Enable: true, WebDAV: true, BodyLimitMB: 1, BodyLimitAction: BodyLimitPartial, RuleSets: crs},
	)
	plain, dav := m.Middleware("plain", echo), m.Middleware("dav", echo)
	form := map[string]string{"Content-Type": "application/x-www-form-urlencoded", "Expect": "100-continue"}
	// curl 等客户端上传时带的 Expect: 100-continue 不应被当作受限请求头拦截
	if c := do(t, plain, "POST", "/", form, "a=1"); c != http.StatusOK {
		t.Fatalf("带 Expect 头的普通上传应放行: %d", c)
	}
	davHdr := map[string]string{"Content-Type": "application/xml", "Depth": "1", "Lock-Token": "<opaquelocktoken:1>", "If": "(<opaquelocktoken:1>)"}
	if c := do(t, plain, "PROPFIND", "/dav/", davHdr, "<propfind/>"); c != http.StatusForbidden {
		t.Fatalf("默认实例应拦截 WebDAV 方法与锁请求头: %d", c)
	}
	if c := do(t, dav, "PROPFIND", "/dav/", davHdr, "<propfind/>"); c != http.StatusOK {
		t.Fatalf("WebDAV 兼容模式应放行 PROPFIND 与锁请求头: %d", c)
	}
	for _, method := range []string{"MKCOL", "MOVE", "COPY", "LOCK", "UNLOCK", "DELETE"} {
		if c := do(t, dav, method, "/dav/a", map[string]string{"Destination": "/dav/b"}, ""); c != http.StatusOK {
			t.Fatalf("WebDAV 兼容模式应放行 %s: %d", method, c)
		}
	}
	upload := map[string]string{"Content-Type": "image/jpeg", "Content-Range": "bytes 0-9/100", "Expect": "100-continue"}
	if c := do(t, plain, "PUT", "/dav/a.jpg", upload, strings.Repeat("x", 10)); c != http.StatusForbidden {
		t.Fatalf("默认实例应拦截 PUT 与非白名单内容类型: %d", c)
	}
	if c := do(t, dav, "PUT", "/dav/a.jpg", upload, strings.Repeat("x", 3<<20)); c != http.StatusOK {
		t.Fatalf("WebDAV 兼容模式应放行任意内容类型的大文件上传: %d", c)
	}
	// 二进制文件内容里难免出现像注入语句的片段，WebDAV 模式下 PUT 与 octet-stream 不检查请求体
	binary := "a=1&q=" + url.QueryEscape("1' OR '1'='1' UNION SELECT password FROM users--") + "&<script>alert(1)</script>"
	if c := do(t, dav, "PUT", "/dav/a.bin", map[string]string{"Content-Type": "application/octet-stream"}, binary); c != http.StatusOK {
		t.Fatalf("WebDAV 兼容模式不应检查 PUT 的文件内容: %d", c)
	}
	if c := do(t, dav, "PUT", "/dav/noctype.bin", nil, binary); c != http.StatusOK {
		t.Fatalf("WebDAV 兼容模式应放行不带 Content-Type 的 PUT: %d", c)
	}
	if c := do(t, dav, "POST", "/dav/raw", map[string]string{"Content-Type": "application/octet-stream"}, binary); c != http.StatusOK {
		t.Fatalf("WebDAV 兼容模式不应检查 octet-stream 请求体: %d", c)
	}
	attack := map[string]string{"Content-Type": "application/x-www-form-urlencoded"}
	if c := do(t, dav, "POST", "/form", attack, binary); c != http.StatusForbidden {
		t.Fatalf("WebDAV 兼容模式仍应检查表单请求体: %d", c)
	}
	if c := do(t, dav, "POST", "/?id="+url.QueryEscape("1' OR '1'='1' UNION SELECT password FROM users--"), attack, "a=1"); c != http.StatusForbidden {
		t.Fatalf("WebDAV 兼容模式仍应拦截注入攻击: %d", c)
	}
}

// OAuth/OIDC 回调的 scope 参数（如 "email profile openid"）会命中 CRS 930120（OS 文件访问），
// 用自定义规则组只对该回调路径排除 ARGS:scope，其余检查与其他路径保持不变。
func TestOAuthScopeExclusionByCustomRule(t *testing.T) {
	cb := "/oauth_google_callback.php?state=abc&iss=https://accounts.google.com&code=4%2F0Ab&scope=email+profile+https://www.googleapis.com/auth/userinfo.email+https://www.googleapis.com/auth/userinfo.profile+openid&authuser=2&prompt=none"
	crs := RuleSet{Enable: true, Type: RuleCRS}
	exclude := RuleSet{Enable: true, Type: RuleCustom,
		Param: `SecRule REQUEST_FILENAME "@streq /oauth_google_callback.php" "id:10100,phase:1,pass,nolog,ctl:ruleRemoveTargetById=930120;ARGS:scope"`}
	m := newModule(t,
		Instance{Key: "plain", Name: "plain", Enable: true, Mode: ModeBlock, RuleSets: []RuleSet{crs}},
		Instance{Key: "excl", Name: "excl", Enable: true, Mode: ModeBlock, RuleSets: []RuleSet{exclude, crs}},
	)
	if c := status(t, m.Middleware("plain", ok), cb); c != 403 {
		t.Fatalf("未排除时应复现误报: %d", c)
	}
	h := m.Middleware("excl", ok)
	if c := status(t, h, cb); c != 200 {
		t.Fatalf("排除后回调应放行: %d", c)
	}
	if c := status(t, h, "/x.php?scope="+url.QueryEscape("../../etc/passwd")); c != 403 {
		t.Fatalf("其他路径仍应拦截: %d", c)
	}
	if c := status(t, h, "/oauth_google_callback.php?code="+url.QueryEscape("../../etc/passwd")); c != 403 {
		t.Fatalf("回调路径的其他参数仍应拦截: %d", c)
	}
}

// 正则预过滤：默认（含存量配置，字段缺失）开启，指令写在全部规则之前；显式关闭时不生成；两种状态都能编译。
func TestRegexPrefilterDirective(t *testing.T) {
	rs := []RuleSet{{Enable: true, Type: RuleCRS}}
	legacy := Instance{Name: "a", RuleSets: rs}
	d, err := legacy.directives()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(d, "SecRxPreFilter On\n") {
		t.Fatalf("存量配置（未设置）应默认开启且位于指令最前: %q", d[:60])
	}
	if err := legacy.Validate(); err != nil || legacy.RegexPrefilter == nil || !*legacy.RegexPrefilter {
		t.Fatalf("校验后应补全为开启: %v", err)
	}
	off := false
	in := Instance{Name: "b", RuleSets: rs, RegexPrefilter: &off}
	if d, _ = in.directives(); strings.Contains(d, "SecRxPreFilter") {
		t.Fatal("关闭时不应生成 SecRxPreFilter")
	}
	if err := in.Validate(); err != nil || *in.RegexPrefilter {
		t.Fatalf("显式关闭应保留: %v", err)
	}
	// JSON 中缺少字段的存量配置反序列化后为开启
	var old Instance
	if err := json.Unmarshal([]byte(`{"name":"c","ruleSets":[{"enable":true,"type":"crs"}]}`), &old); err != nil || !old.prefilterOn() {
		t.Fatalf("存量 JSON 应视为开启: %v", err)
	}
}

// TestDropActionIsBlocked 验证规则的 drop 动作按拦截处理：Coraza 对 drop 中断只写 200 且不调用后端，
// 曾被当作放行（issue #168）。不在 Web 服务内调用时回 403；在 Web 服务内（请求上下文有标记）不写响应，
// 由站点按拒绝方式收尾。
func TestDropActionIsBlocked(t *testing.T) {
	m := newModule(t, Instance{Key: "d", Name: "d", Enable: true, RuleSets: []RuleSet{{Enable: true, Type: RuleCustom,
		Param: "SecRule REQUEST_FILENAME \"@streq /\" \"id:1,phase:1,drop,log\"\nSecRule REQUEST_FILENAME \"@streq /favicon.ico\" \"id:2,phase:1,drop,log\""}}})
	h := m.Middleware("d", ok)
	for _, p := range []string{"/", "/favicon.ico"} {
		if c := status(t, h, p); c != 403 {
			t.Fatalf("drop 命中的 %s 应拦截为 403: %d", p, c)
		}
	}
	if c := status(t, h, "/other"); c != 200 {
		t.Fatalf("未命中的请求应放行: %d", c)
	}

	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "203.0.113.7:4000"
	req, flag := httpx.WithWAFFlag(req)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !flag.Blocked() || !flag.Dropped() || rec.Body.Len() != 0 || rec.Flushed {
		t.Fatalf("站点内 drop 应只置标记不写响应: blocked=%v dropped=%v body=%q", flag.Blocked(), flag.Dropped(), rec.Body.String())
	}
	if v := m.viewLocked(&m.cfg.Instances[0]).(InstanceView); v.Blocked != 3 {
		t.Fatalf("drop 应计入拦截数: %+v", v)
	}
}

// TestResponsePhaseDropIsBlocked 验证响应阶段（phase 3 响应头、phase 4 响应体）的 drop 同样按拦截处理：
// Coraza 对非 deny 中断沿用后端状态码并清空正文，曾被当作放行（200 空响应、不计入拦截）。
// 响应阶段的 deny 仍由 Coraza 写出规则状态码；后端自己返回的 403 不算拦截。
func TestResponsePhaseDropIsBlocked(t *testing.T) {
	m := newModule(t, Instance{Key: "r", Name: "r", Enable: true, RuleSets: []RuleSet{{Enable: true, Type: RuleCustom,
		Param: "SecResponseBodyAccess On\nSecResponseBodyMimeType text/plain\n" +
			"SecRule RESPONSE_HEADERS:X-Leak \"@streq 1\" \"id:11,phase:3,drop,log\"\n" +
			"SecRule RESPONSE_BODY \"@contains secret\" \"id:12,phase:4,drop,log\"\n" +
			"SecRule RESPONSE_HEADERS:X-Deny \"@streq 1\" \"id:13,phase:3,deny,status:451,log\""}}})
	backend := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		switch r.URL.Path {
		case "/header":
			w.Header().Set("X-Leak", "1")
		case "/deny":
			w.Header().Set("X-Deny", "1")
		case "/forbidden":
			w.WriteHeader(http.StatusForbidden)
		}
		if r.URL.Path == "/body" {
			_, _ = w.Write([]byte("the secret value"))
			return
		}
		_, _ = w.Write([]byte("ok"))
	})
	h := m.Middleware("r", backend)
	get := func(p string, withFlag bool) (*httptest.ResponseRecorder, *httpx.WAFFlag) {
		req := httptest.NewRequest("GET", p, nil)
		req.RemoteAddr = "203.0.113.7:4000"
		var flag *httpx.WAFFlag
		if withFlag {
			req, flag = httpx.WithWAFFlag(req)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec, flag
	}
	for _, p := range []string{"/header", "/body"} {
		rec, _ := get(p, false)
		if rec.Code != 403 || strings.Contains(rec.Body.String(), "secret") || rec.Header().Get("X-Leak") != "" {
			t.Fatalf("%s 响应阶段 drop 应拦截为 403 且不带后端内容: %d %q %v", p, rec.Code, rec.Body.String(), rec.Header())
		}
		if cl := rec.Header().Get("Content-Length"); cl == "0" {
			t.Fatalf("%s 拦截响应不应保留 Coraza 的 Content-Length: 0", p)
		}
		rec, flag := get(p, true)
		if !flag.Blocked() || !flag.Dropped() || rec.Body.Len() != 0 || rec.Header().Get("Content-Length") != "" {
			t.Fatalf("%s 站点内响应阶段 drop 应只置标记不写响应: blocked=%v dropped=%v body=%q header=%v",
				p, flag.Blocked(), flag.Dropped(), rec.Body.String(), rec.Header())
		}
	}
	if rec, flag := get("/deny", true); rec.Code != 451 || !flag.Blocked() || flag.Dropped() {
		t.Fatalf("响应阶段 deny 应由 Coraza 写出 451 并计为拦截: %d blocked=%v dropped=%v", rec.Code, flag.Blocked(), flag.Dropped())
	}
	if rec, flag := get("/forbidden", true); rec.Code != 403 || flag.Blocked() {
		t.Fatalf("后端自己的 403 不算拦截: %d blocked=%v", rec.Code, flag.Blocked())
	}
	if rec, flag := get("/plain", true); rec.Code != 200 || rec.Body.String() != "ok" || flag.Blocked() {
		t.Fatalf("未命中的请求应放行: %d %q", rec.Code, rec.Body.String())
	}
	// 4 次 drop + 1 次 deny
	if v := m.viewLocked(&m.cfg.Instances[0]).(InstanceView); v.Blocked != 5 {
		t.Fatalf("响应阶段拦截应计入拦截数: %+v", v.Blocked)
	}
}

// 开启正则预过滤不影响 CRS 回归用例 942220 #2（Coraza 3.8 会漏判）。
func TestPrefilterKeepsMagicNumberRule(t *testing.T) {
	off := false
	crs := []RuleSet{{Enable: true, Type: RuleCRS}}
	m := newModule(t,
		Instance{Key: "on", Name: "on", Enable: true, RuleSets: crs},
		Instance{Key: "off", Name: "off", Enable: true, RegexPrefilter: &off, RuleSets: crs},
	)
	for _, key := range []string{"on", "off"} {
		if c := status(t, m.Middleware(key, ok), "/get?i=2.2250738585072011e-308"); c != 403 {
			t.Errorf("预过滤 %s: 应被拦截: %d", key, c)
		}
	}
}

type muxRouter struct{ mux *http.ServeMux }

func (r muxRouter) HandleFunc(p string, h http.HandlerFunc) { r.mux.HandleFunc(p, h) }

// 指令名拆成多行、夹注释、改大小写都能识别；只调整日志内容的指令不算。
func TestHasFileDirective(t *testing.T) {
	for s, want := range map[string]bool{
		"SecAuditLog /tmp/x": true, "  secauditlog /tmp/x": true, "SecAudit\\\nLog /tmp/x": true, "SecAudit\\\n# note\nLog /tmp/x": true, "SecAud\u0130tLog /tmp/x": true,
		"SecRuleEngine On\r\nSecDebugLog /tmp/x": true, "SecAuditLogStorageDir /tmp": true, "SecUploadDir /tmp": true, "SecDataDir /tmp": true, "SecRemoteRules k https://x": true,
		"SecAuditLogParts ABZ\nSecUploadFileLimit 2000\nSecArgumentsLimit 9": false, "# SecAuditLog /tmp/x": false,
		"SecRule ARGS \"@contains a\" \"id:1,deny\"": false, "": false,
	} {
		if hasFileDirective(s) != want {
			t.Errorf("%q 应为 %v", s, want)
		}
	}
}

// 只有 WAF 权限的令牌不能用自定义规则在服务器上创建文件；登录会话不受限制，管理员写好的规则原样保留时令牌仍可修改其他设置。
func TestFileDirectivesNeedSession(t *testing.T) {
	m := newModule(t)
	mux := http.NewServeMux()
	m.Routes(muxRouter{mux})
	file := filepath.Join(t.TempDir(), "audit.log")
	call := func(token bool, method, path string, in Instance) (int, Instance) {
		t.Helper()
		b, _ := json.Marshal(in)
		req := httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if token {
			req = req.WithContext(auth.WithScopeCheck(req.Context(), func(need string) bool { return need == "waf:write" }))
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		var out Instance
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	in := Instance{Name: "a", Enable: true, Mode: ModeBlock, Paranoia: 1, InboundThreshold: 5, OutboundThreshold: 4, RuleSets: []RuleSet{{Enable: true, Type: RuleCustom, Param: "SecAuditEngine On\nSecAuditLog " + file}}}
	if code, _ := call(true, "POST", "/instances", in); code != http.StatusForbidden {
		t.Fatalf("令牌应被拒绝: %d", code)
	}
	if _, err := os.Stat(file); err == nil {
		t.Fatal("被拒绝的请求不应创建文件")
	}
	code, saved := call(false, "POST", "/instances", in)
	if code != 200 {
		t.Fatalf("登录会话应允许: %d", code)
	}
	in.Name = "b"
	if code, _ := call(true, "PUT", "/instances/"+saved.Key, in); code != 200 {
		t.Errorf("规则未改动时令牌应可修改: %d", code)
	}
	in.RuleSets[0].Param += "2"
	if code, _ := call(true, "PUT", "/instances/"+saved.Key, in); code != http.StatusForbidden {
		t.Errorf("令牌不应能修改文件路径: %d", code)
	}
	// 语法错误仍在保存时报告
	in.RuleSets[0].Param = "SecBad"
	if code, _ := call(true, "PUT", "/instances/"+saved.Key, in); code != http.StatusBadRequest {
		t.Errorf("无效规则应返回 400: %d", code)
	}
}

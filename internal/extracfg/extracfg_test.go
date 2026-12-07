package extracfg

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestMergeTOMLEmptyKeepsBase(t *testing.T) {
	base := "serverAddr = \"a\"\n"
	for _, extra := range []string{"", "  \n\t"} {
		out, err := MergeTOML(base, extra, nil)
		if err != nil || out != base {
			t.Fatalf("空附加配置应原样返回: %q %v", out, err)
		}
	}
}

// issue #171 中的写法：点号键与 [transport] 小节都能合并，覆盖生成的同名键。
func TestMergeTOMLDottedAndTable(t *testing.T) {
	base := "serverAddr = \"1.2.3.4\"\nloginFailExit = false\ntransport.protocol = \"tcp\"\n\n[[proxies]]\nname = \"ssh\"\n"
	extra := "loginFailExit = true\n[transport]\npoolCount = 5\ntcpMux = true\nheartbeatTimeout = 90\n"
	out, err := MergeTOML(base, extra, []string{"serverAddr", "proxies"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := toml.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("合并结果不是有效 TOML: %v\n%s", err, out)
	}
	tr := got["transport"].(map[string]any)
	if got["loginFailExit"] != true || tr["poolCount"] != int64(5) || tr["tcpMux"] != true || tr["protocol"] != "tcp" || tr["heartbeatTimeout"] != int64(90) {
		t.Fatalf("合并结果不符: %v", got)
	}
	if px := got["proxies"].([]any); len(px) != 1 || px[0].(map[string]any)["name"] != "ssh" {
		t.Fatalf("代理数组丢失: %v", got["proxies"])
	}
}

func TestMergeTOMLDottedKeys(t *testing.T) {
	out, err := MergeTOML("transport.protocol = \"quic\"\n", "transport.poolCount = 5\ntransport.quic.keepalivePeriod = 8\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := toml.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	tr := got["transport"].(map[string]any)
	if tr["protocol"] != "quic" || tr["poolCount"] != int64(5) || tr["quic"].(map[string]any)["keepalivePeriod"] != int64(8) {
		t.Fatalf("点号键合并不符: %v", got)
	}
}

func TestMergeTOMLCaseInsensitiveReplace(t *testing.T) {
	out, err := MergeTOML("loginFailExit = false\n", "LoginFailExit = true\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(strings.ToLower(out), "loginfailexit") != 1 || !strings.Contains(out, "true") {
		t.Fatalf("同义键应只保留附加配置的一份: %s", out)
	}
}

func TestCheckReserved(t *testing.T) {
	reserved := []string{"serverAddr", "auth.token", "transport.protocol", "proxies"}
	cases := map[string]bool{
		"transport.poolCount = 5":             true,
		"auth.method = \"oidc\"":              true,
		"serveraddr = \"x\"":                  false,
		"auth.token = \"x\"":                  false,
		"auth = \"x\"":                        false,
		"[auth]\ntoken = \"x\"":               false,
		"transport = { protocol = \"quic\" }": false,
		"[[proxies]]\nname = \"a\"":           false,
		"Transport.Protocol = \"quic\"":       false,
	}
	for in, ok := range cases {
		err := ValidateTOML(in, reserved)
		if (err == nil) != ok {
			t.Errorf("%q: err=%v，期望通过=%v", in, err, ok)
		}
	}
}

// frp 用 encoding/json 解码配置，键名按 Unicode 大小写折叠比较：ſ（U+017F）等同 s，K（开尔文符号 U+212A）等同 k。
// 保留键检查与合并必须按同样的规则比较，否则 "ſerverAddr" 能绕过检查并在 frp 中覆盖 serverAddr。
func TestCheckReservedUnicodeFold(t *testing.T) {
	reserved := []string{"serverAddr", "auth.token"}
	for _, in := range []string{"\"ſerverAddr\" = \"x\"", "auth.\"toKen\" = \"x\"", "\"SERVERADDR\" = \"x\""} {
		if err := ValidateTOML(in, reserved); err == nil {
			t.Errorf("%q 应被当作保留键拒绝", in)
		}
	}
	out, err := MergeTOML("serverPort = 7000\n", "\"ſerverPort\" = 7001\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "serverPort = 7000") {
		t.Fatalf("折叠后同名的键应替换生成的键: %s", out)
	}
}

func TestCheckListsAllConflicts(t *testing.T) {
	err := ValidateTOML("transport.protocol = \"quic\"\nserverAddr = \"x\"\n", []string{"serverAddr", "transport.protocol"})
	if err == nil || !strings.Contains(err.Error(), "serverAddr") || !strings.Contains(err.Error(), "transport.protocol") {
		t.Fatalf("应列出全部冲突键: %v", err)
	}
}

func TestParseErrors(t *testing.T) {
	if _, err := ParseTOML("a = "); err == nil || !strings.Contains(err.Error(), "第 1 行") {
		t.Fatalf("TOML 语法错误应带行号: %v", err)
	}
	if _, err := ParseTOML(strings.Repeat("#", MaxSize+1)); err == nil {
		t.Fatal("超长内容应被拒绝")
	}
	if _, err := ParseYAML("- a\n- b\n"); err == nil {
		t.Fatal("YAML 顶层是列表时应拒绝")
	}
	if _, err := ParseYAML("a: [1, 2\n"); err == nil {
		t.Fatal("YAML 语法错误应拒绝")
	}
	if m, err := ParseYAML("# 只有注释\n"); err != nil || m != nil {
		t.Fatalf("只有注释视为空: %v %v", m, err)
	}
}

func TestMergeYAML(t *testing.T) {
	base := []byte("# comment\nlisten-http: \":80\"\nauth-users:\n  - \"a:b:admin\"\n")
	extra := "visitor_request_limit_burst: 120\nsmtp-sender-addr: \"smtp.example.com:587\"\nweb-push:\n  enabled: true\n"
	out, err := MergeYAML(base, extra, []string{"listen-http", "auth-users"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("输出应为 JSON: %v\n%s", err, out)
	}
	if got["listen-http"] != ":80" || got["visitor_request_limit_burst"] != float64(120) || got["web-push"].(map[string]any)["enabled"] != true {
		t.Fatalf("合并结果不符: %v", got)
	}
	// ntfy 的键同时接受 _ 与 -，写成另一种分隔符也算保留键
	if _, err := MergeYAML(base, "listen_http: \":81\"\n", []string{"listen-http"}); err == nil {
		t.Fatal("listen_http 应视为保留键 listen-http")
	}
}

func TestMergeYAMLNestedJSONBase(t *testing.T) {
	base := []byte(`{"http": {"port": 80, "baseURL": "/"}, "auth": {"methods": {"password": {"enabled": true}}}}`)
	extra := "auth:\n  methods:\n    oidc:\n      enabled: true\n      clientId: abc\nfrontend:\n  name: Files\n"
	out, err := MergeYAML(base, extra, []string{"http.port", "auth.methods.password"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	methods := got["auth"].(map[string]any)["methods"].(map[string]any)
	if methods["password"].(map[string]any)["enabled"] != true || methods["oidc"].(map[string]any)["clientId"] != "abc" {
		t.Fatalf("嵌套合并不符: %v", methods)
	}
	if got["frontend"].(map[string]any)["name"] != "Files" || got["http"].(map[string]any)["port"] != float64(80) {
		t.Fatalf("合并结果不符: %v", got)
	}
}

// 层层引用的别名展开后呈指数增长，解析时直接拒绝；普通的 * 字符不受影响。
func TestParseYAMLRejectsAliases(t *testing.T) {
	bomb := "a: &a [x, x, x, x, x, x, x, x, x]\nb: &b [*a, *a, *a, *a, *a, *a, *a, *a, *a]\nc: &c [*b, *b, *b, *b, *b, *b, *b, *b, *b]\nd: [*c, *c, *c, *c, *c, *c, *c, *c, *c]\n"
	if _, err := ParseYAML(bomb); err == nil || !strings.Contains(err.Error(), "别名") {
		t.Fatalf("使用别名的 YAML 应被拒绝: %v", err)
	}
	m, err := ParseYAML("pattern: \"*.example.com\"\nglob: '*'\n")
	if err != nil || m["pattern"] != "*.example.com" || m["glob"] != "*" {
		t.Fatalf("字符串中的 * 不应受影响: %v %v", m, err)
	}
}

// .inf / .nan 能通过 YAML 解析，却无法输出为 JSON：保存时就应拒绝，而不是保存成功后实例无法启动。
func TestValidateYAMLRejectsUnencodable(t *testing.T) {
	for _, in := range []string{"x: .inf\n", "a:\n  b: .nan\n"} {
		if err := ValidateYAML(in, nil); err == nil {
			t.Errorf("%q 应在校验时被拒绝", in)
		}
	}
	if err := ValidateYAML("x: 1.5\n", nil); err != nil {
		t.Fatalf("普通数值应通过: %v", err)
	}
}

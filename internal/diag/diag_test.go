package diag

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/servername"
)

func TestTextRedaction(t *testing.T) {
	r := NewRedactor("/Users/alice/gately-data")
	cases := []struct{ in, want string }{
		{"连接 192.168.1.20:8080 失败", "连接 <ipv4:private>:8080 失败"},
		{"外网地址 8.8.8.8", "外网地址 <ipv4:public>"},
		{"CGNAT 100.100.1.1", "CGNAT <ipv4:cgnat>"},
		{"监听 [2001:db8::1]:443", "监听 [<ipv6:public>]:443"},
		{"解析 home.example.com 失败", "解析 <domain> 失败"},
		{"访问 api.github.com 超时", "访问 api.github.com 超时"},
		{"读取 /Users/alice/gately-data/ddns.json", "读取 <config-dir>/ddns.json"},
		{"打开 /home/bob/.ssh/id_rsa", "打开 /home/<user>/.ssh/id_rsa"},
		{"通知 me@example.com", "通知 <email>"},
		{"请求 https://dav.example.com/path?token=abc", "请求 https://<url>"},
		{"连接 unix:///var/run/docker.sock", "连接 unix:///var/run/docker.sock"},
		{"password=hunter2 ok", "password=<redacted> ok"},
		{"Authorization: Bearer abcdef", "Authorization: <redacted>"},
		{"mac aa:bb:cc:dd:ee:ff", "mac <mac>"},
		{"密钥 " + strings.Repeat("a1B2", 10), "密钥 <secret>"},
		{"时间 10:30:45 正常", "时间 10:30:45 正常"},
		{"见 main.go:12", "见 main.go:12"},
	}
	for _, c := range cases {
		if got := r.Text(c.in); got != c.want {
			t.Errorf("Text(%q) = %q，期望 %q", c.in, got, c.want)
		}
	}
}

func TestAddr(t *testing.T) {
	r := NewRedactor("")
	cases := map[string]string{
		":16680":                  ":16680",
		"192.168.1.5:80":          "<ipv4:private>:80",
		"nas.local:22":            "<host>:22",
		"my-nas:22":               "<host>:22",
		"tcp://1.2.3.4:5000/path": "tcp://<ipv4:public>:5000",
		"[fe80::1]:53":            "<ipv6:linklocal>:53",
		"10000-10010":             "10000-10010",
		"user:pw@example.com:21":  "<host>:21",
	}
	for in, want := range cases {
		if got := r.Addr(in); got != want {
			t.Errorf("Addr(%q) = %q，期望 %q", in, got, want)
		}
	}
}

func TestSanitizeJSONNoLeak(t *testing.T) {
	r := NewRedactor("")
	raw := `{
	  "settings": {"enable": true, "authSecret": "aff37ff1e099451d97cb2bc50e406f59ea540d93744439325bd3caa05216018d", "autoBanSeconds": 30},
	  "listeners": [{"id": "a1b2c3d4e5f6a7b8", "name": "家里的NAS", "listen": ":443", "protocol": "tcp",
	    "target": "192.168.1.9:5000", "password": "hunter2", "remark": "my secret note", "domains": ["nas.example.com"],
	    "lastError": "dial 10.0.0.2:80 refused", "notAfter": "2027-01-02T03:04:05Z", "pin": 123456}],
	  "headers": {"X-Api-Key": "k1", "nas.example.com": {"type": "http"}}
	}`
	out, err := r.SanitizeJSON([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, leak := range []string{"aff37ff1", "家里的NAS", "hunter2", "my secret note", "nas.example.com", "192.168.1.9", "10.0.0.2", "a1b2c3d4e5f6a7b8", "X-Api-Key", "k1\"", "123456"} {
		if strings.Contains(s, leak) {
			t.Errorf("脱敏结果仍含 %q:\n%s", leak, s)
		}
	}
	for _, keep := range []string{`"protocol": "tcp"`, `"listen": ":443"`, `<ipv4:private>:80`, `"notAfter": "2027-01-02T03:04:05Z"`, `"autoBanSeconds": 30`, `"enable": true`, `"type": "http"`} {
		if !strings.Contains(s, keep) {
			t.Errorf("脱敏结果应保留 %q:\n%s", keep, s)
		}
	}
}

func TestSanitizeJSONArrayCap(t *testing.T) {
	r := NewRedactor("")
	var sb strings.Builder
	sb.WriteString(`{"ports":[`)
	for i := 0; i < 150; i++ {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString("80")
	}
	sb.WriteString("]}")
	out, err := r.SanitizeJSON([]byte(sb.String()))
	if err != nil || !strings.Contains(string(out), "50 more items omitted") {
		t.Fatalf("应截断过长数组: %v\n%s", err, out)
	}
}

func TestBundleZip(t *testing.T) {
	b := &Bundle{}
	b.Add("a.txt", []byte("hello"))
	data, err := b.Zip(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(zr.File) != 1 || zr.File[0].Name != "a.txt" {
		t.Fatalf("zip 内容异常: %v", err)
	}
}

// 崩溃堆栈中的函数名与源码路径形似域名（golang.org/x/net/http2.(*serverConn).serve），保留原样才能定位；
// panic 信息里的访客 IP、域名仍要替换，用户目录与配置目录同样替换。
func TestStackRedaction(t *testing.T) {
	// 固定家目录：NewRedactor 会把本机家目录整体替换为 <home>，CI 上的家目录正是样例中的 /home/runner，
	// 这里要验证的是对任意用户目录的 /home/<user> 替换
	t.Setenv("HOME", "/nonexistent-gately-home")
	t.Setenv("USERPROFILE", `C:\nonexistent-gately-home`)
	r := NewRedactor("/Users/alice/gately-data")
	in := strings.Join([]string{
		"===== 2026-11-06T14:46:07Z crash | gately v0.6.5 (5302aa1) pid 7 =====",
		"panic: dial 203.0.113.9:443 for ha.myhome-secret.com: open /Users/alice/gately-data/x.json",
		"",
		"goroutine 812 [running]:",
		"golang.org/x/net/http2.(*serverConn).serve(0xc000123400, {0x1a2b3c0, 0xc0004e8000})",
		"\t/home/runner/go/pkg/mod/golang.org/x/net@v0.47.0/http2/server.go:952 +0x1d8",
		"github.com/quic-go/quic-go/http3.(*Server).handleRequest(...)",
		"\t/home/runner/go/pkg/mod/github.com/quic-go/quic-go@v0.64.0/http3/server.go:610",
		"goroutine 0 gp=0x1026562a0 m=0 mp=0x102656ec0 [idle]:",
		"runtime.kevent(0x4, 0x0, 0x0, 0x16f9f0848, 0x40, 0x0)",
		"\t/home/runner/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.0.linux-amd64/src/runtime/sys_darwin.go:488 +0x20 fp=0x16f9f0760 sp=0x16f9f0730 pc=0x1004771f0",
		"created by tailscale.com/net/netmon.(*Monitor).Start in goroutine 1",
		"\t/home/runner/go/pkg/mod/tailscale.com@v1.90.0/net/netmon/netmon.go:401 +0x12c",
	}, "\n")
	out := r.Stack(in)
	for _, keep := range []string{
		"golang.org/x/net/http2.(*serverConn).serve(0xc000123400, {0x1a2b3c0, 0xc0004e8000})",
		"/home/<user>/go/pkg/mod/golang.org/x/net@v0.47.0/http2/server.go:952 +0x1d8",
		"github.com/quic-go/quic-go/http3.(*Server).handleRequest(...)",
		"created by tailscale.com/net/netmon.(*Monitor).Start in goroutine 1",
		"goroutine 812 [running]:",
		"goroutine 0 gp=0x1026562a0 m=0 mp=0x102656ec0 [idle]:",
		"/home/<user>/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.0.linux-amd64/src/runtime/sys_darwin.go:488 +0x20 fp=0x16f9f0760 sp=0x16f9f0730 pc=0x1004771f0",
		"gately v0.6.5 (5302aa1) pid 7",
		"<config-dir>/x.json",
	} {
		if !strings.Contains(out, keep) {
			t.Errorf("应保留 %q:\n%s", keep, out)
		}
	}
	for _, leak := range []string{"203.0.113.9", "myhome-secret", "runner", "alice"} {
		if strings.Contains(out, leak) {
			t.Errorf("泄露了 %q:\n%s", leak, out)
		}
	}
}

// 主机名只按完整的词替换（不区分大小写，- 与 _ 视为分隔符）：主机名为 gate 时，gate.lan、"on gate:"、
// gate-way2、gate_x、GATE.lan 中的替换，gately、gates、2gate 中的不替换。
func TestHostnameReplacedAsWord(t *testing.T) {
	r := &Redactor{literals: []literal{{from: "gate", to: "<hostname>", word: true}}}
	cases := []struct{ in, want string }{
		{"gately v0.6.5.1 on gate", "gately v0.6.5.1 on <hostname>"},
		{"github.com/wangwanjie/gately/internal/app.(*App).Run", "github.com/wangwanjie/gately/internal/app.(*App).Run"},
		{"resolve gate.lan: gate-way2 gate_x", "resolve <hostname>.lan: <hostname>-way2 <hostname>_x"},
		{"GATE.lan Gate gates 2gate", "<hostname>.lan <hostname> gates 2gate"},
		{"compose gately-gate-1", "compose gately-<hostname>-1"},
		{"gate", "<hostname>"},
		{"(gate)gate", "(<hostname>)<hostname>"},
	}
	for _, c := range cases {
		if got := r.Text(c.in); got != c.want {
			t.Errorf("Text(%q) = %q，应为 %q", c.in, got, c.want)
		}
		if got := r.Stack(c.in); got != c.want {
			t.Errorf("Stack(%q) = %q，应为 %q", c.in, got, c.want)
		}
	}
}

// 带 - 的主机名在复合名中也会被替换，大小写不同时同样替换。
func TestHostnameWithDashReplaced(t *testing.T) {
	r := &Redactor{literals: []literal{{from: "DESKTOP-AB12", to: "<hostname>", word: true}}}
	cases := []struct{ in, want string }{
		{"lookup desktop-ab12.lan", "lookup <hostname>.lan"},
		{"backup to DESKTOP-AB12-backup", "backup to <hostname>-backup"},
		{"share desktop-ab12_data", "share <hostname>_data"},
		{"xdesktop-ab12", "xdesktop-ab12"},
	}
	for _, c := range cases {
		if got := r.Text(c.in); got != c.want {
			t.Errorf("Text(%q) = %q，应为 %q", c.in, got, c.want)
		}
	}
}

// 自由文本里各种写法的凭据都要去掉：请求头的全部内容、带前后缀的密钥名称、以空白分隔取值的命令行参数。
func TestTextRedactsCredentialForms(t *testing.T) {
	r := NewRedactor("")
	leaks := []string{
		// Authorization 的值是“方案 凭据”两段，Cookie 是多段
		"请求头 Authorization: Basic dXNlcjpodW50ZXIy",
		"Proxy-Authorization: Digest username=\"bob\", response=\"6629fae49393a05397450978507c4ef1\"",
		"curl -H 'Authorization: Basic dXNlcjpodW50ZXIy' https://x.example/",
		"Cookie: sid=s3ssion-value; theme=dark; token=tok-value-1",
		"Set-Cookie: gately_token=eyJhbGciOi.payload.sig; Path=/; HttpOnly",
		"认证失败 basic dXNlcjpodW50ZXIy",
		// 关键词前后带其他字符的名称
		"ET_NETWORK_SECRET=et-secret-value",
		"client_secret: cs-value-9",
		"X-Api-Key: xk-value-7",
		"TS_AUTHKEY=tskey-auth-kABC123",
		`{"networkSecret":"ns-value-5","accessKeyId":"AKIAIOSFODNN7EXAMPLE"}`,
		"private_key=pk-value-3",
		// 以空白分隔取值的命令行参数
		"启动参数 --auth-key tskey-auth-kDEF456 --hostname nas",
		"netbird up --setup-key 1B2C3D4E-setup-value",
		"frpc --token frp-token-value -c frpc.toml",
		"mysql --password hunter2-db",
		"命令 --api-key=ak-value-1 --secret sk-value-2",
		"ssh -key /root/.ssh/id_ed25519_private",
	}
	secrets := []string{
		"dXNlcjpodW50ZXIy", "6629fae49393a05397450978507c4ef1", "s3ssion-value", "tok-value-1", "eyJhbGciOi", "payload.sig",
		"et-secret-value", "cs-value-9", "xk-value-7", "tskey-auth-kABC123", "ns-value-5", "AKIAIOSFODNN7EXAMPLE", "pk-value-3",
		"tskey-auth-kDEF456", "1B2C3D4E-setup-value", "frp-token-value", "hunter2-db", "ak-value-1", "sk-value-2", "id_ed25519_private",
	}
	for _, in := range leaks {
		got := r.Text(in)
		for _, s := range secrets {
			if strings.Contains(got, s) {
				t.Errorf("Text(%q) = %q，仍含 %q", in, got, s)
			}
		}
	}
	// 不是凭据的内容保留，诊断信息不被无谓地抹掉
	keeps := []struct{ in, want string }{
		{"读取 tokens.json: permission denied", "读取 tokens.json: permission denied"},
		{"basic authentication failed", "basic authentication failed"},
		{"启动参数 --hostname nas --port 8080", "启动参数 --hostname nas --port 8080"},
		{"--keepalive 30 --no-tun", "--keepalive 30 --no-tun"},
		{"frpc --token frp-token-value -c frpc.toml", "frpc --token <redacted> -c frpc.toml"},
		{"password=hunter2 ok", "password=<redacted> ok"},
		{"--secret --verbose", "--secret --verbose"},
	}
	for _, c := range keeps {
		if got := r.Text(c.in); got != c.want {
			t.Errorf("Text(%q) = %q，期望 %q", c.in, got, c.want)
		}
	}
}

// 自定义服务器名称及其备份文件名标识被脱敏。
func TestRedactServerName(t *testing.T) {
	t.Cleanup(func() { servername.Set("") })
	servername.Set("Alice Home NAS")
	r := NewRedactor("")
	in := "通知标题 [Alice Home NAS]，备份 gately-backup-alice-home-nas-20260101-000000.zip"
	got := r.Text(in)
	if strings.Contains(got, "Alice") || strings.Contains(got, "alice-home-nas") {
		t.Fatalf("服务器名称未脱敏: %s", got)
	}
}

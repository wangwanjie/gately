// Package diag 生成可安全提交到 issue 的诊断包：对配置与日志做脱敏，只保留定位问题所需的结构信息。
//
// 脱敏策略以“默认移除”为原则：
//   - 配置文件只保留字段名、数字、布尔值和白名单内的枚举型字符串，其余字符串一律替换为 <redacted>；
//   - 地址类字段只保留端口与 IP 类别（私网、公网等），主机名、域名和具体 IP 均不保留；
//   - 日志与错误信息中的 IP、域名、邮箱、URL、密钥样式的长串、MAC 地址、用户目录均会被替换。
package diag

import (
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/wangwanjie/gately/internal/backup"
	"github.com/wangwanjie/gately/internal/servername"
)

// Redacted 是被移除内容的占位符。
const Redacted = "<redacted>"

// Redactor 对文本做脱敏。零值不可用，请使用 NewRedactor。
type Redactor struct {
	// literals 是需要原样替换的本机敏感字面量（配置目录、用户目录、主机名），按长度从长到短排列
	literals []literal
	// aliases 不为 nil 时同一个原值在本批次里用同一个代号（<ipv4:public#1>、<domain#2>），
	// 复制给别人的日志片段仍能看出哪几行是同一个访客或站点；见 WithAliases
	aliases map[string]map[string]int
}

// WithAliases 返回带代号表的脱敏器副本：同一个地址、域名、邮箱等在这个副本处理的全部文本里用同一个编号，
// 不同的值编号不同。代号只在本批次内有意义，不能反推出原值。
func (r *Redactor) WithAliases() *Redactor {
	return &Redactor{literals: r.literals, aliases: map[string]map[string]int{}}
}

// Alias 给占位符加上本批次内的编号，例如 <domain> 与原值 a.example.com 得到 <domain#1>；
// 没有代号表时原样返回占位符。kind 相同、原值相同的得到同一个编号。
func (r *Redactor) Alias(placeholder, orig string) string {
	if r.aliases == nil || !strings.HasSuffix(placeholder, ">") {
		return placeholder
	}
	kind := placeholder
	m := r.aliases[kind]
	if m == nil {
		m = map[string]int{}
		r.aliases[kind] = m
	}
	key := strings.ToLower(orig)
	n, ok := m[key]
	if !ok {
		n = len(m) + 1
		m[key] = n
	}
	return placeholder[:len(placeholder)-1] + "#" + strconv.Itoa(n) + ">"
}

type literal struct {
	from, to string
	// word 为 true 时只替换完整的词：主机名常是 gate、nas 这类短词，按子串替换会把 gately 改成 <hostname>ly，
	// 连堆栈里的包路径都被破坏；目录路径按子串替换即可
	word bool
}

// NewRedactor 创建脱敏器。configDir 与主机名、用户目录出现在文本中时会被替换为占位符。
func NewRedactor(configDir string) *Redactor {
	r := &Redactor{}
	add := func(from, to string, word bool) {
		from = strings.TrimSpace(from)
		// 过短的字面量（如 "/"、"a"）会误伤正常文本
		if len(from) < 3 {
			return
		}
		r.literals = append(r.literals, literal{from, to, word})
	}
	if configDir != "" {
		if abs, err := filepath.Abs(configDir); err == nil {
			add(abs, "<config-dir>", false)
		}
		add(configDir, "<config-dir>", false)
	}
	if home, err := os.UserHomeDir(); err == nil {
		add(home, "<home>", false)
	}
	if host, err := os.Hostname(); err == nil {
		add(host, "<hostname>", true)
	}
	// 自定义服务器名称常含个人或地点信息，并会出现在备份文件名（标识）与通知中
	if name := servername.Custom(); name != "" {
		add(name, "<server-name>", true)
		if label := backup.SanitizeLabel(name); label != "" && label != name {
			add(label, "<server-name>", true)
		}
	}
	// 长的先替换，避免短字面量破坏长字面量
	for i := 1; i < len(r.literals); i++ {
		for j := i; j > 0 && len(r.literals[j].from) > len(r.literals[j-1].from); j-- {
			r.literals[j], r.literals[j-1] = r.literals[j-1], r.literals[j]
		}
	}
	return r
}

var (
	reURL   = regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]{1,15})://[^\s"'<>]+`)
	reEmail = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	reMAC   = regexp.MustCompile(`(?i)\b(?:[0-9a-f]{2}[:-]){5}[0-9a-f]{2}\b`)
	// reKV 匹配“名称 分隔符 值”形式的密钥：名称是含有密钥关键词的标识符（client_secret、X-Api-Key、TS_AUTHKEY、
	// networkSecret 等，关键词前后可以有其他字符），分隔符为冒号或等号。名称后缀不含点号，tokens.json: … 这样的文件名不算
	reKV = regexp.MustCompile(`(?i)([A-Za-z0-9_.-]*(?:` + secretWords + `)[A-Za-z0-9_-]*)(["']?\s*[:=]\s*)("[^"]*"|'[^']*'|\S+)`)
	// reHeaderLine 匹配 Authorization、Cookie 一类请求头从值开始到行尾的全部内容：
	// Authorization 的值是“方案 凭据”两段，Cookie 是分号分隔的多段，只替换第一段会把后面的凭据留下
	reHeaderLine = regexp.MustCompile(`(?i)\b((?:proxy-)?authorization|(?:set-)?cookie)\b(\s*[:=]\s*)([^\s"'][^\r\n]*)`)
	// reFlag 匹配以空白分隔取值的命令行参数，例如 --auth-key tskey-…、--password hunter2；名称同样按关键词判断
	reFlag   = regexp.MustCompile(`(?i)(^|\s)(--?[a-z][a-z0-9_-]*)(\s+)([^\s-]\S*)`)
	reBearer = regexp.MustCompile(`(?i)\bbearer\s+\S+`)
	// reBasic 匹配 Basic、Digest 等认证方案后面的凭据（不在 Authorization 请求头里时，如日志中的片段）
	reBasic    = regexp.MustCompile(`(?i)\b(basic|digest|negotiate|ntlm)(\s+)([A-Za-z0-9+/._~-]{8,}={0,2})`)
	reIPv4     = regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}\b`)
	reIPv6     = regexp.MustCompile(`[0-9A-Fa-f:.]*:[0-9A-Fa-f:.]*:[0-9A-Fa-f:.]*(?:%[A-Za-z0-9]+)?`)
	reDomain   = regexp.MustCompile(`\b(?:[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?\.)+[A-Za-z]{2,24}\b`)
	reLongTok  = regexp.MustCompile(`\b[A-Za-z0-9_-]{32,}\b`)
	reUserPath = regexp.MustCompile(`(?i)(/Users/|/home/|[A-Za-z]:\\Users\\)[^/\\\s]+`)
)

// secretWords 是名称中表明“值是密钥”的关键词（正则片段）。
const secretWords = `password|passwd|pwd|passphrase|secret|token|api[-_]?key|access[-_]?key|auth[-_]?key|private[-_]?key|setup[-_]?key|consumer[-_]?key|authorization|cookie|credential|signature`

// reFlagName 判断命令行参数名是否表明其值是密钥；参数名里单独的 key 也算（--key、--ssh-key）。
var reFlagName = regexp.MustCompile(`(?i)` + secretWords + `|key`)

// credentialLike 判断认证方案后面的一段是否像凭据：含有数字、大写字母或 Base64 符号。
// 全小写的普通单词（basic authentication 里的 authentication）不算。
func credentialLike(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r == '+' || r == '/' || r == '='
	})
}

// fileExts 是常见文件扩展名，形如 main.go 的片段不应被当作域名。
var fileExts = map[string]bool{
	"go": true, "json": true, "yml": true, "yaml": true, "log": true, "conf": true, "txt": true, "zip": true,
	"pem": true, "crt": true, "key": true, "sh": true, "db": true, "sock": true, "toml": true, "ini": true,
	"html": true, "js": true, "css": true, "md": true, "enc": true, "tmp": true, "bak": true, "lock": true,
}

// publicDomains 是不会暴露用户信息的公共服务域名（含其子域），保留它们有助于判断是网络不通还是服务异常。
var publicDomains = []string{
	"github.com", "githubusercontent.com", "docker.io", "docker.com", "ghcr.io", "gcr.io",
	"letsencrypt.org", "zerossl.com", "google.com", "cloudflare.com", "aliyuncs.com", "dnspod.cn",
	"tencentcloudapi.com", "myhuaweicloud.com", "godaddy.com", "porkbun.com", "duckdns.org", "dynv6.com",
	// 各 DNS 服务商的接口域名，同样用于区分网络不通与服务异常
	"baidubce.com", "volcengineapi.com", "dns.la", "rainyun.com", "now.cn", "eranet.com", "tnet.hk",
	"vercel.com", "namesilo.com", "dynadot.com", "spaceship.dev", "name.com", "gcore.com", "cloudns.net",
	"desec.io", "edgeone.ai",
}

func isPublicDomain(d string) bool {
	d = strings.ToLower(d)
	for _, p := range publicDomains {
		if d == p || strings.HasSuffix(d, "."+p) {
			return true
		}
	}
	return false
}

// IPClass 返回 IP 的类别，用于在不暴露具体地址的前提下说明网络环境。
func IPClass(ip netip.Addr) string {
	ip = ip.Unmap()
	switch {
	case ip.IsUnspecified():
		return "unspecified"
	case ip.IsLoopback():
		return "loopback"
	case ip.IsPrivate():
		return "private"
	case ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast():
		return "linklocal"
	case ip.IsMulticast():
		return "multicast"
	case ip.Is4() && ip.As4()[0] == 100 && ip.As4()[1]&0xC0 == 64:
		// 100.64.0.0/10：运营商级 NAT 与 Tailscale
		return "cgnat"
	}
	return "public"
}

func ipPlaceholder(ip netip.Addr) string {
	family := "ipv6"
	if ip.Unmap().Is4() {
		family = "ipv4"
	}
	return "<" + family + ":" + IPClass(ip) + ">"
}

// Text 对自由文本（日志、错误信息）脱敏。
func (r *Redactor) Text(s string) string {
	if s == "" {
		return s
	}
	s = r.replaceLiterals(s)
	s = reUserPath.ReplaceAllString(s, "${1}<user>")
	s = reURL.ReplaceAllStringFunc(s, func(m string) string {
		scheme := m[:strings.Index(m, "://")]
		switch strings.ToLower(scheme) {
		case "unix", "file":
			// 本地套接字与文件路径没有网络隐私，保留以便判断 Docker 连接问题
			return m
		}
		return strings.ToLower(scheme) + "://<url>"
	})
	s = reEmail.ReplaceAllStringFunc(s, func(m string) string { return r.Alias("<email>", m) })
	s = reHeaderLine.ReplaceAllString(s, "${1}${2}"+Redacted)
	s = reBearer.ReplaceAllString(s, "Bearer "+Redacted)
	s = reBasic.ReplaceAllStringFunc(s, func(m string) string {
		sub := reBasic.FindStringSubmatch(m)
		if !credentialLike(sub[3]) {
			return m
		}
		return sub[1] + sub[2] + Redacted
	})
	s = reKV.ReplaceAllString(s, "${1}${2}"+Redacted)
	s = reFlag.ReplaceAllStringFunc(s, func(m string) string {
		sub := reFlag.FindStringSubmatch(m)
		if !reFlagName.MatchString(sub[2]) {
			return m
		}
		return sub[1] + sub[2] + sub[3] + Redacted
	})
	s = reMAC.ReplaceAllStringFunc(s, func(m string) string { return r.Alias("<mac>", m) })
	s = reIPv6.ReplaceAllStringFunc(s, func(m string) string {
		cand := m
		if i := strings.IndexByte(cand, '%'); i >= 0 {
			cand = cand[:i]
		}
		ip, err := netip.ParseAddr(cand)
		if err != nil || !ip.Is6() {
			return m
		}
		return r.Alias(ipPlaceholder(ip), ip.String())
	})
	s = reIPv4.ReplaceAllStringFunc(s, func(m string) string {
		ip, err := netip.ParseAddr(m)
		if err != nil {
			return m
		}
		return r.Alias(ipPlaceholder(ip), ip.String())
	})
	s = reDomain.ReplaceAllStringFunc(s, func(m string) string {
		dot := strings.LastIndexByte(m, '.')
		if fileExts[strings.ToLower(m[dot+1:])] || isPublicDomain(m) {
			return m
		}
		return r.Alias("<domain>", m)
	})
	s = reLongTok.ReplaceAllString(s, "<secret>")
	return s
}

// reStackFile 匹配 Go 堆栈中的源码位置行，例如 "\t/build/internal/app/app.go:123 +0x1a"；
// 收到 SIGQUIT 等信号或 GOTRACEBACK=crash 时行尾还带 "fp=0x… sp=0x… pc=0x…"。
var reStackFile = regexp.MustCompile(`^\t\S+\.(?:go|s):\d+(?: \+0x[0-9a-f]+)?(?: fp=0x[0-9a-f]+ sp=0x[0-9a-f]+ pc=0x[0-9a-f]+)?$`)

// reStackGoroutine 匹配堆栈中的协程标题行，例如 "goroutine 12 [running]:"。
var reStackGoroutine = regexp.MustCompile(`^goroutine \d+ (?:gp=\S+ m=\S+ (?:mp=\S+ )?)?\[[^\]]*\]:$`)

// Stack 对含 Go 崩溃堆栈的文本脱敏。堆栈中的函数名与源码路径（如 golang.org/x/net/http2.(*serverConn).serve）
// 形似域名，按自由文本处理会被替换成 <domain> 而无法定位，因此堆栈行只替换配置目录与用户目录；
// panic 信息等其余行可能带有地址、域名等访客数据，按 Text 完整脱敏。
func (r *Redactor) Stack(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		frame := reStackFile.MatchString(line) || reStackGoroutine.MatchString(line) ||
			// 函数行紧跟着源码位置行；"created by" 行同样后接源码位置
			(i+1 < len(lines) && reStackFile.MatchString(lines[i+1]) && !strings.HasPrefix(line, "\t"))
		if frame {
			lines[i] = r.paths(line)
			continue
		}
		lines[i] = r.Text(line)
	}
	return strings.Join(lines, "\n")
}

// replaceLiterals 替换本机敏感字面量。
func (r *Redactor) replaceLiterals(s string) string {
	for _, l := range r.literals {
		if l.word {
			s = replaceWord(s, l.from, l.to)
		} else {
			s = strings.ReplaceAll(s, l.from, l.to)
		}
	}
	return s
}

// isWordByte 判断字节是否属于同一个词（字母与数字）。- 与 _ 视为分隔符：主机名为 nas 时，
// nas-backup、gate_nas 这类复合名中的主机名同样会被替换，宁可多替换也不漏掉。
func isWordByte(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// asciiLower 只把 ASCII 大写字母转为小写，保持字节长度不变，便于按下标回到原文切片。
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// replaceWord 只替换前后都不是词字符的 from（不区分大小写），例如主机名 gate 会替换 gate.lan、GATE-2 中的 gate，
// 不替换 gately 中的；主机名 DESKTOP-AB12 在日志中写成 desktop-ab12.lan 时同样替换。
func replaceWord(s, from, to string) string {
	var sb strings.Builder
	low, lowFrom := asciiLower(s), asciiLower(from)
	for {
		i := strings.Index(low, lowFrom)
		if i < 0 {
			sb.WriteString(s)
			return sb.String()
		}
		end := i + len(lowFrom)
		if (i == 0 || !isWordByte(s[i-1])) && (end == len(s) || !isWordByte(s[end])) {
			sb.WriteString(s[:i])
			sb.WriteString(to)
		} else {
			sb.WriteString(s[:end])
		}
		s, low = s[end:], low[end:]
	}
}

// paths 只替换本机敏感字面量与用户目录。
func (r *Redactor) paths(s string) string {
	s = r.replaceLiterals(s)
	return reUserPath.ReplaceAllString(s, "${1}<user>")
}

var reNumList = regexp.MustCompile(`^[0-9,\-: ]+$`)

// Addr 对地址类字段脱敏：保留协议前缀与端口，主机替换为 IP 类别或 <host>，丢弃路径、查询串与账号信息。
func (r *Redactor) Addr(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || reNumList.MatchString(s) {
		return s
	}
	scheme := ""
	if i := strings.Index(s, "://"); i > 0 && i <= 10 {
		scheme, s = s[:i+3], s[i+3:]
	}
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndexByte(s, '@'); i >= 0 {
		s = s[i+1:]
	}
	host, port := s, ""
	if h, p, err := net.SplitHostPort(s); err == nil {
		host, port = h, ":"+p
	}
	host = strings.Trim(host, "[]")
	if i := strings.IndexByte(host, '%'); i >= 0 {
		host = host[:i]
	}
	switch {
	case host == "":
		return scheme + port
	default:
		if ip, err := netip.ParseAddr(host); err == nil {
			return scheme + ipPlaceholder(ip) + port
		}
		return scheme + "<host>" + port
	}
}

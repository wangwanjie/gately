package protoroute

import (
	"bytes"
	"errors"
	"io"
	"net"
	"strings"
	"time"
)

// 分流路由可识别的协议。识别只看客户端最先发送的数据，不解密、不终止任何协议。
const (
	// ProtoTLS 按 ClientHello 中的 SNI 与 ALPN 分流，旧配置中协议为空的路由也按 TLS 处理
	ProtoTLS = "tls"
	// ProtoHTTP 为明文 HTTP/1.x 与 HTTP/2 明文直连（h2c prior knowledge），按 Host 头分流
	ProtoHTTP = "http"
	// ProtoSSH 客户端连接后先发送 "SSH-" 开头的版本标识
	ProtoSSH = "ssh"
	// ProtoRDP 为远程桌面，首包是 TPKT 头加 X.224 连接请求
	ProtoRDP = "rdp"
	// ProtoSOCKS 包括 SOCKS4/4a 与 SOCKS5
	ProtoSOCKS = "socks"
	// ProtoOpenVPN 为 TCP 模式的 OpenVPN，首包是客户端硬重置请求
	ProtoOpenVPN = "openvpn"
	// ProtoXMPP 客户端先发送 XML 声明或 stream 开始标签
	ProtoXMPP = "xmpp"
	// ProtoMQTT 首包是 CONNECT 报文
	ProtoMQTT = "mqtt"
	// ProtoPostgres 首包是启动消息、SSLRequest 或 GSSENCRequest
	ProtoPostgres = "postgresql"
	// ProtoRTSP 为摄像头、流媒体常用的 RTSP，请求行版本为 RTSP/x
	ProtoRTSP = "rtsp"
	// ProtoSIP 为 TCP 上的 SIP 信令，请求行版本为 SIP/2.0
	ProtoSIP = "sip"
	// ProtoMinecraft 为 Minecraft Java 版，按握手包中的服务器地址分流
	ProtoMinecraft = "minecraft"
	// ProtoRedis 为以 RESP 数组发送命令的 Redis 客户端
	ProtoRedis = "redis"
	// ProtoAMQP 为 AMQP 0-9-1（RabbitMQ）与 AMQP 1.0
	ProtoAMQP = "amqp"
	// ProtoSMB 为直接走 TCP 的 SMB1/2/3
	ProtoSMB = "smb"
	// ProtoGit 为 git:// 协议（git daemon）
	ProtoGit = "git"
	// ProtoBitTorrent 为未加密的 BitTorrent 对等连接
	ProtoBitTorrent = "bittorrent"
	// ProtoADB 为 adb connect 使用的 Android 调试桥
	ProtoADB = "adb"
	// ProtoIRC 为明文 IRC 客户端
	ProtoIRC = "irc"
	// ProtoSPA 为经 TCP 发来的端口敲门报文（fwknop 客户端 -P tcp），交给端口敲门模块认证，不转发
	ProtoSPA = "spa"
	// ProtoTimeout 表示客户端在识别超时内没有发送任何数据，用于 VNC、MySQL、FTP、SMTP 等由服务端先发送数据的协议
	ProtoTimeout = "timeout"
)

// routeProtocols 是路由可以选择的协议。
var routeProtocols = map[string]bool{
	ProtoTLS: true, ProtoHTTP: true, ProtoSSH: true, ProtoRDP: true, ProtoSOCKS: true,
	ProtoOpenVPN: true, ProtoXMPP: true, ProtoMQTT: true, ProtoPostgres: true,
	ProtoRTSP: true, ProtoSIP: true, ProtoMinecraft: true, ProtoRedis: true, ProtoAMQP: true,
	ProtoSMB: true, ProtoGit: true, ProtoBitTorrent: true, ProtoADB: true, ProtoIRC: true,
	ProtoSPA: true, ProtoTimeout: true,
}

// protocolUsesDomains 判断该协议的路由是否按域名匹配：TLS 看 SNI，HTTP 看 Host，Minecraft 看握手包中的服务器地址。
func protocolUsesDomains(p string) bool {
	return p == ProtoTLS || p == ProtoHTTP || p == ProtoMinecraft
}

// defaultSniffTimeout 是规则未设置识别超时时的默认值：等待客户端发来可识别数据（包括完整 ClientHello）的时长，
// 与 haproxy 常用的 inspect-delay 5s 一致；测试中会调小
var defaultSniffTimeout = 5 * time.Second

const (
	// maxSniffSize 是识别协议阶段最多预读的字节数：请求行最长 8 KB，其余协议的特征都在开头几 KB 内
	maxSniffSize = 16 * 1024
	// maxHTTPHeaderSize 是为取得 Host 头最多预读的请求头长度
	maxHTTPHeaderSize = 32 * 1024
	// sniffReadChunk 是每次从连接读取的缓冲区大小
	sniffReadChunk = 4096
)

// sniffResult 是识别结果与分流依据。
type sniffResult struct {
	// Proto 为识别出的协议，空表示无法识别
	Proto string
	// Host 为 TLS 的 SNI、HTTP 的 Host 或 Minecraft 的服务器地址（已转小写、去掉端口与末尾的点），其他协议为空
	Host string
	// ALPN 为 TLS 客户端声明的应用层协议列表，按客户端的偏好排序
	ALPN []string
	// Headers 为 HTTP 请求头中路由用到的那几个（键为小写名称，值为各次出现的内容，已限长），其余请求头不保留
	Headers map[string][]string
}

// probeResult 是单个协议特征检查的结果。
type probeResult int

const (
	// probeNo 表示数据不是该协议
	probeNo probeResult = iota
	// probeMore 表示已有数据与该协议一致，但还需要更多数据才能确定
	probeMore
	// probeYes 表示确定是该协议
	probeYes
)

type probe struct {
	proto string
	check func([]byte) probeResult
}

// probes 是按顺序检查的协议特征。各协议的特征互不重叠，顺序只影响检查开销。
var probes = []probe{
	{ProtoTLS, probeTLS},
	{ProtoHTTP, probeHTTP},
	{ProtoSSH, probeSSH},
	{ProtoRDP, probeRDP},
	{ProtoSOCKS, probeSOCKS},
	{ProtoOpenVPN, probeOpenVPN},
	{ProtoXMPP, probeXMPP},
	{ProtoMQTT, probeMQTT},
	{ProtoPostgres, probePostgres},
	{ProtoRTSP, probeRTSP},
	{ProtoSIP, probeSIP},
	{ProtoMinecraft, probeMinecraft},
	{ProtoRedis, probeRedis},
	{ProtoAMQP, probeAMQP},
	{ProtoSMB, probeSMB},
	{ProtoGit, probeGit},
	{ProtoBitTorrent, probeBitTorrent},
	{ProtoADB, probeADB},
	{ProtoIRC, probeIRC},
}

// detectProtocol 根据已收到的数据识别协议。done 为 false 时需要继续读取；done 为 true 且 proto 为空表示无法识别。
func detectProtocol(b []byte) (proto string, done bool) {
	return detect(b, false)
}

// detect 识别协议；spa 为 true 时还识别端口敲门报文。敲门报文只是一串 base64 字符，
// 只有规则中有敲门路由时才检查，避免没有敲门路由的规则为等待更多字符而推迟判断其他无法识别的数据。
func detect(b []byte, spa bool) (proto string, done bool) {
	if len(b) == 0 {
		return "", false
	}
	more := false
	for _, p := range probes {
		switch p.check(b) {
		case probeYes:
			return p.proto, true
		case probeMore:
			more = true
		}
	}
	if spa {
		switch probeSPA(b) {
		case probeYes:
			return ProtoSPA, true
		case probeMore:
			more = true
		}
	}
	return "", !more
}

// spaPrefix 为判定敲门报文需要的 base64 字符数：fwknop 报文至少约 180 个字符，全部是 base64 字符（不含 "="）。
// 其他协议的开头几十个字节内都有空格、换行、"-" 或二进制字节，不会与之重叠
const spaPrefix = 64

// probeSPA 检查开头 spaPrefix 个字节是否全是 base64 字符。只看固定长度的前缀，结果不随后续数据改变。
func probeSPA(b []byte) probeResult {
	n := min(len(b), spaPrefix)
	for _, c := range b[:n] {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '+' || c == '/') {
			return probeNo
		}
	}
	if n < spaPrefix {
		return probeMore
	}
	return probeYes
}

// hasPrefixPartial 检查 b 与 prefix 在较短的长度内是否一致，返回 probeYes（b 已包含完整前缀）、probeMore 或 probeNo。
func hasPrefixPartial(b []byte, prefix string) probeResult {
	n := min(len(b), len(prefix))
	if string(b[:n]) != prefix[:n] {
		return probeNo
	}
	if n == len(prefix) {
		return probeYes
	}
	return probeMore
}

// sniffer 从连接中预读数据，记录已读出的全部字节。
type sniffer struct {
	conn net.Conn
	buf  []byte
	// tmp 是每次读取用的临时缓冲区，整个识别过程只分配一次（慢速客户端逐字节发送时不会每次读取都分配）
	tmp []byte
}

// fill 从连接再读一次数据追加到缓冲区。
func (s *sniffer) fill() error {
	if s.tmp == nil {
		s.tmp = make([]byte, sniffReadChunk)
	}
	n, err := s.conn.Read(s.tmp)
	s.buf = append(s.buf, s.tmp[:n]...)
	if n > 0 {
		return nil
	}
	if err == nil {
		err = io.ErrNoProgress
	}
	return err
}

// isTimeout 判断读取错误是否为读超时。
func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

// errClientGone 表示客户端在识别完成前断开或出错，连接应直接关闭。
var errClientGone = errors.New("客户端在识别完成前断开")

// sniffConn 预读客户端最初发送的数据，识别协议并取出分流依据（SNI、ALPN、Host）。
// 返回的 raw 为已从连接读出的全部字节，转发时必须原样先写给目标。
// 超时未收到任何数据时 Proto 为 ProtoTimeout；收到了数据但无法识别时 Proto 为空。
// 客户端在识别完成前断开时返回 errClientGone。
func sniffConn(conn net.Conn, timeout time.Duration) (raw []byte, res sniffResult, err error) {
	return sniffConnWith(conn, timeout, false)
}

// sniffConnWith 同 sniffConn，spa 为 true 时还识别端口敲门报文（见 detect）。
func sniffConnWith(conn net.Conn, timeout time.Duration, spa bool) (raw []byte, res sniffResult, err error) {
	return sniffConnHeaders(conn, timeout, spa, nil)
}

// sniffConnHeaders 同 sniffConnWith，want 非空时 HTTP 请求要读完整个请求头，并保留这些请求头（小写名称）供路由匹配；
// want 为空时只读到 Host 为止。
func sniffConnHeaders(conn net.Conn, timeout time.Duration, spa bool, want map[string]struct{}) (raw []byte, res sniffResult, err error) {
	s := &sniffer{conn: conn}
	_ = conn.SetReadDeadline(time.Now().Add(timeout))
	defer func() {
		_ = conn.SetReadDeadline(time.Time{})
	}()

	for {
		proto, done := detect(s.buf, spa)
		if done {
			res.Proto = proto
			break
		}
		if len(s.buf) >= maxSniffSize {
			// 各协议的特征都在开头很短的范围内，读到这里仍未确定的按无法识别处理
			return s.buf, res, nil
		}
		if err := s.fill(); err != nil {
			switch {
			case isTimeout(err) && len(s.buf) == 0:
				res.Proto = ProtoTimeout
				return s.buf, res, nil
			case isTimeout(err), errors.Is(err, io.EOF) && len(s.buf) > 0:
				// 收到了一部分数据后超时，或客户端发完数据后半关闭，按无法识别交给默认目标
				return s.buf, res, nil
			}
			return s.buf, res, errClientGone
		}
	}

	switch res.Proto {
	case ProtoTLS:
		err = s.readClientHello(&res)
	case ProtoHTTP:
		if len(want) > 0 {
			s.readHTTPHead(&res, want)
		} else {
			s.readHTTPHost(&res)
		}
	case ProtoMinecraft:
		// 识别时已要求整个握手包到齐，地址直接从缓冲区取
		res.Host, _ = parseMinecraftHandshake(s.buf)
	}
	return s.buf, res, err
}

// readClientHello 读完整个 ClientHello 并取出 SNI 与 ALPN。
// 与 haproxy 的 inspect-delay + req_ssl_sni 行为一致：超时或无法解析时按没有 SNI 的 TLS 连接分流，客户端断开时放弃连接。
func (s *sniffer) readClientHello(res *sniffResult) error {
	br := bytes.NewReader(s.buf)
	raw, hello, err := peekClientHello(io.MultiReader(br, s.conn))
	// raw 是 ClientHello 解析过程中读出的字节，缓冲区里剩余未用到的部分（例如紧随其后的早期数据）接在后面
	s.buf = append(raw, s.buf[len(s.buf)-br.Len():]...)
	if err != nil {
		var ne net.Error
		if errors.As(err, &ne) && !ne.Timeout() || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return errClientGone
		}
		return nil
	}
	res.Host = hello.ServerName
	res.ALPN = hello.ALPN
	return nil
}

// readHTTPHost 继续读取请求头直到取得 Host。超时、请求头过长或客户端半关闭时按没有 Host 处理。
func (s *sniffer) readHTTPHost(res *sniffResult) {
	var p headParser
	for {
		p.feed(s.buf, nil, true)
		if p.done {
			res.Host = p.host
			return
		}
		if len(s.buf) >= maxHTTPHeaderSize {
			return
		}
		if err := s.fill(); err != nil {
			return
		}
	}
}

const (
	// maxHeaderValueKept 是每个请求头值保留的最大长度，超出部分截断：匹配条件的值最长 128，足以判断前缀与包含关系
	maxHeaderValueKept = 256
	// maxHeaderValuesPerName 是同名请求头最多保留的出现次数
	maxHeaderValuesPerName = 4
	// maxWantHeaderName 是路由条件中请求头名称的最大长度（与配置校验一致），更长的名称不可能被使用
	maxWantHeaderName = 64
)

// readHTTPHead 继续读取请求头直到结尾，取出 Host 与 want 中的请求头。
// 超时、请求头过长或客户端半关闭时使用已读到的部分，缺失的请求头视为不存在。
// 解析是增量的：每次读到新数据只解析新增的完整行，慢速客户端逐行或逐字节发送时总开销与请求头长度成线性关系。
func (s *sniffer) readHTTPHead(res *sniffResult, want map[string]struct{}) {
	var p headParser
	for {
		p.feed(s.buf, want, false)
		res.Host, res.Headers = p.host, p.hdrs
		if p.done || len(s.buf) >= maxHTTPHeaderSize {
			return
		}
		if err := s.fill(); err != nil {
			return
		}
	}
}

// headParser 增量解析 HTTP/1 请求头：记住已解析到的位置，每次只处理新到达的完整行。
type headParser struct {
	off      int  // 下一次从缓冲区的这个位置开始解析
	lineSeen bool // 已跳过请求行
	hostSeen bool
	done     bool
	host     string
	hdrs     map[string][]string
}

// feed 解析 b 中 off 之后新增的完整行。b 必须是上一次传入内容的追加（前缀不变）。
// hostOnly 为 true 时读到 Host 即结束（只按 Host 分流的规则）。
func (p *headParser) feed(b []byte, want map[string]struct{}, hostOnly bool) {
	if p.done {
		return
	}
	if p.off == 0 && bytes.HasPrefix(b, []byte("PRI ")) {
		// HTTP/2 明文直连（PRI 前言）没有 HTTP/1 请求头
		p.done = true
		return
	}
	var lower [maxWantHeaderName]byte
	for {
		i := bytes.IndexByte(b[p.off:], '\n')
		if i < 0 {
			return
		}
		line := b[p.off : p.off+i]
		p.off += i + 1
		if !p.lineSeen {
			p.lineSeen = true
			continue
		}
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		if len(line) == 0 {
			// 空行是请求头结尾
			p.done = true
			return
		}
		if line[0] == ' ' || line[0] == '\t' {
			// 折叠续行忽略
			continue
		}
		c := bytes.IndexByte(line, ':')
		if c < 0 {
			continue
		}
		name := bytes.TrimSpace(line[:c])
		if bytes.EqualFold(name, []byte("host")) {
			if !p.hostSeen {
				p.host = normalizeHost(string(line[c+1:]))
				p.hostSeen = true
			}
			if hostOnly {
				p.done = true
				return
			}
			continue
		}
		if hostOnly || len(want) == 0 || len(name) > maxWantHeaderName {
			continue
		}
		// 在栈上转小写后查表，m[string(bytes)] 不分配内存
		n := copy(lower[:], name)
		for j := 0; j < n; j++ {
			if ch := lower[j]; ch >= 'A' && ch <= 'Z' {
				lower[j] = ch + ('a' - 'A')
			}
		}
		if _, ok := want[string(lower[:n])]; !ok {
			continue
		}
		key := string(lower[:n])
		if p.hdrs == nil {
			p.hdrs = map[string][]string{}
		}
		if len(p.hdrs[key]) >= maxHeaderValuesPerName {
			continue
		}
		value := bytes.TrimSpace(line[c+1:])
		if len(value) > maxHeaderValueKept {
			value = value[:maxHeaderValueKept]
		}
		p.hdrs[key] = append(p.hdrs[key], string(value))
	}
}

// httpHead 从已收到的请求头中取出 Host 与 want 中的请求头，请求头不完整时 done 为 false，返回已解析到的部分。
// 只处理以换行结束的完整行；以空白开头的折叠续行忽略。HTTP/2 明文直连（PRI 前言）没有 HTTP/1 请求头，直接返回空。
func httpHead(b []byte, want map[string]struct{}) (host string, hdrs map[string][]string, done bool) {
	var p headParser
	p.feed(b, want, false)
	return p.host, p.hdrs, p.done
}

// httpHost 从已收到的请求头中查找 Host。done 为 false 表示还没有读到 Host 行或请求头结尾。
// HTTP/2 明文直连（PRI 前言）没有 Host 头，直接返回空。
func httpHost(b []byte) (host string, done bool) {
	var p headParser
	p.feed(b, nil, true)
	return p.host, p.done
}

// normalizeHost 去掉 Host 中的端口，统一为小写并去掉末尾的点。
func normalizeHost(v string) string {
	v = strings.TrimSpace(v)
	if h, _, err := net.SplitHostPort(v); err == nil {
		v = h
	}
	return normalizeSNI(strings.Trim(v, "[]"))
}

// Package syslogfwd 把运行日志转发到 syslog 服务器（rsyslog、syslog-ng、NAS 日志中心等），支持 UDP 与 TCP。
//
// 写日志的协程只把拼好的一行放进内存队列，由后台协程发送；服务器不可用时队列有上限，不会拖慢业务或无限占用内存。
package syslogfwd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wangwanjie/gately/internal/i18n"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/servername"
)

// 传输协议与消息格式
const (
	ProtocolUDP   = "udp"
	ProtocolTCP   = "tcp"
	FormatRFC5424 = "rfc5424"
	FormatRFC3164 = "rfc3164"

	defaultPort     = 514
	defaultFacility = "local0"
	// maxServerLen 限制服务器地址长度：域名最长 253，另加端口
	maxServerLen = 262
)

// 发送参数
const (
	// maxPending 限制尚未发送的数据，服务器长时间不可用时丢弃新日志
	maxPending = 1 << 20
	// lineOverhead 为每条消息在队列里的额外内存估算（切片头与分配对齐）
	lineOverhead = 48
	dialTimeout  = 5 * time.Second
	writeTimeout = 5 * time.Second
	// udpRedial 为 UDP 重新解析域名的间隔：UDP 没有连接断开的信号，域名换了地址后靠它切换
	udpRedial = 5 * time.Minute
	// reportInterval 为发送失败写入系统日志的最短间隔。这条日志本身也会被转发，间隔避免反复失败时自我触发
	reportInterval = 10 * time.Minute
)

// 重连等待时间，测试中缩短
var (
	backoffMin = time.Second
	backoffMax = 30 * time.Second
)

// Config 是 syslog 转发的设置。
type Config struct {
	Enabled bool `json:"enabled"`
	// Server 为服务器地址：主机名或 IP，可带端口，缺省 514
	Server string `json:"server"`
	// Protocol 为 udp 或 tcp，默认 udp
	Protocol string `json:"protocol"`
	// Format 为 rfc5424 或 rfc3164，默认 rfc5424
	Format string `json:"format"`
	// Facility 为 user、daemon 或 local0~local7，默认 local0
	Facility string `json:"facility"`
	// Level 为转发的最低级别，为空时转发全部已记录的日志
	Level string `json:"level"`
}

// Normalize 去空白并补上默认值。
func (c *Config) Normalize() {
	c.Server = strings.TrimSpace(c.Server)
	c.Protocol = strings.ToLower(strings.TrimSpace(c.Protocol))
	c.Format = strings.ToLower(strings.TrimSpace(c.Format))
	c.Facility = strings.ToLower(strings.TrimSpace(c.Facility))
	c.Level = strings.ToLower(strings.TrimSpace(c.Level))
	if c.Protocol == "" {
		c.Protocol = ProtocolUDP
	}
	if c.Format == "" {
		c.Format = FormatRFC5424
	}
	if c.Facility == "" {
		c.Facility = defaultFacility
	}
}

// Validate 校验已规范化的设置。
func (c *Config) Validate() error {
	if c.Server == "" {
		if c.Enabled {
			return errors.New("请填写 syslog 服务器地址")
		}
	} else if _, err := c.address(); err != nil {
		return err
	}
	if c.Protocol != ProtocolUDP && c.Protocol != ProtocolTCP {
		return errors.New("syslog 传输协议无效，可选 udp、tcp")
	}
	if c.Format != FormatRFC5424 && c.Format != FormatRFC3164 {
		return errors.New("syslog 消息格式无效，可选 rfc5424、rfc3164")
	}
	if _, ok := facilities[c.Facility]; !ok {
		return errors.New("syslog 设施无效，可选 user、daemon、local0~local7")
	}
	if c.Level != "" && !logbuf.ValidLevel(c.Level) {
		return errors.New("syslog 转发级别无效，可选 debug、info、warn、error")
	}
	return nil
}

// address 返回带端口的服务器地址。支持 host、host:port、IPv6 地址（带不带方括号均可）与 [IPv6]:port。
func (c *Config) address() (string, error) {
	bad := errors.New("syslog 服务器地址无效，应为主机名或 IP，可带端口，例如 192.168.1.10:514")
	s := c.Server
	host, port := s, strconv.Itoa(defaultPort)
	if net.ParseIP(s) == nil {
		if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
			host = s[1 : len(s)-1]
		} else if strings.Contains(s, ":") {
			var err error
			if host, port, err = net.SplitHostPort(s); err != nil {
				return "", bad
			}
		}
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 || host == "" || len(s) > maxServerLen {
		return "", bad
	}
	if strings.ContainsFunc(host, func(r rune) bool { return r <= 0x20 || r == 0x7f || strings.ContainsRune("/?#@[]", r) }) {
		return "", bad
	}
	return net.JoinHostPort(host, port), nil
}

// Status 是转发的运行状态。
type Status struct {
	Enabled bool   `json:"enabled"`
	Server  string `json:"server"`
	// Protocol 为 udp 时 Sent 只表示已发出，无法确认服务器是否收到
	Protocol string `json:"protocol"`
	Sent     uint64 `json:"sent"`
	Pending  int    `json:"pending"`
	// Dropped 为服务器不可用、积压超过上限后丢弃的条数
	Dropped uint64     `json:"dropped"`
	LastAt  *time.Time `json:"lastAt,omitempty"`
	// Error 为最近一次失败的原因，之后成功发送过也保留，由 ErrorAt 与 LastAt 判断先后
	Error   string     `json:"error,omitempty"`
	ErrorAt *time.Time `json:"errorAt,omitempty"`
}

// Forwarder 管理转发的启停。零值不可用，用 New 创建。
type Forwarder struct {
	// report 在发送失败时被调用（有最短间隔），不持有任何锁
	report func(server string, err error)
	cur    atomic.Pointer[sender]
	mu     sync.Mutex
}

// New 创建转发器，未调用 Configure 前不转发。
func New(report func(server string, err error)) *Forwarder {
	return &Forwarder{report: report}
}

// Configure 应用设置，返回是否处于开启状态。设置没有变化时保持现有连接与积压；
// 变化时旧的发送协程把积压发完（限时）后退出。
func (f *Forwarder) Configure(cfg Config) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	old := f.cur.Load()
	if old != nil && old.cfg == cfg {
		return true
	}
	var next *sender
	if cfg.Enabled {
		// 手工改坏的配置文件不影响启动，按未开启处理
		if addr, err := cfg.address(); err == nil && cfg.Validate() == nil {
			next = newSender(cfg, addr, f.report)
		}
	}
	f.cur.Store(next)
	if old != nil {
		go old.close(2 * time.Second)
	}
	return next != nil
}

// Wants 判断该级别的日志当前是否需要转发，调用方据此省去翻译的开销。
func (f *Forwarder) Wants(level string) bool {
	s := f.cur.Load()
	return s != nil && (s.cfg.Level == "" || severity(level) <= severity(s.cfg.Level))
}

// Send 把一条日志放进发送队列，不会阻塞。
func (f *Forwarder) Send(r *Record) {
	if s := f.cur.Load(); s != nil && f.Wants(r.Level) {
		s.enqueue(formatLine(&s.cfg, *s.host.Load(), s.pid, r))
	}
}

// Close 等积压发完后停止转发，最多等 wait。可在 nil 上调用。
func (f *Forwarder) Close(wait time.Duration) {
	if f == nil {
		return
	}
	f.mu.Lock()
	s := f.cur.Swap(nil)
	f.mu.Unlock()
	if s != nil {
		s.close(wait)
	}
}

// Status 返回当前状态，未开启时只有零值。
func (f *Forwarder) Status() Status {
	s := f.cur.Load()
	if s == nil {
		return Status{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.st
	st.Enabled, st.Server, st.Protocol, st.Pending = true, s.addr, s.cfg.Protocol, len(s.queue)
	return st
}

// sender 是一份设置对应的发送队列与后台协程。
type sender struct {
	cfg    Config
	addr   string
	pid    int
	host   atomic.Pointer[string]
	report func(string, error)

	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
	wake   chan struct{}
	// stop 在要求停止时关闭，用于打断重连等待
	stop chan struct{}

	mu      sync.Mutex
	queue   [][]byte
	bytes   int
	closing bool
	st      Status
	// lost 为上次补发说明之后丢弃的条数
	lost       int
	reportedAt time.Time
}

func newSender(cfg Config, addr string, report func(string, error)) *sender {
	s := &sender{cfg: cfg, addr: addr, pid: os.Getpid(), report: report, done: make(chan struct{}), wake: make(chan struct{}, 1), stop: make(chan struct{})}
	s.refreshHost()
	s.ctx, s.cancel = context.WithCancel(context.Background())
	go s.run()
	return s
}

// refreshHost 更新消息头里的主机名：优先用服务器名称，含非 ASCII 字符（消息头不允许）时用系统主机名。
func (s *sender) refreshHost() {
	h := servername.Get()
	if token(h, maxHostname) != h {
		h = token(servername.Hostname(), maxHostname)
	}
	s.host.Store(&h)
}

func (s *sender) enqueue(line []byte) {
	s.mu.Lock()
	if s.closing {
		s.mu.Unlock()
		return
	}
	n := len(line) + lineOverhead
	if s.bytes+n > maxPending {
		s.lost++
		s.st.Dropped++
		s.mu.Unlock()
		return
	}
	s.queue = append(s.queue, line)
	s.bytes += n
	s.mu.Unlock()
	s.kick()
}

func (s *sender) kick() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// next 返回队首的消息（不移除），没有时等待；要求停止且已发完时返回 nil。
func (s *sender) next() []byte {
	for {
		s.mu.Lock()
		if len(s.queue) > 0 {
			line := s.queue[0]
			s.mu.Unlock()
			return line
		}
		closing := s.closing
		s.mu.Unlock()
		if closing {
			return nil
		}
		select {
		case <-s.wake:
		case <-s.ctx.Done():
			return nil
		}
	}
}

// sent 移除已发出的队首消息；队列清空且之前丢弃过日志时补一条说明。
func (s *sender) sent() {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bytes -= len(s.queue[0]) + lineOverhead
	s.queue[0] = nil
	s.queue = s.queue[1:]
	s.st.Sent++
	s.st.LastAt = &now
	if len(s.queue) > 0 {
		return
	}
	s.queue = nil
	if s.lost > 0 {
		line := formatLine(&s.cfg, *s.host.Load(), s.pid, &Record{Time: now, Level: logbuf.LevelWarn, Module: "system",
			Message: i18n.Tr(i18n.ServerLang(), fmt.Sprintf("syslog 服务器不可用期间有 %d 条日志没有转发", s.lost))})
		s.lost = 0
		s.queue = append(s.queue, line)
		s.bytes += len(line) + lineOverhead
	}
}

// fail 记录一次失败，并按最短间隔上报。
func (s *sender) fail(err error) {
	now := time.Now()
	s.mu.Lock()
	s.st.Error, s.st.ErrorAt = err.Error(), &now
	report := s.report != nil && !s.closing && (s.reportedAt.IsZero() || now.Sub(s.reportedAt) >= reportInterval)
	if report {
		s.reportedAt = now
	}
	s.mu.Unlock()
	if report {
		s.report(s.addr, err)
	}
}

func (s *sender) isClosing() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closing
}

// dial 建立连接，并用一个协程监视它：TCP 对端关闭、UDP 收到端口不可达时关闭连接，下次写入即可发现并重连，
// 否则断开后的第一条日志会写进已失效的连接而丢失。
func (s *sender) dial() (net.Conn, error) {
	conn, err := (&net.Dialer{Timeout: dialTimeout}).DialContext(s.ctx, s.cfg.Protocol, s.addr)
	if err != nil {
		return nil, err
	}
	s.refreshHost()
	// 关闭超时后立即断开，不等服务器慢慢读完或写超时
	stop := context.AfterFunc(s.ctx, func() { _ = conn.Close() })
	go func() {
		defer stop()
		_, err := io.Copy(io.Discard, conn)
		if err != nil && !errors.Is(err, net.ErrClosed) {
			s.fail(err)
		}
		_ = conn.Close()
	}()
	return conn, nil
}

func (s *sender) run() {
	defer close(s.done)
	defer s.cancel()
	var conn net.Conn
	var dialed time.Time
	drop := func() {
		if conn != nil {
			_ = conn.Close()
			conn = nil
		}
	}
	defer func() { drop() }()
	wait := backoffMin
	for {
		line := s.next()
		if line == nil || s.ctx.Err() != nil {
			return
		}
		if conn != nil && s.cfg.Protocol == ProtocolUDP && time.Since(dialed) > udpRedial {
			drop()
		}
		reused := conn != nil
		var err error
		if conn == nil {
			conn, err = s.dial()
			dialed = time.Now()
		}
		if err == nil {
			err = s.write(conn, line)
		}
		if err == nil {
			s.sent()
			wait = backoffMin
			continue
		}
		drop()
		if s.ctx.Err() != nil {
			return
		}
		if reused {
			// 原有连接已失效，立即换新连接重发。对端正常关闭空闲连接不算失败，其余原因记下来
			if !errors.Is(err, net.ErrClosed) {
				s.fail(err)
			}
			continue
		}
		s.fail(err)
		if s.isClosing() {
			return
		}
		select {
		case <-time.After(wait):
		case <-s.stop:
			return
		case <-s.ctx.Done():
			return
		}
		wait = min(wait*2, backoffMax)
	}
}

// write 发出一条消息：UDP 每条一个数据报，TCP 以换行分隔（rsyslog、syslog-ng 默认都能识别）。
func (s *sender) write(conn net.Conn, line []byte) error {
	return writeLine(conn, s.cfg.Protocol, line)
}

func writeLine(conn net.Conn, protocol string, line []byte) error {
	if protocol == ProtocolTCP {
		line = append(line[:len(line):len(line)], '\n')
	}
	_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	_, err := conn.Write(line)
	return err
}

// close 停止接收新日志并等积压发完，超过 wait 后放弃。
func (s *sender) close(wait time.Duration) {
	s.mu.Lock()
	s.closing = true
	s.mu.Unlock()
	close(s.stop)
	s.kick()
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-s.done:
	case <-t.C:
		s.cancel()
		<-s.done
	}
}

// Test 按 cfg 发送一条测试日志。UDP 没有确认，只能发现域名解析失败、网络不可达与端口拒绝。
func Test(ctx context.Context, cfg Config, message string) error {
	addr, err := cfg.address()
	if err != nil {
		return err
	}
	conn, err := (&net.Dialer{Timeout: dialTimeout}).DialContext(ctx, cfg.Protocol, addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	s := &sender{}
	s.refreshHost()
	line := formatLine(&cfg, *s.host.Load(), os.Getpid(), &Record{Time: time.Now(), Level: logbuf.LevelInfo, Module: "system", Message: message})
	if err := writeLine(conn, cfg.Protocol, line); err != nil {
		return err
	}
	// 稍等片刻看对端是否拒绝；正常的 syslog 服务器不会回应，超时即视为正常
	_ = conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	_, err = conn.Read(make([]byte, 1))
	var ne net.Error
	if err == nil || (errors.As(err, &ne) && ne.Timeout()) {
		return nil
	}
	if errors.Is(err, io.EOF) {
		return errors.New("服务器收到消息后关闭了连接，请确认该端口是 syslog 的 TCP 端口")
	}
	return err
}

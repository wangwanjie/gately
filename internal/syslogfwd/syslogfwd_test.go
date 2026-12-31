package syslogfwd

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/wangwanjie/gately/internal/logbuf"
)

func fastBackoff(t *testing.T) {
	oldMin, oldMax := backoffMin, backoffMax
	backoffMin, backoffMax = 10*time.Millisecond, 50*time.Millisecond
	t.Cleanup(func() { backoffMin, backoffMax = oldMin, oldMax })
}

func config(protocol, server string) Config {
	c := Config{Enabled: true, Server: server, Protocol: protocol}
	c.Normalize()
	return c
}

func rec(msg string) *Record {
	return &Record{Time: time.Now(), Level: logbuf.LevelInfo, Module: "ddns", Message: msg}
}

// tcpServer 接受连接并把收到的行放进通道
func tcpServer(t *testing.T, addr string) (net.Listener, chan string, chan net.Conn) {
	t.Helper()
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	lines, conns := make(chan string, 100), make(chan net.Conn, 10)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			conns <- c
			go func() {
				sc := bufio.NewScanner(c)
				for sc.Scan() {
					lines <- sc.Text()
				}
			}()
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	return ln, lines, conns
}

func want(t *testing.T, lines chan string, sub string) {
	t.Helper()
	select {
	case l := <-lines:
		if !strings.Contains(l, sub) {
			t.Fatalf("收到 %q，期望包含 %q", l, sub)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("没有收到 %q", sub)
	}
}

func TestConfigValidate(t *testing.T) {
	good := map[string]string{
		"192.168.1.10": "192.168.1.10:514", "log.lan:1514": "log.lan:1514", "::1": "[::1]:514",
		"[::1]": "[::1]:514", "[fe80::1]:99": "[fe80::1]:99",
	}
	for in, exp := range good {
		c := config("", " "+in+" ")
		if err := c.Validate(); err != nil {
			t.Errorf("%q: %v", in, err)
		}
		if got, _ := c.address(); got != exp {
			t.Errorf("%q => %q，期望 %q", in, got, exp)
		}
	}
	for _, in := range []string{"", "a:0", "a:70000", "a:b", ":514", "http://a", "a b", "a/b", "u@h", "[]", strings.Repeat("a", 300)} {
		if c := config("", in); c.Validate() == nil {
			t.Errorf("%q 应校验失败", in)
		}
	}
	for _, mod := range []func(*Config){
		func(c *Config) { c.Protocol = "tls" }, func(c *Config) { c.Format = "json" },
		func(c *Config) { c.Facility = "local8" }, func(c *Config) { c.Level = "fatal" },
	} {
		c := config("", "a")
		mod(&c)
		if c.Validate() == nil {
			t.Errorf("%+v 应校验失败", c)
		}
	}
	// 未开启且未填写的默认状态有效
	var c Config
	c.Normalize()
	if err := c.Validate(); err != nil {
		t.Error(err)
	}
}

func TestFormat(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 6000, time.FixedZone("", 8*3600))
	r := &Record{Time: at, Level: logbuf.LevelWarn, Module: "webservice", Source: "监听 A", Message: "第一行\n<0>伪造\n",
		Fields: logbuf.Fields{"path": `/a"]\` + "\n", "ip": "1.2.3.4", "空 格": "x", "none": ""}}
	c := config("", "a")
	exp := `<132>1 2026-01-02T03:04:05.000006+08:00 host gately 7 webservice [gately@32473 ip="1.2.3.4" path="/a\"\]\\ "] [webservice] [监听 A] 第一行 <0>伪造`
	if got := string(formatLine(&c, "host", 7, r)); got != exp {
		t.Errorf("rfc5424:\n%s\n%s", got, exp)
	}
	c.Format, c.Facility = FormatRFC3164, "daemon"
	if got := string(formatLine(&c, "host", 7, r)); got != "<28>Jan  2 03:04:05 host gately[7]: [webservice] [监听 A] 第一行 <0>伪造" {
		t.Errorf("rfc3164: %s", got)
	}
	// 没有字段、没有模块时用占位符
	c = config("", "a")
	if got := string(formatLine(&c, "h", 7, &Record{Time: at, Level: logbuf.LevelError, Message: "x"})); !strings.HasPrefix(got, "<131>1 ") || !strings.HasSuffix(got, " h gately 7 - - x") {
		t.Errorf("无字段: %s", got)
	}
	// 超长内容截断在字符边界，超长字段略去而正文保留
	big := strings.Repeat("中", 5000)
	got := formatLine(&c, "h", 7, &Record{Time: at, Message: big})
	if len(got) > maxLine || !utf8.Valid(got) {
		t.Errorf("截断后 %d 字节，utf8=%v", len(got), utf8.Valid(got))
	}
	if s := string(formatLine(&c, "h", 7, &Record{Time: at, Message: "正文", Fields: logbuf.Fields{"a": big, "b": "1"}})); !strings.HasSuffix(s, `[gately@32473 b="1"] 正文`) {
		t.Errorf("超长字段: %s", s)
	}
	// 访客用很长的附加请求头占满结构化数据时，先略去请求头，状态码、站点等字段必须保留
	fields := logbuf.Fields{"rid": "r1", "site": "nas", "status": "403", "user": "u"}
	for i := range 16 {
		fields["req.x-h"+string(rune('a'+i))] = strings.Repeat("v", 300)
	}
	s := string(formatLine(&c, "h", 7, &Record{Time: at, Message: "正文", Fields: fields}))
	for _, k := range []string{`rid="r1"`, `site="nas"`, `status="403"`, `user="u"`, `req.x-ha="`} {
		if !strings.Contains(s, k) {
			t.Errorf("缺少 %s: %s", k, s)
		}
	}
}

func TestUDPAndLevel(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	f := New(nil)
	c := config("udp", pc.LocalAddr().String())
	c.Level = logbuf.LevelWarn
	if !f.Configure(c) {
		t.Fatal("应处于开启状态")
	}
	f.Send(rec("低级别"))
	r := rec("警告")
	r.Level = logbuf.LevelWarn
	f.Send(r)
	f.Close(2 * time.Second)
	buf := make([]byte, 9000)
	_ = pc.SetReadDeadline(time.Now().Add(5 * time.Second))
	n, _, err := pc.ReadFrom(buf)
	if err != nil || !strings.HasSuffix(string(buf[:n]), "[ddns] 警告") {
		t.Fatalf("%v %q", err, buf[:n])
	}
	if f.Status().Enabled || f.Wants(logbuf.LevelError) {
		t.Error("关闭后不应再转发")
	}
	f.Send(r)
}

// 服务器断开后重连，断开期间的日志不丢；相同设置重复应用不重建连接。
func TestTCPReconnect(t *testing.T) {
	fastBackoff(t)
	ln, lines, conns := tcpServer(t, "127.0.0.1:0")
	addr := ln.Addr().String()
	var reports atomic.Int32
	f := New(func(string, error) { reports.Add(1) })
	defer f.Close(time.Second)
	f.Configure(config("tcp", addr))
	f.Send(rec("one"))
	want(t, lines, "one")
	cur := f.cur.Load()
	f.Configure(config("tcp", addr))
	if f.cur.Load() != cur {
		t.Error("设置没有变化时不应重建")
	}
	_ = ln.Close()
	_ = (<-conns).Close()
	time.Sleep(100 * time.Millisecond)
	f.Send(rec("two"))
	f.Send(rec("three"))
	deadline := time.Now().Add(5 * time.Second)
	for f.Status().Error == "" && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if st := f.Status(); st.Error == "" || st.ErrorAt == nil || st.Pending != 2 {
		t.Fatalf("断开后的状态不对: %+v", st)
	}
	_, lines, _ = tcpServer(t, addr)
	want(t, lines, "two")
	want(t, lines, "three")
	if n := reports.Load(); n != 1 {
		t.Errorf("反复失败应只上报一次，实际 %d 次", n)
	}
}

// 服务器长时间不可用时积压有上限，恢复后补一条丢弃说明。
func TestQueueLimit(t *testing.T) {
	fastBackoff(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	f := New(nil)
	defer f.Close(time.Second)
	f.Configure(config("tcp", addr))
	msg := strings.Repeat("x", 7000)
	for i := 0; i < 300; i++ {
		f.Send(rec(msg))
	}
	st := f.Status()
	if st.Dropped == 0 || st.Pending*7000 > maxPending || st.Pending+int(st.Dropped) != 300 {
		t.Fatalf("积压状态不对: %+v", st)
	}
	ln, err = net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	c, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	sc, n := bufio.NewScanner(c), 0
	for sc.Scan() {
		if n++; n == st.Pending+1 {
			if !strings.Contains(sc.Text(), fmt.Sprint(st.Dropped)) {
				t.Errorf("丢弃说明不对: %q", sc.Text())
			}
			return
		}
	}
	t.Fatalf("只收到 %d 条: %v", n, sc.Err())
}

// 服务器不可用时关闭不应等满时限。
func TestCloseWhileUnavailable(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	_ = ln.Close()
	f := New(nil)
	f.Configure(config("tcp", addr))
	f.Send(rec("x"))
	time.Sleep(50 * time.Millisecond)
	start := time.Now()
	f.Close(10 * time.Second)
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("关闭用了 %v", d)
	}
	(*Forwarder)(nil).Close(0)
}

func TestInvalidConfigDisabled(t *testing.T) {
	f := New(nil)
	if f.Configure(Config{Enabled: true}) || f.Configure(config("tls", "a")) || f.Configure(Config{}) {
		t.Error("无效或未开启的设置不应开启转发")
	}
}

func TestTest(t *testing.T) {
	ln, lines, conns := tcpServer(t, "127.0.0.1:0")
	addr := ln.Addr().String()
	if err := Test(context.Background(), config("tcp", addr), "hello"); err != nil {
		t.Fatal(err)
	}
	want(t, lines, "[system] hello")
	(<-conns).Close()
	_ = ln.Close()
	if Test(context.Background(), config("tcp", addr), "x") == nil {
		t.Error("TCP 端口关闭时应失败")
	}
	// 收到后立即关闭连接的不是 syslog 服务
	ln2, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln2.Close()
	go func() {
		if c, err := ln2.Accept(); err == nil {
			_, _ = bufio.NewReader(c).ReadString('\n')
			_ = c.Close()
		}
	}()
	if Test(context.Background(), config("tcp", ln2.Addr().String()), "x") == nil {
		t.Error("对端关闭连接时应失败")
	}
}

// 服务器收得很慢或完全不读时，关闭也不超过时限。
func TestCloseWithSlowServer(t *testing.T) {
	for name, delay := range map[string]time.Duration{"读得慢": 20 * time.Millisecond, "不读": time.Hour} {
		t.Run(name, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			stop := make(chan struct{})
			defer close(stop)
			defer ln.Close()
			go func() {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				defer c.Close()
				_ = c.(*net.TCPConn).SetReadBuffer(1024)
				buf := make([]byte, 1024)
				for {
					select {
					case <-stop:
						return
					case <-time.After(delay):
					}
					if _, err := c.Read(buf); err != nil {
						return
					}
				}
			}()
			f := New(nil)
			f.Configure(config("tcp", ln.Addr().String()))
			for range 130 {
				f.Send(rec(strings.Repeat("x", 7000)))
			}
			start := time.Now()
			f.Close(300 * time.Millisecond)
			if d := time.Since(start); d > 2*time.Second {
				t.Errorf("关闭用了 %v", d)
			}
		})
	}
}

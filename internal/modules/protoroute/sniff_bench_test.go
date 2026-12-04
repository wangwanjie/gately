package protoroute

import (
	"net"
	"strings"
	"testing"
	"time"
)

// benchSlowHead 模拟慢速客户端：请求头由大量短行组成，每次写 chunk 字节，测请求头分流读取的 CPU 与分配。
func benchSlowHead(b *testing.B, chunk int) {
	want := map[string]struct{}{"user-agent": {}}
	var sb strings.Builder
	sb.WriteString("GET / HTTP/1.1\r\nHost: a.com\r\n")
	for sb.Len() < maxHTTPHeaderSize-16 {
		sb.WriteString("a:b\r\n")
	}
	sb.WriteString("\r\n")
	req := []byte(sb.String())
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c1, c2 := net.Pipe()
		go func() {
			defer c2.Close()
			for off := 0; off < len(req); off += chunk {
				end := min(off+chunk, len(req))
				if _, err := c2.Write(req[off:end]); err != nil {
					return
				}
			}
		}()
		_, res, err := sniffConnHeaders(c1, 10*time.Second, false, want)
		if err != nil || res.Host != "a.com" {
			b.Fatalf("res=%+v err=%v", res, err)
		}
		c1.Close()
	}
}

// 逐行发送（每行 5 字节）
func BenchmarkSniffHeadersSlowLines(b *testing.B) { benchSlowHead(b, 5) }

// 逐字节发送
func BenchmarkSniffHeadersSlowBytes(b *testing.B) { benchSlowHead(b, 1) }

// 增量解析与一次性解析结果一致：逐字节追加数据喂给同一个解析器，得到的 Host、请求头与结束状态与整段解析相同
func TestHeadParserIncremental(t *testing.T) {
	want := map[string]struct{}{"user-agent": {}, "x-a": {}}
	cases := []string{
		"GET / HTTP/1.1\r\nHost: A.com:80\r\nUser-Agent: curl/8\r\nX-A: 1\r\nx-a: 2\r\n\r\nbody",
		"GET / HTTP/1.1\r\nUser-Agent: " + strings.Repeat("u", 400) + "\r\n" + strings.Repeat("User-Agent: z\r\n", 9) + "Host: b.com\r\n\r\n",
		"GET / HTTP/1.0\nX-B: 1\n folded\ngarbage\nUSER-AGENT: up\n\n",
		"PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n",
		"GET / HTTP/1.1\r\nHost: a.com\r\nUser-Agent: hal",
	}
	for _, c := range cases {
		host, hdrs, done := httpHead([]byte(c), want)
		var p headParser
		for i := 1; i <= len(c); i++ {
			p.feed([]byte(c[:i]), want, false)
		}
		if p.host != host || p.done != done || len(p.hdrs) != len(hdrs) {
			t.Fatalf("%q: 增量 host=%q done=%v hdrs=%v，整段 host=%q done=%v hdrs=%v", c, p.host, p.done, p.hdrs, host, done, hdrs)
		}
		for k, v := range hdrs {
			if strings.Join(v, "\x00") != strings.Join(p.hdrs[k], "\x00") {
				t.Fatalf("%q: %s 增量 %v 整段 %v", c, k, p.hdrs[k], v)
			}
		}
		if len(hdrs["user-agent"]) > maxHeaderValuesPerName {
			t.Fatalf("同名请求头超过上限: %d", len(hdrs["user-agent"]))
		}
		for _, v := range hdrs["user-agent"] {
			if len(v) > maxHeaderValueKept {
				t.Fatalf("值超过截断长度: %d", len(v))
			}
		}
	}
}

// 分流按连接决定，只判断连接上的第一个请求：keep-alive 的第二个请求带的请求头不参与识别
func TestSniffHeadersFirstRequestOnly(t *testing.T) {
	want := map[string]struct{}{"user-agent": {}}
	c1, c2 := net.Pipe()
	defer c1.Close()
	go func() {
		defer c2.Close()
		_, _ = c2.Write([]byte("GET /1 HTTP/1.1\r\nHost: a.com\r\nUser-Agent: browser\r\n\r\nGET /2 HTTP/1.1\r\nHost: a.com\r\nUser-Agent: curl/8\r\n\r\n"))
	}()
	raw, res, err := sniffConnHeaders(c1, 3*time.Second, false, want)
	if err != nil || res.Host != "a.com" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if got := res.Headers["user-agent"]; len(got) != 1 || got[0] != "browser" {
		t.Fatalf("应只取第一个请求的请求头: %v", got)
	}
	if !strings.Contains(string(raw), "GET /2") {
		t.Fatal("已读出的第二个请求必须原样留在 raw 里转发给目标")
	}
}

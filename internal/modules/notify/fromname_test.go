package notify

import (
	"context"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestHeaderFrom(t *testing.T) {
	cases := []struct{ name, addr, want string }{
		{"", "a@b.com", "a@b.com"},
		{"Gately", "a@b.com", `"Gately" <a@b.com>`},
		{"Gately", "Old <a@b.com>", `"Gately" <a@b.com>`},
		{"Gately\r\nBcc: x@y.com", "a@b.com", `"GatelyBcc: x@y.com" <a@b.com>`},
	}
	for _, c := range cases {
		if got := headerFrom(c.name, c.addr); got != c.want {
			t.Errorf("headerFrom(%q,%q)=%q 期望 %q", c.name, c.addr, got, c.want)
		}
	}
	if got := headerFrom("网关通知", "a@b.com"); !strings.HasPrefix(got, "=?utf-8?") || !strings.HasSuffix(got, "<a@b.com>") {
		t.Errorf("中文名称未按 RFC 2047 编码: %q", got)
	}
	if strings.Contains(string(buildMIME(headerFrom("G\r\nX: y", "a@b.com"), []string{"c@d.com"}, "s", "t", nil)), "\r\nX: y") {
		t.Error("名称中的换行造成头注入")
	}
}

// 经假 SMTP 服务器检查真实发出的邮件：填了发件人名称时 From 头带名称，信封发件人始终是纯邮箱。
func TestSMTPSendsFromName(t *testing.T) {
	cases := []struct{ name, from, wantHeader string }{
		{"Gately", "gately@icloud.com", `From: "Gately" <gately@icloud.com>`},
		{"", "gately@icloud.com", "From: gately@icloud.com"},
		{"Gately", "旧名 <gately@icloud.com>", `From: "Gately" <gately@icloud.com>`},
	}
	for _, c := range cases {
		addr, mailCh := fakeSMTP(t)
		host, portStr, _ := net.SplitHostPort(addr)
		port, _ := strconv.Atoi(portStr)
		ch := Channel{Kind: KindSMTP, Host: host, Port: port, Security: "none", From: c.from, FromName: c.name, Target: "to@example.com"}
		if err := send(context.Background(), ch, testMsg()); err != nil {
			t.Fatalf("%q 发送失败: %v", c.name, err)
		}
		select {
		case m := <-mailCh:
			if !strings.Contains(m, c.wantHeader+"\r\n") {
				t.Errorf("From 头不符，期望 %q，收到:\n%s", c.wantHeader, m)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("没有收到邮件")
		}
	}
}

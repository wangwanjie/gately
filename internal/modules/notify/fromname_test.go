package notify

import (
	"strings"
	"testing"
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

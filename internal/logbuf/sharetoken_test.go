package logbuf

import "testing"

func TestMaskShareToken(t *testing.T) {
	for in, want := range map[string]string{
		"/a?_gs=abc123":         "/a?_gs=***",
		"/a?x=1&_gs=abc123&y=2": "/a?x=1&_gs=***&y=2",
		"/a?%5Fg%73=abc":        "/a?%5Fg%73=***",
		`1.2.3.4 GET s.test/?_gs=abc 302 1ms "-" "curl"`: `1.2.3.4 GET s.test/?_gs=*** 302 1ms "-" "curl"`,
		"/a?args=1&x_gs=2": "/a?args=1&x_gs=2",
		"/_gs=abc":         "/_gs=abc",
		"":                 "",
	} {
		if got := MaskShareToken(in); got != want {
			t.Errorf("%q 得到 %q，应为 %q", in, got, want)
		}
	}
}

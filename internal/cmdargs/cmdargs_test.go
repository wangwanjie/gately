package cmdargs

import (
	"strings"
	"testing"
)

func TestSplit(t *testing.T) {
	got, err := Split(`a  "b c" 'd e' f\ g "h\"i" ""`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a", "b c", "d e", "f g", `h"i`, ""}
	if strings.Join(got, "|") != strings.Join(want, "|") || len(got) != len(want) {
		t.Fatalf("拆分结果不对: %q", got)
	}
	if _, err := Split(`abc\`); err == nil {
		t.Fatal("结尾反斜杠应报错")
	}
	if _, err := Split(`"abc`); err == nil {
		t.Fatal("引号未闭合应报错")
	}
}

func TestDenied(t *testing.T) {
	names, prefixes := []string{"--token", "--url"}, []string{"--metrics"}
	cases := map[string]string{
		"--retries 3":                 "",
		"--TOKEN=x":                   "--token",
		"--url http://a":              "--url",
		"--metrics-update-freq 5s":    "--metrics-update-freq",
		"--grace-period 30s token":    "",
		"--edge-bind-address 1.2.3.4": "",
	}
	for in, want := range cases {
		args, _ := Split(in)
		if got := Denied(args, names, prefixes); got != want {
			t.Errorf("%q: 得到 %q，期望 %q", in, got, want)
		}
	}
}

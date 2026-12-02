package servername

import (
	"errors"
	"strings"
	"testing"
)

func TestGetFallsBackToHostname(t *testing.T) {
	old := hostname
	defer func() {
		hostname = old
		Set("")
	}()
	hostname = func() (string, error) { return " nas-1\n", nil }
	Set("")
	if got := Get(); got != "nas-1" {
		t.Fatalf("未设置自定义名称应回退主机名，得到 %q", got)
	}
	Set("  家里 NAS ")
	if got := Get(); got != "家里 NAS" {
		t.Fatalf("自定义名称应优先，得到 %q", got)
	}
	if got := Custom(); got != "家里 NAS" {
		t.Fatalf("Custom 应返回自定义名称，得到 %q", got)
	}
	hostname = func() (string, error) { return "", errors.New("boom") }
	Set("")
	if got := Get(); got != "" {
		t.Fatalf("主机名取不到时应为空，得到 %q", got)
	}
}

func TestNormalize(t *testing.T) {
	if got, err := Normalize("  香港 1 号  "); err != nil || got != "香港 1 号" {
		t.Fatalf("得到 %q, %v", got, err)
	}
	if _, err := Normalize(strings.Repeat("a", MaxLen+1)); err == nil {
		t.Fatal("超长名称应被拒绝")
	}
	if _, err := Normalize(strings.Repeat("中", MaxLen)); err != nil {
		t.Fatalf("按字符数计算，%d 个汉字应通过: %v", MaxLen, err)
	}
	if _, err := Normalize("a\r\nBcc: x@y.z"); err == nil {
		t.Fatal("含换行应被拒绝")
	}
}

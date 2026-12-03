package proxyx

import (
	"errors"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/crud"
)

func TestMaskAndKeep(t *testing.T) {
	saved := "socks5://user:p%40ss@10.0.0.1:1080"
	masked := Mask(saved)
	if strings.Contains(masked, "p%40ss") || !strings.Contains(masked, crud.SecretMask) {
		t.Fatalf("掩码结果 = %q", masked)
	}
	// 原样提交掩码：恢复原密码；改了主机也沿用
	got, err := Keep(saved, masked)
	if err != nil || got != saved {
		t.Fatalf("Keep = %q, %v", got, err)
	}
	got, err = Keep(saved, strings.Replace(masked, "10.0.0.1", "10.0.0.2", 1))
	if err != nil || !strings.Contains(got, "10.0.0.2") || Password(got) != "p@ss" {
		t.Fatalf("改主机后 = %q, %v", got, err)
	}
	// 账号不同或没有原值时找不到密码
	if _, err := Prepare(masked); !errors.Is(err, ErrPassLost) {
		t.Fatalf("掩码未恢复应报错，得到 %v", err)
	}
	if _, err := Keep("", masked); !errors.Is(err, ErrPassLost) {
		t.Fatalf("没有原值应报错，得到 %v", err)
	}
	// 没有密码的地址与特殊值原样返回
	for _, v := range []string{"", "direct", "update", "http://127.0.0.1:7890"} {
		if Mask(v) != v {
			t.Fatalf("Mask(%q) = %q", v, Mask(v))
		}
	}
}

func TestPrepare(t *testing.T) {
	cases := map[string]string{"": "", " Direct ": "", "UPDATE": "update", "http://127.0.0.1:7890": "http://127.0.0.1:7890"}
	for in, want := range cases {
		got, err := Prepare(in)
		if err != nil || got != want {
			t.Fatalf("Prepare(%q) = %q, %v，期望 %q", in, got, err, want)
		}
	}
	if _, err := Prepare("ftp://1.2.3.4"); err == nil {
		t.Fatal("不支持的协议应报错")
	}
}

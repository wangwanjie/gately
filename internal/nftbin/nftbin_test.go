//go:build unix

package nftbin

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// setup 在临时目录写入模拟的旧版 nft（按 mode 崩溃或正常退出）与新版 nft，返回两者路径与调用记录文件。
func setup(t *testing.T, name, mode string, withFallback bool) (string, string, string) {
	t.Helper()
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	old := filepath.Join(dir, "old", name)
	if err := os.MkdirAll(filepath.Dir(old), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "#!/bin/sh\necho old \"$@\" >> " + calls + "\n"
	switch mode {
	case "segv":
		body += "kill -SEGV $$\n"
	case "fail":
		body += "echo 'Error: No such file or directory' >&2\nexit 1\n"
	default:
		body += "echo old-ok\n"
	}
	if err := os.WriteFile(old, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	fb := filepath.Join(dir, "new", "nft")
	if withFallback {
		if err := os.MkdirAll(filepath.Dir(fb), 0o755); err != nil {
			t.Fatal(err)
		}
		script := "#!/bin/sh\necho new \"$@\" >> " + calls + "\necho \"new $*\"\ncat\n"
		if err := os.WriteFile(fb, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	prev := FallbackPath
	FallbackPath = fb
	t.Cleanup(func() {
		FallbackPath = prev
		mu.Lock()
		switched = map[string]bool{}
		mu.Unlock()
	})
	return old, fb, calls
}

func readCalls(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func TestCrashSwitchesToFallback(t *testing.T) {
	old, fb, calls := setup(t, "nft", "segv", true)
	ctx := context.Background()
	out, _, err := Run(ctx, "table inet gately {}\n", old, "-f", "-")
	if err != nil {
		t.Fatalf("崩溃后应改用新版 nft 重试成功: %v", err)
	}
	if out != "new -f -\ntable inet gately {}\n" {
		t.Fatalf("重试应带上相同的参数与标准输入，实际输出 %q", out)
	}
	if Resolve(old) != fb {
		t.Fatalf("切换后应一直使用新版 nft，实际 %s", Resolve(old))
	}
	if _, _, err := Run(ctx, "", old, "list", "tables"); err != nil {
		t.Fatal(err)
	}
	got := readCalls(t, calls)
	want := []string{"old -f -", "new -f -", "new list tables"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("调用顺序 %q，期望 %q", got, want)
	}
}

func TestNoSwitchCases(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name, bin, mode string
		fallback        bool
	}{
		{"普通错误退出不切换", "nft", "fail", true},
		{"没有新版 nft 时不切换", "nft", "segv", false},
		{"其他命令崩溃不切换", "iptables", "segv", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			old, _, calls := setup(t, c.bin, c.mode, c.fallback)
			if _, _, err := Run(ctx, "", old, "list", "tables"); err == nil {
				t.Fatal("应返回原始错误")
			}
			if Resolve(old) != old {
				t.Fatal("不应切换")
			}
			if got := readCalls(t, calls); len(got) != 1 || !strings.HasPrefix(got[0], "old ") {
				t.Fatalf("只应执行一次原命令，实际 %q", got)
			}
		})
	}
}

func TestSuccessDoesNotSwitch(t *testing.T) {
	old, _, _ := setup(t, "nft", "ok", true)
	out, _, err := Run(context.Background(), "", old, "list", "tables")
	if err != nil || out != "old-ok\n" || Resolve(old) != old {
		t.Fatalf("正常执行不应切换: out=%q err=%v", out, err)
	}
}

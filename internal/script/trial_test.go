//go:build !windows

package script

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Try 以原名与 GATELY_ 前缀两种环境变量传入变量，返回退出码与输出。
func TestTry(t *testing.T) {
	tr := Try(context.Background(), `echo "$port $GATELY_IPADDR"; echo err >&2; exit 3`, map[string]string{"port": "8443", "ipAddr": "1.2.3.4:8443"})
	if tr.OK || tr.ExitCode != 3 || tr.Error == "" || tr.TimedOut {
		t.Fatalf("退出码 3 应失败: %+v", tr)
	}
	if !strings.Contains(tr.Output, "8443 1.2.3.4:8443") || !strings.Contains(tr.Output, "err") {
		t.Fatalf("应返回标准输出与标准错误: %q", tr.Output)
	}
	tr = Try(context.Background(), "true", nil)
	if !tr.OK || tr.ExitCode != 0 || tr.Error != "" {
		t.Fatalf("应成功: %+v", tr)
	}
}

// 超时被终止时标记 TimedOut。
func TestTryTimeout(t *testing.T) {
	old := TrialTimeout
	TrialTimeout = 200 * time.Millisecond
	defer func() { TrialTimeout = old }()
	tr := Try(context.Background(), "sleep 5", nil)
	if tr.OK || !tr.TimedOut || tr.DurationMs >= 5000 {
		t.Fatalf("应超时终止: %+v", tr)
	}
}

// 输出超过上限时截断并标记。
func TestTryTruncates(t *testing.T) {
	tr := Try(context.Background(), "head -c 200000 /dev/zero | tr '\\0' a", nil)
	if !tr.OK || !tr.Truncated || len(tr.Output) != trialOutputLimit {
		t.Fatalf("应截断输出: ok=%v truncated=%v len=%d", tr.OK, tr.Truncated, len(tr.Output))
	}
}

// 持续大量输出的脚本只保留前 outputLimit 字节，内存不随输出增长。
func TestRunOutputLimit(t *testing.T) {
	out, err := run(context.Background(), "head -c 5000000 /dev/zero; echo done >&2", nil)
	if err != nil || len(out) != outputLimit {
		t.Fatalf("输出应截在 %d 字节: err=%v len=%d", outputLimit, err, len(out))
	}
}

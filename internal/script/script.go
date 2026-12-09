// Package script 执行用户配置的 Shell 脚本，变量通过环境变量传入以避免注入。
package script

import (
	"context"
	"errors"
	"github.com/wangwanjie/gately/internal/demo"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Timeout 是单次脚本执行的超时。
var Timeout = 2 * time.Minute

// waitDelay 是取消后等待输出管道关闭的时间
const waitDelay = 3 * time.Second

// Run 以 sh -c（Windows 为临时 .bat）执行脚本。每个变量同时以原名和 GATELY_ 大写前缀两种形式注入环境变量。
func Run(content string, vars map[string]string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()
	return run(ctx, content, vars)
}

// run 是 Run 的实现，超时由 ctx 控制。
func run(ctx context.Context, content string, vars map[string]string) ([]byte, error) {
	// 演示模式下不执行任何外部命令
	if err := demo.Check(); err != nil {
		return nil, err
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		f, err := os.CreateTemp("", "gately-*.bat")
		if err != nil {
			return nil, err
		}
		defer os.Remove(f.Name())
		_, _ = f.WriteString(content)
		f.Close()
		cmd = exec.CommandContext(ctx, "cmd", "/C", f.Name())
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", content)
	}
	Prepare(cmd)
	cmd.Env = os.Environ()
	for k, v := range vars {
		cmd.Env = append(cmd.Env, k+"="+v, "GATELY_"+strings.ToUpper(k)+"="+v)
	}
	// 输出只保留前 outputLimit 字节：脚本持续大量输出（如 yes）时不会把内存占满
	var out limitedBuffer
	out.limit = outputLimit
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.buf, err
}

// outputLimit 是保留的脚本输出上限（字节），超出部分丢弃；需大于 trialOutputLimit，Try 据此判断是否截断。
const outputLimit = 1 << 20

// limitedBuffer 收集脚本输出，超过 limit 后丢弃后续内容但照常返回成功，脚本不会因管道写失败而退出。
type limitedBuffer struct {
	buf   []byte
	limit int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := b.limit - len(b.buf); room > 0 {
		b.buf = append(b.buf, p[:min(len(p), room)]...)
	}
	return len(p), nil
}

// TrialTimeout 是手动测试执行脚本的超时，比正式执行短，避免测试请求长时间挂起。
var TrialTimeout = 60 * time.Second

// trialOutputLimit 是测试结果中返回的输出上限（字节）。
const trialOutputLimit = 64 << 10

// Trial 是一次手动测试执行脚本的结果。
type Trial struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	// ExitCode 为脚本退出码；未能启动或超时被终止时为 -1
	ExitCode   int    `json:"exitCode"`
	Output     string `json:"output"`
	Truncated  bool   `json:"truncated,omitempty"`
	TimedOut   bool   `json:"timedOut,omitempty"`
	DurationMs int64  `json:"durationMs"`
}

// Try 以与 Run 相同的方式（同样的环境变量）执行脚本一次，返回退出码与输出，用于手动测试。
func Try(ctx context.Context, content string, vars map[string]string) Trial {
	ctx, cancel := context.WithTimeout(ctx, TrialTimeout)
	defer cancel()
	start := time.Now()
	out, err := run(ctx, content, vars)
	t := Trial{OK: err == nil, DurationMs: time.Since(start).Milliseconds()}
	if len(out) > trialOutputLimit {
		out, t.Truncated = out[:trialOutputLimit], true
	}
	t.Output = strings.ToValidUTF8(string(out), "\uFFFD")
	if err != nil {
		t.ExitCode = -1
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			t.ExitCode = ee.ExitCode()
		}
		if ctx.Err() == context.DeadlineExceeded {
			t.TimedOut = true
		}
		t.Error = err.Error()
	}
	return t
}

// Summarize 把输出整理为适合写日志的单段文本。
func Summarize(out []byte, limit int) string {
	text := strings.TrimSpace(string(out))
	r := []rune(text)
	if len(r) > limit {
		return string(r[:limit]) + "..."
	}
	return text
}

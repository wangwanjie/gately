package frp

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/fsperm"
	"github.com/wangwanjie/gately/internal/proc"
)

// verifyTimeout 是 frp verify 子命令的超时时间；verify 只解析配置，正常在百毫秒内结束。
const verifyTimeout = 10 * time.Second

// verifyClientLocked 在保存填写了附加配置的 frpc 实例前，用 frpc verify 检查合并后的配置。
// frp 默认严格解析配置，写错的键名会让 frpc 启动失败、隧道中断，保存时拦下更直观。调用方持有 mu。
func (m *Module) verifyClientLocked(c *Client) error {
	if c.ExtraConfig == "" {
		return nil
	}
	content, err := c.render(m.clientProxies(c.Key))
	if err != nil {
		return err
	}
	return m.verify(binClient, content)
}

// verifyServerLocked 同 verifyClientLocked，检查 frps 实例。调用方持有 mu。
func (m *Module) verifyServerLocked(s *Server) error {
	if s.ExtraConfig == "" {
		return nil
	}
	content, err := s.render()
	if err != nil {
		return err
	}
	return m.verify(binServer, content)
}

// verify 把配置写入临时文件后运行 `<bin> verify -c`。找不到程序、演示模式或运行超时时跳过检查，
// 只有 frp 明确报告配置错误（非零退出）时才拒绝保存。临时文件含令牌，权限 0600，用后删除。
func (m *Module) verify(bin, content string) error {
	exe, err := proc.Resolve(m.binPath(bin), m.store.Dir(), bin)
	if err != nil {
		return nil
	}
	dir := filepath.Join(m.store.Dir(), "frp")
	if err := fsperm.MkdirAll(dir, 0o700); err != nil {
		return nil
	}
	f, err := os.CreateTemp(dir, "verify-*.toml")
	if err != nil {
		return nil
	}
	path := f.Name()
	defer os.Remove(path)
	_ = f.Chmod(0o600)
	_, werr := f.WriteString(content)
	if cerr := f.Close(); werr != nil || cerr != nil {
		return nil
	}
	out, err := proc.Output(verifyTimeout, exe, []string{"verify", "-c", path}, nil)
	var exitErr *exec.ExitError
	if err == nil || !errors.As(err, &exitErr) {
		return nil
	}
	msg := strings.TrimSpace(strings.ReplaceAll(string(out), path, bin+".toml"))
	if len(msg) > 500 {
		msg = msg[:500] + "…"
	}
	return fmt.Errorf("%s 检查配置未通过，请修改附加配置: %s", bin, msg)
}

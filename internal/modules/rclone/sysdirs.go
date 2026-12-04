package rclone

import (
	"errors"
	"os"

	"github.com/wangwanjie/gately/internal/fsperm"
)

// checkWholeDirTimeout 检查挂载点是否与 Gately 的配置目录重叠。完整检查要解析符号链接，
// 挂载点失联时会阻塞，超时后退回只按路径文本比较。
func checkWholeDirTimeout(path string) error {
	check := checkWholeDirFn
	_, err := fsDo("whole\x00"+path, func() (struct{}, error) { return struct{}{}, check(path) })
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return fsperm.CheckWholeDirLexical(path)
	}
	return err
}

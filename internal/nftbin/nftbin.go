// Package nftbin 执行防火墙相关的外部命令，并在 Docker 镜像自带的旧版 nft 崩溃时改用镜像里的新版 nft。
//
// 镜像默认使用 nftables 1.1.1：1.1.2 起写入的集合带有更早版本不认识的元数据，宿主机上的 1.0.6（Debian 12、飞牛）
// 读到镜像写的表会崩溃。反过来，宿主机的 nft 为 1.1.2 及以上时（如 Docker 29 的 nftables 后端、Debian 13），
// 它写入的集合会让镜像里的 1.1.1 在读取时段错误。1.1.1 因信号退出说明内核中已有新版 nft 写入的集合，
// 宿主机的 nft 能读懂新格式，此时改用新版 nft 重试，之后本进程一直使用新版。
package nftbin

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// FallbackPath 是 Docker 镜像中新版 nft 的启动脚本；不存在时不做切换。
var FallbackPath = "/usr/lib/gately/nft/nft"

var (
	mu       sync.Mutex
	switched = map[string]bool{}
)

// Resolve 返回执行 bin 时实际使用的命令：bin 已因崩溃切换过时返回新版 nft。
func Resolve(bin string) string {
	mu.Lock()
	defer mu.Unlock()
	if switched[bin] {
		return FallbackPath
	}
	return bin
}

// Run 执行 bin 并返回标准输出与标准错误。bin 为 nft 且因段错误等信号崩溃时，
// 有新版 nft 就切换过去并重试一次。
func Run(ctx context.Context, stdin, bin string, args ...string) (string, string, error) {
	use := Resolve(bin)
	out, errOut, err := run(ctx, stdin, use, args)
	if err == nil || use == FallbackPath || filepath.Base(bin) != "nft" || !crashed(err) || ctx.Err() != nil {
		return out, errOut, err
	}
	if st, serr := os.Stat(FallbackPath); serr != nil || st.IsDir() {
		return out, errOut, err
	}
	mu.Lock()
	first := !switched[bin]
	switched[bin] = true
	mu.Unlock()
	if first {
		log.Printf("%s 读取规则时崩溃（%v），宿主机的 nft 版本较新，改用 %s", bin, err, FallbackPath)
	}
	return run(ctx, stdin, FallbackPath, args)
}

func run(ctx context.Context, stdin, bin string, args []string) (string, string, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	return out.String(), errOut.String(), err
}

// crashed 判断命令是否因段错误、总线错误或 abort 退出。
func crashed(err error) bool {
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ProcessState == nil {
		return false
	}
	return crashSignal(ee.ProcessState)
}

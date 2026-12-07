#!/bin/sh
# 生成 Homebrew tap（vanjayak/homebrew-tap，存放各项目的 Formula）中的 Formula/gately.rb。
#
# 用法：deploy/homebrew/formula.sh <版本> <checksums.txt> [下载地址前缀]
#   版本            发布标签，如 v0.7.4
#   checksums.txt   发布产物的 SHA-256 列表（sha256sum 格式）
#   下载地址前缀    默认 https://github.com/wangwanjie/gately/releases/download/<版本>，本地测试时可指向 file:// 目录
#   输出            Formula 内容写到标准输出
#
# Formula 直接安装发布页的预编译程序（macOS arm64 / Intel 与 Linux x86_64 / arm64，与 Homebrew 支持的平台一致），
# 不在本机编译：macOS 包已用 Developer ID 签名并公证，构建也与其他安装方式完全相同。
# 版本号由 Homebrew 从下载地址（gately_v0.7.4_darwin_arm64.tar.gz）识别，三段与四段版本号都能识别，
# 不再写 version（brew audit --strict 会判为重复）。
set -eu

if [ $# -lt 2 ]; then
	echo "用法: $0 <版本> <checksums.txt> [下载地址前缀]" >&2
	exit 1
fi
TAG=$1
SUMS=$2
BASE=${3:-https://github.com/wangwanjie/gately/releases/download/${TAG}}

case "${TAG}" in
v[0-9]*) ;;
*)
	echo "版本需为 v 开头的发布标签，如 v0.7.4" >&2
	exit 1
	;;
esac

# sha 从 checksums.txt 取对应平台压缩包的哈希，缺少任一平台即失败，避免生成装不上的 Formula
sha() {
	file="gately_${TAG}_$1.tar.gz"
	sum=$(awk -v f="${file}" '$2 == f || $2 == "*" f { print $1 }' "${SUMS}")
	if [ -z "${sum}" ]; then
		echo "${SUMS} 中没有 ${file}" >&2
		exit 1
	fi
	echo "${sum}"
}
DARWIN_ARM64=$(sha darwin_arm64)
DARWIN_AMD64=$(sha darwin_amd64)
LINUX_ARM64=$(sha linux_arm64)
LINUX_AMD64=$(sha linux_amd64)

cat <<RUBY
# 本文件由 Gately 发布流程（deploy/homebrew/formula.sh）自动生成，请勿手工修改
class Gately < Formula
  desc "Self-hosted gateway: reverse proxy, certificates, DDNS, port forwarding and more"
  homepage "https://gately.cn"
  license "Apache-2.0"

  on_macos do
    on_arm do
      url "${BASE}/gately_${TAG}_darwin_arm64.tar.gz"
      sha256 "${DARWIN_ARM64}"
    end
    on_intel do
      url "${BASE}/gately_${TAG}_darwin_amd64.tar.gz"
      sha256 "${DARWIN_AMD64}"
    end
  end

  on_linux do
    on_arm do
      url "${BASE}/gately_${TAG}_linux_arm64.tar.gz"
      sha256 "${LINUX_ARM64}"
    end
    on_intel do
      url "${BASE}/gately_${TAG}_linux_amd64.tar.gz"
      sha256 "${LINUX_AMD64}"
    end
  end

  def install
    bin.install "gately"
  end

  service do
    run [opt_bin/"gately", "-c", var/"gately"]
    keep_alive true
    log_path var/"log/gately.log"
    error_log_path var/"log/gately.log"
  end

  def caveats
    # 配置目录由 Gately 首次启动时创建；brew 会在下面另外提示 brew services 的启动方式
    s = <<~EOS
      Admin UI: http://localhost:16680  (user admin, password gately.cn; change it after signing in)
      Config directory: #{var}/gately
      Log: #{var}/log/gately.log

      Upgrade with brew upgrade gately, then brew services restart gately.
    EOS
    on_linux do
      s += <<~EOS

        The service runs as your user, so listening on ports below 1024 (80/443) needs
          sudo setcap cap_net_bind_service=+ep "\$(readlink -f #{opt_bin}/gately)"
        again after each upgrade.
      EOS
    end
    s
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/gately -version")
  end
end
RUBY

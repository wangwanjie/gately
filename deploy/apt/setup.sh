#!/bin/sh
# 在 Debian / Ubuntu 上添加 Gately 的 apt 仓库并安装 Gately。
#
#   curl -fsSL https://gately.cn/apt/setup.sh | sudo sh
#
# 做的事：下载仓库签名公钥到 /etc/apt/keyrings/gately.gpg，写入 /etc/apt/sources.list.d/gately.list，
# 只刷新 Gately 仓库的索引，然后 apt-get install gately。之后用 apt upgrade 升级。
# 环境变量 GATELY_NO_INSTALL=1 时只添加仓库不安装；GATELY_APT_URL 可换成镜像地址。
set -eu

REPO_URL=${GATELY_APT_URL:-https://gately.cn/apt}
KEYRING=/etc/apt/keyrings/gately.gpg
LIST=/etc/apt/sources.list.d/gately.list

fail() {
	echo "gately: $*" >&2
	exit 1
}

if [ "$(id -u)" != 0 ]; then
	fail "需要 root 权限，请执行：curl -fsSL ${REPO_URL}/setup.sh | sudo sh"
fi
if ! command -v apt-get >/dev/null 2>&1 || ! command -v dpkg >/dev/null 2>&1; then
	fail "没有找到 apt-get，此脚本只适用于 Debian / Ubuntu 及其衍生发行版"
fi
arch=$(dpkg --print-architecture)
case "${arch}" in
amd64 | arm64 | armhf | riscv64) ;;
*)
	fail "仓库没有 ${arch} 架构的安装包（支持 amd64 / arm64 / armhf / riscv64），请从 https://gately.cn/download 下载压缩包"
	;;
esac

export DEBIAN_FRONTEND=noninteractive
# 访问 https 仓库需要根证书
if [ ! -s /etc/ssl/certs/ca-certificates.crt ]; then
	apt-get update -qq
	apt-get install -y -qq ca-certificates >/dev/null
fi

install -d -m 0755 /etc/apt/keyrings
tmp=$(mktemp)
trap 'rm -f "${tmp}"' EXIT
if command -v curl >/dev/null 2>&1; then
	curl -fsSL -o "${tmp}" "${REPO_URL}/gately.gpg"
elif command -v wget >/dev/null 2>&1; then
	wget -qO "${tmp}" "${REPO_URL}/gately.gpg"
else
	fail "需要 curl 或 wget 下载仓库公钥"
fi
[ -s "${tmp}" ] || fail "下载仓库公钥失败：${REPO_URL}/gately.gpg"
install -m 0644 "${tmp}" "${KEYRING}"
echo "deb [signed-by=${KEYRING}] ${REPO_URL} stable main" >"${LIST}"
chmod 0644 "${LIST}"
echo "gately: 已添加仓库 ${LIST}"

# 只刷新 Gately 仓库，不受其他源失效的影响，也更快
apt-get update -o Dir::Etc::sourcelist="${LIST}" -o Dir::Etc::sourceparts=- -o APT::Get::List-Cleanup=0
if [ "${GATELY_NO_INSTALL:-}" = 1 ]; then
	echo "gately: 已跳过安装，执行 sudo apt install gately 安装"
	exit 0
fi
apt-get install -y gately

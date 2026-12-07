#!/bin/sh
# 打包 Debian / Ubuntu 安装包（.deb），供 apt 仓库 https://gately.cn/apt 与发布页下载使用。
#
# 用法：deploy/debian/build.sh <版本> <Go 架构> <gately 二进制> [输出目录]
#   版本     发布标签，如 v0.7.5、v0.8.0-rc1
#   Go 架构  amd64 / arm64 / arm / riscv64（arm 按 GOARM=7 编译，对应 Debian 的 armhf）
#   输出     gately_<版本>_linux_<Go 架构>.deb，文件名与 Linux 压缩包一致，在线升级按此名称查找
#
# 需要 dpkg-deb（1.19 起支持 --root-owner-group，无需 root）。Ubuntu / Debian 上直接运行即可。
#
# 安装内容：/usr/bin/gately、systemd 服务 gately.service（配置目录 /etc/gately）。
# 首次安装后启用并启动服务；升级时重启正在运行的服务，保留开机自启的选择；卸载时停止并取消自启，配置目录保留。
set -eu

if [ $# -lt 3 ]; then
	echo "用法: $0 <版本> <Go 架构> <gately 二进制> [输出目录]" >&2
	exit 1
fi
TAG=$1
GOARCH_NAME=$2
BIN=$3
OUT=${4:-dist}
HERE=$(cd "$(dirname "$0")" && pwd)

if ! command -v dpkg-deb >/dev/null 2>&1; then
	echo "需要 dpkg-deb，请在 Debian / Ubuntu 上运行" >&2
	exit 1
fi
if [ ! -f "${BIN}" ]; then
	echo "找不到二进制: ${BIN}" >&2
	exit 1
fi

case "${GOARCH_NAME}" in
amd64 | arm64 | riscv64)
	DEB_ARCH=${GOARCH_NAME}
	;;
arm)
	DEB_ARCH=armhf
	;;
*)
	echo "不支持的架构: ${GOARCH_NAME}（支持 amd64 / arm64 / arm / riscv64）" >&2
	exit 1
	;;
esac

# 版本号：v0.7.5 → 0.7.5-1；预发布版本 v0.8.0-rc1 → 0.8.0~rc1-1，波浪号让预发布版本排在正式版之前
VER=${TAG#v}
if ! echo "${VER}" | grep -Eq '^[0-9]+(\.[0-9]+)*(-(alpha|beta|pre|rc)[0-9]*)?$'; then
	echo "版本号格式不支持: ${TAG}（应形如 v0.7.5 或 v0.8.0-rc1）" >&2
	exit 1
fi
case "${VER}" in
*-*)
	VER="${VER%%-*}~${VER#*-}"
	;;
esac
DEB_VER="${VER}-1"
NAME="gately_${TAG}_linux_${GOARCH_NAME}"

WORK=$(mktemp -d)
trap 'rm -rf "${WORK}"' EXIT
mkdir -p "${OUT}"
OUT=$(cd "${OUT}" && pwd)

# ---- 安装内容 ----
ROOT="${WORK}/root"
install -d -m 0755 "${ROOT}/usr/bin" "${ROOT}/usr/lib/systemd/system" "${ROOT}/usr/share/doc/gately" "${ROOT}/DEBIAN"
install -m 0755 "${BIN}" "${ROOT}/usr/bin/gately"
# 服务文件取自 deploy/systemd/gately.service：去掉开头的手动安装说明，程序路径换成安装包的 /usr/bin/gately
sed -n '/^\[Unit\]/,$p' "${HERE}/../systemd/gately.service" |
	sed 's#/usr/local/bin/gately#/usr/bin/gately#g' >"${ROOT}/usr/lib/systemd/system/gately.service"
chmod 0644 "${ROOT}/usr/lib/systemd/system/gately.service"
if ! grep -q '^ExecStart=/usr/bin/gately ' "${ROOT}/usr/lib/systemd/system/gately.service"; then
	echo "服务文件的 ExecStart 不是 /usr/bin/gately，请检查 deploy/systemd/gately.service" >&2
	exit 1
fi
install -m 0644 "${HERE}/copyright" "${ROOT}/usr/share/doc/gately/copyright"

# ---- 维护脚本 ----
install -m 0755 "${HERE}/preinst" "${HERE}/postinst" "${HERE}/prerm" "${HERE}/postrm" "${ROOT}/DEBIAN/"

SIZE=$(du -sk --exclude=DEBIAN "${ROOT}" | cut -f1)
cat >"${ROOT}/DEBIAN/control" <<EOF
Package: gately
Version: ${DEB_VER}
Architecture: ${DEB_ARCH}
Maintainer: Gately <https://github.com/wangwanjie/gately>
Installed-Size: ${SIZE}
Recommends: ca-certificates
Section: net
Priority: optional
Homepage: https://gately.cn
Description: Open-source network gateway toolkit
 Port forwarding, reverse proxy and static sites, DDNS, ACME certificates,
 STUN traversal, WAF, intrusion protection and more, managed from one web UI.
 .
 The service listens on port 16680 for the web UI; configuration is kept in
 /etc/gately. Default account: admin / gately.cn (change it on first login).
EOF

# md5sums 供 debsums / dpkg --verify 校验已安装文件
(cd "${ROOT}" && find usr -type f -exec md5sum {} + | sort -k2 >DEBIAN/md5sums)
chmod 0644 "${ROOT}/DEBIAN/control" "${ROOT}/DEBIAN/md5sums"

dpkg-deb --root-owner-group -Zxz --build "${ROOT}" "${OUT}/${NAME}.deb" >/dev/null
echo "已生成 ${OUT}/${NAME}.deb（${DEB_VER} ${DEB_ARCH}）"

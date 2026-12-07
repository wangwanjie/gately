#!/usr/bin/env bash
# 把一个版本的 deb 安装包发布到 apt 仓库 https://gately.cn/apt（hk_main 上官网目录下的 apt/）。
#
# 用法：deploy/apt/publish.sh <版本>            例：deploy/apt/publish.sh v0.7.5
#       deploy/apt/publish.sh --local <deb 目录> 用本地 deb 生成仓库到 GATELY_APT_DIR，不下载、不上传（测试用）
#
# 步骤：
#   1. 从服务器同步现有仓库到本地工作目录（GATELY_APT_DIR，默认 ~/.local/share/gately-apt），保证多台电脑发布时状态一致；
#   2. 从 GitHub Release 下载 checksums.txt、checksums.txt.minisig 与各架构 deb，用编进程序的公钥验证签名、核对 SHA-256；
#   3. mkrepo.py 加入新版本、每个架构保留最新 3 个版本、重新生成索引；
#   4. 用仓库签名密钥（GNUPGHOME 默认 ~/.config/gately/apt-gnupg）生成 InRelease 与 Release.gpg，导出公钥 gately.gpg；
#   5. rsync 上传（--delete 清掉已淘汰的旧版本）。
#
# 首次使用先生成签名密钥：deploy/apt/publish.sh --init-key（生成后务必备份 GNUPGHOME 目录）。
# 正式发布时核对签名密钥与仓库中的公钥 deploy/apt/gately-archive-keyring.asc 一致，避免用错密钥导致已安装的机器无法更新。
set -euo pipefail

HERE=$(cd "$(dirname "$0")" && pwd)
REPO_ROOT=$(cd "${HERE}/../.." && pwd)
HOST="${GATELY_DEPLOY_HOST:-root@vanjay.cn}"
PORT="${GATELY_DEPLOY_PORT:-6021}"
DEST="${GATELY_APT_DEST:-/data/gately-website/site/apt/}"
WORKDIR="${GATELY_APT_DIR:-${HOME}/.local/share/gately-apt}"
export GNUPGHOME="${GATELY_APT_GNUPGHOME:-${HOME}/.config/gately/apt-gnupg}"
KEEP="${GATELY_APT_KEEP:-3}"
GH_REPO=wangwanjie/gately
# 发布的 Go 架构，对应 Debian 的 amd64 / arm64 / armhf / riscv64
GOARCHES=(amd64 arm64 arm riscv64)
KEY_UID="Gately Archive Signing Key <apt@gately.cn>"

die() {
	echo "publish: $*" >&2
	exit 1
}

init_key() {
	install -d -m 0700 "${GNUPGHOME}"
	if gpg --batch --list-secret-keys "${KEY_UID}" >/dev/null 2>&1; then
		die "${GNUPGHOME} 中已有签名密钥，不再重复生成"
	fi
	# RSA 4096：较旧的 apt（gpgv 1.x）也能验证；不设口令，靠目录权限 0700 保护，务必另行备份
	gpg --batch --passphrase '' --quick-generate-key "${KEY_UID}" rsa4096 sign never
	gpg --batch --list-secret-keys --keyid-format long "${KEY_UID}"
	echo "已生成签名密钥。请备份 ${GNUPGHOME}，丢失后已安装的机器需要重新导入新公钥。"
}

# key_fpr 输出公钥文件中第一把主密钥的指纹
key_fpr() {
	gpg --batch --with-colons --show-keys "$1" 2>/dev/null | awk -F: '$1 == "fpr" { print $10; exit }'
}

# sign 签名 Release 并导出公钥；第二个参数为 check 时核对密钥与仓库中的公钥一致
sign() {
	local repo=$1
	local check=${2:-}
	local dist="${repo}/dists/stable"
	gpg --batch --list-secret-keys "${KEY_UID}" >/dev/null 2>&1 || die "找不到签名密钥（${GNUPGHOME}），首次使用先执行 $0 --init-key"
	gpg --batch --yes --local-user "${KEY_UID}" --digest-algo SHA512 --clearsign -o "${dist}/InRelease" "${dist}/Release"
	gpg --batch --yes --local-user "${KEY_UID}" --digest-algo SHA512 --armor --detach-sign -o "${dist}/Release.gpg" "${dist}/Release"
	gpg --batch --yes --export "${KEY_UID}" >"${repo}/gately.gpg"
	gpg --batch --yes --armor --export "${KEY_UID}" >"${repo}/gately.asc"
	if [ "${check}" = check ]; then
		local want got
		want=$(key_fpr "${HERE}/gately-archive-keyring.asc")
		got=$(key_fpr "${repo}/gately.asc")
		if [ -z "${want}" ] || [ "${want}" != "${got}" ]; then
			die "签名密钥指纹 ${got:-未知} 与仓库中的公钥 ${want:-未知}（deploy/apt/gately-archive-keyring.asc）不一致，已停止发布"
		fi
	fi
	install -m 0644 "${HERE}/setup.sh" "${repo}/setup.sh"
	# 发布前自检：用导出的公钥验证刚生成的签名
	gpgv --keyring "${repo}/gately.gpg" "${dist}/InRelease" 2>/dev/null || die "InRelease 签名自检失败"
	gpgv --keyring "${repo}/gately.gpg" "${dist}/Release.gpg" "${dist}/Release" 2>/dev/null || die "Release.gpg 签名自检失败"
}

case "${1:-}" in
--init-key)
	init_key
	exit 0
	;;
--local)
	[ $# -eq 2 ] || die "用法: $0 --local <deb 目录>"
	mkdir -p "${WORKDIR}"
	python3 -I "${HERE}/mkrepo.py" "${WORKDIR}" --keep "${KEEP}" --add "$2"/*.deb
	sign "${WORKDIR}"
	echo "已在 ${WORKDIR} 生成仓库（未上传）"
	exit 0
	;;
v*) ;;
*)
	die "用法: $0 <版本，如 v0.7.5> | --local <deb 目录> | --init-key"
	;;
esac

TAG=$1
command -v gh >/dev/null || die "需要 gh 下载 Release 产物"
DL=$(mktemp -d)
trap 'rm -rf "${DL}"' EXIT

# 1. 同步服务器上的现有仓库。先确认远端目录是否存在：只有目录确实不存在（首次发布）才从空仓库开始，
#    连接失败或同步出错直接退出，避免之后带 --delete 的上传删掉服务器上的旧版本
mkdir -p "${WORKDIR}"
if ssh -p "${PORT}" "${HOST}" "test -d '${DEST}'"; then
	rsync -az --delete -e "ssh -p ${PORT}" "${HOST}:${DEST}" "${WORKDIR}/" || die "同步远端仓库失败"
else
	status=$?
	if [ "${status}" -ne 1 ]; then
		die "连接 ${HOST} 失败（ssh 退出码 ${status}）"
	fi
	echo "远端还没有仓库，从空仓库开始"
fi

# 2. 下载并校验
names=()
for a in "${GOARCHES[@]}"; do
	names+=("gately_${TAG}_linux_${a}.deb")
done
patterns=()
for n in checksums.txt checksums.txt.minisig "${names[@]}"; do
	patterns+=(--pattern "${n}")
done
gh release download "${TAG}" --repo "${GH_REPO}" --dir "${DL}" "${patterns[@]}"
for n in "${names[@]}"; do
	[ -f "${DL}/${n}" ] || die "Release ${TAG} 中缺少 ${n}"
done
(cd "${REPO_ROOT}" && go run ./tools/sign verify "${DL}/checksums.txt") || die "checksums.txt 签名验证失败"
(cd "${DL}" && grep -E ' (gately_.*_linux_.*\.deb)$' checksums.txt | shasum -a 256 -c -) || die "deb 的 SHA-256 不一致"

# 3. 生成索引
python3 -I "${HERE}/mkrepo.py" "${WORKDIR}" --keep "${KEEP}" --add "${DL}"/*.deb

# 4. 签名
sign "${WORKDIR}" check

# 5. 上传：先传 pool 与公钥，最后传 dists，避免客户端读到指向尚未上传文件的索引
rsync -az -e "ssh -p ${PORT}" --exclude dists/ "${WORKDIR}/" "${HOST}:${DEST}"
rsync -az --delete -e "ssh -p ${PORT}" "${WORKDIR}/" "${HOST}:${DEST}"
echo "已发布 ${TAG} 到 ${HOST}:${DEST}（https://gately.cn/apt）"

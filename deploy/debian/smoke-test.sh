#!/usr/bin/env bash
# deb 安装包与 apt 仓库冒烟测试：打出两个版本的 deb，用临时签名密钥生成 apt 仓库（file:// 访问），
# 在以 systemd 为 init 的 Debian / Ubuntu 容器中依次验证：
#   setup.sh 添加仓库并安装 → 服务启用并运行、管理端口可访问；
#   apt upgrade 升级 → 服务重启到新程序；在线升级方式（GATELY_SELF_UPGRADE=1 dpkg -i）不重启服务；
#   停用服务后重装 → 保持停用；remove → 服务停止、程序删除、配置保留；重新安装 → 再次启用并运行；purge → 配置仍保留。
# 需要 Docker、python3 与 gpg。CI 中运行。
#
# 用法：deploy/debian/smoke-test.sh <gately 二进制> [Go 架构，默认 amd64]
set -euo pipefail

IMAGES=${DEB_IMAGES:-debian:12 ubuntu:24.04}

if [ $# -lt 1 ] || [ ! -f "$1" ]; then
	echo "用法: $0 <gately 二进制> [Go 架构]" >&2
	exit 1
fi
GOARCH_NAME=${2:-amd64}
HERE=$(cd "$(dirname "$0")" && pwd)
REPO=$(cd "${HERE}/../.." && pwd)
# 临时目录需要能挂载进容器：colima 等只共享家目录时用 TMPDIR 指到家目录下
WORK=$(mktemp -d "${TMPDIR:-/tmp}/gately-deb-smoke.XXXXXX")
NAME=gately-deb-smoke-$$
cleanup() {
	docker rm -f "${NAME}" >/dev/null 2>&1 || true
	rm -rf "${WORK}"
}
trap cleanup EXIT
cp "$1" "${WORK}/gately"
mkdir -p "${WORK}/debs" "${WORK}/repo"

# 打包：在 Debian 容器中用 dpkg-deb 打出两个版本。以当前用户身份运行（--root-owner-group 不需要 root），
# 产物属于当前用户，结束时才能删除临时目录
docker run --rm --user "$(id -u):$(id -g)" -v "${REPO}:/w:ro" -v "${WORK}:/work" -w /w debian:12 \
	sh -ec 'deploy/debian/build.sh v0.0.0-rc1 "$1" /work/gately /work/debs/v1 && deploy/debian/build.sh v0.0.1 "$1" /work/gately /work/debs/v2' sh "${GOARCH_NAME}"

# 临时签名密钥与仓库：复用 publish.sh 的 --local 流程
export GATELY_APT_GNUPGHOME="${WORK}/gnupg"
export GATELY_APT_DIR="${WORK}/repo"
"${REPO}/deploy/apt/publish.sh" --init-key >/dev/null
"${REPO}/deploy/apt/publish.sh" --local "${WORK}/debs/v1"
DIST=$(python3 -I -c 'import os,sys; print(os.path.realpath(sys.argv[1]))' "${WORK}/repo")

# 在容器中执行脚本；sh -e 不会因 ! 取反的命令失败而退出，否定检查用 if 显式判断
run() {
	docker exec "${NAME}" bash -ec "$1"
}

# 等待服务就绪并能访问管理端口
WAIT_UP='for i in $(seq 1 30); do if systemctl is-active -q gately && curl -fs -o /dev/null http://127.0.0.1:16680/; then break; fi; sleep 1; done
systemctl is-active -q gately
curl -fsS -o /dev/null http://127.0.0.1:16680/'

for image in ${IMAGES}; do
	echo "==== ${image}"
	# 先装好 systemd 与 curl，再以 systemd 为 init 启动
	docker build -q -t "${NAME}-img" - >/dev/null <<EOF
FROM ${image}
RUN apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq systemd systemd-sysv curl ca-certificates >/dev/null && rm -rf /var/lib/apt/lists/*
STOPSIGNAL SIGRTMIN+3
CMD ["/sbin/init"]
EOF
	docker run -d --name "${NAME}" --privileged --cgroupns=private --tmpfs /run --tmpfs /run/lock \
		-v "${DIST}:/repo:ro" "${NAME}-img" >/dev/null
	run 'for i in $(seq 1 30); do s=$(systemctl is-system-running 2>/dev/null || true); case "$s" in running|degraded) exit 0;; esac; sleep 1; done; echo "systemd 未就绪: $s"; exit 1'

	echo "-- setup.sh 添加仓库并安装"
	run 'GATELY_APT_URL=file:///repo sh /repo/setup.sh'
	run "${WAIT_UP}"
	run '[ "$(dpkg-query -W -f "\${Version}" gately)" = 0.0.0~rc1-1 ]
systemctl is-enabled -q gately
[ "$(systemctl show -p ExecStart --value gately | grep -o "path=[^ ;]*")" = path=/usr/bin/gately ]
grep -q "signed-by=/etc/apt/keyrings/gately.gpg" /etc/apt/sources.list.d/gately.list
[ -d /etc/gately ]'

	echo "-- apt upgrade 升级并重启服务"
	"${REPO}/deploy/apt/publish.sh" --local "${WORK}/debs/v2" >/dev/null
	run 'pid=$(systemctl show -p MainPID --value gately)
apt-get update -qq
DEBIAN_FRONTEND=noninteractive apt-get upgrade -y -qq >/dev/null
[ "$(dpkg-query -W -f "\${Version}" gately)" = 0.0.1-1 ]
'"${WAIT_UP}"'
[ "$(systemctl show -p MainPID --value gately)" != "$pid" ]'

	echo "-- 在线升级方式安装不重启服务"
	run 'pid=$(systemctl show -p MainPID --value gately)
cd /tmp
apt-get download -qq gately
GATELY_SELF_UPGRADE=1 dpkg --force-confold -i gately_*.deb >/dev/null
rm -f gately_*.deb
[ "$(systemctl show -p MainPID --value gately)" = "$pid" ]'

	echo "-- 停用后重装保持停用"
	run 'systemctl disable --now -q gately
DEBIAN_FRONTEND=noninteractive apt-get install --reinstall -y -qq gately >/dev/null
if systemctl is-active -q gately || systemctl is-enabled -q gately; then echo "重装后不应启用或启动服务"; exit 1; fi
systemctl enable --now -q gately'
	run "${WAIT_UP}"

	echo "-- remove 停止服务并保留配置"
	run 'DEBIAN_FRONTEND=noninteractive apt-get remove -y -qq gately >/dev/null
if systemctl is-active -q gately; then echo "卸载后服务仍在运行"; exit 1; fi
[ ! -e /usr/bin/gately ]
[ -d /etc/gately ]'

	echo "-- 卸载后重新安装再次启用"
	run 'DEBIAN_FRONTEND=noninteractive apt-get install -y -qq gately >/dev/null
systemctl is-enabled -q gately'
	run "${WAIT_UP}"

	echo "-- purge 保留配置目录"
	run 'DEBIAN_FRONTEND=noninteractive apt-get purge -y -qq gately >/dev/null
if dpkg-query -W gately >/dev/null 2>&1 && [ "$(dpkg-query -W -f "\${Status}" gately)" != "unknown ok not-installed" ]; then echo "purge 后仍有安装记录"; exit 1; fi
[ -d /etc/gately ]'

	docker rm -f "${NAME}" >/dev/null
	# 下一个镜像从只有旧版本的仓库开始测升级
	rm -rf "${WORK}/repo"
	"${REPO}/deploy/apt/publish.sh" --local "${WORK}/debs/v1" >/dev/null
done
echo "deb 安装包冒烟测试通过"

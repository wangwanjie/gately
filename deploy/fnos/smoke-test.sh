#!/usr/bin/env bash
# fnOS 启停脚本（cmd/main）冒烟测试：用一个 Debian 容器充当 fnOS 主机，再让另一个容器加入它的 PID 命名空间，
# 模拟 fnOS 上同时运行的 Docker 版 Gately（容器内路径 /usr/local/bin/gately 与主机上的命令行入口同名）。依次验证：
#   容器版运行时，应用的启动、状态查询、停止都只针对应用自己的进程，容器进程不受影响；
#   pid 文件失效或指向容器进程时，能找回应用的主进程（跳过 SMB 工作进程）；
#   运行中替换程序文件后，以及应用运行在独立的挂载命名空间时，仍能识别应用自己的进程；
#   容器直接挂载应用的程序文件（同一个 inode）时，同样不会误认；
#   主机上经命令行入口运行 gately mcp 等命令时，不会当成应用，停止应用也不影响它。
# 启停脚本只关心进程，用一个只会等待信号的替身程序代替 Gately。需要 Docker 与 Go。CI 中运行。
#
# 用法：deploy/fnos/smoke-test.sh [Go 架构，默认取 Docker 主机的架构]
set -euo pipefail

IMAGE="${FNOS_IMAGE:-debian:12}"
HERE="$(cd "$(dirname "$0")" && pwd)"
GOARCH_NAME="${1:-}"
if [ -z "${GOARCH_NAME}" ]; then
	case "$(docker info --format '{{.Architecture}}')" in
	aarch64 | arm64) GOARCH_NAME=arm64 ;;
	*) GOARCH_NAME=amd64 ;;
	esac
fi
# 临时目录需要能挂载进容器：colima 等只共享家目录时用 TMPDIR 指到家目录下
WORK="$(mktemp -d "${TMPDIR:-/tmp}/gately-fnos-smoke.XXXXXX")"
NAME="gately-fnos-smoke-$$"
cleanup() {
	docker rm -f "${NAME}-docker" "${NAME}" > /dev/null 2>&1 || true
	rm -rf "${WORK}"
}
trap cleanup EXIT

# 替身程序：设置 FAKE_SMB_WORKER=1 时像 SMB 服务那样以相同命令行派生一个工作进程，收到 SIGTERM 后一并退出
mkdir -p "${WORK}/src"
cat > "${WORK}/src/main.go" <<'EOF'
package main

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

func main() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGTERM)
	if os.Getenv("FAKE_SMB_WORKER") == "1" {
		cmd := exec.Command(os.Args[0], os.Args[1:]...)
		cmd.Env = append(os.Environ(), "FAKE_SMB_WORKER=")
		if err := cmd.Start(); err != nil {
			panic(err)
		}
		defer func() {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}()
	}
	<-ch
}
EOF
(cd "${WORK}/src" && GO111MODULE=off GOOS=linux GOARCH="${GOARCH_NAME}" CGO_ENABLED=0 go build -o "${WORK}/gately" main.go)

docker run -d --name "${NAME}" --init --privileged -v "${WORK}:/work:ro" -v "${HERE}/cmd:/pkg:ro" \
	-v /vol1/@appcenter/gately "${IMAGE}" sleep infinity > /dev/null

# 在“fnOS 主机”中执行脚本。环境变量与目录布局同 fnOS：target 是指向存储空间的软链接
run() {
	docker exec -i "${NAME}" bash -eu -c '
export TRIM_APPDEST=/var/apps/gately/target TRIM_PKGVAR=/var/apps/gately/var TRIM_TEMP_LOGFILE=/tmp/trim.log
PID_FILE="${TRIM_PKGVAR}/gately.pid"
fail() {
	echo "失败：$1" >&2
	echo "-- 应用日志" >&2
	cat "${TRIM_PKGVAR}/gately.log" >&2 || true
	exit 1
}
# 列出命令行含指定参数的替身进程
pids_with() {
	local dir
	for dir in /proc/[0-9]*; do
		if tr "\0" "\n" < "${dir}/cmdline" 2>/dev/null | grep -qxF -- "$1" && [ "$(cat "${dir}/comm")" = gately ]; then
			echo "${dir#/proc/}"
		fi
	done
}
# 应用的主进程：父进程不是替身程序的那个
app_pid() {
	local pid ppid
	for pid in $(pids_with "${TRIM_PKGVAR}/config"); do
		ppid="$(awk "/^PPid:/ { print \$2 }" "/proc/${pid}/status")"
		if [ "$(cat "/proc/${ppid}/comm")" != gately ]; then
			echo "${pid}"
		fi
	done
}
docker_pid() {
	pids_with 0.0.0.0:19890
}
expect_status() {
	local code=0
	bash /pkg/main status || code=$?
	[ "${code}" = "$1" ] || fail "状态查询返回 ${code}，应为 $1（$2）"
}
# 应用在运行，pid 文件指向它，且只有一个主进程
expect_running() {
	local pid
	expect_status 0 "$1"
	pid="$(app_pid)"
	[ -n "${pid}" ] || fail "应用没有运行（$1）"
	[ "$(cat "${PID_FILE}")" = "${pid}" ] || fail "pid 文件为 $(cat "${PID_FILE}")，应为 ${pid}（$1）"
}
expect_stopped() {
	expect_status 3 "$1"
	[ -z "$(pids_with "${TRIM_PKGVAR}/config")" ] || fail "应用仍有进程在运行（$1）"
}
'"$1"
}

# 启动容器版 Gately 并等它出现在“fnOS 主机”的 /proc 中，附加参数传给 docker create
start_docker_gately() {
	docker rm -f "${NAME}-docker" > /dev/null 2>&1 || true
	docker create --name "${NAME}-docker" --pid "container:${NAME}" "$@" \
		"${IMAGE}" /usr/local/bin/gately -c /etc/gately -listen 0.0.0.0:19890 > /dev/null
	if [ $# -eq 0 ]; then
		docker cp -q "${WORK}/gately" "${NAME}-docker:/usr/local/bin/gately"
	fi
	docker start "${NAME}-docker" > /dev/null
	run 'for i in $(seq 1 50); do if [ -n "$(docker_pid)" ]; then exit 0; fi; sleep 0.1; done; fail "容器版没有运行"'
}

run 'mkdir -p /var/apps/gately/var
ln -s /vol1/@appcenter/gately /var/apps/gately/target
install -m 0755 /work/gately /vol1/@appcenter/gately/gately
ln -s /var/apps/gately/target/gately /usr/local/bin/gately'

# 容器版运行时的完整启停过程
check_beside_docker() {
	run 'expect_stopped "只有容器版在运行"
docker_pid > "${PID_FILE}"
expect_stopped "pid 文件指向容器进程"
docker_pid > "${PID_FILE}"
other="$(docker_pid)"
bash /pkg/main stop
[ "$(docker_pid)" = "${other}" ] || fail "停止未运行的应用时结束了容器进程"
docker_pid > "${PID_FILE}"
bash /pkg/main start || fail "容器版在运行时应用无法启动"
expect_running "容器版在运行时启动"
docker_pid > "${PID_FILE}"
expect_running "运行中 pid 文件被改成容器进程"
bash /pkg/main stop
expect_stopped "停止后"
[ "$(docker_pid)" = "${other}" ] || fail "停止应用时结束了容器进程"'
}

echo "-- 没有容器版时的启动、重复启动与停止"
run 'expect_stopped "尚未启动"
bash /pkg/main start
expect_running "启动后"
pid="$(app_pid)"
bash /pkg/main start
[ "$(app_pid)" = "${pid}" ] || fail "重复启动产生了新进程"
bash /pkg/main stop
expect_stopped "停止后"'

echo "-- 与容器版同时运行"
start_docker_gately
check_beside_docker

echo "-- 主机上运行 gately mcp"
run '/usr/local/bin/gately mcp > /dev/null 2>&1 &
cli=$!
sleep 0.2
expect_stopped "只有命令行进程在运行"
echo "${cli}" > "${PID_FILE}"
bash /pkg/main stop
kill -0 "${cli}" || fail "停止未运行的应用时结束了命令行进程"
echo "${cli}" > "${PID_FILE}"
bash /pkg/main start || fail "命令行进程在运行时应用无法启动"
expect_running "命令行进程在运行时启动"
echo "${cli}" > "${PID_FILE}"
expect_running "运行中 pid 文件被改成命令行进程"
bash /pkg/main stop
expect_stopped "停止后"
kill -0 "${cli}" || fail "停止应用时结束了命令行进程"
kill "${cli}"'

echo "-- SMB 工作进程：找回主进程"
run 'FAKE_SMB_WORKER=1 bash /pkg/main start
[ "$(pids_with "${TRIM_PKGVAR}/config" | wc -l)" = 2 ] || fail "应有主进程与工作进程各一个"
rm -f "${PID_FILE}"
expect_running "pid 文件丢失"
bash /pkg/main stop
expect_stopped "停止后"'

echo "-- 运行中替换程序文件"
run 'FAKE_SMB_WORKER=1 bash /pkg/main start
pid="$(app_pid)"
install -m 0755 /work/gately /vol1/@appcenter/gately/gately.new
mv -f /vol1/@appcenter/gately/gately.new /vol1/@appcenter/gately/gately
case "$(readlink "/proc/${pid}/exe")" in
*" (deleted)") ;;
*) fail "程序文件没有被替换" ;;
esac
expect_running "替换后"
rm -f "${PID_FILE}"
expect_running "替换后 pid 文件丢失"
[ "$(app_pid)" = "${pid}" ] || fail "主进程发生变化"
bash /pkg/main stop
expect_stopped "停止后"'

echo "-- 应用运行在独立的挂载命名空间（如由带 PrivateTmp 的 systemd 服务启动）"
run 'unshare -m bash /pkg/main start
[ "$(readlink "/proc/$(app_pid)/ns/mnt")" != "$(readlink /proc/self/ns/mnt)" ] || fail "应用没有运行在独立的挂载命名空间"
expect_running "独立的挂载命名空间"
bash /pkg/main stop
expect_stopped "停止后"'

echo "-- 容器直接挂载应用的程序文件"
start_docker_gately --volumes-from "${NAME}" --entrypoint /vol1/@appcenter/gately/gately
check_beside_docker

echo "fnOS 启停脚本冒烟测试通过"

# 多阶段构建：先构建前端，再把产物嵌入 Go 二进制
# 构建阶段固定运行在构建机平台上，Go 交叉编译到目标平台（node 镜像不提供 arm/v7 等平台）
#
# 定制构建（build.gately.cn）通过构建参数裁剪内容，默认值即完整版：
#   GATELY_TAGS      go build 的 tags，例如 no_waf,no_smb,lang_zh（见 modules.json）；
#                    始终另带 coraza.disabled_operators.validateSchema（去掉 WAF 用不到的 @validateSchema，程序约小 2.3 MB）
#   GATELY_LOCALES   管理界面打包的语言，例如 zh-CN,zh-TW,en；留空为全部
#   WITH_DOCKER_CLI  是否安装 docker-cli 与 compose，只有 Docker 管理模块用到
#   WITH_NFTABLES    是否安装 nftables（以及内核没有 nf_tables 时使用的 iptables-legacy 与 ipset），
#                    入侵防护与自动放行防火墙用到
FROM --platform=$BUILDPLATFORM node:24-alpine AS web
WORKDIR /src/web
RUN corepack enable
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
ARG GATELY_LOCALES=
RUN GATELY_LOCALES="$GATELY_LOCALES" pnpm build

FROM --platform=$BUILDPLATFORM golang:1.26.11-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
ARG VERSION=dev
ARG COMMIT=none
ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
ARG GATELY_TAGS=
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} CGO_ENABLED=0 go build -trimpath -tags "coraza.disabled_operators.validateSchema${GATELY_TAGS:+,$GATELY_TAGS}" \
    -ldflags "-s -w -X github.com/wangwanjie/gately/internal/version.Version=${VERSION} -X github.com/wangwanjie/gately/internal/version.Commit=${COMMIT} -X github.com/wangwanjie/gately/internal/version.BuildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
    -o /out/gately ./cmd/gately

# 新版 nft（Alpine 3.23 的 1.1.5）连同依赖库放在独立目录，只在镜像自带的 1.1.1 崩溃时使用：
# 宿主机的 nft 为 1.1.2 及以上时（如 Docker 29 的 nftables 后端、Debian 13），它写入的集合会让 1.1.1 读取时段错误
FROM alpine:3.23 AS nftnew
ARG WITH_NFTABLES=1
RUN mkdir -p /out && if [ "$WITH_NFTABLES" = 1 ]; then \
        apk add --no-cache nftables \
        && cp /usr/sbin/nft /out/nft.bin \
        && for l in $(ldd /usr/sbin/nft | awk '$2 == "=>" { print $3 }'); do \
            case "$l" in /lib/ld-musl-*|/lib/libc.musl-*) ;; *) cp -L "$l" /out/ ;; esac; \
        done \
        && printf '#!/bin/sh\nLD_LIBRARY_PATH=/usr/lib/gately/nft exec /usr/lib/gately/nft/nft.bin "$@"\n' > /out/nft \
        && chmod 755 /out/nft /out/nft.bin; \
    fi

FROM alpine:3.23
# curl 与 bash 供用户脚本使用（证书变化脚本、STUN 通知脚本等）
# fuse3 提供 fusermount3，供 rclone 挂载模块把网盘挂载为目录（容器还需要 --device /dev/fuse 与 SYS_ADMIN 权限，体积约 0.3 MB）
# docker-cli 与 docker-cli-compose 供 Docker 管理模块执行 docker compose up/pull/build
# nftables 供入侵防护把封禁同步到宿主机防火墙（需要 host 网络与 NET_ADMIN 权限）。
# 固定使用 Alpine 3.21 的 nftables 1.1.1：1.1.2 起写入的集合带有旧版 nft 不认识的元数据，
# 宿主机上 1.1.1 之前的 nft（如 Debian 12 / 飞牛的 1.0.6）执行 nft list ruleset 时会崩溃；
# 反过来 1.1.1 读到宿主机新版 nft 写入的集合会崩溃，此时 Gately 改用 /usr/lib/gately/nft/nft（见 nftnew 阶段）。
# iptables-legacy 与 ipset 供内核没有 nf_tables 的系统（如群晖 DSM）使用；iptables 包提供它们需要的扩展（/usr/lib/xtables）。
# 删除 iptables 包中指向 nf_tables 版本的 iptables / ip6tables 等命令名，只留 *-legacy 与 *-nft：
# nftables 可用时自动放行防火墙仍直接写 nftables，行为与之前一致
ARG WITH_DOCKER_CLI=1
ARG WITH_NFTABLES=1
RUN apk add --no-cache ca-certificates tzdata curl bash fuse3 \
    && if [ "$WITH_DOCKER_CLI" = 1 ]; then apk add --no-cache docker-cli docker-cli-compose; fi \
    && if [ "$WITH_NFTABLES" = 1 ]; then \
        echo "@nft https://dl-cdn.alpinelinux.org/alpine/v3.21/main" >> /etc/apk/repositories \
        && apk add --no-cache nftables@nft iptables iptables-legacy ipset \
        && rm -f /usr/sbin/iptables /usr/sbin/iptables-save /usr/sbin/iptables-restore \
            /usr/sbin/ip6tables /usr/sbin/ip6tables-save /usr/sbin/ip6tables-restore; \
    fi
COPY --from=nftnew /out/ /usr/lib/gately/nft/
COPY --from=build /out/gately /usr/local/bin/gately
# 配置目录使用 /etc/gately，避免与迁移时沿用的 /data/... 挂载路径冲突
ENV GATELY_CONFIG_DIR=/etc/gately
VOLUME ["/etc/gately"]
EXPOSE 16680
ENTRYPOINT ["/usr/local/bin/gately"]

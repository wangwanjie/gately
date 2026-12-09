# 主备部署

Gately 没有内置集群功能。需要避免单点故障时，可以用两台 Gately 加 [keepalived](https://www.keepalived.org/) 做主备：keepalived 在两台机器之间漂移一个虚拟 IP（VIP），路由器的端口映射或 DNS 指向这个 VIP；主节点故障时，VIP 在数秒内转到备节点。也可以把 keepalived 换成已有的负载均衡器（HAProxy、云厂商负载均衡等）。

这套做法由三部分组成：

1. **健康检查**：`/api/health` 告诉 keepalived 或负载均衡器本机能否继续提供服务；
2. **配置同步**：主节点定时把站点、端口转发等共享配置复制到备节点，备节点通过 [声明式配置](/docs/guide/configuration#apply) 在重启时应用；
3. **证书**：备节点从主节点 [拉取证书](/docs/modules/ssl#url)，只有主节点签发与续期。

## 健康检查 {#health}

`GET /api/health` 无需登录。本机正常时返回 200 与 `{"status":"ok"}`，否则返回 503 与 `{"status":"unavailable"}`，响应中不含其他信息。

- 默认检查 Web 服务、端口转发与协议分流（未开启的模块跳过），任一模块有监听启动失败（端口被占用、证书无效等）即为不可用，与概览页的红色状态一致；
- `?modules=webservice,portforward` 改为检查列出的模块，列出的模块未开启或不存在时为不可用；`?modules=` 留空只检查进程与管理界面能否响应。未登录时只能列出 `webservice`、`portforward`、`protoroute`，其他模块返回 400；带任意有效的 API 令牌或登录会话时可以列出任意模块（如 `?modules=webservice,frp`）；
- 接口走管理端口，封禁、仅限内网访问与隐藏管理端口照常生效。设置了 [安全入口](/docs/guide/hardening) 时，请求需带任意有效的 [API 令牌](/docs/reference/api)（`Authorization: Bearer gtl_xxxx`），建议专门创建一个只勾选「监控指标（Prometheus）」只读权限的令牌。

```bash
curl -fsS http://127.0.0.1:16680/api/health
```

Docker Compose 中可作为容器健康检查（镜像自带 curl）：

```yaml
services:
  gately:
    healthcheck:
      test: ["CMD", "curl", "-fsS", "-o", "/dev/null", "http://127.0.0.1:16680/api/health"]
      interval: 30s
      timeout: 5s
      retries: 3
```

Docker 只会把容器标记为 unhealthy，不会自动重启；需要自动重启时配合 autoheal 等工具。

## 部署步骤

下面以两台局域网主机为例：主节点 `192.168.1.11`、备节点 `192.168.1.12`、VIP `192.168.1.10`，网卡 `eth0`，管理端口为默认的 16680。

### 1. 两台机器分别安装 Gately

两台各自安装并完成首次登录，管理员账号、API 令牌与全局设置各自独立。建议 Docker 部署使用 `network_mode: host`，或至少把 80、443 等数据面端口映射到宿主机全部地址。

Web 服务的监听地址留空（所有地址），不要填写 VIP 或某台机器的 IP：备节点在没有 VIP 时也要能监听成功，否则健康检查会一直不可用。站点后端填写两台机器都能访问到的地址，`127.0.0.1` 只在后端服务两台都有时才可用。

### 2. 配置同步

只在主节点修改共享配置。下面的脚本在主节点运行，比较文件内容，有变化时复制到备节点的声明式配置目录并重启备节点上的 Gately。需要主节点能以 SSH 密钥登录备节点，两边都装有 rsync。

```bash
#!/bin/sh
# 主节点运行：把共享配置同步到备节点，内容有变化时重启备节点上的 Gately
set -eu
SRC_DIR=/etc/gately                     # 主节点配置目录
PEER=root@192.168.1.12                  # 备节点 SSH 地址
APPLY_DIR=/etc/gately-shared            # 备节点的声明式配置目录
FILES="webservice.json portforward.json protoroute.json waf.json"
RESTART="systemctl restart gately"      # Docker 部署改为 docker restart gately

cd "${SRC_DIR}"
set --
for f in ${FILES}; do
  if [ -f "${f}" ]; then
    set -- "$@" "${f}"
  fi
done
if [ "$#" -eq 0 ]; then
  exit 0
fi
# -c 按内容比较，-i 只在有文件变化时输出
changed=$(rsync -ci --chmod=F600 "$@" "${PEER}:${APPLY_DIR}/")
if [ -n "${changed}" ]; then
  ssh "${PEER}" "${RESTART}"
fi
```

备节点先创建该目录：`install -d -m 700 /etc/gately-shared`。脚本用 cron 或 systemd timer 每分钟运行一次即可。备节点以 `-apply /etc/gately-shared` 启动（Docker 设置环境变量 `GATELY_APPLY_DIR` 并挂载该目录），每次启动时把目录里的文件覆盖到配置目录，旧内容保存在配置历史中。`APPLY_DIR` 与配置目录一样含有密钥，权限保持 0700。

同步的文件：

| 文件 | 内容 |
| --- | --- |
| `webservice.json` | Web 服务的监听、站点、访问控制、站点用户、导航面板；网页认证的签名密钥也在其中，访客在主节点的站点登录态切到备节点后仍然有效 |
| `portforward.json` | 端口转发规则 |
| `protoroute.json` | 协议分流规则 |
| `waf.json` | WAF 实例与规则 |

按需同步的文件：`guard.json`（入侵防护规则）、`knock.json`（端口敲门）、`fileusers.json` 与文件服务配置等。下面这些文件保持各自独立，不要同步：

- `account.json`、`tokens.json`、`gately.json`：管理员账号、令牌与全局设置（含管理端口），`-apply` 本来也拒绝覆盖前两个；
- `ssl.json`：证书由主节点签发，备节点用下一步的方式获取；
- `ddns.json`、`stun.json`、`cron.json`、`backup.json`、`notify.json`：定时任务与对外动作，两台同时运行会重复执行，只在主节点配置；
- Tailscale、NetBird、EasyTier、frp、cloudflared 等组网配置：其中含有节点身份，复制后两台机器会互相冲突；
- 运行数据：日志、访客审计、封禁列表、流量统计、`fwopen-*.json` 等。

备节点上对同步文件的修改会在下次同步时被覆盖，请在主节点修改后等待同步。

### 3. 证书

主节点照常签发与续期证书，建议使用 DNS-01 验证：HTTP-01 验证要求 VIP 恰好在主节点上。备节点为每张证书添加一条「从 URL 拉取」来源的证书，地址填主节点的：

```text
http://192.168.1.11:16680/api/ssl/certs/<证书标识>/download?type=pem
http://192.168.1.11:16680/api/ssl/certs/<证书标识>/download?type=key
```

请求头填 `Authorization: Bearer <主节点上的 API 令牌>`，令牌需要证书模块的写入权限（下载内容含私钥）。备节点每 30 分钟拉取一次，主节点离线时继续使用已有证书。站点按域名匹配证书，两台机器的证书标识不必相同。主节点启用了 [管理界面 HTTPS](/docs/guide/hardening) 时改用 `https://` 地址；下载内容含私钥，两台机器之间不是可信内网时务必使用 HTTPS。

### 4. keepalived

两台机器都安装 keepalived（Debian/Ubuntu：`apt install keepalived`），主节点的 `/etc/keepalived/keepalived.conf`：

```text
global_defs {
    script_user root
    enable_script_security
}

vrrp_script chk_gately {
    script "/usr/bin/curl -fsS -o /dev/null --max-time 2 http://127.0.0.1:16680/api/health"
    interval 2
    fall 2
    rise 2
}

vrrp_instance gately {
    state MASTER
    interface eth0
    virtual_router_id 51
    priority 150
    advert_int 1
    authentication {
        auth_type PASS
        auth_pass change-me
    }
    virtual_ipaddress {
        192.168.1.10/24
    }
    track_script {
        chk_gately
    }
}
```

备节点相同，把 `state` 改为 `BACKUP`、`priority` 改为 `100`。设置了安全入口时，在 curl 命令中加上 `-H 'Authorization: Bearer gtl_xxxx'`。漏带令牌时健康检查一直返回 404，该节点停在 FAULT 状态、不会接管 VIP。

健康检查连续失败 2 次（约 4 秒）后，主节点进入 FAULT 状态并释放 VIP，备节点接管；主节点恢复后 VIP 自动转回。最后把路由器的端口映射、内网 DNS 或 DDNS 记录指向 VIP `192.168.1.10`。

### 使用负载均衡器

已有 HAProxy 等负载均衡器时不需要 keepalived，把两台 Gately 作为后端，用健康检查接口判断是否可用。以 HTTPS 由 Gately 终结为例：

```text
backend gately_https
    mode tcp
    option httpchk GET /api/health
    http-check expect status 200
    server gately1 192.168.1.11:443 check port 16680 send-proxy-v2
    server gately2 192.168.1.12:443 check port 16680 send-proxy-v2 backup
```

`send-proxy-v2` 传递访客真实 IP，需要在 Gately 的监听上开启「接收 PROXY 协议」，并把负载均衡器加入可信 PROXY 来源。去掉 `backup` 即为两台同时接入流量；此时登录失败计数、封禁、WAF 计数等状态在两台之间不共享，同一访客的请求建议用会话保持固定到一台。

## 切换时的影响

- 已建立的连接（下载、WebSocket、TCP 转发）会断开，客户端重连后到达新节点；
- 站点网页认证的登录态继续有效；管理界面的登录态两台各自独立，请分别通过各自的地址管理；
- 备节点接管期间，DDNS、证书签发、定时任务、通知等只在主节点配置的功能不运行，主节点恢复后照常继续；
- 共享用户在备节点上自助修改的密码、注册的 Passkey 写在备节点本地，主节点恢复后的下一次同步会覆盖它们；
- 访客审计、日志与流量统计分别记录在各自的机器上。

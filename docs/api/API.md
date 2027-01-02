# Gately 管理 API

Gately 管理 API 用于脚本与自动化批量管理。

认证：在管理后台的“API 令牌”页创建令牌，请求头携带 `Authorization: Bearer gtl_xxxx`。

权限：每个令牌只拥有创建时勾选的权限，格式为 `<模块>:read` 或 `<模块>:write`，写权限包含读权限。账号、两步验证、令牌管理以及备份、恢复、重启、系统设置接口只能使用登录会话。

请求体使用 `Content-Type: application/json`，错误统一返回 `{"error": "说明"}`。

在「设置 → 功能模块」中关闭的模块不提供接口，请求其接口返回 403，运行中实例的接口文档也不再列出这些接口。定制构建（build.gately.cn）中没有编译进来的模块，请求其接口返回 404，说明为该模块未包含在此构建中，运行中实例的接口文档同样不列出。

官网：https://gately.cn

机器可读的描述见同目录的 `openapi.json`（OpenAPI 3.0）。

## 快速开始

```bash
# 查看系统状态（需要 status:read）
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/status

# 列出全部 DDNS 任务（需要 ddns:read）
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks

# 立即同步一个 DDNS 任务（需要 ddns:write，key 取自上一步返回的列表）
curl -X POST -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks/<key>/sync
```

## 权限

| 权限域 | 名称 | 可用权限 |
| --- | --- | --- |
| `portforward` | 端口转发 | `portforward:read`、`portforward:write` |
| `protoroute` | 协议分流 | `protoroute:read`、`protoroute:write` |
| `ddns` | 动态域名 | `ddns:read`、`ddns:write` |
| `stun` | STUN 穿透 | `stun:read`、`stun:write` |
| `tailscale` | Tailscale 组网 | `tailscale:read`、`tailscale:write` |
| `netbird` | NetBird 组网 | `netbird:read`、`netbird:write` |
| `easytier` | EasyTier 组网 | `easytier:read`、`easytier:write` |
| `wireguard` | WireGuard 组网 | `wireguard:read`、`wireguard:write` |
| `frp` | frp 内网穿透 | `frp:read`、`frp:write` |
| `cloudflared` | Cloudflare 隧道 | `cloudflared:read`、`cloudflared:write` |
| `ssl` | SSL 证书 | `ssl:read`、`ssl:write` |
| `waf` | WAF 防火墙 | `waf:read`、`waf:write` |
| `webservice` | Web 服务 | `webservice:read`、`webservice:write` |
| `guard` | 入侵防护 | `guard:read`、`guard:write` |
| `knock` | 端口敲门 | `knock:read`、`knock:write` |
| `wol` | 网络唤醒 | `wol:read`、`wol:write` |
| `webterminal` | Web 终端 | `webterminal:read`、`webterminal:write` |
| `cron` | 计划任务 | `cron:read`、`cron:write` |
| `docker` | Docker 管理 | `docker:read`、`docker:write` |
| `webdav` | WebDAV 服务 | `webdav:read`、`webdav:write` |
| `ftp` | FTP 服务 | `ftp:read`、`ftp:write` |
| `smb` | SMB 服务 | `smb:read`、`smb:write` |
| `filebrowser` | File Browser | `filebrowser:read`、`filebrowser:write` |
| `storage` | 存储挂载 | `storage:read`、`storage:write` |
| `rclone` | rclone 挂载 | `rclone:read`、`rclone:write` |
| `notify` | 通知中心 | `notify:read`、`notify:write` |
| `ntfy` | ntfy | `ntfy:read`、`ntfy:write` |
| `perf` | 性能监控 | `perf:read`、`perf:write` |
| `uptime` | 可用性监控 | `uptime:read`、`uptime:write` |
| `nettools` | 网络诊断 | `nettools:read`、`nettools:write` |
| `backup` | 配置备份 | `backup:read`、`backup:write` |
| `status` | 系统状态 | `status:read` |
| `logs` | 系统日志 | `logs:read` |
| `metrics` | 监控指标（Prometheus） | `metrics:read` |
| `import` | Lucky 配置导入 | `import:write` |
| `fileusers` | 文件服务共享用户 | `fileusers:read`、`fileusers:write` |
| `dnscreds` | DNS 服务商凭据 | `dnscreds:read`、`dnscreds:write` |

通配写法：`*:read` 表示全部模块只读，`*:write` 或 `*` 表示全部模块读写。

## 端口转发

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/portforward/logs` | `portforward:read` | 查看模块运行日志 |
| GET | `/api/portforward/logs/sources` | `portforward:read` | 列出模块日志的全部来源 |
| GET | `/api/portforward/logs/export` | `portforward:read` | 导出模块运行日志 |
| GET | `/api/portforward/logs/context` | `portforward:read` | 查看模块日志的前后文 |
| GET | `/api/portforward/logs/stats` | `portforward:read` | 模块日志异常概览 |
| GET | `/api/portforward/logs/debug` | `portforward:read` | 查看模块日志的临时调试状态 |
| POST | `/api/portforward/logs/debug` | `portforward:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/portforward/logs/debug` | `portforward:write` | 结束模块日志的临时调试 |
| DELETE | `/api/portforward/logs` | `portforward:write` | 清空模块运行日志 |
| GET | `/api/portforward/rules` | `portforward:read` | 获取端口转发规则列表 |
| POST | `/api/portforward/rules` | `portforward:write` | 新增端口转发规则 |
| POST | `/api/portforward/rules/{key}/copy` | `portforward:write` | 复制端口转发规则 |
| PUT | `/api/portforward/rules/{key}` | `portforward:write` | 修改端口转发规则 |
| DELETE | `/api/portforward/rules/{key}` | `portforward:write` | 删除端口转发规则 |
| PUT | `/api/portforward/rules/{key}/enable` | `portforward:write` | 启用或停用端口转发规则 |
| PUT | `/api/portforward/rules-order` | `portforward:write` | 调整端口转发规则排序 |
| PUT | `/api/portforward/rules-enable` | `portforward:write` | 批量启用或停用端口转发规则 |
| POST | `/api/portforward/rules-delete` | `portforward:write` | 批量删除端口转发规则 |
| PUT | `/api/portforward/rules-group` | `portforward:write` | 批量设置端口转发规则分组 |
| GET | `/api/portforward/settings` | `portforward:read` | 读取端口转发全局设置 |
| PUT | `/api/portforward/settings` | `portforward:write` | 保存端口转发全局设置 |

## 协议分流

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/protoroute/logs` | `protoroute:read` | 查看模块运行日志 |
| GET | `/api/protoroute/logs/sources` | `protoroute:read` | 列出模块日志的全部来源 |
| GET | `/api/protoroute/logs/export` | `protoroute:read` | 导出模块运行日志 |
| GET | `/api/protoroute/logs/context` | `protoroute:read` | 查看模块日志的前后文 |
| GET | `/api/protoroute/logs/stats` | `protoroute:read` | 模块日志异常概览 |
| GET | `/api/protoroute/logs/debug` | `protoroute:read` | 查看模块日志的临时调试状态 |
| POST | `/api/protoroute/logs/debug` | `protoroute:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/protoroute/logs/debug` | `protoroute:write` | 结束模块日志的临时调试 |
| DELETE | `/api/protoroute/logs` | `protoroute:write` | 清空模块运行日志 |
| GET | `/api/protoroute/rules` | `protoroute:read` | 获取协议分流规则列表 |
| POST | `/api/protoroute/rules` | `protoroute:write` | 新增协议分流规则 |
| POST | `/api/protoroute/rules/{key}/copy` | `protoroute:write` | 复制协议分流规则 |
| PUT | `/api/protoroute/rules/{key}` | `protoroute:write` | 修改协议分流规则 |
| DELETE | `/api/protoroute/rules/{key}` | `protoroute:write` | 删除协议分流规则 |
| PUT | `/api/protoroute/rules/{key}/enable` | `protoroute:write` | 启用或停用协议分流规则 |
| PUT | `/api/protoroute/rules-order` | `protoroute:write` | 调整协议分流规则排序 |
| PUT | `/api/protoroute/rules-enable` | `protoroute:write` | 批量启用或停用协议分流规则 |
| POST | `/api/protoroute/rules-delete` | `protoroute:write` | 批量删除协议分流规则 |
| PUT | `/api/protoroute/rules-group` | `protoroute:write` | 批量设置协议分流规则分组 |
| GET | `/api/protoroute/settings` | `protoroute:read` | 读取协议分流全局设置 |
| PUT | `/api/protoroute/settings` | `protoroute:write` | 保存协议分流全局设置 |

## 动态域名

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/ddns/logs` | `ddns:read` | 查看模块运行日志 |
| GET | `/api/ddns/logs/sources` | `ddns:read` | 列出模块日志的全部来源 |
| GET | `/api/ddns/logs/export` | `ddns:read` | 导出模块运行日志 |
| GET | `/api/ddns/logs/context` | `ddns:read` | 查看模块日志的前后文 |
| GET | `/api/ddns/logs/stats` | `ddns:read` | 模块日志异常概览 |
| GET | `/api/ddns/logs/debug` | `ddns:read` | 查看模块日志的临时调试状态 |
| POST | `/api/ddns/logs/debug` | `ddns:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/ddns/logs/debug` | `ddns:write` | 结束模块日志的临时调试 |
| DELETE | `/api/ddns/logs` | `ddns:write` | 清空模块运行日志 |
| GET | `/api/ddns/tasks` | `ddns:read` | 获取DDNS 任务列表 |
| POST | `/api/ddns/tasks` | `ddns:write` | 新增DDNS 任务 |
| POST | `/api/ddns/tasks/{key}/copy` | `ddns:write` | 复制DDNS 任务 |
| PUT | `/api/ddns/tasks/{key}` | `ddns:write` | 修改DDNS 任务 |
| DELETE | `/api/ddns/tasks/{key}` | `ddns:write` | 删除DDNS 任务 |
| PUT | `/api/ddns/tasks/{key}/enable` | `ddns:write` | 启用或停用DDNS 任务 |
| PUT | `/api/ddns/tasks-order` | `ddns:write` | 调整DDNS 任务排序 |
| PUT | `/api/ddns/tasks-enable` | `ddns:write` | 批量启用或停用DDNS 任务 |
| POST | `/api/ddns/tasks-delete` | `ddns:write` | 批量删除DDNS 任务 |
| PUT | `/api/ddns/tasks-group` | `ddns:write` | 批量设置DDNS 任务分组 |
| GET | `/api/ddns/tasks/{key}/secrets` | `ddns:write` | 查看密钥明文 |
| POST | `/api/ddns/tasks/{key}/sync` | `ddns:write` | 立即同步一个 DDNS 任务 |
| DELETE | `/api/ddns/tasks/{key}/records/{rec}` | `ddns:write` | 删除 DDNS 任务中的一条记录 |
| POST | `/api/ddns/tasks/{key}/remote-delete` | `ddns:write` | 从 DNS 服务商删除 DDNS 任务中的解析记录 |
| PUT | `/api/ddns/tasks/{key}/records-layout` | `ddns:write` | 调整任务内解析记录的顺序与分组 |
| GET | `/api/ddns/providers` | `ddns:read` | 列出支持的 DNS 服务商及其所需参数 |
| GET | `/api/ddns/netinterfaces` | `ddns:read` | 列出本机网卡及地址 |
| GET | `/api/ddns/dhcpv6-leases` | `ddns:read` | 列出 OpenWrt 上 odhcpd 当前的 DHCPv6 租约设备（按 DUID 汇总） |
| POST | `/api/ddns/iptest` | `ddns:write` | 测试获取公网 IP |
| POST | `/api/ddns/test-webhook` | 仅登录会话 | 用（可以尚未保存的）任务配置测试调用一次 Webhook，返回变量取值、渲染后的请求与响应 |
| GET | `/api/ddns/defaults` | `ddns:read` | 读取 DDNS 默认值 |
| GET | `/api/ddns/settings` | `ddns:read` | 读取 DDNS 全局设置 |
| PUT | `/api/ddns/settings` | `ddns:write` | 保存 DDNS 全局设置 |

## STUN 穿透

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/stun/logs` | `stun:read` | 查看模块运行日志 |
| GET | `/api/stun/logs/sources` | `stun:read` | 列出模块日志的全部来源 |
| GET | `/api/stun/logs/export` | `stun:read` | 导出模块运行日志 |
| GET | `/api/stun/logs/context` | `stun:read` | 查看模块日志的前后文 |
| GET | `/api/stun/logs/stats` | `stun:read` | 模块日志异常概览 |
| GET | `/api/stun/logs/debug` | `stun:read` | 查看模块日志的临时调试状态 |
| POST | `/api/stun/logs/debug` | `stun:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/stun/logs/debug` | `stun:write` | 结束模块日志的临时调试 |
| DELETE | `/api/stun/logs` | `stun:write` | 清空模块运行日志 |
| GET | `/api/stun/rules` | `stun:read` | 获取STUN 规则列表 |
| POST | `/api/stun/rules` | `stun:write` | 新增STUN 规则 |
| POST | `/api/stun/rules/{key}/copy` | `stun:write` | 复制STUN 规则 |
| PUT | `/api/stun/rules/{key}` | `stun:write` | 修改STUN 规则 |
| DELETE | `/api/stun/rules/{key}` | `stun:write` | 删除STUN 规则 |
| PUT | `/api/stun/rules/{key}/enable` | `stun:write` | 启用或停用STUN 规则 |
| PUT | `/api/stun/rules-order` | `stun:write` | 调整STUN 规则排序 |
| PUT | `/api/stun/rules-enable` | `stun:write` | 批量启用或停用STUN 规则 |
| POST | `/api/stun/rules-delete` | `stun:write` | 批量删除STUN 规则 |
| PUT | `/api/stun/rules-group` | `stun:write` | 批量设置STUN 规则分组 |
| POST | `/api/stun/rules/{key}/restart` | `stun:write` | 重启一条 STUN 规则 |
| GET | `/api/stun/netinterfaces` | `stun:read` | 列出本机网卡及地址 |
| GET | `/api/stun/settings` | `stun:read` | 读取 STUN 全局设置 |
| PUT | `/api/stun/settings` | `stun:write` | 保存 STUN 全局设置 |
| POST | `/api/stun/test-hook` | 仅登录会话 | 用（可以尚未保存的）配置测试调用一次 Webhook 或执行一次脚本，返回变量取值、请求与响应或脚本输出 |

## Tailscale 组网

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/tailscale/logs` | `tailscale:read` | 查看模块运行日志 |
| GET | `/api/tailscale/logs/sources` | `tailscale:read` | 列出模块日志的全部来源 |
| GET | `/api/tailscale/logs/export` | `tailscale:read` | 导出模块运行日志 |
| GET | `/api/tailscale/logs/context` | `tailscale:read` | 查看模块日志的前后文 |
| GET | `/api/tailscale/logs/stats` | `tailscale:read` | 模块日志异常概览 |
| GET | `/api/tailscale/logs/debug` | `tailscale:read` | 查看模块日志的临时调试状态 |
| POST | `/api/tailscale/logs/debug` | `tailscale:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/tailscale/logs/debug` | `tailscale:write` | 结束模块日志的临时调试 |
| DELETE | `/api/tailscale/logs` | `tailscale:write` | 清空模块运行日志 |
| GET | `/api/tailscale/instances` | `tailscale:read` | 获取Tailscale 实例列表 |
| POST | `/api/tailscale/instances` | `tailscale:write` | 新增 Tailscale 实例 |
| POST | `/api/tailscale/instances/{key}/copy` | `tailscale:write` | 复制Tailscale 实例 |
| PUT | `/api/tailscale/instances/{key}` | `tailscale:write` | 修改Tailscale 实例 |
| DELETE | `/api/tailscale/instances/{key}` | `tailscale:write` | 删除Tailscale 实例 |
| PUT | `/api/tailscale/instances/{key}/enable` | `tailscale:write` | 启用或停用Tailscale 实例 |
| PUT | `/api/tailscale/instances-order` | `tailscale:write` | 调整Tailscale 实例排序 |
| PUT | `/api/tailscale/instances-enable` | `tailscale:write` | 批量启用或停用Tailscale 实例 |
| POST | `/api/tailscale/instances-delete` | `tailscale:write` | 批量删除Tailscale 实例 |
| PUT | `/api/tailscale/instances-group` | `tailscale:write` | 批量设置Tailscale 实例分组 |
| GET | `/api/tailscale/instances/{key}/secrets` | `tailscale:write` | 查看密钥明文 |
| GET | `/api/tailscale/status` | `tailscale:read` | 查看全部 Tailscale 实例的连接状态 |
| GET | `/api/tailscale/instances/{key}/status` | `tailscale:read` | 查看 Tailscale 实例的连接状态 |
| POST | `/api/tailscale/instances/{key}/restart` | `tailscale:write` | 重启 Tailscale 实例 |
| POST | `/api/tailscale/instances/{key}/logout` | `tailscale:write` | 退出 Tailscale 实例的登录 |
| GET | `/api/tailscale/instances/{key}/serve` | `tailscale:read` | 查看实例的 Serve / Funnel 规则与生效情况 |
| PUT | `/api/tailscale/instances/{key}/serve` | `tailscale:write` | 保存实例的 Serve / Funnel 规则并应用 |
| GET | `/api/tailscale/instances/{key}/services` | `tailscale:read` | 查看实例发布的 Tailscale Services 与状态 |
| PUT | `/api/tailscale/instances/{key}/services` | `tailscale:write` | 保存实例发布的 Tailscale Services 并应用 |
| POST | `/api/tailscale/instances/{key}/services/sync` | `tailscale:write` | 立即重新同步 Service 定义，包括重试删除失败的定义 |
| POST | `/api/tailscale/instances/{key}/services/{name}/claim` | `tailscale:write` | 接管已有的同名 Service 定义，之后由该实例更新，删除 Service 时一并删除 |
| POST | `/api/tailscale/instances/{key}/services/{name}/keep-definition` | `tailscale:write` | 放弃删除 Service 定义，把它保留在 tailnet 中 |
| GET | `/api/tailscale/settings` | `tailscale:read` | 读取 Tailscale 程序设置 |
| PUT | `/api/tailscale/settings` | 仅登录会话 | 保存 Tailscale 程序设置 |
| GET | `/api/tailscale/install` | `tailscale:read` | 查看托管程序的安装信息与进度 |
| POST | `/api/tailscale/install` | `tailscale:write` | 在线安装或更新托管程序 |
| POST | `/api/tailscale/install/check` | `tailscale:write` | 检查托管程序的更新 |
| POST | `/api/tailscale/install/rollback` | `tailscale:write` | 切换到保存的旧版本 |
| DELETE | `/api/tailscale/install` | `tailscale:write` | 卸载托管程序 |
| DELETE | `/api/tailscale/install/backups/{id}` | `tailscale:write` | 删除保存的旧版本 |
| POST | `/api/tailscale/reset` | `tailscale:write` | 恢复模块默认配置 |

## NetBird 组网

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/netbird/logs` | `netbird:read` | 查看模块运行日志 |
| GET | `/api/netbird/logs/sources` | `netbird:read` | 列出模块日志的全部来源 |
| GET | `/api/netbird/logs/export` | `netbird:read` | 导出模块运行日志 |
| GET | `/api/netbird/logs/context` | `netbird:read` | 查看模块日志的前后文 |
| GET | `/api/netbird/logs/stats` | `netbird:read` | 模块日志异常概览 |
| GET | `/api/netbird/logs/debug` | `netbird:read` | 查看模块日志的临时调试状态 |
| POST | `/api/netbird/logs/debug` | `netbird:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/netbird/logs/debug` | `netbird:write` | 结束模块日志的临时调试 |
| DELETE | `/api/netbird/logs` | `netbird:write` | 清空模块运行日志 |
| GET | `/api/netbird/instances` | `netbird:read` | 获取NetBird 实例列表 |
| POST | `/api/netbird/instances` | `netbird:write` | 新增 NetBird 实例 |
| POST | `/api/netbird/instances/{key}/copy` | `netbird:write` | 复制NetBird 实例 |
| PUT | `/api/netbird/instances/{key}` | `netbird:write` | 修改NetBird 实例 |
| DELETE | `/api/netbird/instances/{key}` | `netbird:write` | 删除NetBird 实例 |
| PUT | `/api/netbird/instances/{key}/enable` | `netbird:write` | 启用或停用NetBird 实例 |
| PUT | `/api/netbird/instances-order` | `netbird:write` | 调整NetBird 实例排序 |
| PUT | `/api/netbird/instances-enable` | `netbird:write` | 批量启用或停用NetBird 实例 |
| POST | `/api/netbird/instances-delete` | `netbird:write` | 批量删除NetBird 实例 |
| PUT | `/api/netbird/instances-group` | `netbird:write` | 批量设置NetBird 实例分组 |
| GET | `/api/netbird/instances/{key}/secrets` | `netbird:write` | 查看密钥明文 |
| GET | `/api/netbird/status` | `netbird:read` | 查看全部 NetBird 实例的连接状态 |
| GET | `/api/netbird/instances/{key}/status` | `netbird:read` | 查看 NetBird 实例的连接状态 |
| POST | `/api/netbird/instances/{key}/restart` | `netbird:write` | 重启 NetBird 实例 |
| POST | `/api/netbird/instances/{key}/logout` | `netbird:write` | 退出 NetBird 实例的登录 |
| GET | `/api/netbird/settings` | `netbird:read` | 读取 NetBird 程序设置 |
| PUT | `/api/netbird/settings` | 仅登录会话 | 保存 NetBird 程序设置 |
| GET | `/api/netbird/install` | `netbird:read` | 查看托管程序的安装信息与进度 |
| POST | `/api/netbird/install` | `netbird:write` | 在线安装或更新托管程序 |
| POST | `/api/netbird/install/check` | `netbird:write` | 检查托管程序的更新 |
| POST | `/api/netbird/install/rollback` | `netbird:write` | 切换到保存的旧版本 |
| DELETE | `/api/netbird/install` | `netbird:write` | 卸载托管程序 |
| DELETE | `/api/netbird/install/backups/{id}` | `netbird:write` | 删除保存的旧版本 |
| POST | `/api/netbird/reset` | `netbird:write` | 恢复模块默认配置 |

## EasyTier 组网

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/easytier/logs` | `easytier:read` | 查看模块运行日志 |
| GET | `/api/easytier/logs/sources` | `easytier:read` | 列出模块日志的全部来源 |
| GET | `/api/easytier/logs/export` | `easytier:read` | 导出模块运行日志 |
| GET | `/api/easytier/logs/context` | `easytier:read` | 查看模块日志的前后文 |
| GET | `/api/easytier/logs/stats` | `easytier:read` | 模块日志异常概览 |
| GET | `/api/easytier/logs/debug` | `easytier:read` | 查看模块日志的临时调试状态 |
| POST | `/api/easytier/logs/debug` | `easytier:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/easytier/logs/debug` | `easytier:write` | 结束模块日志的临时调试 |
| DELETE | `/api/easytier/logs` | `easytier:write` | 清空模块运行日志 |
| GET | `/api/easytier/instances` | `easytier:read` | 获取EasyTier 实例列表 |
| POST | `/api/easytier/instances` | `easytier:write` | 新增 EasyTier 实例 |
| POST | `/api/easytier/instances/{key}/copy` | `easytier:write` | 复制EasyTier 实例 |
| PUT | `/api/easytier/instances/{key}` | `easytier:write` | 修改EasyTier 实例 |
| DELETE | `/api/easytier/instances/{key}` | `easytier:write` | 删除EasyTier 实例 |
| PUT | `/api/easytier/instances/{key}/enable` | `easytier:write` | 启用或停用EasyTier 实例 |
| PUT | `/api/easytier/instances-order` | `easytier:write` | 调整EasyTier 实例排序 |
| PUT | `/api/easytier/instances-enable` | `easytier:write` | 批量启用或停用EasyTier 实例 |
| POST | `/api/easytier/instances-delete` | `easytier:write` | 批量删除EasyTier 实例 |
| PUT | `/api/easytier/instances-group` | `easytier:write` | 批量设置EasyTier 实例分组 |
| GET | `/api/easytier/instances/{key}/secrets` | `easytier:write` | 查看密钥明文 |
| GET | `/api/easytier/status` | `easytier:read` | 查看全部 EasyTier 实例的运行状态 |
| GET | `/api/easytier/instances/{key}/status` | `easytier:read` | 查看 EasyTier 实例的运行状态 |
| POST | `/api/easytier/instances/{key}/restart` | `easytier:write` | 重启 EasyTier 实例 |
| GET | `/api/easytier/settings` | `easytier:read` | 读取 EasyTier 程序设置 |
| PUT | `/api/easytier/settings` | 仅登录会话 | 保存 EasyTier 程序设置 |
| GET | `/api/easytier/install` | `easytier:read` | 查看托管程序的安装信息与进度 |
| POST | `/api/easytier/install` | `easytier:write` | 在线安装或更新托管程序 |
| POST | `/api/easytier/install/check` | `easytier:write` | 检查托管程序的更新 |
| POST | `/api/easytier/install/rollback` | `easytier:write` | 切换到保存的旧版本 |
| DELETE | `/api/easytier/install` | `easytier:write` | 卸载托管程序 |
| DELETE | `/api/easytier/install/backups/{id}` | `easytier:write` | 删除保存的旧版本 |
| POST | `/api/easytier/reset` | `easytier:write` | 恢复模块默认配置 |

## WireGuard 组网

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/wireguard/logs` | `wireguard:read` | 查看模块运行日志 |
| GET | `/api/wireguard/logs/sources` | `wireguard:read` | 列出模块日志的全部来源 |
| GET | `/api/wireguard/logs/export` | `wireguard:read` | 导出模块运行日志 |
| GET | `/api/wireguard/logs/context` | `wireguard:read` | 查看模块日志的前后文 |
| GET | `/api/wireguard/logs/stats` | `wireguard:read` | 模块日志异常概览 |
| GET | `/api/wireguard/logs/debug` | `wireguard:read` | 查看模块日志的临时调试状态 |
| POST | `/api/wireguard/logs/debug` | `wireguard:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/wireguard/logs/debug` | `wireguard:write` | 结束模块日志的临时调试 |
| DELETE | `/api/wireguard/logs` | `wireguard:write` | 清空模块运行日志 |
| GET | `/api/wireguard/instances` | `wireguard:read` | 获取WireGuard 网卡列表 |
| POST | `/api/wireguard/instances` | `wireguard:write` | 新增 WireGuard 网卡 |
| POST | `/api/wireguard/instances/{key}/copy` | `wireguard:write` | 复制WireGuard 网卡 |
| PUT | `/api/wireguard/instances/{key}` | `wireguard:write` | 修改WireGuard 网卡 |
| DELETE | `/api/wireguard/instances/{key}` | `wireguard:write` | 删除WireGuard 网卡 |
| PUT | `/api/wireguard/instances/{key}/enable` | `wireguard:write` | 启用或停用WireGuard 网卡 |
| PUT | `/api/wireguard/instances-order` | `wireguard:write` | 调整WireGuard 网卡排序 |
| PUT | `/api/wireguard/instances-enable` | `wireguard:write` | 批量启用或停用WireGuard 网卡 |
| POST | `/api/wireguard/instances-delete` | `wireguard:write` | 批量删除WireGuard 网卡 |
| PUT | `/api/wireguard/instances-group` | `wireguard:write` | 批量设置WireGuard 网卡分组 |
| GET | `/api/wireguard/instances/{key}/secrets` | `wireguard:write` | 查看密钥明文 |
| GET | `/api/wireguard/status` | `wireguard:read` | 查看全部 WireGuard 网卡的运行状态 |
| GET | `/api/wireguard/instances/{key}/status` | `wireguard:read` | 查看 WireGuard 网卡的运行状态 |
| POST | `/api/wireguard/instances/{key}/restart` | `wireguard:write` | 重建 WireGuard 网卡 |
| GET | `/api/wireguard/instances/{key}/peers/{peer}/config` | `wireguard:write` | 导出对端的配置文件 |
| POST | `/api/wireguard/keypair` | `wireguard:write` | 生成 WireGuard 密钥对 |
| POST | `/api/wireguard/psk` | `wireguard:write` | 生成预共享密钥 |
| POST | `/api/wireguard/reset` | `wireguard:write` | 恢复模块默认配置 |

## frp 内网穿透

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/frp/logs` | `frp:read` | 查看模块运行日志 |
| GET | `/api/frp/logs/sources` | `frp:read` | 列出模块日志的全部来源 |
| GET | `/api/frp/logs/export` | `frp:read` | 导出模块运行日志 |
| GET | `/api/frp/logs/context` | `frp:read` | 查看模块日志的前后文 |
| GET | `/api/frp/logs/stats` | `frp:read` | 模块日志异常概览 |
| GET | `/api/frp/logs/debug` | `frp:read` | 查看模块日志的临时调试状态 |
| POST | `/api/frp/logs/debug` | `frp:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/frp/logs/debug` | `frp:write` | 结束模块日志的临时调试 |
| DELETE | `/api/frp/logs` | `frp:write` | 清空模块运行日志 |
| GET | `/api/frp/clients` | `frp:read` | 获取frp 客户端列表 |
| POST | `/api/frp/clients` | `frp:write` | 新增frp 客户端 |
| POST | `/api/frp/clients/{key}/copy` | `frp:write` | 复制frp 客户端 |
| PUT | `/api/frp/clients/{key}` | `frp:write` | 修改frp 客户端 |
| DELETE | `/api/frp/clients/{key}` | `frp:write` | 删除frp 客户端 |
| PUT | `/api/frp/clients/{key}/enable` | `frp:write` | 启用或停用frp 客户端 |
| PUT | `/api/frp/clients-order` | `frp:write` | 调整frp 客户端排序 |
| PUT | `/api/frp/clients-enable` | `frp:write` | 批量启用或停用frp 客户端 |
| POST | `/api/frp/clients-delete` | `frp:write` | 批量删除frp 客户端 |
| PUT | `/api/frp/clients-group` | `frp:write` | 批量设置frp 客户端分组 |
| GET | `/api/frp/clients/{key}/secrets` | `frp:write` | 查看密钥明文 |
| GET | `/api/frp/servers` | `frp:read` | 获取frp 服务端列表 |
| POST | `/api/frp/servers` | `frp:write` | 新增frp 服务端 |
| POST | `/api/frp/servers/{key}/copy` | `frp:write` | 复制frp 服务端 |
| PUT | `/api/frp/servers/{key}` | `frp:write` | 修改frp 服务端 |
| DELETE | `/api/frp/servers/{key}` | `frp:write` | 删除frp 服务端 |
| PUT | `/api/frp/servers/{key}/enable` | `frp:write` | 启用或停用frp 服务端 |
| PUT | `/api/frp/servers-order` | `frp:write` | 调整frp 服务端排序 |
| PUT | `/api/frp/servers-enable` | `frp:write` | 批量启用或停用frp 服务端 |
| POST | `/api/frp/servers-delete` | `frp:write` | 批量删除frp 服务端 |
| PUT | `/api/frp/servers-group` | `frp:write` | 批量设置frp 服务端分组 |
| GET | `/api/frp/servers/{key}/secrets` | `frp:write` | 查看密钥明文 |
| GET | `/api/frp/proxies` | `frp:read` | 获取frp 代理列表 |
| POST | `/api/frp/proxies` | `frp:write` | 新增frp 代理 |
| POST | `/api/frp/proxies/{key}/copy` | `frp:write` | 复制frp 代理 |
| PUT | `/api/frp/proxies/{key}` | `frp:write` | 修改frp 代理 |
| DELETE | `/api/frp/proxies/{key}` | `frp:write` | 删除frp 代理 |
| PUT | `/api/frp/proxies/{key}/enable` | `frp:write` | 启用或停用frp 代理 |
| PUT | `/api/frp/proxies-order` | `frp:write` | 调整frp 代理排序 |
| PUT | `/api/frp/proxies-enable` | `frp:write` | 批量启用或停用frp 代理 |
| POST | `/api/frp/proxies-delete` | `frp:write` | 批量删除frp 代理 |
| PUT | `/api/frp/proxies-group` | `frp:write` | 批量设置frp 代理分组 |
| GET | `/api/frp/proxies/{key}/secrets` | `frp:write` | 查看密钥明文 |
| POST | `/api/frp/import` | `frp:write` | 导入已有的 frpc / frps 配置（支持旧版 ini 与新版 toml）；apply 为 false 时仅预览 |
| GET | `/api/frp/status` | `frp:read` | 读取全部已启用实例的运行状态（frpc 各代理状态与 frps 概要） |
| GET | `/api/frp/servers/{key}/status` | `frp:read` | 读取 frps 实例的代理、客户端与用户连接来源 |
| GET | `/api/frp/install` | `frp:read` | 查看托管程序的安装信息与进度 |
| POST | `/api/frp/install` | `frp:write` | 在线安装或更新托管程序 |
| POST | `/api/frp/install/check` | `frp:write` | 检查托管程序的更新 |
| POST | `/api/frp/install/rollback` | `frp:write` | 切换到保存的旧版本 |
| DELETE | `/api/frp/install` | `frp:write` | 卸载托管程序 |
| DELETE | `/api/frp/install/backups/{id}` | `frp:write` | 删除保存的旧版本 |
| POST | `/api/frp/clients/{key}/restart` | `frp:write` | 重启 frpc 实例 |
| POST | `/api/frp/servers/{key}/restart` | `frp:write` | 重启 frps 实例 |
| GET | `/api/frp/settings` | `frp:read` | 读取程序路径与版本 |
| PUT | `/api/frp/settings` | `frp:write` | 保存程序路径 |
| POST | `/api/frp/reset` | `frp:write` | 恢复模块默认配置 |

## Cloudflare 隧道

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/cloudflared/logs` | `cloudflared:read` | 查看模块运行日志 |
| GET | `/api/cloudflared/logs/sources` | `cloudflared:read` | 列出模块日志的全部来源 |
| GET | `/api/cloudflared/logs/export` | `cloudflared:read` | 导出模块运行日志 |
| GET | `/api/cloudflared/logs/context` | `cloudflared:read` | 查看模块日志的前后文 |
| GET | `/api/cloudflared/logs/stats` | `cloudflared:read` | 模块日志异常概览 |
| GET | `/api/cloudflared/logs/debug` | `cloudflared:read` | 查看模块日志的临时调试状态 |
| POST | `/api/cloudflared/logs/debug` | `cloudflared:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/cloudflared/logs/debug` | `cloudflared:write` | 结束模块日志的临时调试 |
| DELETE | `/api/cloudflared/logs` | `cloudflared:write` | 清空模块运行日志 |
| GET | `/api/cloudflared/tunnels` | `cloudflared:read` | 获取Cloudflare 隧道列表 |
| POST | `/api/cloudflared/tunnels` | `cloudflared:write` | 新增Cloudflare 隧道 |
| POST | `/api/cloudflared/tunnels/{key}/copy` | `cloudflared:write` | 复制Cloudflare 隧道 |
| PUT | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | 修改Cloudflare 隧道 |
| DELETE | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | 删除Cloudflare 隧道 |
| PUT | `/api/cloudflared/tunnels/{key}/enable` | `cloudflared:write` | 启用或停用Cloudflare 隧道 |
| PUT | `/api/cloudflared/tunnels-order` | `cloudflared:write` | 调整Cloudflare 隧道排序 |
| PUT | `/api/cloudflared/tunnels-enable` | `cloudflared:write` | 批量启用或停用Cloudflare 隧道 |
| POST | `/api/cloudflared/tunnels-delete` | `cloudflared:write` | 批量删除Cloudflare 隧道 |
| PUT | `/api/cloudflared/tunnels-group` | `cloudflared:write` | 批量设置Cloudflare 隧道分组 |
| GET | `/api/cloudflared/tunnels/{key}/secrets` | `cloudflared:write` | 查看密钥明文 |
| POST | `/api/cloudflared/tunnels/{key}/restart` | `cloudflared:write` | 重启一条 Cloudflare 隧道 |
| GET | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:read` | 读取令牌隧道的路由规则 |
| PUT | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:write` | 保存令牌隧道的路由规则 |
| GET | `/api/cloudflared/settings` | `cloudflared:read` | 读取 Cloudflare 隧道设置 |
| PUT | `/api/cloudflared/settings` | `cloudflared:write` | 保存 Cloudflare 隧道设置 |
| GET | `/api/cloudflared/install` | `cloudflared:read` | 查看托管程序的安装信息与进度 |
| POST | `/api/cloudflared/install` | `cloudflared:write` | 在线安装或更新托管程序 |
| POST | `/api/cloudflared/install/check` | `cloudflared:write` | 检查托管程序的更新 |
| POST | `/api/cloudflared/install/rollback` | `cloudflared:write` | 切换到保存的旧版本 |
| DELETE | `/api/cloudflared/install` | `cloudflared:write` | 卸载托管程序 |
| DELETE | `/api/cloudflared/install/backups/{id}` | `cloudflared:write` | 删除保存的旧版本 |
| POST | `/api/cloudflared/reset` | `cloudflared:write` | 恢复模块默认配置 |

## SSL 证书

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/ssl/logs` | `ssl:read` | 查看模块运行日志 |
| GET | `/api/ssl/logs/sources` | `ssl:read` | 列出模块日志的全部来源 |
| GET | `/api/ssl/logs/export` | `ssl:read` | 导出模块运行日志 |
| GET | `/api/ssl/logs/context` | `ssl:read` | 查看模块日志的前后文 |
| GET | `/api/ssl/logs/stats` | `ssl:read` | 模块日志异常概览 |
| GET | `/api/ssl/logs/debug` | `ssl:read` | 查看模块日志的临时调试状态 |
| POST | `/api/ssl/logs/debug` | `ssl:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/ssl/logs/debug` | `ssl:write` | 结束模块日志的临时调试 |
| DELETE | `/api/ssl/logs` | `ssl:write` | 清空模块运行日志 |
| GET | `/api/ssl/certs` | `ssl:read` | 获取证书列表 |
| POST | `/api/ssl/certs` | `ssl:write` | 新增证书 |
| POST | `/api/ssl/certs/{key}/copy` | `ssl:write` | 复制证书 |
| PUT | `/api/ssl/certs/{key}` | `ssl:write` | 修改证书 |
| DELETE | `/api/ssl/certs/{key}` | `ssl:write` | 删除证书 |
| PUT | `/api/ssl/certs/{key}/enable` | `ssl:write` | 启用或停用证书 |
| PUT | `/api/ssl/certs-order` | `ssl:write` | 调整证书排序 |
| PUT | `/api/ssl/certs-enable` | `ssl:write` | 批量启用或停用证书 |
| POST | `/api/ssl/certs-delete` | `ssl:write` | 批量删除证书 |
| PUT | `/api/ssl/certs-group` | `ssl:write` | 批量设置证书分组 |
| GET | `/api/ssl/certs/{key}/secrets` | `ssl:write` | 查看密钥明文 |
| POST | `/api/ssl/certs/{key}/renew` | `ssl:write` | 立即签发或续期证书 |
| GET | `/api/ssl/certs/{key}/download` | `ssl:write` | 下载证书与私钥 |
| POST | `/api/ssl/certs/{key}/deploy` | `ssl:write` | 立即部署证书 |
| POST | `/api/ssl/test-script` | `ssl:write` | 用（可以尚未保存的）映射设置测试执行一次证书变化脚本，返回变量取值、退出码与输出 |
| GET | `/api/ssl/deploy-targets` | `ssl:read` | 列出可选的部署目标 |
| GET | `/api/ssl/fnos-certs` | `ssl:read` | 列出飞牛系统证书 |
| GET | `/api/ssl/providers` | `ssl:read` | 列出支持的 DNS 验证服务商 |
| GET | `/api/ssl/settings` | `ssl:read` | 读取证书全局设置 |
| PUT | `/api/ssl/settings` | `ssl:write` | 保存证书全局设置 |

## WAF 防火墙

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/waf/logs` | `waf:read` | 查看模块运行日志 |
| GET | `/api/waf/logs/sources` | `waf:read` | 列出模块日志的全部来源 |
| GET | `/api/waf/logs/export` | `waf:read` | 导出模块运行日志 |
| GET | `/api/waf/logs/context` | `waf:read` | 查看模块日志的前后文 |
| GET | `/api/waf/logs/stats` | `waf:read` | 模块日志异常概览 |
| GET | `/api/waf/logs/debug` | `waf:read` | 查看模块日志的临时调试状态 |
| POST | `/api/waf/logs/debug` | `waf:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/waf/logs/debug` | `waf:write` | 结束模块日志的临时调试 |
| DELETE | `/api/waf/logs` | `waf:write` | 清空模块运行日志 |
| GET | `/api/waf/instances` | `waf:read` | 获取WAF 实例列表 |
| POST | `/api/waf/instances` | `waf:write` | 新增WAF 实例 |
| POST | `/api/waf/instances/{key}/copy` | `waf:write` | 复制WAF 实例 |
| PUT | `/api/waf/instances/{key}` | `waf:write` | 修改WAF 实例 |
| DELETE | `/api/waf/instances/{key}` | `waf:write` | 删除WAF 实例 |
| PUT | `/api/waf/instances/{key}/enable` | `waf:write` | 启用或停用WAF 实例 |
| PUT | `/api/waf/instances-order` | `waf:write` | 调整WAF 实例排序 |
| PUT | `/api/waf/instances-enable` | `waf:write` | 批量启用或停用WAF 实例 |
| POST | `/api/waf/instances-delete` | `waf:write` | 批量删除WAF 实例 |
| PUT | `/api/waf/instances-group` | `waf:write` | 批量设置WAF 实例分组 |
| POST | `/api/waf/safeline/test` | `waf:write` | 测试雷池检测引擎 |
| GET | `/api/waf/crs` | `waf:read` | 列出 OWASP CRS 规则文件 |
| GET | `/api/waf/crs/{file}` | `waf:read` | 读取一个 CRS 规则文件 |

## Web 服务

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/webservice/logs` | `webservice:read` | 查看模块运行日志 |
| GET | `/api/webservice/logs/sources` | `webservice:read` | 列出模块日志的全部来源 |
| GET | `/api/webservice/logs/export` | `webservice:read` | 导出模块运行日志 |
| GET | `/api/webservice/logs/context` | `webservice:read` | 查看模块日志的前后文 |
| GET | `/api/webservice/logs/stats` | `webservice:read` | 模块日志异常概览 |
| GET | `/api/webservice/logs/debug` | `webservice:read` | 查看模块日志的临时调试状态 |
| POST | `/api/webservice/logs/debug` | `webservice:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/webservice/logs/debug` | `webservice:write` | 结束模块日志的临时调试 |
| DELETE | `/api/webservice/logs` | `webservice:write` | 清空模块运行日志 |
| GET | `/api/webservice/listeners` | `webservice:read` | 获取Web 服务监听列表 |
| POST | `/api/webservice/listeners` | `webservice:write` | 新增Web 服务监听 |
| POST | `/api/webservice/listeners/{key}/copy` | `webservice:write` | 复制Web 服务监听 |
| PUT | `/api/webservice/listeners/{key}` | `webservice:write` | 修改Web 服务监听 |
| DELETE | `/api/webservice/listeners/{key}` | `webservice:write` | 删除Web 服务监听 |
| PUT | `/api/webservice/listeners/{key}/enable` | `webservice:write` | 启用或停用Web 服务监听 |
| PUT | `/api/webservice/listeners-order` | `webservice:write` | 调整Web 服务监听排序 |
| PUT | `/api/webservice/listeners-enable` | `webservice:write` | 批量启用或停用Web 服务监听 |
| POST | `/api/webservice/listeners-delete` | `webservice:write` | 批量删除Web 服务监听 |
| GET | `/api/webservice/iplists` | `webservice:read` | 获取订阅 IP 列表 |
| POST | `/api/webservice/iplists` | `webservice:write` | 新增订阅 IP 列表 |
| POST | `/api/webservice/iplists/{key}/copy` | `webservice:write` | 复制订阅 IP 列表 |
| PUT | `/api/webservice/iplists/{key}` | `webservice:write` | 修改订阅 IP 列表 |
| DELETE | `/api/webservice/iplists/{key}` | `webservice:write` | 删除订阅 IP 列表 |
| PUT | `/api/webservice/iplists/{key}/enable` | `webservice:write` | 启用或停用订阅 IP 列表 |
| PUT | `/api/webservice/iplists-order` | `webservice:write` | 调整订阅 IP 列表排序 |
| PUT | `/api/webservice/iplists-enable` | `webservice:write` | 批量启用或停用订阅 IP 列表 |
| POST | `/api/webservice/iplists-delete` | `webservice:write` | 批量删除订阅 IP 列表 |
| POST | `/api/webservice/iplists/{key}/refresh` | `webservice:write` | 立即刷新订阅 IP 列表 |
| GET | `/api/webservice/errorpages` | `webservice:read` | 自定义错误页面列表（不含页面内容） |
| POST | `/api/webservice/errorpages` | `webservice:write` | 新增自定义错误页面：上传的页面清理后保存，文件页面检查文件是否可用 |
| GET | `/api/webservice/errorpages/{key}` | `webservice:read` | 读取自定义错误页面（含页面内容） |
| PUT | `/api/webservice/errorpages/{key}` | `webservice:write` | 修改自定义错误页面 |
| DELETE | `/api/webservice/errorpages/{key}` | `webservice:write` | 删除自定义错误页面（仍被站点引用时拒绝） |
| POST | `/api/webservice/errorpages/check` | `webservice:write` | 检查页面的安全性与可用性并生成预览，不保存 |
| GET | `/api/webservice/errorpages/styles` | `webservice:read` | 默认样式与全部内置风格的预览，?code= 指定状态码（默认 502） |
| GET | `/api/webservice/errorpages/{key}/preview` | `webservice:read` | 自定义错误页面的预览，?code= 指定状态码（默认 502） |
| GET | `/api/webservice/panels` | `webservice:read` | 获取导航面板列表 |
| POST | `/api/webservice/panels` | `webservice:write` | 新增导航面板 |
| POST | `/api/webservice/panels/{key}/copy` | `webservice:write` | 复制导航面板 |
| PUT | `/api/webservice/panels/{key}` | `webservice:write` | 修改导航面板 |
| DELETE | `/api/webservice/panels/{key}` | `webservice:write` | 删除导航面板 |
| PUT | `/api/webservice/panels/{key}/enable` | `webservice:write` | 启用或停用导航面板 |
| PUT | `/api/webservice/panels-order` | `webservice:write` | 调整导航面板排序 |
| PUT | `/api/webservice/panels-enable` | `webservice:write` | 批量启用或停用导航面板 |
| POST | `/api/webservice/panels-delete` | `webservice:write` | 批量删除导航面板 |
| PUT | `/api/webservice/panels-group` | `webservice:write` | 批量设置导航面板分组 |
| POST | `/api/webservice/panels/preview` | `webservice:write` | 导航面板预览 |
| GET | `/api/webservice/panels/icons` | `webservice:read` | 导航面板的内置图标列表 |
| POST | `/api/webservice/panels/sunpanel` | `webservice:write` | 转换 Sun-Panel 配置 |
| POST | `/api/webservice/panels/favicon` | `webservice:write` | 从链接地址获取网站图标：按顺序访问各地址，解析网页中的图标声明与 Web App Manifest，找不到时用 /favicon.ico，返回 data:image 图片，不保存。地址需为不含变量的 http/https 地址 |
| GET | `/api/webservice/maintenance` | `webservice:read` | 获取维护计划列表 |
| POST | `/api/webservice/maintenance` | `webservice:write` | 新增维护计划 |
| POST | `/api/webservice/maintenance/{key}/copy` | `webservice:write` | 复制维护计划 |
| PUT | `/api/webservice/maintenance/{key}` | `webservice:write` | 修改维护计划 |
| DELETE | `/api/webservice/maintenance/{key}` | `webservice:write` | 删除维护计划 |
| PUT | `/api/webservice/maintenance/{key}/enable` | `webservice:write` | 启用或停用维护计划 |
| PUT | `/api/webservice/maintenance-order` | `webservice:write` | 调整维护计划排序 |
| PUT | `/api/webservice/maintenance-enable` | `webservice:write` | 批量启用或停用维护计划 |
| POST | `/api/webservice/maintenance-delete` | `webservice:write` | 批量删除维护计划 |
| GET | `/api/webservice/users` | `webservice:read` | 读取共享用户与 OIDC 身份提供方 |
| PUT | `/api/webservice/users` | `webservice:write` | 保存共享用户与 OIDC 身份提供方，批量设置站点 |
| DELETE | `/api/webservice/users/{id}/passkeys/{cred}` | `webservice:write` | 删除共享用户的一个 Passkey（id 为共享用户的 ID，cred 为 Passkey 标识）；用户的 Passkey 只能由用户自助注册，管理员只能删除，例如设备丢失时 |
| POST | `/api/webservice/sites/batch` | `webservice:write` | 批量操作站点：启停、删除、增删或替换域名、修改部分选项、移到其他监听器；全部校验通过才保存，任一站点失败都不修改 |
| GET | `/api/webservice/cache` | `webservice:read` | 站点响应缓存的条目数与占用（?listener=&site=） |
| POST | `/api/webservice/cache/purge` | `webservice:write` | 清空站点的响应缓存：path 留空清空全部，否则只清空路径命中的条目（写法同缓存规则路径，支持 *） |
| POST | `/api/webservice/listeners/{key}/ech/rotate` | `webservice:write` | 轮换监听器的 ECH 密钥：新密钥立即生效，上一把密钥继续接受解密；返回监听视图，其中 ech.configList 为需要发布到 HTTPS 记录的新配置 |
| POST | `/api/webservice/import/nginx` | `webservice:write` | 导入 nginx 配置 |
| GET | `/api/webservice/settings` | `webservice:read` | 读取 Web 服务全局设置 |
| GET | `/api/webservice/settings/secrets/totp` | `webservice:write` | 查看共享用户的 TOTP 密钥明文（按用户名索引） |
| GET | `/api/webservice/settings/secrets/oauth` | `webservice:write` | 查看第三方登录的 Client Secret 明文（按登录方式标识索引） |
| GET | `/api/webservice/settings/secrets/marker` | `webservice:write` | 查看认证标记密钥明文（authMarkerKey） |
| POST | `/api/webservice/totp-secret` | `webservice:write` | 为共享用户生成新的 TOTP 密钥（不保存，保存设置后生效） |
| PUT | `/api/webservice/settings` | `webservice:write` | 保存 Web 服务全局设置 |
| GET | `/api/webservice/stats` | `webservice:read` | 站点分钟级统计（?listener=&site=&minutes=） |
| GET | `/api/webservice/metrics` | `webservice:read` | Prometheus 文本格式指标 |
| GET | `/api/webservice/topology` | `webservice:read` | Web 服务拓扑视图快照 |
| GET | `/api/webservice/route-match` | `webservice:read` | 请求路由试匹配：给定访问地址（?url=&method=&listener=&ip=），返回会进入的监听、站点、路径规则与原因；结果取自运行中的监听，与实际处理一致，依赖访客地址、登录状态等的环节标为运行时决定 |
| GET | `/api/webservice/cert-impact` | `webservice:read,ssl:read` | 证书变更影响（?cert=证书key）：列出当前由该证书提供 HTTPS 的站点域名，以及删除或停用它之后握手会改用的证书（没有替代时为空） |
| GET | `/api/webservice/site-templates` | `webservice:read` | 以现有站点为模板：列出反向代理站点可沿用的设置（site，结构与站点配置相同），去掉 key、名称、域名、后端、备注、账号密码、分享链接、分路径、按用户分流、出站代理、站点图标与放行入口；omitted 为该站点设置了但模板未带上的字段 |
| GET | `/api/webservice/visitors` | `webservice:read` | 访客审计列表 |
| GET | `/api/webservice/visitors/detail` | `webservice:read` | 单个访客的审计记录 |
| POST | `/api/webservice/visitors/delete` | `webservice:write` | 删除访客审计记录 |
| GET | `/api/webservice/visitors/settings` | `webservice:read` | 读取访客审计设置与存储状态 |
| PUT | `/api/webservice/visitors/settings` | `webservice:write` | 保存访客审计设置 |
| GET | `/api/webservice/topology/replay` | `webservice:read` | 拓扑回放概览 |
| GET | `/api/webservice/topology/replay/frame` | `webservice:read` | 某一时刻的拓扑回放快照 |
| PUT | `/api/webservice/topology/replay/settings` | `webservice:write` | 修改拓扑回放设置 |
| GET | `/api/webservice/loginpage` | `webservice:read` | 读取网页认证页面（登录、修改密码、Passkey 管理）的外观设置与内置样式列表 |
| PUT | `/api/webservice/loginpage` | `webservice:write` | 保存网页认证页面的外观：样式、主色、背景图、Logo、标题、说明、页脚标识与自定义 CSS |
| POST | `/api/webservice/loginpage/preview` | `webservice:write` | 按（可以尚未保存的）外观设置生成登录页预览，styles 为空时生成默认样式与全部内置样式 |
| POST | `/api/webservice/diagnose` | `webservice:write` | 站点体检 |
| GET | `/api/webservice/connections` | `webservice:read` | 站点进行中的请求与最近结束的长请求（?listener=&site=&q=） |
| POST | `/api/webservice/connections/close` | `webservice:write` | 断开站点的一个进行中请求，可同时封禁其来源地址（banSeconds 为 -1 表示永久） |
| GET | `/api/webservice/bans` | `webservice:read` | 当前被封禁的 IP |
| POST | `/api/webservice/bans` | `webservice:write` | 手动封禁 IP（seconds 为 0 表示 24 小时，-1 表示永久） |
| DELETE | `/api/webservice/bans` | `webservice:write` | 解除封禁（body 为 {"key": 地址}） |
| GET | `/api/webservice/geoip` | `webservice:read` | GeoIP 数据库状态 |
| POST | `/api/webservice/geoip/upload` | `webservice:write` | 上传 GeoIP 数据库（multipart 字段 file，.mmdb） |
| POST | `/api/webservice/geoip/download` | `webservice:write` | 从地址下载 GeoIP 数据库（.mmdb） |
| DELETE | `/api/webservice/geoip` | `webservice:write` | 移除 GeoIP 数据库 |
| GET | `/api/webservice/geoip/asn` | `webservice:read` | ASN 数据库状态 |
| GET | `/api/webservice/geoip/asn/search` | `webservice:read` | 检索已加载 ASN 数据库中的全部编号与组织名（?q=关键词&ids=编号列表&limit=50） |
| POST | `/api/webservice/geoip/asn/upload` | `webservice:write` | 上传 ASN 数据库（multipart 字段 file，.mmdb） |
| POST | `/api/webservice/geoip/asn/download` | `webservice:write` | 从地址下载 ASN 数据库（.mmdb） |
| DELETE | `/api/webservice/geoip/asn` | `webservice:write` | 移除 ASN 数据库 |

## 入侵防护

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/guard/logs` | `guard:read` | 查看模块运行日志 |
| GET | `/api/guard/logs/sources` | `guard:read` | 列出模块日志的全部来源 |
| GET | `/api/guard/logs/export` | `guard:read` | 导出模块运行日志 |
| GET | `/api/guard/logs/context` | `guard:read` | 查看模块日志的前后文 |
| GET | `/api/guard/logs/stats` | `guard:read` | 模块日志异常概览 |
| GET | `/api/guard/logs/debug` | `guard:read` | 查看模块日志的临时调试状态 |
| POST | `/api/guard/logs/debug` | `guard:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/guard/logs/debug` | `guard:write` | 结束模块日志的临时调试 |
| DELETE | `/api/guard/logs` | `guard:write` | 清空模块运行日志 |
| GET | `/api/guard/jails` | `guard:read` | 获取入侵防护规则列表 |
| POST | `/api/guard/jails` | `guard:write` | 新增入侵防护规则 |
| POST | `/api/guard/jails/{key}/copy` | `guard:write` | 复制入侵防护规则 |
| PUT | `/api/guard/jails/{key}` | `guard:write` | 修改入侵防护规则 |
| DELETE | `/api/guard/jails/{key}` | `guard:write` | 删除入侵防护规则 |
| PUT | `/api/guard/jails/{key}/enable` | `guard:write` | 启用或停用入侵防护规则 |
| PUT | `/api/guard/jails-order` | `guard:write` | 调整入侵防护规则排序 |
| PUT | `/api/guard/jails-enable` | `guard:write` | 批量启用或停用入侵防护规则 |
| POST | `/api/guard/jails-delete` | `guard:write` | 批量删除入侵防护规则 |
| PUT | `/api/guard/jails-group` | `guard:write` | 批量设置入侵防护规则分组 |
| GET | `/api/guard/presets` | `guard:read` | 常见服务的规则模板 |
| POST | `/api/guard/jails/test` | `guard:write` | 用样例测试日志规则 |
| GET | `/api/guard/status` | `guard:read` | 防火墙同步状态与运行环境 |
| GET | `/api/guard/settings` | `guard:read` | 全局设置 |
| PUT | `/api/guard/settings` | `guard:write` | 修改全局设置 |
| GET | `/api/guard/bans` | `guard:read` | 当前封禁的 IP |
| POST | `/api/guard/bans` | `guard:write` | 手动封禁 IP 或网段（seconds 为 0 表示默认时长，-1 表示永久） |
| DELETE | `/api/guard/bans` | `guard:write` | 解除封禁（body 为 {"key": 地址}） |
| GET | `/api/guard/firewall/rules` | `guard:read` | Gately 写入系统防火墙的规则（文本） |

## 端口敲门

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/knock/logs` | `knock:read` | 查看模块运行日志 |
| GET | `/api/knock/logs/sources` | `knock:read` | 列出模块日志的全部来源 |
| GET | `/api/knock/logs/export` | `knock:read` | 导出模块运行日志 |
| GET | `/api/knock/logs/context` | `knock:read` | 查看模块日志的前后文 |
| GET | `/api/knock/logs/stats` | `knock:read` | 模块日志异常概览 |
| GET | `/api/knock/logs/debug` | `knock:read` | 查看模块日志的临时调试状态 |
| POST | `/api/knock/logs/debug` | `knock:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/knock/logs/debug` | `knock:write` | 结束模块日志的临时调试 |
| DELETE | `/api/knock/logs` | `knock:write` | 清空模块运行日志 |
| GET | `/api/knock/rules` | `knock:read` | 获取端口敲门规则列表 |
| POST | `/api/knock/rules` | `knock:write` | 新增端口敲门规则 |
| POST | `/api/knock/rules/{key}/copy` | `knock:write` | 复制端口敲门规则 |
| PUT | `/api/knock/rules/{key}` | `knock:write` | 修改端口敲门规则 |
| DELETE | `/api/knock/rules/{key}` | `knock:write` | 删除端口敲门规则 |
| PUT | `/api/knock/rules/{key}/enable` | `knock:write` | 启用或停用端口敲门规则 |
| PUT | `/api/knock/rules-order` | `knock:write` | 调整端口敲门规则排序 |
| PUT | `/api/knock/rules-enable` | `knock:write` | 批量启用或停用端口敲门规则 |
| POST | `/api/knock/rules-delete` | `knock:write` | 批量删除端口敲门规则 |
| PUT | `/api/knock/rules-group` | `knock:write` | 批量设置端口敲门规则分组 |
| GET | `/api/knock/rules/{key}/secrets` | `knock:write` | 查看密钥明文 |
| GET | `/api/knock/settings` | `knock:read` | 全局设置 |
| PUT | `/api/knock/settings` | `knock:write` | 修改全局设置 |
| GET | `/api/knock/status` | `knock:read` | 监听、防火墙拦截状态与当前有效的授权 |
| DELETE | `/api/knock/grants` | `knock:write` | 撤销授权（body 为 {"addr": 地址, "rule": 规则 key}，rule 留空撤销该地址的全部授权；网段授权的地址写成 地址/前缀长度） |
| GET | `/api/knock/firewall/rules` | `knock:read` | Gately 写入系统防火墙的拦截规则（文本） |

## 网络唤醒

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/wol/logs` | `wol:read` | 查看模块运行日志 |
| GET | `/api/wol/logs/sources` | `wol:read` | 列出模块日志的全部来源 |
| GET | `/api/wol/logs/export` | `wol:read` | 导出模块运行日志 |
| GET | `/api/wol/logs/context` | `wol:read` | 查看模块日志的前后文 |
| GET | `/api/wol/logs/stats` | `wol:read` | 模块日志异常概览 |
| GET | `/api/wol/logs/debug` | `wol:read` | 查看模块日志的临时调试状态 |
| POST | `/api/wol/logs/debug` | `wol:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/wol/logs/debug` | `wol:write` | 结束模块日志的临时调试 |
| DELETE | `/api/wol/logs` | `wol:write` | 清空模块运行日志 |
| GET | `/api/wol/devices` | `wol:read` | 获取唤醒设备列表 |
| POST | `/api/wol/devices` | `wol:write,webterminal:write` | 新增唤醒设备 |
| POST | `/api/wol/devices/{key}/copy` | `wol:write,webterminal:write` | 复制唤醒设备 |
| PUT | `/api/wol/devices/{key}` | `wol:write,webterminal:write` | 修改唤醒设备 |
| DELETE | `/api/wol/devices/{key}` | `wol:write` | 删除唤醒设备 |
| PUT | `/api/wol/devices/{key}/enable` | `wol:write` | 启用或停用唤醒设备 |
| PUT | `/api/wol/devices-order` | `wol:write` | 调整唤醒设备排序 |
| PUT | `/api/wol/devices-enable` | `wol:write` | 批量启用或停用唤醒设备 |
| POST | `/api/wol/devices-delete` | `wol:write` | 批量删除唤醒设备 |
| PUT | `/api/wol/devices-group` | `wol:write` | 批量设置唤醒设备分组 |
| GET | `/api/wol/devices/{key}/secrets` | `wol:write` | 查看密钥明文 |
| POST | `/api/wol/devices/{key}/wake` | `wol:write` | 向设备发送唤醒魔术包 |
| POST | `/api/wol/devices/{key}/shutdown` | `wol:write,webterminal:write` | 远程关机（客户端方式还可重启、睡眠） |
| GET | `/api/wol/agents` | `wol:read` | 客户端连接信息，按设备 key 索引 |
| POST | `/api/wol/devices/{key}/agent-token` | `wol:write` | 重新生成客户端凭据，已连接的客户端随即断开 |
| GET | `/api/wol/agent-script/{name}` | `wol:read` | 下载客户端脚本（gately-agent.sh 或 gately-agent.ps1） |
| GET | `/api/wol/agent-scripts` | `wol:read` | 客户端脚本的 SHA-256，按文件名索引；安装命令据此校验下载的脚本 |
| GET | `/api/wol/status` | `wol:read` | 查看设备在线状态 |
| GET | `/api/wol/ssh-targets` | `wol:read,webterminal:read` | 列出可用于远程关机的 SSH 连接 |
| GET | `/api/wol/bemfa` | `wol:read` | 巴法云接入设置与连接状态 |
| GET | `/api/wol/bemfa/secrets` | `wol:write` | 查看巴法云私钥明文 |
| PUT | `/api/wol/bemfa` | `wol:write` | 修改巴法云接入设置 |
| POST | `/api/wol/public/agent/poll` | 免登录 | 网络唤醒客户端长轮询指令 |
| POST | `/api/wol/public/agent/ack` | 免登录 | 网络唤醒客户端确认或报告指令结果 |
| GET | `/api/wol/public/agent/{name}` | 免登录 | 下载网络唤醒客户端脚本 |
| POST | `/api/wol/public/agent/{name}` | 免登录 | 下载网络唤醒客户端脚本 |

## Web 终端

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/webterminal/logs` | `webterminal:read` | 查看模块运行日志 |
| GET | `/api/webterminal/logs/sources` | `webterminal:read` | 列出模块日志的全部来源 |
| GET | `/api/webterminal/logs/export` | `webterminal:read` | 导出模块运行日志 |
| GET | `/api/webterminal/logs/context` | `webterminal:read` | 查看模块日志的前后文 |
| GET | `/api/webterminal/logs/stats` | `webterminal:read` | 模块日志异常概览 |
| GET | `/api/webterminal/logs/debug` | `webterminal:read` | 查看模块日志的临时调试状态 |
| POST | `/api/webterminal/logs/debug` | `webterminal:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/webterminal/logs/debug` | `webterminal:write` | 结束模块日志的临时调试 |
| DELETE | `/api/webterminal/logs` | `webterminal:write` | 清空模块运行日志 |
| GET | `/api/webterminal/connections` | `webterminal:read` | 获取终端连接列表 |
| POST | `/api/webterminal/connections` | `webterminal:write` | 新增终端连接 |
| POST | `/api/webterminal/connections/{key}/copy` | `webterminal:write` | 复制终端连接 |
| PUT | `/api/webterminal/connections/{key}` | `webterminal:write` | 修改终端连接 |
| DELETE | `/api/webterminal/connections/{key}` | `webterminal:write` | 删除终端连接 |
| PUT | `/api/webterminal/connections/{key}/enable` | `webterminal:write` | 启用或停用终端连接 |
| PUT | `/api/webterminal/connections-order` | `webterminal:write` | 调整终端连接排序 |
| PUT | `/api/webterminal/connections-enable` | `webterminal:write` | 批量启用或停用终端连接 |
| POST | `/api/webterminal/connections-delete` | `webterminal:write` | 批量删除终端连接 |
| PUT | `/api/webterminal/connections-group` | `webterminal:write` | 批量设置终端连接分组 |
| GET | `/api/webterminal/connections/{key}/secrets` | `webterminal:write` | 查看密钥明文 |
| DELETE | `/api/webterminal/connections/{key}/hostkey` | `webterminal:write` | 清除已记录的主机密钥 |
| POST | `/api/webterminal/connections/{key}/test` | `webterminal:write` | 测试已保存连接 |
| POST | `/api/webterminal/connections/test` | `webterminal:write` | 测试临时连接参数 |
| PUT | `/api/webterminal/connections/{key}/quickaccess` | `webterminal:write` | 设置连接的快捷入口 |
| GET | `/api/webterminal/credentials` | `webterminal:read` | 获取终端认证预设列表 |
| POST | `/api/webterminal/credentials` | `webterminal:write` | 新增终端认证预设 |
| POST | `/api/webterminal/credentials/{key}/copy` | `webterminal:write` | 复制终端认证预设 |
| PUT | `/api/webterminal/credentials/{key}` | `webterminal:write` | 修改终端认证预设 |
| DELETE | `/api/webterminal/credentials/{key}` | `webterminal:write` | 删除终端认证预设 |
| PUT | `/api/webterminal/credentials/{key}/enable` | `webterminal:write` | 启用或停用终端认证预设 |
| PUT | `/api/webterminal/credentials-order` | `webterminal:write` | 调整终端认证预设排序 |
| PUT | `/api/webterminal/credentials-enable` | `webterminal:write` | 批量启用或停用终端认证预设 |
| POST | `/api/webterminal/credentials-delete` | `webterminal:write` | 批量删除终端认证预设 |
| GET | `/api/webterminal/credentials/{key}/secrets` | `webterminal:write` | 查看密钥明文 |
| GET | `/api/webterminal/connections/{key}/ws` | `webterminal:write` | 打开终端会话（WebSocket） |
| GET | `/api/webterminal/sessions/{id}/ws` | `webterminal:write` | 接入已有终端会话（WebSocket） |
| GET | `/api/webterminal/sessions` | `webterminal:read` | 列出终端会话 |
| GET | `/api/webterminal/sessions/{id}` | `webterminal:read` | 查看终端会话详情 |
| PUT | `/api/webterminal/sessions/{id}/remark` | `webterminal:write` | 修改终端会话备注 |
| GET | `/api/webterminal/sessions/{id}/stats` | `webterminal:read` | 查看终端会话统计 |
| DELETE | `/api/webterminal/sessions/{id}` | `webterminal:write` | 关闭终端会话 |
| GET | `/api/webterminal/security` | 仅登录会话 | 查看终端安全设置状态 |
| POST | `/api/webterminal/security/agreement` | 仅登录会话 | 确认终端使用协议 |
| POST | `/api/webterminal/security/2fa/setup` | 仅登录会话 | 生成终端两步验证密钥 |
| POST | `/api/webterminal/security/2fa/enable` | 仅登录会话 | 启用终端两步验证 |
| POST | `/api/webterminal/security/2fa/disable` | 仅登录会话 | 关闭终端两步验证 |
| POST | `/api/webterminal/security/verify2fa` | 仅登录会话 | 校验终端两步验证码 |
| GET | `/api/webterminal/security/check2fa` | 仅登录会话 | 检查终端两步验证是否已通过 |
| GET | `/api/webterminal/sftp/{key}/list` | `webterminal:write` | 列出远程目录 |
| GET | `/api/webterminal/sftp/{key}/read` | `webterminal:write` | 读取远程文件 |
| POST | `/api/webterminal/sftp/{key}/write` | `webterminal:write` | 写入远程文件 |
| POST | `/api/webterminal/sftp/{key}/upload` | `webterminal:write` | 上传文件到远程主机 |
| POST | `/api/webterminal/sftp/{key}/mkdir` | `webterminal:write` | 创建远程目录 |
| POST | `/api/webterminal/sftp/{key}/touch` | `webterminal:write` | 创建远程空文件 |
| POST | `/api/webterminal/sftp/{key}/rename` | `webterminal:write` | 重命名或移动远程文件 |
| POST | `/api/webterminal/sftp/{key}/copy` | `webterminal:write` | 复制远程文件 |
| POST | `/api/webterminal/sftp/{key}/chmod` | `webterminal:write` | 修改远程文件权限 |
| DELETE | `/api/webterminal/sftp/{key}/remove` | `webterminal:write` | 删除远程文件 |
| POST | `/api/webterminal/sftp/{key}/compress` | `webterminal:write` | 在远程主机压缩文件 |
| POST | `/api/webterminal/sftp/{key}/decompress` | `webterminal:write` | 在远程主机解压文件 |
| GET | `/api/webterminal/sftp/{key}/preview-archive` | `webterminal:write` | 预览远程压缩包内容 |
| GET | `/api/webterminal/settings` | `webterminal:read` | 读取 Web 终端设置 |
| PUT | `/api/webterminal/settings` | `webterminal:write` | 保存 Web 终端设置 |
| GET | `/api/webterminal/shells` | `webterminal:read` | 列出本机可用 Shell |
| GET | `/api/webterminal/globalshortcuts` | `webterminal:read` | 读取全局快捷命令 |
| PUT | `/api/webterminal/globalshortcuts` | `webterminal:write` | 保存全局快捷命令 |
| GET | `/api/webterminal/splitlayout` | `webterminal:read` | 读取分屏布局 |
| PUT | `/api/webterminal/splitlayout` | `webterminal:write` | 保存分屏布局 |
| DELETE | `/api/webterminal/splitlayout` | `webterminal:write` | 清除分屏布局 |

## 计划任务

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/cron/logs` | `cron:read` | 查看模块运行日志 |
| GET | `/api/cron/logs/sources` | `cron:read` | 列出模块日志的全部来源 |
| GET | `/api/cron/logs/export` | `cron:read` | 导出模块运行日志 |
| GET | `/api/cron/logs/context` | `cron:read` | 查看模块日志的前后文 |
| GET | `/api/cron/logs/stats` | `cron:read` | 模块日志异常概览 |
| GET | `/api/cron/logs/debug` | `cron:read` | 查看模块日志的临时调试状态 |
| POST | `/api/cron/logs/debug` | `cron:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/cron/logs/debug` | `cron:write` | 结束模块日志的临时调试 |
| DELETE | `/api/cron/logs` | `cron:write` | 清空模块运行日志 |
| GET | `/api/cron/tasks` | `cron:read` | 获取计划任务列表 |
| POST | `/api/cron/tasks` | `cron:write` | 新增计划任务 |
| POST | `/api/cron/tasks/{key}/copy` | `cron:write` | 复制计划任务 |
| PUT | `/api/cron/tasks/{key}` | `cron:write` | 修改计划任务 |
| DELETE | `/api/cron/tasks/{key}` | `cron:write` | 删除计划任务 |
| PUT | `/api/cron/tasks/{key}/enable` | `cron:write` | 启用或停用计划任务 |
| PUT | `/api/cron/tasks-order` | `cron:write` | 调整计划任务排序 |
| PUT | `/api/cron/tasks-enable` | `cron:write` | 批量启用或停用计划任务 |
| POST | `/api/cron/tasks-delete` | `cron:write` | 批量删除计划任务 |
| PUT | `/api/cron/tasks-group` | `cron:write` | 批量设置计划任务分组 |
| POST | `/api/cron/tasks/{key}/run` | `cron:write` | 立即执行一个计划任务 |
| POST | `/api/cron/test` | 仅登录会话 | 用（可以尚未保存的）任务配置测试执行一次（不计入历史、不重试），返回变量取值、请求与响应或命令输出 |
| POST | `/api/cron/parse` | `cron:write` | 解析并预览 Cron 表达式 |

## Docker 管理

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/docker/logs` | `docker:read` | 查看模块运行日志 |
| GET | `/api/docker/logs/sources` | `docker:read` | 列出模块日志的全部来源 |
| GET | `/api/docker/logs/export` | `docker:read` | 导出模块运行日志 |
| GET | `/api/docker/logs/context` | `docker:read` | 查看模块日志的前后文 |
| GET | `/api/docker/logs/stats` | `docker:read` | 模块日志异常概览 |
| GET | `/api/docker/logs/debug` | `docker:read` | 查看模块日志的临时调试状态 |
| POST | `/api/docker/logs/debug` | `docker:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/docker/logs/debug` | `docker:write` | 结束模块日志的临时调试 |
| DELETE | `/api/docker/logs` | `docker:write` | 清空模块运行日志 |
| GET | `/api/docker/tasks` | `docker:read` | 列出后台任务 |
| GET | `/api/docker/tasks/{id}` | `docker:read` | 查看后台任务进度与输出 |
| POST | `/api/docker/tasks/{id}/cancel` | `docker:write` | 取消进行中的后台任务 |
| DELETE | `/api/docker/tasks` | `docker:write` | 清理已结束的后台任务 |
| GET | `/api/docker/images` | `docker:read` | 列出镜像 |
| POST | `/api/docker/images/pull` | `docker:write` | 拉取镜像 |
| POST | `/api/docker/images/push` | `docker:write` | 推送镜像 |
| POST | `/api/docker/images/search` | `docker:write` | 搜索镜像 |
| POST | `/api/docker/images/load` | `docker:write` | 导入镜像文件 |
| POST | `/api/docker/images/build` | `docker:write` | 构建镜像 |
| GET | `/api/docker/images/{id}` | `docker:read` | 查看镜像详情 |
| POST | `/api/docker/images/{id}/tag` | `docker:write` | 为镜像打标签 |
| DELETE | `/api/docker/images/{id}` | `docker:write` | 删除镜像 |
| GET | `/api/docker/images/{id}/export` | `docker:write` | 导出镜像 |
| GET | `/api/docker/networks` | `docker:read` | 列出网络 |
| POST | `/api/docker/networks` | `docker:write` | 创建网络 |
| DELETE | `/api/docker/networks/{id}` | `docker:write` | 删除网络 |
| POST | `/api/docker/networks/{id}/connect` | `docker:write` | 把容器接入网络 |
| POST | `/api/docker/networks/{id}/disconnect` | `docker:write` | 把容器从网络断开 |
| GET | `/api/docker/volumes` | `docker:read` | 列出数据卷 |
| POST | `/api/docker/volumes` | `docker:write` | 创建数据卷 |
| DELETE | `/api/docker/volumes/{name}` | `docker:write` | 删除数据卷 |
| GET | `/api/docker/volumes/{name}/export` | `docker:write` | 导出数据卷 |
| POST | `/api/docker/volumes/{name}/import` | `docker:write` | 向数据卷导入数据 |
| GET | `/api/docker/compose/projects` | `docker:read` | 列出 Compose 项目 |
| POST | `/api/docker/compose/projects` | `docker:write` | 创建 Compose 项目 |
| POST | `/api/docker/compose/{project}/up` | `docker:write` | 启动 Compose 项目 |
| POST | `/api/docker/compose/{project}/pull` | `docker:write` | 拉取 Compose 项目镜像 |
| POST | `/api/docker/compose/{project}/{action}` | `docker:write` | 对 Compose 项目执行操作 |
| GET | `/api/docker/compose/{project}/config` | `docker:write` | 读取 Compose 配置文件 |
| PUT | `/api/docker/compose/{project}/config` | `docker:write` | 保存 Compose 配置文件 |
| GET | `/api/docker/compose/{project}/logs` | `docker:read` | 查看 Compose 项目日志 |
| DELETE | `/api/docker/compose/{project}` | `docker:write` | 删除 Compose 项目 |
| GET | `/api/docker/info` | `docker:read` | 查看 Docker 引擎信息 |
| GET | `/api/docker/disk-usage` | `docker:read` | 查看 Docker 磁盘占用 |
| POST | `/api/docker/prune` | `docker:write` | 清理无用的 Docker 资源 |
| GET | `/api/docker/settings` | `docker:read` | 读取 Docker 模块设置 |
| PUT | `/api/docker/settings` | `docker:write` | 保存 Docker 模块设置 |
| GET | `/api/docker/settings/secrets` | `docker:write` | 查看仓库密码明文（键为 `registry:<仓库地址>`） |
| GET | `/api/docker/containers` | `docker:read` | 列出容器 |
| POST | `/api/docker/containers` | `docker:write` | 创建容器 |
| POST | `/api/docker/containers/check-all` | `docker:write` | 检查全部容器镜像更新 |
| POST | `/api/docker/containers/upgrade-batch` | `docker:write` | 批量升级容器 |
| POST | `/api/docker/images/upgrade-check` | `docker:write` | 检查镜像是否有新版本 |
| GET | `/api/docker/containers/{id}` | `docker:read` | 查看容器详情 |
| GET | `/api/docker/containers/{id}/secrets` | `docker:write` | 查看容器环境变量与启动命令明文 |
| DELETE | `/api/docker/containers/{id}` | `docker:write` | 删除容器 |
| POST | `/api/docker/containers/{id}/edit` | `docker:write` | 修改容器配置并重建 |
| POST | `/api/docker/containers/{id}/rename` | `docker:write` | 重命名容器 |
| POST | `/api/docker/containers/{id}/commit` | `docker:write` | 把容器提交为镜像 |
| POST | `/api/docker/containers/{id}/check` | `docker:write` | 检查容器镜像是否有更新 |
| POST | `/api/docker/containers/{id}/upgrade` | `docker:write` | 升级容器镜像并重建 |
| POST | `/api/docker/containers/{id}/{action}` | `docker:write` | 对容器执行操作 |
| GET | `/api/docker/containers/{id}/logs` | `docker:read` | 查看容器日志 |
| GET | `/api/docker/containers/{id}/stats` | `docker:read` | 查看容器资源占用 |
| GET | `/api/docker/containers/{id}/processes` | `docker:read` | 查看容器内进程 |
| GET | `/api/docker/containers/{id}/files/list` | `docker:write` | 列出容器内目录 |
| GET | `/api/docker/containers/{id}/files/read` | `docker:write` | 读取容器内文件 |
| GET | `/api/docker/containers/{id}/files/download` | `docker:write` | 下载容器内文件 |
| POST | `/api/docker/containers/{id}/files/write` | `docker:write` | 写入容器内文件 |
| POST | `/api/docker/containers/{id}/files/mkdir` | `docker:write` | 在容器内创建目录 |
| POST | `/api/docker/containers/{id}/files/rename` | `docker:write` | 重命名容器内文件 |
| POST | `/api/docker/containers/{id}/files/upload` | `docker:write` | 上传文件到容器 |
| DELETE | `/api/docker/containers/{id}/files` | `docker:write` | 删除容器内文件 |
| GET | `/api/docker/containers/{id}/exec` | `docker:write` | 在容器内打开终端（WebSocket） |

## WebDAV 服务

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/webdav/logs` | `webdav:read` | 查看模块运行日志 |
| GET | `/api/webdav/logs/sources` | `webdav:read` | 列出模块日志的全部来源 |
| GET | `/api/webdav/logs/export` | `webdav:read` | 导出模块运行日志 |
| GET | `/api/webdav/logs/context` | `webdav:read` | 查看模块日志的前后文 |
| GET | `/api/webdav/logs/stats` | `webdav:read` | 模块日志异常概览 |
| GET | `/api/webdav/logs/debug` | `webdav:read` | 查看模块日志的临时调试状态 |
| POST | `/api/webdav/logs/debug` | `webdav:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/webdav/logs/debug` | `webdav:write` | 结束模块日志的临时调试 |
| DELETE | `/api/webdav/logs` | `webdav:write` | 清空模块运行日志 |
| GET | `/api/webdav/settings` | `webdav:read` | 读取 WebDAV 设置 |
| GET | `/api/webdav/settings/secrets` | `webdav:write` | 查看本地用户密码明文 |
| GET | `/api/webdav/shared-users` | `webdav:read` | 读取文件服务共享用户（旧接口） |
| PUT | `/api/webdav/shared-users` | `webdav:write,ftp:write,smb:write` | 保存文件服务共享用户（旧接口） |
| PUT | `/api/webdav/settings` | `webdav:write` | 保存 WebDAV 设置 |

## FTP 服务

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/ftp/logs` | `ftp:read` | 查看模块运行日志 |
| GET | `/api/ftp/logs/sources` | `ftp:read` | 列出模块日志的全部来源 |
| GET | `/api/ftp/logs/export` | `ftp:read` | 导出模块运行日志 |
| GET | `/api/ftp/logs/context` | `ftp:read` | 查看模块日志的前后文 |
| GET | `/api/ftp/logs/stats` | `ftp:read` | 模块日志异常概览 |
| GET | `/api/ftp/logs/debug` | `ftp:read` | 查看模块日志的临时调试状态 |
| POST | `/api/ftp/logs/debug` | `ftp:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/ftp/logs/debug` | `ftp:write` | 结束模块日志的临时调试 |
| DELETE | `/api/ftp/logs` | `ftp:write` | 清空模块运行日志 |
| GET | `/api/ftp/settings` | `ftp:read` | 读取 FTP 设置 |
| GET | `/api/ftp/settings/secrets` | `ftp:write` | 查看本地用户密码明文 |
| GET | `/api/ftp/shared-users` | `ftp:read` | 读取文件服务共享用户（旧接口） |
| PUT | `/api/ftp/shared-users` | `webdav:write,ftp:write,smb:write` | 保存文件服务共享用户（旧接口） |
| PUT | `/api/ftp/settings` | `ftp:write` | 保存 FTP 设置 |

## SMB 服务

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/smb/logs` | `smb:read` | 查看模块运行日志 |
| GET | `/api/smb/logs/sources` | `smb:read` | 列出模块日志的全部来源 |
| GET | `/api/smb/logs/export` | `smb:read` | 导出模块运行日志 |
| GET | `/api/smb/logs/context` | `smb:read` | 查看模块日志的前后文 |
| GET | `/api/smb/logs/stats` | `smb:read` | 模块日志异常概览 |
| GET | `/api/smb/logs/debug` | `smb:read` | 查看模块日志的临时调试状态 |
| POST | `/api/smb/logs/debug` | `smb:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/smb/logs/debug` | `smb:write` | 结束模块日志的临时调试 |
| DELETE | `/api/smb/logs` | `smb:write` | 清空模块运行日志 |
| GET | `/api/smb/settings` | `smb:read` | 读取 SMB 设置 |
| GET | `/api/smb/settings/secrets` | `smb:write` | 查看本地用户密码明文 |
| GET | `/api/smb/shared-users` | `smb:read` | 读取文件服务共享用户（旧接口） |
| PUT | `/api/smb/shared-users` | `webdav:write,ftp:write,smb:write` | 保存文件服务共享用户（旧接口） |
| PUT | `/api/smb/settings` | `smb:write` | 保存 SMB 设置 |

## File Browser

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/filebrowser/logs` | `filebrowser:read` | 查看模块运行日志 |
| GET | `/api/filebrowser/logs/sources` | `filebrowser:read` | 列出模块日志的全部来源 |
| GET | `/api/filebrowser/logs/export` | `filebrowser:read` | 导出模块运行日志 |
| GET | `/api/filebrowser/logs/context` | `filebrowser:read` | 查看模块日志的前后文 |
| GET | `/api/filebrowser/logs/stats` | `filebrowser:read` | 模块日志异常概览 |
| GET | `/api/filebrowser/logs/debug` | `filebrowser:read` | 查看模块日志的临时调试状态 |
| POST | `/api/filebrowser/logs/debug` | `filebrowser:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/filebrowser/logs/debug` | `filebrowser:write` | 结束模块日志的临时调试 |
| DELETE | `/api/filebrowser/logs` | `filebrowser:write` | 清空模块运行日志 |
| GET | `/api/filebrowser/instances` | `filebrowser:read` | 获取File Browser 实例列表 |
| POST | `/api/filebrowser/instances` | `filebrowser:write` | 新增File Browser 实例 |
| POST | `/api/filebrowser/instances/{key}/copy` | `filebrowser:write` | 复制File Browser 实例 |
| PUT | `/api/filebrowser/instances/{key}` | `filebrowser:write` | 修改File Browser 实例 |
| DELETE | `/api/filebrowser/instances/{key}` | `filebrowser:write` | 删除File Browser 实例 |
| PUT | `/api/filebrowser/instances/{key}/enable` | `filebrowser:write` | 启用或停用File Browser 实例 |
| PUT | `/api/filebrowser/instances-order` | `filebrowser:write` | 调整File Browser 实例排序 |
| PUT | `/api/filebrowser/instances-enable` | `filebrowser:write` | 批量启用或停用File Browser 实例 |
| POST | `/api/filebrowser/instances-delete` | `filebrowser:write` | 批量删除File Browser 实例 |
| PUT | `/api/filebrowser/instances-group` | `filebrowser:write` | 批量设置File Browser 实例分组 |
| GET | `/api/filebrowser/instances/{key}/secrets` | `filebrowser:write` | 查看密钥明文 |
| POST | `/api/filebrowser/instances/{key}/restart` | `filebrowser:write` | 重启一个 File Browser 实例 |
| GET | `/api/filebrowser/settings` | `filebrowser:read` | 读取 File Browser 程序设置 |
| PUT | `/api/filebrowser/settings` | `filebrowser:write` | 保存 File Browser 程序设置 |
| GET | `/api/filebrowser/install` | `filebrowser:read` | 查看托管程序的安装信息与进度 |
| POST | `/api/filebrowser/install` | `filebrowser:write` | 在线安装或更新托管程序 |
| POST | `/api/filebrowser/install/check` | `filebrowser:write` | 检查托管程序的更新 |
| POST | `/api/filebrowser/install/rollback` | `filebrowser:write` | 切换到保存的旧版本 |
| DELETE | `/api/filebrowser/install` | `filebrowser:write` | 卸载托管程序 |
| DELETE | `/api/filebrowser/install/backups/{id}` | `filebrowser:write` | 删除保存的旧版本 |
| POST | `/api/filebrowser/reset` | `filebrowser:write` | 恢复模块默认配置 |

## 存储挂载

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/storage/logs` | `storage:read` | 查看模块运行日志 |
| GET | `/api/storage/logs/sources` | `storage:read` | 列出模块日志的全部来源 |
| GET | `/api/storage/logs/export` | `storage:read` | 导出模块运行日志 |
| GET | `/api/storage/logs/context` | `storage:read` | 查看模块日志的前后文 |
| GET | `/api/storage/logs/stats` | `storage:read` | 模块日志异常概览 |
| GET | `/api/storage/logs/debug` | `storage:read` | 查看模块日志的临时调试状态 |
| POST | `/api/storage/logs/debug` | `storage:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/storage/logs/debug` | `storage:write` | 结束模块日志的临时调试 |
| DELETE | `/api/storage/logs` | `storage:write` | 清空模块运行日志 |
| GET | `/api/storage/mounts` | `storage:read` | 获取存储挂载列表 |
| POST | `/api/storage/mounts` | `storage:write` | 新增存储挂载 |
| POST | `/api/storage/mounts/{key}/copy` | `storage:write` | 复制存储挂载 |
| PUT | `/api/storage/mounts/{key}` | `storage:write` | 修改存储挂载 |
| DELETE | `/api/storage/mounts/{key}` | `storage:write` | 删除存储挂载 |
| PUT | `/api/storage/mounts/{key}/enable` | `storage:write` | 启用或停用存储挂载 |
| PUT | `/api/storage/mounts-order` | `storage:write` | 调整存储挂载排序 |
| PUT | `/api/storage/mounts-enable` | `storage:write` | 批量启用或停用存储挂载 |
| POST | `/api/storage/mounts-delete` | `storage:write` | 批量删除存储挂载 |
| PUT | `/api/storage/mounts-group` | `storage:write` | 批量设置存储挂载分组 |
| GET | `/api/storage/mounts/{key}/secrets` | `storage:write` | 查看密钥明文 |
| GET | `/api/storage/files/{key}/list` | `storage:write` | 列出存储目录 |
| GET | `/api/storage/files/{key}/download` | `storage:write` | 下载存储文件 |
| POST | `/api/storage/files/{key}/upload` | `storage:write` | 上传文件到存储 |
| POST | `/api/storage/files/{key}/mkdir` | `storage:write` | 创建存储目录 |
| POST | `/api/storage/files/{key}/rename` | `storage:write` | 重命名或移动存储文件 |
| DELETE | `/api/storage/files/{key}` | `storage:write` | 删除存储文件 |

## rclone 挂载

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/rclone/logs` | `rclone:read` | 查看模块运行日志 |
| GET | `/api/rclone/logs/sources` | `rclone:read` | 列出模块日志的全部来源 |
| GET | `/api/rclone/logs/export` | `rclone:read` | 导出模块运行日志 |
| GET | `/api/rclone/logs/context` | `rclone:read` | 查看模块日志的前后文 |
| GET | `/api/rclone/logs/stats` | `rclone:read` | 模块日志异常概览 |
| GET | `/api/rclone/logs/debug` | `rclone:read` | 查看模块日志的临时调试状态 |
| POST | `/api/rclone/logs/debug` | `rclone:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/rclone/logs/debug` | `rclone:write` | 结束模块日志的临时调试 |
| DELETE | `/api/rclone/logs` | `rclone:write` | 清空模块运行日志 |
| GET | `/api/rclone/mounts` | `rclone:read` | 获取条目列表 |
| POST | `/api/rclone/mounts` | `rclone:write` | 新增条目 |
| POST | `/api/rclone/mounts/{key}/copy` | `rclone:write` | 复制条目 |
| PUT | `/api/rclone/mounts/{key}` | `rclone:write` | 修改条目 |
| DELETE | `/api/rclone/mounts/{key}` | `rclone:write` | 删除条目 |
| PUT | `/api/rclone/mounts/{key}/enable` | `rclone:write` | 启用或停用条目 |
| PUT | `/api/rclone/mounts-order` | `rclone:write` | 调整条目排序 |
| PUT | `/api/rclone/mounts-enable` | `rclone:write` | 批量启用或停用条目 |
| POST | `/api/rclone/mounts-delete` | `rclone:write` | 批量删除条目 |
| PUT | `/api/rclone/mounts-group` | `rclone:write` | 批量设置条目分组 |
| GET | `/api/rclone/mounts/{key}/secrets` | `rclone:write` | 查看密钥明文 |
| POST | `/api/rclone/mounts/{key}/restart` | `rclone:write` | 重启一个 rclone 挂载点 |
| GET | `/api/rclone/settings` | `rclone:read` | 读取 rclone 程序设置 |
| PUT | `/api/rclone/settings` | `rclone:write` | 保存 rclone 程序设置 |
| GET | `/api/rclone/install` | `rclone:read` | 查看托管程序的安装信息与进度 |
| POST | `/api/rclone/install` | `rclone:write` | 在线安装或更新托管程序 |
| POST | `/api/rclone/install/check` | `rclone:write` | 检查托管程序的更新 |
| POST | `/api/rclone/install/rollback` | `rclone:write` | 切换到保存的旧版本 |
| DELETE | `/api/rclone/install` | `rclone:write` | 卸载托管程序 |
| DELETE | `/api/rclone/install/backups/{id}` | `rclone:write` | 删除保存的旧版本 |
| POST | `/api/rclone/reset` | `rclone:write` | 恢复模块默认配置 |

## 通知中心

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/notify/logs` | `notify:read` | 查看模块运行日志 |
| GET | `/api/notify/logs/sources` | `notify:read` | 列出模块日志的全部来源 |
| GET | `/api/notify/logs/export` | `notify:read` | 导出模块运行日志 |
| GET | `/api/notify/logs/context` | `notify:read` | 查看模块日志的前后文 |
| GET | `/api/notify/logs/stats` | `notify:read` | 模块日志异常概览 |
| GET | `/api/notify/logs/debug` | `notify:read` | 查看模块日志的临时调试状态 |
| POST | `/api/notify/logs/debug` | `notify:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/notify/logs/debug` | `notify:write` | 结束模块日志的临时调试 |
| DELETE | `/api/notify/logs` | `notify:write` | 清空模块运行日志 |
| GET | `/api/notify/channels` | `notify:read` | 获取通知渠道列表 |
| POST | `/api/notify/channels` | `notify:write` | 新增通知渠道 |
| POST | `/api/notify/channels/{key}/copy` | `notify:write` | 复制通知渠道 |
| PUT | `/api/notify/channels/{key}` | `notify:write` | 修改通知渠道 |
| DELETE | `/api/notify/channels/{key}` | `notify:write` | 删除通知渠道 |
| PUT | `/api/notify/channels/{key}/enable` | `notify:write` | 启用或停用通知渠道 |
| PUT | `/api/notify/channels-order` | `notify:write` | 调整通知渠道排序 |
| PUT | `/api/notify/channels-enable` | `notify:write` | 批量启用或停用通知渠道 |
| POST | `/api/notify/channels-delete` | `notify:write` | 批量删除通知渠道 |
| PUT | `/api/notify/channels-group` | `notify:write` | 批量设置通知渠道分组 |
| GET | `/api/notify/channels/{key}/secrets` | `notify:write` | 查看密钥明文 |
| GET | `/api/notify/rules` | `notify:read` | 获取通知规则列表 |
| POST | `/api/notify/rules` | `notify:write` | 新增通知规则 |
| POST | `/api/notify/rules/{key}/copy` | `notify:write` | 复制通知规则 |
| PUT | `/api/notify/rules/{key}` | `notify:write` | 修改通知规则 |
| DELETE | `/api/notify/rules/{key}` | `notify:write` | 删除通知规则 |
| PUT | `/api/notify/rules/{key}/enable` | `notify:write` | 启用或停用通知规则 |
| PUT | `/api/notify/rules-order` | `notify:write` | 调整通知规则排序 |
| PUT | `/api/notify/rules-enable` | `notify:write` | 批量启用或停用通知规则 |
| POST | `/api/notify/rules-delete` | `notify:write` | 批量删除通知规则 |
| PUT | `/api/notify/rules-group` | `notify:write` | 批量设置通知规则分组 |
| GET | `/api/notify/settings` | `notify:read` | 读取通知设置 |
| PUT | `/api/notify/settings` | `notify:write` | 保存通知设置 |
| GET | `/api/notify/event-types` | `notify:read` | 可订阅的事件类型 |
| GET | `/api/notify/history` | `notify:read` | 最近的投递记录 |
| POST | `/api/notify/channels/{key}/test` | 仅登录会话 | 向渠道发送测试通知 |
| POST | `/api/notify/channels/test-webhook` | 仅登录会话 | 用（可以尚未保存的）Webhook 渠道配置发送一条测试通知，返回变量取值、渲染后的请求与响应 |
| GET | `/api/notify/pending` | `notify:read` | 等待补推的通知 |
| DELETE | `/api/notify/pending` | `notify:write` | 清空等待补推的通知 |

## ntfy

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/ntfy/logs` | `ntfy:read` | 查看模块运行日志 |
| GET | `/api/ntfy/logs/sources` | `ntfy:read` | 列出模块日志的全部来源 |
| GET | `/api/ntfy/logs/export` | `ntfy:read` | 导出模块运行日志 |
| GET | `/api/ntfy/logs/context` | `ntfy:read` | 查看模块日志的前后文 |
| GET | `/api/ntfy/logs/stats` | `ntfy:read` | 模块日志异常概览 |
| GET | `/api/ntfy/logs/debug` | `ntfy:read` | 查看模块日志的临时调试状态 |
| POST | `/api/ntfy/logs/debug` | `ntfy:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/ntfy/logs/debug` | `ntfy:write` | 结束模块日志的临时调试 |
| DELETE | `/api/ntfy/logs` | `ntfy:write` | 清空模块运行日志 |
| GET | `/api/ntfy/server` | `ntfy:read` | 读取 ntfy 服务配置与运行状态 |
| PUT | `/api/ntfy/server` | `ntfy:write` | 保存 ntfy 服务配置并按需启停 |
| GET | `/api/ntfy/server/secrets` | `ntfy:write` | 查看管理员密码与访问令牌明文 |
| POST | `/api/ntfy/restart` | `ntfy:write` | 重启 ntfy 服务 |
| GET | `/api/ntfy/settings` | `ntfy:read` | 读取 ntfy 程序设置 |
| PUT | `/api/ntfy/settings` | `ntfy:write` | 保存 ntfy 程序设置 |
| GET | `/api/ntfy/install` | `ntfy:read` | 查看托管程序的安装信息与进度 |
| POST | `/api/ntfy/install` | `ntfy:write` | 在线安装或更新托管程序 |
| POST | `/api/ntfy/install/check` | `ntfy:write` | 检查托管程序的更新 |
| POST | `/api/ntfy/install/rollback` | `ntfy:write` | 切换到保存的旧版本 |
| DELETE | `/api/ntfy/install` | `ntfy:write` | 卸载托管程序 |
| DELETE | `/api/ntfy/install/backups/{id}` | `ntfy:write` | 删除保存的旧版本 |
| POST | `/api/ntfy/reset` | `ntfy:write` | 恢复模块默认配置 |

## 性能监控

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/perf/logs` | `perf:read` | 查看模块运行日志 |
| GET | `/api/perf/logs/sources` | `perf:read` | 列出模块日志的全部来源 |
| GET | `/api/perf/logs/export` | `perf:read` | 导出模块运行日志 |
| GET | `/api/perf/logs/context` | `perf:read` | 查看模块日志的前后文 |
| GET | `/api/perf/logs/stats` | `perf:read` | 模块日志异常概览 |
| GET | `/api/perf/logs/debug` | `perf:read` | 查看模块日志的临时调试状态 |
| POST | `/api/perf/logs/debug` | `perf:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/perf/logs/debug` | `perf:write` | 结束模块日志的临时调试 |
| DELETE | `/api/perf/logs` | `perf:write` | 清空模块运行日志 |
| GET | `/api/perf/rules` | `perf:read` | 获取性能告警规则列表 |
| POST | `/api/perf/rules` | `perf:write` | 新增性能告警规则 |
| POST | `/api/perf/rules/{key}/copy` | `perf:write` | 复制性能告警规则 |
| PUT | `/api/perf/rules/{key}` | `perf:write` | 修改性能告警规则 |
| DELETE | `/api/perf/rules/{key}` | `perf:write` | 删除性能告警规则 |
| PUT | `/api/perf/rules/{key}/enable` | `perf:write` | 启用或停用性能告警规则 |
| PUT | `/api/perf/rules-order` | `perf:write` | 调整性能告警规则排序 |
| PUT | `/api/perf/rules-enable` | `perf:write` | 批量启用或停用性能告警规则 |
| POST | `/api/perf/rules-delete` | `perf:write` | 批量删除性能告警规则 |
| PUT | `/api/perf/rules-group` | `perf:write` | 批量设置性能告警规则分组 |
| GET | `/api/perf/metrics` | `perf:read` | 可用于告警的指标 |
| GET | `/api/perf/overview` | `perf:read` | 主机与进程历史（?range=60s|1h|24h） |
| GET | `/api/perf/sites` | `perf:read` | 各站点最近约 60 秒的指标 |
| GET | `/api/perf/alerts` | `perf:read` | 进行中的告警（计时中与已触发） |
| GET | `/api/perf/processes` | `perf:read` | 托管进程（frpc、tailscaled 等）当前与最近约 60 秒的资源占用 |

## 可用性监控

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/uptime/logs` | `uptime:read` | 查看模块运行日志 |
| GET | `/api/uptime/logs/sources` | `uptime:read` | 列出模块日志的全部来源 |
| GET | `/api/uptime/logs/export` | `uptime:read` | 导出模块运行日志 |
| GET | `/api/uptime/logs/context` | `uptime:read` | 查看模块日志的前后文 |
| GET | `/api/uptime/logs/stats` | `uptime:read` | 模块日志异常概览 |
| GET | `/api/uptime/logs/debug` | `uptime:read` | 查看模块日志的临时调试状态 |
| POST | `/api/uptime/logs/debug` | `uptime:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/uptime/logs/debug` | `uptime:write` | 结束模块日志的临时调试 |
| DELETE | `/api/uptime/logs` | `uptime:write` | 清空模块运行日志 |
| GET | `/api/uptime/monitors` | `uptime:read` | 获取可用性监控目标列表 |
| POST | `/api/uptime/monitors` | 仅登录会话 | 新增可用性监控目标 |
| POST | `/api/uptime/monitors/{key}/copy` | 仅登录会话 | 复制可用性监控目标 |
| PUT | `/api/uptime/monitors/{key}` | `uptime:write` | 修改可用性监控目标 |
| DELETE | `/api/uptime/monitors/{key}` | `uptime:write` | 删除可用性监控目标 |
| PUT | `/api/uptime/monitors/{key}/enable` | `uptime:write` | 启用或停用可用性监控目标 |
| PUT | `/api/uptime/monitors-order` | `uptime:write` | 调整可用性监控目标排序 |
| PUT | `/api/uptime/monitors-enable` | `uptime:write` | 批量启用或停用可用性监控目标 |
| POST | `/api/uptime/monitors-delete` | `uptime:write` | 批量删除可用性监控目标 |
| PUT | `/api/uptime/monitors-group` | `uptime:write` | 批量设置可用性监控目标分组 |
| GET | `/api/uptime/windows` | `uptime:read` | 获取维护窗口列表 |
| POST | `/api/uptime/windows` | `uptime:write` | 新增维护窗口 |
| POST | `/api/uptime/windows/{key}/copy` | `uptime:write` | 复制维护窗口 |
| PUT | `/api/uptime/windows/{key}` | `uptime:write` | 修改维护窗口 |
| DELETE | `/api/uptime/windows/{key}` | `uptime:write` | 删除维护窗口 |
| PUT | `/api/uptime/windows/{key}/enable` | `uptime:write` | 启用或停用维护窗口 |
| PUT | `/api/uptime/windows-order` | `uptime:write` | 调整维护窗口排序 |
| PUT | `/api/uptime/windows-enable` | `uptime:write` | 批量启用或停用维护窗口 |
| POST | `/api/uptime/windows-delete` | `uptime:write` | 批量删除维护窗口 |
| GET | `/api/uptime/settings` | `uptime:read` | 读取可用性监控设置 |
| PUT | `/api/uptime/settings` | `uptime:write` | 保存可用性监控设置 |
| GET | `/api/uptime/status` | `uptime:read` | 可用性监控总体状态 |
| GET | `/api/uptime/monitors/{key}/samples` | `uptime:read` | 监控的采样记录 |
| POST | `/api/uptime/monitors/{key}/check` | `uptime:write` | 立即检查一次 |
| GET | `/api/uptime/incidents` | `uptime:read` | 最近的故障与恢复记录 |
| POST | `/api/uptime/test` | `uptime:write` | 按未保存的配置测试一次 |

## 网络诊断

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/nettools/logs` | `nettools:read` | 查看模块运行日志 |
| GET | `/api/nettools/logs/sources` | `nettools:read` | 列出模块日志的全部来源 |
| GET | `/api/nettools/logs/export` | `nettools:read` | 导出模块运行日志 |
| GET | `/api/nettools/logs/context` | `nettools:read` | 查看模块日志的前后文 |
| GET | `/api/nettools/logs/stats` | `nettools:read` | 模块日志异常概览 |
| GET | `/api/nettools/logs/debug` | `nettools:read` | 查看模块日志的临时调试状态 |
| POST | `/api/nettools/logs/debug` | `nettools:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/nettools/logs/debug` | `nettools:write` | 结束模块日志的临时调试 |
| DELETE | `/api/nettools/logs` | `nettools:write` | 清空模块运行日志 |
| POST | `/api/nettools/run` | `nettools:write` | 运行诊断工具，返回任务（tool: ping / traceroute / tcp / dns / speed / scan） |
| GET | `/api/nettools/tasks` | `nettools:read` | 最近的诊断任务 |
| GET | `/api/nettools/tasks/{id}` | `nettools:read` | 任务详情与输出 |
| DELETE | `/api/nettools/tasks/{id}` | `nettools:write` | 取消运行中的任务，或删除已结束的任务 |
| GET | `/api/nettools/settings` | `nettools:read` | 诊断设置 |
| PUT | `/api/nettools/settings` | `nettools:write` | 修改禁止探测列表 |
| GET | `/api/nettools/networks` | `nettools:read` | 本机可用于局域网扫描的网段 |

## 配置备份

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/backup/logs` | `backup:read` | 查看模块运行日志 |
| GET | `/api/backup/logs/sources` | `backup:read` | 列出模块日志的全部来源 |
| GET | `/api/backup/logs/export` | `backup:read` | 导出模块运行日志 |
| GET | `/api/backup/logs/context` | `backup:read` | 查看模块日志的前后文 |
| GET | `/api/backup/logs/stats` | `backup:read` | 模块日志异常概览 |
| GET | `/api/backup/logs/debug` | `backup:read` | 查看模块日志的临时调试状态 |
| POST | `/api/backup/logs/debug` | `backup:write` | 临时开启模块日志的调试级别 |
| DELETE | `/api/backup/logs/debug` | `backup:write` | 结束模块日志的临时调试 |
| DELETE | `/api/backup/logs` | `backup:write` | 清空模块运行日志 |
| GET | `/api/backup/targets` | `backup:read` | 获取备份目的地列表 |
| POST | `/api/backup/targets` | `backup:write` | 新增备份目的地 |
| POST | `/api/backup/targets/{key}/copy` | `backup:write` | 复制备份目的地 |
| PUT | `/api/backup/targets/{key}` | `backup:write` | 修改备份目的地 |
| DELETE | `/api/backup/targets/{key}` | `backup:write` | 删除备份目的地 |
| PUT | `/api/backup/targets/{key}/enable` | `backup:write` | 启用或停用备份目的地 |
| PUT | `/api/backup/targets-order` | `backup:write` | 调整备份目的地排序 |
| PUT | `/api/backup/targets-enable` | `backup:write` | 批量启用或停用备份目的地 |
| POST | `/api/backup/targets-delete` | `backup:write` | 批量删除备份目的地 |
| GET | `/api/backup/settings` | `backup:read` | 备份设置 |
| PUT | `/api/backup/settings` | `backup:write` | 修改备份设置（口令传占位符表示保持不变） |
| GET | `/api/backup/secrets` | 仅登录会话 | 查看密钥明文 |
| POST | `/api/backup/run` | `backup:write` | 立即备份一次 |
| GET | `/api/backup/status` | `backup:read` | 最近一次备份结果与下次执行时间 |
| GET | `/api/backup/mounts` | `backup:read` | 可作为备份目的地的存储挂载点 |
| GET | `/api/backup/mail-channels` | `backup:read` | 可作为备份目的地的邮件渠道（来自通知中心） |
| GET | `/api/backup/local` | 仅登录会话 | 本地备份文件列表 |
| GET | `/api/backup/local/{name}` | 仅登录会话 | 下载本地备份文件 |

## DNS 服务商凭据

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/dnscreds/credentials` | `dnscreds:read` | 获取 DNS 服务商凭据列表 |
| POST | `/api/dnscreds/credentials` | `dnscreds:write` | 新增DNS 服务商凭据 |
| POST | `/api/dnscreds/credentials/{key}/copy` | `dnscreds:write` | 复制DNS 服务商凭据 |
| PUT | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | 修改 DNS 服务商凭据 |
| DELETE | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | 删除 DNS 服务商凭据 |
| PUT | `/api/dnscreds/credentials/{key}/enable` | `dnscreds:write` | 启用或停用DNS 服务商凭据 |
| PUT | `/api/dnscreds/credentials-order` | `dnscreds:write` | 调整DNS 服务商凭据排序 |
| PUT | `/api/dnscreds/credentials-enable` | `dnscreds:write` | 批量启用或停用DNS 服务商凭据 |
| POST | `/api/dnscreds/credentials-delete` | `dnscreds:write` | 批量删除DNS 服务商凭据 |
| GET | `/api/dnscreds/credentials/{key}/secrets` | `dnscreds:write` | 查看密钥明文 |
| GET | `/api/dnscreds/providers` | `dnscreds:read` | 获取 DNS 服务商列表 |

## 文件服务共享用户

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/fileusers` | `fileusers:read` | 读取文件服务共享用户 |
| PUT | `/api/fileusers` | `fileusers:write` | 保存文件服务共享用户 |
| GET | `/api/fileusers/secrets` | `fileusers:write` | 查看共享用户密码明文 |

## 系统

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/health` | 免登录 | 健康检查 |
| GET | `/api/session` | 任意有效令牌 | 查看当前认证身份 |
| GET | `/api/status` | `status:read` | 查看系统与各模块状态 |
| PUT | `/api/system/server-name` | 仅登录会话 | 设置服务器名称 |
| GET | `/api/system/security` | `system:read` | 查看管理端安全评分 |
| PUT | `/api/system/security/ack` | 仅登录会话 | 忽略或恢复安全加固提醒 |
| GET | `/api/logs` | `logs:read` | 查看系统日志 |
| GET | `/api/logs/sources` | `logs:read` | 列出系统日志的全部来源 |
| GET | `/api/logs/export` | `logs:read` | 导出系统日志 |
| GET | `/api/logs/context` | `logs:read` | 查看系统日志的前后文 |
| GET | `/api/logs/multi` | `logs:read` | 跨模块查询运行日志 |
| GET | `/api/logs/multi/export` | `logs:read` | 跨模块导出运行日志 |
| GET | `/api/logs/stats` | `logs:read` | 系统日志异常概览 |
| GET | `/api/logs/storage` | `logs:read` | 查看运行日志的存储状态 |
| GET | `/api/logs/debug` | `logs:read` | 查看系统日志的临时调试状态 |
| POST | `/api/logs/debug` | `logs:write` | 临时开启系统日志的调试级别 |
| DELETE | `/api/logs/debug` | `logs:write` | 结束系统日志的临时调试 |
| POST | `/api/logs/redact` | `logs:read` | 脱敏日志片段 |
| GET | `/api/logs/timeline` | `logs:read` | 查询故障时间线 |
| GET | `/api/logs/timeline/objects` | `logs:read` | 列出故障时间线可选的对象 |
| GET | `/api/instances` | `instances:read` | 读取实例收藏 |
| PUT | `/api/instances` | `instances:write` | 保存实例收藏 |
| GET | `/api/instances/status` | `instances:read` | 汇总已绑定实例的状态 |
| PUT | `/api/instances/{key}/binding` | 仅登录会话 | 绑定实例的只读令牌 |
| DELETE | `/api/instances/{key}/binding` | 仅登录会话 | 解除实例绑定 |
| GET | `/api/system/settings` | 仅登录会话 | 读取全局设置 |
| PUT | `/api/system/settings` | 仅登录会话 | 保存全局设置 |
| GET | `/api/system/settings/secrets` | 仅登录会话 | 查看第三方登录 Client Secret 明文 |
| POST | `/api/system/settings/syslog-test` | 仅登录会话 | 发送 syslog 测试日志 |
| GET | `/api/system/info` | `status:read` | 查看系统信息 |
| GET | `/api/system/storage` | `system:read` | 查看存储占用 |
| GET | `/api/system/nettraffic` | `status:read` | 查询网卡流量统计 |
| DELETE | `/api/system/nettraffic` | 仅登录会话 | 清空网卡流量统计 |
| GET | `/api/system/update` | `status:read` | 检查新版本与安全公告 |
| GET | `/api/system/update/state` | `status:read` | 查看上次检查更新的结果 |
| POST | `/api/system/upgrade` | 仅登录会话 | 在线升级到最新版本 |
| GET | `/api/system/upgrade/status` | 仅登录会话 | 查看在线升级进度 |
| POST | `/api/system/upgrade/cancel` | 仅登录会话 | 取消在线升级 |
| POST | `/api/system/upgrade/upload` | 仅登录会话 | 上传升级包升级 |
| GET | `/api/system/backup` | 仅登录会话 | 下载配置备份 |
| GET | `/api/system/diagnostics` | 仅登录会话 | 导出脱敏诊断包 |
| GET | `/api/audit` | 仅登录会话 | 查询操作审计日志 |
| GET | `/api/metrics` | `metrics:read` | Prometheus 全局指标 |
| GET | `/api/history` | 仅登录会话 | 列出配置历史版本 |
| GET | `/api/history/{name}/{id}/diff` | 仅登录会话 | 比较历史版本与当前配置 |
| GET | `/api/history/{name}/{id}/changes` | 仅登录会话 | 回滚到历史版本的对象级变化 |
| POST | `/api/history/{name}/{id}/restore` | 仅登录会话 | 回滚配置到历史版本 |
| POST | `/api/system/restore` | 仅登录会话 | 从备份恢复配置 |
| POST | `/api/system/restore/check` | 仅登录会话 | 恢复预检 |
| POST | `/api/system/restart` | 仅登录会话 | 重启 Gately |
| GET | `/api/system/confirm` | 仅登录会话 | 查看待确认的配置变更 |
| GET | `/api/system/confirm/connect` | 仅登录会话 | 确认配置变更 |
| POST | `/api/system/confirm/rollback` | 仅登录会话 | 立即回滚待确认的配置变更 |
| POST | `/api/system/changeset/begin` | 仅登录会话 | 开始批量修改 |
| POST | `/api/system/changeset/check` | 仅登录会话 | 检查批量修改能否正常生效 |
| POST | `/api/system/changeset/apply` | 仅登录会话 | 批量修改全部生效 |
| POST | `/api/system/changeset/discard` | 仅登录会话 | 放弃批量修改 |
| GET | `/api/system/access-path` | 仅登录会话 | 查看当前访问路径 |
| GET | `/api/system/refs/{kind}/{key}` | 仅登录会话 | 查看对象的引用与变更影响 |
| POST | `/api/system/access-path/check` | 仅登录会话 | 检查修改是否影响当前访问路径 |
| POST | `/api/system/selfcheck` | 仅登录会话 | 网络与配置自检 |
| PUT | `/api/system/selfcheck/ignore` | 仅登录会话 | 忽略或恢复自检项 |
| GET | `/api/system/public-ip` | `status:read` | 查看本机公网地址 |
| POST | `/api/system/public-ip` | 仅登录会话 | 查询本机公网地址 |
| GET | `/api/system/onboarding` | 仅登录会话 | 首次启动引导状态 |
| POST | `/api/system/onboarding/dismiss` | 仅登录会话 | 完成或关闭首次启动引导 |
| POST | `/api/system/onboarding/scenes` | 仅登录会话 | 记录选择的使用场景 |
| POST | `/api/system/onboarding/done` | 仅登录会话 | 把「开始使用」清单项标记为完成 |
| POST | `/api/system/probe` | 仅登录会话 | 测试后端地址是否可达 |
| GET | `/api/geoip/lookup` | 任意有效令牌 | 批量查询 IP 归属地 |
| GET | `/api/openapi.json` | 任意有效令牌 | 获取本 API 的 OpenAPI 描述 |

## 配置导入

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| POST | `/api/import/lucky` | `import:write` | 导入 Lucky 配置 |

## API 令牌

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/tokens` | 仅登录会话 | 列出 API 令牌 |
| GET | `/api/tokens/scopes` | 仅登录会话 | 列出可授权的权限域 |
| POST | `/api/tokens` | 仅登录会话 | 创建 API 令牌 |
| PUT | `/api/tokens/order` | 仅登录会话 | 调整 API 令牌的排序 |
| PUT | `/api/tokens/group` | 仅登录会话 | 批量设置 API 令牌的分组 |
| PUT | `/api/tokens/{id}` | 仅登录会话 | 修改 API 令牌的名称、分组、权限、过期时间与启停 |
| POST | `/api/tokens/{id}/regenerate` | 仅登录会话 | 重新生成令牌明文 |
| DELETE | `/api/tokens/{id}` | 仅登录会话 | 删除 API 令牌 |

## 账号

| 方法 | 路径 | 所需权限 | 说明 |
| --- | --- | --- | --- |
| PUT | `/api/account` | 仅登录会话 | 修改管理员用户名与密码 |
| POST | `/api/account/sessions/revoke` | 仅登录会话 | 退出所有设备 |
| PUT | `/api/account/ui-language` | 仅登录会话 | 记录管理界面语言 |
| GET | `/api/account/ui-theme` | 仅登录会话 | 读取管理界面主题偏好 |
| PUT | `/api/account/ui-theme` | 仅登录会话 | 保存管理界面主题偏好 |
| POST | `/api/account/password-check` | 仅登录会话 | 预检密码强度 |
| GET | `/api/account/password-login` | 仅登录会话 | 查看密码登录是否已关闭 |
| PUT | `/api/account/password-login` | 仅登录会话 | 关闭或开启管理员的密码登录 |
| GET | `/api/account/passkeys` | 仅登录会话 | 列出已注册的 Passkey |
| POST | `/api/account/passkeys/begin` | 仅登录会话 | 开始注册 Passkey |
| POST | `/api/account/passkeys` | 仅登录会话 | 完成注册 Passkey |
| DELETE | `/api/account/passkeys/{id}` | 仅登录会话 | 删除 Passkey |
| GET | `/api/account/users` | 仅登录会话 | 列出只读账号 |
| POST | `/api/account/users` | 仅登录会话 | 创建只读账号 |
| PUT | `/api/account/users/{name}` | 仅登录会话 | 重置只读账号密码 |
| DELETE | `/api/account/users/{name}` | 仅登录会话 | 删除只读账号 |
| GET | `/api/account/totp` | 仅登录会话 | 查看两步验证状态 |
| POST | `/api/account/totp/setup` | 仅登录会话 | 生成两步验证密钥 |
| POST | `/api/account/totp/enable` | 仅登录会话 | 启用两步验证 |
| POST | `/api/account/totp/disable` | 仅登录会话 | 关闭两步验证 |

## 数据结构

### app.healthResp

| 字段 | 类型 |
| --- | --- |
| `status` | string |

### backup.LocalFile

| 字段 | 类型 |
| --- | --- |
| `modTime` | 时间 (RFC 3339) |
| `name` | string |
| `size` | integer |

### backup.Result

| 字段 | 类型 |
| --- | --- |
| `error` | string |
| `file` | string |
| `ok` | boolean |
| `pruned` | integer |
| `target` | string |

### backup.Settings

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### backup.Status

| 字段 | 类型 |
| --- | --- |
| `lastRun` | 时间 (RFC 3339) |
| `manual` | boolean |
| `nextRun` | 时间 (RFC 3339) |
| `results` | 数组 of `backup.Result` |
| `running` | boolean |

### backup.Target

| 字段 | 类型 |
| --- | --- |
| `channel` | string |
| `dir` | string |
| `enable` | boolean |
| `key` | string |
| `kind` | string |
| `mount` | string |
| `name` | string |

### backup.settingsView

| 字段 | 类型 |
| --- | --- |
| `effectiveName` | string |
| `enable` | boolean |
| `hasPassword` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### banlist.Entry

| 字段 | 类型 |
| --- | --- |
| `count` | integer |
| `created` | 时间 (RFC 3339) |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | 时间 (RFC 3339) |

### cloudflared.Tunnel

| 字段 | 类型 |
| --- | --- |
| `apiToken` | string |
| `edgeIpVersion` | string |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mode` | string |
| `name` | string |
| `protocol` | string |
| `remark` | string |
| `service` | string |
| `token` | string |

### cron.Task

| 字段 | 类型 |
| --- | --- |
| `command` | string |
| `enable` | boolean |
| `group` | string |
| `http` | `webhook.Config` |
| `key` | string |
| `logOutput` | string |
| `muteFail` | boolean |
| `name` | string |
| `remark` | string |
| `retries` | integer |
| `retryInterval` | integer |
| `spec` | string |
| `type` | string |

### crud.batchDeleteRequest

| 字段 | 类型 |
| --- | --- |
| `keys` | 数组 of string |

### crud.batchEnableRequest

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `keys` | 数组 of string |

### crud.enableRequest

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |

### crud.groupRequest

| 字段 | 类型 |
| --- | --- |
| `group` | string |
| `keys` | 数组 of string |

### crud.orderRequest

| 字段 | 类型 |
| --- | --- |
| `keys` | 数组 of string |

### ddns.Record

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `line` | string |
| `proxied` | boolean |
| `remark` | string |
| `sub` | string |
| `ttl` | integer |
| `type` | string |
| `value` | string |
| `zone` | string |

### ddns.RemoteDeleteResult

| 字段 | 类型 |
| --- | --- |
| `deleted` | integer |
| `domain` | string |
| `error` | string |
| `key` | string |
| `type` | string |

### ddns.Task

| 字段 | 类型 |
| --- | --- |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `forceInterval` | integer |
| `group` | string |
| `httpTimeout` | integer |
| `interval` | integer |
| `ipv4` | `ipsource.Source` |
| `ipv6` | `ipsource.Source` |
| `key` | string |
| `name` | string |
| `provider` | string |
| `records` | 数组 of `ddns.Record` |
| `remark` | string |
| `webhook` | `webhook.Config` |

### ddns.recordLayout

| 字段 | 类型 |
| --- | --- |
| `group` | string |
| `key` | string |

### ddns.recordsLayoutRequest

| 字段 | 类型 |
| --- | --- |
| `records` | 数组 of `ddns.recordLayout` |

### ddns.remoteDeleteRequest

| 字段 | 类型 |
| --- | --- |
| `records` | 数组 of string |
| `task` | `ddns.Task` |

### dnscreds.Credential

| 字段 | 类型 |
| --- | --- |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `provider` | string |
| `remark` | string |

### dnsprovider.Credentials

| 字段 | 类型 |
| --- | --- |
| `extra` | 映射 of string |
| `id` | string |
| `secret` | string |

### dnsprovider.Field

| 字段 | 类型 |
| --- | --- |
| `key` | string |
| `label` | string |
| `multiline` | boolean |
| `options` | 数组 of `dnsprovider.Option` |
| `placeholder` | string |
| `required` | boolean |

### dnsprovider.Meta

| 字段 | 类型 |
| --- | --- |
| `docUrl` | string |
| `extra` | 数组 of `dnsprovider.Field` |
| `idLabel` | string |
| `name` | string |
| `secretLabel` | string |
| `supportsAcme` | boolean |
| `supportsDelete` | boolean |
| `supportsLine` | boolean |
| `supportsProxied` | boolean |
| `supportsRemark` | boolean |
| `title` | string |

### dnsprovider.Option

| 字段 | 类型 |
| --- | --- |
| `label` | string |
| `value` | string |

### easytier.Instance

| 字段 | 类型 |
| --- | --- |
| `autoFirewall` | boolean |
| `devName` | string |
| `dhcp` | boolean |
| `enable` | boolean |
| `enableExitNode` | boolean |
| `env` | string |
| `exitNodes` | string |
| `extraArgs` | string |
| `group` | string |
| `hostname` | string |
| `ipv4` | string |
| `kcpProxy` | boolean |
| `key` | string |
| `latencyFirst` | boolean |
| `listeners` | string |
| `name` | string |
| `networkName` | string |
| `networkSecret` | string |
| `noTun` | boolean |
| `peers` | string |
| `portForwards` | string |
| `proxyNetworks` | string |
| `quicProxy` | boolean |
| `remark` | string |

### easytier.PeerView

| 字段 | 类型 |
| --- | --- |
| `cost` | string |
| `direct` | boolean |
| `ip` | string |
| `latencyMs` | number |
| `loss` | string |
| `name` | string |
| `nat` | string |
| `rx` | string |
| `tunnel` | string |
| `tx` | string |
| `version` | string |

### easytier.SelfView

| 字段 | 类型 |
| --- | --- |
| `ip` | string |
| `listeners` | 数组 of string |
| `name` | string |
| `nat` | string |
| `publicIps` | 数组 of string |

### easytier.Settings

| 字段 | 类型 |
| --- | --- |
| `corePath` | string |
| `installProxy` | string |

### easytier.SettingsView

| 字段 | 类型 |
| --- | --- |
| `core` | string |
| `settings` | `easytier.Settings` |

### easytier.StatusView

| 字段 | 类型 |
| --- | --- |
| `cli` | string |
| `core` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `name` | string |
| `peers` | 数组 of `easytier.PeerView` |
| `peersDirect` | integer |
| `self` | `easytier.SelfView` |
| `status` | string |
| `version` | string |

### events.TypeInfo

| 字段 | 类型 |
| --- | --- |
| `level` | string |
| `name` | string |
| `type` | string |

### filebrowser.Instance

| 字段 | 类型 |
| --- | --- |
| `accessUrls` | 数组 of string |
| `adminPassword` | string |
| `adminUser` | string |
| `authMethod` | string |
| `baseUrl` | string |
| `disableWebDav` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `listenIp` | string |
| `locale` | string |
| `name` | string |
| `port` | integer |
| `proxyHeader` | string |
| `remark` | string |
| `sources` | 数组 of `filebrowser.Source` |
| `tokenHours` | integer |
| `trustProxyHeaders` | boolean |

### filebrowser.Source

| 字段 | 类型 |
| --- | --- |
| `name` | string |
| `path` | string |
| `readOnly` | boolean |

### frp.BinaryView

| 字段 | 类型 |
| --- | --- |
| `binary` | string |
| `error` | string |
| `version` | string |

### frp.Client

| 字段 | 类型 |
| --- | --- |
| `access` | `frp.ClientAccess` |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `name` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientAccess

| 字段 | 类型 |
| --- | --- |
| `httpPort` | integer |
| `httpScheme` | string |
| `httpsPort` | integer |
| `subdomainHost` | string |

### frp.ClientProxyStatus

| 字段 | 类型 |
| --- | --- |
| `err` | string |
| `localAddr` | string |
| `name` | string |
| `plugin` | string |
| `remoteAddr` | string |
| `status` | string |
| `type` | string |

### frp.ClientSettings

| 字段 | 类型 |
| --- | --- |
| `extraConfig` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientStatus

| 字段 | 类型 |
| --- | --- |
| `error` | string |
| `proxies` | 数组 of `frp.ClientProxyStatus` |
| `running` | boolean |

### frp.ConnSource

| 字段 | 类型 |
| --- | --- |
| `count` | integer |
| `first` | 时间 (RFC 3339) |
| `ip` | string |
| `last` | 时间 (RFC 3339) |

### frp.ImportRequest

| 字段 | 类型 |
| --- | --- |
| `apply` | boolean |
| `content` | string |
| `name` | string |
| `proxyMode` | string |
| `role` | string |
| `target` | string |

### frp.ImportResponse

| 字段 | 类型 |
| --- | --- |
| `added` | integer |
| `applied` | boolean |
| `client` | `frp.ClientSettings` |
| `key` | string |
| `proxies` | 数组 of `frp.Proxy` |
| `role` | string |
| `server` | `frp.ServerSettings` |
| `warnings` | 数组 of string |

### frp.Proxy

| 字段 | 类型 |
| --- | --- |
| `client` | string |
| `customDomains` | 数组 of string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `localIp` | string |
| `localPort` | integer |
| `name` | string |
| `remark` | string |
| `remotePort` | integer |
| `secretKey` | string |
| `subdomain` | string |
| `type` | string |
| `useCompression` | boolean |
| `useEncryption` | boolean |

### frp.ProxyConnStats

| 字段 | 类型 |
| --- | --- |
| `last` | 时间 (RFC 3339) |
| `lastMinute` | integer |
| `minutes` | 数组 of integer |
| `recent` | integer |
| `sources` | 数组 of `frp.ConnSource` |
| `total` | integer |

### frp.Server

| 字段 | 类型 |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `ipDenyList` | 数组 of string |
| `ipDenySets` | 数组 of string |
| `ipList` | 数组 of string |
| `ipMode` | string |
| `ipSets` | 数组 of string |
| `kcpBindPort` | integer |
| `key` | string |
| `name` | string |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerClientStatus

| 字段 | 类型 |
| --- | --- |
| `clientId` | string |
| `clientIp` | string |
| `disconnectedAt` | integer |
| `firstConnectedAt` | integer |
| `hostname` | string |
| `lastConnectedAt` | integer |
| `online` | boolean |
| `runId` | string |
| `user` | string |
| `version` | string |

### frp.ServerProxyStatus

| 字段 | 类型 |
| --- | --- |
| `clientVersion` | string |
| `conns` | `frp.ProxyConnStats` |
| `curConns` | integer |
| `domains` | 数组 of string |
| `lastCloseTime` | string |
| `lastStartTime` | string |
| `name` | string |
| `remotePort` | integer |
| `status` | string |
| `todayTrafficIn` | integer |
| `todayTrafficOut` | integer |
| `type` | string |
| `user` | string |

### frp.ServerSettings

| 字段 | 类型 |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `extraConfig` | string |
| `ipDenyList` | 数组 of string |
| `ipDenySets` | 数组 of string |
| `ipList` | 数组 of string |
| `ipMode` | string |
| `ipSets` | 数组 of string |
| `kcpBindPort` | integer |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerStatus

| 字段 | 类型 |
| --- | --- |
| `clientList` | 数组 of `frp.ServerClientStatus` |
| `clients` | integer |
| `clientsSupported` | boolean |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `proxyList` | 数组 of `frp.ServerProxyStatus` |
| `running` | boolean |
| `timelineStart` | integer |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.ServerSummary

| 字段 | 类型 |
| --- | --- |
| `clients` | integer |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `running` | boolean |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.Settings

| 字段 | 类型 |
| --- | --- |
| `frpcPath` | string |
| `frpsPath` | string |

### frp.SettingsView

| 字段 | 类型 |
| --- | --- |
| `frpc` | `frp.BinaryView` |
| `frps` | `frp.BinaryView` |
| `settings` | `frp.Settings` |

### frp.StatusView

| 字段 | 类型 |
| --- | --- |
| `clients` | 映射 of `frp.ClientStatus` |
| `servers` | 映射 of `frp.ServerSummary` |

### geoip.ASNResult

| 字段 | 类型 |
| --- | --- |
| `number` | integer |
| `org` | string |

### geoip.Info

| 字段 | 类型 |
| --- | --- |
| `buildTime` | 时间 (RFC 3339) |
| `city` | boolean |
| `loaded` | boolean |
| `size` | integer |
| `type` | string |

### guard.AllowHostStatus

| 字段 | 类型 |
| --- | --- |
| `addresses` | 数组 of string |
| `error` | string |
| `host` | string |
| `updatedAt` | 时间 (RFC 3339) |

### guard.BanView

| 字段 | 类型 |
| --- | --- |
| `count` | integer |
| `created` | 时间 (RFC 3339) |
| `jail` | string |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | 时间 (RFC 3339) |

### guard.FirewallStatus

| 字段 | 类型 |
| --- | --- |
| `active` | boolean |
| `backend` | string |
| `checkedAt` | 时间 (RFC 3339) |
| `dropped` | 映射 of integer |
| `enabled` | boolean |
| `error` | string |
| `hits` | 映射 of integer |
| `openPorts` | integer |
| `reason` | string |
| `redirect` | boolean |
| `trapPorts` | string |
| `trapSkipped` | 数组 of integer |
| `version` | string |

### guard.Jail

| 字段 | 类型 |
| --- | --- |
| `anyStatus` | boolean |
| `banTime` | integer |
| `enable` | boolean |
| `filter` | string |
| `findTime` | integer |
| `group` | string |
| `ignore` | string |
| `key` | string |
| `maxRetry` | integer |
| `name` | string |
| `observe` | boolean |
| `preset` | string |
| `remark` | string |
| `source` | string |
| `target` | string |
| `unknownHost` | boolean |

### guard.Platform

| 字段 | 类型 |
| --- | --- |
| `docker` | boolean |
| `inDocker` | boolean |
| `journal` | boolean |
| `os` | string |

### guard.ScanSettings

| 字段 | 类型 |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `excludePorts` | string |
| `ipv6Strict` | boolean |
| `threshold` | integer |

### guard.Settings

| 字段 | 类型 |
| --- | --- |
| `banSeconds` | integer |
| `firewall` | boolean |
| `ignoreList` | 数组 of string |
| `ignorePrivate` | boolean |
| `increment` | boolean |
| `maxBanSeconds` | integer |
| `scan` | `guard.ScanSettings` |
| `trap` | `guard.TrapSettings` |

### guard.Status

| 字段 | 类型 |
| --- | --- |
| `allowHosts` | 数组 of `guard.AllowHostStatus` |
| `bans` | integer |
| `firewall` | `guard.FirewallStatus` |
| `platform` | `guard.Platform` |
| `userTrapPorts` | 数组 of integer |

### guard.TestResult

| 字段 | 类型 |
| --- | --- |
| `host` | string |
| `ignored` | boolean |
| `kind` | string |
| `line` | string |
| `matched` | boolean |

### guard.TrapSettings

| 字段 | 类型 |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `ports` | string |

### guard.banRequest

| 字段 | 类型 |
| --- | --- |
| `key` | string |
| `reason` | string |
| `seconds` | integer |

### guard.testRequest

| 字段 | 类型 |
| --- | --- |
| `filter` | string |
| `ignore` | string |
| `lines` | string |
| `source` | string |
| `target` | string |

### hooktest.Result

| 字段 | 类型 |
| --- | --- |
| `missingStunRules` | 数组 of string |
| `script` | `script.Trial` |
| `vars` | 数组 of `hooktest.Var` |
| `webhook` | `webhook.Trial` |

### hooktest.Var

| 字段 | 类型 |
| --- | --- |
| `name` | string |
| `sample` | boolean |
| `value` | string |

### ipsource.DHCPv6Device

| 字段 | 类型 |
| --- | --- |
| `address` | string |
| `addrs` | 数组 of string |
| `duid` | string |
| `hostname` | string |
| `interface` | string |

### ipsource.Source

| 字段 | 类型 |
| --- | --- |
| `command` | string |
| `duid` | string |
| `enable` | boolean |
| `interface` | string |
| `regex` | string |
| `type` | string |
| `urls` | 数组 of string |

### knock.Counters

| 字段 | 类型 |
| --- | --- |
| `accepted` | integer |
| `ignored` | integer |
| `rejected` | integer |

### knock.FirewallStatus

| 字段 | 类型 |
| --- | --- |
| `active` | boolean |
| `allowed` | integer |
| `backend` | string |
| `checkedAt` | 时间 (RFC 3339) |
| `dropped` | integer |
| `error` | string |
| `needed` | boolean |
| `noIPv6` | boolean |
| `ports` | 数组 of string |
| `reason` | string |
| `version` | string |

### knock.GrantView

| 字段 | 类型 |
| --- | --- |
| `addr` | string |
| `identity` | string |
| `ports` | 数组 of string |
| `rule` | string |
| `ruleName` | string |
| `site` | string |
| `siteName` | string |
| `source` | string |
| `until` | 时间 (RFC 3339) |
| `user` | string |

### knock.Identity

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `hmacKey` | string |
| `id` | string |
| `name` | string |
| `remark` | string |

### knock.Rule

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `firewall` | boolean |
| `group` | string |
| `hmacKey` | string |
| `hmacType` | string |
| `identities` | 数组 of `knock.Identity` |
| `key` | string |
| `maxTimeout` | integer |
| `name` | string |
| `ports` | 数组 of string |
| `remark` | string |
| `requireAddr` | boolean |
| `sharedKeyOff` | boolean |
| `singleAddr` | boolean |
| `timeout` | integer |
| `user` | string |

### knock.Settings

| 字段 | 类型 |
| --- | --- |
| `allowLan` | boolean |
| `allowList` | 数组 of string |
| `autoFirewall` | boolean |
| `maxAge` | integer |
| `port` | integer |

### knock.Status

| 字段 | 类型 |
| --- | --- |
| `counters` | `knock.Counters` |
| `firewall` | `knock.FirewallStatus` |
| `grants` | 数组 of `knock.GrantView` |
| `listenError` | string |
| `listening` | boolean |
| `now` | 时间 (RFC 3339) |
| `openStatus` | string |
| `os` | string |
| `port` | integer |

### knock.revokeRequest

| 字段 | 类型 |
| --- | --- |
| `addr` | string |
| `rule` | string |

### mailer.Channel

| 字段 | 类型 |
| --- | --- |
| `key` | string |
| `name` | string |
| `to` | string |

### netbird.ConnView

| 字段 | 类型 |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `url` | string |

### netbird.Instance

| 字段 | 类型 |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `blockInbound` | boolean |
| `daemonAddr` | string |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `localForwarding` | boolean |
| `manageDaemon` | boolean |
| `managementUrl` | string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `serverRoutes` | boolean |
| `setupKey` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### netbird.PeerView

| 字段 | 类型 |
| --- | --- |
| `connType` | string |
| `fqdn` | string |
| `ips` | 数组 of string |
| `lastSeen` | 时间 (RFC 3339) |
| `latencyMs` | number |
| `name` | string |
| `online` | boolean |
| `relay` | string |
| `routes` | 数组 of string |
| `rxBytes` | integer |
| `status` | string |
| `txBytes` | integer |

### netbird.SelfView

| 字段 | 类型 |
| --- | --- |
| `fqdn` | string |
| `ips` | 数组 of string |
| `kernel` | boolean |
| `name` | string |
| `wgPort` | integer |

### netbird.Settings

| 字段 | 类型 |
| --- | --- |
| `installProxy` | string |
| `netbirdPath` | string |

### netbird.SettingsView

| 字段 | 类型 |
| --- | --- |
| `cli` | string |
| `defaultManagementUrl` | string |
| `settings` | `netbird.Settings` |

### netbird.StatusView

| 字段 | 类型 |
| --- | --- |
| `authCode` | string |
| `authUrl` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `daemonStatus` | string |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `management` | `netbird.ConnView` |
| `name` | string |
| `peers` | 数组 of `netbird.PeerView` |
| `peersConnected` | integer |
| `relaysTotal` | integer |
| `relaysUp` | integer |
| `self` | `netbird.SelfView` |
| `signal` | `netbird.ConnView` |
| `version` | string |

### nettools.Request

| 字段 | 类型 |
| --- | --- |
| `cidr` | string |
| `count` | integer |
| `ports` | string |
| `seconds` | integer |
| `server` | string |
| `target` | string |
| `tool` | string |
| `type` | string |
| `url` | string |

### nettools.Settings

| 字段 | 类型 |
| --- | --- |
| `deny` | 数组 of string |

### nettools.Task

| 字段 | 类型 |
| --- | --- |
| `error` | string |
| `finished` | 时间 (RFC 3339) |
| `id` | string |
| `lines` | 数组 of string |
| `result` | 任意 |
| `started` | 时间 (RFC 3339) |
| `status` | string |
| `title` | string |
| `tool` | string |

### notify.Channel

| 字段 | 类型 |
| --- | --- |
| `cipherKey` | string |
| `cipherMode` | string |
| `enable` | boolean |
| `from` | string |
| `fromName` | string |
| `group` | string |
| `host` | string |
| `insecureSkipVerify` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `port` | integer |
| `proxy` | string |
| `remark` | string |
| `secret` | string |
| `security` | string |
| `target` | string |
| `url` | string |
| `user` | string |
| `webhook` | `webhook.Config` |

### notify.Record

| 字段 | 类型 |
| --- | --- |
| `attempts` | integer |
| `backfill` | boolean |
| `channel` | string |
| `error` | string |
| `ok` | boolean |
| `queued` | boolean |
| `rid` | string |
| `rule` | string |
| `time` | 时间 (RFC 3339) |
| `title` | string |
| `type` | string |

### notify.Rule

| 字段 | 类型 |
| --- | --- |
| `channels` | 数组 of string |
| `enable` | boolean |
| `events` | 数组 of string |
| `group` | string |
| `key` | string |
| `minLevel` | string |
| `name` | string |
| `silence` | integer |

### notify.Settings

| 字段 | 类型 |
| --- | --- |
| `backfillHours` | integer |
| `proxy` | string |
| `retries` | integer |

### notify.pendingView

| 字段 | 类型 |
| --- | --- |
| `attempts` | integer |
| `channel` | string |
| `error` | string |
| `id` | string |
| `nextTry` | 时间 (RFC 3339) |
| `queued` | 时间 (RFC 3339) |
| `rule` | string |
| `title` | string |
| `type` | string |

### notify.testWebhookReq

| 字段 | 类型 |
| --- | --- |
| `proxy` | string |
| `webhook` | `webhook.Config` |

### ntfy.Server

| 字段 | 类型 |
| --- | --- |
| `adminPassword` | string |
| `adminUser` | string |
| `baseUrl` | string |
| `behindProxy` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `listenIp` | string |
| `port` | integer |
| `remark` | string |
| `token` | string |

### perf.AlertState

| 字段 | 类型 |
| --- | --- |
| `firedAt` | integer |
| `level` | string |
| `name` | string |
| `rule` | string |
| `since` | integer |
| `state` | string |
| `subject` | string |
| `target` | string |
| `value` | number |

### perf.MetricDef

| 字段 | 类型 |
| --- | --- |
| `id` | string |
| `label` | string |
| `max` | number |
| `scope` | string |
| `unit` | string |
| `window` | boolean |

### perf.Overview

| 字段 | 类型 |
| --- | --- |
| `latest` | `perf.Point` |
| `range` | string |
| `series` | 数组 of `perf.Point` |
| `step` | integer |

### perf.Point

| 字段 | 类型 |
| --- | --- |
| `childCpu` | number |
| `childCpuMax` | number |
| `childRss` | number |
| `cpu` | number |
| `cpuMax` | number |
| `disk` | number |
| `goroutines` | number |
| `load1` | number |
| `mem` | number |
| `procCpu` | number |
| `procCpuMax` | number |
| `procFds` | number |
| `procRss` | number |
| `t` | integer |

### perf.ProcSample

| 字段 | 类型 |
| --- | --- |
| `cpu` | number |
| `rss` | number |
| `t` | integer |

### perf.ProcessView

| 字段 | 类型 |
| --- | --- |
| `cpu` | number |
| `module` | string |
| `name` | string |
| `pid` | integer |
| `program` | string |
| `restarts` | integer |
| `rss` | integer |
| `samples` | 数组 of `perf.ProcSample` |
| `since` | 时间 (RFC 3339) |
| `threads` | integer |

### perf.Rule

| 字段 | 类型 |
| --- | --- |
| `duration` | integer |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `level` | string |
| `metric` | string |
| `minRequests` | integer |
| `name` | string |
| `op` | string |
| `remark` | string |
| `sites` | 数组 of string |
| `threshold` | number |

### perf.SiteView

| 字段 | 类型 |
| --- | --- |
| `active` | integer |
| `err5xx` | number |
| `key` | string |
| `latencies` | integer |
| `name` | string |
| `p95` | number |
| `qps` | number |
| `requests` | integer |
| `upstreams` | 数组 of `perf.UpstreamView` |

### perf.UpstreamView

| 字段 | 类型 |
| --- | --- |
| `conns` | integer |
| `healthy` | boolean |
| `key` | string |
| `route` | string |
| `url` | string |

### portforward.Rule

| 字段 | 类型 |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | 数组 of string |
| `ipDenySets` | 数组 of string |
| `ipList` | 数组 of string |
| `ipMode` | string |
| `ipSets` | 数组 of string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `mode` | string |
| `name` | string |
| `protocols` | 数组 of string |
| `proxyProtocol` | string |
| `remark` | string |
| `targetAddresses` | 数组 of string |
| `targetPorts` | string |
| `udpSessionTimeout` | integer |
| `upstreamProxy` | string |

### proc.State

| 字段 | 类型 |
| --- | --- |
| `error` | string |
| `lastExit` | string |
| `pid` | integer |
| `restarts` | integer |
| `running` | boolean |
| `since` | 时间 (RFC 3339) |

### protoroute.HeaderMatch

| 字段 | 类型 |
| --- | --- |
| `name` | string |
| `value` | string |

### protoroute.Route

| 字段 | 类型 |
| --- | --- |
| `alpn` | 数组 of string |
| `disabled` | boolean |
| `domains` | 数组 of string |
| `headers` | 数组 of `protoroute.HeaderMatch` |
| `knock` | string |
| `name` | string |
| `protocol` | string |
| `proxyProtocol` | string |
| `targetAddresses` | 数组 of string |
| `targetPort` | integer |
| `targetWeb` | string |

### protoroute.Rule

| 字段 | 类型 |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | 数组 of string |
| `ipDenySets` | 数组 of string |
| `ipList` | 数组 of string |
| `ipMode` | string |
| `ipSets` | 数组 of string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `name` | string |
| `protocols` | 数组 of string |
| `proxyProtocol` | string |
| `remark` | string |
| `routes` | 数组 of `protoroute.Route` |
| `sniffTimeout` | number |
| `targetAddresses` | 数组 of string |
| `targetPorts` | string |
| `targetWeb` | string |
| `upstreamProxy` | string |

### rclone.Mount

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mountMode` | string |
| `mountPoint` | string |
| `name` | string |
| `options` | `rclone.Options` |
| `password` | string |
| `preset` | string |
| `readOnly` | boolean |
| `remark` | string |
| `rootPath` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |
| `vendor` | string |

### rclone.Options

| 字段 | 类型 |
| --- | --- |
| `allowNonEmpty` | boolean |
| `allowOther` | boolean |
| `attrTimeout` | string |
| `bufferSize` | string |
| `dirCacheTime` | string |
| `gid` | string |
| `networkMode` | boolean |
| `noModTime` | boolean |
| `readAhead` | string |
| `readChunkSize` | string |
| `uid` | string |
| `umask` | string |
| `vfsCacheMaxAge` | string |
| `vfsCacheMaxSize` | string |
| `vfsCacheMode` | string |
| `volName` | string |

### script.Trial

| 字段 | 类型 |
| --- | --- |
| `durationMs` | integer |
| `error` | string |
| `exitCode` | integer |
| `ok` | boolean |
| `output` | string |
| `timedOut` | boolean |
| `truncated` | boolean |

### sitediag.Check

| 字段 | 类型 |
| --- | --- |
| `at` | 时间 (RFC 3339) |
| `durationMs` | integer |
| `evidence` | 数组 of `sitediag.Evidence` |
| `id` | string |
| `links` | 数组 of `sitediag.Link` |
| `status` | string |

### sitediag.Evidence

| 字段 | 类型 |
| --- | --- |
| `code` | string |
| `params` | 映射 of string |
| `status` | string |

### sitediag.External

| 字段 | 类型 |
| --- | --- |
| `configured` | boolean |
| `evidence` | 数组 of `sitediag.Evidence` |

### sitediag.Link

| 字段 | 类型 |
| --- | --- |
| `kind` | string |
| `query` | string |

### sitediag.Report

| 字段 | 类型 |
| --- | --- |
| `checks` | 数组 of `sitediag.Check` |
| `domain` | string |
| `domains` | 数组 of string |
| `external` | `sitediag.External` |
| `finishedAt` | 时间 (RFC 3339) |
| `listener` | string |
| `site` | string |
| `startedAt` | 时间 (RFC 3339) |
| `status` | string |
| `trust` | 数组 of string |
| `vantage` | string |

### ssl.ACMEConfig

| 字段 | 类型 |
| --- | --- |
| `ca` | string |
| `challenge` | string |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `directoryUrl` | string |
| `disableAuthoritativeCheck` | boolean |
| `disableCname` | boolean |
| `domains` | 数组 of string |
| `eabHmac` | string |
| `eabKid` | string |
| `email` | string |
| `httpPort` | integer |
| `keyType` | string |
| `network` | string |
| `profile` | string |
| `propagationTimeout` | integer |
| `provider` | string |
| `resolvers` | 数组 of string |
| `skipPropagationCheck` | boolean |
| `zone` | string |

### ssl.Cert

| 字段 | 类型 |
| --- | --- |
| `acme` | `ssl.ACMEConfig` |
| `certFile` | string |
| `certPem` | string |
| `certUrl` | string |
| `deploys` | 数组 of `ssl.Deploy` |
| `enable` | boolean |
| `fnosDomain` | string |
| `group` | string |
| `issuedProfile` | string |
| `issuerPem` | string |
| `key` | string |
| `keyFile` | string |
| `keyPem` | string |
| `keyUrl` | string |
| `mapping` | `ssl.Mapping` |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | 时间 (RFC 3339) |
| `urlHeaders` | string |
| `urlProxy` | string |

### ssl.CertMatch

| 字段 | 类型 |
| --- | --- |
| `key` | string |
| `name` | string |

### ssl.Deploy

| 字段 | 类型 |
| --- | --- |
| `certName` | string |
| `command` | string |
| `connection` | string |
| `containers` | 数组 of string |
| `deployedAt` | 时间 (RFC 3339) |
| `deployedHash` | string |
| `dir` | string |
| `enable` | boolean |
| `keyName` | string |
| `remark` | string |
| `type` | string |

### ssl.Mapping

| 字段 | 类型 |
| --- | --- |
| `dir` | string |
| `enable` | boolean |
| `script` | string |

### ssl.testScriptReq

| 字段 | 类型 |
| --- | --- |
| `mapping` | `ssl.Mapping` |
| `remark` | string |

### storage.Mount

| 字段 | 类型 |
| --- | --- |
| `domain` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `name` | string |
| `password` | string |
| `path` | string |
| `readOnly` | boolean |
| `remark` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |

### storage.MountInfo

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `readOnly` | boolean |
| `type` | string |

### stun.Bind

| 字段 | 类型 |
| --- | --- |
| `interface` | string |
| `ip` | string |
| `mode` | string |
| `regex` | string |

### stun.Rule

| 字段 | 类型 |
| --- | --- |
| `autoFirewall` | boolean |
| `autoRetry` | boolean |
| `bind` | `stun.Bind` |
| `disableCheck` | boolean |
| `disableForward` | boolean |
| `enable` | boolean |
| `group` | string |
| `heartbeatInterval` | integer |
| `ipDenyList` | 数组 of string |
| `ipDenySets` | 数组 of string |
| `ipList` | 数组 of string |
| `ipMode` | string |
| `ipSets` | 数组 of string |
| `keepAliveServers` | 数组 of string |
| `key` | string |
| `knock` | string |
| `localPort` | integer |
| `maxConnections` | integer |
| `name` | string |
| `natpmp` | boolean |
| `natpmpGateway` | string |
| `protocol` | string |
| `remark` | string |
| `retryInterval` | integer |
| `script` | string |
| `scriptEnable` | boolean |
| `stunServers` | 数组 of string |
| `stunTimeout` | integer |
| `targetAddresses` | 数组 of string |
| `targetPort` | integer |
| `udpSessionTimeout` | integer |
| `upnp` | boolean |
| `upnpControlUrl` | string |
| `upnpGateway` | string |
| `upnpInternalPort` | integer |
| `upnpLocalHost` | string |
| `useGlobalServers` | boolean |
| `useGlobalWebhook` | boolean |
| `webhook` | `webhook.Config` |
| `webhookOnlyOnChange` | boolean |

### stun.testHookReq

| 字段 | 类型 |
| --- | --- |
| `key` | string |
| `name` | string |
| `script` | string |
| `target` | string |
| `webhook` | `webhook.Config` |

### tailscale.Instance

| 字段 | 类型 |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `advertiseExitNode` | boolean |
| `advertiseRoutes` | 数组 of string |
| `advertiseTags` | 数组 of string |
| `apiClientId` | string |
| `apiClientSecret` | string |
| `authKey` | string |
| `autoFirewall` | boolean |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `deletedServices` | 数组 of string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `loginServer` | string |
| `manageDaemon` | boolean |
| `managedDefinitions` | 映射 of `tailscale.managedDefinition` |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `retiredServices` | 数组 of string |
| `serves` | 数组 of `tailscale.ServeRule` |
| `services` | 数组 of `tailscale.Service` |
| `socket` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### tailscale.PeerView

| 字段 | 类型 |
| --- | --- |
| `active` | boolean |
| `curAddr` | string |
| `dnsName` | string |
| `exitNode` | boolean |
| `exitNodeOption` | boolean |
| `ips` | 数组 of string |
| `lastSeen` | 时间 (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `os` | string |
| `relay` | string |
| `routes` | 数组 of string |
| `rxBytes` | integer |
| `tags` | 数组 of string |
| `txBytes` | integer |

### tailscale.PendingDefinition

| 字段 | 类型 |
| --- | --- |
| `error` | string |
| `name` | string |

### tailscale.ServeApplied

| 字段 | 类型 |
| --- | --- |
| `funnel` | boolean |
| `host` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `target` | string |

### tailscale.ServeRule

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |

### tailscale.ServeRuleView

| 字段 | 类型 |
| --- | --- |
| `active` | boolean |
| `enable` | boolean |
| `error` | string |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |
| `url` | string |

### tailscale.ServeView

| 字段 | 类型 |
| --- | --- |
| `applied` | 数组 of `tailscale.ServeApplied` |
| `busy` | boolean |
| `dnsName` | string |
| `error` | string |
| `rules` | 数组 of `tailscale.ServeRuleView` |
| `running` | boolean |

### tailscale.Service

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `endpoints` | 数组 of `tailscale.ServiceEndpoint` |
| `id` | string |
| `name` | string |
| `remark` | string |
| `tags` | 数组 of string |

### tailscale.ServiceEndpoint

| 字段 | 类型 |
| --- | --- |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |

### tailscale.ServiceEndpointView

| 字段 | 类型 |
| --- | --- |
| `active` | boolean |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |
| `url` | string |

### tailscale.ServiceView

| 字段 | 类型 |
| --- | --- |
| `definition` | string |
| `definitionError` | string |
| `definitionMismatch` | boolean |
| `enable` | boolean |
| `endpoints` | 数组 of `tailscale.ServiceEndpointView` |
| `error` | string |
| `externalTags` | 数组 of string |
| `id` | string |
| `ips` | 数组 of string |
| `name` | string |
| `remark` | string |
| `state` | string |
| `tags` | 数组 of string |

### tailscale.ServicesView

| 字段 | 类型 |
| --- | --- |
| `autoDefine` | boolean |
| `busy` | boolean |
| `definitionError` | string |
| `error` | string |
| `foreign` | 数组 of string |
| `httpsReady` | boolean |
| `pendingDefinitions` | 数组 of `tailscale.PendingDefinition` |
| `running` | boolean |
| `services` | 数组 of `tailscale.ServiceView` |
| `tagSuggestions` | 数组 of string |
| `tagged` | boolean |

### tailscale.Settings

| 字段 | 类型 |
| --- | --- |
| `installProxy` | string |
| `tailscalePath` | string |
| `tailscaledPath` | string |

### tailscale.SettingsView

| 字段 | 类型 |
| --- | --- |
| `cli` | string |
| `settings` | `tailscale.Settings` |

### tailscale.StatusView

| 字段 | 类型 |
| --- | --- |
| `authUrl` | string |
| `backendState` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `health` | 数组 of string |
| `key` | string |
| `magicDnsSuffix` | string |
| `name` | string |
| `peers` | 数组 of `tailscale.PeerView` |
| `self` | `tailscale.PeerView` |
| `tailnet` | string |
| `version` | string |

### tailscale.managedDefinition

| 字段 | 类型 |
| --- | --- |
| `id` | string |
| `tags` | 数组 of string |

### thirdauth.Provider

| 字段 | 类型 |
| --- | --- |
| `clientId` | string |
| `clientSecret` | string |
| `identityClaim` | string |
| `issuer` | string |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `type` | string |

### uptime.Incident

| 字段 | 类型 |
| --- | --- |
| `afterMaintenance` | boolean |
| `monitor` | string |
| `name` | string |
| `notified` | boolean |
| `reason` | string |
| `state` | string |
| `suppressed` | boolean |
| `time` | 时间 (RFC 3339) |

### uptime.Monitor

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `expectStatus` | string |
| `group` | string |
| `ignoreTLS` | boolean |
| `interval` | integer |
| `key` | string |
| `keyword` | string |
| `method` | string |
| `name` | string |
| `notify` | boolean |
| `remark` | string |
| `retries` | integer |
| `target` | string |
| `timeout` | integer |
| `type` | string |

### uptime.Result

| 字段 | 类型 |
| --- | --- |
| `code` | integer |
| `err` | string |
| `ms` | integer |
| `ok` | boolean |

### uptime.Sample

| 字段 | 类型 |
| --- | --- |
| `code` | integer |
| `err` | string |
| `k` | string |
| `m` | boolean |
| `ms` | integer |
| `ok` | boolean |
| `t` | 时间 (RFC 3339) |

### uptime.SamplesResp

| 字段 | 类型 |
| --- | --- |
| `samples` | 数组 of `uptime.Sample` |
| `truncated` | boolean |

### uptime.Settings

| 字段 | 类型 |
| --- | --- |
| `concurrency` | integer |
| `enable` | boolean |
| `maxStorageMB` | integer |
| `retentionDays` | integer |

### uptime.StatusSummary

| 字段 | 类型 |
| --- | --- |
| `activeWindows` | 数组 of string |
| `down` | integer |
| `enable` | boolean |
| `offset` | string |
| `paused` | integer |
| `running` | boolean |
| `storageBytes` | integer |
| `timezone` | string |
| `total` | integer |
| `up` | integer |

### uptime.Window

| 字段 | 类型 |
| --- | --- |
| `days` | 数组 of integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `key` | string |
| `kind` | string |
| `monitors` | 数组 of string |
| `name` | string |
| `remark` | string |
| `start` | string |

### waf.Instance

| 字段 | 类型 |
| --- | --- |
| `bodyLimitAction` | string |
| `bodyLimitMB` | integer |
| `enable` | boolean |
| `group` | string |
| `inboundThreshold` | integer |
| `key` | string |
| `mode` | string |
| `name` | string |
| `outboundThreshold` | integer |
| `paranoia` | integer |
| `regexPrefilter` | boolean |
| `remark` | string |
| `ruleSets` | 数组 of `waf.RuleSet` |
| `safeline` | `waf.SafeLine` |
| `skipBodyPaths` | string |
| `webdav` | boolean |

### waf.RuleSet

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `exclude` | boolean |
| `param` | string |
| `remark` | string |
| `type` | string |

### waf.SafeLine

| 字段 | 类型 |
| --- | --- |
| `addr` | string |
| `bodyLimitKB` | integer |
| `enable` | boolean |
| `failClosed` | boolean |
| `timeoutMs` | integer |

### webauthn.Credential

| 字段 | 类型 |
| --- | --- |
| `createdAt` | 时间 (RFC 3339) |
| `id` | string |
| `lastUsed` | 时间 (RFC 3339) |
| `name` | string |
| `rpId` | string |
| `signCount` | integer |
| `x` | string |
| `y` | string |

### webhook.Config

| 字段 | 类型 |
| --- | --- |
| `body` | string |
| `enable` | boolean |
| `headers` | 数组 of string |
| `insecureSkipVerify` | boolean |
| `method` | string |
| `proxy` | string |
| `successContent` | 数组 of string |
| `timeout` | integer |
| `url` | string |

### webhook.Trial

| 字段 | 类型 |
| --- | --- |
| `body` | string |
| `durationMs` | integer |
| `error` | string |
| `headers` | 数组 of string |
| `method` | string |
| `ok` | boolean |
| `response` | string |
| `status` | integer |
| `url` | string |

### webpage.CheckReport

| 字段 | 类型 |
| --- | --- |
| `pageTitle` | string |
| `placeholders` | 数组 of string |
| `removed` | 数组 of string |
| `size` | integer |
| `warnings` | 数组 of string |

### webservice.AuthUser

| 字段 | 类型 |
| --- | --- |
| `displayName` | string |
| `email` | string |
| `groups` | 数组 of string |
| `id` | string |
| `name` | string |
| `passkeys` | 数组 of `webauthn.Credential` |
| `password` | string |
| `remark` | string |
| `totpSecret` | string |

### webservice.BackendTimeouts

| 字段 | 类型 |
| --- | --- |
| `connect` | integer |
| `responseHeader` | integer |
| `tlsHandshake` | integer |

### webservice.BanInfo

| 字段 | 类型 |
| --- | --- |
| `key` | string |
| `manual` | boolean |
| `permanent` | boolean |
| `reason` | string |
| `source` | string |
| `until` | 时间 (RFC 3339) |

### webservice.CacheConfig

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `maxMb` | integer |
| `rules` | 数组 of `webservice.CacheRule` |
| `ttl` | integer |

### webservice.CacheRule

| 字段 | 类型 |
| --- | --- |
| `noCache` | boolean |
| `override` | boolean |
| `path` | string |
| `ttl` | integer |

### webservice.CacheStatsView

| 字段 | 类型 |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |

### webservice.CertImpact

| 字段 | 类型 |
| --- | --- |
| `cert` | string |
| `revision` | string |
| `sites` | 数组 of `webservice.CertImpactSite` |

### webservice.CertImpactSite

| 字段 | 类型 |
| --- | --- |
| `alternative` | `ssl.CertMatch` |
| `default` | boolean |
| `domain` | string |
| `enabled` | boolean |
| `listener` | string |
| `listenerName` | string |
| `site` | string |
| `siteName` | string |

### webservice.ClientTimeouts

| 字段 | 类型 |
| --- | --- |
| `readIdle` | integer |
| `writeIdle` | integer |

### webservice.ConnView

| 字段 | 类型 |
| --- | --- |
| `down` | integer |
| `durationMs` | integer |
| `end` | 时间 (RFC 3339) |
| `host` | string |
| `id` | string |
| `ip` | string |
| `method` | string |
| `path` | string |
| `peer` | string |
| `port` | integer |
| `proto` | string |
| `result` | string |
| `start` | 时间 (RFC 3339) |
| `up` | integer |
| `websocket` | boolean |

### webservice.ConnsView

| 字段 | 类型 |
| --- | --- |
| `active` | 数组 of `webservice.ConnView` |
| `closed` | integer |
| `history` | 数组 of `webservice.ConnView` |
| `matched` | integer |
| `total` | integer |

### webservice.ECHKey

| 字段 | 类型 |
| --- | --- |
| `config` | string |
| `created` | string |
| `id` | integer |
| `privateKey` | string |
| `publicName` | string |

### webservice.ECHSettings

| 字段 | 类型 |
| --- | --- |
| `configList` | string |
| `enable` | boolean |
| `keys` | 数组 of `webservice.ECHKey` |
| `publicName` | string |

### webservice.ErrorPage

| 字段 | 类型 |
| --- | --- |
| `file` | string |
| `html` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | 时间 (RFC 3339) |

### webservice.ErrorPageCheckRequest

| 字段 | 类型 |
| --- | --- |
| `code` | integer |
| `file` | string |
| `html` | string |
| `source` | string |

### webservice.ErrorPageCheckResult

| 字段 | 类型 |
| --- | --- |
| `preview` | string |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageOptions

| 字段 | 类型 |
| --- | --- |
| `codes` | string |
| `intercept` | boolean |
| `page` | string |
| `style` | string |

### webservice.ErrorPageSaved

| 字段 | 类型 |
| --- | --- |
| `page` | `webservice.ErrorPageView` |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageStyle

| 字段 | 类型 |
| --- | --- |
| `page` | string |
| `style` | string |

### webservice.ErrorPageView

| 字段 | 类型 |
| --- | --- |
| `error` | string |
| `file` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `size` | integer |
| `source` | string |
| `updatedAt` | 时间 (RFC 3339) |
| `usedBy` | 数组 of string |

### webservice.ErrorStylePreview

| 字段 | 类型 |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.ForwardAuth

| 字段 | 类型 |
| --- | --- |
| `copyHeaders` | 数组 of string |
| `loginFromLocation` | boolean |
| `loginUrl` | string |
| `url` | string |

### webservice.HeaderCheckRule

| 字段 | 类型 |
| --- | --- |
| `exemptMethods` | 数组 of string |
| `exemptPaths` | 数组 of string |
| `methods` | 数组 of string |
| `path` | string |
| `requiredHeaders` | 数组 of string |

### webservice.HealthCheck

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `fails` | integer |
| `interval` | integer |
| `mode` | string |
| `passes` | integer |
| `path` | string |
| `timeout` | integer |

### webservice.IPList

| 字段 | 类型 |
| --- | --- |
| `count` | integer |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `refreshHours` | integer |
| `remark` | string |
| `updatedAt` | 时间 (RFC 3339) |
| `url` | string |

### webservice.IdentityHeader

| 字段 | 类型 |
| --- | --- |
| `field` | string |
| `header` | string |

### webservice.KnockGrant

| 字段 | 类型 |
| --- | --- |
| `minutes` | integer |
| `probeV4` | string |
| `probeV6` | string |
| `rule` | string |
| `v6Prefix` | integer |

### webservice.Listener

| 字段 | 类型 |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | 数组 of string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `sites` | 数组 of `webservice.Site` |
| `tls` | boolean |

### webservice.ListenerView

| 字段 | 类型 |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | 数组 of string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `error` | string |
| `firewall` | string |
| `firewallFailed` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `running` | boolean |
| `siteCerts` | 映射 of 数组 of `webservice.SiteCert` |
| `sites` | 数组 of `webservice.Site` |
| `stats` | 映射 of 映射 of integer |
| `tls` | boolean |
| `upstreams` | 映射 of 数组 of `webservice.UpstreamStatus` |

### webservice.Location

| 字段 | 类型 |
| --- | --- |
| `action` | string |
| `cleanUrls` | boolean |
| `contentType` | string |
| `deny` | string |
| `keepPath` | boolean |
| `listDir` | boolean |
| `notFoundPage` | string |
| `panel` | string |
| `prefix` | string |
| `redirectCode` | integer |
| `redirectTo` | string |
| `requestHeaders` | 数组 of string |
| `root` | string |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `stripPrefix` | boolean |
| `targets` | 数组 of string |
| `text` | string |
| `upstreamH2c` | boolean |

### webservice.LoginPage

| 字段 | 类型 |
| --- | --- |
| `background` | string |
| `bgDim` | integer |
| `color` | string |
| `css` | string |
| `hideBrand` | boolean |
| `logo` | string |
| `style` | string |
| `subtitle` | string |
| `title` | string |

### webservice.LoginPageView

| 字段 | 类型 |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `siteStyles` | 映射 of integer |
| `styles` | 数组 of string |

### webservice.LoginPreviewRequest

| 字段 | 类型 |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `state` | string |
| `styles` | 数组 of string |

### webservice.LoginStylePreview

| 字段 | 类型 |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.Maintenance

| 字段 | 类型 |
| --- | --- |
| `backends` | 数组 of string |
| `days` | 数组 of integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `force` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `remark` | string |
| `sites` | 数组 of string |
| `start` | string |

### webservice.OIDCClient

| 字段 | 类型 |
| --- | --- |
| `allow` | 数组 of string |
| `id` | string |
| `name` | string |
| `public` | boolean |
| `redirectUris` | 数组 of string |
| `remark` | string |
| `secret` | string |

### webservice.OIDCSettings

| 字段 | 类型 |
| --- | --- |
| `clients` | 数组 of `webservice.OIDCClient` |
| `enable` | boolean |
| `issuer` | string |
| `signingKey` | string |

### webservice.Panel

| 字段 | 类型 |
| --- | --- |
| `altBadge` | boolean |
| `altClick` | string |
| `authGroups` | 数组 of string |
| `background` | string |
| `bgBlur` | integer |
| `bgDim` | integer |
| `cardStyle` | string |
| `columns` | integer |
| `defaultEngine` | integer |
| `description` | string |
| `enable` | boolean |
| `engines` | 数组 of `webservice.PanelEngine` |
| `favicon` | string |
| `foldNet` | boolean |
| `footer` | string |
| `footerUrl` | string |
| `gap` | integer |
| `group` | string |
| `groupCount` | boolean |
| `hideAppName` | boolean |
| `hideBrand` | boolean |
| `hideFooter` | boolean |
| `hideGo` | boolean |
| `hideLock` | boolean |
| `hideSkin` | boolean |
| `homeIcon` | string |
| `icon` | string |
| `iconSize` | integer |
| `key` | string |
| `lanCidrs` | 数组 of string |
| `links` | 数组 of `webservice.PanelLink` |
| `maxWidth` | integer |
| `mobileColumns` | integer |
| `name` | string |
| `remark` | string |
| `showLang` | boolean |
| `skin` | string |
| `subtitle` | string |
| `tabTitle` | string |
| `theme` | string |
| `title` | string |

### webservice.PanelAlt

| 字段 | 类型 |
| --- | --- |
| `name` | string |
| `url` | string |

### webservice.PanelEngine

| 字段 | 类型 |
| --- | --- |
| `authOnly` | boolean |
| `name` | string |
| `url` | string |

### webservice.PanelFaviconRequest

| 字段 | 类型 |
| --- | --- |
| `urls` | 数组 of string |

### webservice.PanelFaviconResult

| 字段 | 类型 |
| --- | --- |
| `from` | string |
| `icon` | string |
| `source` | string |

### webservice.PanelIconView

| 字段 | 类型 |
| --- | --- |
| `cat` | string |
| `color` | string |
| `id` | string |
| `name` | string |
| `src` | string |
| `srcDark` | string |

### webservice.PanelLink

| 字段 | 类型 |
| --- | --- |
| `alts` | 数组 of `webservice.PanelAlt` |
| `authOnly` | boolean |
| `color` | string |
| `description` | string |
| `group` | string |
| `hide` | boolean |
| `hideDesc` | boolean |
| `hideName` | boolean |
| `icon` | string |
| `lanUrl` | string |
| `mdns` | boolean |
| `name` | string |
| `sameTab` | boolean |
| `size` | string |
| `url` | string |

### webservice.PanelPreview

| 字段 | 类型 |
| --- | --- |
| `html` | string |

### webservice.PanelPreviewRequest

| 字段 | 类型 |
| --- | --- |
| `lan` | boolean |
| `panel` | `webservice.Panel` |

### webservice.PathRule

| 字段 | 类型 |
| --- | --- |
| `auth` | string |
| `ipList` | 数组 of string |
| `ipMode` | string |
| `ipSets` | 数组 of string |
| `prefix` | string |

### webservice.Point

| 字段 | 类型 |
| --- | --- |
| `bytes` | integer |
| `p50` | number |
| `p95` | number |
| `requests` | integer |
| `s4xx` | integer |
| `s5xx` | integer |
| `t` | integer |

### webservice.PreFilter

| 字段 | 类型 |
| --- | --- |
| `action` | string |
| `denyPaths` | 数组 of string |
| `denySubstrings` | 数组 of string |
| `denyUserAgents` | 数组 of string |
| `enable` | boolean |
| `headerRules` | 数组 of `webservice.HeaderCheckRule` |

### webservice.Rate

| 字段 | 类型 |
| --- | --- |
| `bps` | number |
| `qps` | number |
| `qps60` | number |
| `upBps` | number |

### webservice.RateLimit

| 字段 | 类型 |
| --- | --- |
| `burst` | integer |
| `enable` | boolean |
| `maxConns` | integer |
| `rate` | number |
| `rules` | 数组 of `webservice.RateLimitRule` |
| `rulesOff` | boolean |
| `siteOff` | boolean |

### webservice.RateLimitRule

| 字段 | 类型 |
| --- | --- |
| `burst` | integer |
| `keyBy` | string |
| `maxConns` | integer |
| `methods` | 数组 of string |
| `path` | string |
| `rate` | number |

### webservice.RatePoint

| 字段 | 类型 |
| --- | --- |
| `bytes` | integer |
| `requests` | integer |
| `t` | integer |
| `up` | integer |

### webservice.ReplayBucket

| 字段 | 类型 |
| --- | --- |
| `active` | integer |
| `bps` | number |
| `ips` | integer |
| `issue` | boolean |
| `qps` | number |
| `t` | integer |

### webservice.ReplayIndex

| 字段 | 类型 |
| --- | --- |
| `bucket` | integer |
| `buckets` | 数组 of `webservice.ReplayBucket` |
| `end` | integer |
| `frames` | integer |
| `from` | integer |
| `limit` | integer |
| `samples` | integer |
| `settings` | `webservice.ReplaySettings` |
| `start` | integer |
| `step` | integer |
| `to` | integer |
| `used` | integer |

### webservice.ReplayMeta

| 字段 | 类型 |
| --- | --- |
| `end` | integer |
| `frameEnd` | integer |
| `frameStart` | integer |
| `next` | integer |
| `prev` | integer |
| `start` | integer |
| `step` | integer |

### webservice.ReplaySettings

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `sizeMB` | integer |

### webservice.Rewrite

| 字段 | 类型 |
| --- | --- |
| `code` | integer |
| `pattern` | string |
| `redirect` | boolean |
| `to` | string |

### webservice.RouteMatchListener

| 字段 | 类型 |
| --- | --- |
| `cert` | `webservice.SiteCert` |
| `entry` | string |
| `error` | string |
| `listener` | string |
| `listenerName` | string |
| `location` | string |
| `outcome` | string |
| `port` | integer |
| `redirectTo` | string |
| `rule` | string |
| `running` | boolean |
| `site` | `webservice.RouteMatchSite` |
| `status` | integer |
| `steps` | 数组 of `webservice.RouteMatchStep` |

### webservice.RouteMatchResult

| 字段 | 类型 |
| --- | --- |
| `candidates` | 数组 of `webservice.RouteMatchListener` |
| `clientIp` | string |
| `host` | string |
| `method` | string |
| `path` | string |
| `port` | integer |
| `revision` | string |
| `scheme` | string |
| `url` | string |

### webservice.RouteMatchSite

| 字段 | 类型 |
| --- | --- |
| `default` | boolean |
| `domain` | string |
| `key` | string |
| `matchKind` | string |
| `name` | string |
| `type` | string |

### webservice.RouteMatchStep

| 字段 | 类型 |
| --- | --- |
| `code` | string |
| `params` | 映射 of string |
| `runtime` | boolean |
| `verdict` | string |

### webservice.Settings

| 字段 | 类型 |
| --- | --- |
| `authMarkerKey` | string |
| `authSecret` | string |
| `authUsers` | 数组 of `webservice.AuthUser` |
| `autoBanSeconds` | integer |
| `enable` | boolean |
| `lanCidrs` | 数组 of string |
| `logRequestHeaders` | 数组 of string |
| `oauthCallbackBase` | string |
| `oauthProviders` | 数组 of `thirdauth.Provider` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `realIPFrom` | 数组 of string |
| `realIPHeaders` | 数组 of string |
| `realPortHeader` | string |
| `selfServicePassword` | boolean |
| `ssoDomain` | string |
| `ssoDomains` | 数组 of string |
| `trustedProxies` | 数组 of string |

### webservice.ShareLink

| 字段 | 类型 |
| --- | --- |
| `expiresAt` | 时间 (RFC 3339) |
| `key` | string |
| `maxUses` | integer |
| `name` | string |
| `pathPrefix` | string |
| `token` | string |

### webservice.Site

| 字段 | 类型 |
| --- | --- |
| `accessLog` | boolean |
| `adminPass` | boolean |
| `asnMode` | string |
| `asns` | 数组 of integer |
| `authOptional` | boolean |
| `basicAuth` | boolean |
| `cache` | `webservice.CacheConfig` |
| `cleanUrls` | boolean |
| `clientTimeouts` | `webservice.ClientTimeouts` |
| `compress` | boolean |
| `contentType` | string |
| `cors` | boolean |
| `countries` | 数组 of string |
| `countryMode` | string |
| `denyClose` | boolean |
| `disableKeepAlives` | boolean |
| `domains` | 数组 of string |
| `enable` | boolean |
| `errorPage` | `webservice.ErrorPageOptions` |
| `favicon` | string |
| `forwardAdminCookies` | boolean |
| `forwardAuth` | `webservice.ForwardAuth` |
| `forwardedHeaders` | boolean |
| `group` | string |
| `health` | `webservice.HealthCheck` |
| `identityHeaders` | 数组 of `webservice.IdentityHeader` |
| `insecureSkipVerify` | boolean |
| `ipDenyList` | 数组 of string |
| `ipDenySets` | 数组 of string |
| `ipList` | 数组 of string |
| `ipMode` | string |
| `ipSets` | 数组 of string |
| `keepPath` | boolean |
| `key` | string |
| `knock` | string |
| `knockGrant` | `webservice.KnockGrant` |
| `knockLan` | boolean |
| `knockLanCidrs` | 数组 of string |
| `lbPolicy` | string |
| `listDir` | boolean |
| `locations` | 数组 of `webservice.Location` |
| `loginStyle` | string |
| `name` | string |
| `notFoundPage` | string |
| `oauthUsers` | 数组 of string |
| `panel` | string |
| `passAuthCookies` | boolean |
| `preFilter` | `webservice.PreFilter` |
| `rateLimit` | `webservice.RateLimit` |
| `redirectCode` | integer |
| `redirectTo` | string |
| `remark` | string |
| `requestHeaders` | 数组 of string |
| `responseHeaders` | 数组 of string |
| `rewrites` | 数组 of `webservice.Rewrite` |
| `robots` | string |
| `robotsText` | string |
| `root` | string |
| `rules` | 数组 of `webservice.PathRule` |
| `sendProxyProtocol` | boolean |
| `shareLinks` | 数组 of `webservice.ShareLink` |
| `sharedUsers` | boolean |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `targets` | 数组 of string |
| `text` | string |
| `timeouts` | `webservice.BackendTimeouts` |
| `trustAuthUsers` | boolean |
| `trustBackendAuth` | boolean |
| `type` | string |
| `upstreamH2c` | boolean |
| `upstreamProxy` | string |
| `upstreamSniFromHost` | boolean |
| `useTargetHost` | boolean |
| `userHeader` | string |
| `userRoutes` | 数组 of `webservice.UserRoute` |
| `users` | 数组 of string |
| `waf` | string |
| `webAuth` | boolean |

### webservice.SiteBatchCountry

| 字段 | 类型 |
| --- | --- |
| `countries` | 数组 of string |
| `mode` | string |

### webservice.SiteBatchOptions

| 字段 | 类型 |
| --- | --- |
| `accessLog` | boolean |
| `compress` | boolean |
| `cors` | boolean |
| `country` | `webservice.SiteBatchCountry` |
| `denyClose` | boolean |
| `errorPage` | `webservice.ErrorPageStyle` |
| `forwardedHeaders` | boolean |
| `waf` | string |

### webservice.SiteBatchRequest

| 字段 | 类型 |
| --- | --- |
| `action` | string |
| `domains` | 数组 of string |
| `from` | string |
| `move` | `webservice.SiteMoveTarget` |
| `options` | `webservice.SiteBatchOptions` |
| `sites` | 数组 of `webservice.SiteRef` |
| `to` | string |

### webservice.SiteBatchResult

| 字段 | 类型 |
| --- | --- |
| `changed` | integer |
| `moved` | 数组 of `webservice.SiteMoved` |
| `unchanged` | integer |

### webservice.SiteCert

| 字段 | 类型 |
| --- | --- |
| `domain` | string |
| `name` | string |
| `notAfter` | 时间 (RFC 3339) |

### webservice.SiteMoveTarget

| 字段 | 类型 |
| --- | --- |
| `after` | string |
| `before` | string |
| `group` | string |
| `listener` | string |

### webservice.SiteMoved

| 字段 | 类型 |
| --- | --- |
| `from` | `webservice.SiteRef` |
| `to` | `webservice.SiteRef` |

### webservice.SiteRef

| 字段 | 类型 |
| --- | --- |
| `listener` | string |
| `site` | string |

### webservice.SiteSharedUsers

| 字段 | 类型 |
| --- | --- |
| `disableAuth` | boolean |
| `listener` | string |
| `sharedUsers` | boolean |
| `site` | string |

### webservice.SiteStatsView

| 字段 | 类型 |
| --- | --- |
| `blocked` | 映射 of integer |
| `bytesOut` | integer |
| `series` | 数组 of `webservice.Point` |
| `status` | 映射 of integer |
| `topCountries` | 数组 of `webservice.TopItem` |
| `topIps` | 数组 of `webservice.TopItem` |
| `upstreams` | 数组 of `webservice.UpstreamStatus` |

### webservice.SiteTemplateView

| 字段 | 类型 |
| --- | --- |
| `key` | string |
| `listener` | string |
| `listenerName` | string |
| `name` | string |
| `omitted` | 数组 of string |
| `site` | 映射 of 任意 |

### webservice.SunPanelIconStats

| 字段 | 类型 |
| --- | --- |
| `builtin` | integer |
| `fallback` | integer |
| `iconify` | integer |
| `inline` | integer |
| `remote` | integer |
| `text` | integer |

### webservice.SunPanelImportResult

| 字段 | 类型 |
| --- | --- |
| `appVersion` | string |
| `format` | string |
| `groups` | integer |
| `icons` | `webservice.SunPanelIconStats` |
| `links` | 数组 of `webservice.PanelLink` |
| `notes` | 数组 of `webservice.SunPanelNote` |
| `total` | integer |

### webservice.SunPanelNote

| 字段 | 类型 |
| --- | --- |
| `group` | string |
| `kind` | string |
| `name` | string |
| `value` | string |

### webservice.TopItem

| 字段 | 类型 |
| --- | --- |
| `count` | integer |
| `key` | string |

### webservice.TopoAction

| 字段 | 类型 |
| --- | --- |
| `id` | string |
| `kind` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |

### webservice.TopoIP

| 字段 | 类型 |
| --- | --- |
| `active` | integer |
| `activeAt` | 映射 of integer |
| `ip` | string |
| `last` | integer |
| `nodes` | 数组 of string |

### webservice.TopoListener

| 字段 | 类型 |
| --- | --- |
| `actions` | 数组 of `webservice.TopoAction` |
| `active` | integer |
| `enable` | boolean |
| `error` | string |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `id` | string |
| `key` | string |
| `listenIp` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `proxyProtocol` | boolean |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `sites` | 数组 of `webservice.TopoSite` |
| `tls` | boolean |

### webservice.TopoPath

| 字段 | 类型 |
| --- | --- |
| `active` | integer |
| `bytes` | integer |
| `id` | string |
| `kind` | string |
| `prefix` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `target` | string |

### webservice.TopoSite

| 字段 | 类型 |
| --- | --- |
| `accessLog` | boolean |
| `active` | integer |
| `blocked` | 映射 of integer |
| `closed` | integer |
| `default` | boolean |
| `domains` | 数组 of string |
| `enable` | boolean |
| `errors` | integer |
| `group` | string |
| `guards` | 数组 of string |
| `id` | string |
| `key` | string |
| `name` | string |
| `paths` | 数组 of `webservice.TopoPath` |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `status` | 映射 of integer |
| `target` | string |
| `type` | string |
| `upstreams` | 数组 of `webservice.TopoUpstream` |

### webservice.TopoUpstream

| 字段 | 类型 |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `id` | string |
| `match` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.TopologyView

| 字段 | 类型 |
| --- | --- |
| `active` | integer |
| `enabled` | boolean |
| `focus` | string |
| `ipTotal` | integer |
| `ipTruncated` | boolean |
| `ips` | 数组 of `webservice.TopoIP` |
| `listeners` | 数组 of `webservice.TopoListener` |
| `rate` | `webservice.Rate` |
| `replay` | `webservice.ReplayMeta` |
| `requests` | integer |
| `series` | 数组 of `webservice.RatePoint` |
| `seriesStep` | integer |
| `time` | integer |
| `window` | integer |

### webservice.UpstreamStatus

| 字段 | 类型 |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `match` | string |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.UserRoute

| 字段 | 类型 |
| --- | --- |
| `targets` | 数组 of string |
| `users` | 数组 of string |

### webservice.UserSite

| 字段 | 类型 |
| --- | --- |
| `basicAuth` | boolean |
| `default` | boolean |
| `domains` | 数组 of string |
| `enable` | boolean |
| `forwardAuth` | boolean |
| `group` | string |
| `listener` | string |
| `listenerEnable` | boolean |
| `listenerName` | string |
| `name` | string |
| `otherAuth` | boolean |
| `port` | integer |
| `sharedUsers` | boolean |
| `site` | string |
| `tls` | boolean |
| `type` | string |
| `webAuth` | boolean |

### webservice.UsersRequest

| 字段 | 类型 |
| --- | --- |
| `authUsers` | 数组 of `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | 数组 of `webservice.SiteSharedUsers` |
| `ssoDomain` | string |
| `ssoDomains` | 数组 of string |

### webservice.UsersView

| 字段 | 类型 |
| --- | --- |
| `authUsers` | 数组 of `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | 数组 of `webservice.UserSite` |
| `ssoDomains` | 数组 of string |

### webservice.asnSearchResult

| 字段 | 类型 |
| --- | --- |
| `items` | 数组 of `geoip.ASNResult` |
| `loaded` | boolean |
| `total` | integer |

### webservice.banRequest

| 字段 | 类型 |
| --- | --- |
| `key` | string |
| `seconds` | integer |

### webservice.cachePurgeRequest

| 字段 | 类型 |
| --- | --- |
| `listener` | string |
| `path` | string |
| `site` | string |

### webservice.cachePurgeResult

| 字段 | 类型 |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |
| `removed` | integer |

### webservice.closeConnRequest

| 字段 | 类型 |
| --- | --- |
| `banSeconds` | integer |
| `id` | string |
| `listener` | string |
| `site` | string |

### webservice.closeConnResult

| 字段 | 类型 |
| --- | --- |
| `banKey` | string |
| `closed` | integer |

### webservice.diagnoseRequest

| 字段 | 类型 |
| --- | --- |
| `domain` | string |
| `listener` | string |
| `publicIps` | 数组 of string |
| `site` | string |

### webservice.geoipDownload

| 字段 | 类型 |
| --- | --- |
| `proxy` | string |
| `url` | string |

### webservice.totpRequest

| 字段 | 类型 |
| --- | --- |
| `name` | string |

### webservice.totpResponse

| 字段 | 类型 |
| --- | --- |
| `secret` | string |
| `url` | string |

### webterminal.Connection

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `local` | `webterminal.LocalConfig` |
| `name` | string |
| `quickAccessDirs` | 数组 of string |
| `remark` | string |
| `ssh` | `webterminal.SSHConfig` |
| `telnet` | `webterminal.TelnetConfig` |
| `type` | string |

### webterminal.Credential

| 字段 | 类型 |
| --- | --- |
| `authType` | string |
| `enable` | boolean |
| `key` | string |
| `keyFile` | string |
| `name` | string |
| `passphrase` | string |
| `password` | string |
| `privateKey` | string |
| `remark` | string |
| `username` | string |

### webterminal.LocalConfig

| 字段 | 类型 |
| --- | --- |
| `env` | 映射 of string |
| `shell` | string |
| `workDir` | string |

### webterminal.Proxy

| 字段 | 类型 |
| --- | --- |
| `enabled` | boolean |
| `host` | string |
| `password` | string |
| `port` | integer |
| `type` | string |
| `username` | string |

### webterminal.SSHConfig

| 字段 | 类型 |
| --- | --- |
| `authType` | string |
| `credentialKey` | string |
| `host` | string |
| `hostKey` | string |
| `hostKeyType` | string |
| `keepAlive` | integer |
| `keyFile` | string |
| `passphrase` | string |
| `password` | string |
| `port` | integer |
| `privateKey` | string |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |
| `workDir` | string |

### webterminal.TelnetConfig

| 字段 | 类型 |
| --- | --- |
| `host` | string |
| `password` | string |
| `port` | integer |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |

### wireguard.Instance

| 字段 | 类型 |
| --- | --- |
| `addresses` | string |
| `autoFirewall` | boolean |
| `driver` | string |
| `enable` | boolean |
| `forward` | boolean |
| `group` | string |
| `ifName` | string |
| `key` | string |
| `listenPort` | integer |
| `masquerade` | boolean |
| `mtu` | integer |
| `name` | string |
| `peers` | 数组 of `wireguard.Peer` |
| `privateKey` | string |
| `publicEndpoint` | string |
| `remark` | string |

### wireguard.KeyPair

| 字段 | 类型 |
| --- | --- |
| `privateKey` | string |
| `publicKey` | string |

### wireguard.Peer

| 字段 | 类型 |
| --- | --- |
| `allowedIPs` | string |
| `clientAllowedIPs` | string |
| `clientDNS` | string |
| `enable` | boolean |
| `endpoint` | string |
| `keepalive` | integer |
| `name` | string |
| `presharedKey` | string |
| `privateKey` | string |
| `publicKey` | string |
| `remark` | string |

### wireguard.PeerConfigView

| 字段 | 类型 |
| --- | --- |
| `config` | string |
| `name` | string |

### wireguard.PeerStatus

| 字段 | 类型 |
| --- | --- |
| `endpoint` | string |
| `lastHandshake` | 时间 (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `publicKey` | string |
| `rx` | integer |
| `tx` | integer |

### wireguard.StatusView

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `error` | string |
| `iface` | string |
| `key` | string |
| `kind` | string |
| `listenPort` | integer |
| `name` | string |
| `notes` | 数组 of string |
| `online` | integer |
| `peers` | 数组 of `wireguard.PeerStatus` |
| `publicKey` | string |
| `status` | string |

### wol.AgentInfo

| 字段 | 类型 |
| --- | --- |
| `addr` | string |
| `host` | string |
| `lastSeen` | integer |
| `online` | boolean |
| `os` | string |
| `since` | integer |
| `version` | string |

### wol.BemfaSettings

| 字段 | 类型 |
| --- | --- |
| `enable` | boolean |
| `uid` | string |

### wol.BemfaStatus

| 字段 | 类型 |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `since` | integer |
| `topics` | integer |

### wol.Device

| 字段 | 类型 |
| --- | --- |
| `agentToken` | string |
| `bemfaTopic` | string |
| `broadcastIps` | 数组 of string |
| `checkAddr` | string |
| `checkMode` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `macs` | 数组 of string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `repeat` | integer |
| `shutdownCommand` | string |
| `shutdownConn` | string |
| `shutdownHttp` | `wol.HTTPAction` |
| `shutdownMode` | string |

### wol.HTTPAction

| 字段 | 类型 |
| --- | --- |
| `body` | string |
| `headers` | 数组 of string |
| `insecure` | boolean |
| `method` | string |
| `url` | string |

### wol.SSHTarget

| 字段 | 类型 |
| --- | --- |
| `host` | string |
| `key` | string |
| `name` | string |
| `trusted` | boolean |

### wol.bemfaView

| 字段 | 类型 |
| --- | --- |
| `settings` | `wol.BemfaSettings` |
| `status` | `wol.BemfaStatus` |

### wol.powerRequest

| 字段 | 类型 |
| --- | --- |
| `action` | string |

### wol.shutdownResult

| 字段 | 类型 |
| --- | --- |
| `output` | string |


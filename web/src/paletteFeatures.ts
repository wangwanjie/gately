// 全局搜索的「功能项」索引：把设置页里的具体功能（自动备份、Passkey、安全入口等）以及放在其他页面里的
// 全局设置（日志设置、更新检查等）登记为可直达的条目，
// 以及各功能页的同义词。只含静态数据，标题复用界面已有的翻译键，同义词写中英文两套，任何界面语言下都能搜到。

// SettingsTab 为设置页的标签名，与 Settings.vue 的 tabs 一致
export type SettingsTab = 'account' | 'access' | 'runtime' | 'modules' | 'backup' | 'api'

// settingsTabs 为设置页的全部标签，顺序与页面一致
export const settingsTabs: SettingsTab[] = ['account', 'access', 'runtime', 'modules', 'backup', 'api']

// FeatureDef 描述一个功能项：在设置页里的给出 tab，在其他页面里的给出 path（与可选的 query）
export interface FeatureDef {
  // 唯一标识，以 sec- 开头；在设置页里时同时是元素 id，设置页按它滚动并高亮
  anchor: string
  // 标题的翻译键
  titleKey: string
  // 所在设置页标签
  tab?: SettingsTab
  // 不在设置页时所在的页面路径，以及打开该处需要的查询参数（如 ?settings=1 打开日志设置对话框）
  path?: string
  query?: Record<string, string>
  // 额外匹配词（同义词、英文名、常见说法），空格分隔
  keywords: string
}

// featureTarget 返回功能项的跳转位置：设置页里的跳到对应标签并定位锚点，其他页面里的跳到该页面
export function featureTarget(f: FeatureDef): { path: string; query: Record<string, string> } {
  if (f.path) {
    return { path: f.path, query: f.query ?? {} }
  }
  return { path: '/settings', query: { tab: f.tab ?? 'account', focus: f.anchor } }
}

export const settingsFeatures: FeatureDef[] = [
  // ---- 账号与安全 ----
  { anchor: 'sec-account', titleKey: 'settings.admin.title', tab: 'account', keywords: '修改密码 改密码 用户名 账号 管理员密码 password username account admin' },
  { anchor: 'sec-twofactor', titleKey: 'settings.totp.title', tab: 'account', keywords: '两步验证 双重验证 二次验证 动态口令 验证码 谷歌验证器 2fa totp otp authenticator mfa' },
  { anchor: 'sec-sessions', titleKey: 'settings.sessions.title', tab: 'account', keywords: '会话 退出登录 登出 其他设备 踢下线 session logout sign out' },
  { anchor: 'sec-passkey', titleKey: 'passkey.title', tab: 'account', keywords: '通行密钥 密钥 指纹 面容 人脸 生物识别 免密登录 无密码 webauthn fido fido2 touch id face id biometric passwordless' },
  { anchor: 'sec-readonly', titleKey: 'users.title', tab: 'account', keywords: '只读用户 只读 访客账号 子账号 观察者 readonly read-only viewer' },
  { anchor: 'sec-loginprotect', titleKey: 'settings.loginProtect.title', tab: 'account', keywords: '防爆破 暴力破解 锁定 失败次数 登录失败 会话有效期 登录有效期 失败预算 陌生地址 brute force lockout login limit session timeout' },
  { anchor: 'sec-thirdlogin', titleKey: 'settings.thirdLogin.title', tab: 'account', keywords: '第三方登录 单点登录 oauth oidc github google 微信 sso social login' },
  // ---- API ----
  { anchor: 'sec-apitoken', titleKey: 'settings.apiToken.title', tab: 'api', keywords: '令牌 token 接口令牌 开放接口 密钥 api key 自动化 脚本' },
  // ---- 管理入口 ----
  { anchor: 'sec-listen', titleKey: 'settings.listen.title', tab: 'access', keywords: '管理端口 后台端口 监听端口 监听地址 修改端口 http https 管理界面 port listen bind' },
  { anchor: 'sec-forcehttps', titleKey: 'settings.listen.forceHttps', tab: 'access', keywords: '强制https 跳转https http跳转 重定向 redirect https only' },
  { anchor: 'sec-confirm', titleKey: 'settings.confirm.label', tab: 'access', keywords: '配置确认 保存确认 自动回滚 回滚 改配置断连 防断连 超时回滚 rollback confirm revert' },
  { anchor: 'sec-restrict', titleKey: 'settings.restrict.title', tab: 'access', keywords: '访问限制 访问控制 后台安全 限制访问 access restrict' },
  { anchor: 'sec-entry', titleKey: 'settings.restrict.safePath', tab: 'access', keywords: '安全入口 安全路径 后台入口 隐藏后台 入口路径 secret path entry' },
  { anchor: 'sec-lanonly', titleKey: 'settings.restrict.lanOnly', tab: 'access', keywords: '内网访问 局域网 仅内网 禁止公网 公网访问 lan only private network' },
  { anchor: 'sec-gatewaysso', titleKey: 'settings.restrict.gatewaySSO', tab: 'access', keywords: '飞牛 fnos 自动登录 免登录 登录态 sso gateway' },
  { anchor: 'sec-trustproxy', titleKey: 'settings.restrict.trustProxy', tab: 'access', keywords: '可信代理 信任代理 反向代理 真实ip x-forwarded-for proxy protocol trusted proxy' },
  { anchor: 'sec-deny', titleKey: 'settings.restrict.deny.label', tab: 'access', keywords: '未授权 拒绝访问 隐藏端口 伪装 404 403 断开连接 拒绝页面 unauthorized deny hide' },
  // ---- 常规 ----
  { anchor: 'sec-network', titleKey: 'settings.network.title', tab: 'runtime', keywords: '网络设置 网络 network' },
  { anchor: 'sec-dns', titleKey: 'settings.network.dnsServers', tab: 'runtime', keywords: 'dns 域名解析服务器 解析 nameserver resolver 8.8.8.8 114' },
  // 检查更新与更新代理在关于页（版本与更新）
  { anchor: 'sec-updatecheck', titleKey: 'settings.network.autoUpdateCheck', path: '/about', keywords: '检查更新 新版本 升级提示 安全公告 update check upgrade' },
  { anchor: 'sec-updateproxy', titleKey: 'settings.network.updateProxy', path: '/about', keywords: '更新代理 代理 出站代理 proxy 下载代理' },
  { anchor: 'sec-outbound', titleKey: 'settings.network.restrictOutbound', tab: 'runtime', keywords: '出站限制 内网请求 ssrf 禁止访问内网 outbound restrict' },
  { anchor: 'sec-timezone', titleKey: 'settings.network.timeZone', tab: 'runtime', keywords: '时区 时间 北京时间 timezone time zone' },
  { anchor: 'sec-language', titleKey: 'settings.network.serverLanguage', tab: 'runtime', keywords: '语言 服务端语言 通知语言 language locale 多语言' },
  { anchor: 'sec-runtime', titleKey: 'settings.runtime.title', tab: 'runtime', keywords: '运行参数 性能 内存 cpu gc 并发 runtime performance' },
  // 日志设置在日志页的「日志设置」对话框
  { anchor: 'sec-loglevel', titleKey: 'settings.runtime.logLevel', path: '/logs/system', query: { settings: '1' }, keywords: '日志级别 调试日志 debug info warn error 详细日志 log level' },
  { anchor: 'sec-logpersist', titleKey: 'settings.runtime.logPersist', path: '/logs/system', query: { settings: '1' }, keywords: '日志保存 日志落盘 日志文件 日志持久化 日志目录 访问日志 保留天数 log file persist retention' },
  { anchor: 'sec-syslog', titleKey: 'logx.syslog.enable', path: '/logs/system', query: { settings: '1' }, keywords: 'syslog rsyslog syslog-ng 日志转发 远程日志 日志服务器 日志中心 remote log forward' },
  { anchor: 'sec-restart', titleKey: 'settings.restart.title', tab: 'runtime', keywords: '重启 重新启动 重启程序 restart reboot' },
  // ---- 功能模块 ----
  { anchor: 'sec-modules', titleKey: 'settings.modules.title', tab: 'modules', keywords: '模块开关 启用模块 关闭模块 隐藏功能 功能开关 按需加载 modules enable disable' },
  // ---- 备份与迁移 ----
  { anchor: 'sec-backupschedule', titleKey: 'backupSchedule.title', tab: 'backup', keywords: '自动备份 定时备份 计划备份 备份计划 备份保留 备份密码 每天备份 scheduled backup auto backup schedule' },
  { anchor: 'sec-backup', titleKey: 'settings.backup.title', tab: 'backup', keywords: '备份 导出配置 下载配置 配置文件 迁移 export backup download' },
  { anchor: 'sec-restore', titleKey: 'settings.restore.title', tab: 'backup', keywords: '恢复 还原 导入配置 上传备份 restore import recover' },
  { anchor: 'sec-import', titleKey: 'settings.import.title', tab: 'backup', keywords: '迁移 导入 lucky 配置迁移 从lucky导入 lkcf nginx 转换 migrate import' },
]

// pageKeywords 各功能页的同义词与常见说法，补充到页面条目的关键词里（页面名之外也能搜到）
export const pageKeywords: Record<string, string> = {
  '/overview': '首页 仪表盘 概览 状态 资源 cpu 内存 dashboard home',
  '/portforward': '端口转发 端口映射 tcp udp 内网穿透 转发 nat 映射 port forward',
  '/protoroute': '协议分流 端口复用 sslh 识别协议 ssh https 同端口 multiplex',
  '/ddns': '动态域名 动态解析 域名解析 ip 变化 阿里云 腾讯云 cloudflare dnspod porkbun 解析记录 ipv6 ddns',
  '/guard': '入侵防护 封禁 封ip 黑名单 fail2ban 扫描 爆破 banlist ban firewall 防火墙',
  '/knock': '端口敲门 敲门 spa fwknop 隐藏端口 单包授权 port knocking',
  '/waf': 'waf 防火墙 网站防护 攻击拦截 sql注入 xss crs 雷池 safeline 规则',
  '/web': '反向代理 站点 网站 域名 虚拟主机 缓存 限速 重定向 跳转 负载均衡 hsts http2 http3 websocket nginx caddy 反代 proxy',
  '/web/topology': '拓扑 流量图 连接关系 拓扑图 topology',
  '/web/visitors': '访客 访问者 来访 审计 ip 归属地 visitors',
  '/web/maintenance': '维护 维护页 升级 停机 计划维护 503 maintenance downtime',
  '/web/panels': '导航面板 导航页 起始页 书签 面板 sun-panel homepage dashboard 图标',
  '/ssl': '证书 https 加密 acme let\'s encrypt letsencrypt zerossl 自动续期 申请证书 泛域名 通配符 上传证书 ip证书 certificate cert tls',
  '/web/users': '认证用户 共享用户 网页登录 站点登录 用户管理 oidc passkey 单点登录 sso',
  '/mesh/tailscale': 'tailscale 组网 虚拟局域网 异地组网 子网路由 exit node 出口节点 headscale vpn',
  '/mesh/netbird': 'netbird 组网 虚拟局域网 异地组网 vpn wireguard',
  '/mesh/easytier': 'easytier 组网 虚拟局域网 异地组网 p2p vpn',
  '/mesh/wireguard': 'wireguard wg 组网 vpn 虚拟局域网 异地组网 点对点 服务端 客户端 peer 对端 二维码 site-to-site',
  '/frp': 'frp frpc frps 内网穿透 反向代理 穿透 隧道 tunnel',
  '/cloudflared': 'cloudflare tunnel 隧道 内网穿透 cloudflared 零信任 argo',
  '/stun': 'stun 内网穿透 nat 打洞 公网端口 nat1 端口映射 ipv6 回流 upnp 自动放行',
  '/files/webdav': 'webdav 网盘 文件共享 挂载 dav 远程挂载',
  '/files/ftp': 'ftp ftps 文件传输 文件共享 ftp服务器',
  '/files/smb': 'smb samba 共享文件夹 网络邻居 cifs 文件共享 windows共享',
  '/files/users': '文件用户 共享用户 文件服务账号 webdav ftp smb 用户',
  '/storage': '存储 磁盘 挂载 硬盘 空间 目录 文件管理 rclone 云盘 s3 storage disk',
  '/filebrowser': '文件管理器 网页文件管理 在线文件 file browser 上传 下载 在线编辑',
  '/rclone': 'rclone 挂载 网盘挂载 webdav 挂载 本地磁盘 盘符 fuse winfsp nfs 云盘 挂载点 mount drive',
  '/wol': '网络唤醒 远程开机 开机 关机 唤醒 魔术包 wake on lan wol 小爱 巴法云 睡眠 重启',
  '/terminal': '终端 ssh 远程终端 命令行 sftp 网页终端 web terminal shell 服务器连接 文件传输',
  '/diagnostics/nettools': '网络工具 诊断 ping 测速 traceroute 路由追踪 dns查询 端口扫描 tcping 抓包 nettools',
  '/diagnostics/selfcheck': '自检 系统自检 体检 检查配置 公网ip 端口占用 证书过期 时钟 self check health check',
  '/diagnostics/bundle': '诊断包 导出诊断 排错 反馈问题 提交issue 日志打包 diagnostics bundle support',
  '/docker': '容器 镜像 compose 编排 docker 日志 终端 升级容器 清理 磁盘占用 卷 网络 资源占用 podman',
  '/cron': '计划任务 定时任务 cron 脚本 定时 命令 任务重试 失败通知 schedule task',
  '/notify': '通知 推送 提醒 邮件 smtp webhook 钉钉 企业微信 飞书 lark telegram bark server酱 pushplus wpush 通知渠道 notify',
  '/ntfy': 'ntfy 推送服务 自建推送 手机推送 通知服务器 一键安装 ntfy push',
  '/perf': '性能监控 延迟 响应时间 首字节 慢请求 性能 perf latency',
  '/logs/system': '系统日志 运行日志 日志 报错 排错 log',
  '/logs/audit': '审计日志 操作记录 谁改了配置 操作日志 登录记录 audit',
  '/logs/history': '变更历史 配置历史 回滚 版本 历史记录 diff 配置回退 history changeset',
  '/settings': '设置 系统设置 全局设置 配置 settings preferences',
  '/api-tokens': 'api令牌 token 接口令牌 开放接口 自动化',
  '/api-docs': 'api文档 接口文档 openapi swagger 开发者 接口说明',
  '/about': '关于 版本 许可证 开源 赞助 更新日志 about version license',
}

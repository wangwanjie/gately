# 常见问题

## 需要连接项目方的服务器吗？

无需连接。Gately 不连接任何项目方服务器，也不上报设备信息；默认会匿名向 GitHub 查询发布列表与安全公告，可以关闭，详见[自动检查更新](/docs/guide/install#update-check)。公网 IP 查询等对外地址使用第三方公共服务，可以在对应任务中修改。

## 默认账号和密码是什么？

默认账号 `admin`，默认密码 `gately.cn`。默认密码是公开的，使用默认密码登录后会弹出改密对话框，必须改成符合密码规则（至少 10 位、不是常见弱口令等）的新密码才能继续使用。部署时设置了环境变量 `GATELY_INITIAL_PASSWORD` 的，以该密码为准；该密码短于 10 位或强度不足时，首次登录同样会被要求修改。

## 忘记管理员密码怎么办？

在服务器上运行 `gately reset-password`（Docker 为 `docker exec -it gately gately reset-password`），输入 `yes` 确认后，密码重置为默认密码 `gately.cn`，运行中的实例几秒内生效。详见 [重置密码与两步验证](/docs/guide/install#reset)。

## 丢失了两步验证器怎么办？

在服务器上运行 `gately reset-totp`（Docker 为 `docker exec -it gately gately reset-totp`），确认后关闭两步验证，再用密码登录并重新启用。

## 支持飞牛 fnOS 吗？

支持。每个版本附带飞牛离线安装包（`.fpk`），在应用中心手动安装。它接入飞牛统一网关，点击桌面图标即可打开，远程访问飞牛的域名同样可用；在「设置 → 管理入口」开启「飞牛登录态自动登录」后，已登录的飞牛管理员可直接进入，无需再输入密码与两步验证码。详见 [飞牛 fnOS 原生应用](/docs/guide/install#fnos)。

## 支持 OpenWrt / iStoreOS 吗？

支持。每个版本附带 OpenWrt 安装包：OpenWrt 24.10 及以前（含 iStoreOS）用 `.ipk`，执行 `opkg install` 安装；OpenWrt 25.12 起用 `.apk`，执行 `apk add --allow-untrusted` 安装。安装后自动启动，配置保存在 `/etc/gately`，升级时安装新版安装包即可。程序约 32 MB，适合存储较大的软路由。详见 [OpenWrt](/docs/guide/install#openwrt)。

## 能把管理界面安装成手机或电脑上的应用吗？

可以。管理界面支持 PWA：在右上角用户菜单中选择「安装为应用」，Chrome、Edge 等浏览器会直接弹出安装确认；iPhone/iPad 按提示在 Safari 分享菜单中选择「添加到主屏幕」，macOS Safari 用「文件 → 添加到程序坞」。安装后从桌面或主屏幕打开，使用独立窗口，静态资源缓存在本机；连不上 Gately（断网、正在重启）时显示提示页，恢复后自动刷新回原页面。

浏览器只允许 HTTPS 页面安装（本机 `localhost` 除外），经 HTTP 地址访问时请先在「设置」中配置 HTTPS 监听或通过 HTTPS 反向代理访问。开启安全入口后，安装的应用从安全入口启动，iOS 主屏幕应用与 Safari 不共享 Cookie 也能正常打开；更换安全入口后需要重新安装。

## 同时打开多台 Gately，怎么分清浏览器标签？

浏览器标签的标题格式为「页面名称 - 服务器名称 - Gately」。服务器名称在「概览」页顶部设置，未设置时使用主机名，过长时截断显示；登录页不显示服务器名称。给每台实例起一个好认的名字（如 `home-nas`、`vps-hk`），同名页面的标签也能一眼分清。

## 概览页显示「数据延迟」是什么意思？

概览页每 3 秒刷新一次。超过两个刷新周期没有成功取到数据时，「更新于」旁会显示「数据延迟」，指示点停止闪烁，鼠标悬停可以看到最后一次成功刷新的时间；浏览器离线时显示「网络已断开」。网络恢复后页面立即刷新一次，标记随之消失。出现这个标记时页面上的数值停留在最后一次成功刷新时，需要检查网络或 Gately 是否在运行。

## 为什么推荐 `--network host`？

端口转发、STUN、Web 服务需要直接监听宿主机端口。使用桥接网络时，需要自行映射每一个用到的端口。

## Tailscale、frp、cloudflared 的程序从哪里来？

这些模块托管官方外部程序，Gately 本体不内置它们。在各模块页面的「在线安装」卡片中可以下载最新版或指定版本，支持单独设置下载代理，升级后有问题可以回滚到旧版本，也可以卸载程序或恢复默认配置，详见 [在线安装、更新与回滚](/docs/modules/tunnels#install)。Tailscale 只在 Linux 上支持在线安装。也可以自行放置程序，位置见 [配置与运行参数](/docs/guide/configuration)。

## STUN 规则启用后外网仍无法访问？

路由器 WAN 口位于运营商级 NAT（100.64.0.0/10）时，外部无法访问穿透端口，这是网络环境本身的限制。可改用 [Tailscale / frp / Cloudflare 隧道](/docs/modules/tunnels)。

## 如何反馈问题或参与开发？

在 [GitHub Issues](https://github.com/wangwanjie/gately/issues) 提交问题，开发约定见 [参与贡献](/docs/guide/contributing)。

使用问题请在 [GitHub Discussions Q&A](https://github.com/wangwanjie/gately/discussions/categories/q-a) 提问，答案便于其他人搜索；即时交流可加入 Telegram 群 [t.me/gately_chat](https://t.me/gately_chat)。

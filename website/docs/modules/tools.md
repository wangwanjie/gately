# 文件与运维工具

## WebDAV

在侧边栏「文件服务 → 文件共享」页的「WebDAV」标签中配置。

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `enable` | 关闭 | 启用服务，启用时至少需要一个用户 |
| `listenIp` | 空 | 监听地址，留空监听所有地址 |
| `port` | 18800 | 监听端口 |
| `tls` | 关闭 | 启用 HTTPS，证书由 [SSL 证书](/docs/modules/ssl) 模块按 SNI 提供 |
| `mdns` | 关闭 | 在局域网中广播本服务（`_webdav._tcp`，开启 HTTPS 时为 `_webdavs._tcp`），见[局域网发现](#discovery) |
| `mdnsName` | 空 | 广播时显示的名称，留空为「主机名 (Gately)」；不超过 63 字节，不能包含点号 |
| `users` | 无 | 多用户，每个用户包含 `name`、`password`、`root`（绝对路径目录）与 `readOnly`，或使用 `mounts` 挂载多个目录 |
| `sharedUsers` | 关闭 | 允许[共享用户](#shared-users)登录本服务 |

每个用户可以映射到一个目录，也可以挂载多个目录：

- **单个目录**：填写 `root` 与 `readOnly`，登录后根目录就是该目录。
- **多个目录**：在界面中点「挂载多个目录」，或在 `mounts` 中填写多项，每项包含 `name`（显示名称，不能含 `/`，同一用户内不重复）、`path`（绝对路径）与 `readOnly`。登录后根目录按名称列出各目录，根目录本身不能写入，文件也不能在不同目录之间移动。
- 目录（`root` 与 `mounts` 中的 `path`）不能是 Gately 的配置目录或其中的目录：配置目录里保存着登录密钥，能登录文件服务的用户读到它就能取得管理员身份。升级前已经保存的这类目录不再提供任何内容，其余目录与用户照常使用，运行日志会提示修改。包含配置目录的目录（例如把 `/vol1` 整盘共享，Gately 的数据目录就在其中）可以照常使用，配置目录会被自动隐藏：列目录时看不到，按路径、经 `..`、符号链接或大小写不同的写法都访问不到，文件也不能改名、移动或复制进出，包含它的上级目录不能改名或删除。[共享用户](#shared-users)、存储挂载的本地目录与 Web 服务静态站点的目录同样如此；File Browser 由外部程序直接读取目录，无法隐藏其中的配置目录，共享目录与配置目录重叠（包括包含它）时一律拒绝。
- **备注**：`remark` 记录账号的用途（例如「客厅电视」「手机备份」），最多 200 个字符，只在管理界面显示；[共享用户](#shared-users)同样可以填写。
- **启用与停用**：每个用户（含[共享用户](#shared-users)）都有启用开关，字段 `disabled` 为 `true` 表示停用，旧配置没有该字段即为启用。停用的用户保留全部设置，但即使密码正确也不能登录；停用的本地用户仍占用其用户名，同名的共享用户在该服务中也不能登录。停用后已登录的连接随服务重启断开（共享用户在 WebDAV 中从下一个请求起拒绝）。停用的用户仍算作已添加的用户，用户全部停用时服务照常启用。
- **从存储挂载选择目录**：目录输入框右侧的硬盘按钮列出已启用的「存储挂载」中的本地目录，点选即可填入路径（多个目录时名称为空会顺便填入挂载点名称）；File Browser 的共享目录同样可以这样选择。远程 WebDAV 与 SMB 挂载不是本机目录，不在列表中。

**登录限流**：WebDAV、FTP 与 SMB 对每个来源地址限制密码错误的次数，15 分钟内累计 10 次失败后，该来源在窗口结束前的登录一律被拒绝（WebDAV 返回 `429`，FTP 与 SMB 返回登录失败，SMB 同时在运行日志写入「登录失败次数过多，已拒绝」），即使随后输入正确的密码；成功登录不会清零失败次数，IPv6 来源按 /64 网段合并统计。经 Gately Web 服务等本机反向代理访问 WebDAV 时，按代理传来的访客地址统计。失败次数保存在各服务的模块中，修改设置或共享用户后服务重启也不会清零。每次登录失败（含被拒绝）还会发布 `fileauth.failed` 事件，可在[入侵防护](/docs/modules/guard)中用「文件服务登录失败」模板按次数封禁来源，事件说明见[通知中心](/docs/modules/notify)。

**连接超时**：空闲的保持连接（keep-alive）2 分钟后关闭，客户端下次请求时重新连接；上传时请求体连续 2 分钟没有数据到达则断开。稳定的慢速上传与长时间的上传下载不受影响。

**符号链接**：共享目录经 os.Root 访问，目录内指向共享目录之外的符号链接无法被跟随，读取、写入、列目录、改名、复制与移动都不会越出共享目录，访问会被拒绝；指向共享目录内的符号链接照常可用。

## FTP

在「文件服务 → 文件共享」页的「FTP」标签中配置，支持 FTP 与 FTPS。

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `enable` | 关闭 | 启用服务，启用时至少需要一个用户 |
| `listenIp` | 空 | 监听地址，留空监听所有地址 |
| `port` | 2121 | 监听端口 |
| `passiveStart` / `passiveEnd` | 0 | 被动模式数据端口范围，均为 0 时由系统随机分配；填写时需满足 1 ≤ 起始 ≤ 结束 ≤ 65535，并在防火墙与端口映射中放行该范围 |
| `publicHost` | 空 | 被动模式对外通告的 IP，位于 NAT 之后时填写公网或转发后的 IP，仅支持 IP 地址，留空自动取连接地址 |
| `tlsMode` | 0 | 0 为明文与 FTPS 均可，1 为必须使用显式 FTPS（`AUTH TLS`），2 为隐式 FTPS（连接即加密）；非 0 时证书由 [SSL 证书](/docs/modules/ssl) 模块按 SNI 提供 |
| `mdns` | 关闭 | 在局域网中广播本服务（`_ftp._tcp`），见[局域网发现](#discovery)；隐式 FTPS 没有对应的发现类型，不广播 |
| `mdnsName` | 空 | 广播时显示的名称，留空为「主机名 (Gately)」；不超过 63 字节，不能包含点号 |
| `idleTimeout` | 900 | 连接空闲多少秒后断开 |
| `connectionTimeout` | 30 | 建立数据连接的超时秒数 |
| `disableActiveMode` | 关闭 | 仅使用被动模式，更适合 NAT 环境 |
| `users` | 无 | 多用户，字段同 WebDAV：`name`、`password`、`root`、`readOnly` 或 `mounts`，用户名不可重复 |
| `sharedUsers` | 关闭 | 允许[共享用户](#shared-users)登录本服务 |

**符号链接与属主**：用户目录同样经 os.Root 访问，指向用户目录之外的符号链接无法被跟随（目录内的链接照常可用）；`SITE CHOWN` 一律拒绝。

## SMB

在「文件服务 → 文件共享」页的「SMB」标签中配置，把本机目录共享给 Windows 资源管理器、macOS 访达、Linux 以及手机、电视上的 SMB 客户端。协议实现内置于 Gately（基于 [gosamba](https://github.com/ahmetozer/gosamba)），支持 SMB 2.0.2 ~ 3.1.1、NTLMv2 认证与签名，可要求 SMB 3 加密，不支持 SMB 1。仅 Linux 与 macOS 上可用。

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `enable` | 关闭 | 启用服务，启用时至少需要一个用户 |
| `listenIp` | 空 | 监听地址，留空监听所有地址 |
| `port` | 445 | 监听端口。Windows 只能连接 445；飞牛、群晖等 NAS 自带的 Samba 已占用 445 时需改用其他端口，macOS、Linux 与多数播放器可以在地址中指定端口 |
| `requireEncryption` | 关闭 | 要求所有连接使用 SMB 3 加密，只支持 SMB 2 的旧设备与部分电视将无法连接 |
| `mdns` | 关闭 | 在局域网中广播本服务（`_smb._tcp`），macOS 访达的「网络」中可以直接看到，见[局域网发现](#discovery) |
| `mdnsName` | 空 | 广播时显示的名称，留空为「主机名 (Gately)」；不超过 63 字节，不能包含点号 |
| `users` | 无 | 多用户，字段同 WebDAV：`name`、`password`、`root`、`readOnly` 或 `mounts`，用户名不区分大小写且不可重复 |
| `sharedUsers` | 关闭 | 允许[共享用户](#shared-users)登录本服务 |

共享按用户划分，用户登录后只能看到并连接自己的共享：

- **单个目录**：共享名为用户名，例如用户 `alice` 的地址为 `\\192.168.1.2\alice`。
- **多个目录**：每个目录是一个共享，`name` 即共享名（同一用户内不区分大小写、不重复），可分别设为只读。不同用户可以有同名共享，各自指向自己的目录。

用户名与共享名不能包含 `" / \ [ ] : ; | = , + * ? < >`，也不能以 `.` 开头或结尾。NTLM 认证需要明文密码，密码以 bcrypt 哈希保存的用户需要重新设置密码。文件以 Gately 进程的身份读写。

**登录前限制**：尚未完成登录的连接受到限制，避免空连接与恶意请求占用资源：连接后 30 秒内没有收到下一个请求（包括连上后不发协商请求），或从连接起 60 秒仍未完成登录，连接即被断开；登录前单个请求不得超过 128 KiB，超过时断开；未登录的连接合计最多 256 条，单个来源最多 32 条（IPv6 按 /64 合并计数），超出的新连接直接关闭，运行日志中的拒绝记录最多每 30 秒一条。登录成功后这些限制解除，大文件传输不受影响。

页面下方的「连接地址」按已保存的配置列出每个共享的地址：

- Windows：资源管理器地址栏输入 `\\主机\共享名`，或执行 `net use Z: \\主机\共享名 /user:用户名`
- macOS：访达「前往 → 连接服务器」，输入 `smb://主机:端口/共享名`（445 端口可省略）
- Linux：`mount -t cifs //主机/共享名 /mnt -o username=用户名,port=端口`

排查客户端连不上或认证失败时，可以设置环境变量 `GATELY_SMB_DEBUG=1` 后重启 Gately，协议调试日志会写入运行日志；排查完成后去掉该变量。

## 局域网发现 {#discovery}

WebDAV、FTP 与 SMB 都可以打开「局域网广播」，通过 mDNS（Bonjour / DNS-SD）在局域网中广播服务，支持的客户端不用输入地址就能看到并打开：

- **SMB**：macOS 访达侧边栏的「网络」、Linux 文件管理器（如 Nautilus 的「其他位置」）、安卓与电视上的多数 SMB 客户端。Windows 资源管理器的「网络」用的是另一套发现协议，看不到 mDNS 广播。
- **WebDAV / FTP**：Linux 文件管理器（Nautilus 的「其他位置」等基于 GVfs 的文件管理器）与支持 Bonjour 的 App（如部分安卓文件管理器与播放器）。macOS 访达与 Windows 不显示这两类服务。

广播名称默认为「主机名 (Gately)」，与 NAS 自带的同类服务区分开，可在「广播名称」中改成任意名称；同类服务重名时自动加「 (2)」等后缀。监听地址留空时广播收到查询的网卡上本机的 IPv4 地址（不会广播 Docker 网桥等其他网卡的地址），填写具体地址时广播该地址，填写回环地址时不广播。[导航面板](/docs/modules/web#nav-panel)的链接也可以勾选「在局域网中广播」。

所有广播共用一个响应器，与系统自带的 avahi、mDNSResponder 共用 5353 端口，只回答本机网段内的查询。Docker 部署需使用 host 网络，桥接网络中的广播到不了局域网。

## 共享用户 {#shared-users}

WebDAV、FTP 与 SMB 共用一份「共享用户」，字段与各服务的本地用户相同（用户名、密码、`root` 与 `readOnly` 或 `mounts`），保存在配置目录的 `fileusers.json`。共享用户在侧边栏「文件服务 → 文件共享」页的「共享用户」标签统一维护，保存后三个服务同时生效；各服务原有的本地用户不受影响。页面上方列出各服务是否允许共享用户登录，以及与本地用户同名或无法用于 SMB 的共享用户。

- 每个服务单独决定是否接受共享用户：在各服务标签的「共享用户」卡片中打开「允许共享用户登录」（字段 `sharedUsers`）并保存后，共享用户即可登录该服务；卡片同时列出已保存的共享用户及其备注、启用状态、访问路径与只读/读写权限，点「管理共享用户」打开「共享用户」标签；
- 与本地用户同名时只按本地用户校验（SMB 不区分大小写）；
- 共享用户名不区分大小写不可重复，也不能包含冒号；
- 修改共享用户立即生效：WebDAV 在下一个请求按新设置校验；FTP 与 SMB 在只修改了密码时不重启服务，只断开改了密码的用户已登录的连接，被断开的客户端用新密码重新连接，其他用户不受影响；增删用户或修改目录、只读设置时会重启服务，已连接的客户端需要重新连接；
- 打开开关且至少有一个共享用户时，没有本地用户也可以启用服务；
- 只靠共享用户启用的服务，修改共享用户后必须仍有可登录的共享用户（SMB 要求能用于 SMB），否则拒绝保存；
- `fileusers.json` 被手工改坏（如密码为空、目录不是绝对路径）时，共享用户都不能登录，页面上会提示，修改后保存即可恢复；
- SMB 只接受明文密码，用户名与共享名还要满足 SMB 的字符限制，不满足的共享用户会在「共享用户」标签、「SMB」标签与运行日志中提示并跳过，WebDAV 与 FTP 仍可使用。

接口为 `GET` / `PUT /api/fileusers`，API 令牌需要 `fileusers:read` / `fileusers:write` 权限，读取结果中的 `services` 列出各服务的使用情况。原来各服务下的 `GET` / `PUT /api/<服务>/shared-users` 已弃用，仍可使用并读写同一份列表：读取沿用所在服务的读权限，修改需要同时具备 `webdav:write`、`ftp:write` 与 `smb:write`。

**自助修改密码**：在「文件共享」页的「共享用户」标签打开「自助修改密码」并保存后，共享用户可以在任一开启网页认证的 Web 服务站点访问 `https://站点域名/__gately_auth/password`，输入用户名、当前密码和新密码（8～128 个字符）修改自己的密码，WebDAV、FTP、SMB 随即使用新密码（FTP 与 SMB 不重启服务，只断开该用户已登录的连接，客户端用新密码重新连接）。原密码为明文的仍按明文保存，为 bcrypt 哈希的按哈希保存；当前密码错误与网页登录共用限流与自动封禁。开关保存在 `fileusers.json` 的 `selfService` 字段，接口字段同名。网页登录的共享用户见 [Web 服务的自助修改密码](/docs/modules/web#self-service-password)。

## File Browser {#filebrowser}

在「文件服务」分组的「File Browser」中配置。Gately 托管 [FileBrowser Quantum](https://github.com/gtsteffaniak/filebrowser)：一个网页文件管理器，可以在线预览图片、视频与文档、上传下载、生成分享链接，并有自己的多用户与权限管理。原版 filebrowser/filebrowser 已于 2026 年归档、不再修复安全问题，因此托管的是仍在维护的 Quantum 分支。

程序不内置在 Gately 中。页面下方的「在线安装」卡片从 GitHub 下载 FileBrowser Quantum 到配置目录的 `bin/filebrowser`，支持更新、安装指定版本、单独设置下载代理、回滚与卸载，更新或回滚后已启用的实例自动重启，详见 [在线安装、更新与回滚](/docs/modules/tunnels#install)。页头的「恢复默认配置」会删除全部实例及其数据，见 [恢复默认配置](/docs/modules/tunnels#reset)。也可以自行放置程序并填写路径。程序按以下顺序查找：填写的路径、配置目录下的 `bin/`、`PATH`；找到的程序不是 Quantum（例如 `PATH` 中的原版）时页面会提示。

每个实例是一个独立的 File Browser 进程：

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `listenIp` | 空 | 监听地址，留空监听全部 IPv4 地址；只通过 Web 服务反向代理访问时可填 `127.0.0.1` |
| `port` | 8080 | 监听端口 |
| `baseUrl` | `/` | 访问路径，在 Web 服务中按路径反向代理（例如 `/files`）时填写相同的路径 |
| `accessUrls` | 空 | 访问地址，可填多个，例如经 Web 服务反向代理的 `https://files.example.com/`，显示在实例卡片上；留空时按监听地址和端口推测。第一个地址的协议、主机与端口写入 File Browser 的 `http.externalUrl`，分享链接使用该地址 |
| `sources` | 无 | 共享目录，每项包含 `path`（绝对路径）、`name`（显示名称，留空取目录名）与 `readOnly`；新用户默认可以访问全部目录；不能与 Gately 的配置目录重叠（是它、在其中或包含它），File Browser 直接读取目录，无法隐藏其中的配置目录 |
| `authMethod` | `password` | 登录方式：`password` 账号密码，`proxy` 信任反向代理传入的用户名请求头，`noauth` 免登录 |
| `proxyHeader` | `Remote-User` | `proxy` 方式读取用户名的请求头，不存在的用户自动创建 |
| `adminUser` | `admin` | 管理员用户名 |
| `adminPassword` | 无 | 管理员密码，至少 8 位，`password` 方式必填 |
| `trustProxyHeaders` | 关闭 | 信任 `X-Forwarded-*` 与 `X-Real-IP`，位于反向代理之后时开启 |
| `disableWebDav` | 关闭 | 关闭 File Browser 自带的 WebDAV 接口 |
| `locale` | 空 | 新用户的默认界面语言，如 `zh-cn`，留空为英文 |
| `tokenHours` | 2 | 登录有效期（小时） |

- 管理员密码在每次启动时同步到 File Browser，以 Gately 中的设置为准；其他用户、分享链接与个人设置在 File Browser 中管理，保存在实例自己的数据库里。
- 配置文件、数据库与缓存保存在配置目录的 `filebrowser/<实例 key>/` 下，配置文件权限 0600；管理员密码通过环境变量传给进程，不写入文件。删除实例会一并删除这个目录，共享目录中的文件保持原样。
- 共享目录不存在时实例不会启动，卡片上显示原因。
- 对外访问推荐在 [Web 服务](/docs/modules/web) 中添加反向代理站点指向 `http://127.0.0.1:端口`，用 HTTPS 与访问控制保护，并开启「信任代理头」。`proxy` 方式要配合 Web 服务的转发认证把用户名放进请求头，File Browser 的端口不能对外开放，否则可以伪造请求头登录。
- 文件以 Gately 进程的身份读写。
- **附加配置**：编辑窗口中的「附加配置」按 FileBrowser Quantum `config.yaml` 的 YAML 格式填写表单没有的参数，保存时逐层合并进生成的配置，同名参数以附加配置为准，例如修改站点名称、开放注册或开启 OIDC 登录：

  ```yaml
  frontend:
    name: 家里的文件
  auth:
    methods:
      password:
        signup: true
  ```

  上表字段对应的参数、数据库、缓存目录、日志，以及共享目录 `server.sources`（Gately 会检查共享目录不与配置目录重叠）不能写在这里，保存时会列出冲突的参数名。可用参数见 [FileBrowser Quantum 配置文档](https://filebrowserquantum.com/en/docs/configuration/)。附加配置可能含有密钥（如 OIDC 的 `clientSecret`），只读账号与只读令牌看不到其内容。

## 存储挂载

在「文件服务」分组的「存储挂载」中添加挂载点，在页面内在线管理文件。

| 字段 | 说明 |
| --- | --- |
| `name`、`remark`、`enable` | 名称、备注与启用开关 |
| `type` | `local`（本地目录）、`webdav`（远程 WebDAV）或 `smb`（SMB 共享） |
| `path` | 本地目录，需为已存在的绝对路径（`local` 使用）；不能是 Gately 的配置目录或其中的目录；包含配置目录的目录（例如整个数据盘）可以使用，配置目录会被自动隐藏 |
| `url`、`username`、`password` | 远程地址与账号，密码在界面中脱敏（`webdav`、`smb` 使用）。WebDAV 地址以 `http://` 或 `https://` 开头；SMB 地址形如 `smb://主机[:端口]/共享名[/子目录]`，支持 SMB2/3，用户名留空时以来宾身份访问 |
| `skipVerify` | 跳过 HTTPS 证书校验（`webdav` 使用） |
| `domain` | SMB 认证所用的域或工作组，通常留空（`smb` 使用） |
| `readOnly` | 只读挂载，文件管理拒绝一切写操作 |

在线文件管理支持浏览目录、下载文件、流式上传（不把整个文件载入内存）、新建目录、重命名和删除。挂载点可作为备份任务的目标位置，备份文件写入挂载点中指定的目录，并按保留策略清理旧文件。

删除或停用挂载点前，确认框列出受影响的对象：使用它的备份目的地与证书「写入存储挂载点」部署；本地目录类型还列出目录与它重叠的 WebDAV、FTP、SMB 用户与共享、File Browser 共享目录、静态站点根目录与证书本机目录部署（标明是按目录匹配），并说明影响。只读账号可以通过接口 `GET /api/system/refs/storage/<挂载点 key>` 查看。

## rclone 挂载 {#rclone}

在「文件服务」分组的「rclone 挂载」中配置。Gately 托管 [rclone](https://rclone.org)，把远程 WebDAV 网盘挂载成本机的磁盘（Windows 为盘符）或目录。挂载之后，本机程序、Gately 的 WebDAV、FTP、SMB、File Browser 以及[存储挂载](#存储挂载)都可以像使用本地目录一样使用网盘，例如把 OpenList、Nextcloud 或其他 WebDAV 服务挂到 `/mnt/cloud`，再用 SMB 共享给局域网。

程序不内置在 Gately 中。页面下方的「在线安装」卡片从 GitHub 下载 rclone 官方发布包到配置目录的 `bin/rclone`，校验 SHA-256，支持更新、安装指定版本、单独设置下载代理、回滚与卸载，更新或回滚后已启用的挂载点自动重新挂载，详见 [在线安装、更新与回滚](/docs/modules/tunnels#install)。页头的「恢复默认配置」会卸载并删除全部挂载点及其缓存，见 [恢复默认配置](/docs/modules/tunnels#reset)。也可以自行放置程序并填写路径。程序按以下顺序查找：填写的路径、配置目录下的 `bin/`、`PATH`。官方提供 Linux（amd64、arm64、armv5～v7、mips、mipsle）、Windows（amd64）、macOS（Intel、Apple 芯片）与 FreeBSD（amd64）的发布包；riscv64 没有官方包，需要自行安装 rclone 后填写路径。

**系统依赖**：页面顶部会检查当前系统缺少什么并给出安装提示。

| 系统 | 挂载方式 | 需要安装 |
| --- | --- | --- |
| Linux（含飞牛、群晖等 NAS） | FUSE | `/dev/fuse` 设备与 `fusermount3`（或 `fusermount`）。Debian、Ubuntu：`apt install fuse3`；通常已内置 |
| OpenWrt | FUSE | `kmod-fuse` 与 `fuse3-utils`：`opkg install kmod-fuse fuse3-utils`（OpenWrt 25.12 起用 `apk add kmod-fuse fuse3-utils`） |
| Docker | FUSE | Gately 官方镜像已含 `fusermount3`；容器需要 `--device /dev/fuse --cap-add SYS_ADMIN --security-opt apparmor:unconfined`，挂载点目录用 `:rshared` 挂入容器，宿主机与其他容器才能看到挂载内容（见下方示例）；该目录在容器里本身就是挂载点，需在高级参数中开启「允许非空目录」 |
| macOS | NFS（默认）或 FUSE | 默认使用 rclone 的 NFS 方式（`nfsmount`），不需要安装任何驱动；安装了 macFUSE 或 FUSE-T 时自动改用 FUSE。「挂载方式」也可以手动指定 |
| Windows | WinFsp | 安装 [WinFsp](https://winfsp.dev)；挂载点可以填盘符（如 `X:`，填 `*` 自动分配）或一个不存在的目录；盘符只在启动 Gately 的登录会话里可见，以 Windows 服务运行时资源管理器看不到，此时请使用不存在的目录作为挂载点 |
| FreeBSD | FUSE | 加载 `fuse` 内核模块（`kldload fuse`）并安装 `fusermount` |

Docker Compose 示例（把网盘挂载到宿主机的 `/mnt/cloud`）：

```yaml
services:
  gately:
    image: ghcr.io/wangwanjie/gately:latest
    network_mode: host
    stop_grace_period: 40s
    devices:
      - /dev/fuse:/dev/fuse
    cap_add:
      - SYS_ADMIN
    security_opt:
      - apparmor:unconfined
    volumes:
      - ./gately-data:/etc/gately
      - /mnt/cloud:/mnt/cloud:rshared
```

每个挂载点是一个独立的 rclone 进程：

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `name`、`remark`、`group`、`enable` | 无 | 名称、备注、分组与启用开关；启用时挂载，停用或删除时卸载；只改名称、备注、分组不会重新挂载 |
| `url` | 无 | WebDAV 地址，以 `http://` 或 `https://` 开头，不能带账号、查询参数或锚点 |
| `username`、`password` | 空 | 账号与密码，留空为匿名访问；密码在界面中脱敏，用「显示」查看明文 |
| `vendor` | 空 | WebDAV 服务类型：`nextcloud`、`owncloud`、`sharepoint`、`sharepoint-ntlm`、`fastmail`、`rclone`，留空为通用 WebDAV |
| `skipVerify` | 关闭 | 跳过 HTTPS 证书校验，自签证书时使用 |
| `rootPath` | 空 | 只挂载远端的某个子目录，留空挂载根目录 |
| `mountPoint` | 无 | 挂载点。Linux、macOS 为绝对路径，不存在时自动创建，已存在的目录必须为空（开启「允许非空目录」后例外）；Windows 为盘符或不存在的目录；不能是根目录，也不能与 Gately 的配置目录重叠；已启用的挂载点之间不能相同或互相嵌套；不能位于 `/etc`、`/usr`、`/boot`、`/proc`、`/var/spool` 等系统目录或任何 `.ssh` 目录中，也不能与缓存根目录重叠；文件系统名（`df`、`mount` 显示的名称）随挂载点名称生成，不含 FUSE 选项不允许的字符 |
| `mountMode` | `auto` | `auto` 按系统自动选择，`fuse` 使用 FUSE / WinFsp，`nfs` 使用 NFS（Windows 不支持） |
| `readOnly` | 关闭 | 只读挂载 |
| `preset` | `standard` | 参数预设，见下表 |
| `options` | 空 | 高级参数，留空的项沿用预设：`vfsCacheMode`（`off`、`minimal`、`writes`、`full`）、`vfsCacheMaxSize`、`vfsCacheMaxAge`、`dirCacheTime`、`readAhead`、`bufferSize`、`readChunkSize`、`attrTimeout`、`uid`、`gid`、`umask`、`allowOther`、`allowNonEmpty`、`noModTime`、`volName`（Windows、macOS）、`networkMode`（Windows） |
| `extraArgs` | 空 | 原样追加到 rclone 命令行，支持引号与反斜杠转义；`--rc`、`--config`、`--daemon`、`--password-command`、`--cache-dir` 等由 Gately 管理或存在安全风险的选项会被拒绝；`--addr`、`--metrics-addr`、`--cpuprofile`、`--temp-dir`、`--ca-cert`、`--dump` 等会开放网络服务、读写任意文件或把认证信息写进日志的选项同样会被拒绝 |

| 预设 | 适用场景 | 参数 |
| --- | --- | --- |
| `standard` | 日常文档与大多数 WebDAV 服务 | `vfsCacheMode=writes`、`dirCacheTime=5m` |
| `media` | 播放视频与音乐 | `vfsCacheMode=full`、`vfsCacheMaxSize=10G`、`vfsCacheMaxAge=12h`、`dirCacheTime=30m`、`readAhead=128M`、`bufferSize=32M` |
| `lowmem` | 路由器等内存与闪存都很小的设备 | `vfsCacheMode=minimal`、`dirCacheTime=5m`、`bufferSize=4M`、`readChunkSize=8M` |
| `custom` | 完全自己填写 | 不使用预设值，没填的项用 rclone 默认值 |

- 账号、密码与证书开关通过环境变量传给 rclone，命令行里看不到；密码以 rclone 的隐藏格式传递，rclone 使用的配置文件是空文件，不会读取机器上已有的 `rclone.conf`。
- rclone 异常退出时 Gately 自动重启它，重启前先清理遗留的失联挂载（Linux 上 `Transport endpoint is not connected`）；Gately 退出、挂载点停用与删除时会卸载。Gately 只会卸载 rclone 自己的挂载，其他文件系统不会被动。卡片状态显示「已挂载」「失联」或错误原因。
- 缓存默认保存在配置目录的 `rclone/<挂载点 key>/cache` 下。`media` 预设与 `full` 缓存模式会占用较多空间，路由器等闪存很小的设备请在页面的「缓存根目录」填写外接磁盘上的绝对路径；设置页面「存储占用」中的 rclone 分类统计这部分空间。删除挂载点会一并删除它的缓存。缓存根目录不能位于系统目录、Gately 的配置目录或任一挂载点之中。
- 写入网盘的文件在 `writes` 与 `full` 缓存模式下先写入本地缓存，默认约 5 秒后上传。停用、重启或退出时 rclone 先卸载，再把缓存中待上传的内容传完，Gately 最多等待 30 秒，超时强制结束，所以不要在大文件上传中途停用挂载点。需要写入立即落盘时使用 `off` 缓存模式。Windows 上停用或退出时 rclone 会被直接结束，不会等待上传；Docker 默认在停止容器 10 秒后强制结束进程，使用写缓存时请在 Compose 中设置 `stop_grace_period: 40s`（`docker stop -t 40`），否则缓存中未上传的内容要等下次挂载时才继续上传。
- 在 Lucky 中开启了「挂载到系统」的 WebDAV 存储，导入 `lucky_storagemanagement.lkcf` 时会同时创建对应的 rclone 挂载点（默认停用，确认依赖后再启用；导入时选择保留启用状态则按 Lucky 中的状态启用），见 [从 Lucky 迁移](/docs/guide/migration)。
- 删除或停用挂载点前，确认框列出目录与挂载点重叠的对象：WebDAV、FTP、SMB 用户与共享、File Browser 共享目录、静态站点根目录、证书本机目录部署与本地目录类型的存储挂载，并说明影响；接口为 `GET /api/system/refs/rclone/<挂载点 key>`。
- 写权限的 API 令牌可以把网盘挂载到服务器上的任意目录并运行 rclone 命令行参数，等同于文件与命令的写权限，只应授予完全信任的脚本。

## 网络唤醒

在「网络唤醒」中管理设备，向设备发送魔术包（6 字节 `0xFF` 后接 16 次 MAC）。

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `name` | 无 | 设备名称，必填 |
| `macs` | 无 | MAC 地址，每行一个，至少一个，可为同一设备填多个 |
| `broadcastIps` | 空 | IPv4 广播地址，留空时向 `255.255.255.255` 及各启用网卡的广播地址发送 |
| `port` | 9 | 目标 UDP 端口 |
| `repeat` | 3 | 每个 MAC 重复发送次数，上限 20 |
| `checkAddr` | 空 | 在线探测地址，格式 `主机:端口`，如 `192.168.1.10:3389`，留空不探测 |
| `shutdownMode` | 空 | 远程关机方式：`agent`（设备上的客户端）、`ssh`（SSH 命令）、`http`（HTTP 请求），留空不支持关机 |
| `shutdownConn` | 空 | `ssh` 方式使用的 [Web 终端](/docs/modules/terminal) SSH 连接 |
| `shutdownCommand` | 无 | `ssh` 方式的关机命令，单行，如 `shutdown -h now`、`shutdown /s /t 0` |
| `agentToken` | 自动生成 | `agent` 方式的客户端凭据，接口中脱敏显示 |
| `shutdownHttp` | 空 | `http` 方式的请求：`method`、`url`、`headers`、`body`、`insecure` |
| `bemfaTopic` | 空 | 巴法云主题，留空不接入语音控制，不能与其他设备重复 |
| `remark` | 空 | 备注 |

设备列表上点击唤醒即发送魔术包，并按 `checkAddr` 显示设备是否在线。

### 远程关机

在设备的「远程关机」中选择一种方式后，设备卡片上出现关机按钮，接口为 `POST /api/wol/devices/{key}/shutdown`，请求体可省略，或用 `{"action": "reboot"}`、`{"action": "sleep"}` 重启、睡眠（只有客户端方式支持）。同一设备同时只执行一次，最长 30 秒；关机、睡眠成功后把巴法云开关状态写为关。

| 方式 | 适用场景 | 支持的操作 |
| --- | --- | --- |
| 客户端 | Windows、Linux、macOS、OpenWrt，设备不必开放端口或开启 SSH | 关机、重启、睡眠 |
| SSH 命令 | 已开启 SSH 服务、已在 Web 终端中保存的主机 | 关机 |
| HTTP 请求 | Home Assistant、智能插座、设备上已有的关机工具等提供 HTTP 接口的服务 | 关机 |

#### 客户端 {#agent}

被控设备上运行一个客户端脚本，由它主动连接 Gately、长轮询取指令，收到后在本机执行关机、重启或睡眠。客户端只认这三种固定操作，Gately 无法让它执行其他命令；设备不必开放任何端口，Gately 也不保存设备的登录凭据。

1. 把设备的关机方式设为「客户端」并保存，Gately 为设备生成凭据并打开安装说明（之后可在设备卡片的「客户端」中再次打开）；
2. 确认「Gately 地址」是设备能访问到的管理后台地址（默认为浏览器当前地址；经飞牛统一网关访问时需改为直连地址），Gately 使用自签名证书时打开「不校验证书」；
3. 选择设备的系统，复制安装命令到设备上执行：

| 系统 | 在哪里执行 | 安装为 | 日志 |
| --- | --- | --- | --- |
| Windows | 以管理员身份运行的 PowerShell | SYSTEM 账户的开机计划任务「Gately Agent」 | `C:\ProgramData\GatelyAgent\agent.log` |
| Linux | 终端（需要 sudo，以及 curl 或 wget） | systemd 或 OpenRC 服务 `gately-agent` | `journalctl -u gately-agent` 或 `/var/log/gately-agent.log` |
| macOS | 终端（需要管理员密码） | launchd 守护进程 `cn.gately.agent` | `/var/log/gately-agent.log` |
| OpenWrt | SSH（root），可用 curl 或系统自带的 wget | procd 服务 `gately-agent`，升级系统时保留配置 | `logread -e gately-agent` |

安装命令从 Gately 下载脚本（也可在安装说明中直接下载），先用 SHA-256 校验（Linux、OpenWrt 用 `sha256sum`，macOS 用 `shasum -a 256`，Windows 用 `Get-FileHash`），与 Gately 给出的校验值不一致时报 `gately-agent: checksum mismatch` 并停止，一致时安装的就是这份已校验的脚本。凭据经请求体与环境变量传递，不出现在网址与任何进程的命令行参数中：curl、wget 从 `mktemp` 新建的临时文件读取凭据，sudo 用 `--preserve-env` 传递环境变量。因此经明文 HTTP 或「不校验证书」下载时，被篡改的脚本也不会执行；凭据则仍以明文传输，建议使用 HTTPS 地址。客户端连上后设备卡片显示在线，以及客户端上报的主机名、系统与来源地址；客户端方式的设备不需要填写在线探测地址。

- 凭据等同于该设备的电源开关，配置文件只有 root（Windows 为 SYSTEM 与管理员）可读；同一凭据只能用于一台设备，另一台机器用同一凭据连接时会被拒绝，并在日志中提示；
- 指令只在发出后 10 秒内有效：客户端先确认、Gately 回复后才执行，客户端离线时直接报错，不会排队到下次上线再执行；
- 「重新生成」凭据或把关机方式改为其他方式后，旧客户端立即断开，需要用新命令重新安装；
- 客户端每 25 秒轮询一次，连接断开后按 5 秒起、最长 60 秒的间隔重试；
- 安装位置：Linux 为 `/usr/local/bin/gately-agent`，macOS 为 `/Library/Gately/gately-agent`（`/usr/local/bin` 常被 Homebrew 交给普通用户），OpenWrt 为 `/usr/bin/gately-agent`，安装目录必须属于 root 且其他用户不可写，否则拒绝安装；Windows 为 `C:\ProgramData\GatelyAgent`，目录权限整体替换为只有 SYSTEM 与管理员可访问，该目录已存在但是链接（junction 或符号链接）或所有者不是 SYSTEM、管理员时拒绝安装，并提示确认后删除该目录；
- 卸载：在安装说明中复制卸载命令，Windows 为 `powershell -ExecutionPolicy Bypass -File "$env:ProgramData\GatelyAgent\gately-agent.ps1" uninstall`，Linux 为 `sudo sh /usr/local/bin/gately-agent uninstall`，macOS 为 `sudo sh /Library/Gately/gately-agent uninstall`，OpenWrt 为 `sh /usr/bin/gately-agent uninstall`；
- 睡眠：Windows 挂起到内存（关闭了睡眠的机器会失败并在日志中提示），Linux 为 `systemctl suspend`，macOS 为 `pmset sleepnow`；要用网络唤醒叫醒睡眠中的设备，需在网卡或系统中允许网络唤醒。

客户端接口挂在 `/api/wol/public/agent/` 下，不需要登录，只认设备凭据；设置了安全入口时带有效凭据的请求同样可以访问，「仅限内网访问」与封禁名单照常生效。管理接口 `GET /api/wol/agent-scripts` 返回各客户端脚本的 SHA-256，按文件名索引。

#### SSH 命令

选择一个 Web 终端中的 SSH 连接并填写关机命令：

- 该连接必须已在 Web 终端中连接过一次、记录了主机密钥，Gately 不会无人值守地信任未知主机；
- 每次关机新建一条 SSH 连接，执行完即关闭，设备重启后不会用到已失效的旧连接；
- 关机常使 SSH 连接在返回退出码之前断开，这种情况视为已开始关机；
- 界面提供 Linux（`shutdown -h now`）、Windows（`shutdown /s /t 0`）与 macOS（`sudo -n shutdown -h now`）的常用命令。Windows 需开启 OpenSSH 服务器；Linux 非 root 用户可改用 `sudo -n shutdown -h now` 并为该命令配置免密 sudo。

#### HTTP 请求

填写请求地址（`http://` 或 `https://`）、方法、请求头与请求体，响应状态码为 2xx 视为成功，响应内容显示在结果中。方法选「自动」时有请求体用 `POST`，否则用 `GET`；请求体以 `{` 或 `[` 开头且没有指定 `Content-Type` 时按 JSON 发送。凭据（如 `Authorization: Bearer …`）放在请求头中，只读账号看到的值被脱敏；日志中的地址不含查询参数。目标使用自签名证书时可打开「不校验证书」。

API 令牌新增、修改、复制设备或触发关机时，除 `wol:write` 外还需要 `webterminal:write`（SSH 方式能设置或执行经 SSH 连接运行的命令）；列出可选的 SSH 连接需要 `wol:read` 与 `webterminal:read`；查看客户端凭据（`GET /api/wol/devices/{key}/secrets`）与重新生成凭据（`POST /api/wol/devices/{key}/agent-token`）需要 `wol:write`。

### 巴法云语音控制 {#bemfa}

接入[巴法云](https://cloud.bemfa.com)后，可以用小爱同学、小度、Google Assistant 等语音助手开关设备：

1. 在巴法云控制台的 MQTT 设备云中新建主题，名称以 `001`（插座）或 `006`（开关）结尾，例如 `pc001`；
2. 在设备中填写同名的巴法云主题，在「网络唤醒 → 巴法云」中填写控制台中的用户私钥并启用；
3. 在米家（小爱同学）、小度等 App 中绑定巴法云账号并同步设备。

之后说「打开」会唤醒设备，说「关闭」会远程关机（设备需配置远程关机），执行成功后把开关状态写回巴法云。Gately 以 MQTT 3.1.1 经 TLS 连接 `bemfa.com:9503` 并校验证书，私钥作为客户端 ID，只在这条加密连接中使用，接口中脱敏显示。连接断开后按 5 秒起、最长 5 分钟的间隔重连；服务器在订阅时补发的上一次状态（保留消息及订阅后 3 秒内收到的消息）不会执行，10 秒内重复的同一指令只执行一次；从界面或接口唤醒、关机成功后同样写回开关状态。同一私钥同时只能有一个客户端在线，其他程序或另一台 Gately 用同一私钥连接时双方会互相挤下线。

## 计划任务

按 cron 表达式定时执行命令或发起 HTTP 请求。

- `spec` 支持标准 5 段表达式、可选的秒字段（6 段，如 `*/30 * * * * *`）以及 `@every 10m`、`@daily` 等描述符；
- `type` 为 `command` 时，通过 `sh -c`（Windows 为临时 `.bat`）执行 `command`，环境变量中注入 `taskName` 及带 `GATELY_` 前缀的同名大写变量；
- `type` 为 `http` 时按 `http` 配置发起请求，字段包括 `url`、`method`（GET、POST、PUT、PATCH、DELETE）、`headers`（每项 `Key: Value`）、`body`、`successContent`（响应体需包含其中任意一项才算成功，为空时只检查 2xx）、`timeout`、`insecureSkipVerify` 与 `proxy`（留空不指定代理，`update` 使用全局更新代理，或 `http://`、`https://`、`socks5://` 代理地址）；
- 任务可启用或停用，页面显示下次执行时间，可手动立即运行；
- 同一任务上一次尚未结束时，本次触发被跳过；
- 每个任务保留最近 20 次执行记录，包含开始时间、耗时、成功与否、是否手动触发，以及输出（最多保留 4000 字符摘要）；
- 任务可设置失败重试：`retries`（0 到 5 次）与 `retryInterval`（秒，1 到 3600，开启重试未填时为 10）。重试期间任务保持执行中，期间到点的触发同样被跳过，历史记录里每次执行只占一条并标注尝试次数；
- 定时执行在用尽重试后仍失败时发布 `cron.failed` 事件，在通知中心添加规则订阅它（或 `cron.*`）即可由选定渠道收到；手动执行的失败不通知；任务编辑框里的「失败通知」开关默认开启，关闭后只有该任务的失败不再通知（对应任务字段 `muteFail`），其他任务不受影响。
- 编辑框中的「日志输出」（任务字段 `logOutput`）决定该任务的执行是否写运行日志：`all`（全部，默认）；`failure`（仅失败：记录每次失败的尝试、最终失败，以及重试后成功的结果，一次就成功的执行不写）；`none`（不输出）。它只影响运行日志，执行记录、失败通知与上次运行状态照旧，任务调度失败始终记录。全局日志级别仍然有效。没有写运行日志的执行在执行记录里不显示「本次运行日志」按钮，记录顶部有一行说明（对应记录字段 `logged` 为 `false`）；每分钟执行的任务适合选「仅失败」；
- 编辑框中的「测试执行」/「发送测试」用当前填写的内容（不必先保存）执行一次，命令显示退出码与输出，HTTP 请求显示变量取值、实际请求与响应；测试不计入执行历史、不重试、不发失败通知。对应接口 `POST /api/cron/test`（仅登录会话可用，API 令牌返回 403）；
- 创建表单提供表达式解析校验。

## 概览与运行日志

- 「概览」页最上方的「需要处理的事」汇总各模块的警告与错误（错误在前，点击进入对应模块，默认显示 5 条，可展开），没有问题时只显示一行「一切正常」；不打算处理的条目可以点「忽略」，内容变化或恢复后再次出现时会重新提示，点「恢复显示」取消全部忽略，忽略记录保存在当前浏览器；旁边的「最近事件」卡片显示过去 24 小时内最近 5 条警告与错误，来自[故障时间线](/docs/guide/timeline)，随状态每分钟刷新；
- 「概览」页展示主机信息：CPU 型号、使用率与负载，内存，磁盘，网卡地址与实时速率，公网 IPv4 与 IPv6（点击复制；默认取 DDNS 任务获取到的地址，没有 DDNS 任务时点「获取公网 IP」按需查询一次，网络自检查到的地址也会显示在这里），各模块的服务状态，以及 Gately 进程的版本、提交、构建时间、启动时间、PID、CPU、常驻内存、Go 堆与协程数；
- Gately 托管着外部程序（frp、Tailscale、NetBird、Cloudflare 隧道、File Browser）时，「概览」页另有「托管进程」卡片，逐个列出这些进程所属的模块与实例、程序名、PID、运行时长、重启次数、CPU 与常驻内存，卡片头显示合计，点击一行进入对应模块；只统计进程本身，不含它再启动的子进程，也不显示路径与启动参数；
- 「日志」页的「运行日志」标签汇总系统与各模块的运行日志，包括 Docker、FTP、计划任务等模块的运行记录，可跨模块合并查看，见[运行日志](/docs/guide/configuration#log-filter)。

## 主题

界面提供 15 个色系，分为 Gately 原创（翠绿、海洋、清新、樱花、暮光、午夜、朋克）和经典配色（GitHub, Nord, Dracula, Catppuccin, Tokyo Night, Gruvbox, Rosé Pine, Solarized），每个色系都有亮色与暗色两种版本。模式可选亮色、暗色或跟随系统，跟随系统时使用当前色系对应的亮色或暗色版本。主色可在任一色系上改为 10 种预设颜色之一，或用系统取色器自选，Logo 与登录页渐变随之变化，重新选择色系会清除自定义主色；圆角可选直角、跟随色系或圆润。主题偏好（色系、亮暗、主色、圆角）保存在服务端，同一管理地址在电脑和手机上保持一致；服务端尚未保存时，以当前设备的选择作为初始值；只读账号沿用已保存的主题。

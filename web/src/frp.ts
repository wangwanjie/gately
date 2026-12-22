// frp 页面的数据类型与纯函数：实例/代理的默认值、编辑时的字段挑选、访问地址与运行状态汇总。
// 不依赖 Vue 与 i18n，供 Frp.vue、components/frp/* 与单元测试使用。
import { siteLink, type SiteLink } from './siteUrl.ts'

export interface ClientSettings {
  serverAddr: string
  serverPort: number
  token: string
  user: string
  protocol: string
  // quic 调节参数，0 为 frp 默认值，只在协议为 quic 时生效
  quicKeepalivePeriod: number
  quicMaxIdleTimeout: number
  quicMaxIncomingStreams: number
  // extraConfig 为附加配置（frpc 配置文件的 TOML 片段），合并进 Gately 生成的配置
  extraConfig: string
}
export interface ServerSettings {
  bindAddr: string
  bindPort: number
  // kcpBindPort 与 quicBindPort 为 UDP 监听端口，0 表示不启用
  kcpBindPort: number
  quicBindPort: number
  // quic 调节参数，0 为 frp 默认值，只在设置了 quicBindPort 时生效
  quicKeepalivePeriod: number
  quicMaxIdleTimeout: number
  quicMaxIncomingStreams: number
  // autoFirewall 为 true 时在本机防火墙放行连接端口与 http / https 端口
  autoFirewall: boolean
  // extraConfig 为附加配置（frps 配置文件的 TOML 片段），合并进 Gately 生成的配置
  extraConfig: string
  token: string
  proxyBindAddr: string
  vhostHttpPort: number
  vhostHttpsPort: number
  subdomainHost: string
  allowPorts: string
  dashboardPort: number
  dashboardAddr: string
  dashboardUser: string
  dashboardPwd: string
  // ipMode 为 frpc 登录的来源 IP 访问控制：''（关闭）、whitelist、blacklist
  ipMode: string
  ipList: string[] | null
  // ipSets 为引用的订阅 IP 列表 key（在 Web 服务中维护）
  ipSets: string[] | null
  // 优先拒绝名单：先于白名单、黑名单判断，与模式无关
  ipDenyList: string[] | null
  ipDenySets: string[] | null
}
// Client、Server 与后端实例字段一致；保存时只提交这些字段（后端拒绝未知字段）
// ClientAccess 为浏览器访问该实例 http / https 代理的协议、端口与子域名根域名，只用于生成代理链接
export interface ClientAccess {
  // httpScheme 为 http 代理对外的协议，'' 为 http；frps 前有终止 TLS 的反向代理或 CDN 时为 https
  httpScheme: string
  // httpPort、httpsPort 为 0 时不生成链接
  httpPort: number
  httpsPort: number
  subdomainHost: string
}
export interface Client extends ClientSettings {
  key?: string
  name: string
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  enable: boolean
  access: ClientAccess
  remark: string
}
export interface Server extends ServerSettings {
  key?: string
  name: string
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  enable: boolean
  remark: string
}
export interface InstanceState {
  state: { running: boolean; error?: string }
  error: string
}
export type ClientView = Client & InstanceState & { key: string }
// rejected 为 Gately 启动以来被拒绝的 frpc 登录次数
export type ServerView = Server & InstanceState & { key: string; rejected?: number; firewall?: string; firewallFailed?: boolean }
export interface BinaryView {
  binary: string
  version: string
  error: string
}
export interface SettingsView {
  settings: { frpcPath: string; frpsPath: string }
  frpc: BinaryView
  frps: BinaryView
}
export interface Proxy {
  key?: string
  client: string
  name: string
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  type: string
  enable: boolean
  localIp: string
  localPort: number
  remotePort: number
  customDomains: string[] | null
  subdomain: string
  secretKey: string
  useEncryption: boolean
  useCompression: boolean
  remark: string
}

// 运行状态：GET /api/frp/status 返回的已启用实例状态，与后端 frp.StatusView 一致
export interface ClientProxyRuntime {
  name: string
  type: string
  // status 为 frpc 报告的状态：running、start error、wait start、check failed、closed 等
  status: string
  err?: string
  localAddr?: string
  remoteAddr?: string
}
export interface RuntimeView {
  clients: Record<string, { running: boolean; error?: string; proxies: ClientProxyRuntime[] }>
  servers: Record<string, { running: boolean; error?: string; version?: string; clients: number; proxies: number; curConns: number }>
}

// ImportResult 为 POST /api/frp/import 的结果（预览或已导入）
export interface ImportResult {
  applied: boolean
  role: string
  client?: ClientSettings
  server?: ServerSettings
  proxies: Proxy[]
  warnings: string[]
  added: number
  key?: string
}

// hostPort 拼接地址与端口，IPv6 地址加方括号；地址为空时只显示端口
export function hostPort(addr: string, port: number): string {
  if (!addr) {
    return String(port)
  }
  return addr.includes(':') ? `[${addr}]:${port}` : `${addr}:${port}`
}

export function emptyAccess(): ClientAccess {
  return { httpScheme: '', httpPort: 0, httpsPort: 0, subdomainHost: '' }
}

export function emptyClient(): Client {
  return { name: '', group: '', enable: true, serverAddr: '', serverPort: 7000, token: '', user: '', protocol: '', quicKeepalivePeriod: 0, quicMaxIdleTimeout: 0, quicMaxIncomingStreams: 0, extraConfig: '', access: emptyAccess(), remark: '' }
}

export function emptyServer(): Server {
  return {
    name: 'frps',
    group: '',
    enable: true,
    bindAddr: '',
    bindPort: 7000,
    kcpBindPort: 0,
    quicBindPort: 0,
    quicKeepalivePeriod: 0,
    quicMaxIdleTimeout: 0,
    quicMaxIncomingStreams: 0,
    autoFirewall: false,
    token: '',
    proxyBindAddr: '',
    vhostHttpPort: 0,
    vhostHttpsPort: 0,
    subdomainHost: '',
    allowPorts: '',
    dashboardPort: 0,
    dashboardAddr: '127.0.0.1',
    dashboardUser: '',
    dashboardPwd: '',
    ipMode: '',
    ipList: [],
    ipSets: [],
    ipDenyList: [],
    ipDenySets: [],
    extraConfig: '',
    remark: '',
  }
}

// emptyProxy 返回新代理的默认值，client 为归属的 frpc 实例 key
export function emptyProxy(client: string): Proxy {
  return { client, name: '', type: 'tcp', enable: true, localIp: '127.0.0.1', localPort: 22, remotePort: 6000, customDomains: [], subdomain: '', secretKey: '', useEncryption: false, useCompression: false, remark: '' }
}

// pickClient 只取实例字段，去掉运行状态
export function pickClient(v: Client): Client {
  const { key, name, group, enable, serverAddr, serverPort, token, user, protocol, remark } = v
  // 旧版本返回的数据没有 access 与 quic 参数，补齐默认值
  return {
    key,
    name,
    group,
    enable,
    serverAddr,
    serverPort,
    token,
    user,
    protocol,
    quicKeepalivePeriod: v.quicKeepalivePeriod ?? 0,
    quicMaxIdleTimeout: v.quicMaxIdleTimeout ?? 0,
    quicMaxIncomingStreams: v.quicMaxIncomingStreams ?? 0,
    extraConfig: v.extraConfig ?? '',
    access: { ...emptyAccess(), ...v.access },
    remark,
  }
}

// pickServer 只取 emptyServer 中列出的实例字段（去掉运行状态），旧版本缺少的字段补默认值，空名单统一为数组
export function pickServer(v: Server): Server {
  const base = emptyServer()
  const out = { key: v.key } as Server
  for (const k of Object.keys(base) as (keyof Server)[]) {
    ;(out as unknown as Record<string, unknown>)[k] = v[k]
  }
  out.kcpBindPort = out.kcpBindPort ?? 0
  out.quicBindPort = out.quicBindPort ?? 0
  out.quicKeepalivePeriod = out.quicKeepalivePeriod ?? 0
  out.quicMaxIdleTimeout = out.quicMaxIdleTimeout ?? 0
  out.quicMaxIncomingStreams = out.quicMaxIncomingStreams ?? 0
  out.autoFirewall = out.autoFirewall ?? false
  out.extraConfig = out.extraConfig ?? ''
  // 后端空名单返回 null，编辑时统一为数组
  out.ipList = out.ipList ?? []
  out.ipSets = out.ipSets ?? []
  out.ipDenyList = out.ipDenyList ?? []
  out.ipDenySets = out.ipDenySets ?? []
  return out
}

// clientDisplayName 返回保存时使用的名称：名称不为空时原样保留，留空时用服务端地址，都为空时为 frpc
export function clientDisplayName(name: string, serverAddr: string): string {
  if (name.trim()) {
    return name
  }
  return serverAddr.trim() || 'frpc'
}

// 附加配置的示例与官方参数文档（frp 文档有中文版）
export const FRPC_EXTRA_PLACEHOLDER = 'transport.poolCount = 5\ntransport.heartbeatTimeout = 90\ntransport.tcpMuxKeepaliveInterval = 20'
export const FRPS_EXTRA_PLACEHOLDER = 'transport.maxPoolCount = 10\nmaxPortsPerClient = 20\nlog.level = "info"'

export function frpDocs(role: 'client' | 'server', zh = false): string {
  return `https://gofrp.org/${zh ? 'zh-cn' : 'en'}/docs/reference/${role}-configures/`
}

// proxyDomains 返回 http / https 代理的域名（含子域名拼出的完整域名）及其访问地址；
// 所属实例未填写对应端口或域名为通配时 link 为 null
export function proxyDomains(p: Proxy, access: ClientAccess | undefined): { domain: string; link: SiteLink | null }[] {
  const domains = [...(p.customDomains ?? [])]
  if (p.subdomain && access?.subdomainHost) {
    domains.push(`${p.subdomain}.${access.subdomainHost}`)
  }
  const scheme = p.type === 'https' ? 'https' : access?.httpScheme === 'https' ? 'https' : 'http'
  const port = (p.type === 'https' ? access?.httpsPort : access?.httpPort) ?? 0
  return domains.map((domain) => ({ domain, link: port ? siteLink(domain, { port, tls: scheme === 'https' }) : null }))
}

// accessSummary 返回实例卡片上的访问地址摘要，未填写时为空
export function accessSummary(c: Pick<Client, 'access'>): string {
  const a = c.access
  if (!a) {
    return ''
  }
  const parts: string[] = []
  if (a.httpPort) {
    parts.push(`http → ${a.httpScheme || 'http'}:${a.httpPort}`)
  }
  if (a.httpsPort) {
    parts.push(`https → https:${a.httpsPort}`)
  }
  if (a.subdomainHost) {
    parts.push(`*.${a.subdomainHost}`)
  }
  return parts.join(' · ')
}

// proxyStats 返回一组代理的“已启用 / 全部”数量
export function proxyStats(list: readonly Pick<Proxy, 'enable'>[]): string {
  return `${list.filter((p) => p.enable).length} / ${list.length}`
}

// isWebProxy / isPortProxy / isSecretProxy 按代理类型决定编辑框显示哪些字段
export function isWebProxy(type: string): boolean {
  return type === 'http' || type === 'https'
}

export function isPortProxy(type: string): boolean {
  return type === 'tcp' || type === 'udp'
}

export function isSecretProxy(type: string): boolean {
  return type === 'stcp' || type === 'xtcp'
}

// clientAdvancedDiffs 返回客户端实例编辑框「高级」区每个字段是否与默认值不同（用户名、协议与 quic 参数、附加配置）
export function clientAdvancedDiffs(c: Client): boolean[] {
  return [!!c.user, !!c.protocol, !!c.quicKeepalivePeriod, !!c.quicMaxIdleTimeout, !!c.quicMaxIncomingStreams, !!c.extraConfig?.trim()]
}

// serverAdvancedDiffs 返回服务端实例编辑框「高级」区每个字段是否与默认值不同
// （代理监听地址、允许端口、KCP / QUIC 及其参数、控制台、附加配置）
export function serverAdvancedDiffs(s: Server): boolean[] {
  return [
    !!s.proxyBindAddr,
    !!s.allowPorts,
    !!s.kcpBindPort,
    !!s.quicBindPort,
    !!s.quicKeepalivePeriod,
    !!s.quicMaxIdleTimeout,
    !!s.quicMaxIncomingStreams,
    !!s.dashboardPort,
    !!s.extraConfig?.trim(),
  ]
}

// proxyAdvancedDiffs 返回代理编辑框「高级」区每个字段是否与默认值不同（加密、压缩）
export function proxyAdvancedDiffs(p: Proxy): boolean[] {
  return [p.useEncryption, p.useCompression]
}

// clientRuntimeSummary 汇总 frpc 实例的代理运行情况：返回运行中数量与总数，读取运行状态失败时 unavailable 为 true；
// 实例未启用或未运行时返回 null
export function clientRuntimeSummary(
  enable: boolean,
  rt: RuntimeView['clients'][string] | undefined,
): { unavailable: boolean; running: number; total: number; bad: boolean } | null {
  if (!enable || !rt?.running) {
    return null
  }
  const running = rt.proxies.filter((p) => p.status === 'running').length
  return { unavailable: !!rt.error, running, total: rt.proxies.length, bad: !!rt.error || running < rt.proxies.length }
}

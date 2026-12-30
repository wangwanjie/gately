// Web 服务（监听与站点）页面的数据结构与纯函数：默认值、草稿规范化、保存前清理、列表摘要与筛选。
// 不依赖 Vue 与界面，便于 node --test 直接测试；文案由调用方传入或在组件中处理。
import type { BackendTimeouts, CacheSettings, ClientTimeouts, Rewrite } from './components/SiteTraffic.vue'
import { normalizeRateLimit, type RateLimitSettings } from './siteRateLimit.ts'
import { cleanPreFilterForSave, emptyPreFilter, normalizePreFilter, type PreFilterSettings } from './sitePreFilter.ts'
import type { PathRule, ShareLink } from './components/SiteAccess.vue'
import { emptyKnockGrant, type KnockGrant } from './siteKnock.ts'
// errorPages.ts 引入了接口封装（运行时依赖浏览器），这里只取类型，默认值与 emptyErrorPage 保持一致
import type { ErrorPageOptions } from './errorPages.ts'
import type { SiteCert } from './siteCert.ts'
import type { ForwardEntry } from './siteUrl.ts'
import { listenErrorKind } from './netaddr.ts'

export interface Site {
  key?: string
  name: string
  enable: boolean
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  domains: string[]
  type: string
  targets: string[] | null
  insecureSkipVerify: boolean
  useTargetHost: boolean
  disableKeepAlives: boolean
  sendProxyProtocol: boolean
  forwardedHeaders: boolean
  // 连接 HTTPS 后端时使用访客域名作为 SNI（后端按 SNI 分流时需要）
  upstreamSniFromHost: boolean
  upstreamH2c: boolean
  // 连接后端使用的出站代理，留空直连
  upstreamProxy?: string
  // 后端是负责认证的另一台 Gately 时，把 Gately 登录 Cookie 原样转发给它
  passAuthCookies: boolean
  forwardAdminCookies: boolean
  locations: Location[]
  userRoutes: UserRoute[]
  // 把认证用户的身份信息写入请求头传给后端
  identityHeaders: IdentityHeader[]
  // 旧版“传递用户名”，编辑时并入 identityHeaders，保存时不再提交
  userHeader?: string
  redirectTo: string
  redirectCode: number
  keepPath: boolean
  root: string
  listDir: boolean
  cleanUrls: boolean
  notFoundPage: string
  spaFallback: boolean
  // 导航面板站点引用的面板 key
  panel: string
  text: string
  contentType: string
  statusCode: number
  basicAuth: boolean
  webAuth: boolean
  // 同时接受全局设置中的共享用户（支持 TOTP 与单点登录）
  sharedUsers: boolean
  users: string[] | null
  oauthUsers: string[] | null
  ipMode: string
  ipList: string[] | null
  // ipSets 为引用的订阅 IP 列表 key
  ipSets: string[] | null
  // 优先拒绝名单：手填 IP / 网段与引用的订阅 IP 列表 key，先于白名单、黑名单判断
  ipDenyList: string[] | null
  ipDenySets: string[] | null
  requestHeaders: string[] | null
  responseHeaders: string[] | null
  cors: boolean
  accessLog: boolean
  waf: string
  remark: string
  authOptional: boolean
  // adminPass 为 true 时已登录 Gately 后台的管理员免认证（需单点登录域），需启用基本认证或网页认证
  adminPass?: boolean
  // trustAuthUsers 为 true 时通过本站点 Gately 认证的访客跳过 WAF 与路径探测计数（#81），需启用基本认证或网页认证
  trustAuthUsers?: boolean
  // trustBackendAuth 为 true 时按后端 Gately 签发的认证标记放行已登录用户（双层 Gately，#81），仅不自己认证的反向代理站点
  trustBackendAuth?: boolean
  forwardAuth: { url: string; loginUrl: string; loginFromLocation?: boolean; copyHeaders: string[] | null }
  countryMode: string
  countries: string[] | null
  asnMode?: string
  asns?: number[] | null
  preFilter: PreFilterSettings
  // denyClose 为 true 时访问控制拒绝的请求直接断开连接（记为 444），不返回 403
  denyClose: boolean
  // knock 为准入的敲门规则 key：来源地址须持有该规则的有效授权才能访问；knockLan 为局域网地址免放行
  knock?: string
  knockLan?: boolean
  // knockLanCidrs 为开启 knockLan 时额外视为局域网的 IP 或 CIDR
  knockLanCidrs?: string[]
  // knockGrant 为放行入口：访客通过本站点认证后为其地址登记敲门授权
  knockGrant: KnockGrant
  rules: PathRule[]
  shareLinks: ShareLink[]
  lbPolicy: string
  health: { enable: boolean; mode: string; path: string; interval: number; timeout: number; fails: number; passes: number }
  // 连接后端的超时（秒），0 为默认值
  timeouts: BackendTimeouts
  // 对访客的读写空闲超时（秒），0 为默认值
  clientTimeouts: ClientTimeouts
  compress: boolean
  rateLimit: RateLimitSettings
  cache: CacheSettings
  rewrites: Rewrite[]
  // errorPage 为 404 与 5xx 错误页的样式与拦截后端错误的设置
  errorPage: ErrorPageOptions
  // robots 为站点自带的 robots.txt 模式（空为不处理，disallow 禁止爬虫，custom 使用 robotsText），favicon 为上传的站点图标（data: 地址）
  robots: string
  robotsText: string
  favicon: string
  // loginStyle 为网页认证页面的样式：空为跟随全局外观，default 为默认样式，其余为内置样式
  loginStyle: string
}

// Location 把某个路径前缀分到另一组后端
export interface Location {
  prefix: string
  targets: string[] | null
  stripPrefix: boolean
  requestHeaders: string[] | null
  // 该路径的 h2c 设置：未设置沿用站点，true/false 覆盖站点
  upstreamH2c?: boolean | null
  // 拒绝该路径的请求：404、403 返回错误页，close 断开连接；空或未设置为转发到后端
  deny?: '' | '404' | '403' | 'close'
  // 由 Gately 直接输出内容（#237）：与同名的站点类型一致，下面各字段含义与站点的同名字段相同；空或未设置为转发到后端
  action?: '' | LocationContentAction
  panel?: string
  redirectTo?: string
  redirectCode?: number
  // 重定向保留路径时，stripPrefix 表示先去掉前缀再拼接
  keepPath?: boolean
  root?: string
  listDir?: boolean
  cleanUrls?: boolean
  spaFallback?: boolean
  notFoundPage?: string
  text?: string
  contentType?: string
  statusCode?: number
}

export type LocationContentAction = 'panel' | 'redirect' | 'static' | 'text'

// CONTENT_FIELDS 为各处理方式用到的字段，保存时只提交这些
const CONTENT_FIELDS: Record<LocationContentAction, (keyof Location)[]> = {
  panel: ['panel'],
  redirect: ['redirectTo', 'redirectCode', 'keepPath'],
  static: ['root', 'listDir', 'cleanUrls', 'spaFallback', 'notFoundPage'],
  text: ['text', 'contentType', 'statusCode'],
}

function isContentAction(v: string): v is LocationContentAction {
  return v in CONTENT_FIELDS
}

// locationMode 返回路径的处理方式，供下拉框显示：拒绝访问的方式、直接输出的内容类型，或空（转发到后端）
export function locationMode(loc: Pick<Location, 'deny' | 'action'>): string {
  return loc.deny || loc.action || ''
}

// setLocationMode 设置路径的处理方式，空为转发到后端；不用的标记直接删除，保存的配置里不留空值。
// 已填的其他内容保留到保存时才清理，来回切换不会丢失
export function setLocationMode(loc: Location, mode: string) {
  delete loc.deny
  delete loc.action
  if (mode === '404' || mode === '403' || mode === 'close') {
    loc.deny = mode
  } else if (isContentAction(mode)) {
    loc.action = mode
    if (mode === 'redirect') {
      loc.redirectCode ??= 302
      loc.keepPath ??= false
    } else if (mode === 'text') {
      loc.statusCode ??= 200
    }
  }
}

// cleanLocation 返回只保留当前处理方式所需字段的规则，与后端保存时的处理一致
export function cleanLocation(l: Location): Location {
  const base = { prefix: l.prefix, targets: [], stripPrefix: false, requestHeaders: [] }
  if (l.deny) {
    return { ...base, deny: l.deny }
  }
  if (l.action) {
    const out: Location = { ...base, stripPrefix: l.action === 'redirect' && !!l.keepPath && l.stripPrefix, action: l.action }
    for (const k of CONTENT_FIELDS[l.action]) {
      if (l[k] !== undefined) {
        Object.assign(out, { [k]: l[k] })
      }
    }
    return out
  }
  const out = { ...l }
  for (const k of ['deny', 'action', ...Object.values(CONTENT_FIELDS).flat()] as (keyof Location)[]) {
    delete out[k]
  }
  return out
}

// IdentityField 为身份请求头可传递的字段
export type IdentityField = 'user' | 'email' | 'name' | 'groups'

// IdentityHeader 把认证用户的一项身份信息写入请求头
export interface IdentityHeader {
  header: string
  field: IdentityField
}

// UserRoute 把列出的认证用户分到另一组后端
export interface UserRoute {
  users: string[] | null
  targets: string[] | null
}

export interface Listener {
  key?: string
  name: string
  enable: boolean
  network: string
  listenIp: string
  port: number
  tls: boolean
  minTls: string
  http3: boolean
  // ECH 设置：keys 与 configList 只读，由服务端生成，保存时被忽略
  ech?: { enable: boolean; publicName: string; configList?: string; keys?: { id: number; publicName: string; created: string }[] }
  // 开启 HTTPS 后同端口收到明文 HTTP 的处理方式：'' 不接受，redirect 跳转到 HTTPS，serve 直接服务
  plainHttp?: '' | 'redirect' | 'serve'
  // 额外的明文 HTTP 端口（0 为不开启）与其处理方式：redirect 跳转到主端口的 HTTPS，serve 直接服务；主端口为 HTTP 时只能 serve
  httpPort?: number
  httpPortMode?: '' | 'redirect' | 'serve'
  acceptProxyProtocol: boolean
  // 浏览器访问站点用的协议与端口，只用于生成站点链接；'' 按 tls 推算，0 使用监听端口
  accessScheme?: '' | 'http' | 'https'
  accessPort?: number
  // 在本机防火墙自动放行监听端口（仅 Linux）
  autoFirewall?: boolean
  // 监听级国家过滤（#221）：连接建立时、TLS 握手前按来源国家断开，先于站点与入侵防护
  countryMode?: '' | 'allow' | 'deny'
  countries?: string[] | null
  sites: Site[] | null
  default: Site
  remark: string
}

export interface ListenerView extends Listener {
  key: string
  running: boolean
  error?: string
  stats: Record<string, { requests: number; active: number; errors: number }>
  upstreams?: Record<string, { url: string; healthy: boolean }[]>
  // 自动放行防火墙的结果说明与是否失败
  firewall?: string
  firewallFailed?: boolean
  // HTTPS 监听中各站点域名匹配到的证书，键为站点 key
  siteCerts?: Record<string, SiteCert[]>
}

// SiteRow 为列表中的一行站点：index 为在 sites 中的下标，默认站点为 -1
export interface SiteRow {
  site: Site
  index: number
  isDefault: boolean
}

export function emptySite(): Site {
  return {
    name: '',
    enable: true,
    group: '',
    domains: [],
    type: 'proxy',
    targets: [],
    insecureSkipVerify: false,
    useTargetHost: false,
    disableKeepAlives: false,
    sendProxyProtocol: false,
    forwardedHeaders: true,
    upstreamSniFromHost: false,
    upstreamH2c: false,
    passAuthCookies: false,
    forwardAdminCookies: false,
    locations: [],
    userRoutes: [],
    identityHeaders: [],
    redirectTo: '',
    redirectCode: 302,
    keepPath: true,
    root: '',
    listDir: false,
    cleanUrls: false,
    notFoundPage: '',
    spaFallback: false,
    panel: '',
    text: '',
    contentType: '',
    statusCode: 200,
    basicAuth: false,
    webAuth: false,
    sharedUsers: false,
    users: [],
    oauthUsers: [],
    ipMode: '',
    ipList: [],
    ipSets: [],
    ipDenyList: [],
    ipDenySets: [],
    requestHeaders: [],
    responseHeaders: [],
    cors: false,
    accessLog: false,
    waf: '',
    remark: '',
    authOptional: false,
    adminPass: false,
    trustAuthUsers: false,
    trustBackendAuth: false,
    forwardAuth: { url: '', loginUrl: '', loginFromLocation: false, copyHeaders: [] },
    countryMode: '',
    countries: [],
    asnMode: '',
    asns: [],
    preFilter: emptyPreFilter(),
    denyClose: false,
    knock: '',
    knockLan: false,
    knockLanCidrs: [],
    knockGrant: emptyKnockGrant(),
    rules: [],
    shareLinks: [],
    lbPolicy: '',
    health: { enable: false, mode: 'http', path: '/', interval: 10, timeout: 3, fails: 3, passes: 2 },
    timeouts: { connect: 0, tlsHandshake: 0, responseHeader: 0 },
    clientTimeouts: { readIdle: 0, writeIdle: 0 },
    compress: false,
    rateLimit: { enable: false, rate: 10, burst: 20, maxConns: 0, rules: [] },
    cache: { enable: false, ttl: 0, maxMb: 64, rules: [] },
    rewrites: [],
    errorPage: { style: '', page: '', intercept: false, codes: '' },
    robots: '',
    robotsText: '',
    favicon: '',
    loginStyle: '',
  }
}

export function emptyListener(): Listener {
  return {
    name: '',
    enable: true,
    network: 'tcp',
    listenIp: '',
    port: 443,
    tls: true,
    minTls: '1.2',
    http3: false,
    ech: { enable: false, publicName: '' },
    plainHttp: '',
    httpPort: 0,
    httpPortMode: '',
    acceptProxyProtocol: false,
    accessScheme: '',
    accessPort: 0,
    autoFirewall: false,
    countryMode: '',
    countries: [],
    sites: [],
    default: { ...emptySite(), enable: false },
    remark: '',
  }
}

// splitCsv 按逗号（含中文逗号）或空白拆分，去掉空项
export function splitCsv(v: string): string[] {
  return v
    .split(/[\s,，]+/)
    .map((x) => x.trim())
    .filter(Boolean)
}

// headerKey 与后端一致：请求头名不区分大小写，- 与 _ 视为相同
export function headerKey(name: string): string {
  return name.trim().toLowerCase().replaceAll('_', '-')
}

// hostPort 返回“监听地址:端口”，IPv6 地址加方括号，未指定地址显示 *
export function hostPort(l: Pick<Listener, 'listenIp' | 'port'>): string {
  const host = l.listenIp ? (l.listenIp.includes(':') ? `[${l.listenIp}]` : l.listenIp) : '*'
  return `${host}:${l.port}`
}

// listenerLabel 返回监听的显示名称：名称为空时显示监听地址
export function listenerLabel(l: Pick<Listener, 'name' | 'listenIp' | 'port'>): string {
  return l.name || hostPort(l)
}

// stripShareLinks 去掉站点的分享链接：令牌可绕过认证，复制站点或监听时不带走
export function stripShareLinks(s: Site): Site {
  return { ...s, shareLinks: [] }
}

// plainListener 去掉仅用于展示的运行态字段，得到可提交的监听配置（深拷贝）。
// 后端保存接口会拒绝未知字段，siteCerts 等展示字段漏剥会让添加/编辑站点被拒绝
export function plainListener(l: ListenerView): Listener {
  const { running: _r, error: _e, stats: _s, upstreams: _u, firewall: _f, firewallFailed: _ff, siteCerts: _sc, ...rest } = l
  return JSON.parse(JSON.stringify(rest))
}

// siteRows 返回监听下的站点行；默认站点在启用、填了后端或改了类型时才算已配置，排在最后
export function siteRows(l: Pick<Listener, 'sites' | 'default'>): SiteRow[] {
  const rows: SiteRow[] = (l.sites ?? []).map((s, i) => ({ site: s, index: i, isDefault: false }))
  if (l.default.enable || (l.default.targets ?? []).length || l.default.type !== 'proxy') {
    rows.push({ site: l.default, index: -1, isDefault: true })
  }
  return rows
}

// siteHasAuth 判断站点是否开启了认证（移到明文 HTTP 监听时需要提醒）
export function siteHasAuth(s: Pick<Site, 'basicAuth' | 'webAuth' | 'forwardAuth'>): boolean {
  return !!(s.basicAuth || s.webAuth || s.forwardAuth?.url)
}

// statKey 返回站点在监听统计中的键：默认站点固定为 default
export function statKey(row: SiteRow): string {
  return row.isDefault ? 'default' : (row.site.key ?? '')
}

// siteSummary 为列表中站点类型后面的目标说明；panelName 把面板 key 换成名称
export function siteSummary(s: Site, panelName?: (key: string) => string | undefined): string {
  switch (s.type) {
    case 'proxy':
      return (s.targets ?? []).join(' | ')
    case 'redirect':
      return `${s.redirectCode} → ${s.redirectTo}`
    case 'static':
      return s.root
    case 'panel':
      return panelName?.(s.panel) ?? s.panel
    case 'close':
      return '444'
    default:
      return `${s.statusCode} ${(s.text ?? '').slice(0, 30)}`
  }
}

// siteMatches 判断站点是否匹配筛选词（已转小写）：域名、名称、分组、备注与目标说明
export function siteMatches(s: Site, q: string, summary: string): boolean {
  return [s.name, s.group ?? '', s.remark, ...(s.domains ?? []), summary].join('\n').toLowerCase().includes(q)
}

// normalizeSiteDraft 生成编辑用的站点草稿（深拷贝）：旧配置缺少的字段补默认值，数组可直接编辑；
// 旧版“传递用户名”并入身份请求头列表，与后端保存时的处理一致。src 为空时返回新站点
export function normalizeSiteDraft(src?: Site | null): Site {
  const draft: Site = src ? JSON.parse(JSON.stringify(src)) : emptySite()
  draft.rules = (draft.rules ?? []).map((r) => ({ ...r, ipSets: r.ipSets ?? [] }))
  draft.shareLinks = draft.shareLinks ?? []
  draft.ipSets = draft.ipSets ?? []
  draft.ipDenyList = draft.ipDenyList ?? []
  draft.ipDenySets = draft.ipDenySets ?? []
  draft.countries = draft.countries ?? []
  draft.asnMode = draft.asnMode ?? ''
  draft.asns = draft.asns ?? []
  draft.rewrites = draft.rewrites ?? []
  draft.locations = draft.locations ?? []
  draft.userRoutes = draft.userRoutes ?? []
  draft.identityHeaders = draft.identityHeaders ?? []
  if (draft.userHeader && !draft.identityHeaders.some((ih) => headerKey(ih.header) === headerKey(draft.userHeader ?? ''))) {
    draft.identityHeaders.unshift({ header: draft.userHeader, field: 'user' })
  }
  delete draft.userHeader
  draft.forwardAuth = Object.assign({ url: '', loginUrl: '', loginFromLocation: false, copyHeaders: [] }, draft.forwardAuth)
  const defaults = emptySite()
  draft.health = { ...defaults.health, ...(draft.health ?? {}) }
  draft.timeouts = { ...defaults.timeouts, ...(draft.timeouts ?? {}) }
  draft.clientTimeouts = { ...defaults.clientTimeouts, ...(draft.clientTimeouts ?? {}) }
  draft.rateLimit = normalizeRateLimit({ ...defaults.rateLimit, ...(draft.rateLimit ?? {}) })
  draft.preFilter = normalizePreFilter(draft.preFilter)
  draft.cache = { ...defaults.cache, ...(draft.cache ?? {}) }
  draft.cache.rules = (draft.cache.rules ?? []).map((r) => ({ ...r }))
  const ep: Partial<ErrorPageOptions> = draft.errorPage ?? {}
  draft.errorPage = { style: '', page: '', intercept: false, codes: '', ...ep }
  draft.robots = draft.robots ?? ''
  draft.robotsText = draft.robotsText ?? ''
  draft.favicon = draft.favicon ?? ''
  draft.loginStyle = draft.loginStyle ?? ''
  draft.knock = draft.knock ?? ''
  draft.knockLan = !!draft.knockLan
  draft.knockLanCidrs = [...(draft.knockLanCidrs ?? [])]
  draft.knockGrant = { ...emptyKnockGrant(), ...(draft.knockGrant ?? {}) }
  // 未开启放行入口时后端返回的时长与前缀为 0，开启时按默认值填写
  draft.knockGrant.minutes = draft.knockGrant.minutes || 360
  draft.knockGrant.v6Prefix = draft.knockGrant.v6Prefix || 64
  return draft
}

// SiteAuthState 为站点认证相关的派生状态，表单显示与保存前清理共用
export interface SiteAuthState {
  // 启用了任一认证方式（基本、网页或转发认证）
  localAuthOn: boolean
  // 有反向代理后端：反向代理站点、配置了分路径后端的其他类型站点（#216、#237），或启用认证并配置了按用户分流的其他类型站点（#79）
  hasBackends: boolean
  // 有邮箱、显示名、分组可传：使用共享用户的基本/网页认证，或转发认证
  richIdentityOn: boolean
}

// siteAuthState 计算站点认证派生状态；转发认证以表单勾选为准（取消勾选时地址仍在草稿中，保存时才清空）
export function siteAuthState(
  s: Pick<Site, 'type' | 'webAuth' | 'basicAuth' | 'sharedUsers' | 'userRoutes'> & Partial<Pick<Site, 'locations'>>,
  forwardAuthOn: boolean,
): SiteAuthState {
  const localAuthOn = s.webAuth || s.basicAuth || forwardAuthOn
  return {
    localAuthOn,
    hasBackends: s.type === 'proxy' || contentHasBackends(s) || (localAuthOn && (s.userRoutes ?? []).length > 0),
    richIdentityOn: forwardAuthOn || ((s.webAuth || s.basicAuth) && s.sharedUsers),
  }
}

// siteHasLocations 表示站点类型可以配置分路径后端：断开连接以外的全部类型（#216、#237）
export function siteHasLocations(type: string): boolean {
  return type !== 'close'
}

// contentHasBackends 表示非反向代理站点（导航面板、静态文件等）配置了分路径后端，此时后端连接选项放在「基本」页的
// 分路径后端下面；拒绝访问与直接输出内容的路径没有后端，不计入
export function contentHasBackends(s: { type: string; locations?: { deny?: string; action?: string }[] }): boolean {
  return s.type !== 'proxy' && siteHasLocations(s.type) && (s.locations ?? []).some((l) => !locationMode(l as Location))
}

// cleanSiteForSave 在保存前清理表单里隐藏、因而不再生效的设置（与后端保存时的处理一致），原地修改并返回站点：
// 关闭转发认证清空其设置；关闭认证或改为断开连接时清空按用户分流；后台登录免认证与信任已认证用户只对基本/网页认证生效；
// 信任后端认证标记只用于不自己认证的反向代理站点；身份请求头只保留填了请求头名、且当前认证方式能提供的字段
export function cleanSiteForSave(s: Site, forwardAuthOn: boolean): Site {
  // 断开连接站点没有分路径后端，切换过来时清空
  if (!siteHasLocations(s.type)) {
    s.locations = []
  }
  // 只提交当前处理方式用到的字段，切换前填写的后端、内容等不再生效
  s.locations = s.locations.map(cleanLocation)
  if (!forwardAuthOn) {
    s.forwardAuth = { url: '', loginUrl: '', loginFromLocation: false, copyHeaders: [] }
  }
  const before = siteAuthState(s, forwardAuthOn)
  if (s.type === 'close' || !before.localAuthOn) {
    s.userRoutes = []
  }
  if (!s.webAuth && !s.basicAuth) {
    s.adminPass = false
    s.trustAuthUsers = false
  }
  if (s.type !== 'proxy' || before.localAuthOn) {
    s.trustBackendAuth = false
  }
  // 清空分流后重新判断是否还有后端：非反向代理站点没有分流规则时身份信息无处可传
  const after = siteAuthState(s, forwardAuthOn)
  if (!after.hasBackends) {
    s.identityHeaders = []
  }
  s.identityHeaders = s.identityHeaders.filter((ih) => ih.header.trim() !== '' && (ih.field === 'user' || after.richIdentityOn))
  s.preFilter = cleanPreFilterForSave(s.preFilter)
  return s
}

// listenerAdvCount 为监听表单「高级设置」中与默认值不同的字段数，收起时提示，打开已有监听时据此自动展开
export function listenerAdvCount(l: Listener): number {
  return [
    l.network && l.network !== 'tcp',
    !!l.httpPort,
    !!(l.accessScheme || l.accessPort),
    l.tls && l.minTls && l.minTls !== '1.2',
    l.tls && !!l.plainHttp,
    l.tls && l.http3,
    l.tls && !!l.ech?.enable,
    l.acceptProxyProtocol,
    !!l.countryMode,
    l.autoFirewall,
    !!l.remark?.trim(),
  ].filter(Boolean).length
}

// siteBasicAdvCount 为站点「基本」页高级区（分路径后端）中已设置的项数
export function siteBasicAdvCount(s: Pick<Site, 'type' | 'locations'>): number {
  return siteHasLocations(s.type) ? (s.locations ?? []).length : 0
}

// siteSecurityAdvCount 为站点「认证与安全」页高级区中与默认值不同的项数：
// 优先拒绝名单、拒绝方式、后台登录免认证、信任已认证用户、信任后端认证标记、CORS。
// 只统计当前条件下会显示的项，与表单的显示条件一致
export function siteSecurityAdvCount(s: Site, forwardAuthOn: boolean): number {
  const { localAuthOn } = siteAuthState(s, forwardAuthOn)
  const ownAuth = s.webAuth || s.basicAuth
  return [
    (s.ipDenyList ?? []).length > 0,
    (s.ipDenySets ?? []).length > 0,
    s.denyClose,
    ownAuth && !!s.adminPass,
    ownAuth && !!s.trustAuthUsers,
    s.type === 'proxy' && !localAuthOn && !!s.trustBackendAuth,
    s.cors,
  ].filter(Boolean).length
}

// Translate 为调用方传入的翻译函数（vue-i18n 的 t），纯函数不直接依赖 i18n 实例
export type Translate = (key: string, named?: Record<string, unknown>) => string

// listenErrorText 把监听失败的常见系统错误换成本地化说明（端口被占用、没有权限、本机没有该地址），其他错误显示原文
export function listenErrorText(l: Pick<ListenerView, 'error' | 'port'>, t: Translate): string {
  const err = l.error ?? ''
  switch (listenErrorKind(err)) {
    case 'inUse':
      return t('web.errPortInUse', { port: l.port })
    case 'permission':
      return t('web.errPortPermission', { port: l.port })
    case 'addr':
      return t('web.errListenAddr')
  }
  return err
}

// forwardEntryText 说明自动识别出的访问端口来自哪条转发规则（协议分流或端口转发）
export function forwardEntryText(e: ForwardEntry, t: Translate): string {
  return t('web.accessAutoVia', { port: e.port, module: t(`nav.items.${e.kind}.title`), rule: e.rule })
}

// siteTypeText 为站点类型的显示名称，未知类型显示原值
export function siteTypeText(ty: string, t: Translate): string {
  const keys: Record<string, string> = { proxy: 'web.typeProxy', redirect: 'web.typeRedirect', static: 'web.typeStatic', panel: 'web.typePanel', text: 'web.typeText', close: 'web.typeClose' }
  return keys[ty] ? t(keys[ty]) : ty
}

// runningCacheSite 返回可查询运行中响应缓存的站点标识（default 或站点 key），查不到时返回空字符串：
// 所属监听未运行、站点已停用（停用的站点与默认站点都不进运行实例，接口会返回 404）或已保存的配置没开缓存。
// 按已保存的配置判断，编辑框里未保存的开关不算
export function runningCacheSite(owner: Pick<ListenerView, 'running' | 'default' | 'sites'> | undefined, id: string): string {
  if (!owner?.running || !id) {
    return ''
  }
  const saved = id === 'default' ? owner.default : owner.sites?.find((x) => x.key === id)
  if (!saved?.enable || !saved.cache?.enable) {
    return ''
  }
  return id
}

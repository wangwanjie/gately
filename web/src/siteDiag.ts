// 站点体检的类型与纯函数：状态排序、证据文案键与参数格式化、跳转目标解析、转发入口补充说明。
// 不依赖 Vue 组件，可被 node --test 直接加载；翻译函数只在函数内调用，切换语言后随之刷新。
import { t } from './i18n'
import { forwardedEntry, type ForwardEntry, type ForwardSource } from './siteUrl'

// DiagStatus 与后端 sitediag.Status 一致
export type DiagStatus = 'ok' | 'warn' | 'error' | 'info' | 'skip'

export interface DiagEvidence {
  code: string
  status: DiagStatus
  params?: Record<string, string>
}

// 跳转目标的种类，与后端 sitediag.Link* 一致
export type DiagLinkKind = 'cert' | 'certAdd' | 'listener' | 'site' | 'visitors'

export interface DiagLink {
  kind: DiagLinkKind
  query?: string
}

export interface DiagCheck {
  id: string
  status: DiagStatus
  evidence: DiagEvidence[]
  links?: DiagLink[]
  at: string
  durationMs: number
}

export interface DiagReport {
  listener: string
  site: string
  domain: string
  domains: string[]
  vantage: string
  trust: string[]
  external: { configured: boolean; evidence?: DiagEvidence[] }
  status: DiagStatus
  startedAt: string
  finishedAt: string
  checks: DiagCheck[]
}

// DiagListener 是体检需要的监听信息（用于判断只监听回环时有没有转发入口）
export interface DiagListener {
  key: string
  listenIp?: string
  port: number
  tls: boolean
}

// 检查项的展示顺序，与后端一致
export const CHECK_ORDER = ['dns', 'entry', 'cert', 'backend', 'auth', 'recent'] as const

// 本机视角提醒的原因代码顺序：local 总是第一条
export const TRUST_ORDER = ['local', 'ipWhitelist', 'knock', 'waf', 'authBypass'] as const

// statusRank 是状态的严重程度，数值越大越严重
export function statusRank(s: DiagStatus | string): number {
  switch (s) {
    case 'error':
      return 4
    case 'warn':
      return 3
    case 'ok':
      return 2
    case 'info':
      return 1
  }
  return 0
}

// worstStatus 返回一组状态中最严重的一个，空列表为 skip
export function worstStatus(list: (DiagStatus | string)[]): DiagStatus {
  let out: DiagStatus = 'skip'
  for (const s of list) {
    if (statusRank(s) > statusRank(out)) {
      out = s as DiagStatus
    }
  }
  return out
}

// sortByStatus 按严重程度从高到低排序，同级保持原顺序（不修改入参）
export function sortByStatus<T extends { status: DiagStatus | string }>(list: T[]): T[] {
  return list
    .map((item, i) => ({ item, i }))
    .sort((a, b) => statusRank(b.item.status) - statusRank(a.item.status) || a.i - b.i)
    .map((x) => x.item)
}

// statusIcon 返回状态对应的图标名（lucide），由组件映射成图标组件
export function statusIcon(s: DiagStatus | string): 'CircleCheck' | 'TriangleAlert' | 'CircleX' | 'Info' | 'CircleMinus' {
  switch (s) {
    case 'ok':
      return 'CircleCheck'
    case 'warn':
      return 'TriangleAlert'
    case 'error':
      return 'CircleX'
    case 'info':
      return 'Info'
  }
  return 'CircleMinus'
}

// statusColor 返回状态对应的 CSS 颜色
export function statusColor(s: DiagStatus | string): string {
  switch (s) {
    case 'ok':
      return 'var(--el-color-success)'
    case 'warn':
      return 'var(--el-color-warning)'
    case 'error':
      return 'var(--el-color-danger)'
    case 'info':
      return 'var(--el-color-primary)'
  }
  return 'var(--el-text-color-placeholder)'
}

// problemCounts 统计检查项中的异常与需留意数量
export function problemCounts(checks: DiagCheck[]): { error: number; warn: number } {
  let error = 0
  let warn = 0
  for (const c of checks) {
    if (c.status === 'error') {
      error++
    } else if (c.status === 'warn') {
      warn++
    }
  }
  return { error, warn }
}

// evidenceKey 返回证据文案的翻译键：entry.notRunning 带启动错误时使用单独的句式
export function evidenceKey(e: DiagEvidence): string {
  if (e.code === 'entry.notRunning' && e.params?.error) {
    return 'siteDiag.ev.entry.notRunningWhy'
  }
  return 'siteDiag.ev.' + e.code
}

const REASONS = ['timeout', 'canceled', 'refused', 'reset', 'unreachable', 'dns', 'tls', 'other']
const AUTH_KINDS = ['none', 'basic', 'web', 'forward']
const SITE_TYPES: Record<string, string> = {
  proxy: 'web.typeProxy',
  redirect: 'web.typeRedirect',
  static: 'web.typeStatic',
  panel: 'web.typePanel',
  text: 'web.typeText',
  close: 'web.typeClose',
}

// formatDateTime 把 RFC3339 时间按本地时区显示为日期与时间；无法解析时原样返回
export function formatDateTime(iso: string, locale?: string): string {
  const d = new Date(iso)
  if (!iso || Number.isNaN(d.getTime())) {
    return iso
  }
  return d.toLocaleString(locale, { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

// formatClock 只显示本地时间（时分秒）
export function formatClock(iso: string, locale?: string): string {
  const d = new Date(iso)
  if (!iso || Number.isNaN(d.getTime())) {
    return ''
  }
  return d.toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

// formatDuration 把毫秒数显示为 ms 或 s
export function formatDuration(ms: number): string {
  if (!(ms > 0)) {
    return '0 ms'
  }
  return ms >= 1000 ? `${(ms / 1000).toFixed(1)} s` : `${Math.round(ms)} ms`
}

// reportDuration 返回一次体检的总耗时（毫秒），时间无法解析时为 0
export function reportDuration(r: Pick<DiagReport, 'startedAt' | 'finishedAt'>): number {
  const a = Date.parse(r.startedAt)
  const b = Date.parse(r.finishedAt)
  if (Number.isNaN(a) || Number.isNaN(b) || b < a) {
    return 0
  }
  return b - a
}

// evidenceParams 把证据参数整理成翻译插值：代码类参数换成本地化文字，时间按本地时区显示，其余原样输出。
// error 与 message 后端已按请求语言翻译，原样保留。
export function evidenceParams(e: DiagEvidence, locale?: string): Record<string, string> {
  const out: Record<string, string> = { ...(e.params ?? {}) }
  if ('reason' in out) {
    const key = 'siteDiag.reason.' + (REASONS.includes(out.reason) ? out.reason : 'other')
    out.reason = t(key)
  }
  if ('kind' in out && AUTH_KINDS.includes(out.kind)) {
    const key = 'siteDiag.authKind.' + out.kind
    out.kind = t(key)
  }
  if ('type' in out) {
    out.type = SITE_TYPES[out.type] ? t(SITE_TYPES[out.type]) : out.type
  }
  for (const k of ['notAfter', 'notBefore']) {
    if (k in out) {
      out[k] = formatDateTime(out[k], locale)
    }
  }
  if (e.code === 'entry.accessOverride') {
    const same = t('siteDiag.sameAsListener')
    out.scheme = out.scheme || same
    out.port = out.port && out.port !== '0' ? out.port : same
  }
  // 后端地址的位置标记：分路径后端与备用后端，附在地址之后
  // 后端不可用时认证检查只带状态码或原因之一，另一个占位置空
  if (e.code === 'auth.backendFailed') {
    out.status = out.status ?? ''
    out.reason = out.reason ?? ''
  }
  if (e.code.startsWith('backend.') && 'url' in out) {
    const tags: string[] = []
    if (out.scope === 'location') {
      tags.push(t('siteDiag.scope.location'))
    }
    if (out.backup === '1') {
      tags.push(t('siteDiag.backupTag'))
    }
    out.tags = tags.length ? t('siteDiag.tags', { list: tags.join(' / ') }) : ''
  }
  return out
}

// checkKey、statusKey、forwardKindKey 返回检查项标题、状态与转发入口类型的翻译键（动态拼接的键集中在这里）
export function checkKey(id: string): string {
  return 'siteDiag.check.' + id
}
export function statusKey(s: string): string {
  return 'siteDiag.status.' + s
}
export function forwardKindKey(kind: string): string {
  return 'siteDiag.forwardKind.' + kind
}

// trustKey 返回本机视角提醒原因的翻译键
export function trustKey(code: string): string {
  return 'siteDiag.trust.' + code
}

// trustList 去重并按固定顺序排列提醒原因，未识别的代码丢弃；local 总是排在最前
export function trustList(codes: string[] | null | undefined): string[] {
  const set = new Set(codes ?? [])
  set.add('local')
  return (TRUST_ORDER as readonly string[]).filter((c) => set.has(c))
}

// DiagTarget 是跳转目标的解析结果：route 交给路由，listener 与 site 由页面打开编辑框
export type DiagTarget =
  | { kind: 'route'; to: { path: string; query: Record<string, string> } }
  | { kind: 'listener' }
  | { kind: 'site'; siteKey: string }

// resolveLink 解析一个跳转目标：
//   cert -> 证书页按域名筛选；certAdd -> 证书页新增表单预填域名；
//   listener -> 打开所属监听编辑框；site -> 打开站点编辑框（query 非空时为同监听下另一个站点的 key，空则为当前站点）；
//   visitors -> 访客审计页按站点筛选（query 为 监听/站点 或 - ，后者表示默认站点）
export function resolveLink(link: DiagLink, report: Pick<DiagReport, 'site'>): DiagTarget | null {
  const q = link.query ?? ''
  switch (link.kind) {
    case 'cert':
      return { kind: 'route', to: { path: '/ssl', query: q ? { q } : {} } }
    case 'certAdd':
      return { kind: 'route', to: { path: '/ssl', query: q ? { add: q } : {} } }
    case 'listener':
      return { kind: 'listener' }
    case 'site':
      return { kind: 'site', siteKey: q || report.site }
    case 'visitors':
      return { kind: 'route', to: { path: '/web/visitors', query: q ? { site: q } : {} } }
  }
  return null
}

// linkLabelKey 返回跳转按钮文案的翻译键；site 指向另一个站点时用单独文案
export function linkLabelKey(link: DiagLink, report: Pick<DiagReport, 'site'>): string {
  if (link.kind === 'site' && link.query && link.query !== report.site) {
    return 'siteDiag.link.otherSite'
  }
  return 'siteDiag.link.' + link.kind
}

// withForwardNote 在入口检查出现 entry.loopbackOnly（监听只对本机开放）时，用端口转发与协议分流规则判断外网入口，
// 找到时在该条证据之后补一条说明；没有 loopbackOnly 或没有找到入口时原样返回
export function withForwardNote(evidence: DiagEvidence[], listener: DiagListener, domain: string, sources: ForwardSource[]): DiagEvidence[] {
  const i = evidence.findIndex((e) => e.code === 'entry.loopbackOnly')
  if (i < 0) {
    return evidence
  }
  const entry: ForwardEntry | null = forwardedEntry(listener, domain, sources)
  if (!entry) {
    return evidence
  }
  const note: DiagEvidence = {
    code: 'entry.forwardedVia',
    status: 'info',
    params: { kind: t(forwardKindKey(entry.kind)), rule: entry.rule, port: String(entry.port) },
  }
  return [...evidence.slice(0, i + 1), note, ...evidence.slice(i + 1)]
}

// isLoopbackOnly 判断入口检查里是否出现只监听回环的提示（组件据此决定是否需要读取转发规则）
export function isLoopbackOnly(checks: DiagCheck[]): boolean {
  return checks.some((c) => c.id === 'entry' && c.evidence.some((e) => e.code === 'entry.loopbackOnly'))
}

// 日志查看器的筛选状态与查询参数：纯函数，便于单元测试；组件只负责绑定与触发查询。
//
// 状态分层（见 docs/LOGS-HANDOFF.md B3）：
//   - 模块 ID：由查看器的 url 决定，切换模块时重建查看器；
//   - 入口约束（scope）：从站点、对象入口带入的站点、监听器、来源等，「重置筛选」保留，需明确移除；
//   - 用户筛选（filters）：级别、关键词、IP、时间等，「重置筛选」清除；
//   - 显示偏好（隐藏后台请求等）：存在浏览器里，不随重置清除；
//   - 临时边界（boundary）：「从现在看」建立，只影响本次视图。

// 时间范围：相对范围在每次查询时按当前时间计算
export const RANGES = ['all', '15m', '1h', '6h', '24h', '7d', 'custom'] as const
export type Range = (typeof RANGES)[number]
export const RANGE_MS: Record<string, number> = { '15m': 15 * 60e3, '1h': 3600e3, '6h': 6 * 3600e3, '24h': 24 * 3600e3, '7d': 7 * 24 * 3600e3 }

export interface LogFilters {
  level: string
  source: string
  q: string
  exclude: string
  ip: string
  host: string
  site: string
  listener: string
  listenerLabel: string
  status: string
  range: Range
  custom: [Date, Date] | null
  // 对象条件（入口约束）：objKey 为对象的稳定 ID，objName 为名称（旧日志按名称关联），objText 为 '1' 时消息中出现名称也算
  objKey: string
  objName: string
  objText: string
  // 关联 ID（同一请求或同一次执行）与规则 ID，精确匹配
  rid: string
  rule: string
  // 最小耗时（毫秒），筛选慢请求
  minDur: string
  // 结构化字段精确匹配，每项为 key:value（如 req.x-client-id:abc），最多 8 项
  fields: string[]
}

// ModuleKinds 描述模块日志带有哪些结构化字段：host 域名、status 状态码、access 访问日志（显示隐藏开关）
export interface ModuleKinds {
  host?: boolean
  status?: boolean
  access?: boolean
}

// 带结构化字段的模块显示对应的过滤项；IP 对所有日志都可用（没有字段时从消息中识别地址）
export const MODULE_KINDS: Record<string, ModuleKinds> = {
  webservice: { host: true, status: true, access: true },
  waf: { host: true },
}

export function kindsOf(moduleId: string): ModuleKinds {
  return MODULE_KINDS[moduleId] ?? {}
}

// moduleIdOf 从日志接口地址取模块 ID：/api/<模块>/logs；系统日志 /api/logs 返回空串
export function moduleIdOf(url: string): string {
  return url.match(/^\/api\/([^/]+)\/logs$/)?.[1] ?? ''
}

export function emptyFilters(): LogFilters {
  return {
    level: 'all',
    source: '',
    q: '',
    exclude: '',
    ip: '',
    host: '',
    site: '',
    listener: '',
    listenerLabel: '',
    status: '',
    range: 'all',
    custom: null,
    objKey: '',
    objName: '',
    objText: '',
    rid: '',
    rule: '',
    minDur: '',
    fields: [],
  }
}

export interface QueryOptions {
  kinds: ModuleKinds
  hide?: { banned: boolean; admin: boolean }
  // 「从现在看」的序号边界；0 或缺省表示不限
  after?: number
  // 序号边界失效（服务重启）后改按服务端时间：只看该时间之后的日志
  afterTime?: string
  // 当前时间（毫秒），相对时间范围据此计算，测试时可固定
  now?: number
}

// rangeActive 判断时间范围是否生效：自定义范围清空了日期时不发出时间条件
export function rangeActive(f: Pick<LogFilters, 'range' | 'custom'>): boolean {
  return f.range === 'custom' ? !!f.custom?.[0] : f.range !== 'all'
}

// filterQuery 把过滤条件拼成查询参数（不含 since/before/limit），以 & 开头，没有条件时为空串
export function filterQuery(f: LogFilters, opt: QueryOptions): string {
  const q = new URLSearchParams()
  if (f.level !== 'all') {
    q.set('level', f.level)
  }
  const add = (k: string, v: string) => {
    if (v.trim()) {
      q.set(k, v.trim())
    }
  }
  add('source', f.source)
  add('q', f.q)
  add('exclude', f.exclude)
  add('ip', f.ip)
  if (opt.kinds.host) {
    add('host', f.host)
  }
  if (opt.kinds.status) {
    add('status', f.status)
    add('minDur', f.minDur)
  }
  add('objKey', f.objKey)
  add('objName', f.objName)
  if (f.objText && (f.objKey || f.objName)) {
    q.set('objText', '1')
  }
  add('rid', f.rid)
  add('rule', f.rule)
  for (const fv of f.fields) {
    if (fv.trim()) {
      q.append('field', fv.trim())
    }
  }
  if (opt.kinds.access) {
    add('site', f.site)
    add('listener', f.listener)
    if (opt.hide?.banned) {
      q.set('hideBanned', '1')
    }
    if (opt.hide?.admin) {
      q.set('hideAdmin', '1')
    }
  }
  let from = ''
  if (f.range === 'custom') {
    if (f.custom) {
      from = f.custom[0].toISOString()
      q.set('to', f.custom[1].toISOString())
    }
  } else if (f.range !== 'all') {
    from = new Date((opt.now ?? Date.now()) - RANGE_MS[f.range]).toISOString()
  }
  // 时间边界取较晚的一个：既不早于用户选的范围，也不早于「从现在看」的时间
  if (opt.afterTime && (!from || opt.afterTime > from)) {
    from = opt.afterTime
  }
  if (from) {
    q.set('from', from)
  }
  if (opt.after && opt.after > 0) {
    q.set('after', String(opt.after))
  }
  const s = q.toString()
  return s ? `&${s}` : ''
}

// advancedCount 返回「更多筛选」里已填写的条件数量；手机上级别、来源与「不包含」也收在里面
export function advancedCount(f: LogFilters, kinds: ModuleKinds, mobile: boolean): number {
  return [
    f.ip,
    kinds.host && f.host,
    kinds.status && f.status,
    rangeActive(f),
    mobile && f.level !== 'all',
    mobile && f.source,
    mobile && f.exclude.trim(),
  ].filter(Boolean).length
}

// filtersActive 判断用户是否设置了任何筛选条件（入口约束也算，空结果时据此显示「没有符合条件的日志」）
export function filtersActive(f: LogFilters, kinds: ModuleKinds): boolean {
  return (
    f.level !== 'all' ||
    !!f.source ||
    !!f.q.trim() ||
    !!f.exclude.trim() ||
    !!f.ip.trim() ||
    (!!kinds.host && !!f.host.trim()) ||
    (!!kinds.status && !!f.status.trim()) ||
    (!!kinds.access && (!!f.site || !!f.listener)) ||
    !!f.objKey ||
    !!f.objName ||
    !!f.rid ||
    !!f.rule ||
    f.fields.length > 0 ||
    (!!kinds.status && !!f.minDur) ||
    rangeActive(f)
  )
}

// ScopeKeys 为入口约束可能包含的条件：重置筛选时保留，需要用户明确移除
export type ScopeKey = 'site' | 'listener' | 'source' | 'host' | 'ip'

// resetFilters 清除用户筛选，保留入口约束（scope 中列出的条件保持入口带入的值）
export function resetFilters(scope: Partial<LogFilters>): LogFilters {
  const out = emptyFilters()
  for (const k of SCOPE_KEYS) {
    const v = scope[k]
    if (typeof v === 'string' && v) {
      out[k] = v
    }
  }
  return out
}

// 入口约束可能包含的条件
export const SCOPE_KEYS = ['site', 'listener', 'listenerLabel', 'source', 'host', 'ip', 'objKey', 'objName', 'objText', 'rid', 'rule', 'status'] as const

// 切换模块时可以带过去的公共条件；其余条件只适用于特定模块
export const COMMON_KEYS = ['level', 'q', 'exclude', 'ip', 'range', 'custom', 'fields'] as const

// 字段条件最多 8 项，与后端 field 参数的上限一致
export const FIELDS_MAX = 8

// addFieldCond 按结构化字段的值精确筛选：同一字段只保留最后选的值，已满时去掉最早的一项
export function addFieldCond(f: LogFilters, key: string, value: string): void {
  const rest = f.fields.filter((x) => !x.startsWith(`${key}:`))
  f.fields = [...rest, `${key}:${value}`].slice(-FIELDS_MAX)
}

// 附加请求头字段（req.<头名>）只出现在 Web 服务的日志里
const REQ_PREFIX = 'req.'

export interface CarryResult {
  filters: LogFilters
  // 没有带到新模块的条件（新模块不支持或属于原模块的对象），界面上提示用户
  dropped: string[]
}

// carryFilters 切换模块时保留兼容的公共条件（时间、关键词、IP、级别等），
// 新模块不支持的条件（状态码、域名、站点、监听器、来源）移除并列出，界面提示「已移除不适用的条件」
export function carryFilters(prev: LogFilters, next: ModuleKinds): CarryResult {
  const out = emptyFilters()
  for (const k of COMMON_KEYS) {
    ;(out as unknown as Record<string, unknown>)[k] = prev[k]
  }
  const dropped: string[] = []
  if (prev.host.trim()) {
    if (next.host) {
      out.host = prev.host
    } else {
      dropped.push('host')
    }
  }
  if (prev.status.trim()) {
    if (next.status) {
      out.status = prev.status
    } else {
      dropped.push('status')
    }
  }
  if (prev.site) {
    if (next.access) {
      out.site = prev.site
    } else {
      dropped.push('site')
    }
  }
  if (prev.listener) {
    if (next.access) {
      out.listener = prev.listener
      out.listenerLabel = prev.listenerLabel
    } else {
      dropped.push('listener')
    }
  }
  // 附加请求头只有 Web 服务的日志才有，带到其他模块只会得到空结果
  if (!next.access) {
    out.fields = prev.fields.filter((x) => !x.startsWith(REQ_PREFIX))
    dropped.push(...prev.fields.filter((x) => x.startsWith(REQ_PREFIX)).map((x) => x.split(':', 1)[0]!))
  }
  // 来源标签属于原模块的对象（规则名、监听器名），换了模块就没有意义
  if (prev.source) {
    dropped.push('source')
  }
  return { filters: out, dropped }
}

// FilterChip 为应用后显示在结果上方、可单独移除的条件摘要
export interface FilterChip {
  key: keyof LogFilters | 'range' | `field:${string}`
  value: string
}

// filterChips 列出已生效的用户条件，供摘要显示与逐项移除（入口约束另有标签，不在此列）
export function filterChips(f: LogFilters, kinds: ModuleKinds, scope: Partial<LogFilters> = {}): FilterChip[] {
  const out: FilterChip[] = []
  if (f.level !== 'all') {
    out.push({ key: 'level', value: f.level })
  }
  if (f.source && f.source !== scope.source) {
    out.push({ key: 'source', value: f.source })
  }
  if (f.q.trim()) {
    out.push({ key: 'q', value: f.q.trim() })
  }
  if (f.exclude.trim()) {
    out.push({ key: 'exclude', value: f.exclude.trim() })
  }
  if (f.ip.trim() && f.ip !== scope.ip) {
    out.push({ key: 'ip', value: f.ip.trim() })
  }
  if (kinds.host && f.host.trim() && f.host !== scope.host) {
    out.push({ key: 'host', value: f.host.trim() })
  }
  if (kinds.status && f.status.trim() && f.status !== scope.status) {
    out.push({ key: 'status', value: f.status.trim() })
  }
  if (kinds.status && f.minDur.trim()) {
    out.push({ key: 'minDur', value: f.minDur.trim() })
  }
  if (f.rule.trim() && f.rule !== scope.rule) {
    out.push({ key: 'rule', value: f.rule.trim() })
  }
  for (const fv of f.fields) {
    const s = fv.trim()
    if (s) {
      out.push({ key: `field:${s}`, value: s })
    }
  }
  if (rangeActive(f)) {
    out.push({ key: 'range', value: f.range })
  }
  return out
}

// clearChip 移除一项条件
export function clearChip(f: LogFilters, key: FilterChip['key']): void {
  if (key.startsWith('field:')) {
    const target = key.slice('field:'.length)
    f.fields = f.fields.filter((x) => x.trim() !== target)
    return
  }
  if (key === 'range') {
    f.range = 'all'
    f.custom = null
  } else if (key === 'level') {
    f.level = 'all'
  } else if (key === 'listener') {
    f.listener = ''
    f.listenerLabel = ''
  } else if (key === 'objKey' || key === 'objName') {
    f.objKey = ''
    f.objName = ''
    f.objText = ''
  } else if (key === 'fields') {
    f.fields = []
  } else if (key !== 'custom') {
    ;(f as unknown as Record<string, string>)[key] = ''
  }
}

// isPastFixedRange 判断是否为已经结束的固定时间范围：结束时间早于现在，不会再有新日志，停止实时轮询
export function isPastFixedRange(f: Pick<LogFilters, 'range' | 'custom'>, now = Date.now()): boolean {
  return f.range === 'custom' && !!f.custom?.[1] && f.custom[1].getTime() < now
}

// rangeStart 返回相对时间范围当前的起点（毫秒），用于持续移出已过期的记录；其他范围返回 0
export function rangeStart(f: Pick<LogFilters, 'range'>, now = Date.now()): number {
  return f.range !== 'all' && f.range !== 'custom' ? now - RANGE_MS[f.range] : 0
}

// LogApply 为从外部（切换模块、常用查询、查询链接）套用到查看器的筛选条件；token 变化时生效。
// all 为 true 时整体替换用户筛选（入口约束保留），否则只替换公共条件
export interface LogApply {
  token: number
  filters: Partial<LogFilters>
  all: boolean
}

// applyFilters 把外部条件套用到当前筛选条件上，返回是否有变化
export function applyFilters(cur: LogFilters, a: LogApply, scope: Partial<LogFilters>): boolean {
  const next: LogFilters = a.all ? { ...resetFilters(scope), ...a.filters, ...pickScope(scope) } : { ...cur }
  if (!a.all) {
    for (const k of COMMON_KEYS) {
      ;(next as unknown as Record<string, unknown>)[k] = a.filters[k] ?? emptyFilters()[k]
    }
  }
  let changed = false
  for (const k of Object.keys(next) as (keyof LogFilters)[]) {
    if (!sameValue(cur[k], next[k])) {
      ;(cur as unknown as Record<string, unknown>)[k] = next[k]
      changed = true
    }
  }
  return changed
}

function pickScope(scope: Partial<LogFilters>): Partial<LogFilters> {
  const out: Partial<LogFilters> = {}
  for (const k of SCOPE_KEYS) {
    if (scope[k]) {
      out[k] = scope[k] as string
    }
  }
  return out
}

function sameValue(a: unknown, b: unknown): boolean {
  if (Array.isArray(a) && Array.isArray(b)) {
    return a.length === b.length && a.every((x, i) => (x instanceof Date && b[i] instanceof Date ? x.getTime() === b[i].getTime() : x === b[i]))
  }
  return a === b
}

// scopeQuery 只含对象范围（站点、监听器、来源）的查询参数：详情前后文默认放宽关键词与级别，但保留对象范围
export function scopeQuery(f: LogFilters, kinds: ModuleKinds): string {
  const q = new URLSearchParams()
  if (f.source.trim()) {
    q.set('source', f.source.trim())
  }
  if (kinds.access) {
    if (f.site) {
      q.set('site', f.site)
    }
    if (f.listener) {
      q.set('listener', f.listener)
    }
  }
  const s = q.toString()
  return s ? `&${s}` : ''
}

// LogMoreItem 为页面追加到查看器「更多」菜单里的操作（例如手机上的日志设置）
export interface LogMoreItem {
  key: string
  label: string
  icon?: unknown
  run: () => void
}

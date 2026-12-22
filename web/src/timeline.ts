// 故障时间线的纯函数：按实例时区格式化与分组、对象显示名、动作文案键名、筛选条件与查询参数互转。
// 不依赖 Vue，便于单元测试。

// TimelineObject 为条目关联的配置对象；id 是稳定路径（如 listeners/lk1/sites/s2）
export interface TimelineObject {
  module: string
  id: string
  kind: string
  name: string
  parent: string
  duplicate?: boolean
  deleted?: boolean
}

export interface TimelineEntry {
  time: string
  kind: string
  level: string
  module: string
  object?: TimelineObject
  action: string
  fields?: string[]
  more?: number
  title?: string
  message?: string
  actor?: string
  ip?: string
  data?: Record<string, string>
  dropped?: number
  source?: string
  nameMatched?: boolean
}

// TimelineLogScope 说明时间线里运行日志部分的取数范围：查询了哪些模块、最低级别、每个模块的上限与是否达到上限
export interface TimelineLogScope {
  modules: string[]
  minLevel: string
  perModule: number
  capped: boolean
  found: number
}

export interface TimelineResult {
  entries: TimelineEntry[]
  timezone: string
  offset: string
  truncated: boolean
  from?: string
  to?: string
  logs?: TimelineLogScope
}

// 运行日志的最低级别：默认只取警告及以上，信息、调试需显式选择
export const LOG_LEVELS = ['warn', 'info', 'debug'] as const

export const KINDS = ['change', 'event', 'audit', 'log', 'uptime'] as const
export const LEVELS = ['info', 'warn', 'error'] as const
export const RANGES = ['1h', '24h', '7d', '30d', 'custom'] as const
export type RangeKey = (typeof RANGES)[number]

// isValidZone 判断是否为 Intl 可识别的 IANA 时区名
export function isValidZone(timezone: string): boolean {
  if (!timezone) {
    return false
  }
  try {
    new Intl.DateTimeFormat('en', { timeZone: timezone })
    return true
  } catch {
    return false
  }
}

// parseOffset 把 "+08:00" / "-0330" / "Z" 换算成分钟数，无法识别时返回 0
export function parseOffset(offset: string): number {
  const s = (offset ?? '').trim()
  if (s === '' || s === 'Z' || s === 'z') {
    return 0
  }
  const m = s.match(/^([+-])(\d{1,2}):?(\d{2})?$/)
  if (!m) {
    return 0
  }
  const minutes = Number(m[2]) * 60 + Number(m[3] ?? 0)
  return m[1] === '-' ? -minutes : minutes
}

// toMillis 接受 ISO 字符串或毫秒数，无法解析时返回 NaN
function toMillis(v: string | number): number {
  return typeof v === 'number' ? v : new Date(v).getTime()
}

// formatInZone 按实例时区格式化时间：timezone 是合法的 IANA 名时直接使用，
// 否则（如 "Local" 等无法识别的值）按 offset 手动换算，不使用浏览器时区。
export function formatInZone(iso: string | number, timezone: string, offset: string, locale: string, opts?: Intl.DateTimeFormatOptions): string {
  const ms = toMillis(iso)
  if (Number.isNaN(ms)) {
    return ''
  }
  const base: Intl.DateTimeFormatOptions = opts ?? { dateStyle: 'medium', timeStyle: 'medium' }
  const make = (loc: string, tz: string, shift: number) => new Intl.DateTimeFormat(loc, { ...base, timeZone: tz }).format(new Date(ms + shift))
  const valid = isValidZone(timezone)
  const tz = valid ? timezone : 'UTC'
  const shift = valid ? 0 : parseOffset(offset) * 60000
  try {
    return make(locale, tz, shift)
  } catch {
    return make('en', tz, shift)
  }
}

// zoneParts 返回实例时区下的日期（YYYY-MM-DD）与时间（HH:mm:ss），用于分组与行内时间
export function zoneParts(iso: string | number, timezone: string, offset: string): { day: string; time: string } {
  const ms = toMillis(iso)
  if (Number.isNaN(ms)) {
    return { day: '', time: '' }
  }
  const valid = isValidZone(timezone)
  const shift = valid ? 0 : parseOffset(offset) * 60000
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone: valid ? timezone : 'UTC',
    hourCycle: 'h23',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  }).formatToParts(new Date(ms + shift))
  const get = (type: string) => parts.find((p) => p.type === type)?.value ?? ''
  return {
    day: `${get('year')}-${get('month')}-${get('day')}`,
    time: `${get('hour')}:${get('minute')}:${get('second')}`,
  }
}

// formatDayHeader 把 YYYY-MM-DD 格式化成日期头（星期与日期），该日期本身已是实例时区下的日历日，故以 UTC 渲染
export function formatDayHeader(day: string, locale: string): string {
  const m = day.match(/^(\d{4})-(\d{2})-(\d{2})$/)
  if (!m) {
    return day
  }
  const d = new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3])))
  const opts: Intl.DateTimeFormatOptions = { dateStyle: 'full', timeZone: 'UTC' }
  try {
    return new Intl.DateTimeFormat(locale, opts).format(d)
  } catch {
    return new Intl.DateTimeFormat('en', opts).format(d)
  }
}

export interface DayGroup<T> {
  day: string
  items: T[]
}

// groupByDay 按实例时区的日期分组，保持条目原有顺序与分组首次出现的顺序
export function groupByDay<T extends { time: string }>(entries: T[], timezone: string, offset: string): DayGroup<T>[] {
  const groups: DayGroup<T>[] = []
  const index = new Map<string, DayGroup<T>>()
  for (const e of entries) {
    const day = zoneParts(e.time, timezone, offset).day
    let g = index.get(day)
    if (!g) {
      g = { day, items: [] }
      index.set(day, g)
      groups.push(g)
    }
    g.items.push(e)
  }
  return groups
}

// objectDisplayName 返回对象的显示名：同名对象附上级名称与 ID 以便区分，名称为空时用 ID
export function objectDisplayName(obj: Pick<TimelineObject, 'id' | 'name' | 'parent'> | undefined, duplicate = false): string {
  if (!obj) {
    return ''
  }
  const name = obj.name || obj.id
  if (!duplicate) {
    return name
  }
  return [name, obj.parent, obj.id].filter((s, i) => s && (i === 0 || s !== name)).join(' · ')
}

// 变更动作与不可用性动作的文案键名（静态写出，便于 check-i18n 识别）
const ACTION_KEYS: Record<string, Record<string, string>> = {
  change: {
    create: 'timeline.actions.create',
    update: 'timeline.actions.update',
    delete: 'timeline.actions.delete',
    enable: 'timeline.actions.enable',
    disable: 'timeline.actions.disable',
    'remove-config': 'timeline.actions.removeConfig',
  },
  uptime: {
    down: 'timeline.actions.down',
    up: 'timeline.actions.up',
  },
}

// actionKey 返回动作对应的文案键名；事件、审计、日志的文案由后端给出，没有对应键时返回空串
export function actionKey(kind: string, action: string): string {
  return ACTION_KEYS[kind]?.[action] ?? ''
}

export type Tone = 'error' | 'warn' | 'info' | 'change' | 'ok'

// entryTone 决定条目的颜色：恢复为绿，故障与错误级别为红，警告为橙，配置变更为蓝，其余为灰
export function entryTone(e: Pick<TimelineEntry, 'kind' | 'level' | 'action'>): Tone {
  if (e.kind === 'uptime') {
    return e.action === 'up' ? 'ok' : 'error'
  }
  if (e.level === 'error') {
    return 'error'
  }
  if (e.level === 'warn') {
    return 'warn'
  }
  return e.kind === 'change' ? 'change' : 'info'
}

export interface TimelineFilters {
  module: string
  object: string
  range: RangeKey
  // 自定义范围的起止毫秒时间戳
  customFrom: number
  customTo: number
  kinds: string[]
  level: string
  // 运行日志的最低级别，默认 warn
  logLevel: string
  q: string
}

export function defaultFilters(): TimelineFilters {
  return { module: '', object: '', range: '24h', customFrom: 0, customTo: 0, kinds: [], level: 'info', logLevel: 'warn', q: '' }
}

const RANGE_MS: Record<string, number> = { '1h': 3600e3, '24h': 24 * 3600e3, '7d': 7 * 24 * 3600e3, '30d': 30 * 24 * 3600e3 }

// buildApiQuery 生成 /api/logs/timeline 的查询串
export function buildApiQuery(f: TimelineFilters, now: number, limit = 200): string {
  const qs = new URLSearchParams()
  if (f.module) {
    qs.set('module', f.module)
  }
  if (f.object) {
    qs.set('object', f.object)
  }
  if (f.range === 'custom') {
    if (f.customFrom > 0) {
      qs.set('from', String(f.customFrom))
    }
    if (f.customTo > 0) {
      qs.set('to', String(f.customTo))
    }
  } else {
    qs.set('from', String(now - (RANGE_MS[f.range] ?? RANGE_MS['24h'])))
    qs.set('to', String(now))
  }
  if (f.kinds.length > 0 && f.kinds.length < KINDS.length) {
    qs.set('kinds', f.kinds.join(','))
  }
  if (f.level && f.level !== 'info') {
    qs.set('level', f.level)
  }
  if (f.logLevel && f.logLevel !== 'warn' && wantsLogs(f)) {
    qs.set('logLevel', f.logLevel)
  }
  if (f.q.trim()) {
    qs.set('q', f.q.trim())
  }
  qs.set('limit', String(limit))
  return qs.toString()
}

// filtersToRoute 把筛选条件写成页面地址的查询参数，只保留与默认值不同的项
export function filtersToRoute(f: TimelineFilters): Record<string, string> {
  const out: Record<string, string> = {}
  if (f.module) {
    out.module = f.module
  }
  if (f.object) {
    out.object = f.object
  }
  if (f.range === 'custom') {
    // 自定义范围选完起止时间才写入地址
    if (f.customFrom > 0 && f.customTo > 0) {
      out.range = 'custom'
      out.from = String(f.customFrom)
      out.to = String(f.customTo)
    }
  } else if (f.range !== '24h') {
    out.range = f.range
  }
  if (f.kinds.length > 0 && f.kinds.length < KINDS.length) {
    out.kinds = f.kinds.join(',')
  }
  if (f.level && f.level !== 'info') {
    out.level = f.level
  }
  if (f.logLevel && f.logLevel !== 'warn') {
    out.logLevel = f.logLevel
  }
  if (f.q.trim()) {
    out.q = f.q.trim()
  }
  return out
}

// wantsLogs 判断当前类别是否包含运行日志（未选类别表示全部）
export function wantsLogs(f: Pick<TimelineFilters, 'kinds'>): boolean {
  return f.kinds.length === 0 || f.kinds.includes('log')
}

function first(v: unknown): string {
  const s = Array.isArray(v) ? v[0] : v
  return typeof s === 'string' ? s : ''
}

// filtersFromRoute 从页面地址的查询参数还原筛选条件，非法取值回退到默认值
export function filtersFromRoute(query: Record<string, unknown>): TimelineFilters {
  const f = defaultFilters()
  f.module = first(query.module)
  f.object = first(query.object)
  const range = first(query.range)
  if ((RANGES as readonly string[]).includes(range)) {
    f.range = range as RangeKey
  }
  const from = Number(first(query.from))
  const to = Number(first(query.to))
  if (f.range === 'custom') {
    if (from > 0 && to > 0) {
      f.customFrom = from
      f.customTo = to
    } else {
      f.range = '24h'
    }
  }
  f.kinds = first(query.kinds)
    .split(',')
    .filter((k) => (KINDS as readonly string[]).includes(k))
  const level = first(query.level)
  if ((LEVELS as readonly string[]).includes(level)) {
    f.level = level
  }
  const logLevel = first(query.logLevel)
  if ((LOG_LEVELS as readonly string[]).includes(logLevel)) {
    f.logLevel = logLevel
  }
  f.q = first(query.q)
  return f
}

// 日志常用查询与查询链接：纯函数，便于单元测试。
//
// 隐私约束（docs/LOGS-HANDOFF.md B6）：
//   - 默认只保存「安全偏好」：模块、级别、时间范围、状态码；
//   - 关键词、排除词、IP、域名、站点、监听器、来源等可能含个人信息的条件，只在用户明确勾选「保存完整条件」时保存；
//   - 按账户隔离（存储键带用户名），浏览器存储本身按实例来源隔离；
//   - 查询链接只带白名单字段（模块、级别、时间范围、状态码），不带任何自由文本。
import { FIELDS_MAX, RANGES, emptyFilters, type LogFilters, type Range } from './logFilters.ts'

// 安全字段：可以写进链接、默认保存
export const SAFE_KEYS = ['level', 'range', 'status'] as const
// 完整条件额外保存的字段
export const FULL_KEYS = ['q', 'exclude', 'ip', 'host', 'site', 'listener', 'listenerLabel', 'source'] as const

// 查看器的级别选项；链接里的 debug（调试及以上）等同全部，还原时归为 all，筛选标签不会显示成「信息及以上」
const LEVELS = ['all', 'info', 'warn', 'error']
// 状态码条件只允许数字、x、逗号、连字符与空格，链接里不会混进其他内容
const STATUS_RE = /^[0-9xX,\- ]{1,40}$/

export interface SavedQuery {
  id: string
  name: string
  module: string
  // 保存的条件；full 为 false 时只有安全字段
  filters: Partial<Record<string, string>>
  full: boolean
  created: number
}

export const SAVED_MAX = 30

// savedKey 返回常用查询的存储键：按账户隔离；未知用户（会话信息未取到）不保存
export function savedKey(user: string): string {
  return user ? `gately.logs.saved.${user}` : ''
}

// pickFilters 取出要保存的条件：安全字段总是保存，完整条件只在 full 时保存；空值不保存
export function pickFilters(f: LogFilters, full: boolean): Partial<Record<string, string>> {
  const out: Partial<Record<string, string>> = {}
  if (f.level !== 'all') {
    out.level = f.level
  }
  if (f.range !== 'all' && f.range !== 'custom') {
    out.range = f.range
  }
  if (f.status.trim() && STATUS_RE.test(f.status.trim())) {
    out.status = f.status.trim()
  }
  if (full) {
    for (const k of FULL_KEYS) {
      const v = f[k]
      if (typeof v === 'string' && v.trim()) {
        out[k] = v.trim().slice(0, 500)
      }
    }
    // 字段条件是列表，值里可能含任意分隔符，按 JSON 保存
    if (f.fields.length) {
      out.fields = JSON.stringify(f.fields)
    }
  }
  return out
}

// applySaved 把保存的条件还原为完整的筛选条件（未保存的字段为默认值），丢弃无效值
export function applySaved(saved: Partial<Record<string, string>>): LogFilters {
  const f = emptyFilters()
  if (saved.level === 'debug') {
    f.level = 'all'
  } else if (saved.level && LEVELS.includes(saved.level)) {
    f.level = saved.level
  }
  if (saved.range && (RANGES as readonly string[]).includes(saved.range) && saved.range !== 'custom') {
    f.range = saved.range as Range
  }
  if (saved.status && STATUS_RE.test(saved.status)) {
    f.status = saved.status
  }
  for (const k of FULL_KEYS) {
    const v = saved[k]
    if (typeof v === 'string') {
      f[k] = v.slice(0, 500)
    }
  }
  f.fields = parseFields(saved.fields)
  return f
}

// parseFields 还原保存的字段条件，格式不对的项丢弃
function parseFields(raw: string | undefined): string[] {
  try {
    const v: unknown = JSON.parse(raw || '[]')
    return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string' && x.indexOf(':') > 0).slice(0, FIELDS_MAX) : []
  } catch {
    return []
  }
}

type Store = Pick<Storage, 'getItem' | 'setItem'>

// loadSaved 读取常用查询；内容损坏或结构不对的条目丢弃
export function loadSaved(store: Store | undefined, user: string): SavedQuery[] {
  const key = savedKey(user)
  if (!key) {
    return []
  }
  try {
    const v = JSON.parse(store?.getItem(key) ?? '[]')
    if (!Array.isArray(v)) {
      return []
    }
    return v
      .filter((x) => x && typeof x.id === 'string' && typeof x.name === 'string' && typeof x.module === 'string' && x.filters && typeof x.filters === 'object')
      .slice(0, SAVED_MAX)
      .map((x) => ({ id: x.id, name: x.name.slice(0, 80), module: x.module, filters: x.filters, full: !!x.full, created: Number(x.created) || 0 }))
  } catch {
    return []
  }
}

export function storeSaved(store: Store | undefined, user: string, list: SavedQuery[]): boolean {
  const key = savedKey(user)
  if (!key) {
    return false
  }
  try {
    store?.setItem(key, JSON.stringify(list.slice(0, SAVED_MAX)))
    return true
  } catch {
    return false
  }
}

// addSaved 新增一条常用查询（同名覆盖），最新的在前
export function addSaved(list: SavedQuery[], q: SavedQuery): SavedQuery[] {
  return [q, ...list.filter((x) => x.name !== q.name)].slice(0, SAVED_MAX)
}

// shareQuery 生成查询链接的参数：只含模块与白名单字段，不含任何自由文本
export function shareQuery(module: string, f: LogFilters): Record<string, string> {
  const out: Record<string, string> = {}
  if (module && module !== 'system') {
    out.source = module
  }
  const safe = pickFilters(f, false)
  for (const k of SAFE_KEYS) {
    if (safe[k]) {
      out[k] = safe[k]!
    }
  }
  return out
}

// parseShared 从地址栏参数取出允许的条件（其余参数忽略）；没有任何条件时返回 null
export function parseShared(query: Record<string, unknown>): Partial<LogFilters> | null {
  const raw: Partial<Record<string, string>> = {}
  for (const k of SAFE_KEYS) {
    const v = query[k]
    if (typeof v === 'string' && v) {
      raw[k] = v
    }
  }
  if (!Object.keys(raw).length) {
    return null
  }
  const f = applySaved(raw)
  const out: Partial<LogFilters> = {}
  if (f.level !== 'all') {
    out.level = f.level
  }
  if (f.range !== 'all') {
    out.range = f.range
  }
  if (f.status) {
    out.status = f.status
  }
  return Object.keys(out).length ? out : null
}

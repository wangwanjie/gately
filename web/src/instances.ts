// 实例收藏的纯函数：地址校验、搜索过滤、分组与同组内移动。不依赖 Vue，便于单元测试。

export interface Instance {
  key: string
  alias: string
  url: string
  group: string
  note: string
  // 是否已绑定只读令牌（令牌本身不会返回）
  bound?: boolean
}

export const MAX_INSTANCES = 100
export const MAX_ALIAS = 64

export type UrlProblem = '' | 'empty' | 'format' | 'credentials' | 'query'

// urlProblem 对地址做基本校验：必须是 http/https，不含用户名密码，不含查询参数
export function urlProblem(raw: string): UrlProblem {
  const v = raw.trim()
  if (!v) {
    return 'empty'
  }
  let u: URL
  try {
    u = new URL(v)
  } catch {
    return 'format'
  }
  if ((u.protocol !== 'http:' && u.protocol !== 'https:') || !u.hostname) {
    return 'format'
  }
  if (u.username || u.password) {
    return 'credentials'
  }
  if (u.search || v.includes('?')) {
    return 'query'
  }
  return ''
}

// normalizeUrl 用于判断重复：协议与主机小写（URL 解析时已处理），去掉路径末尾斜杠
export function normalizeUrl(raw: string): string {
  try {
    const u = new URL(raw.trim())
    return u.protocol + '//' + u.host + u.pathname.replace(/\/+$/, '') + u.hash
  } catch {
    return raw.trim()
  }
}

// isDuplicate 判断地址是否与列表里其他条目重复（excludeKey 为正在编辑的条目）
export function isDuplicate(list: Instance[], url: string, excludeKey = ''): boolean {
  const n = normalizeUrl(url)
  return list.some((i) => i.key !== excludeKey && normalizeUrl(i.url) === n)
}

export interface UrlParts {
  prefix: string
  host: string
  rest: string
}

// urlParts 把地址拆成协议、主机（含端口）与其余部分，便于突出显示主机
export function urlParts(raw: string): UrlParts {
  const m = raw.match(/^([a-zA-Z][a-zA-Z0-9+.-]*:\/\/)([^/?#]*)(.*)$/)
  if (!m) {
    return { prefix: '', host: raw, rest: '' }
  }
  return { prefix: m[1], host: m[2], rest: m[3] }
}

// matches 判断条目是否符合搜索内容（别名、地址、分组、备注）
export function matches(i: Instance, q: string): boolean {
  const s = q.trim().toLowerCase()
  if (!s) {
    return true
  }
  return [i.alias, i.url, i.group, i.note].join('\n').toLowerCase().includes(s)
}

export interface InstanceGroup {
  name: string
  items: Instance[]
}

// groupInstances 按分组整理，分组按首次出现的顺序排列，未分组的放最后
export function groupInstances(list: Instance[]): InstanceGroup[] {
  const groups: InstanceGroup[] = []
  const index = new Map<string, InstanceGroup>()
  for (const i of list) {
    const name = i.group ?? ''
    let g = index.get(name)
    if (!g) {
      g = { name, items: [] }
      index.set(name, g)
      groups.push(g)
    }
    g.items.push(i)
  }
  return [...groups.filter((g) => g.name !== ''), ...groups.filter((g) => g.name === '')]
}

// moveWithinGroup 把条目在同一分组内上移（dir = -1）或下移（dir = 1），返回新数组；已在边界时原样返回
export function moveWithinGroup(list: Instance[], key: string, dir: -1 | 1): Instance[] {
  const at = list.findIndex((i) => i.key === key)
  if (at < 0) {
    return list
  }
  const group = list[at].group ?? ''
  let j = at + dir
  while (j >= 0 && j < list.length && (list[j].group ?? '') !== group) {
    j += dir
  }
  if (j < 0 || j >= list.length) {
    return list
  }
  const next = list.slice()
  ;[next[at], next[j]] = [next[j], next[at]]
  return next
}

// newKey 生成客户端条目标识
export function newKey(): string {
  return 'i' + Date.now().toString(36) + Math.random().toString(36).slice(2, 6)
}

// ---- 状态汇总 ----

export interface InstanceUsage {
  used: number
  total: number
}

export interface InstanceTunnel {
  kind: string
  name: string
  state: string
  online: number
  total: number
}

// InstanceStatus 对应 GET /api/instances/status 的一项，state 为 online 或失败原因代码
export interface InstanceStatus {
  key: string
  state: string
  checkedAt: string
  latencyMs: number
  serverName?: string
  version?: string
  os?: string
  arch?: string
  bootTime?: number
  cpu?: number
  memory?: InstanceUsage
  disk?: InstanceUsage
  rxRate?: number
  txRate?: number
  errorModules: string[]
  tunnels: InstanceTunnel[]
  tunnelAccess: Record<string, string>
}

export type InstanceLevel = 'ok' | 'warn' | 'error'

// instanceLevel 判断实例的整体状态：读不到为 error；在线但有模块报错或组网未运行为 warn
export function instanceLevel(s: InstanceStatus): InstanceLevel {
  if (s.state !== 'online') {
    return 'error'
  }
  return s.errorModules.length > 0 || s.tunnels.some((x) => x.state !== 'running') ? 'warn' : 'ok'
}

// countLevels 统计各状态的实例数，用于页面顶部的概要
export function countLevels(list: InstanceStatus[]): Record<InstanceLevel, number> {
  const n: Record<InstanceLevel, number> = { ok: 0, warn: 0, error: 0 }
  for (const s of list) {
    n[instanceLevel(s)]++
  }
  return n
}

// 界面有对应说明的失败原因；其他值（例如更新版本新增的）按无法连接显示
const FAILURES = ['unauthorized', 'forbidden', 'timeout', 'refused', 'dns', 'tls', 'redirect', 'invalid', 'public', 'publicInsecure']

export function failureKey(state: string): string {
  return FAILURES.includes(state) ? state : 'unreachable'
}

// usagePercent 返回占用百分比，没有数据时为 undefined
export function usagePercent(u: InstanceUsage | undefined): number | undefined {
  return u && u.total > 0 ? Math.min(100, (u.used / u.total) * 100) : undefined
}

// Web 服务维护计划的纯函数：数据类型、后端地址的解析与匹配、可选站点。匹配规则与后端 maintenance.go 一致，用于编辑时预览受影响的站点。
import type { Schedule } from './maintSchedule.ts'
import type { Listener, Site } from './webSite'

export interface MaintenancePlan extends Schedule {
  key?: string
  name: string
  enable: boolean
  // 站点标识「监听key/站点key」，默认站点的站点 key 为 default
  sites: string[]
  // 后端 IP 或主机名，可带端口
  backends: string[]
  // 维护期间一律显示维护页，不再连接后端
  force: boolean
  remark: string
}

export interface MaintenanceView extends MaintenancePlan {
  key: string
  active: boolean
  until: string | null
  nextStart: string | null
  matched: { listener: string; site: string; label: string }[]
}

// SiteOption 为可选站点：backends 为它用到的后端「主机:端口」
export interface SiteOption {
  value: string
  label: string
  listener: string
  backends: string[]
}

export type PlanListener = Pick<Listener, 'key' | 'name' | 'port' | 'sites' | 'default'>

// defaultPlan 返回新建计划的默认值：从下一个整点开始、为期一小时的一次性计划
export function defaultPlan(now = new Date()): MaintenancePlan {
  const start = new Date(now)
  start.setHours(start.getHours() + 1, 0, 0, 0)
  const end = new Date(start.getTime() + 3600_000)
  return { name: '', enable: true, sites: [], backends: [], kind: 'once', start: start.toISOString(), end: end.toISOString(), duration: 60, days: [1], force: false, remark: '' }
}

// planBody 从列表项取出可编辑的字段，去掉运行状态
export function planBody(v: MaintenanceView): MaintenancePlan {
  return {
    key: v.key, name: v.name, enable: v.enable, sites: [...(v.sites ?? [])], backends: [...(v.backends ?? [])],
    kind: v.kind, start: v.start, end: v.end ?? '', duration: v.duration ?? 60, days: [...(v.days ?? [])], force: !!v.force, remark: v.remark ?? '',
  }
}

const HOST = /^[\p{L}\p{N}_]([\p{L}\p{N}_.-]*[\p{L}\p{N}_])?$/u
const IPV4 = /^(\d{1,3})(\.\d{1,3}){3}$/

function canonicalHost(h: string): string {
  return h.replace(/^\[|\]$/g, '').toLowerCase().replace(/\.$/, '')
}

// parseBackend 把输入解析为 { host, port }，port 为空表示全部端口；无法识别时返回 null
export function parseBackend(input: string): { host: string; port: string } | null {
  const s = input.trim()
  if (s.includes('://')) {
    let u: URL
    try {
      u = new URL(s)
    } catch {
      return null
    }
    if ((u.protocol !== 'http:' && u.protocol !== 'https:') || !u.hostname) {
      return null
    }
    return { host: canonicalHost(u.hostname), port: u.port || (u.protocol === 'https:' ? '443' : '80') }
  }
  // IPv6：不带方括号时整体是地址，带方括号时可加端口
  const v6 = s.match(/^\[([0-9a-f:.]+)\](?::(\d+))?$/i) ?? (/^[0-9a-f:.]*:[0-9a-f:.]*:[0-9a-f:.]*$/i.test(s) ? [s, s, undefined] : null)
  const m = v6 ?? s.match(/^([^:\s]+)(?::(\d+))?$/)
  if (!m) {
    return null
  }
  const host = canonicalHost(m[1] ?? '')
  const port = m[2] ?? ''
  if (port && !(Number(port) >= 1 && Number(port) <= 65535)) {
    return null
  }
  if (!v6 && (!HOST.test(host) || (IPV4.test(host) && host.split('.').some((x) => Number(x) > 255)))) {
    return null
  }
  return { host, port: port && String(Number(port)) }
}

// backendText 返回后端地址的统一写法，无法识别时原样返回
export function backendText(input: string): string {
  const b = parseBackend(input)
  if (!b) {
    return input.trim()
  }
  if (!b.port) {
    return b.host
  }
  return b.host.includes(':') ? `[${b.host}]:${b.port}` : `${b.host}:${b.port}`
}

// siteTargets 返回站点实际会用到的全部后端（站点、分路径规则、按用户分流），写作「主机:端口」并去重
export function siteTargets(s: Site): string[] {
  if (s.type === 'close') {
    return []
  }
  const raw: string[] = s.type === 'proxy' ? [...(s.targets ?? [])] : []
  if (s.type === 'proxy' || s.type === 'static') {
    for (const l of s.locations ?? []) {
      if (!l.deny) {
        raw.push(...(l.targets ?? []))
      }
    }
  }
  for (const u of s.userRoutes ?? []) {
    raw.push(...(u.targets ?? []))
  }
  // 后端可带 weight=、backup 参数，地址在第一段
  const out = raw.map((x) => x.trim().split(/\s+/)[0]).filter((x) => parseBackend(x)).map(backendText)
  return [...new Set(out)]
}

// siteOptions 列出可选站点。没有配置过的默认站点与断开连接站点不列出，断开连接站点没有页面可显示
export function siteOptions(listeners: PlanListener[], defaultName: string): SiteOption[] {
  const out: SiteOption[] = []
  for (const l of listeners) {
    const listener = l.name || ':' + l.port
    const add = (s: Site, key: string, name: string) => {
      if (s.type !== 'close') {
        out.push({ value: `${l.key}/${key}`, label: name, listener, backends: siteTargets(s) })
      }
    }
    for (const s of l.sites ?? []) {
      add(s, s.key ?? '', s.name || s.domains?.[0] || s.key || '')
    }
    if (l.default?.enable) {
      add(l.default, 'default', defaultName)
    }
  }
  return out
}

// backendOptions 汇总站点用到的后端供选择：每台主机一项（全部端口）加各个端口，附上使用它的站点名
export function backendOptions(sites: SiteOption[]): { value: string; sites: string[] }[] {
  const users = new Map<string, Set<string>>()
  const add = (k: string, name: string) => {
    if (!users.has(k)) {
      users.set(k, new Set())
    }
    users.get(k)!.add(name)
  }
  for (const s of sites) {
    for (const b of s.backends) {
      add(parseBackend(b)!.host, s.label)
      add(b, s.label)
    }
  }
  return [...users].map(([value, names]) => ({ value, sites: [...names] })).sort((a, b) => a.value.localeCompare(b.value, undefined, { numeric: true }))
}

// matchedSites 返回计划会影响到的站点：直接选中的，以及用到所填后端的
export function matchedSites(plan: Pick<MaintenancePlan, 'sites' | 'backends'>, sites: SiteOption[]): SiteOption[] {
  const want = plan.backends.map(parseBackend).filter((b) => b !== null)
  return sites.filter((s) => plan.sites.includes(s.value) || s.backends.some((x) => {
    const b = parseBackend(x)!
    return want.some((w) => w.host === b.host && (!w.port || w.port === b.port))
  }))
}

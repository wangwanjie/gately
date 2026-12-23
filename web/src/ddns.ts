// 动态域名（DDNS）页面的数据类型与纯函数：记录的默认值、代理状态、校验与删除差异，供 DDNS.vue、其子组件与单元测试使用。
import type { IPSource } from './components/IPSourceEditor.vue'
import type { WebhookConfig } from './components/WebhookEditor.vue'

export interface ProviderMeta {
  name: string
  title: string
  idLabel?: string
  secretLabel?: string
  supportsLine?: boolean
  // supportsRemark 表示记录备注会写到服务商处，supportsDelete 表示删除时可同时删除服务商处的解析
  supportsRemark?: boolean
  supportsDelete?: boolean
  docUrl?: string
  // supportsProxied 表示可以逐条记录设置代理状态（Cloudflare 的橙色/灰色云朵）
  supportsProxied?: boolean
  // supportsAcme 表示可用于证书的 DNS 验证
  supportsAcme?: boolean
  extra?: { key: string; label: string; placeholder?: string; multiline?: boolean; required?: boolean; options?: { value: string; label: string }[] }[]
}

export interface DNSRecord {
  key?: string
  enable: boolean
  zone: string
  sub: string
  type: string
  value: string
  ttl: number
  line: string
  remark: string
  // group 为任务内记录列表中的分组名称，只影响展示
  group?: string
  // proxied 为这条记录的代理状态，未设置（null）时跟随任务的“代理状态”
  proxied?: boolean | null
}

export interface Task {
  key?: string
  name: string
  enable: boolean
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  ipv4: IPSource
  ipv6: IPSource
  provider: string
  credentials: { id: string; secret: string; extra?: Record<string, string> }
  // credentialKey 引用已保存的 DNS 服务商凭据（见 dnscreds.ts），非空时服务商取自凭据、credentials 留空
  credentialKey?: string
  records: DNSRecord[]
  interval: number
  forceInterval: number
  httpTimeout: number
  webhook: WebhookConfig
  remark: string
}

export interface RecordState {
  value?: string
  lastSync?: string
  lastAction?: string
  lastError?: string
}

export interface TaskView extends Task {
  key: string
  state: {
    ipv4?: string
    ipv6?: string
    ipError?: string
    lastRun?: string
    nextRun?: string
    running: boolean
    records: Record<string, RecordState> | null
  }
}

// TASK_DEFAULTS 为新建任务的检查周期默认值（秒），与后端默认一致；高级设置按它判断是否改动过
export const TASK_DEFAULTS = { interval: 300, forceInterval: 3600, httpTimeout: 20 } as const

// RECORD_TYPES 为编辑框里可选的记录类型
export const RECORD_TYPES = ['A', 'AAAA', 'CNAME', 'TXT'] as const

// fqdn 返回记录的完整域名：主机记录为空或 @ 时就是主域名
export function fqdn(r: Pick<DNSRecord, 'sub' | 'zone'>): string {
  return !r.sub || r.sub === '@' ? r.zone : `${r.sub}.${r.zone}`
}

// proxiable 判断记录类型能否开启代理：只有 A/AAAA/CNAME 可以
export function proxiable(type: string): boolean {
  return type === 'A' || type === 'AAAA' || type === 'CNAME'
}

// proxyMode 把记录的 proxied 映射成下拉选项：'' 跟随任务、'on' 代理、'off' 仅 DNS
export function proxyMode(row: Pick<DNSRecord, 'proxied' | 'type'>): '' | 'on' | 'off' {
  if (row.proxied == null || !proxiable(row.type)) {
    return ''
  }
  return row.proxied ? 'on' : 'off'
}

// applyProxyMode 按下拉选项写回记录的 proxied；选「跟随任务」时删除该字段（提交的数据里不出现）
export function applyProxyMode(row: DNSRecord, v: string): void {
  if (v === 'on' || v === 'off') {
    row.proxied = v === 'on'
  } else {
    delete row.proxied
  }
}

// recordProxied 返回记录生效的代理状态是否为开启：服务商不支持或类型不能代理时为 false；
// 记录指定的优先，否则按任务凭据中的“代理状态”（字符串 true，忽略大小写与空白）
export function recordProxied(supportsProxied: boolean, rec: Pick<DNSRecord, 'proxied' | 'type'>, taskProxied?: string): boolean {
  if (!supportsProxied || !proxiable(rec.type)) {
    return false
  }
  if (rec.proxied != null) {
    return rec.proxied
  }
  return (taskProxied ?? '').trim().toLowerCase() === 'true'
}

// newRecord 返回新增的一条记录：主域名沿用上一条，记录值为对应地址族的变量
export function newRecord(type: 'A' | 'AAAA', lastZone = ''): DNSRecord {
  return {
    enable: true,
    zone: lastZone,
    sub: '',
    type,
    value: type === 'A' ? '{ipv4Addr}' : '{ipv6Addr}',
    ttl: 0,
    line: '',
    remark: '',
  }
}

// valueForType 返回切换记录类型后的记录值：A/AAAA 之间切换时把空值或另一地址族的变量换成本类型的变量，其余保持不变
export function valueForType(type: string, value: string): string {
  if (type === 'A' && (value === '' || value === '{ipv6Addr}')) {
    return '{ipv4Addr}'
  }
  if (type === 'AAAA' && (value === '' || value === '{ipv4Addr}')) {
    return '{ipv6Addr}'
  }
  return value
}

// missingZones 返回主域名未填（空或只有空白）的记录序号，按顺序排列
export function missingZones(records: readonly Pick<DNSRecord, 'zone'>[]): number[] {
  const out: number[] = []
  records.forEach((r, i) => {
    if (!(r.zone ?? '').trim()) {
      out.push(i)
    }
  })
  return out
}

// removedRecords 返回编辑已保存任务时被删掉的已有记录（按 key 比较，新记录没有 key 不计）
export function removedRecords<R extends Pick<DNSRecord, 'key'>>(stored: readonly R[], editing: readonly Pick<DNSRecord, 'key'>[]): R[] {
  const kept = new Set(editing.map((r) => r.key).filter(Boolean))
  return stored.filter((r) => r.key && !kept.has(r.key))
}

// knownZones 返回同一服务商下各任务用过的主域名（去重，保持首次出现的顺序），批量添加时用来拆分完整域名
export function knownZones(tasks: readonly Pick<Task, 'provider' | 'records'>[], provider: string): string[] {
  return [...new Set(tasks.filter((tk) => tk.provider === provider).flatMap((tk) => tk.records.map((r) => r.zone)))]
}

// advancedDiffs 返回任务的高级设置（强制同步间隔、请求超时）是否与默认值不同
export function advancedDiffs(task: Pick<Task, 'forceInterval' | 'httpTimeout'>): boolean[] {
  return [task.forceInterval !== TASK_DEFAULTS.forceInterval, task.httpTimeout !== TASK_DEFAULTS.httpTimeout]
}

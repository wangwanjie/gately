// 可用性监控的纯函数：数据类型、默认值、表单校验、状态条与延迟图的计算。不依赖 Vue，便于单元测试。

export type MonitorType = 'http' | 'tcp' | 'icmp'

export interface Monitor {
  key?: string
  name: string
  enable: boolean
  type: MonitorType
  target: string
  interval: number
  timeout: number
  retries: number
  method: 'GET' | 'HEAD'
  expectStatus: string
  keyword: string
  ignoreTLS: boolean
  notify: boolean
  group: string
  remark: string
}

export interface RecentSample {
  t: string | number
  ok: boolean
  ms: number
  // 采样时处于维护窗口
  m?: boolean
}

export type MonitorState = 'up' | 'down' | 'pending' | 'paused' | 'disabled'

export interface MonitorStatus {
  state: MonitorState
  since?: string | null
  lastCheck?: string | null
  latencyMs?: number | null
  lastCode?: number | null
  lastError?: string
  uptime24h: number | null
  checks24h?: number
  maintenance?: boolean
  recent?: RecentSample[]
}

export type MonitorView = Monitor & { key: string; status: MonitorStatus }

export interface Sample {
  t: string | number
  ok: boolean
  ms: number
  code?: number
  err?: string
  m?: boolean
}

export interface CheckResult {
  ok: boolean
  ms: number
  code?: number
  err?: string
}

export interface Incident {
  time: string
  monitor: string
  name: string
  state: 'down' | 'up'
  reason?: string
  suppressed?: boolean
  notified?: boolean
}

export type WindowKind = 'once' | 'daily' | 'weekly'

export interface MaintWindow {
  key?: string
  name: string
  enable: boolean
  monitors: string[]
  kind: WindowKind
  start: string
  end: string
  duration: number
  days: number[]
  remark: string
}

export type WindowView = MaintWindow & { key: string; active: boolean; nextStart: string | null }

export interface UptimeSettings {
  enable: boolean
  concurrency: number
  retentionDays: number
  maxStorageMB: number
}

export interface UptimeStatus {
  enable: boolean
  running: boolean
  total: number
  up: number
  down: number
  paused: number
  timezone: string
  offset: string
  activeWindows: string[]
  storageBytes: number
}

export function defaultMonitor(): Monitor {
  return {
    name: '',
    enable: true,
    type: 'http',
    target: '',
    interval: 60,
    timeout: 10,
    retries: 2,
    method: 'GET',
    expectStatus: '200-399',
    keyword: '',
    ignoreTLS: false,
    notify: true,
    group: '',
    remark: '',
  }
}

export function defaultWindow(): MaintWindow {
  return { name: '', enable: true, monitors: [], kind: 'daily', start: '03:00', end: '', duration: 30, days: [1], remark: '' }
}

export function defaultSettings(): UptimeSettings {
  return { enable: false, concurrency: 4, retentionDays: 7, maxStorageMB: 64 }
}

// expectStatusValid 校验期望状态码写法：逗号分隔的单个状态码或区间，如 200,301,400-499
export function expectStatusValid(s: string): boolean {
  const parts = s
    .split(',')
    .map((p) => p.trim())
    .filter((p) => p !== '')
  if (parts.length === 0) {
    return false
  }
  return parts.every((p) => {
    const m = p.match(/^(\d{3})(?:-(\d{3}))?$/)
    if (!m) {
      return false
    }
    const lo = Number(m[1])
    const hi = m[2] ? Number(m[2]) : lo
    return lo >= 100 && hi <= 599 && lo <= hi
  })
}

// targetError 校验监控目标，返回错误类别（供界面翻译），通过时为空串
export function targetError(type: MonitorType, target: string): '' | 'empty' | 'url' | 'hostPort' | 'host' {
  const v = target.trim()
  if (!v) {
    return 'empty'
  }
  if (type === 'http') {
    try {
      const u = new URL(v)
      return (u.protocol === 'http:' || u.protocol === 'https:') && u.hostname ? '' : 'url'
    } catch {
      return 'url'
    }
  }
  if (type === 'tcp') {
    // host:port 或 [ipv6]:port
    const m = v.match(/^(?:\[([^\]]+)\]|([^:\s]+)):(\d{1,5})$/)
    if (!m) {
      return 'hostPort'
    }
    const port = Number(m[3])
    return port >= 1 && port <= 65535 ? '' : 'hostPort'
  }
  return /^[^\s/:]+$/.test(v) || /^[0-9a-fA-F:.]+$/.test(v) ? '' : 'host'
}

// isHTTPS 判断 http 类型的目标是否为 https（决定是否显示“忽略证书校验”）
export function isHTTPS(target: string): boolean {
  return /^https:\/\//i.test(target.trim())
}

// timeSlotValid 校验 HH:MM
export function timeSlotValid(s: string): boolean {
  return /^([01]\d|2[0-3]):[0-5]\d$/.test(s)
}

export type BarCell = { cls: 'ok' | 'fail' | 'maint' | 'none'; ms: number }

// barCells 把最近的采样转成固定长度的状态条：不足 size 时左侧补空格；维护中的采样显示为灰色
export function barCells(recent: RecentSample[] | undefined, size = 60): BarCell[] {
  const list = (recent ?? []).slice(-size)
  const cells: BarCell[] = list.map((s) => ({ cls: s.m ? 'maint' : s.ok ? 'ok' : 'fail', ms: s.ms }))
  while (cells.length < size) {
    cells.unshift({ cls: 'none', ms: 0 })
  }
  return cells
}

function toMillis(v: string | number): number {
  return typeof v === 'number' ? (v < 1e12 ? v * 1000 : v) : new Date(v).getTime()
}

export interface LatencyChart {
  // 成功采样连成的折线（SVG path），多段之间在失败处断开
  line: string
  // 失败与维护采样在横轴上的位置（0~w）
  fails: number[]
  maints: number[]
  max: number
  count: number
}

// latencyChart 把采样画进 w×h 的坐标系：横轴按时间等比，纵轴为延迟（顶部留 10% 余量），失败点另列
export function latencyChart(samples: Sample[], w: number, h: number): LatencyChart {
  const pts = samples.map((s) => ({ x: toMillis(s.t), s })).filter((p) => !Number.isNaN(p.x))
  pts.sort((a, b) => a.x - b.x)
  if (pts.length === 0) {
    return { line: '', fails: [], maints: [], max: 0, count: 0 }
  }
  const t0 = pts[0].x
  const span = Math.max(1, pts[pts.length - 1].x - t0)
  let max = 0
  for (const p of pts) {
    if (p.s.ok && p.s.ms > max) {
      max = p.s.ms
    }
  }
  const top = Math.max(1, max) * 1.1
  const xOf = (x: number) => (pts.length === 1 ? w / 2 : ((x - t0) / span) * w)
  const yOf = (ms: number) => h - (Math.min(ms, top) / top) * h
  let line = ''
  let open = false
  const fails: number[] = []
  const maints: number[] = []
  for (const p of pts) {
    const x = xOf(p.x)
    if (p.s.m) {
      maints.push(x)
    }
    if (!p.s.ok) {
      fails.push(x)
      open = false
      continue
    }
    line += `${open ? 'L' : 'M'}${x.toFixed(1)} ${yOf(p.s.ms).toFixed(1)}`
    open = true
  }
  return { line, fails, maints, max, count: pts.length }
}

// formatMs 把毫秒格式化成简短文本
export function formatMs(ms: number | null | undefined): string {
  if (ms == null || Number.isNaN(ms)) {
    return '-'
  }
  if (ms >= 1000) {
    return (ms / 1000).toFixed(ms >= 10000 ? 0 : 1) + ' s'
  }
  return Math.round(ms) + ' ms'
}

// formatPercent 格式化可用率，无数据时为 -
export function formatPercent(v: number | null | undefined): string {
  if (v == null || Number.isNaN(v)) {
    return '-'
  }
  return (v >= 99.995 || v <= 0 ? v.toFixed(0) : v.toFixed(2)) + '%'
}

// formatBytes 格式化存储占用
export function formatBytes(n: number): string {
  if (n < 1024) {
    return n + ' B'
  }
  if (n < 1024 * 1024) {
    return (n / 1024).toFixed(1) + ' KB'
  }
  return (n / 1024 / 1024).toFixed(1) + ' MB'
}

// timelineLink 返回监控项在故障时间线中的地址
export function timelineLink(key: string): string {
  return '/logs/timeline?module=uptime&object=' + encodeURIComponent('monitors/' + key)
}

// windowError 校验维护窗口，返回错误类别，通过时为空串
export function windowError(w: MaintWindow): '' | 'name' | 'start' | 'range' | 'duration' | 'days' {
  if (!w.name.trim()) {
    return 'name'
  }
  if (w.kind === 'once') {
    const a = new Date(w.start).getTime()
    const b = new Date(w.end).getTime()
    if (Number.isNaN(a) || Number.isNaN(b)) {
      return 'start'
    }
    return b > a ? '' : 'range'
  }
  if (!timeSlotValid(w.start)) {
    return 'start'
  }
  if (!(w.duration >= 1 && w.duration <= 10080)) {
    return 'duration'
  }
  if (w.kind === 'weekly' && w.days.length === 0) {
    return 'days'
  }
  return ''
}

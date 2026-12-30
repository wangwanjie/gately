// 日志行的显示转换：关键词高亮、长行与 JSON/堆栈识别、按日分隔、相邻重复合并、测试分隔线与缺口。
// 只作用于显示层：原始条数、历史查询与导出保持完整。纯函数，便于单元测试。
import type { LogEntry } from './api'

export type Part = { text: string; hit: boolean }

export interface Row extends LogEntry {
  // 行内时间，始终带日期：日志不连续或全部在同一天（没有分隔行）时也能看出是哪天
  timeText: string
  parts: Part[]
  // 消息中没有出现、可用于筛选的字段标签
  extra: { key: string; value: string }[]
  // 长行（超过字符数或行数）：默认折叠
  long: boolean
  // 消息里含 JSON 对象（可在详情里格式化查看）
  json: boolean
  // 消息像堆栈（Go、Java、Python、JS）
  stack: boolean
  // 本地日期键（YYYY-MM-DD），按日分隔
  day: string
}

// 长行阈值：超过这么多字符或行数默认折叠
export const LONG_CHARS = 400
export const LONG_LINES = 4

// 可显示为标签、可点击筛选的字段；国家与 ASN 已由行尾的归属地标签显示，只在日志详情里提供筛选；deny 为访问被拦截的原因，admin 为后台用户
export const TAG_KEYS = ['ip', 'host', 'site', 'status', 'rule', 'user', 'deny', 'admin', 'dur', 'rid', 'stage', 'result', 'target', 'reason']
// 有界面文案的字段名
export const FIELD_KEYS = ['ip', 'country', 'asn', 'host', 'site', 'status', 'method', 'path', 'rule', 'user', 'deny', 'admin', 'dur', 'upstream', 'rid', 'listener', 'obj', 'stage', 'result', 'target', 'reason', 'tool']

// highlightTerms 拆分关键词，逐字符照搬后端 logbuf.ParseKeywords，保证高亮的词与实际过滤的词一致：
// 空格、制表符与全角空格分隔；双引号开始短语（可以出现在词中间），再遇到双引号时结束当前词，未闭合时到末尾为止；
// 词首的 - 表示排除（排除词不高亮），单独一个 - 不构成词
export function highlightTerms(q: string): string[] {
  const out: string[] = []
  let cur = ''
  let quoted = false
  let neg = false
  let has = false
  const emit = () => {
    if (has && cur && !neg) {
      out.push(cur.toLowerCase())
    }
    cur = ''
    quoted = false
    neg = false
    has = false
  }
  // for...of 按码点遍历，与 Go 的 range 字符串一致
  for (const r of q) {
    if (r === '"') {
      if (quoted) {
        emit()
      } else {
        quoted = true
        has = true
      }
    } else if (!quoted && (r === ' ' || r === '\t' || r === '\u3000')) {
      emit()
    } else if (r === '-' && !quoted && !has) {
      neg = true
      has = true
    } else {
      cur += r
      has = true
    }
  }
  emit()
  return out
}

function escapeRe(s: string) {
  return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

// termsRegExp 把关键词合成一个不区分大小写的正则；没有关键词时返回 null
export function termsRegExp(terms: string[]): RegExp | null {
  return terms.length ? new RegExp(terms.map(escapeRe).join('|'), 'gi') : null
}

export function splitParts(msg: string, re: RegExp | null): Part[] {
  if (!re) {
    return [{ text: msg, hit: false }]
  }
  const parts: Part[] = []
  let last = 0
  for (const m of msg.matchAll(re)) {
    const i = m.index ?? 0
    if (m[0] === '') {
      continue
    }
    if (i > last) {
      parts.push({ text: msg.slice(last, i), hit: false })
    }
    parts.push({ text: m[0], hit: true })
    last = i + m[0].length
  }
  if (last < msg.length) {
    parts.push({ text: msg.slice(last), hit: false })
  }
  return parts
}

const STACK_RE = /(\n\s+at\s|\ngoroutine \d+ \[|Traceback \(most recent call last\)|\n\s+File ".+", line \d+|panic: .+\n)/

// detectJSON 判断消息里是否含可解析的 JSON 对象或数组（取第一个 { 或 [ 到最后一个对应括号），返回解析结果或 undefined
export function extractJSON(msg: string): unknown {
  if (msg.length > 200_000) {
    return undefined
  }
  for (const [open, close] of [
    ['{', '}'],
    ['[', ']'],
  ]) {
    const i = msg.indexOf(open)
    const j = msg.lastIndexOf(close)
    if (i >= 0 && j > i + 1) {
      try {
        const v = JSON.parse(msg.slice(i, j + 1))
        if (v && typeof v === 'object') {
          return v
        }
      } catch {
        // 不是 JSON
      }
    }
  }
  return undefined
}

// isLong 判断是否为需要折叠的长行
export function isLong(msg: string): boolean {
  if (msg.length > LONG_CHARS) {
    return true
  }
  let n = 0
  for (let i = msg.indexOf('\n'); i >= 0; i = msg.indexOf('\n', i + 1)) {
    if (++n >= LONG_LINES) {
      return true
    }
  }
  return false
}

// dayKey 返回本地日期键（YYYY-MM-DD）
export function dayKey(d: Date): string {
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

export interface TimeOptions {
  // 显示毫秒
  ms?: boolean
  // 显示日期：默认只显示时分秒
  date?: boolean
  locale?: string
}

// formatTime 按浏览器本地时间格式化日志时间
export function formatTime(iso: string, opt: TimeOptions = {}): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) {
    return iso
  }
  const p = (n: number, w = 2) => String(n).padStart(w, '0')
  let s = `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
  if (opt.ms) {
    s += `.${p(d.getMilliseconds(), 3)}`
  }
  if (opt.date) {
    s = `${dayKey(d)} ${s}`
  }
  return s
}

// fullTime 返回带时区偏移的完整时间（悬停提示与复制用），例如 2026-12-22 14:32:08.123 +08:00
export function fullTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) {
    return iso
  }
  const off = -d.getTimezoneOffset()
  const sign = off >= 0 ? '+' : '-'
  const p = (n: number) => String(Math.floor(Math.abs(n))).padStart(2, '0')
  return `${formatTime(iso, { ms: true, date: true })} ${sign}${p(off / 60)}:${p(off % 60)}`
}

// rangeText 返回合并组的起止时间；首尾在同一天时结尾省略日期
export function rangeText(first: Row, last: Row): string {
  const sameDay = first.day !== '' && first.day === last.day
  return `${first.timeText} – ${sameDay ? last.timeText.slice(last.day.length + 1) : last.timeText}`
}

export interface RowOptions {
  terms: string[]
  ms?: boolean
}

// toRow 把一条日志转换为显示行；在拉取到日志时调用一次，渲染时不再重复计算
export function toRow(e: LogEntry, re: RegExp | null, opt: { ms?: boolean } = {}): Row {
  const msg = e.message ?? ''
  // 方法、路径等字段通常已在消息里或过于琐碎，只为可用于筛选的字段显示标签
  const extra = Object.entries(e.fields ?? {})
    .filter(([k, v]) => TAG_KEYS.includes(k) && v && !msg.includes(v))
    .map(([key, value]) => ({ key, value }))
  const d = new Date(e.time)
  return {
    ...e,
    message: msg,
    timeText: formatTime(e.time, { ms: opt.ms, date: true }),
    parts: splitParts(msg, re),
    extra,
    long: isLong(msg),
    json: msg.includes('{') || msg.includes('[') ? extractJSON(msg) !== undefined : false,
    stack: STACK_RE.test(msg),
    day: Number.isNaN(d.getTime()) ? '' : dayKey(d),
  }
}

export function toRows(list: LogEntry[], q: string, opt: { ms?: boolean } = {}): Row[] {
  const re = termsRegExp(highlightTerms(q))
  return list.map((e) => toRow(e, re, opt))
}

// mergeKey 返回相邻重复合并的比较键：模块内的来源、级别、消息与全部字段一致才合并；
// 不同用户、IP、路径、请求 ID 或结果（状态码）的日志字段不同，自然分开
export function mergeKey(e: LogEntry): string {
  const f = e.fields ? Object.keys(e.fields).sort().map((k) => `${k}=${e.fields![k]}`).join('\u0001') : ''
  return `${e.level}\u0002${e.source ?? ''}\u0002${e.message}\u0002${f}`
}

// Marker 为测试分隔线：只存在于本次视图，排在序号大于 afterSeq 的第一条日志之前
export interface Marker {
  id: number
  afterSeq: number
  label: string
  time: string
}

// Gap 为缺口：after、before 之间的日志尚未加载（离线或暂停期间被挤出内存、跳过的部分），可点击补取
export interface Gap {
  id: number
  after: number
  before: number
}

export type DisplayItem =
  | { kind: 'day'; key: string; day: string }
  | { kind: 'row'; key: string; row: Row }
  | { kind: 'group'; key: string; rows: Row[] }
  | { kind: 'marker'; key: string; marker: Marker }
  | { kind: 'gap'; key: string; gap: Gap }

export interface DisplayOptions {
  // 合并相邻重复
  merge: boolean
  // 已展开的合并组（以组内第一条的序号为键）
  expanded?: Set<number>
  markers?: Marker[]
  gaps?: Gap[]
  // 显示按日分隔行
  days?: boolean
}

// displayItems 把显示行组合成渲染列表：按日分隔、合并相邻重复、插入测试分隔线与缺口。
// 时间复杂度 O(n)，2000 行每次轮询重算的开销可以忽略
export function displayItems(rows: Row[], opt: DisplayOptions): DisplayItem[] {
  const out: DisplayItem[] = []
  const markers = [...(opt.markers ?? [])].sort((a, b) => a.afterSeq - b.afterSeq)
  const gaps = [...(opt.gaps ?? [])].sort((a, b) => a.after - b.after)
  let mi = 0
  let gi = 0
  let lastDay = ''
  let group: Row[] = []
  let groupKey = ''
  const flush = () => {
    if (!group.length) {
      return
    }
    if (group.length === 1 || opt.expanded?.has(group[0].seq)) {
      for (const r of group) {
        out.push({ kind: 'row', key: `r${r.seq}`, row: r })
      }
      if (group.length > 1) {
        // 展开的组在末尾留一个收起入口，仍以组的形式记录
        out.push({ kind: 'group', key: `g${group[0].seq}e`, rows: group })
      }
    } else {
      out.push({ kind: 'group', key: `g${group[0].seq}`, rows: group })
    }
    group = []
    groupKey = ''
  }
  for (const r of rows) {
    // 分隔线与缺口插在它之后第一条日志的前面，打断合并
    while (mi < markers.length && markers[mi].afterSeq < r.seq) {
      flush()
      out.push({ kind: 'marker', key: `m${markers[mi].id}`, marker: markers[mi] })
      mi++
    }
    while (gi < gaps.length && gaps[gi].before <= r.seq && gaps[gi].after < r.seq) {
      flush()
      out.push({ kind: 'gap', key: `p${gaps[gi].id}`, gap: gaps[gi] })
      gi++
    }
    if (opt.days && r.day && r.day !== lastDay) {
      flush()
      // 第一天不显示分隔行，除非之后跨天
      if (lastDay) {
        out.push({ kind: 'day', key: `d${r.day}`, day: r.day })
      }
      lastDay = r.day
    }
    const k = opt.merge ? mergeKey(r) : ''
    if (opt.merge && group.length && k === groupKey) {
      group.push(r)
      continue
    }
    flush()
    group = [r]
    groupKey = k
  }
  flush()
  for (; mi < markers.length; mi++) {
    out.push({ kind: 'marker', key: `m${markers[mi].id}`, marker: markers[mi] })
  }
  for (; gi < gaps.length; gi++) {
    out.push({ kind: 'gap', key: `p${gaps[gi].id}`, gap: gaps[gi] })
  }
  return out
}

// firstDay 返回列表第一行的日期，用于在顶部显示日期（第一天不插分隔行）
export function firstDay(rows: Row[]): string {
  return rows.find((r) => r.day)?.day ?? ''
}

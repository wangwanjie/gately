// 日志复制与导出的文本格式：正文、完整记录、结构化 JSON、指定字段与多条记录。纯函数，便于单元测试。
import type { LogEntry } from './api'
import { fullTime } from './logRows.ts'

// 字段输出顺序：常用字段在前，其余按名称排序
const FIELD_ORDER = ['ip', 'host', 'site', 'status', 'method', 'path', 'dur', 'upstream', 'rule', 'user', 'deny', 'rid', 'listener']

export function orderedFields(fields?: Record<string, string>): [string, string][] {
  if (!fields) {
    return []
  }
  const keys = Object.keys(fields).filter((k) => fields[k] !== '')
  keys.sort((a, b) => {
    const ia = FIELD_ORDER.indexOf(a)
    const ib = FIELD_ORDER.indexOf(b)
    if (ia >= 0 || ib >= 0) {
      return (ia < 0 ? 99 : ia) - (ib < 0 ? 99 : ib)
    }
    return a.localeCompare(b)
  })
  return keys.map((k) => [k, fields[k]])
}

// quoteValue 字段值含空白或引号时加双引号，复制出的 key=value 可以无歧义地读回
function quoteValue(v: string): string {
  return /[\s"=]/.test(v) ? JSON.stringify(v) : v
}

// entryLine 返回一条日志的完整文本：时间（含时区）、级别、来源、消息与字段，例如
// 2026-12-22 14:32:08.123 +08:00 ERROR [web] upstream timeout ip=203.0.113.5 status=502
export function entryLine(e: LogEntry, opt: { module?: string } = {}): string {
  const parts = [fullTime(e.time), e.level.toUpperCase()]
  if (opt.module) {
    parts.push(`{${opt.module}}`)
  }
  if (e.source) {
    parts.push(`[${e.source}]`)
  }
  parts.push(e.message)
  for (const [k, v] of orderedFields(e.fields)) {
    // 消息里已经出现的字段值仍保留，复制结果是完整记录
    parts.push(`${k}=${quoteValue(v)}`)
  }
  return parts.join(' ')
}

// entriesText 多条日志按行拼接
export function entriesText(list: LogEntry[], opt: { module?: string } = {}): string {
  return list.map((e) => entryLine(e, opt)).join('\n')
}

// entryJSON 返回一条日志的结构化 JSON（不含仅用于显示的派生字段）
export function entryJSON(e: LogEntry, opt: { module?: string } = {}): string {
  const out: Record<string, unknown> = { time: e.time, level: e.level }
  if (opt.module) {
    out.module = opt.module
  }
  if (e.source) {
    out.source = e.source
  }
  out.message = e.message
  if (e.fields && Object.keys(e.fields).length) {
    out.fields = Object.fromEntries(orderedFields(e.fields))
  }
  out.seq = e.seq
  return JSON.stringify(out, null, 2)
}

// entriesJSONL 多条日志按 JSON Lines 拼接（每行一条，紧凑格式）
export function entriesJSONL(list: LogEntry[], opt: { module?: string } = {}): string {
  return list.map((e) => JSON.stringify(JSON.parse(entryJSON(e, opt)))).join('\n')
}

// fieldText 返回指定字段的值；字段不存在时返回空串
export function fieldText(e: LogEntry, key: string): string {
  if (key === 'message') {
    return e.message
  }
  if (key === 'source') {
    return e.source ?? ''
  }
  if (key === 'time') {
    return fullTime(e.time)
  }
  return e.fields?.[key] ?? ''
}

// groupText 合并组的复制文本：单条（组内第一条）或整组（全部原始记录）
export function groupText(rows: LogEntry[], whole: boolean, opt: { module?: string } = {}): string {
  return whole ? entriesText(rows, opt) : rows.length ? entryLine(rows[0], opt) : ''
}

// prettyJSON 格式化消息里的 JSON，供详情显示；解析失败返回原文
export function prettyJSON(v: unknown): string {
  try {
    return JSON.stringify(v, null, 2)
  } catch {
    return String(v)
  }
}

// csvCell 防止 CSV 公式注入：以 = + - @ 或制表符、回车开头的单元格在表格软件里会被当作公式执行，前面加单引号按文本显示；
// 含逗号、引号或换行时按 RFC 4180 加引号
export function csvCell(s: string): string {
  let v = s ?? ''
  if (v && '=+-@\t\r'.includes(v[0])) {
    v = `'${v}`
  }
  return /[",\r\n]/.test(v) ? `"${v.replace(/"/g, '""')}"` : v
}

// CSV 导出的字段列，与服务端导出一致
export const CSV_FIELDS = ['ip', 'host', 'site', 'status', 'method', 'path', 'dur', 'upstream', 'rule', 'user', 'deny', 'rid']

// entriesCSV 生成 CSV（UTF-8 带 BOM，Excel 按 UTF-8 打开不乱码），module 不为空时第一列为模块
export function entriesCSV(list: LogEntry[], opt: { module?: string } = {}): string {
  const head = ['time', 'level', 'source', 'message', ...CSV_FIELDS]
  if (opt.module !== undefined) {
    head.unshift('module')
  }
  const rows = [head.join(',')]
  for (const e of list) {
    const cells = [e.time, e.level, e.source ?? '', e.message, ...CSV_FIELDS.map((k) => e.fields?.[k] ?? '')].map(csvCell)
    if (opt.module !== undefined) {
      cells.unshift(csvCell(e.module ?? opt.module))
    }
    rows.push(cells.join(','))
  }
  return '\ufeff' + rows.join('\r\n') + '\r\n'
}

// exportFileName 生成导出文件名：模块与时间，脱敏导出带 -redacted
export function exportFileName(module: string, ext: string, redacted: boolean, now = new Date()): string {
  const p = (n: number) => String(n).padStart(2, '0')
  const ts = `${now.getFullYear()}${p(now.getMonth() + 1)}${p(now.getDate())}-${p(now.getHours())}${p(now.getMinutes())}${p(now.getSeconds())}`
  const safe = module.replace(/[^A-Za-z0-9_-]/g, '') || 'logs'
  return `gately-${safe}-logs-${ts}${redacted ? '-redacted' : ''}.${ext}`
}

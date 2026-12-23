// 进程日志查看（容器、Compose 服务，见 ProcessLogView）的纯逻辑：五种状态、关键词筛选与匹配计数、命中行上下文、只采用最新响应。
// 不依赖界面与网络；日志正文只在内存中处理，不做任何持久化。

// LogPhase：首次加载、读取失败（且没有可显示的旧结果）、容器暂无输出、筛选无匹配、已有数据
export type LogPhase = 'loading' | 'error' | 'empty' | 'nomatch' | 'data'

export interface LogFilter {
  lines: string[]
  // 命中行在 lines 中的下标
  hits: number[]
  total: number
}

// splitLines 按行拆分，去掉末尾的空行
export function splitLines(raw: string): string[] {
  if (!raw) {
    return []
  }
  const lines = raw.split(/\r?\n/)
  while (lines.length && lines[lines.length - 1] === '') {
    lines.pop()
  }
  return lines
}

// filterLog 按关键词（不区分大小写、去掉首尾空格）筛选；关键词为空时全部算命中
export function filterLog(raw: string, keyword: string): LogFilter {
  const lines = splitLines(raw)
  const k = keyword.trim().toLowerCase()
  const hits: number[] = []
  for (let i = 0; i < lines.length; i++) {
    if (!k || lines[i].toLowerCase().includes(k)) {
      hits.push(i)
    }
  }
  return { lines, hits, total: lines.length }
}

export interface PhaseInput {
  // 是否已经成功读取过至少一次
  loaded: boolean
  error: string
  total: number
  matched: number
  filtering: boolean
}

// logPhase 返回当前应展示的状态；读取失败但有旧结果时继续展示旧结果（另行提示错误）
export function logPhase(s: PhaseInput): LogPhase {
  if (!s.loaded) {
    return s.error ? 'error' : 'loading'
  }
  if (!s.total) {
    return 'empty'
  }
  if (s.filtering && !s.matched) {
    return 'nomatch'
  }
  return 'data'
}

// ContextRow：上下文视图里的一行；gap 为两段上下文之间被省略的行数
export interface ContextRow {
  index: number
  text: string
  hit: boolean
  gap?: number
}

// contextRows 返回命中行及其前后 radius 行，相邻窗口合并，窗口之间插入省略标记
export function contextRows(f: LogFilter, radius = 2): ContextRow[] {
  const keep = new Set<number>()
  for (const h of f.hits) {
    for (let i = Math.max(0, h - radius); i <= Math.min(f.lines.length - 1, h + radius); i++) {
      keep.add(i)
    }
  }
  const hitSet = new Set(f.hits)
  const idx = Array.from(keep).sort((a, b) => a - b)
  const rows: ContextRow[] = []
  let prev = -1
  for (const i of idx) {
    if (prev >= 0 && i > prev + 1) {
      rows.push({ index: -1, text: '', hit: false, gap: i - prev - 1 })
    }
    rows.push({ index: i, text: f.lines[i], hit: hitSet.has(i) })
    prev = i
  }
  return rows
}

// ContextSlot：按下标描述的上下文行；gap 为两段上下文之间被省略的行数
export interface ContextSlot {
  index: number
  hit: boolean
  gap?: number
}

// contextIndexes 与 contextRows 相同，但只按下标计算，供按行对象渲染的查看器使用：
// hits 为命中行在 length 行中的下标，返回命中行及其前后 radius 行，相邻窗口合并，窗口之间插入省略标记
export function contextIndexes(hits: number[], length: number, radius = 2): ContextSlot[] {
  const keep = new Set<number>()
  for (const h of hits) {
    for (let i = Math.max(0, h - radius); i <= Math.min(length - 1, h + radius); i++) {
      keep.add(i)
    }
  }
  const hitSet = new Set(hits)
  const idx = Array.from(keep).sort((a, b) => a - b)
  const out: ContextSlot[] = []
  let prev = -1
  for (const i of idx) {
    if (prev >= 0 && i > prev + 1) {
      out.push({ index: -1, hit: false, gap: i - prev - 1 })
    }
    out.push({ index: i, hit: hitSet.has(i) })
    prev = i
  }
  return out
}

// shownText 返回当前筛选结果的纯文本（复制「结果」时使用）
export function shownText(f: LogFilter): string {
  return f.hits.map((i) => f.lines[i]).join('\n')
}

// createLatest 只采用最后一次发出的请求结果：切换行数、时间戳或容器后，旧请求的迟到响应被丢弃
export function createLatest() {
  let seq = 0
  return {
    next(): number {
      seq++
      return seq
    },
    isLatest(n: number): boolean {
      return n === seq
    },
  }
}

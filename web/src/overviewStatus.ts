// 总览服务状态的纯函数（不依赖界面，便于单元测试）。数据来自 /api/status 中各模块的摘要。

export interface SummaryItem {
  label: string
  value: string
  level?: string
}

// SvcLevel 为一个模块在总览上的状态：idle 表示还没有配置任何条目或功能未启用（灰点），不算正常也不算异常
export type SvcLevel = 'ok' | 'warn' | 'error' | 'idle'

const rank: Record<string, number> = { ok: 1, warn: 2, error: 3 }

// 计数类的摘要值：0、0 / 0
const zeroValue = /^0(\s*\/\s*0)?$/

// serviceLevel 由模块摘要得出状态：有警告或错误时取最严重的；否则摘要全是 0（如“运行中 0 / 0”）
// 或全是说明性的 info 项（如“状态：未启用”）时为 idle；其余为 ok
export function serviceLevel(items: SummaryItem[]): SvcLevel {
  let level = 'ok'
  for (const it of items) {
    if (it.level && (rank[it.level] ?? 0) > (rank[level] ?? 0)) {
      level = it.level
    }
  }
  if (level === 'warn' || level === 'error') {
    return level
  }
  if (items.length && items.every((it) => it.level === 'info' || zeroValue.test(it.value.trim()))) {
    return 'idle'
  }
  return 'ok'
}

// firstAttention 返回最需要关注的模块序号：先找错误，再找警告；都没有时为 -1
export function firstAttention(levels: SvcLevel[]): number {
  const e = levels.indexOf('error')
  return e >= 0 ? e : levels.indexOf('warn')
}

// AttentionService 为总览上一行服务（模块）的状态，与 Overview.vue 的 services 计算结果一致
export interface AttentionService {
  id: string
  title: string
  path: string
  level: SvcLevel
  items: SummaryItem[]
}

// AttentionItem 为「需要处理的事」里的一条：某个模块摘要中处于警告或错误的一项
export interface AttentionItem {
  key: string
  moduleId: string
  title: string
  path: string
  level: 'warn' | 'error'
  label: string
  value: string
}

// attentionItems 从各模块摘要里挑出警告与错误项，错误在前、警告在后，同级保持模块原有顺序；
// 模块整体为警告/错误但没有单独标级的摘要项时（理论上不会出现），用该模块的第一项兜底，保证不漏报
export function attentionItems(services: AttentionService[]): AttentionItem[] {
  const errors: AttentionItem[] = []
  const warns: AttentionItem[] = []
  for (const s of services) {
    if (s.level !== 'warn' && s.level !== 'error') {
      continue
    }
    let found = false
    s.items.forEach((it, i) => {
      if (it.level !== 'warn' && it.level !== 'error') {
        return
      }
      found = true
      const item: AttentionItem = { key: `${s.id}:${i}`, moduleId: s.id, title: s.title, path: s.path, level: it.level, label: it.label, value: it.value }
      if (it.level === 'error') {
        errors.push(item)
      } else {
        warns.push(item)
      }
    })
    if (!found && s.items.length) {
      const it = s.items[0]
      const item: AttentionItem = { key: `${s.id}:0`, moduleId: s.id, title: s.title, path: s.path, level: s.level, label: it.label, value: it.value }
      if (s.level === 'error') {
        errors.push(item)
      } else {
        warns.push(item)
      }
    }
  }
  return [...errors, ...warns]
}

// RecentEntry 为时间线条目中总览需要的字段
export interface RecentEntry {
  time: string
  level: string
}

// recentProblems 从时间线条目里取最近的警告与错误：按时间倒序，最多 limit 条；时间无法解析的条目排在最后
export function recentProblems<T extends RecentEntry>(entries: T[], limit = 5): T[] {
  const ts = (e: T) => {
    const v = Date.parse(e.time)
    return isNaN(v) ? -Infinity : v
  }
  return entries
    .filter((e) => e.level === 'warn' || e.level === 'error')
    .slice()
    .sort((a, b) => {
      const x = ts(a)
      const y = ts(b)
      // 两个都无法解析时相等，避免 -Infinity 相减得到 NaN
      if (x === y) {
        return 0
      }
      return y > x ? 1 : -1
    })
    .slice(0, Math.max(0, limit))
}

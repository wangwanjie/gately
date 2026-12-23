// 跨模块日志查询的纯逻辑：游标拼接、合并去重与显示序号。纯函数，便于单元测试。
import type { LogEntry } from './api'

// MultiEntry 是聚合接口返回的一条日志：带所属模块，seq 为模块内序号
export interface MultiEntry extends LogEntry {
  module: string
}

export interface MultiMissing {
  module: string
  // disabled 未开启、forbidden 没有读权限、timeout 超时、unknown 不存在
  reason: string
}

export interface MultiResponse {
  entries: MultiEntry[]
  heads: Record<string, number>
  next?: string
  missing?: MultiMissing[]
  modules: string[]
}

// cursorParam 把各模块游标拼成 since 参数：module:seq,module:seq
export function cursorParam(heads: Record<string, number>): string {
  return Object.keys(heads)
    .sort()
    .map((m) => `${m}:${heads[m]}`)
    .join(',')
}

// advanceHeads 用新日志推进各模块游标（只增不减），再与响应里的水位合并
export function advanceHeads(cur: Record<string, number>, entries: MultiEntry[], heads: Record<string, number> = {}): Record<string, number> {
  const out = { ...cur }
  for (const [m, v] of Object.entries(heads)) {
    out[m] = Math.max(out[m] ?? 0, v)
  }
  for (const e of entries) {
    out[e.module] = Math.max(out[e.module] ?? 0, e.seq)
  }
  return out
}

// entryKey 是跨模块唯一的日志标识（不同模块的序号会重复）
export function entryKey(e: { module: string; seq: number }): string {
  return `${e.module}:${e.seq}`
}

// DisplayMulti 是显示用的行：seq 换成本次视图内递增的显示序号（列表、选择与分隔线都按它排序），
// 原始序号与模块保留在 origSeq、module 上，详情与前后文据此请求对应模块
export interface DisplayMulti extends MultiEntry {
  origSeq: number
}

// withDisplaySeq 给一批按时间顺序排列的新日志分配显示序号：追加在末尾时从 next 开始递增，
// 加载更早的日志时从 first 往下递减；同时按跨模块标识去重
export function withDisplaySeq(list: MultiEntry[], seen: Set<string>, start: number, dir: 1 | -1): { rows: DisplayMulti[]; end: number } {
  const fresh = list.filter((e) => !seen.has(entryKey(e)))
  const rows: DisplayMulti[] = []
  let n = start
  const ordered = dir === 1 ? fresh : [...fresh].reverse()
  for (const e of ordered) {
    seen.add(entryKey(e))
    rows.push({ ...e, origSeq: e.seq, seq: n })
    n += dir
  }
  return { rows: dir === 1 ? rows : rows.reverse(), end: n }
}

// trimHead 在实时追加后把列表限制在 max 行：裁掉头部时同时从 seen 里删掉被裁行，
// 之后按当前第一条往前翻页时这些行才能重新取回；trimmed 为 true 时调用方应把翻页游标改为从当前第一条往前
export function trimHead<T extends { module: string; origSeq: number }>(rows: T[], max: number, seen: Set<string>): { rows: T[]; trimmed: boolean } {
  if (rows.length <= max) {
    return { rows, trimmed: false }
  }
  const cut = rows.length - max
  for (let i = 0; i < cut; i++) {
    seen.delete(entryKey({ module: rows[i].module, seq: rows[i].origSeq }))
  }
  return { rows: rows.slice(cut), trimmed: true }
}

// keyPhrase 从归一化的消息模式中取最长的固定片段作为关键词（去掉 <ip>、<id>、# 等占位符），
// 点击高频错误时回填为带引号的短语，命中同一类错误
export function keyPhrase(pattern: string): string {
  const parts = pattern
    // 双引号也作分隔：回填时整段放进引号里按子串匹配，片段里不能带引号，也不能把引号换成别的字符
    .split(/<ip>|<id>|#|"/)
    .map((s) => s.trim().replace(/^[:：,，.\s]+|[:：,，.\s]+$/g, ''))
    .filter((s) => s.length >= 2)
  if (!parts.length) {
    return ''
  }
  const best = parts.reduce((a, b) => (b.length > a.length ? b : a))
  const cut = best.length > 60 ? best.slice(0, 60) : best
  return cut
}

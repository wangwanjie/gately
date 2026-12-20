// 命令面板结果行的展示逻辑：副文字拼接、同名区分、匹配高亮与匹配原因，纯函数。
import { normalize, type PaletteEntry } from './palette.ts'
import { maskSensitive } from './privacy.ts'

// Part 高亮片段：hit 为命中查询词的部分，组件里用 <b> 渲染，文字走文本节点（不用 v-html）
export interface Part {
  text: string
  hit: boolean
}

// highlightParts 把 text 按查询词切成片段，命中部分标记 hit；不区分大小写，多个词重叠时合并
export function highlightParts(text: string, query: string): Part[] {
  const words = normalize(query).split(' ').filter(Boolean)
  const lower = text.toLowerCase()
  // toLowerCase 改变了长度的极少数字符会让下标错位，此时不高亮
  if (!text || !words.length || lower.length !== text.length) {
    return [{ text, hit: false }]
  }
  const ranges: Array<[number, number]> = []
  for (const w of words) {
    let from = 0
    for (;;) {
      const i = lower.indexOf(w, from)
      if (i < 0) {
        break
      }
      ranges.push([i, i + w.length])
      from = i + w.length
    }
  }
  if (!ranges.length) {
    return [{ text, hit: false }]
  }
  ranges.sort((a, b) => a[0] - b[0])
  const merged: Array<[number, number]> = []
  for (const r of ranges) {
    const last = merged[merged.length - 1]
    if (last && r[0] <= last[1]) {
      last[1] = Math.max(last[1], r[1])
    } else {
      merged.push([r[0], r[1]])
    }
  }
  const parts: Part[] = []
  let pos = 0
  for (const [s, e] of merged) {
    if (s > pos) {
      parts.push({ text: text.slice(pos, s), hit: false })
    }
    parts.push({ text: text.slice(s, e), hit: true })
    pos = e
  }
  if (pos < text.length) {
    parts.push({ text: text.slice(pos), hit: false })
  }
  return parts
}

// matchedKeyword 在标题与副文字都没有命中查询词、只靠隐藏关键词匹配时，返回命中的关键词（用于「匹配：xxx」），否则返回空串
export function matchedKeyword(e: PaletteEntry, query: string, sub: string): string {
  const words = normalize(query).split(' ').filter(Boolean)
  if (!words.length || !e.keywords) {
    return ''
  }
  const visible = normalize(`${e.title} ${sub} ${e.sub}`)
  if (words.every((w) => visible.includes(w))) {
    return ''
  }
  const tokens = e.keywords.split(/\s+/).filter(Boolean)
  const hit = tokens.filter((tok) => words.some((w) => !visible.includes(w) && tok.toLowerCase().includes(w)))
  return [...new Set(hit)].slice(0, 2).join(' ')
}

// displaySub 生成显示用副文字：有所属对象时写成「监听 xx · 站点名」，按需掩码
export function displaySub(e: PaletteEntry, ownerLabel: (k: NonNullable<PaletteEntry['ownerKind']>) => string, mask: boolean): string {
  let s = e.sub
  if (e.ownerKind && e.owner) {
    s = [`${ownerLabel(e.ownerKind)} ${e.owner}`, e.detail].filter(Boolean).join(' · ')
  }
  return mask ? maskSensitive(s) : s
}

// disambiguate 给标题与显示副文字都相同的条目编号（返回 id -> 序号，从 2 开始），保证同名对象看起来不一样
export function disambiguate(list: Array<{ id: string; title: string; sub: string; kind: string }>): Map<string, number> {
  const seen = new Map<string, number>()
  const out = new Map<string, number>()
  for (const x of list) {
    const k = `${x.kind}\u0000${x.title}\u0000${x.sub}`
    const n = (seen.get(k) ?? 0) + 1
    seen.set(k, n)
    if (n > 1) {
      out.set(x.id, n)
    }
  }
  return out
}

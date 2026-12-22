// 终端会话连续性的纯函数：空工作区的「继续会话」、回到已开。与 Vue 无关，便于单测。
import type { SessionInfo } from './types'

// timeOf 把后端时间（ISO 字符串或 Unix 秒/毫秒）转为毫秒；无法解析时为 0
export function timeOf(v: string | number | undefined | null): number {
  if (v === undefined || v === null || v === '') {
    return 0
  }
  if (typeof v === 'number') {
    return v < 1e12 ? v * 1000 : v
  }
  const t = Date.parse(v)
  return Number.isNaN(t) ? 0 : t
}

// pickContinue 选出空工作区里展示的「继续会话」：排除本页已打开的会话，按最近活动从新到旧，最多 max 个
export function pickContinue(live: readonly SessionInfo[], openIds: readonly string[], max = 3): SessionInfo[] {
  const open = new Set(openIds.filter(Boolean))
  return live
    .filter((s) => !open.has(s.id))
    .sort((a, b) => timeOf(b.lastActive) - timeOf(a.lastActive))
    .slice(0, Math.max(0, max))
}

// ResumeTarget 为「回到已开」的去处：本页标签优先，其次服务端仍保留的会话
export type ResumeTarget = { kind: 'tab'; id: string } | { kind: 'session'; session: SessionInfo } | null

// resumeTarget 找连接 connKey 可回到的目标：本页有该连接的标签时选当前活动的那个，否则选第一个；
// 没有标签时选该连接最近活动的存活会话（本页已打开的会话不重复附着）
export function resumeTarget(
  connKey: string,
  tabs: readonly { id: string; connKey: string; sessionId: string }[],
  live: readonly SessionInfo[],
  activeId = '',
): ResumeTarget {
  const mine = tabs.filter((t) => t.connKey === connKey)
  if (mine.length) {
    const cur = mine.find((t) => t.id === activeId)
    return { kind: 'tab', id: (cur ?? mine[0]).id }
  }
  const s = pickContinue(
    live.filter((x) => x.connKey === connKey),
    tabs.map((t) => t.sessionId),
    1,
  )[0]
  return s ? { kind: 'session', session: s } : null
}

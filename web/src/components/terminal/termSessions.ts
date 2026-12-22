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

// CloseOutcome 为关闭标签的后果：
// - plain：会话已结束或尚未建立，直接关闭；
// - shared：还有其他客户端附着，关闭只断开本页，会话继续；
// - kept：断开后服务端按保留时间保留会话，关闭后提示可找回；
// - end：保留时间为 0，本页是最后一个客户端，关闭即结束会话，先确认；
// - unknown：读不到保留设置，无法确定会不会结束，先说明可能丢失再确认。
export type CloseOutcome = 'plain' | 'shared' | 'kept' | 'end' | 'unknown'

export interface CloseInput {
  status: string
  sessionId: string
  // keepAlive 为会话保留分钟数，undefined 表示设置读取失败
  keepAlive: number | undefined
  // others 为除本页之外附着的客户端数，undefined 表示没能查询
  others: number | undefined
}

// closeOutcome 判断关闭标签的后果，决定直接关闭、关闭后提示找回还是先确认
export function closeOutcome(c: CloseInput): CloseOutcome {
  if (!c.sessionId || c.status === 'ended') {
    return 'plain'
  }
  if (c.others !== undefined && c.others > 0) {
    return 'shared'
  }
  if (c.keepAlive === undefined || !Number.isFinite(c.keepAlive)) {
    return 'unknown'
  }
  return c.keepAlive > 0 ? 'kept' : 'end'
}

// ShortcutPlan 为快捷命令实际发送的内容与执行效果
export interface ShortcutPlan {
  // text 为发给终端的字节（换行统一为回车）
  text: string
  // lines 为命令行数（末尾的空行不计）
  lines: number
  // runs 为发送后会执行命令：多行（行间回车）或勾选了发送回车
  runs: boolean
}

// shortcutPlan 计算快捷命令的发送内容（与原有行为一致：换行统一为回车，勾选发送回车时末尾再加一个）。
// 多行命令即使不勾选发送回车，行间的回车也会让前面的行执行；命令自身以换行结尾时同样会执行
export function shortcutPlan(command: string, sendEnter: boolean): ShortcutPlan {
  const body = command.replace(/(\r\n|\r|\n)+$/, '')
  const lines = body ? body.split(/\r\n|\r|\n/).length : 0
  const text = command.replace(/\r?\n/g, '\r') + (sendEnter ? '\r' : '')
  return { text, lines, runs: text.includes('\r') }
}

// SendTarget 为发送前记录的目标：标签与该标签当时的连接代次（每次成功附着加一）
export interface SendTarget {
  tabId: string
  gen: number
}

// sameTarget 判断确认或异步读取剪贴板之后目标是否仍然有效：活动标签没变、连接代次没变且仍已连接。
// 目标变化时中止发送，避免把命令发到另一台主机或重连后的新会话里
export function sameTarget(before: SendTarget | null, activeId: string, now: { gen: number; status: string } | null): boolean {
  if (!before || !now) {
    return false
  }
  return before.tabId === activeId && before.gen === now.gen && now.status === 'connected'
}

// shortcutEffect 返回快捷命令发送效果的文案种类：fill 只填入，enter 发送并回车，multi 多行逐行执行
export function shortcutEffect(command: string, sendEnter: boolean): { kind: 'fill' | 'enter' | 'multi'; lines: number } {
  const p = shortcutPlan(command, sendEnter)
  if (p.lines > 1) {
    return { kind: 'multi', lines: p.lines }
  }
  return { kind: p.runs ? 'enter' : 'fill', lines: p.lines }
}

// 终端目标识别的纯函数：同名主机的尾段区分、标签可用序号、工具栏按宽度分配。与 Vue 无关，便于单测。

// 尾段最多保留的显示宽度（中日韩等全角字符计 2）：再长时省略的是名称开头，开头本身已能区分
const MAX_TAIL = 12
// 公共前缀至少这么长才算「同前缀」，差异落在前几个字符时开头始终可见，不需要拆分
const MIN_PREFIX = 3
// 名称里常见的分隔符：尾段从一整节开始（如「-02」而不是「2」）
const SEP = /[-_.\s/:@#(（[【|·]/

export interface NameParts {
  // head 为可省略的前半段（溢出时以省略号截断）
  head: string
  // tail 为始终完整显示的尾段；为空表示不需要区分
  tail: string
}

// commonPrefix 返回两个字符串的公共前缀长度（按 UTF-16 码元，不把代理对拆成两半）
function commonPrefix(a: string, b: string): number {
  const n = Math.min(a.length, b.length)
  let i = 0
  while (i < n && a.charCodeAt(i) === b.charCodeAt(i)) {
    i++
  }
  if (i > 0 && i < a.length && /[\uDC00-\uDFFF]/.test(a[i])) {
    i--
  }
  return i
}

// visualWidth 估算显示宽度：全角字符（中日韩、全角符号）计 2，其余计 1
function visualWidth(s: string): number {
  let w = 0
  for (const ch of s) {
    w += /[\u2E80-\uFFEF]/.test(ch) ? 2 : 1
  }
  return w
}

// sectionStart 从差异位置 d 往前退到最近的分隔符，让尾段从一整节开始（分隔符本身留在尾段里）；
// d 处本身就是分隔符时不退
function sectionStart(name: string, d: number): number {
  if (SEP.test(name[d])) {
    return d
  }
  let i = d
  while (i > 0 && !SEP.test(name[i - 1])) {
    i--
  }
  return i > 0 ? i - 1 : d
}

// splitDistinct 把 name 拆成「可省略的前半段 + 必须显示的尾段」，让同前缀的名称在截断后仍能区分，
// 例如「生产-广州-边缘网关-01」与「-02」显示为「生产-广州…-01」「生产-广州…-02」。
// others 为同一列表中的其他名称。与每个同前缀名称（公共前缀不少于 MIN_PREFIX）的差异位置从后往前看：
// 尾段在宽度上限内尽量覆盖更多差异；更靠前的差异落在前半段开头，本身可见。完全相同的名称无法区分，忽略。
export function splitDistinct(name: string, others: readonly string[]): NameParts {
  const diffs = new Set<number>()
  for (const o of others) {
    if (o === name) {
      continue
    }
    const c = commonPrefix(name, o)
    // c 等于本名长度表示本名是别人的前缀，短名称本身完整可见
    if (c >= MIN_PREFIX && c < name.length) {
      diffs.add(c)
    }
  }
  let start = -1
  for (const d of [...diffs].sort((x, y) => y - x)) {
    const s = sectionStart(name, d)
    if (visualWidth(name.slice(s)) <= MAX_TAIL) {
      start = s
      continue
    }
    // 整节放不下时只从差异处开始
    if (visualWidth(name.slice(d)) <= MAX_TAIL) {
      start = d
    }
    break
  }
  // 前半段比尾段还短时名称本身不长，整名显示即可；尾段不缩小，过宽会挤占标签与侧栏
  if (start < MIN_PREFIX || visualWidth(name.slice(0, start)) < visualWidth(name.slice(start))) {
    return { head: name, tail: '' }
  }
  return { head: name.slice(0, start), tail: name.slice(start) }
}

// titleWithIndex 返回同一连接第 n 个标签的标题：第 1 个用原名，之后为「名称 (n)」
export function titleWithIndex(base: string, n: number): string {
  return n <= 1 ? base : `${base} (${n})`
}

// nextTitle 按现存标题找最小可用序号：同一连接开了 3 个、关掉中间的再开时补回「(2)」，而不是重复的「(3)」。
// titles 为当前所有标签的标题（含改过名的标签，改名后的标题不占序号）。
export function nextTitle(base: string, titles: readonly string[]): string {
  const used = new Set(titles)
  for (let n = 1; ; n++) {
    const title = titleWithIndex(base, n)
    if (!used.has(title)) {
      return title
    }
  }
}

export interface ToolGroup {
  key: string
  // width 为该组实际占用的宽度（含与前一组的间距）
  width: number
}

// fitToolbar 按工作区实际宽度决定哪些可选工具组直接显示，其余收进「更多」。
// avail 为工具栏可用宽度，fixed 为常驻按钮（文件、查找、粘贴、全屏）的总宽度，more 为「更多」按钮宽度；
// groups 为可选组的宽度，priority 为空间不足时的保留顺序（靠前的先保留）。
// 返回直接显示的组键集合；全部放得下时不需要「更多」按钮。
export function fitToolbar(avail: number, fixed: number, more: number, groups: readonly ToolGroup[], priority: readonly string[]): Set<string> {
  const all = groups.reduce((s, g) => s + Math.max(0, g.width), 0)
  if (fixed + all <= avail) {
    return new Set(groups.map((g) => g.key))
  }
  const shown = new Set<string>()
  let used = fixed + more
  const order = [...groups].sort((a, b) => rank(a.key) - rank(b.key))
  for (const g of order) {
    const w = Math.max(0, g.width)
    if (used + w > avail) {
      // 按优先级逐个保留：前面的放不下时不跳过去放后面更小的组，保持「越重要越先出现」的可预期顺序
      break
    }
    used += w
    shown.add(g.key)
  }
  return shown

  function rank(key: string): number {
    const i = priority.indexOf(key)
    return i < 0 ? priority.length : i
  }
}

// splitReplaceIndex 返回分屏已满时被替换的窗格下标：优先替换当前聚焦的窗格，找不到时替换最后一个
export function splitReplaceIndex(splitIds: readonly string[], activeId: string): number {
  const i = splitIds.indexOf(activeId)
  return i < 0 ? splitIds.length - 1 : i
}

// matchTab 判断搜索词是否命中任一字段：按空白分词，每个词都要在某个字段里出现（不区分大小写）
export function matchTab(query: string, fields: readonly string[]): boolean {
  const words = query.trim().toLowerCase().split(/\s+/).filter(Boolean)
  if (!words.length) {
    return true
  }
  const hay = fields.join('\n').toLowerCase()
  return words.every((w) => hay.includes(w))
}

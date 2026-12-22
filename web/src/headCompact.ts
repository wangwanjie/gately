// 页头紧凑模式：桌面宽度下页头操作区放不下一行时（窄窗口、德语等长文案语言），
// 次要按钮（非主色、带图标）只显示图标，文字改为读屏可读的隐藏文字，并补上悬停提示；主按钮始终保留文字。
// 判断依据是实际是否折行，放得下时完全不改变外观。

// 子元素顶端相差超过该值视为换到了下一行（按钮高 32px，同一行内因对齐不同最多差几像素）
const ROW_TOLERANCE = 6

// wraps 判断一组子元素是否排成了多行：取每个子元素的顶端位置，与第一个比较
export function wraps(tops: number[], tolerance = ROW_TOLERANCE): boolean {
  if (tops.length < 2) {
    return false
  }
  const first = tops[0]
  return tops.some((top) => top - first > tolerance)
}

// AUTO_TITLE 标记由紧凑模式补上的悬停提示，退出紧凑模式时只移除这些，不动页面自己设置的 title
export const AUTO_TITLE = 'data-g-auto-title'

// collapsibleButtons 返回操作区里会被收成图标的按钮：非主色、带图标、有文字
export function collapsibleButtons(actions: ParentNode): HTMLElement[] {
  const out: HTMLElement[] = []
  actions.querySelectorAll<HTMLElement>('.el-button:not(.el-button--primary)').forEach((btn) => {
    if (btn.querySelector(':scope > .el-icon') && (btn.textContent ?? '').trim()) {
      out.push(btn)
    }
  })
  return out
}

// setAutoTitles 在紧凑模式下给没有 title 的按钮补上其文字作为悬停提示；on 为 false 时移除补上的提示
export function setAutoTitles(buttons: HTMLElement[], on: boolean): void {
  for (const btn of buttons) {
    if (on) {
      if (!btn.getAttribute('title')) {
        btn.setAttribute('title', (btn.textContent ?? '').trim())
        btn.setAttribute(AUTO_TITLE, '1')
      }
    } else if (btn.hasAttribute(AUTO_TITLE)) {
      btn.removeAttribute('title')
      btn.removeAttribute(AUTO_TITLE)
    }
  }
}

// childTops 读取操作区直接子元素的顶端位置（不可见的子元素跳过）
function childTops(actions: HTMLElement): number[] {
  const tops: number[] = []
  for (const el of Array.from(actions.children)) {
    const r = (el as HTMLElement).getBoundingClientRect()
    if (r.width > 0 && r.height > 0) {
      tops.push(r.top)
    }
  }
  return tops
}

// applyCompact 先按完整文字排版检查是否折行，折行时进入紧凑模式；返回是否处于紧凑模式。
// enabled 为 false（手机布局有自己的排版）时总是退出紧凑模式。
export function applyCompact(actions: HTMLElement, enabled: boolean): boolean {
  const buttons = collapsibleButtons(actions)
  actions.classList.remove('is-compact')
  setAutoTitles(buttons, false)
  if (!enabled || buttons.length === 0) {
    return false
  }
  // 去掉紧凑样式后同步读取位置，浏览器会按完整文字重新排版
  if (!wraps(childTops(actions))) {
    return false
  }
  actions.classList.add('is-compact')
  setAutoTitles(buttons, true)
  return true
}

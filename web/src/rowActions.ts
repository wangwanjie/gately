// 列表卡片行内操作的拆分规则（RowActions 组件使用，纯函数便于单元测试）。

// MOBILE_INLINE_MAX 为手机上不收起时最多直接显示的操作数（UI 规范：行内操作超过 2 个时用「更多」）
export const MOBILE_INLINE_MAX = 2

interface ActionLike {
  primary?: boolean
}

// splitRowActions 把操作分成直接显示（inline）与收进「更多」（folded）两组，组内保持原有顺序：
// 桌面端全部直接显示；手机端不超过 MOBILE_INLINE_MAX 个时全部直接显示，否则只显示 primary 的，
// 没有任何 primary 时显示第一个，避免操作栏只剩「更多」。
export function splitRowActions<T extends ActionLike>(items: readonly T[], mobile: boolean): { inline: T[]; folded: T[] } {
  if (!mobile || items.length <= MOBILE_INLINE_MAX) {
    return { inline: [...items], folded: [] }
  }
  let inline = items.filter((x) => x.primary)
  if (!inline.length) {
    inline = [items[0]]
  }
  return { inline, folded: items.filter((x) => !inline.includes(x)) }
}

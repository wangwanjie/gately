// 手机底部抽屉避让软键盘。
//
// Android Chrome 默认软键盘只缩小可视视口（visualViewport），布局视口不变，
// 贴在布局视口底部的抽屉（如粘贴面板）会整块落在键盘后面，发送按钮点不到。
// 键盘弹出时把抽屉下边缘抬到可视视口底部，并把最大高度限制在可视视口内，内容超出时在抽屉内滚动。

export interface LiftInput {
  // 布局视口高度（window.innerHeight）
  layoutHeight: number
  // 可视视口相对布局视口的上偏移与高度
  vvTop: number
  vvHeight: number
  keyboardOpen: boolean
}

// sheetLiftStyle 返回抽屉需要的内联样式；键盘未弹出或数据异常时返回空对象，保持原样
export function sheetLiftStyle(i: LiftInput): Record<string, string> {
  if (!i.keyboardOpen || i.vvHeight <= 0 || i.layoutHeight <= 0) {
    return {}
  }
  const bottom = Math.max(0, Math.round(i.layoutHeight - (i.vvTop + i.vvHeight)))
  return { bottom: `${bottom}px`, maxHeight: `${Math.round(i.vvHeight)}px` }
}

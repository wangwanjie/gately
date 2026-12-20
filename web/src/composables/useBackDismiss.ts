// 页面内「临时状态」的 Esc 与浏览器返回退出：批量、排序等模式进入时压入一个层，
// 用户按 Esc 或浏览器返回时退出最上层；有弹窗或下拉框打开时先关闭弹窗，不退出模式。
//
// 实现方式：进入模式时在浏览器历史里追加一条地址相同的记录（带层标记）。
// - 浏览器返回弹出这条记录，popstate 里退出模式；页面地址不变，路由只做一次同地址的空导航。
// - 通过界面按钮退出时，用路由历史的 go(-1, false) 撤掉这条记录，并暂停路由的 popstate 处理，
//   避免多出一条需要多按一次返回的历史记录。
// - 模式中跳到其他页面时，路由前置守卫先撤掉层记录再导航（见 releaseLayersForNavigation）。
import { getCurrentScope, onScopeDispose } from 'vue'

// LAYER_KEY 为写入 history.state 的层标记字段名
export const LAYER_KEY = '__gatelyLayer'

// RouterHistoryLike 为路由历史对象中用到的部分（vue-router 的 RouterHistory 满足此接口）
export interface RouterHistoryLike {
  go(delta: number, triggerListeners?: boolean): void
}

interface Layer {
  id: number
  dismiss: () => void
}

const stack: Layer[] = []
let nextId = 1
let routerHistory: RouterHistoryLike | null = null
let listening = false
// pendingPops 为本模块主动发起、需要在 popstate 中忽略的返回次数
let pendingPops = 0
// popWaiters 在下一次 popstate 到达时调用（导航前撤掉层记录要等返回完成）
let popWaiters: Array<() => void> = []

function hasWindow(): boolean {
  return typeof window !== 'undefined' && typeof history !== 'undefined'
}

// currentLayerId 返回当前历史记录上的层标记，没有时为 0
function currentLayerId(): number {
  const st = history.state as Record<string, unknown> | null
  const id = st ? st[LAYER_KEY] : undefined
  return typeof id === 'number' ? id : 0
}

// pushEntry 追加一条地址相同、带层标记的历史记录；保留路由写入的状态字段
function pushEntry(id: number) {
  const st = (history.state as Record<string, unknown> | null) ?? {}
  history.pushState({ ...st, [LAYER_KEY]: id }, '')
}

// popEntry 撤掉当前的层记录：优先用路由历史并暂停路由处理，未接入路由时直接后退
function popEntry() {
  pendingPops++
  if (routerHistory) {
    routerHistory.go(-1, false)
  } else {
    history.back()
  }
}

// isShown 判断元素是否正在显示（Element Plus 的弹窗与下拉框关闭后以 display: none 留在页面中）
function isShown(el: Element): boolean {
  if (!(el instanceof HTMLElement)) {
    return false
  }
  if (el.getClientRects().length === 0) {
    return false
  }
  return getComputedStyle(el).display !== 'none'
}

// OVERLAY_SELECTOR 为需要先关闭的弹层：对话框、抽屉、确认框、下拉选择、日期与下拉菜单
const OVERLAY_SELECTOR = '.el-overlay, .el-select__popper, .el-select-dropdown, .el-picker__popper, .el-dropdown__popper, .el-autocomplete__popper, .el-cascader__dropdown'

// overlayOpen 判断页面上是否有打开的弹窗或下拉框
export function overlayOpen(): boolean {
  if (typeof document === 'undefined') {
    return false
  }
  for (const el of document.querySelectorAll(OVERLAY_SELECTOR)) {
    if (isShown(el)) {
      return true
    }
  }
  return false
}

// closeTopOverlay 模拟按下 Esc，交给 Element Plus 关闭最上层的弹窗（会经过弹窗自己的关闭前确认）
function closeTopOverlay() {
  const target = document.activeElement ?? document.body
  target.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true, cancelable: true }))
}

function onPopState() {
  const waiters = popWaiters
  popWaiters = []
  for (const w of waiters) {
    w()
  }
  if (pendingPops > 0) {
    pendingPops--
    return
  }
  const top = stack[stack.length - 1]
  if (!top) {
    return
  }
  // 前进回到了本层的记录上，不是退出
  if (currentLayerId() === top.id) {
    return
  }
  // 有弹窗时先关弹窗，并补回本层的记录，下次返回才退出模式
  if (overlayOpen()) {
    pushEntry(top.id)
    closeTopOverlay()
    return
  }
  stack.pop()
  top.dismiss()
}

function onKeydown(e: KeyboardEvent) {
  if (e.key !== 'Escape' || e.defaultPrevented || e.isComposing) {
    return
  }
  const top = stack[stack.length - 1]
  if (!top || overlayOpen()) {
    return
  }
  close(top.id)
  top.dismiss()
}

function ensureListeners() {
  if (listening || !hasWindow()) {
    return
  }
  listening = true
  window.addEventListener('popstate', onPopState)
  window.addEventListener('keydown', onKeydown)
}

function removeListenersIfIdle() {
  if (!listening || stack.length > 0 || pendingPops > 0) {
    return
  }
  listening = false
  window.removeEventListener('popstate', onPopState)
  window.removeEventListener('keydown', onKeydown)
}

// close 移除指定层；popHistory 为 true 且它的历史记录仍是当前记录时一并撤掉
function close(id: number, popHistory = true) {
  const i = stack.findIndex((l) => l.id === id)
  if (i < 0) {
    return
  }
  stack.splice(i, 1)
  if (popHistory && hasWindow() && currentLayerId() === id) {
    popEntry()
  }
  removeListenersIfIdle()
}

// setLayerHistory 由 router.ts 在创建路由后调用，接入路由历史以便撤掉层记录时不触发导航
export function setLayerHistory(h: RouterHistoryLike | null) {
  routerHistory = h
}

// releaseLayersForNavigation 供路由前置守卫调用：跳到其他页面前退出所有层并撤掉层记录，
// 等返回完成后再继续导航，避免目标页面的记录压在层记录之上、之后多按一次返回。
export async function releaseLayersForNavigation(timeoutMs = 400): Promise<void> {
  if (!hasWindow() || stack.length === 0) {
    return
  }
  const layers = stack.splice(0, stack.length)
  for (const l of layers.reverse()) {
    l.dismiss()
  }
  if (currentLayerId() === 0) {
    removeListenersIfIdle()
    return
  }
  // 等待本次返回的 popstate；浏览器没有触发时超时继续
  await new Promise<void>((resolve) => {
    const timer = setTimeout(resolve, timeoutMs)
    popWaiters.push(() => {
      clearTimeout(timer)
      resolve()
    })
    popEntry()
  })
  removeListenersIfIdle()
}

// layerDepth 返回当前层数（测试与调试用）
export function layerDepth(): number {
  return stack.length
}

// useBackDismiss 返回 open/close：open 在进入模式时调用，close 在通过界面退出模式时调用。
// dismiss 为 Esc 或浏览器返回触发的退出回调，调用时层已移除，回调里再调用 close 无副作用。
export function useBackDismiss(dismiss: () => void) {
  let id = 0

  function open() {
    if (id || !hasWindow()) {
      return
    }
    id = nextId++
    const layerId = id
    stack.push({
      id: layerId,
      dismiss: () => {
        if (id === layerId) {
          id = 0
        }
        dismiss()
      },
    })
    ensureListeners()
    pushEntry(layerId)
  }

  function closeLayer(popHistory = true) {
    if (!id) {
      return
    }
    const layerId = id
    id = 0
    close(layerId, popHistory)
  }

  // 组件卸载时只移除本层，不再后退：跳到其他页面时路由守卫已撤掉记录；
  // 同一页面重新挂载（如全局搜索跳到同页另一处）时紧接着会有路由导航，此时后退会与导航竞争，宁可留下一条同地址记录
  if (getCurrentScope()) {
    onScopeDispose(() => closeLayer(false))
  }
  return { open, close: () => closeLayer(), active: () => id !== 0 }
}

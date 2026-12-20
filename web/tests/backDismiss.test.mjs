// 批量与排序模式的 Esc、浏览器返回退出：层记录、弹窗优先、导航前撤记录与卸载。node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { registerHooks } from 'node:module'
import { effectScope } from 'vue'

// ---------- 模拟浏览器：历史栈、popstate、键盘事件与弹层 ----------
class FakeKeyboardEvent extends Event {
  constructor(type, init = {}) {
    super(type, init)
    this.key = init.key ?? ''
    this.code = init.code ?? ''
    this.isComposing = !!init.isComposing
  }
}
class FakeElement extends EventTarget {
  constructor(shown = true) {
    super()
    this.shown = shown
  }
  getClientRects() {
    return this.shown ? [{}] : []
  }
}
const win = new EventTarget()
const entries = [{ state: { position: 0 } }]
let index = 0
const hist = {
  get state() {
    return entries[index].state
  },
  get length() {
    return entries.length
  },
  pushState(state) {
    entries.splice(index + 1)
    entries.push({ state })
    index++
  },
  // 浏览器的后退是异步的：下一轮事件循环才触发 popstate
  back() {
    setTimeout(() => {
      if (index > 0) {
        index--
        win.dispatchEvent(new Event('popstate'))
      }
    }, 0)
  },
}
// 路由历史：go(-1, false) 暂停路由自身的处理后后退
const routerHist = { calls: [], go(delta, trigger) { this.calls.push([delta, trigger]); hist.back() } }
const overlays = []
const escSeen = []
const body = new FakeElement()
body.addEventListener('keydown', (e) => escSeen.push(e.key))
globalThis.window = win
globalThis.history = hist
globalThis.HTMLElement = FakeElement
globalThis.KeyboardEvent = FakeKeyboardEvent
globalThis.getComputedStyle = (el) => ({ display: el.shown ? 'block' : 'none' })
globalThis.document = { activeElement: null, body, querySelectorAll: () => overlays }

const stubs = {
  'vue-i18n': 'export const useI18n = () => ({ t: (k) => k })',
  'element-plus': 'export const ElMessage = { info() {} }; export const ElMessageBox = { confirm: async () => {} }',
  '../api': 'export const api = {}',
}
registerHooks({
  resolve(specifier, context, next) {
    if (context.parentURL?.includes('/src/') && stubs[specifier]) {
      return { url: 'data:text/javascript,' + encodeURIComponent(stubs[specifier]), shortCircuit: true }
    }
    if (specifier.startsWith('.') && !/\.\w+$/.test(specifier) && context.parentURL?.includes('/src/')) {
      return next(specifier + '.ts', context)
    }
    return next(specifier, context)
  },
})
const { LAYER_KEY, layerDepth, releaseLayersForNavigation, setLayerHistory, useBackDismiss } = await import('../src/composables/useBackDismiss.ts')
const { useSortSelect } = await import('../src/composables/useGroupSort.ts')

const tick = () => new Promise((r) => setTimeout(r, 5))
const esc = () => win.dispatchEvent(new FakeKeyboardEvent('keydown', { key: 'Escape', code: 'Escape', cancelable: true }))
// userBack 模拟用户点浏览器返回
async function userBack() {
  hist.back()
  await tick()
}

function reset() {
  overlays.length = 0
  escSeen.length = 0
  routerHist.calls = []
}

test('进入模式追加同地址的层记录，浏览器返回退出模式且不留多余记录', async () => {
  reset()
  setLayerHistory(routerHist)
  const scope = effectScope()
  const sel = scope.run(() => useSortSelect())
  const before = entries.length
  sel.setMode('batch')
  assert.equal(entries.length, before + 1)
  assert.equal(typeof hist.state[LAYER_KEY], 'number')
  assert.equal(hist.state.position, 0, '保留路由写入的状态字段')
  await userBack()
  assert.equal(sel.batchMode.value, false)
  assert.equal(layerDepth(), 0)
  assert.equal(hist.state[LAYER_KEY], undefined)
  assert.equal(routerHist.calls.length, 0, '返回已弹出记录，不再额外后退')
  scope.stop()
})

test('Esc 退出模式并撤掉层记录；输入法组合中的 Esc 与已处理的 Esc 不退出', async () => {
  reset()
  const scope = effectScope()
  const sel = scope.run(() => useSortSelect())
  sel.setMode('sort')
  win.dispatchEvent(new FakeKeyboardEvent('keydown', { key: 'Escape', isComposing: true }))
  assert.equal(sel.sortMode.value, true)
  const handled = new FakeKeyboardEvent('keydown', { key: 'Escape', cancelable: true })
  handled.preventDefault()
  win.dispatchEvent(handled)
  assert.equal(sel.sortMode.value, true)
  esc()
  assert.equal(sel.sortMode.value, false)
  assert.deepEqual(routerHist.calls, [[-1, false]], '用路由历史后退并暂停路由处理')
  await tick()
  assert.equal(hist.state[LAYER_KEY], undefined)
  scope.stop()
})

test('有弹窗时 Esc 交给弹窗，返回先关弹窗并补回记录，再次返回才退出模式', async () => {
  reset()
  const scope = effectScope()
  const sel = scope.run(() => useSortSelect())
  sel.setMode('batch')
  const dialog = new FakeElement(true)
  overlays.push(dialog)
  esc()
  assert.equal(sel.batchMode.value, true, '弹窗打开时 Esc 不退出模式')
  await userBack()
  assert.equal(sel.batchMode.value, true)
  assert.deepEqual(escSeen, ['Escape'], '向弹窗发送 Esc 关闭最上层')
  assert.equal(typeof hist.state[LAYER_KEY], 'number', '补回层记录')
  // 弹窗关闭后（display: none 留在页面中）再返回才退出
  dialog.shown = false
  await userBack()
  assert.equal(sel.batchMode.value, false)
  scope.stop()
})

test('通过「完成」退出时撤掉记录，撤记录引起的 popstate 不影响其他层', async () => {
  reset()
  const scope = effectScope()
  const outer = scope.run(() => useBackDismiss(() => outerClosed++))
  let outerClosed = 0
  const sel = scope.run(() => useSortSelect())
  outer.open()
  sel.setMode('batch')
  assert.equal(layerDepth(), 2)
  sel.setMode('')
  await tick()
  assert.equal(layerDepth(), 1)
  assert.equal(outerClosed, 0, '撤掉内层记录不会让外层退出')
  // 再次返回退出外层
  await userBack()
  assert.equal(outerClosed, 1)
  assert.equal(layerDepth(), 0)
  scope.stop()
})

test('跳到其他页面前退出全部层并等待撤掉记录；没有层时立即返回', async () => {
  reset()
  const scope = effectScope()
  const sel = scope.run(() => useSortSelect())
  sel.setMode('batch')
  const depthBefore = index
  await releaseLayersForNavigation()
  assert.equal(sel.batchMode.value, false)
  assert.equal(index, depthBefore - 1, '导航前已回到原记录')
  assert.equal(layerDepth(), 0)
  const t0 = Date.now()
  await releaseLayersForNavigation()
  assert.ok(Date.now() - t0 < 50)
  scope.stop()
})

test('浏览器没有触发 popstate 时超时继续导航', async () => {
  reset()
  const scope = effectScope()
  const sel = scope.run(() => useSortSelect())
  sel.setMode('batch')
  setLayerHistory({ go() {} })
  const t0 = Date.now()
  await releaseLayersForNavigation(30)
  assert.ok(Date.now() - t0 >= 25)
  assert.equal(sel.batchMode.value, false)
  // 恢复：手动弹掉残留的层记录，并消耗掉本模块等待忽略的那次返回
  setLayerHistory(routerHist)
  hist.back()
  await tick()
  scope.stop()
})

test('组件卸载只移除层，不再后退（避免与紧接着的导航竞争）', async () => {
  reset()
  const scope = effectScope()
  const sel = scope.run(() => useSortSelect())
  sel.setMode('sort')
  const at = index
  scope.stop()
  await tick()
  assert.equal(layerDepth(), 0)
  assert.equal(index, at, '卸载不后退')
  assert.equal(routerHist.calls.length, 0)
  // 之后的返回落在残留记录上，没有层可退出，也不报错
  await userBack()
  assert.equal(layerDepth(), 0)
})

test('切换模式（批量 ↔ 排序）不重复追加记录', async () => {
  reset()
  const scope = effectScope()
  const sel = scope.run(() => useSortSelect())
  const before = entries.length
  const at = index
  sel.setMode('batch')
  sel.setMode('sort')
  assert.equal(index, at + 1)
  assert.equal(layerDepth(), 1)
  sel.setMode('')
  await tick()
  assert.equal(index, at)
  assert.ok(entries.length >= before)
  scope.stop()
})

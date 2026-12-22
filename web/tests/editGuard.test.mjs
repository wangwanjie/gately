// 编辑弹窗未保存保护：快照深比较与 useEditGuard 的关闭、保存、竞态与路由离开分支。node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { registerHooks } from 'node:module'
import { effectScope, nextTick, ref } from 'vue'

// 只替换确认框、语言与路由，实际运行快照比较与关闭流程。
// confirmDiscard 由各用例设置：返回 Promise，resolve 表示放弃修改，reject 表示取消
const stubs = {
  'element-plus': 'export const ElMessageBox = { confirm: (...a) => { globalThis.confirmCalls.push(a); return globalThis.confirmDiscard() } }',
  '../i18n': 'export const t = (k) => k',
  'vue-router': 'export const onBeforeRouteLeave = (fn) => { globalThis.leaveGuards.push(fn) }',
  '../secrets': "export const SECRET_MASK = '********'",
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
globalThis.confirmCalls = []
globalThis.leaveGuards = []
globalThis.confirmDiscard = () => Promise.resolve()
const { snapshot, sameValue, isDirty, maskRevealed } = await import('../src/editGuard.ts')
const { useEditGuard, noteRevealedSecret } = await import('../src/composables/useEditGuard.ts')

// settle 等待快照生成（打开后两个 tick）与确认框结果
async function settle() {
  for (let i = 0; i < 4; i++) {
    await nextTick()
  }
}

function setup(extra = {}) {
  globalThis.confirmCalls = []
  globalThis.leaveGuards = []
  const scope = effectScope()
  const visible = ref(false)
  const editing = ref({ name: 'a', list: [1, 2], nested: { on: true } })
  const guard = scope.run(() => useEditGuard({ visible, value: () => editing.value, ...extra }))
  return { scope, visible, editing, guard }
}

test('快照：键顺序与 undefined 字段不影响结果，数组顺序、数值与类型变化计为修改', () => {
  assert.ok(sameValue({ a: 1, b: { c: 2, d: undefined } }, { b: { c: 2 }, a: 1 }))
  assert.ok(!sameValue([1, 2], [2, 1]))
  assert.ok(!sameValue({ a: 1 }, { a: '1' }))
  assert.ok(!sameValue({ a: 0 }, { a: null }))
  assert.ok(sameValue({ a: null }, { a: undefined }), 'null 与缺省视为相同（表单清空后的两种写法）')
  assert.ok(!sameValue({ n: NaN }, { n: null }))
  assert.ok(!sameValue({ n: Infinity }, { n: -Infinity }))
  assert.ok(sameValue({ d: new Date(5) }, { d: new Date(5) }))
  assert.ok(!sameValue({ d: new Date(5) }, { d: new Date(6) }))
  assert.ok(sameValue(new Set([1, 2]), new Set([1, 2])))
  assert.ok(!sameValue(new Map([['a', 1]]), new Map([['a', 2]])))
  assert.ok(sameValue({ f: () => 1, a: 1 }, { a: 1 }), '函数字段忽略')
})

test('快照：循环引用不死循环，同一对象出现在两个分支不算循环', () => {
  const a = { name: 'x' }
  a.self = a
  assert.equal(typeof snapshot(a), 'string')
  const shared = { v: 1 }
  assert.ok(sameValue({ x: shared, y: shared }, { x: { v: 1 }, y: { v: 1 } }))
})

test('isDirty：没有快照时不算修改；已揭示的密钥明文按占位符比较', () => {
  assert.equal(isDirty(null, { a: 1 }), false)
  const base = snapshot({ token: '********', name: 'n' })
  assert.equal(isDirty(base, { token: 'secret-1', name: 'n' }), true)
  const map = maskRevealed(new Set(['secret-1']), '********')
  assert.equal(isDirty(base, { token: 'secret-1', name: 'n' }, map), false)
  assert.equal(isDirty(base, { token: 'secret-2', name: 'n' }, map), true, '改成别的值仍是修改')
  assert.equal(maskRevealed(new Set(), '********'), undefined)
  assert.equal(map(''), '', '空串不替换')
})

test('未修改时 Esc/遮罩/关闭按钮直接关闭，不弹确认', async () => {
  const { scope, visible, guard } = setup({ leaveGuard: false })
  visible.value = true
  await settle()
  let closed = false
  await guard.beforeClose(() => {
    closed = true
  })
  assert.ok(closed)
  assert.equal(globalThis.confirmCalls.length, 0)
  scope.stop()
})

test('有修改时询问：取消保留弹窗与修改，确认后关闭', async () => {
  const { scope, visible, editing, guard } = setup({ leaveGuard: false })
  visible.value = true
  await settle()
  editing.value.list.push(3)
  assert.equal(guard.dirty.value, true)
  globalThis.confirmDiscard = () => Promise.reject(new Error('cancel'))
  let closed = false
  await guard.beforeClose(() => {
    closed = true
  })
  assert.equal(closed, false)
  assert.deepEqual(editing.value.list, [1, 2, 3], '取消后修改仍在')
  assert.equal(globalThis.confirmCalls[0][0], 'editGuard.closeConfirm')
  globalThis.confirmDiscard = () => Promise.resolve()
  assert.equal(await guard.close(), true)
  assert.equal(visible.value, false)
  scope.stop()
})

test('改回原值不算修改；保存成功直接关闭不询问；保存失败保持打开并保留修改', async () => {
  const { scope, visible, editing, guard } = setup({ leaveGuard: false })
  visible.value = true
  await settle()
  editing.value.name = 'b'
  editing.value.name = 'a'
  assert.equal(guard.dirty.value, false)
  // 模拟保存失败：页面不关闭弹窗，修改仍然算未保存
  editing.value.name = 'c'
  assert.equal(guard.dirty.value, true)
  assert.equal(visible.value, true)
  // 保存成功：页面直接关闭，不经过确认
  visible.value = false
  await settle()
  assert.equal(guard.dirty.value, false)
  assert.equal(globalThis.confirmCalls.length, 0)
  scope.stop()
})

test('快照在打开后生成：打开时的默认值规范化不算修改；快速关闭再打开以最后一次为准', async () => {
  const { scope, visible, editing, guard } = setup({ leaveGuard: false })
  visible.value = true
  // 模拟表单组件挂载时补默认值（同一 tick 内）
  editing.value.nested.port = 80
  await settle()
  assert.equal(guard.dirty.value, false)
  // 关闭后立即换内容再打开：上一轮排队的快照不覆盖本轮
  visible.value = false
  editing.value = { name: 'other' }
  visible.value = true
  await settle()
  assert.equal(guard.dirty.value, false)
  editing.value.name = 'changed'
  assert.equal(guard.dirty.value, true)
  scope.stop()
})

test('连续触发关闭共用一个确认框；只读查看不保护', async () => {
  const { scope, visible, editing, guard } = setup({ leaveGuard: false })
  visible.value = true
  await settle()
  editing.value.name = 'z'
  let release
  globalThis.confirmDiscard = () => new Promise((r) => (release = r))
  let closes = 0
  const p1 = guard.beforeClose(() => closes++)
  const p2 = guard.beforeClose(() => closes++)
  release()
  await Promise.all([p1, p2])
  assert.equal(globalThis.confirmCalls.length, 1, '同时触发只弹一次')
  assert.equal(closes, 2)
  scope.stop()

  const ro = setup({ leaveGuard: false, disabled: () => true })
  ro.visible.value = true
  await settle()
  ro.editing.value.name = 'ro'
  assert.equal(ro.guard.dirty.value, false)
  globalThis.confirmDiscard = () => Promise.resolve()
  ro.scope.stop()
})

test('查看密钥（取回明文）不算修改，编辑其他字段仍算；rebase 以当前内容为新快照', async () => {
  const { scope, visible, editing, guard } = setup({ leaveGuard: false })
  editing.value = { token: '********', name: 'n' }
  visible.value = true
  await settle()
  noteRevealedSecret('plain-xyz')
  editing.value.token = 'plain-xyz'
  assert.equal(guard.dirty.value, false)
  editing.value.name = 'm'
  assert.equal(guard.dirty.value, true)
  guard.rebase()
  assert.equal(guard.dirty.value, false)
  visible.value = false
  scope.stop()
  // 弹窗全部关闭后清空已揭示的明文：再打开时同一明文视为修改
  const again = setup({ leaveGuard: false })
  again.editing.value = { token: '********' }
  again.visible.value = true
  await settle()
  again.editing.value.token = 'plain-xyz'
  assert.equal(again.guard.dirty.value, true)
  again.scope.stop()
})

test('路由离开：有修改时询问，取消则留在页面；未打开弹窗直接放行', async () => {
  const { scope, visible, editing } = setup()
  assert.equal(globalThis.leaveGuards.length, 1)
  const leave = globalThis.leaveGuards[0]
  assert.equal(await leave(), true, '弹窗未打开')
  visible.value = true
  await settle()
  editing.value.name = 'q'
  globalThis.confirmDiscard = () => Promise.reject(new Error('cancel'))
  assert.equal(await leave(), false)
  assert.equal(globalThis.confirmCalls.at(-1)[0], 'common.leaveConfirm')
  globalThis.confirmDiscard = () => Promise.resolve()
  assert.equal(await leave(), true)
  scope.stop()
})

test('confirm 选项替换放弃确认：返回 false 时保持打开与内容，返回 true 才关闭；未修改时不询问', async () => {
  let asked = 0
  let answer = false
  const { scope, visible, editing, guard } = setup({ leaveGuard: false, confirm: async () => { asked++; return answer } })
  visible.value = true
  await settle()
  assert.equal(await guard.close(), true)
  assert.equal(asked, 0, '未修改不询问')
  visible.value = true
  await settle()
  editing.value = { ...editing.value, name: 'b' }
  assert.equal(await guard.close(), false)
  assert.equal(visible.value, true)
  assert.equal(editing.value.name, 'b')
  assert.equal(globalThis.confirmCalls.length, 0, '不走通用确认框')
  answer = true
  assert.equal(await guard.close(), true)
  assert.equal(visible.value, false)
  assert.equal(asked, 2)
  scope.stop()
})

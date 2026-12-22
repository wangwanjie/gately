// 弹出层视口留白：默认值包装、调用方优先、共享属性定义只包装一次，以及真实 Element Plus 组件被覆盖。
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { VIEWPORT_PADDING, applyViewportPadding, withViewportPadding } from '../src/popperPadding.ts'

test('withViewportPadding 追加 preventOverflow 与 flip 的视口边距', () => {
  const out = withViewportPadding(undefined)
  assert.deepEqual(out.modifiers, [
    { name: 'preventOverflow', options: { padding: VIEWPORT_PADDING } },
    { name: 'flip', options: { padding: VIEWPORT_PADDING } },
  ])
})

test('调用方自带同名修饰器时保留调用方设置，其余字段原样保留', () => {
  const own = { strategy: 'fixed', modifiers: [{ name: 'preventOverflow', options: { padding: 20 } }, { name: 'offset', options: { offset: [0, 4] } }] }
  const out = withViewportPadding(own, 8)
  assert.equal(out.strategy, 'fixed')
  assert.deepEqual(out.modifiers.map((m) => m.name), ['flip', 'preventOverflow', 'offset'])
  assert.equal(out.modifiers.find((m) => m.name === 'preventOverflow').options.padding, 20)
  // 不修改调用方传入的对象
  assert.equal(own.modifiers.length, 2)
})

test('applyViewportPadding 包装工厂默认值、无默认值与无该属性的组件', () => {
  const shared = { type: Object, default: () => ({ strategy: 'absolute' }) }
  const a = { props: { popperOptions: shared } }
  const b = { props: { popperOptions: shared } } // 与 a 共用同一个属性定义
  const c = { props: { popperOptions: { type: Object } } } // 没有默认值
  const d = { props: { size: { type: String } } } // 没有该属性
  const n = applyViewportPadding([a, b, c, d, null, undefined], 6)
  assert.equal(n, 2, '共用的定义只包装一次，没有该属性的组件跳过')
  const v = a.props.popperOptions.default()
  assert.equal(v.strategy, 'absolute')
  assert.equal(v.modifiers.find((m) => m.name === 'preventOverflow').options.padding, 6)
  assert.equal(c.props.popperOptions.default().modifiers.length, 2)
  // 再次调用不会重复包装
  assert.equal(applyViewportPadding([a, c], 6), 0)
  assert.equal(a.props.popperOptions.default().modifiers.length, 2)
})

test('真实 Element Plus 的下拉、气泡、选择器默认带视口边距', async () => {
  const ep = await import('element-plus')
  const comps = [ep.ElDropdown, ep.ElTooltip, ep.ElPopover, ep.ElSelect, ep.ElAutocomplete, ep.ElDatePicker]
  applyViewportPadding(comps)
  for (const c of comps) {
    const opts = c.props.popperOptions.default()
    const po = opts.modifiers.find((m) => m.name === 'preventOverflow')
    assert.ok(po && po.options.padding === VIEWPORT_PADDING, `${c.name} 缺少视口边距`)
  }
})

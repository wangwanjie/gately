import { test } from 'node:test'
import assert from 'node:assert/strict'
import { registerHooks } from 'node:module'
import { effectScope, nextTick, ref } from 'vue'

// 只替换页面环境与网络，实际调用列表的筛选、选择、轮询更新和提交逻辑。
const stubs = {
  '../api': 'export const api = { post: (...args) => globalThis.batchCalls.push(args), put: (...args) => globalThis.batchCalls.push(args) }',
  'vue-i18n': 'export const useI18n = () => ({ t: key => key })',
  'element-plus': 'export const ElMessage = { info() {}, success() {}, warning(k) { globalThis.lastWarning = k } }; export const ElMessageBox = { confirm: () => globalThis.confirmBatch() }',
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
const { useGroupedList } = await import('../src/composables/useGroupSort.ts')

function fixture() {
  const items = ref(Array.from({ length: 12 }, (_, i) => ({ key: `p${i}`, client: i % 2, group: '代理' })))
  const client = ref(null)
  const gl = useGroupedList({
    storageKey: 'test', items: () => items.value, base: '/api/test', reload: async () => {},
    filterKey: client, visible: (p) => client.value === null || p.client === client.value,
    matches: (p, q) => p.key.startsWith(q),
  })
  return { items, client, gl }
}

test('从搜索进入批量只提交匹配项；进入排序恢复完整顺序，退出恢复搜索', async () => {
  const { gl } = fixture()
  globalThis.batchCalls = []
  gl.filterText.value = 'p10'
  await nextTick()
  gl.setMode('batch')
  gl.selectAll()
  assert.deepEqual([...gl.selected.value], ['p10'])
  gl.dragStart('p10', {})
  assert.equal(gl.dragIds.value.length, 0)
  await gl.batchEnable(false)
  assert.deepEqual(globalThis.batchCalls, [['/api/test-enable', { keys: ['p10'], enable: false }]])
  gl.setMode('sort')
  assert.equal(gl.scopeIds.value.length, 12)
  gl.selectAll()
  gl.dragStart('p10', {})
  assert.equal(gl.dragIds.value.length, 12)
  gl.setMode('')
  assert.equal(gl.dragIds.value.length, 0)
  assert.equal(gl.selected.value.size, 0)
  assert.equal(gl.items.value[0].count, 1)
})

test('筛选改变清空选择；轮询重排保留稳定 ID，删除与新增均不会改变操作目标', async () => {
  const { items, client, gl } = fixture()
  gl.setMode('batch')
  gl.selectAll()
  client.value = 0
  await nextTick()
  assert.equal(gl.selected.value.size, 0)
  gl.selectAll()
  assert.equal(gl.selected.value.size, 6)
  gl.filterText.value = 'p1'
  await nextTick()
  assert.equal(gl.selected.value.size, 0)
  gl.selectAll()
  items.value = [...items.value].reverse().concat({ key: 'p12', client: 0 })
  await nextTick()
  assert.deepEqual([...gl.selected.value], ['p10'])
  items.value = items.value.filter((p) => p.key !== 'p10')
  await nextTick()
  assert.equal(gl.selected.value.size, 0)
  assert.deepEqual(gl.scopeIds.value, ['p12'])
})


test('删除确认期间有对象移出筛选范围时中止；单纯重排仍提交原始集合', async () => {
  const { gl, items } = fixture()
  globalThis.batchCalls = []
  gl.filterText.value = 'p1'
  await nextTick()
  gl.setMode('batch')
  gl.selectAll()
  globalThis.confirmBatch = async () => {
    items.value = items.value.filter((p) => p.key !== 'p10')
    await nextTick()
  }
  await gl.batchRemove()
  assert.deepEqual(globalThis.batchCalls, [])
  assert.equal(globalThis.lastWarning, 'groupSort.selectionChanged')
  globalThis.confirmBatch = async () => {
    items.value = [...items.value].reverse()
    await nextTick()
  }
  await gl.batchRemove()
  assert.deepEqual(globalThis.batchCalls, [['/api/test-delete', { keys: ['p1', 'p11'] }]])
})

const { useGroupPagers } = await import('../src/composables/useGroupPagers.ts')
const { displayItems } = await import('../src/groupSort.ts')

test('每页 20 项下从 61 条筛到 40 条，保留分页、组计数和当前页范围', async () => {
  const scope = effectScope()
  const lists = ref([{ key: 'l' }])
  const filterText = ref('')
  const batchMode = ref(false)
  const sites = Array.from({ length: 61 }, (_, i) => ({ id: String(i), text: i < 40 ? 'match' : '' }))
  const getPager = scope.run(() => useGroupPagers({
    lists: () => lists.value, filterText, batchMode, isSelected: () => false,
    items: () => displayItems([{ name: '内网', items: sites }], (s) => s.id, {
      sorting: false, batching: batchMode.value, query: filterText.value,
      matches: (s, q) => s.text === q, isCollapsed: () => false, isSelected: () => false,
    }),
  }))
  const pager = getPager('l')
  pager.size.value = 20
  pager.page.value = 3
  assert.equal(pager.rows.value[0].count, 61)
  filterText.value = 'match'
  await nextTick()
  assert.equal(pager.page.value, 1)
  assert.equal(pager.paginated.value, true)
  assert.equal(pager.rows.value[0].count, 40)
  assert.equal(pager.rows.value.length, 21)
  batchMode.value = true
  pager.page.value = 2
  assert.equal(pager.rows.value[0].count, 20)
  assert.equal(pager.rows.value[0].ids[0], '20')
  lists.value = [{ key: 'l' }]
  await nextTick()
  assert.equal(getPager('l'), pager)
  lists.value = []
  await nextTick()
  lists.value = [{ key: 'l' }]
  await nextTick()
  assert.notEqual(getPager('l'), pager)
  assert.equal(getPager('l').size.value, 50)
  scope.stop()
})

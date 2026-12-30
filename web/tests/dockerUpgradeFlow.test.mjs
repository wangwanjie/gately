// Docker 镜像更新与批量升级界面状态的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { checkProgress, dockerFlow, flowStage, mergeItems, percent, retryIds, summarize, syncFlow, toFlowItems, upgradableIds } from '../src/views/docker/upgradeFlow.ts'

const c = (id, over = {}) => ({ id, name: id, image: 'x', state: 'running', status: '', ports: null, busy: false, ...over })

test('可升级容器：有新版本且检查没有出错', () => {
  const list = [
    c('a', { update: { checked: '', hasUpdate: true } }),
    c('b', { update: { checked: '', hasUpdate: false } }),
    c('c', { update: { checked: '', hasUpdate: true, error: '限流' } }),
    c('d'),
  ]
  assert.deepEqual(upgradableIds(list), ['a'])
})

test('任务进度按容器名对应，未知 ID 退回短 ID', () => {
  const items = toFlowItems([{ id: 'a', state: 'done' }, { id: 'abcdef1234567890', state: 'failed', error: 'boom' }], { a: 'web' })
  assert.equal(items[0].name, 'web')
  assert.equal(items[1].name, 'abcdef123456')
  assert.equal(items[1].error, 'boom')
  assert.deepEqual(toFlowItems(undefined, {}), [])
})

test('汇总各状态数量', () => {
  const items = toFlowItems(
    [
      { id: 'a', state: 'done' },
      { id: 'b', state: 'running' },
      { id: 'c', state: 'pending' },
      { id: 'd', state: 'failed' },
      { id: 'e', state: 'skipped' },
    ],
    { a: 'A', b: 'B', c: 'C', d: 'D', e: 'E' },
  )
  const s = summarize(items)
  assert.deepEqual(
    { total: s.total, done: s.done, failed: s.failed, skipped: s.skipped, running: s.running, pending: s.pending, finished: s.finished },
    { total: 5, done: 1, failed: 1, skipped: 1, running: 1, pending: 1, finished: 3 },
  )
})

test('重试范围包含失败与跳过，不含已完成', () => {
  const items = toFlowItems(
    [
      { id: 'a', state: 'done' },
      { id: 'b', state: 'failed' },
      { id: 'c', state: 'skipped' },
      { id: 'd', state: 'pending' },
    ],
    {},
  )
  assert.deepEqual(retryIds(items), ['b', 'c'])
})

test('检查进度不超过运行中容器总数', () => {
  assert.deepEqual(checkProgress(['1', '2', '3'], 11), { done: 3, total: 11 })
  assert.deepEqual(checkProgress(['1', '2', '3', '汇总'], 3), { done: 3, total: 3 })
  assert.deepEqual(checkProgress(undefined, 0), { done: 0, total: 0 })
})

test('百分比取整并限制在 0 到 100', () => {
  assert.equal(percent(1, 3), 33)
  assert.equal(percent(5, 3), 100)
  assert.equal(percent(0, 0), 0)
})

test('牌面：running 按阶段细分，没有阶段时保持升级中，其余状态不受阶段影响', () => {
  assert.equal(flowStage({ id: 'a', state: 'running', phase: 'pulling' }), 'pulling')
  assert.equal(flowStage({ id: 'a', state: 'running', phase: 'switching' }), 'switching')
  assert.equal(flowStage({ id: 'a', state: 'running' }), 'running')
  assert.equal(flowStage({ id: 'a', state: 'done', phase: 'switching' }), 'done')
})

test('重试并入上一轮：重试项原位更新，其余保留结果；同名新容器替换原行，其他新项追加', () => {
  const prior = [
    { id: 'a', state: 'done', newId: 'a2' },
    { id: 'b', state: 'failed', error: 'x' },
    { id: 'c', state: 'failed', error: 'y' },
  ]
  const names = { a: 'A', b: 'B', c: 'C', c2: 'C', z: 'Z', a2: 'A' }
  const got = mergeItems(prior, [{ id: 'c2', state: 'pending' }, { id: 'z', state: 'pending' }], names)
  assert.deepEqual(got.map((x) => `${x.id}:${x.state}`), ['a:done', 'b:failed', 'c2:pending', 'z:pending'])
  // 已成功的行不会被同名的新一轮替换掉
  assert.deepEqual(mergeItems(prior, [{ id: 'a2', state: 'pending' }], names).map((x) => x.id), ['a', 'b', 'c', 'a2'])
  assert.deepEqual(mergeItems(undefined, [{ id: 'b', state: 'done' }], names), [{ id: 'b', state: 'done' }])
})

test('轮询重试任务时保留上一轮其它容器的结果', () => {
  dockerFlow.value = { kind: 'upgrade', taskId: 't2', names: { a: 'A', b: 'B' }, runningTotal: 0, status: 'running', error: '', lines: [], items: [], prior: [{ id: 'a', state: 'done' }, { id: 'b', state: 'failed', error: 'x' }] }
  syncFlow({ id: 't2', kind: 'upgrade', title: '', status: 'done', started: '', items: [{ id: 'b', state: 'done', newId: 'b2' }] })
  assert.deepEqual(dockerFlow.value.items.map((x) => x.state), ['done', 'done'])
  dockerFlow.value = null
})

// ---------- A1：批量升级的名单（勾选范围、冻结清单、提交前复核） ----------
import { MAX_BATCH, buildBatchPlan, countSelected, pruneSelection, scopeKey, verifyBatch, withRebuilt } from '../src/views/docker/batchPlan.ts'

const ct = (id, over = {}) => ({ id, name: `n-${id}`, project: '', ...over })

test('筛选键只随实际条件变化：首尾空格与大小写不算变化', () => {
  assert.equal(scopeKey(' Media ', 'all'), scopeKey('media', 'all'))
  assert.notEqual(scopeKey('media', 'all'), scopeKey('media-db', 'all'))
  assert.notEqual(scopeKey('media', 'all'), scopeKey('media', 'running'))
})

test('刷新后剔除已消失的勾选项，未变化时返回原集合', () => {
  const sel = new Set(['a', 'b'])
  assert.equal(pruneSelection(sel, [ct('a'), ct('b'), ct('c')]), sel)
  assert.deepEqual([...pruneSelection(sel, [ct('b')])], ['b'])
  assert.equal(pruneSelection(new Set(), []).size, 0)
})

test('组头已选数量只统计组内', () => {
  assert.equal(countSelected([ct('a'), ct('b')], new Set(['b', 'z'])), 1)
})

test('升级选中：名单就是勾选的 ID，按项目分组，独立容器在最后', () => {
  const list = [ct('a', { project: 'media' }), ct('b'), ct('c', { project: 'app' }), ct('d', { project: 'media' })]
  const plan = buildBatchPlan('selected', ['b', 'a', 'd', 'a'], list)
  assert.deepEqual(plan.ids, ['b', 'a', 'd'])
  assert.deepEqual(plan.groups.map((g) => g.project), ['media', ''])
  assert.equal(plan.outside, 0)
  assert.equal(plan.tooMany, false)
})

test('升级全部：统计当前筛选外数量，自身与正忙标记进入名单并展开提示', () => {
  const list = [ct('a', { self: true, project: 'gately' }), ct('b', { busy: true }), ct('c'), ct('d')]
  const plan = buildBatchPlan('all', ['a', 'b', 'c', 'd'], list, { visible: new Set(['c']) })
  assert.equal(plan.outside, 3)
  assert.equal(plan.selfIncluded, true)
  assert.equal(plan.busyCount, 1)
  assert.equal(plan.groups.find((g) => g.project === 'gately').attention, true)
  assert.equal(plan.rows.find((r) => r.id === 'c').outside, false)
})

test('200 项可以提交，201 项超过上限', () => {
  const list = Array.from({ length: 201 }, (_, i) => ct(`c${i}`))
  assert.equal(MAX_BATCH, 200)
  assert.equal(buildBatchPlan('all', list.slice(0, 200).map((c) => c.id), list).tooMany, false)
  assert.equal(buildBatchPlan('all', list.map((c) => c.id), list).tooMany, true)
})

test('重试：按原 ID 校验并带上轮原因；同名新 ID 不自动纳入，用户勾选后按新 ID 并入', () => {
  const list = [ct('b2', { name: 'web' }), ct('c')]
  const plan = buildBatchPlan('retry', ['b', 'c', 'gone'], list, { reasons: { b: '拉取超时', c: '健康检查失败' }, names: { b: 'web', c: 'n-c', gone: 'old' } })
  assert.deepEqual(plan.ids, ['c'])
  assert.equal(plan.rows[0].reason, '健康检查失败')
  assert.deepEqual(plan.rebuilt, [{ name: 'web', oldId: 'b', newId: 'b2', reason: '拉取超时' }])
  assert.deepEqual(plan.missing, ['gone'])
  assert.equal(withRebuilt(plan, new Set(), list), plan)
  const next = withRebuilt(plan, new Set(['b2']), list)
  assert.deepEqual(next.ids, ['c', 'b2'])
  assert.equal(next.rows.find((r) => r.id === 'b2').reason, '拉取超时')
  assert.equal(next.rebuilt.length, 0)
})

test('升级选中时消失的 ID 记为缺失，不按同名找新容器', () => {
  const plan = buildBatchPlan('selected', ['x'], [ct('y', { name: 'n-x' })], { names: { x: 'n-x' } })
  assert.deepEqual(plan.ids, [])
  assert.deepEqual(plan.missing, ['x'])
})

test('提交前复核：确认期间重建、变忙或自身标记变化都中止提交，单纯排序变化放行', () => {
  const before = [ct('a'), ct('b'), ct('c')]
  assert.equal(verifyBatch(['a', 'b'], before, [ct('c'), ct('b'), ct('a')]).ok, true)
  const v = verifyBatch(['a', 'b', 'c'], before, [ct('a2', { name: 'n-a' }), ct('b', { busy: true }), ct('c', { self: true })])
  assert.equal(v.ok, false)
  assert.deepEqual(v.missing, ['a'])
  assert.deepEqual(v.busy, ['b'])
  assert.deepEqual(v.selfChanged, ['c'])
})

test('提交前复核：预览时已经正忙的容器不拦截提交（确认框已提示会被后端跳过）', () => {
  const before = [ct('a', { busy: true }), ct('b')]
  const v = verifyBatch(['a', 'b'], before, [ct('a', { busy: true }), ct('b')])
  assert.equal(v.ok, true)
  assert.deepEqual(v.busy, [])
})

test('确认批量升级时以生成预览时的列表快照为复核基准，确认框打开期间的后台刷新不改变名单', () => {
  const src = readFileSync(fileURLToPath(new URL('../src/views/docker/ContainersTab.vue', import.meta.url)), 'utf8')
  assert.match(src, /batchRequest = \{ kind, ids, reasons, names, prior \}\s*batchBase = containers\.value/)
  assert.match(src, /const before = batchBase\s*const finalPlan = withRebuilt\(plan, picked, before\)/)
  // 名单变化后重新生成的预览同样记下快照
  assert.match(src, /batchPlan\.value = buildBatchPlan\(finalPlan\.kind, ids, fresh[^\n]*\n\s*batchBase = fresh/)
})

test('并入同名新容器后超过批量上限时提交给出提示', () => {
  const src = readFileSync(fileURLToPath(new URL('../src/views/docker/ContainersTab.vue', import.meta.url)), 'utf8')
  assert.match(src, /if \(ids\.length > MAX_BATCH\) \{\s*ElMessage\.warning\(t\('dockerUpdate\.tooMany'/)
})

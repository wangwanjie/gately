// Docker 镜像更新与批量升级界面状态的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { checkProgress, percent, retryIds, summarize, toFlowItems, upgradableIds } from '../src/views/docker/upgradeFlow.ts'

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

test('汇总各状态数量与当前容器', () => {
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
    { total: s.total, done: s.done, failed: s.failed, skipped: s.skipped, running: s.running, pending: s.pending, finished: s.finished, current: s.current },
    { total: 5, done: 1, failed: 1, skipped: 1, running: 1, pending: 1, finished: 3, current: 'B' },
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

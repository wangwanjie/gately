// Web 终端会话连续性（B1）：继续会话的挑选、回到已开的去处：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { pickContinue, resumeTarget, timeOf } from '../src/components/terminal/termSessions.ts'

const s = (id, connKey, lastActive, attached = 0) => ({ id, connKey, connName: connKey, type: 'ssh', remark: '', createdAt: 0, lastActive, attached, cols: 80, rows: 24, bytesIn: 0, bytesOut: 0 })

test('时间解析：ISO、Unix 秒与毫秒、空值与非法值', () => {
  assert.equal(timeOf('2026-12-22T00:00:00Z'), Date.parse('2026-12-22T00:00:00Z'))
  assert.equal(timeOf(1700000000), 1700000000000)
  assert.equal(timeOf(1700000000123), 1700000000123)
  assert.equal(timeOf(''), 0)
  assert.equal(timeOf(null), 0)
  assert.equal(timeOf('not a date'), 0)
})

test('继续会话：排除本页已打开的会话，按最近活动从新到旧，最多 3 个', () => {
  const live = [s('a', 'k1', 100), s('b', 'k2', 300), s('c', 'k1', 200), s('d', 'k3', 400), s('e', 'k4', 50)]
  assert.deepEqual(pickContinue(live, ['d']).map((x) => x.id), ['b', 'c', 'a'])
  assert.deepEqual(pickContinue(live, [], 2).map((x) => x.id), ['d', 'b'])
  assert.deepEqual(pickContinue([], []), [])
  assert.deepEqual(pickContinue(live, [], 0), [])
  assert.deepEqual(pickContinue(live, [], -1), [])
  // 空的会话 ID（尚未建立的标签）不影响排除
  assert.equal(pickContinue(live, ['', ''], 5).length, 5)
  // 不修改传入的数组
  assert.deepEqual(live.map((x) => x.id), ['a', 'b', 'c', 'd', 'e'])
})

test('回到已开：本页标签优先（当前活动的那个），其次最近活动的存活会话，都没有时为空', () => {
  const tabs = [{ id: 't1', connKey: 'k1', sessionId: 'a' }, { id: 't2', connKey: 'k1', sessionId: 'c' }]
  assert.deepEqual(resumeTarget('k1', tabs, [], 't2'), { kind: 'tab', id: 't2' })
  assert.deepEqual(resumeTarget('k1', tabs, [], 'tx'), { kind: 'tab', id: 't1' })
  const live = [s('x', 'k2', 100), s('y', 'k2', 200), s('z', 'k3', 900)]
  assert.equal(resumeTarget('k2', tabs, live).session.id, 'y')
  assert.equal(resumeTarget('k9', tabs, live), null)
})

test('回到已开不重复附着：本页已打开的会话（含其他连接的标签里已附着的）不再作为目标', () => {
  // 标签已关闭但会话已在另一个标签里附着（例如通过会话列表附着），不应再新增一个附着
  const tabs = [{ id: 't9', connKey: 'kx', sessionId: 'y' }]
  const live = [s('y', 'k2', 200)]
  assert.equal(resumeTarget('k2', tabs, live), null)
})

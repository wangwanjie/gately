// 端口敲门授权剩余时间计算的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { remainSeconds, remainUnit } from '../src/knockStatus.ts'

test('remainSeconds：按服务器时间差修正', () => {
  const now = Date.parse('2026-12-22T10:00:00Z')
  assert.equal(remainSeconds('2026-12-22T10:01:00Z', now, 0), 60)
  // 服务器比本地快 10 秒，剩余时间少 10 秒
  assert.equal(remainSeconds('2026-12-22T10:01:00Z', now, 10000), 50)
})

test('remainSeconds：过期与无效时间为 0', () => {
  const now = Date.parse('2026-12-22T10:00:00Z')
  assert.equal(remainSeconds('2026-12-22T09:00:00Z', now, 0), 0)
  assert.equal(remainSeconds('not a date', now, 0), 0)
})

test('remainUnit：边界', () => {
  assert.deepEqual(remainUnit(0), { unit: 's', s: 0 })
  assert.deepEqual(remainUnit(59), { unit: 's', s: 59 })
  assert.deepEqual(remainUnit(60), { unit: 'ms', m: 1, s: 0 })
  assert.deepEqual(remainUnit(3599), { unit: 'ms', m: 59, s: 59 })
  assert.deepEqual(remainUnit(3600), { unit: 'hm', h: 1, m: 0 })
  assert.deepEqual(remainUnit(7322), { unit: 'hm', h: 2, m: 2 })
})

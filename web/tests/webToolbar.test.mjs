import test from 'node:test'
import assert from 'node:assert/strict'
import { offPageCount, siteStatParts } from '../src/webToolbar.ts'

test('offPageCount：已选项都在当前页时为 0', () => {
  assert.equal(offPageCount(new Set(['a/1', 'a/2']), ['a/1', 'a/2', 'a/3']), 0)
})

test('offPageCount：统计分布在其他页或其他监听的已选项', () => {
  assert.equal(offPageCount(new Set(['a/1', 'a/30', 'b/2']), ['a/1', 'a/2']), 2)
})

test('offPageCount：空选择、空页面与可迭代对象', () => {
  assert.equal(offPageCount(new Set(), ['a/1']), 0)
  assert.equal(offPageCount(['a/1'], []), 1)
  assert.equal(offPageCount(new Set(['x']).values(), new Set(['y']).values()), 1)
})

test('offPageCount：同名站点按监听与站点组合 ID 区分', () => {
  assert.equal(offPageCount(new Set(['l1/s1', 'l2/s1']), ['l1/s1']), 1)
})

test('siteStatParts：无统计返回 null，缺省的错误与进行中补 0', () => {
  assert.equal(siteStatParts(null), null)
  assert.equal(siteStatParts(undefined), null)
  assert.deepEqual(siteStatParts({ requests: 5, errors: 0, active: 0 }), { requests: 5, errors: 0, active: 0 })
  assert.deepEqual(siteStatParts({ requests: 9, errors: 2, active: 1 }), { requests: 9, errors: 2, active: 1 })
})

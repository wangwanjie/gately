// 列表行内操作拆分规则的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { MOBILE_INLINE_MAX, splitRowActions } from '../src/rowActions.ts'

const a = { key: 'edit', primary: true }
const b = { key: 'restart' }
const c = { key: 'copy' }
const d = { key: 'delete', primary: true }

test('桌面端全部直接显示', () => {
  const r = splitRowActions([a, b, c, d], false)
  assert.deepEqual(r.inline.map((x) => x.key), ['edit', 'restart', 'copy', 'delete'])
  assert.equal(r.folded.length, 0)
})

test('手机端不超过上限时全部直接显示', () => {
  assert.equal(MOBILE_INLINE_MAX, 2)
  const r = splitRowActions([b, c], true)
  assert.deepEqual(r.inline.map((x) => x.key), ['restart', 'copy'])
  assert.equal(r.folded.length, 0)
})

test('手机端超过上限时只保留 primary，其余按原顺序收起', () => {
  const r = splitRowActions([a, b, c, d], true)
  assert.deepEqual(r.inline.map((x) => x.key), ['edit', 'delete'])
  assert.deepEqual(r.folded.map((x) => x.key), ['restart', 'copy'])
})

test('手机端没有 primary 时保留第一个', () => {
  const r = splitRowActions([b, c, { key: 'x' }], true)
  assert.deepEqual(r.inline.map((x) => x.key), ['restart'])
  assert.deepEqual(r.folded.map((x) => x.key), ['copy', 'x'])
})

test('空列表', () => {
  assert.deepEqual(splitRowActions([], true), { inline: [], folded: [] })
  assert.deepEqual(splitRowActions([], false), { inline: [], folded: [] })
})

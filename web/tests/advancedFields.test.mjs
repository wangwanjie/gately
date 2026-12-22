// 编辑表单高级设置折叠区纯函数的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { countChanged, needsReveal, propMatches } from '../src/advancedFields.ts'

test('countChanged：只统计真值', () => {
  assert.equal(countChanged([]), 0)
  assert.equal(countChanged([true, false, true]), 2)
  assert.equal(countChanged([1, 0, '', 'x', null, undefined]), 2)
})

test('propMatches：相同或子字段才算属于高级字段', () => {
  assert.equal(propMatches('extraArgs', 'extraArgs'), true)
  assert.equal(propMatches('records.0.domain', 'records'), true)
  assert.equal(propMatches('records[0]', 'records'), true)
  // 前缀相同但不是子字段
  assert.equal(propMatches('recordsMode', 'records'), false)
  assert.equal(propMatches('', 'records'), false)
  assert.equal(propMatches('records', ''), false)
})

test('needsReveal：任一出错字段在高级区时需要展开', () => {
  assert.equal(needsReveal(['name', 'interval'], ['interval', 'ttl']), true)
  assert.equal(needsReveal(['name'], ['interval']), false)
  assert.equal(needsReveal([], ['interval']), false)
  assert.equal(needsReveal(['interval'], []), false)
})

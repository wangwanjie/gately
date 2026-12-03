// 升级状态丢失判定的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { lostAction, sameVersion, MAX_EMPTY_POLLS } from '../src/upgradeLost.ts'

test('版本号忽略 v 前缀比较', () => {
  assert.equal(sameVersion('v0.7.2', '0.7.2'), true)
  assert.equal(sameVersion('0.7.0', 'v0.7.2'), false)
  assert.equal(sameVersion('', ''), false)
})

test('运行版本等于目标版本时视为升级完成', () => {
  assert.equal(lostAction('v0.7.2', 'v0.7.2', 0), 'done')
})

test('版本未变时继续等待，超过次数后提示丢失', () => {
  assert.equal(lostAction('v0.7.0', 'v0.7.2', 1), 'wait')
  assert.equal(lostAction('v0.7.0', 'v0.7.2', MAX_EMPTY_POLLS), 'lost')
})

test('没有目标版本时不能判定完成', () => {
  assert.equal(lostAction('v0.7.2', '', 1), 'wait')
  assert.equal(lostAction('v0.7.2', '', MAX_EMPTY_POLLS), 'lost')
})

// 端口敲门规则编辑表单纯函数的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { knockAdvancedDiffs, knockMaxTimeoutOk } from '../src/knockForm.ts'

test('knockAdvancedDiffs：默认值无改动，逐项识别', () => {
  assert.deepEqual(knockAdvancedDiffs({ hmacType: 'sha256', maxTimeout: 300, user: '' }), [false, false, false])
  assert.deepEqual(knockAdvancedDiffs({ hmacType: 'sha512', maxTimeout: 0, user: ' root ' }), [true, true, true])
  // 只有空白的用户名视为未填（后端会去掉首尾空白）
  assert.deepEqual(knockAdvancedDiffs({ hmacType: 'sha256', maxTimeout: 300, user: '  ' }), [false, false, false])
})

test('knockMaxTimeoutOk：0 不限制，其余不能小于放行时长', () => {
  assert.equal(knockMaxTimeoutOk({ timeout: 30, maxTimeout: 0 }), true)
  assert.equal(knockMaxTimeoutOk({ timeout: 30, maxTimeout: 30 }), true)
  assert.equal(knockMaxTimeoutOk({ timeout: 30, maxTimeout: 29 }), false)
  assert.equal(knockMaxTimeoutOk({ timeout: 30, maxTimeout: 300 }), true)
})

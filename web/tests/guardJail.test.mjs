// 入侵防护日志规则表单纯函数的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { jailAdvancedDiffs, jailNeedsFilter, jailNeedsTarget } from '../src/guardJail.ts'

test('jailNeedsTarget / jailNeedsFilter：按来源区分', () => {
  for (const s of ['file', 'journal', 'command', 'docker']) {
    assert.equal(jailNeedsTarget(s), true, s)
    assert.equal(jailNeedsFilter(s), true, s)
  }
  for (const s of ['event', 'web', 'tls', '', 'unknown']) {
    assert.equal(jailNeedsTarget(s), false, s)
    assert.equal(jailNeedsFilter(s), false, s)
  }
})

test('jailAdvancedDiffs：忽略规则', () => {
  assert.deepEqual(jailAdvancedDiffs({ source: 'file', ignore: '' }), [false])
  assert.deepEqual(jailAdvancedDiffs({ source: 'file', ignore: ' x ' }), [true])
  assert.deepEqual(jailAdvancedDiffs({ source: 'web', ignore: '/favicon.ico' }), [true])
  // TLS 规则没有忽略规则输入框，残留值不计入
  assert.deepEqual(jailAdvancedDiffs({ source: 'tls', ignore: 'x' }), [false])
})

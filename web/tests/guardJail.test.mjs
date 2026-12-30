// 入侵防护日志规则表单纯函数的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  jailAdvancedDiffs,
  jailCanTest,
  jailFilterHelpKey,
  jailIgnoreHelpKey,
  jailIsObserve,
  jailKeepsRules,
  jailNeedsFilter,
  jailNeedsTarget,
  jailTestLabelKey,
  jailTestPlaceholderKey,
} from '../src/guardJail.ts'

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

test('jailCanTest：事件与 Web 来源允许过滤规则留空测试', () => {
  assert.equal(jailCanTest('event', '', ''), false)
  assert.equal(jailCanTest('event', '', '/api/login'), true)
  assert.equal(jailCanTest('event', 'host=api.example.com', 'host=api.example.com'), true)
  assert.equal(jailCanTest('web', '', '/.env'), true)
  assert.equal(jailCanTest('file', '', 'line'), false)
  assert.equal(jailCanTest('file', 'from <HOST>', 'line'), true)
  assert.equal(jailCanTest('tls', '', 'EOF'), false)
  assert.equal(jailCanTest('tls', 'eof', 'EOF'), true)
})

test('事件来源文案键与观察模式状态辅助函数', () => {
  assert.equal(jailFilterHelpKey('event'), 'guard.jail.filterEventHelp')
  assert.equal(jailFilterHelpKey('file'), 'guard.jail.filterHelp')
  assert.equal(jailIgnoreHelpKey('event'), 'guard.jail.ignoreEventHelp')
  assert.equal(jailIgnoreHelpKey('file'), 'guard.jail.ignoreHelp')
  assert.equal(jailTestLabelKey('event'), 'guard.jail.testEventLines')
  assert.equal(jailTestPlaceholderKey('event'), 'guard.jail.testEventPlaceholder')
  assert.equal(jailIsObserve({}), false)
  assert.equal(jailIsObserve({ observe: false }), false)
  assert.equal(jailIsObserve({ observe: true }), true)
})

test('jailKeepsRules：只有日志类来源之间切换时保留规则', () => {
  assert.equal(jailKeepsRules('file', 'journal'), true)
  assert.equal(jailKeepsRules('docker', 'command'), true)
  assert.equal(jailKeepsRules('event', 'event'), true)
  for (const [a, b] of [['file', 'event'], ['event', 'file'], ['event', 'web'], ['web', 'docker'], ['tls', 'web']]) {
    assert.equal(jailKeepsRules(a, b), false, `${a} -> ${b}`)
  }
})

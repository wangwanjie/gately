// Web 终端关闭、结束与发送目标（B2）：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { closeOutcome, sameTarget, shortcutEffect, shortcutPlan } from '../src/components/terminal/termSessions.ts'

function read(rel) {
  return readFileSync(fileURLToPath(new URL(`../src/${rel}`, import.meta.url)), 'utf8')
}

test('关闭后果：保留时间、其他客户端、已结束与设置读取失败', () => {
  const base = { status: 'connected', sessionId: 's1', keepAlive: 10, others: 0 }
  assert.equal(closeOutcome(base), 'kept')
  assert.equal(closeOutcome({ ...base, keepAlive: 0 }), 'end')
  assert.equal(closeOutcome({ ...base, keepAlive: undefined }), 'unknown')
  assert.equal(closeOutcome({ ...base, keepAlive: Number.NaN }), 'unknown')
  // 另有浏览器附着：关闭本页不影响会话，保留时间为 0 也不用确认
  assert.equal(closeOutcome({ ...base, keepAlive: 0, others: 1 }), 'shared')
  // 查询附着数失败时按保留设置判断
  assert.equal(closeOutcome({ ...base, keepAlive: 0, others: undefined }), 'end')
  assert.equal(closeOutcome({ ...base, others: undefined }), 'kept')
  // 已结束或尚未建立会话：直接关闭
  assert.equal(closeOutcome({ ...base, status: 'ended', keepAlive: 0 }), 'plain')
  assert.equal(closeOutcome({ ...base, sessionId: '', keepAlive: undefined }), 'plain')
})

test('快捷命令：发送内容与原有行为一致，标明填入、回车与多行执行', () => {
  assert.deepEqual(shortcutPlan('ls -la', false), { text: 'ls -la', lines: 1, runs: false })
  assert.deepEqual(shortcutPlan('ls -la', true), { text: 'ls -la\r', lines: 1, runs: true })
  // 多行：行间回车逐行执行，即使不勾选发送回车
  assert.deepEqual(shortcutPlan('cd /tmp\nls', false), { text: 'cd /tmp\rls', lines: 2, runs: true })
  assert.deepEqual(shortcutPlan('a\r\nb\r\nc', true), { text: 'a\rb\rc\r', lines: 3, runs: true })
  // 命令以换行结尾：只算一行，但会执行（保持原样发送）
  assert.deepEqual(shortcutPlan('uptime\n', false), { text: 'uptime\r', lines: 1, runs: true })
  assert.deepEqual(shortcutPlan('', false), { text: '', lines: 0, runs: false })
  assert.deepEqual(shortcutEffect('ls', false), { kind: 'fill', lines: 1 })
  assert.deepEqual(shortcutEffect('ls', true), { kind: 'enter', lines: 1 })
  assert.deepEqual(shortcutEffect('a\nb\n\n', false), { kind: 'multi', lines: 2 })
})

test('发送目标核对：切换标签、重连（代次变化）、断线都中止', () => {
  const t0 = { tabId: 't1', gen: 2 }
  assert.ok(sameTarget(t0, 't1', { gen: 2, status: 'connected' }))
  assert.ok(!sameTarget(t0, 't2', { gen: 2, status: 'connected' }), '确认期间切到了另一个标签')
  assert.ok(!sameTarget(t0, 't1', { gen: 3, status: 'connected' }), '确认期间重连成了新的附着')
  assert.ok(!sameTarget(t0, 't1', { gen: 2, status: 'reconnecting' }), '断线时不发送，也不补发')
  assert.ok(!sameTarget(null, 't1', { gen: 2, status: 'connected' }))
  assert.ok(!sameTarget(t0, 't1', null), '标签已关闭')
})

test('页面接入：关闭按后果处理，结束失败不吞错误，退出分屏清掉待写布局', () => {
  const src = read('views/Terminal.vue')
  assert.match(src, /const outcome = closeOutcome\(/)
  assert.match(src, /if \(outcome === 'kept'\) \{\s*notifyKept\(/)
  // 结束会话：不再 catch 后吞掉错误
  assert.doesNotMatch(src, /api\.del\(`\/api\/webterminal\/sessions\/\$\{encodeURIComponent\(tab\.sessionId\)\}`\)\.catch\(\(\) => undefined\)/)
  assert.match(src, /async function killSession\(/)
  const exit = src.slice(src.indexOf('function exitSplit()'), src.indexOf('function joinSplit('))
  assert.match(exit, /clearTimeout\(layoutTimer\)/)
  // 粘贴与快捷命令发送前核对目标
  assert.match(src, /async function sendPaste[\s\S]*?targetPane\(target\)[\s\S]*?targetPane\(target\)/)
  assert.match(src, /async function sendShortcut[\s\S]*?const p = targetPane\(target\)/)
  // 重连中可立即重试；已结束标签菜单显示新建会话
  assert.match(read('components/terminal/TermPane.vue'), /terminal\.pane\.retryNow/)
  assert.match(read('components/terminal/TermTabs.vue'), /tb\.status === 'ended' \? t\('terminal\.tabs\.newSession'\)/)
})

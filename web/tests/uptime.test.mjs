// 可用性监控纯函数测试：期望状态码与目标校验、状态条、延迟图、维护窗口校验。node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { barCells, defaultMonitor, defaultWindow, expectStatusValid, formatMs, formatPercent, latencyChart, targetError, timelineLink, windowError } from '../src/uptime.ts'

test('期望状态码写法', () => {
  assert.equal(expectStatusValid('200-399'), true)
  assert.equal(expectStatusValid('200, 301,400-499'), true)
  assert.equal(expectStatusValid(''), false)
  assert.equal(expectStatusValid('abc'), false)
  assert.equal(expectStatusValid('600'), false)
  assert.equal(expectStatusValid('300-200'), false)
  assert.equal(expectStatusValid('200,'), true)
})

test('监控目标校验', () => {
  assert.equal(targetError('http', 'https://a.example.com/x'), '')
  assert.equal(targetError('http', 'ftp://a'), 'url')
  assert.equal(targetError('http', 'a.example.com'), 'url')
  assert.equal(targetError('tcp', '10.0.0.1:22'), '')
  assert.equal(targetError('tcp', '[::1]:443'), '')
  assert.equal(targetError('tcp', 'host'), 'hostPort')
  assert.equal(targetError('tcp', 'host:70000'), 'hostPort')
  assert.equal(targetError('icmp', 'example.com'), '')
  assert.equal(targetError('icmp', '2001:db8::1'), '')
  assert.equal(targetError('icmp', 'a b'), 'host')
  assert.equal(targetError('icmp', '  '), 'empty')
})

test('状态条补齐与分类', () => {
  const cells = barCells([
    { t: 1, ok: true, ms: 10 },
    { t: 2, ok: false, ms: 0 },
    { t: 3, ok: false, ms: 0, m: true },
  ])
  assert.equal(cells.length, 60)
  assert.deepEqual(cells.slice(0, 57).every((c) => c.cls === 'none'), true)
  assert.deepEqual(cells.slice(57).map((c) => c.cls), ['ok', 'fail', 'maint'])
  assert.equal(barCells(undefined, 5).length, 5)
  const many = Array.from({ length: 80 }, (_, i) => ({ t: i, ok: true, ms: i }))
  assert.equal(barCells(many)[0].ms, 20)
})

test('延迟图在失败处断开', () => {
  const c = latencyChart(
    [
      { t: 1000, ok: true, ms: 100 },
      { t: 2000, ok: false, ms: 0 },
      { t: 3000, ok: true, ms: 50, m: true },
      { t: 4000, ok: true, ms: 100 },
    ],
    300,
    100,
  )
  assert.equal(c.count, 4)
  assert.equal(c.max, 100)
  assert.deepEqual(c.fails, [100])
  assert.deepEqual(c.maints, [200])
  assert.equal((c.line.match(/M/g) ?? []).length, 2)
  assert.deepEqual(latencyChart([], 300, 100), { line: '', fails: [], maints: [], max: 0, count: 0 })
  // 单个采样画在中间
  assert.match(latencyChart([{ t: 1, ok: true, ms: 5 }], 300, 100).line, /^M150\.0 /)
})

test('维护窗口校验', () => {
  const w = { ...defaultWindow(), name: 'x' }
  assert.equal(windowError(w), '')
  assert.equal(windowError({ ...w, name: ' ' }), 'name')
  assert.equal(windowError({ ...w, start: '25:00' }), 'start')
  assert.equal(windowError({ ...w, duration: 0 }), 'duration')
  assert.equal(windowError({ ...w, kind: 'weekly', days: [] }), 'days')
  assert.equal(windowError({ ...w, kind: 'once', start: '2026-12-20T10:00:00Z', end: '2026-12-20T09:00:00Z' }), 'range')
  assert.equal(windowError({ ...w, kind: 'once', start: '2026-12-20T10:00:00Z', end: '2026-12-20T11:00:00Z' }), '')
})

test('格式化与链接', () => {
  assert.equal(formatMs(null), '-')
  assert.equal(formatMs(12.4), '12 ms')
  assert.equal(formatMs(1500), '1.5 s')
  assert.equal(formatPercent(null), '-')
  assert.equal(formatPercent(100), '100%')
  assert.equal(formatPercent(99.1234), '99.12%')
  assert.equal(timelineLink('a b'), '/logs/timeline?module=uptime&object=monitors%2Fa%20b')
  assert.equal(defaultMonitor().interval, 60)
})

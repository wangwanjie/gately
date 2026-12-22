// 故障时间线纯函数测试：实例时区格式化、非法时区回退到偏移量、跨日分组、同名对象显示名、查询参数互转。node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  actionKey,
  buildApiQuery,
  defaultFilters,
  entryTone,
  filtersFromRoute,
  filtersToRoute,
  formatDayHeader,
  formatInZone,
  groupByDay,
  isValidZone,
  objectDisplayName,
  parseOffset,
  zoneParts,
} from '../src/timeline.ts'

test('IANA 时区直接使用，与浏览器时区无关', () => {
  const iso = '2026-12-20T16:30:00Z'
  assert.deepEqual(zoneParts(iso, 'Asia/Shanghai', '+08:00'), { day: '2026-12-21', time: '00:30:00' })
  assert.deepEqual(zoneParts(iso, 'America/New_York', '-05:00'), { day: '2026-12-20', time: '11:30:00' })
  assert.match(formatInZone(iso, 'Asia/Shanghai', '+08:00', 'en', { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }), /00:30/)
})

test('非法时区名回退到偏移量换算', () => {
  const iso = '2026-12-20T16:30:00Z'
  assert.equal(isValidZone('Local'), false)
  assert.equal(isValidZone('Asia/Shanghai'), true)
  assert.deepEqual(zoneParts(iso, 'Local', '+08:00'), { day: '2026-12-21', time: '00:30:00' })
  assert.deepEqual(zoneParts(iso, '', '-03:30'), { day: '2026-12-20', time: '13:00:00' })
  assert.match(formatInZone(iso, 'Nowhere/Land', '+05:45', 'en', { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }), /22:15/)
  // 偏移量也异常时按 UTC
  assert.deepEqual(zoneParts(iso, 'Local', 'bad'), { day: '2026-12-20', time: '16:30:00' })
})

test('parseOffset 解析常见写法', () => {
  assert.equal(parseOffset('+08:00'), 480)
  assert.equal(parseOffset('-0330'), -210)
  assert.equal(parseOffset('Z'), 0)
  assert.equal(parseOffset(''), 0)
})

test('毫秒时间戳与无效时间', () => {
  assert.equal(zoneParts(Date.UTC(2026, 0, 1, 23, 0, 0), 'Asia/Shanghai', '+08:00').day, '2026-01-02')
  assert.equal(formatInZone('not a date', 'UTC', '+00:00', 'en'), '')
  assert.deepEqual(zoneParts('x', 'UTC', ''), { day: '', time: '' })
})

test('按实例时区的日期跨日分组', () => {
  const entries = [
    { time: '2026-12-20T16:30:00Z', id: 1 },
    { time: '2026-12-20T15:59:59Z', id: 2 },
    { time: '2026-12-20T15:00:00Z', id: 3 },
    { time: '2026-12-19T16:00:00Z', id: 4 },
  ]
  // 上海：16:00Z 起算新的一天
  const sh = groupByDay(entries, 'Asia/Shanghai', '+08:00')
  assert.deepEqual(sh.map((g) => [g.day, g.items.map((i) => i.id)]), [
    ['2026-12-21', [1]],
    ['2026-12-20', [2, 3, 4]],
  ])
  // UTC：同一批条目分成另外两组
  const utc = groupByDay(entries, 'UTC', '+00:00')
  assert.deepEqual(utc.map((g) => [g.day, g.items.map((i) => i.id)]), [
    ['2026-12-20', [1, 2, 3]],
    ['2026-12-19', [4]],
  ])
  assert.deepEqual(groupByDay([], 'UTC', ''), [])
})

test('日期头按语言格式化', () => {
  assert.match(formatDayHeader('2026-12-21', 'en'), /Monday/)
  assert.match(formatDayHeader('2026-12-21', 'en'), /21/)
  assert.equal(formatDayHeader('oops', 'en'), 'oops')
})

test('同名对象显示上级与 ID', () => {
  const o = { id: 'listeners/lk1/sites/s2', name: 'blog', parent: 'lk1' }
  assert.equal(objectDisplayName(o), 'blog')
  assert.equal(objectDisplayName(o, true), 'blog · lk1 · listeners/lk1/sites/s2')
  assert.equal(objectDisplayName({ id: 'x/1', name: '', parent: '' }, true), 'x/1')
  assert.equal(objectDisplayName({ id: 'x/1', name: '', parent: '' }), 'x/1')
  assert.equal(objectDisplayName(undefined), '')
})

test('动作文案键名与颜色', () => {
  assert.equal(actionKey('change', 'remove-config'), 'timeline.actions.removeConfig')
  assert.equal(actionKey('uptime', 'down'), 'timeline.actions.down')
  assert.equal(actionKey('event', 'upstream.down'), '')
  assert.equal(entryTone({ kind: 'uptime', level: 'info', action: 'up' }), 'ok')
  assert.equal(entryTone({ kind: 'uptime', level: 'info', action: 'down' }), 'error')
  assert.equal(entryTone({ kind: 'change', level: 'info', action: 'update' }), 'change')
  assert.equal(entryTone({ kind: 'log', level: 'warn', action: '' }), 'warn')
  assert.equal(entryTone({ kind: 'log', level: 'error', action: '' }), 'error')
  assert.equal(entryTone({ kind: 'log', level: 'info', action: '' }), 'info')
})

test('筛选条件与查询参数互转', () => {
  const f = filtersFromRoute({ module: 'webservice', object: 'listeners/x/sites/y', kinds: 'change,bogus,uptime', level: 'warn', q: ' a ' })
  assert.equal(f.module, 'webservice')
  assert.equal(f.object, 'listeners/x/sites/y')
  assert.deepEqual(f.kinds, ['change', 'uptime'])
  assert.equal(f.level, 'warn')
  assert.deepEqual(filtersToRoute(f), { module: 'webservice', object: 'listeners/x/sites/y', kinds: 'change,uptime', level: 'warn', q: 'a' })
  assert.deepEqual(filtersToRoute(defaultFilters()), {})
  // 非法范围与缺少起止的自定义范围回到默认
  assert.equal(filtersFromRoute({ range: 'zzz' }).range, '24h')
  assert.equal(filtersFromRoute({ range: 'custom' }).range, '24h')
  const c = filtersFromRoute({ range: 'custom', from: '1000', to: '2000' })
  assert.equal(c.range, 'custom')
  assert.deepEqual([c.customFrom, c.customTo], [1000, 2000])
})

test('接口查询串', () => {
  const now = 1_800_000_000_000
  const qs = new URLSearchParams(buildApiQuery({ ...defaultFilters(), module: 'uptime', range: '1h', kinds: ['change'], level: 'error', q: 'x' }, now))
  assert.equal(qs.get('module'), 'uptime')
  assert.equal(qs.get('from'), String(now - 3600e3))
  assert.equal(qs.get('to'), String(now))
  assert.equal(qs.get('kinds'), 'change')
  assert.equal(qs.get('level'), 'error')
  assert.equal(qs.get('limit'), '200')
  // 全部类别与默认级别不传参
  const all = new URLSearchParams(buildApiQuery({ ...defaultFilters(), kinds: ['change', 'event', 'audit', 'log', 'uptime'] }, now))
  assert.equal(all.has('kinds'), false)
  assert.equal(all.has('level'), false)
  const custom = new URLSearchParams(buildApiQuery({ ...defaultFilters(), range: 'custom', customFrom: 5, customTo: 9 }, now))
  assert.deepEqual([custom.get('from'), custom.get('to')], ['5', '9'])
})

test('自定义范围未选完时不写入地址', () => {
  assert.deepEqual(filtersToRoute({ ...defaultFilters(), range: 'custom' }), {})
  assert.deepEqual(filtersToRoute({ ...defaultFilters(), range: 'custom', customFrom: 1, customTo: 2 }), { range: 'custom', from: '1', to: '2' })
  assert.deepEqual(filtersToRoute({ ...defaultFilters(), range: '7d' }), { range: '7d' })
})

import { wantsLogs } from '../src/timeline.ts'

test('运行日志级别：默认警告以上不写进请求，显式选择时才带 logLevel；只在包含运行日志类别时生效', async () => {
  const { buildApiQuery, defaultFilters, filtersFromRoute, filtersToRoute } = await import('../src/timeline.ts')
  const f = defaultFilters()
  assert.equal(new URLSearchParams(buildApiQuery(f, 1e12)).get('logLevel'), null)
  f.logLevel = 'info'
  assert.equal(new URLSearchParams(buildApiQuery(f, 1e12)).get('logLevel'), 'info')
  assert.equal(filtersToRoute(f).logLevel, 'info')
  assert.equal(filtersFromRoute({ logLevel: 'debug' }).logLevel, 'debug')
  assert.equal(filtersFromRoute({ logLevel: 'bogus' }).logLevel, 'warn')
  f.kinds = ['change']
  assert.equal(wantsLogs(f), false)
  assert.equal(new URLSearchParams(buildApiQuery(f, 1e12)).get('logLevel'), null)
})

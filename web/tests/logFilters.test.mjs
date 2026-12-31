// 日志筛选状态与查询参数的单元测试
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { FIELDS_MAX, addFieldCond, advancedCount, carryFilters, clearChip, emptyFilters, filterChips, filterQuery, filtersActive, isPastFixedRange, kindsOf, moduleIdOf, rangeStart, resetFilters } from '../src/logFilters.ts'

const web = kindsOf('webservice')
const plain = kindsOf('ddns')

test('moduleIdOf 区分模块日志与系统日志', () => {
  assert.equal(moduleIdOf('/api/webservice/logs'), 'webservice')
  assert.equal(moduleIdOf('/api/logs'), '')
  assert.equal(moduleIdOf('/api/x/logs/export'), '')
})

test('filterQuery 只带模块支持的条件，边界与时间取较晚者', () => {
  const f = { ...emptyFilters(), level: 'warn', q: ' 后端 ', host: 'a.example', status: '5xx', site: 's1' }
  const now = Date.parse('2026-12-22T06:00:00Z')
  const qWeb = new URLSearchParams(filterQuery(f, { kinds: web, hide: { banned: true, admin: false }, now }).slice(1))
  assert.equal(qWeb.get('level'), 'warn')
  assert.equal(qWeb.get('q'), '后端')
  assert.equal(qWeb.get('host'), 'a.example')
  assert.equal(qWeb.get('status'), '5xx')
  assert.equal(qWeb.get('site'), 's1')
  assert.equal(qWeb.get('hideBanned'), '1')
  assert.equal(qWeb.get('hideAdmin'), null)
  const qPlain = new URLSearchParams(filterQuery(f, { kinds: plain, now }).slice(1))
  assert.equal(qPlain.get('host'), null)
  assert.equal(qPlain.get('status'), null)
  assert.equal(qPlain.get('site'), null)
  // 没有条件时为空串
  assert.equal(filterQuery(emptyFilters(), { kinds: plain }), '')
  // 序号边界
  assert.equal(new URLSearchParams(filterQuery(emptyFilters(), { kinds: plain, after: 42 }).slice(1)).get('after'), '42')
  assert.equal(filterQuery(emptyFilters(), { kinds: plain, after: 0 }), '')
  // 相对范围与边界时间取较晚者
  const r = { ...emptyFilters(), range: '1h' }
  const late = '2026-12-22T05:30:00.000Z'
  assert.equal(new URLSearchParams(filterQuery(r, { kinds: plain, now, afterTime: late }).slice(1)).get('from'), late)
  const early = '2026-12-22T04:00:00.000Z'
  assert.equal(new URLSearchParams(filterQuery(r, { kinds: plain, now, afterTime: early }).slice(1)).get('from'), '2026-12-22T05:00:00.000Z')
})

test('advancedCount 与 filtersActive', () => {
  const f = { ...emptyFilters(), level: 'error', ip: '1.2.3.4' }
  assert.equal(advancedCount(f, plain, false), 1)
  assert.equal(advancedCount(f, plain, true), 2)
  assert.equal(filtersActive(emptyFilters(), plain), false)
  assert.equal(filtersActive({ ...emptyFilters(), status: '5xx' }, plain), false, '不支持的条件不算生效')
  assert.equal(filtersActive({ ...emptyFilters(), status: '5xx' }, web), true)
  // 自定义范围清空日期时不算生效
  assert.equal(advancedCount({ ...emptyFilters(), range: 'custom', custom: null }, plain, false), 0)
})

test('resetFilters 保留入口约束', () => {
  const r = resetFilters({ site: 'nas', listener: 'k1', listenerLabel: 'L', q: 'x', level: 'error' })
  assert.equal(r.site, 'nas')
  assert.equal(r.listener, 'k1')
  assert.equal(r.listenerLabel, 'L')
  assert.equal(r.q, '')
  assert.equal(r.level, 'all')
})

test('carryFilters 保留公共条件，移除不适用的条件并列出', () => {
  const prev = { ...emptyFilters(), q: '后端', ip: '10.0.0.0/8', level: 'warn', range: '1h', status: '502', host: 'a', site: 's', listener: 'k', source: 'r1' }
  const toWaf = carryFilters(prev, kindsOf('waf'))
  assert.equal(toWaf.filters.q, '后端')
  assert.equal(toWaf.filters.ip, '10.0.0.0/8')
  assert.equal(toWaf.filters.level, 'warn')
  assert.equal(toWaf.filters.range, '1h')
  assert.equal(toWaf.filters.host, 'a', 'WAF 支持域名')
  assert.deepEqual(toWaf.dropped.sort(), ['listener', 'site', 'source', 'status'])
  const back = carryFilters(toWaf.filters, web)
  assert.equal(back.filters.q, '后端')
  assert.deepEqual(back.dropped, [])
})

test('filterChips 与 clearChip', () => {
  const f = { ...emptyFilters(), level: 'error', q: 'x', status: '5xx', range: '15m', site: 's' }
  const chips = filterChips(f, web)
  assert.deepEqual(chips.map((c) => c.key), ['level', 'q', 'status', 'range'])
  clearChip(f, 'range')
  clearChip(f, 'level')
  clearChip(f, 'q')
  assert.equal(f.range, 'all')
  assert.equal(f.level, 'all')
  assert.equal(f.q, '')
  // 入口带入的来源不作为用户条件列出
  assert.equal(filterChips({ ...emptyFilters(), source: 'r1' }, plain, { source: 'r1' }).length, 0)
  // 结构化字段精确匹配 ?field=k:v 与逐项移除
  const ff = { ...emptyFilters(), fields: ['req.x-client-id:abc', 'req.x-tenant-code:t1'] }
  assert.equal(filtersActive(ff, web), true)
  const fq = new URLSearchParams(filterQuery(ff, { kinds: web }).slice(1))
  assert.deepEqual(fq.getAll('field'), ['req.x-client-id:abc', 'req.x-tenant-code:t1'])
  const fChips = filterChips(ff, web)
  assert.deepEqual(fChips.map((c) => c.key), ['field:req.x-client-id:abc', 'field:req.x-tenant-code:t1'])
  clearChip(ff, 'field:req.x-client-id:abc')
  assert.deepEqual(ff.fields, ['req.x-tenant-code:t1'])
  clearChip(ff, 'fields')
  assert.deepEqual(ff.fields, [])
})

test('isPastFixedRange 与 rangeStart', () => {
  const now = Date.parse('2026-12-22T06:00:00Z')
  assert.equal(isPastFixedRange({ range: 'custom', custom: [new Date(now - 7200e3), new Date(now - 3600e3)] }, now), true)
  assert.equal(isPastFixedRange({ range: 'custom', custom: [new Date(now - 7200e3), new Date(now + 60e3)] }, now), false)
  assert.equal(isPastFixedRange({ range: '1h', custom: null }, now), false)
  assert.equal(rangeStart({ range: '15m' }, now), now - 15 * 60e3)
  assert.equal(rangeStart({ range: 'all' }, now), 0)
})

import { applyFilters, scopeQuery } from '../src/logFilters.ts'

test('applyFilters：公共条件只替换公共字段，整体替换保留入口约束', () => {
  const cur = { ...emptyFilters(), q: 'old', status: '5xx', site: 'nas' }
  assert.equal(applyFilters(cur, { token: 1, filters: { q: 'new', level: 'warn' }, all: false }, {}), true)
  assert.equal(cur.q, 'new')
  assert.equal(cur.level, 'warn')
  assert.equal(cur.status, '5xx', '非公共条件不动')
  assert.equal(applyFilters(cur, { token: 2, filters: { q: 'new', level: 'warn' }, all: false }, {}), false, '没有变化')
  const scoped = { ...emptyFilters(), q: 'x', site: 'nas', listener: 'k1' }
  applyFilters(scoped, { token: 3, filters: { level: 'error' }, all: true }, { site: 'nas', listener: 'k1' })
  assert.equal(scoped.q, '')
  assert.equal(scoped.level, 'error')
  assert.equal(scoped.site, 'nas')
  assert.equal(scoped.listener, 'k1')
  // 日期相同不算变化
  const d = [new Date(1), new Date(2)]
  const c2 = { ...emptyFilters(), range: 'custom', custom: d }
  assert.equal(applyFilters(c2, { token: 4, filters: { range: 'custom', custom: [new Date(1), new Date(2)] }, all: false }, {}), false)
})

test('scopeQuery 只带对象范围', () => {
  const f = { ...emptyFilters(), q: 'x', level: 'error', source: 'r1', site: 's', listener: 'k' }
  assert.equal(scopeQuery(f, web), '&source=r1&site=s&listener=k')
  assert.equal(scopeQuery(f, plain), '&source=r1')
  assert.equal(scopeQuery(emptyFilters(), web), '')
})

test('addFieldCond 重复点击保持筛选，同一字段取最后的值，数量不超过后端上限', () => {
  const f = emptyFilters()
  addFieldCond(f, 'req.x-client-id', 'a')
  addFieldCond(f, 'req.x-client-id', 'a')
  assert.deepEqual(f.fields, ['req.x-client-id:a'])
  addFieldCond(f, 'req.x-client-id', 'b:c')
  assert.deepEqual(f.fields, ['req.x-client-id:b:c'])
  for (let i = 0; i < FIELDS_MAX + 2; i++) {
    addFieldCond(f, `req.h${i}`, 'v')
  }
  assert.equal(f.fields.length, FIELDS_MAX)
  assert.equal(f.fields.at(-1), `req.h${FIELDS_MAX + 1}:v`)
})

test('carryFilters 附加请求头条件只在 Web 服务日志之间保留', () => {
  const prev = { ...emptyFilters(), fields: ['req.x-client-id:a', 'stage:issue'] }
  assert.deepEqual(carryFilters(prev, web).filters.fields, prev.fields)
  const r = carryFilters(prev, plain)
  assert.deepEqual(r.filters.fields, ['stage:issue'])
  assert.deepEqual(r.dropped, ['req.x-client-id'])
})

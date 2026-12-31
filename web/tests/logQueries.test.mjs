// 日志常用查询与查询链接的单元测试：默认只保存安全字段，链接只带白名单字段，按账户隔离
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { addSaved, applySaved, loadSaved, parseShared, pickFilters, savedKey, shareQuery, storeSaved, SAVED_MAX } from '../src/logQueries.ts'
import { emptyFilters } from '../src/logFilters.ts'

const f = { ...emptyFilters(), level: 'error', range: '1h', status: '5xx', q: 'secret word', ip: '10.0.0.5', site: 'nas' }

test('pickFilters 默认只保存安全字段，完整条件需明确勾选', () => {
  assert.deepEqual(pickFilters(f, false), { level: 'error', range: '1h', status: '5xx' })
  const full = pickFilters(f, true)
  assert.equal(full.q, 'secret word')
  assert.equal(full.ip, '10.0.0.5')
  assert.equal(full.site, 'nas')
  // 自定义时间范围与异常状态码不保存
  assert.deepEqual(pickFilters({ ...emptyFilters(), range: 'custom', status: '<script>' }, false), {})
})

test('applySaved 丢弃无效值', () => {
  const r = applySaved({ level: 'bogus', range: 'custom', status: '5xx;drop', q: 'x' })
  assert.equal(r.level, 'all')
  assert.equal(r.range, 'all')
  assert.equal(r.status, '')
  assert.equal(r.q, 'x')
})

test('按账户隔离保存，未知账户不保存，损坏内容丢弃', () => {
  const m = new Map()
  const s = { getItem: (k) => m.get(k) ?? null, setItem: (k, v) => m.set(k, v) }
  assert.equal(savedKey(''), '')
  assert.equal(storeSaved(s, '', []), false)
  const q = { id: '1', name: 'a', module: 'webservice', filters: { level: 'error' }, full: false, created: 1 }
  let list = addSaved([], q)
  list = addSaved(list, { ...q, id: '2' })
  assert.equal(list.length, 1, '同名覆盖')
  assert.equal(storeSaved(s, 'admin', list), true)
  assert.equal(loadSaved(s, 'admin').length, 1)
  assert.equal(loadSaved(s, 'viewer').length, 0)
  m.set('gately.logs.saved.bad', '{"x":1}')
  assert.deepEqual(loadSaved(s, 'bad'), [])
  m.set('gately.logs.saved.bad', '[{"id":1}]')
  assert.deepEqual(loadSaved(s, 'bad'), [])
  let many = []
  for (let i = 0; i < SAVED_MAX + 5; i++) {
    many = addSaved(many, { ...q, id: String(i), name: `n${i}` })
  }
  assert.equal(many.length, SAVED_MAX)
})

test('查询链接只带模块与白名单字段，解析时忽略其他参数', () => {
  assert.deepEqual(shareQuery('webservice', f), { source: 'webservice', level: 'error', range: '1h', status: '5xx' })
  assert.deepEqual(shareQuery('system', emptyFilters()), {})
  assert.deepEqual(parseShared({ source: 'x', level: 'warn', q: 'secret', ip: '1.2.3.4', status: '404' }), { level: 'warn', status: '404' })
  assert.equal(parseShared({ q: 'x' }), null)
  assert.equal(parseShared({ level: 'nope' }), null)
})

test('级别 debug 等同全部：还原保存的条件或查询链接时归为 all', () => {
  assert.equal(applySaved({ level: 'debug' }).level, 'all')
  assert.equal(applySaved({ level: 'warn' }).level, 'warn')
  assert.equal(applySaved({ level: 'trace' }).level, 'all')
})

test('开启跨模块查看时把 apply 换成当前条件，关闭后重新挂载的查看器沿用离开前的条件', async () => {
  const { readFileSync } = await import('node:fs')
  const src = readFileSync(new URL('../src/views/Logs.vue', import.meta.url), 'utf8')
  assert.match(src, /watch\(multi, \(on\) => \{\s*if \(on && current\.value\) \{\s*apply\.value = \{ token: \+\+applyToken, filters: \{ \.\.\.current\.value \}, all: true \}/)
})

test('字段条件只在保存完整条件时保存，还原时丢弃损坏内容', () => {
  const g = { ...emptyFilters(), fields: ['req.referer:https://a.test/?x=1,2', 'req.x-client-id:a'] }
  assert.equal(pickFilters(g, false).fields, undefined)
  assert.deepEqual(applySaved(pickFilters(g, true)).fields, g.fields)
  assert.deepEqual(applySaved({ fields: '{bad' }).fields, [])
  assert.deepEqual(applySaved({ fields: '["x",1,"a:b"]' }).fields, ['a:b'])
  assert.equal(shareQuery('webservice', g).fields, undefined)
})

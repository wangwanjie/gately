// 日志来源过滤与解析的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { filterLogSources, resolveLogSource } from '../src/logSources.ts'

const opts = [
  { label: '系统日志', value: 'system' },
  { label: '动态域名', value: 'ddns' },
  { label: 'SSL 证书', value: 'ssl' },
  { label: 'Web 服务', value: 'webservice' },
  { label: '端口转发', value: 'portforward' },
]

test('空关键词返回全部来源', () => {
  assert.deepEqual(filterLogSources(opts, ''), opts)
  assert.deepEqual(filterLogSources(opts, '   '), opts)
})

test('按名称匹配', () => {
  assert.deepEqual(
    filterLogSources(opts, '域名').map((o) => o.value),
    ['ddns'],
  )
})

test('按模块标识匹配且忽略大小写', () => {
  assert.deepEqual(
    filterLogSources(opts, 'WEB').map((o) => o.value),
    ['webservice'],
  )
  assert.deepEqual(
    filterLogSources(opts, 'ssl').map((o) => o.value),
    ['ssl'],
  )
})

test('首尾空白被忽略，无匹配时返回空数组', () => {
  assert.equal(filterLogSources(opts, ' ddns ').length, 1)
  assert.deepEqual(filterLogSources(opts, 'nothing'), [])
})

test('resolveLogSource：合法来源原样返回，其余回到 system', () => {
  assert.equal(resolveLogSource('ddns', opts), 'ddns')
  assert.equal(resolveLogSource('unknown', opts), 'system')
  assert.equal(resolveLogSource(undefined, opts), 'system')
  assert.equal(resolveLogSource(null, opts), 'system')
})

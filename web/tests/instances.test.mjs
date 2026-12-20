// 实例收藏纯函数测试：地址校验、重复判断、搜索、分组与同组内移动。node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { groupInstances, isDuplicate, matches, moveWithinGroup, normalizeUrl, urlParts, urlProblem } from '../src/instances.ts'

const mk = (key, group = '', alias = key, url = `https://${key}.example.com`, note = '') => ({ key, alias, url, group, note })

test('地址校验', () => {
  assert.equal(urlProblem('https://a.example.com:8443/path'), '')
  assert.equal(urlProblem('http://10.0.0.1:8080'), '')
  assert.equal(urlProblem(''), 'empty')
  assert.equal(urlProblem('a.example.com'), 'format')
  assert.equal(urlProblem('ftp://a.example.com'), 'format')
  assert.equal(urlProblem('https://user:pw@a.example.com'), 'credentials')
  assert.equal(urlProblem('https://user@a.example.com'), 'credentials')
  assert.equal(urlProblem('https://a.example.com/?token=1'), 'query')
  assert.equal(urlProblem('https://a.example.com?'), 'query')
})

test('重复判断忽略大小写与末尾斜杠', () => {
  assert.equal(normalizeUrl('HTTPS://A.Example.com/'), 'https://a.example.com')
  const list = [mk('a'), mk('b')]
  assert.equal(isDuplicate(list, 'https://A.example.com/'), true)
  assert.equal(isDuplicate(list, 'https://a.example.com', 'a'), false)
  assert.equal(isDuplicate(list, 'https://c.example.com'), false)
})

test('突出主机部分', () => {
  assert.deepEqual(urlParts('https://a.example.com:8443/x/y'), { prefix: 'https://', host: 'a.example.com:8443', rest: '/x/y' })
  assert.deepEqual(urlParts('weird'), { prefix: '', host: 'weird', rest: '' })
})

test('搜索覆盖别名、地址、分组与备注', () => {
  const i = mk('a', 'home', '家里 NAS', 'https://nas.example.com', '客厅')
  assert.equal(matches(i, '家里'), true)
  assert.equal(matches(i, 'NAS.EXAMPLE'), true)
  assert.equal(matches(i, 'HOME'), true)
  assert.equal(matches(i, '客厅'), true)
  assert.equal(matches(i, 'zzz'), false)
  assert.equal(matches(i, '  '), true)
})

test('分组按首次出现排列，未分组在最后', () => {
  const g = groupInstances([mk('a'), mk('b', 'x'), mk('c', 'y'), mk('d', 'x'), mk('e')])
  assert.deepEqual(g.map((x) => [x.name, x.items.map((i) => i.key)]), [
    ['x', ['b', 'd']],
    ['y', ['c']],
    ['', ['a', 'e']],
  ])
})

test('同组内移动跳过其他分组的条目', () => {
  const list = [mk('a', 'x'), mk('b', 'y'), mk('c', 'x'), mk('d', 'x')]
  assert.deepEqual(moveWithinGroup(list, 'c', -1).map((i) => i.key), ['c', 'b', 'a', 'd'])
  assert.deepEqual(moveWithinGroup(list, 'c', 1).map((i) => i.key), ['a', 'b', 'd', 'c'])
  // 组内第一个上移、最后一个下移时不变
  assert.equal(moveWithinGroup(list, 'a', -1), list)
  assert.equal(moveWithinGroup(list, 'd', 1), list)
  assert.equal(moveWithinGroup(list, 'zz', 1), list)
})

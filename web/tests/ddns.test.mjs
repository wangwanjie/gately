// 动态域名页面纯函数的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  TASK_DEFAULTS,
  advancedDiffs,
  applyProxyMode,
  fqdn,
  knownZones,
  missingZones,
  newRecord,
  proxiable,
  proxyMode,
  recordProxied,
  removedRecords,
  valueForType,
} from '../src/ddns.ts'

test('fqdn：主机记录为空或 @ 时为主域名', () => {
  assert.equal(fqdn({ sub: 'www', zone: 'example.com' }), 'www.example.com')
  assert.equal(fqdn({ sub: '@', zone: 'example.com' }), 'example.com')
  assert.equal(fqdn({ sub: '', zone: 'example.com' }), 'example.com')
  assert.equal(fqdn({ sub: '', zone: '' }), '')
})

test('proxiable 与 proxyMode：只有 A/AAAA/CNAME 可代理，其余总显示跟随', () => {
  assert.equal(proxiable('A'), true)
  assert.equal(proxiable('CNAME'), true)
  assert.equal(proxiable('TXT'), false)
  assert.equal(proxyMode({ type: 'A', proxied: true }), 'on')
  assert.equal(proxyMode({ type: 'AAAA', proxied: false }), 'off')
  assert.equal(proxyMode({ type: 'A', proxied: null }), '')
  assert.equal(proxyMode({ type: 'A' }), '')
  assert.equal(proxyMode({ type: 'TXT', proxied: true }), '')
})

test('applyProxyMode：跟随任务时删除字段，不提交 null', () => {
  const r = newRecord('A')
  applyProxyMode(r, 'on')
  assert.equal(r.proxied, true)
  applyProxyMode(r, 'off')
  assert.equal(r.proxied, false)
  applyProxyMode(r, '')
  assert.equal('proxied' in r, false)
  // 未知选项按跟随处理
  r.proxied = true
  applyProxyMode(r, 'x')
  assert.equal('proxied' in r, false)
})

test('recordProxied：记录指定优先，否则看任务设置', () => {
  assert.equal(recordProxied(false, { type: 'A', proxied: true }, 'true'), false)
  assert.equal(recordProxied(true, { type: 'TXT', proxied: true }, 'true'), false)
  assert.equal(recordProxied(true, { type: 'A', proxied: false }, 'true'), false)
  assert.equal(recordProxied(true, { type: 'A' }, ' TRUE '), true)
  assert.equal(recordProxied(true, { type: 'A' }, 'false'), false)
  assert.equal(recordProxied(true, { type: 'A' }), false)
})

test('newRecord：沿用主域名，值为对应变量', () => {
  assert.deepEqual(newRecord('A', 'example.com'), { enable: true, zone: 'example.com', sub: '', type: 'A', value: '{ipv4Addr}', ttl: 0, line: '', remark: '' })
  assert.equal(newRecord('AAAA').value, '{ipv6Addr}')
  assert.equal(newRecord('AAAA').zone, '')
})

test('valueForType：只替换空值与另一地址族变量', () => {
  assert.equal(valueForType('A', ''), '{ipv4Addr}')
  assert.equal(valueForType('A', '{ipv6Addr}'), '{ipv4Addr}')
  assert.equal(valueForType('AAAA', '{ipv4Addr}'), '{ipv6Addr}')
  assert.equal(valueForType('A', '1.2.3.4'), '1.2.3.4')
  assert.equal(valueForType('CNAME', '{ipv4Addr}'), '{ipv4Addr}')
  assert.equal(valueForType('TXT', ''), '')
})

test('missingZones：空白也算未填', () => {
  assert.deepEqual(missingZones([{ zone: 'a.com' }, { zone: '' }, { zone: '  ' }, { zone: 'b.com' }]), [1, 2])
  assert.deepEqual(missingZones([]), [])
  assert.deepEqual(missingZones([{ zone: undefined }]), [0])
})

test('removedRecords：只列出被删掉的已保存记录', () => {
  const stored = [{ key: 'a' }, { key: 'b' }, { key: 'c' }, { key: '' }]
  assert.deepEqual(removedRecords(stored, [{ key: 'a' }, { key: 'c' }, {}]), [{ key: 'b' }])
  assert.deepEqual(removedRecords(stored, [{ key: 'a' }, { key: 'b' }, { key: 'c' }]), [])
  assert.deepEqual(removedRecords([], [{ key: 'a' }]), [])
})

test('knownZones：同服务商去重并保持顺序', () => {
  const tasks = [
    { provider: 'cloudflare', records: [{ zone: 'a.com' }, { zone: 'b.com' }] },
    { provider: 'alidns', records: [{ zone: 'x.com' }] },
    { provider: 'cloudflare', records: [{ zone: 'a.com' }, { zone: 'c.com' }] },
  ]
  assert.deepEqual(knownZones(tasks, 'cloudflare'), ['a.com', 'b.com', 'c.com'])
  assert.deepEqual(knownZones(tasks, 'dnspod'), [])
})

test('advancedDiffs：与默认值比较', () => {
  assert.deepEqual(advancedDiffs({ ...TASK_DEFAULTS }), [false, false])
  assert.deepEqual(advancedDiffs({ forceInterval: 0, httpTimeout: 20 }), [true, false])
  assert.deepEqual(advancedDiffs({ forceInterval: 3600, httpTimeout: 30 }), [false, true])
})

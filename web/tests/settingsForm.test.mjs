// 设置页纯函数的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  changedKeys,
  denyWarningKeys,
  dirtySections,
  editableSettings,
  entryPathOf,
  formatKB,
  lockedByIds,
  mergeChanged,
  normalizeSettings,
  toggleModuleIds,
} from '../src/settingsForm.ts'

function base(over = {}) {
  return {
    listen: ':16680',
    httpsListen: '',
    forceHTTPS: false,
    safePath: '',
    lanOnly: false,
    denyMode: '',
    denyStatus: 200,
    denyPage: '',
    gatewaySSO: false,
    disableProxyHeaders: false,
    trustedProxies: null,
    maxLoginFailures: 5,
    lockMinutes: 15,
    loginGlobalLimit: 0,
    confirmTimeout: 0,
    timeZone: '',
    language: '',
    dnsServers: null,
    updateProxy: '',
    restrictOutbound: false,
    disableUpdateCheck: false,
    logLines: 1000,
    gcPercent: 100,
    maxProcs: 0,
    thirdLogin: null,
    disabledModules: ['wol', 'ddns'],
    modules: [{ id: 'ddns', title: 'DDNS' }],
    sessionHours: 24,
    totpTrustDays: 7,
    restartRequired: false,
    ...over,
  }
}

test('normalizeSettings 把 null 列表转成数组、模块排序、去掉重启标志', () => {
  const n = normalizeSettings(base({ restartRequired: true }))
  assert.deepEqual(n.dnsServers, [])
  assert.deepEqual(n.trustedProxies, [])
  assert.deepEqual(n.disabledModules, ['ddns', 'wol'])
  assert.equal(n.restartRequired, false)
  assert.deepEqual(n.thirdLogin, { enable: false, callbackBase: '', providers: [], allowed: [], skipTotp: false })
})

test('changedKeys：null 与空数组、模块顺序不同不算变动', () => {
  const saved = base()
  const cur = editableSettings(base({ disabledModules: ['ddns', 'wol'], dnsServers: [] }))
  assert.deepEqual(changedKeys(saved, cur), [])
})

test('changedKeys 只列出真正改过的字段，忽略只读字段', () => {
  const saved = base()
  const cur = base({ lockMinutes: 30, dnsServers: ['1.1.1.1'], restartRequired: true, modules: [], gatewayAvailable: true })
  assert.deepEqual(changedKeys(saved, cur), ['dnsServers', 'lockMinutes'])
  // 嵌套对象里的变动按整个顶层字段计
  const cur2 = base({ thirdLogin: { enable: true } })
  assert.deepEqual(changedKeys(saved, cur2), ['thirdLogin'])
})

test('mergeChanged 只覆盖改过的字段，保留其他页面期间保存的值', () => {
  const saved = base()
  const cur = base({ lockMinutes: 30 })
  // 期间在日志设置里把 logLines 改成了 5000
  const latest = base({ logLines: 5000, restartRequired: true })
  const out = mergeChanged(saved, cur, latest)
  assert.equal(out.lockMinutes, 30)
  assert.equal(out.logLines, 5000)
  // 只读字段取服务端最新值
  assert.equal(out.restartRequired, true)
  // 不修改入参
  assert.equal(latest.lockMinutes, 15)
})

test('mergeChanged 在没有改动时原样返回最新设置', () => {
  const latest = base({ logLines: 7 })
  assert.deepEqual(mergeChanged(base(), base(), latest), latest)
})

test('dirtySections 把字段映射到分区，未知字段忽略', () => {
  assert.deepEqual(dirtySections(['lockMinutes', 'denyPage']), ['sec-loginprotect', 'sec-restrict'])
  assert.deepEqual(dirtySections(['logLines']), [])
  assert.deepEqual(dirtySections([]), [])
  assert.deepEqual(dirtySections(['a'], { x: ['a'], y: ['b'] }), ['x'])
})

test('entryPathOf 补全前导斜杠并去空白', () => {
  assert.equal(entryPathOf(' abc '), '/abc')
  assert.equal(entryPathOf('/x'), '/x')
  assert.equal(entryPathOf('  '), '')
  assert.equal(entryPathOf(undefined), '')
})

test('formatKB 小于 1KB 显示字节，其余按 0.1KB 向上取整', () => {
  assert.equal(formatKB(0), '0 B')
  assert.equal(formatKB(1023), '1023 B')
  assert.equal(formatKB(1024), '1 KB')
  assert.equal(formatKB(64 * 1024), '64 KB')
  // 刚超出上限不会显示成与上限相同
  assert.equal(formatKB(64 * 1024 + 1), '64.1 KB')
})

test('denyWarningKeys 覆盖默认方式、入口、强制 HTTPS、关闭连接与无触发条件', () => {
  assert.deepEqual(denyWarningKeys(undefined), [])
  assert.deepEqual(denyWarningKeys({ denyMode: '', safePath: '/x', forceHTTPS: true, lanOnly: false }), [])
  assert.deepEqual(denyWarningKeys({ denyMode: 'notfound', safePath: '/x', forceHTTPS: true, lanOnly: false }), [
    'settings.restrict.deny.warnEntry',
    'settings.restrict.deny.warnHttp',
  ])
  assert.deepEqual(denyWarningKeys({ denyMode: 'drop', safePath: ' ', forceHTTPS: true, lanOnly: false }), [
    'settings.restrict.deny.warnPort',
    'settings.restrict.deny.warnNoTrigger',
  ])
  assert.deepEqual(denyWarningKeys({ denyMode: 'close', safePath: '', forceHTTPS: false, lanOnly: true }), ['settings.restrict.deny.warnPort'])
})

test('toggleModuleIds 关闭时加入列表，开启时逐层开启依赖并能处理循环依赖', () => {
  const mods = [
    { id: 'a', requires: ['b'] },
    { id: 'b', requires: ['c'] },
    { id: 'c', requires: ['a'] },
    { id: 'd' },
  ]
  assert.deepEqual(toggleModuleIds(['d'], mods, 'a', false), ['a', 'd'])
  assert.deepEqual(toggleModuleIds(['a', 'b', 'c', 'd'], mods, 'a', true), ['d'])
  assert.deepEqual(toggleModuleIds(null, undefined, 'x', true), [])
  assert.deepEqual(toggleModuleIds(['z', 'a'], [], 'm', false), ['a', 'm', 'z'])
})

test('lockedByIds 只返回开启中且依赖该模块的模块', () => {
  const mods = [
    { id: 'web', requires: ['ssl'] },
    { id: 'ddns', requires: ['ssl'] },
    { id: 'wol' },
  ]
  assert.deepEqual(lockedByIds(['ddns'], mods, 'ssl'), ['web'])
  assert.deepEqual(lockedByIds(null, mods, 'wol'), [])
  assert.deepEqual(lockedByIds([], undefined, 'ssl'), [])
})

test('修改二次验证有效期计入登录保护分区，0 会随保存提交', () => {
  const saved = base()
  const cur = base({ totpTrustDays: 0 })
  assert.deepEqual(changedKeys(saved, cur), ['totpTrustDays'])
  assert.deepEqual(dirtySections(changedKeys(saved, cur)), ['sec-loginprotect'])
  assert.equal(mergeChanged(saved, cur, base()).totpTrustDays, 0)
})

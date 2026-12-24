// 总览服务状态的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { attentionItems, firstAttention, isIgnored, parseIgnored, pruneIgnored, recentProblems, serviceLevel, withIgnored } from '../src/overviewStatus.ts'

test('serviceLevel 取最严重的等级', () => {
  assert.equal(serviceLevel([{ label: '启用的证书', value: '2' }, { label: '最近到期', value: 'x 剩余 6 天', level: 'error' }]), 'error')
  assert.equal(serviceLevel([{ label: '封禁中', value: '0' }, { label: '防火墙', value: '未生效', level: 'warn' }]), 'warn')
  assert.equal(serviceLevel([{ label: '运行中的监听', value: '2 / 2', level: 'ok' }, { label: '站点', value: '4' }]), 'ok')
})

test('serviceLevel 没有配置或未启用时为 idle', () => {
  assert.equal(serviceLevel([{ label: '运行中', value: '0 / 0', level: 'ok' }, { label: '活动连接', value: '0' }]), 'idle')
  assert.equal(serviceLevel([{ label: '状态', value: '未启用', level: 'info' }]), 'idle')
  assert.equal(serviceLevel([{ label: '实例', value: '0' }, { label: '已拦截', value: '0', level: 'info' }]), 'idle')
  // 已配置但暂时没有连接仍算正常
  assert.equal(serviceLevel([{ label: '运行中', value: '1 / 1', level: 'ok' }, { label: '活动连接', value: '0' }]), 'ok')
})

test('serviceLevel 性能监控：有启用规则且无告警为 ok，无启用规则为 idle（issue #198）', () => {
  assert.equal(serviceLevel([{ label: '告警规则', value: '1', level: 'ok' }, { label: '触发中的告警', value: '0', level: 'ok' }]), 'ok')
  assert.equal(serviceLevel([{ label: '告警规则', value: '0', level: 'info' }, { label: '触发中的告警', value: '0', level: 'ok' }]), 'idle')
  assert.equal(serviceLevel([{ label: '告警规则', value: '1', level: 'ok' }, { label: '触发中的告警', value: '1', level: 'error' }]), 'error')
})

test('firstAttention 先错误后警告', () => {
  assert.equal(firstAttention(['ok', 'warn', 'error']), 2)
  assert.equal(firstAttention(['ok', 'warn', 'idle']), 1)
  assert.equal(firstAttention(['ok', 'idle']), -1)
})

test('attentionItems 只取警告与错误项，错误在前，同级保持模块顺序', () => {
  const services = [
    { id: 'ddns', title: 'DDNS', path: '/ddns', level: 'warn', items: [{ label: '运行中的记录', value: '3' }, { label: '同步失败', value: '1', level: 'warn' }] },
    { id: 'web', title: 'Web', path: '/web', level: 'ok', items: [{ label: '运行中的监听', value: '2 / 2', level: 'ok' }] },
    { id: 'ssl', title: 'SSL', path: '/ssl', level: 'error', items: [{ label: '最近到期', value: 'a 剩余 3 天', level: 'error' }] },
    { id: 'guard', title: 'Guard', path: '/guard', level: 'warn', items: [{ label: '防火墙', value: '未生效', level: 'warn' }, { label: '规则异常', value: '2', level: 'warn' }] },
    { id: 'stun', title: 'STUN', path: '/stun', level: 'idle', items: [{ label: '已穿透', value: '0 / 0' }] },
  ]
  const out = attentionItems(services)
  assert.deepEqual(
    out.map((x) => `${x.moduleId}/${x.level}/${x.label}`),
    ['ssl/error/最近到期', 'ddns/warn/同步失败', 'guard/warn/防火墙', 'guard/warn/规则异常'],
  )
  assert.equal(out[0].path, '/ssl')
  assert.equal(out[0].value, 'a 剩余 3 天')
  // key 唯一，供 v-for 使用
  assert.equal(new Set(out.map((x) => x.key)).size, out.length)
})

test('attentionItems 全部正常时为空；模块异常但没有标级的摘要项时用第一项兜底', () => {
  assert.deepEqual(attentionItems([{ id: 'web', title: 'Web', path: '/web', level: 'ok', items: [{ label: 'x', value: '1' }] }]), [])
  assert.deepEqual(attentionItems([]), [])
  const out = attentionItems([{ id: 'x', title: 'X', path: '/x', level: 'error', items: [{ label: '状态', value: '异常' }] }])
  assert.equal(out.length, 1)
  assert.equal(out[0].level, 'error')
  assert.equal(out[0].label, '状态')
})

test('recentProblems 只留警告与错误，按时间倒序截取', () => {
  const entries = [
    { time: '2026-12-22T10:00:00Z', level: 'info', id: 1 },
    { time: '2026-12-22T09:00:00Z', level: 'warn', id: 2 },
    { time: '2026-12-22T11:00:00Z', level: 'error', id: 3 },
    { time: 'bad', level: 'warn', id: 4 },
    { time: '2026-12-22T08:00:00Z', level: 'warn', id: 5 },
  ]
  assert.deepEqual(recentProblems(entries, 3).map((e) => e.id), [3, 2, 5])
  assert.deepEqual(recentProblems(entries).map((e) => e.id), [3, 2, 5, 4])
  assert.deepEqual(recentProblems(entries, 0), [])
  // 不修改传入的数组
  assert.equal(entries[0].id, 1)
})

const attnOf = (value, level = 'warn') => ({ key: 'guard:1', moduleId: 'guard', title: 'Guard', path: '/guard', level, label: '规则异常', value })

test('忽略条目后不再提示，内容或等级变化时重新提示（issue #225）', () => {
  const ignored = withIgnored(attnOf('1'), {})
  assert.equal(isIgnored(attnOf('1'), ignored), true)
  assert.equal(isIgnored(attnOf('2'), ignored), false)
  assert.equal(isIgnored(attnOf('1', 'error'), ignored), false)
  assert.equal(isIgnored({ ...attnOf('1'), moduleId: 'web' }, ignored), false)
})

test('恢复正常后清掉忽略记录，再次出现会重新提示', () => {
  const ignored = withIgnored(attnOf('1'), {})
  assert.equal(pruneIgnored([attnOf('1')], ignored), ignored)
  assert.deepEqual(pruneIgnored([], ignored), {})
  assert.deepEqual(pruneIgnored([attnOf('2')], ignored), {})
})

test('parseIgnored 忽略损坏的本地记录', () => {
  for (const raw of [null, '', '{', '[]', 'null', '1']) {
    assert.deepEqual(parseIgnored(raw), {})
  }
  assert.deepEqual(parseIgnored('{"a:b":"warn|1","c":2}'), { 'a:b': 'warn|1' })
})

// 维护计划的纯函数测试。node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { backendOptions, backendText, defaultPlan, matchedSites, parseBackend, planBody, siteOptions, siteTargets } from '../src/maintenance.ts'
import { cleanSchedule, isoOffset, scheduleError } from '../src/maintSchedule.ts'

const site = (o) => ({ key: 's', name: '', domains: [], type: 'proxy', targets: [], locations: [], userRoutes: [], ...o })

test('后端地址解析与后端规则一致', () => {
  const good = {
    '192.168.1.10': '192.168.1.10',
    ' 192.168.1.10:8080 ': '192.168.1.10:8080',
    'http://192.168.1.10/app': '192.168.1.10:80',
    'https://NAS.local': 'nas.local:443',
    'NAS.': 'nas',
    '2001:db8::1': '2001:db8::1',
    '[2001:db8::1]': '2001:db8::1',
    '[2001:db8::1]:443': '[2001:db8::1]:443',
  }
  for (const [input, want] of Object.entries(good)) {
    assert.equal(backendText(input), want, input)
  }
  for (const bad of ['', ':80', 'a b', 'nas:0', 'nas:65536', 'nas:http', 'ftp://nas', 'http://', '10.0.0.0/24', '10.0.0.256', '-x']) {
    assert.equal(parseBackend(bad), null, bad)
  }
})

test('站点后端包含分路径与按用户分流，跳过拒绝访问的路径', () => {
  const s = site({
    targets: ['http://10.0.0.1:8080 weight=2', 'https://nas'],
    locations: [{ prefix: '/a', targets: ['http://10.0.0.2:1'] }, { prefix: '/b', targets: ['http://10.0.0.3:1'], deny: '404' }],
    userRoutes: [{ users: ['u'], targets: ['http://10.0.0.1:8080'] }],
  })
  assert.deepEqual(siteTargets(s), ['10.0.0.1:8080', 'nas:443', '10.0.0.2:1'])
  // 静态站点只看分路径后端
  assert.deepEqual(siteTargets({ ...s, type: 'static', userRoutes: [] }), ['10.0.0.2:1'])
  // 非反向代理站点只有分路径后端（#237），站点后端不生效
  assert.deepEqual(siteTargets({ ...s, type: 'text', userRoutes: [] }), ['10.0.0.2:1'])
  assert.deepEqual(siteTargets({ ...s, type: 'text', userRoutes: [], locations: [] }), [])
})

test('可选站点、后端选项与影响范围', () => {
  const listeners = [{
    key: 'l1', name: '主', port: 80, default: site({ enable: true, targets: ['http://10.0.0.9:1'] }),
    sites: [site({ key: 'a', name: '网盘', targets: ['http://10.0.0.1:8080'] }), site({ key: 'b', domains: ['b.test'], targets: ['http://10.0.0.1:9090'] }), site({ key: 'c', type: 'close' })],
  }, { key: 'l2', name: '', port: 81, sites: null, default: site({ enable: false }) }]
  const opts = siteOptions(listeners, '默认站点')
  assert.deepEqual(opts.map((o) => [o.value, o.label]), [['l1/a', '网盘'], ['l1/b', 'b.test'], ['l1/default', '默认站点']])
  assert.deepEqual(backendOptions(opts)[0], { value: '10.0.0.1', sites: ['网盘', 'b.test'] })
  const hit = (sites, backends) => matchedSites({ sites, backends }, opts).map((o) => o.value)
  assert.deepEqual(hit([], ['10.0.0.1']), ['l1/a', 'l1/b'])
  assert.deepEqual(hit([], ['10.0.0.1:9090']), ['l1/b'])
  assert.deepEqual(hit(['l1/default'], ['10.0.0.1:8080', '无 效']), ['l1/a', 'l1/default'])
})

test('默认计划有效，编辑时去掉运行状态，提交时清掉无关字段', () => {
  const p = defaultPlan(new Date('2026-12-26T10:20:00Z'))
  assert.equal(scheduleError(p), '')
  assert.equal(p.start, '2026-12-26T11:00:00.000Z')
  const body = planBody({ ...p, key: 'k', end: undefined, duration: undefined, days: undefined, active: true, until: 'x', nextStart: null, matched: [] })
  assert.ok(!('active' in body) && !('matched' in body) && !('until' in body))
  assert.deepEqual([body.end, body.duration, body.days], ['', 60, []])
  const daily = cleanSchedule({ kind: 'daily', start: '03:00', end: 'x', duration: 5, days: [1] })
  assert.deepEqual([daily.end, daily.days], ['', []])
  assert.equal(isoOffset('2026-12-26T19:00:00.5+08:00'), '+08:00')
  assert.equal(isoOffset('2026-12-26T19:00:00Z'), 'Z')
  assert.equal(isoOffset(null), '')
})

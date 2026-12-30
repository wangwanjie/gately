// Web 服务页面纯函数的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  cleanSiteForSave,
  emptyListener,
  emptySite,
  headerKey,
  hostPort,
  listenerAdvCount,
  listenerLabel,
  normalizeSiteDraft,
  plainListener,
  runningCacheSite,
  cleanLocation,
  locationMode,
  setLocationMode,
  siteAuthState,
  siteBasicAdvCount,
  siteHasAuth,
  siteMatches,
  siteRows,
  siteSecurityAdvCount,
  siteSummary,
  splitCsv,
  statKey,
  stripShareLinks,
} from '../src/webSite.ts'

const site = (extra = {}) => ({ ...emptySite(), ...extra })

test('splitCsv 按中英文逗号与空白拆分并去掉空项', () => {
  assert.deepEqual(splitCsv('a, b，c  d\n e'), ['a', 'b', 'c', 'd', 'e'])
  assert.deepEqual(splitCsv(''), [])
  assert.deepEqual(splitCsv(' ,， '), [])
})

test('headerKey 不区分大小写，下划线与连字符相同', () => {
  assert.equal(headerKey(' Remote_User '), 'remote-user')
  assert.equal(headerKey('REMOTE-USER'), headerKey('remote_user'))
})

test('hostPort 与 listenerLabel', () => {
  assert.equal(hostPort({ listenIp: '', port: 443 }), '*:443')
  assert.equal(hostPort({ listenIp: '127.0.0.1', port: 80 }), '127.0.0.1:80')
  assert.equal(hostPort({ listenIp: '::1', port: 8443 }), '[::1]:8443')
  assert.equal(listenerLabel({ name: '', listenIp: '', port: 443 }), '*:443')
  assert.equal(listenerLabel({ name: '主站', listenIp: '', port: 443 }), '主站')
})

test('stripShareLinks 去掉分享链接且不改原对象', () => {
  const s = site({ shareLinks: [{ token: 'x' }] })
  const out = stripShareLinks(s)
  assert.deepEqual(out.shareLinks, [])
  assert.equal(s.shareLinks.length, 1)
})

test('plainListener 剥离运行态字段并深拷贝', () => {
  const view = { ...emptyListener(), key: 'k', running: true, error: 'x', stats: {}, upstreams: {}, firewall: 'ok', firewallFailed: false, siteCerts: {} }
  const out = plainListener(view)
  for (const k of ['running', 'error', 'stats', 'upstreams', 'firewall', 'firewallFailed', 'siteCerts']) {
    assert.equal(k in out, false, k)
  }
  assert.equal(out.key, 'k')
  out.default.name = 'changed'
  assert.equal(view.default.name, '')
})

test('siteRows：默认站点只有配置过才出现，并排在最后', () => {
  const l = { ...emptyListener(), sites: [site({ key: 'a' }), site({ key: 'b' })] }
  assert.deepEqual(siteRows(l).map((r) => r.index), [0, 1])
  assert.deepEqual(siteRows({ ...l, default: { ...l.default, enable: true } }).map((r) => r.index), [0, 1, -1])
  assert.equal(siteRows({ ...l, default: { ...l.default, targets: ['http://x'] } }).at(-1).isDefault, true)
  assert.equal(siteRows({ ...l, default: { ...l.default, type: 'close' } }).at(-1).isDefault, true)
  // sites 为 null（旧配置）不出错
  assert.deepEqual(siteRows({ ...l, sites: null }), [])
})

test('statKey：默认站点为 default，缺 key 时为空串', () => {
  assert.equal(statKey({ site: site(), index: -1, isDefault: true }), 'default')
  assert.equal(statKey({ site: site({ key: 'k' }), index: 0, isDefault: false }), 'k')
  assert.equal(statKey({ site: site(), index: 0, isDefault: false }), '')
})

test('siteHasAuth 识别三种认证', () => {
  assert.equal(siteHasAuth(site()), false)
  assert.equal(siteHasAuth(site({ basicAuth: true })), true)
  assert.equal(siteHasAuth(site({ webAuth: true })), true)
  assert.equal(siteHasAuth(site({ forwardAuth: { url: 'http://a', loginUrl: '', copyHeaders: [] } })), true)
})

test('siteSummary 按类型生成说明', () => {
  assert.equal(siteSummary(site({ targets: ['http://a', 'http://b'] })), 'http://a | http://b')
  assert.equal(siteSummary(site({ targets: null })), '')
  assert.equal(siteSummary(site({ type: 'redirect', redirectCode: 301, redirectTo: 'https://x' })), '301 → https://x')
  assert.equal(siteSummary(site({ type: 'static', root: '/www' })), '/www')
  assert.equal(siteSummary(site({ type: 'panel', panel: 'p1' }), (k) => (k === 'p1' ? '首页' : undefined)), '首页')
  // 面板已删除时显示 key
  assert.equal(siteSummary(site({ type: 'panel', panel: 'gone' }), () => undefined), 'gone')
  assert.equal(siteSummary(site({ type: 'close' })), '444')
  assert.equal(siteSummary(site({ type: 'text', statusCode: 200, text: 'x'.repeat(40) })), `200 ${'x'.repeat(30)}`)
})

test('siteMatches 匹配域名、名称、分组、备注与说明', () => {
  const s = site({ name: 'NAS', group: '家里', remark: 'jellyfin', domains: ['nas.example.com'] })
  assert.ok(siteMatches(s, 'nas.example', ''))
  assert.ok(siteMatches(s, '家里', ''))
  assert.ok(siteMatches(s, 'jelly', ''))
  assert.ok(siteMatches(s, '10.0.0.2', 'http://10.0.0.2:8096'))
  assert.equal(siteMatches(s, 'other', ''), false)
})

test('normalizeSiteDraft 补全旧配置并深拷贝', () => {
  const old = { ...site(), ipSets: null, rewrites: null, locations: null, health: { enable: true }, cache: { enable: true, rules: null }, knockGrant: { rule: 'r', minutes: 0, v6Prefix: 0 }, errorPage: null, robots: undefined }
  const d = normalizeSiteDraft(old)
  assert.deepEqual(d.ipSets, [])
  assert.deepEqual(d.rewrites, [])
  assert.deepEqual(d.locations, [])
  assert.equal(d.health.enable, true)
  assert.equal(d.health.interval, 10)
  assert.deepEqual(d.cache.rules, [])
  assert.equal(d.cache.maxMb, 64)
  assert.equal(d.knockGrant.minutes, 360)
  assert.equal(d.knockGrant.v6Prefix, 64)
  assert.deepEqual(d.errorPage, { style: '', page: '', intercept: false, codes: '' })
  assert.equal(d.robots, '')
  d.health.path = '/x'
  assert.equal(old.health.path, undefined)
  // 不传时返回新站点
  assert.deepEqual(normalizeSiteDraft(), emptySite())
})

test('normalizeSiteDraft 把旧版 userHeader 并入身份请求头，已存在同名时不重复', () => {
  const d = normalizeSiteDraft(site({ userHeader: 'X-User', identityHeaders: [{ header: 'Remote-Email', field: 'email' }] }))
  assert.deepEqual(d.identityHeaders, [{ header: 'X-User', field: 'user' }, { header: 'Remote-Email', field: 'email' }])
  assert.equal('userHeader' in d, false)
  const d2 = normalizeSiteDraft(site({ userHeader: 'x_user', identityHeaders: [{ header: 'X-User', field: 'user' }] }))
  assert.equal(d2.identityHeaders.length, 1)
})

test('siteAuthState', () => {
  assert.deepEqual(siteAuthState(site(), false), { localAuthOn: false, hasBackends: true, richIdentityOn: false })
  assert.equal(siteAuthState(site({ type: 'static' }), false).hasBackends, false)
  // 非反向代理站点：启用认证且有分流规则才有后端
  assert.equal(siteAuthState(site({ type: 'static', webAuth: true, userRoutes: [{ users: ['a'], targets: ['http://x'] }] }), false).hasBackends, true)
  assert.equal(siteAuthState(site({ type: 'static', userRoutes: [{ users: ['a'], targets: ['http://x'] }] }), false).hasBackends, false)
  assert.equal(siteAuthState(site({ webAuth: true }), false).richIdentityOn, false)
  assert.equal(siteAuthState(site({ webAuth: true, sharedUsers: true }), false).richIdentityOn, true)
  assert.equal(siteAuthState(site(), true).richIdentityOn, true)
})

test('cleanSiteForSave：关闭转发认证清空设置，关闭认证清空分流与免认证选项', () => {
  const s = site({
    type: 'static',
    forwardAuth: { url: 'http://auth', loginUrl: 'x', copyHeaders: ['a'] },
    userRoutes: [{ users: ['a'], targets: ['http://x'] }],
    adminPass: true,
    trustAuthUsers: true,
    trustBackendAuth: true,
    identityHeaders: [{ header: 'Remote-User', field: 'user' }],
  })
  cleanSiteForSave(s, false)
  assert.deepEqual(s.forwardAuth, { url: '', loginUrl: '', loginFromLocation: false, copyHeaders: [] })
  assert.deepEqual(s.userRoutes, [])
  assert.equal(s.adminPass, false)
  assert.equal(s.trustAuthUsers, false)
  assert.equal(s.trustBackendAuth, false)
  // 非反向代理站点清空分流后没有后端，身份请求头一并清空
  assert.deepEqual(s.identityHeaders, [])
})

test('cleanSiteForSave：保留生效的设置，去掉空请求头与当前认证不能提供的字段', () => {
  const s = site({
    webAuth: true,
    adminPass: true,
    trustBackendAuth: true,
    userRoutes: [{ users: ['a'], targets: ['http://x'] }],
    identityHeaders: [
      { header: 'Remote-User', field: 'user' },
      { header: ' ', field: 'user' },
      { header: 'Remote-Email', field: 'email' },
    ],
  })
  cleanSiteForSave(s, false)
  assert.equal(s.adminPass, true)
  assert.equal(s.userRoutes.length, 1)
  // 自己认证的站点不能信任后端认证标记
  assert.equal(s.trustBackendAuth, false)
  // 未使用共享用户时没有邮箱可传
  assert.deepEqual(s.identityHeaders, [{ header: 'Remote-User', field: 'user' }])
  const rich = site({ webAuth: true, sharedUsers: true, identityHeaders: [{ header: 'Remote-Email', field: 'email' }] })
  cleanSiteForSave(rich, false)
  assert.equal(rich.identityHeaders.length, 1)
})

test('cleanSiteForSave：不自己认证的反向代理站点保留信任后端认证标记；断开连接清空分流', () => {
  const s = site({ trustBackendAuth: true })
  cleanSiteForSave(s, false)
  assert.equal(s.trustBackendAuth, true)
  const c = site({ type: 'close', webAuth: true, userRoutes: [{ users: ['a'], targets: ['http://x'] }] })
  cleanSiteForSave(c, false)
  assert.deepEqual(c.userRoutes, [])
  // 转发认证勾选时保留其设置
  const f = site({ forwardAuth: { url: 'http://auth', loginUrl: '', copyHeaders: [] } })
  cleanSiteForSave(f, true)
  assert.equal(f.forwardAuth.url, 'http://auth')
})

test('listenerAdvCount 统计非默认的高级项，HTTPS 专属项在 HTTP 监听下不计', () => {
  assert.equal(listenerAdvCount(emptyListener()), 0)
  const l = { ...emptyListener(), network: 'tcp4', httpPort: 80, accessPort: 443, minTls: '1.3', plainHttp: 'redirect', http3: true, ech: { enable: true, publicName: 'a' }, acceptProxyProtocol: true, countryMode: 'allow', countries: ['CN'], autoFirewall: true, remark: ' x ' }
  assert.equal(listenerAdvCount(l), 11)
  assert.equal(listenerAdvCount({ ...l, tls: false }), 7)
  assert.equal(listenerAdvCount({ ...emptyListener(), remark: '   ' }), 0)
})

test('siteBasicAdvCount 统计断开连接以外各类型站点的分路径后端', () => {
  const loc = { prefix: '/a', targets: [], stripPrefix: false, requestHeaders: [] }
  assert.equal(siteBasicAdvCount(site({ locations: [loc, loc] })), 2)
  assert.equal(siteBasicAdvCount(site({ type: 'static', locations: [loc] })), 1)
  assert.equal(siteBasicAdvCount(site({ type: 'panel', locations: [loc] })), 1)
  assert.equal(siteBasicAdvCount(site({ type: 'close', locations: [loc] })), 0)
  assert.equal(siteBasicAdvCount(site({ locations: null })), 0)
})

test('非反向代理站点的分路径后端（#216、#237）：算作有后端，切换到断开连接时保存前清空', () => {
  const loc = { prefix: '/api/', targets: ['http://10.0.0.2:6080'], stripPrefix: true, requestHeaders: [] }
  assert.equal(siteAuthState(site({ type: 'static', locations: [loc] }), false).hasBackends, true)
  assert.equal(siteAuthState(site({ type: 'static', locations: [] }), false).hasBackends, false)
  assert.equal(siteAuthState(site({ type: 'panel', locations: [loc] }), false).hasBackends, true)
  assert.equal(siteAuthState(site({ type: 'close', locations: [loc] }), false).hasBackends, false)
  // 静态文件站点有分路径后端时身份请求头保留
  const kept = cleanSiteForSave(site({ type: 'static', basicAuth: true, locations: [loc], identityHeaders: [{ field: 'user', header: 'X-User' }] }), false)
  assert.equal(kept.locations.length, 1)
  assert.equal(kept.identityHeaders.length, 1)
  const panel = cleanSiteForSave(site({ type: 'panel', panel: 'p1', locations: [loc] }), false)
  assert.equal(panel.locations.length, 1)
  const closed = cleanSiteForSave(site({ type: 'close', locations: [loc] }), false)
  assert.deepEqual(closed.locations, [])
  const proxy = cleanSiteForSave(site({ locations: [loc] }), false)
  assert.equal(proxy.locations.length, 1)
})

test('siteSecurityAdvCount 只统计当前条件下显示的非默认项', () => {
  assert.equal(siteSecurityAdvCount(site(), false), 0)
  assert.equal(siteSecurityAdvCount(site({ ipDenyList: ['1.2.3.4'], ipDenySets: ['k'], denyClose: true, cors: true }), false), 4)
  // 免认证选项需要基本或网页认证
  assert.equal(siteSecurityAdvCount(site({ adminPass: true, trustAuthUsers: true }), false), 0)
  assert.equal(siteSecurityAdvCount(site({ basicAuth: true, adminPass: true, trustAuthUsers: true }), false), 2)
  // 信任后端认证标记只对不自己认证的反向代理站点
  assert.equal(siteSecurityAdvCount(site({ trustBackendAuth: true }), false), 1)
  assert.equal(siteSecurityAdvCount(site({ trustBackendAuth: true }), true), 0)
  assert.equal(siteSecurityAdvCount(site({ type: 'static', trustBackendAuth: true }), false), 0)
})

test('runningCacheSite 只对运行中监听下已启用且开了缓存的已保存站点返回标识', () => {
  const on = site({ key: 's1', enable: true, cache: { ...emptySite().cache, enable: true } })
  const off = site({ key: 's2', enable: false, cache: { ...emptySite().cache, enable: true } })
  const owner = { running: true, sites: [on, off], default: site({ enable: false, cache: { ...emptySite().cache, enable: true } }) }
  assert.equal(runningCacheSite(owner, 's1'), 's1')
  // 停用的站点与停用的默认站点不在运行实例里，接口会返回 404
  assert.equal(runningCacheSite(owner, 's2'), '')
  assert.equal(runningCacheSite(owner, 'default'), '')
  assert.equal(runningCacheSite({ ...owner, default: site({ enable: true, cache: { ...emptySite().cache, enable: true } }) }, 'default'), 'default')
  assert.equal(runningCacheSite({ ...owner, running: false }, 's1'), '')
  assert.equal(runningCacheSite(owner, ''), '')
  assert.equal(runningCacheSite(undefined, 's1'), '')
})

test('分路径拒绝访问：设置与还原处理方式，保存前清空不生效的字段，静态站点只有拒绝规则时没有后端', () => {
  const loc = { prefix: '/login', targets: ['http://x'], stripPrefix: true, requestHeaders: ['A: 1'], upstreamH2c: true }
  setLocationMode(loc, '404')
  assert.equal(loc.deny, '404')
  const s = site({ type: 'static', locations: [loc] })
  assert.equal(siteAuthState(s, false).hasBackends, false)
  cleanSiteForSave(s, false)
  assert.deepEqual(s.locations, [{ prefix: '/login', targets: [], stripPrefix: false, requestHeaders: [], deny: '404' }])
  setLocationMode(s.locations[0], '')
  assert.equal('deny' in s.locations[0], false)
  assert.equal(siteAuthState(s, false).hasBackends, true)
})

test('分路径直接输出内容（#237）：处理方式互斥，保存只带该方式用到的字段，不算作有后端', () => {
  const loc = { prefix: '/go', targets: ['http://x'], stripPrefix: true, requestHeaders: ['A: 1'], upstreamH2c: true }
  setLocationMode(loc, 'redirect')
  assert.equal(locationMode(loc), 'redirect')
  assert.deepEqual([loc.redirectCode, loc.keepPath], [302, false])
  loc.redirectTo = 'https://a.test'
  // 不保留路径时去前缀没有意义
  assert.deepEqual(cleanLocation(loc), { prefix: '/go', targets: [], stripPrefix: false, requestHeaders: [], action: 'redirect', redirectTo: 'https://a.test', redirectCode: 302, keepPath: false })
  loc.keepPath = true
  assert.equal(cleanLocation(loc).stripPrefix, true)
  // 切换方式：标记互斥，之前填的内容留在草稿里，保存时不带
  setLocationMode(loc, '404')
  assert.deepEqual([loc.deny, 'action' in loc], ['404', false])
  setLocationMode(loc, 'panel')
  loc.panel = 'p1'
  assert.equal('deny' in loc, false)
  assert.deepEqual(cleanLocation(loc), { prefix: '/go', targets: [], stripPrefix: false, requestHeaders: [], action: 'panel', panel: 'p1' })
  assert.equal(siteAuthState(site({ type: 'panel', locations: [loc] }), false).hasBackends, false)
  setLocationMode(loc, '')
  assert.deepEqual(cleanLocation(loc), { prefix: '/go', targets: ['http://x'], stripPrefix: true, requestHeaders: ['A: 1'], upstreamH2c: true })
})

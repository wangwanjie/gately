// frp 页面纯函数的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  accessSummary,
  clientAdvancedDiffs,
  clientDisplayName,
  clientRuntimeSummary,
  emptyClient,
  emptyProxy,
  emptyServer,
  hostPort,
  isPortProxy,
  isSecretProxy,
  isWebProxy,
  pickClient,
  pickServer,
  proxyAdvancedDiffs,
  proxyDomains,
  proxyStats,
  serverAdvancedDiffs,
} from '../src/frp.ts'

test('hostPort：IPv6 加方括号，地址为空只显示端口', () => {
  assert.equal(hostPort('1.2.3.4', 7000), '1.2.3.4:7000')
  assert.equal(hostPort('::1', 7000), '[::1]:7000')
  assert.equal(hostPort('', 7000), '7000')
})

test('默认值：新建实例与代理的高级字段都未改动', () => {
  assert.equal(clientAdvancedDiffs(emptyClient()).filter(Boolean).length, 0)
  assert.equal(serverAdvancedDiffs(emptyServer()).filter(Boolean).length, 0)
  assert.equal(proxyAdvancedDiffs(emptyProxy('c1')).filter(Boolean).length, 0)
  assert.equal(emptyProxy('c1').client, 'c1')
  assert.equal(emptyServer().name, 'frps')
  assert.equal(emptyClient().serverPort, 7000)
})

test('高级字段计数：改动的字段计入', () => {
  const c = { ...emptyClient(), protocol: 'quic', quicMaxIdleTimeout: 30, extraConfig: '  ' }
  // 只有空白的附加配置不算改动
  assert.equal(clientAdvancedDiffs(c).filter(Boolean).length, 2)
  const s = { ...emptyServer(), dashboardPort: 7500, allowPorts: '6000-7000' }
  assert.equal(serverAdvancedDiffs(s).filter(Boolean).length, 2)
  assert.equal(proxyAdvancedDiffs({ ...emptyProxy(''), useEncryption: true }).filter(Boolean).length, 1)
})

test('pickClient：去掉运行状态，补齐旧版本缺少的字段', () => {
  const view = { key: 'k', name: 'a', enable: true, serverAddr: 'x', serverPort: 7000, token: '***', user: '', protocol: '', remark: '', state: { running: true }, error: '' }
  const c = pickClient(view)
  assert.equal('state' in c, false)
  assert.equal('error' in c, false)
  assert.deepEqual(c.access, { httpScheme: '', httpPort: 0, httpsPort: 0, subdomainHost: '' })
  assert.equal(c.quicKeepalivePeriod, 0)
  assert.equal(c.extraConfig, '')
})

test('pickServer：只保留实例字段，空名单统一为数组', () => {
  const view = { ...emptyServer(), key: 'k', ipList: null, ipSets: null, ipDenyList: null, ipDenySets: null, state: { running: false }, error: '', rejected: 3 }
  delete view.kcpBindPort
  const s = pickServer(view)
  assert.equal('state' in s, false)
  assert.equal('rejected' in s, false)
  assert.equal(s.key, 'k')
  assert.equal(s.kcpBindPort, 0)
  assert.deepEqual([s.ipList, s.ipSets, s.ipDenyList, s.ipDenySets], [[], [], [], []])
})

test('clientDisplayName：名称留空时用服务端地址，再为空时为 frpc', () => {
  assert.equal(clientDisplayName(' my ', 'h'), ' my ')
  assert.equal(clientDisplayName('  ', ' frp.example.com '), 'frp.example.com')
  assert.equal(clientDisplayName('', ''), 'frpc')
})

test('代理类型分类', () => {
  assert.deepEqual(['tcp', 'udp', 'http', 'https', 'stcp', 'xtcp', 'x'].map(isPortProxy), [true, true, false, false, false, false, false])
  assert.deepEqual(['http', 'https', 'tcp'].map(isWebProxy), [true, true, false])
  assert.deepEqual(['stcp', 'xtcp', 'tcp'].map(isSecretProxy), [true, true, false])
})

test('proxyDomains：子域名拼接与访问链接', () => {
  const p = { ...emptyProxy('c'), type: 'http', customDomains: ['a.example.com', '*.w.example.com'], subdomain: 'nas' }
  const access = { httpScheme: 'https', httpPort: 8080, httpsPort: 0, subdomainHost: 'frp.example.com' }
  const r = proxyDomains(p, access)
  assert.deepEqual(r.map((x) => x.domain), ['a.example.com', '*.w.example.com', 'nas.frp.example.com'])
  assert.ok(r[0].link && r[0].link.href.startsWith('https://a.example.com:8080'))
  // 通配域名不生成链接
  assert.equal(r[1].link, null)
  // https 代理没填 https 端口时不生成链接；没有 access 时只有自定义域名
  assert.ok(proxyDomains({ ...p, type: 'https' }, access).every((x) => x.link === null))
  assert.deepEqual(proxyDomains(p, undefined).map((x) => x.domain), ['a.example.com', '*.w.example.com'])
  assert.deepEqual(proxyDomains({ ...p, customDomains: null, subdomain: '' }, access), [])
})

test('accessSummary 与 proxyStats', () => {
  assert.equal(accessSummary({ access: { httpScheme: '', httpPort: 80, httpsPort: 443, subdomainHost: 'x.com' } }), 'http → http:80 · https → https:443 · *.x.com')
  assert.equal(accessSummary({ access: { httpScheme: '', httpPort: 0, httpsPort: 0, subdomainHost: '' } }), '')
  assert.equal(accessSummary({}), '')
  assert.equal(proxyStats([{ enable: true }, { enable: false }]), '1 / 2')
  assert.equal(proxyStats([]), '0 / 0')
})

test('clientRuntimeSummary：未启用或未运行为 null，读取失败标为异常', () => {
  const rt = { running: true, proxies: [{ name: 'a', type: 'tcp', status: 'running' }, { name: 'b', type: 'tcp', status: 'start error' }] }
  assert.equal(clientRuntimeSummary(false, rt), null)
  assert.equal(clientRuntimeSummary(true, undefined), null)
  assert.equal(clientRuntimeSummary(true, { ...rt, running: false }), null)
  assert.deepEqual(clientRuntimeSummary(true, rt), { unavailable: false, running: 1, total: 2, bad: true })
  assert.deepEqual(clientRuntimeSummary(true, { running: true, proxies: [] }), { unavailable: false, running: 0, total: 0, bad: false })
  assert.equal(clientRuntimeSummary(true, { ...rt, error: 'x' }).unavailable, true)
})

// 站点体检前端纯函数的单元测试：node --test tests/（Node 22.18+ 可直接加载 .ts）
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { registerHooks } from 'node:module'
import { join } from 'node:path'

// siteDiag.ts 依赖的 ./i18n 会加载语言包，测试时换成最小替身：返回键名与参数，便于断言
const stubs = {
  './i18n': 'export const t = (k, p) => (p ? k + JSON.stringify(p) : k)',
}
registerHooks({
  resolve(specifier, context, next) {
    if (context.parentURL?.includes('/src/') && stubs[specifier]) {
      return { url: 'data:text/javascript,' + encodeURIComponent(stubs[specifier]), shortCircuit: true }
    }
    if (specifier.startsWith('.') && !/\.\w+$/.test(specifier) && context.parentURL?.includes('/src/')) {
      return next(specifier + '.ts', context)
    }
    return next(specifier, context)
  },
})

const d = await import('../src/siteDiag.ts')

const ev = (code, status = 'info', params) => ({ code, status, params })

test('状态按严重程度排序，同级保持原顺序', () => {
  assert.deepEqual(['error', 'warn', 'ok', 'info', 'skip'].map(d.statusRank), [4, 3, 2, 1, 0])
  assert.equal(d.statusRank('unknown'), 0)
  const list = [ev('a', 'ok'), ev('b', 'error'), ev('c', 'info'), ev('d', 'warn'), ev('e', 'error'), ev('f', 'skip')]
  assert.deepEqual(
    d.sortByStatus(list).map((x) => x.code),
    ['b', 'e', 'd', 'a', 'c', 'f'],
  )
  // 不修改入参
  assert.equal(list[0].code, 'a')
  assert.equal(d.worstStatus(['ok', 'info', 'warn']), 'warn')
  assert.equal(d.worstStatus([]), 'skip')
  assert.equal(d.worstStatus(['info', 'ok']), 'ok')
})

test('状态图标与颜色', () => {
  assert.equal(d.statusIcon('ok'), 'CircleCheck')
  assert.equal(d.statusIcon('warn'), 'TriangleAlert')
  assert.equal(d.statusIcon('error'), 'CircleX')
  assert.equal(d.statusIcon('info'), 'Info')
  assert.equal(d.statusIcon('skip'), 'CircleMinus')
  assert.match(d.statusColor('error'), /danger/)
  assert.match(d.statusColor('warn'), /warning/)
  assert.match(d.statusColor('ok'), /success/)
  assert.deepEqual(d.problemCounts([{ status: 'error' }, { status: 'warn' }, { status: 'warn' }, { status: 'ok' }]), { error: 1, warn: 2 })
})

test('证据文案键', () => {
  assert.equal(d.evidenceKey(ev('dns.local')), 'siteDiag.ev.dns.local')
  assert.equal(d.evidenceKey(ev('common.canceled')), 'siteDiag.ev.common.canceled')
  // 监听没运行：带启动错误时使用单独句式
  assert.equal(d.evidenceKey(ev('entry.notRunning', 'error', { port: '8443', error: 'bind failed' })), 'siteDiag.ev.entry.notRunningWhy')
  assert.equal(d.evidenceKey(ev('entry.notRunning', 'error', { port: '8443', error: '' })), 'siteDiag.ev.entry.notRunning')
})

test('证据参数：reason 与 kind 换成本地化文字', () => {
  assert.equal(d.evidenceParams(ev('entry.portClosed', 'error', { addr: '127.0.0.1:443', reason: 'refused' })).reason, 'siteDiag.reason.refused')
  // 未知的原因归入其他
  assert.equal(d.evidenceParams(ev('backend.failed', 'warn', { reason: 'weird' })).reason, 'siteDiag.reason.other')
  assert.equal(d.evidenceParams(ev('auth.configured', 'info', { kind: 'forward', ms: '3' })).kind, 'siteDiag.authKind.forward')
  assert.equal(d.evidenceParams(ev('auth.configured', 'info', { kind: 'none' })).kind, 'siteDiag.authKind.none')
  // 其他参数原样保留，error 与 message 不改写
  const p = d.evidenceParams(ev('entry.firewallFailed', 'warn', { message: '放行失败：x' }))
  assert.equal(p.message, '放行失败：x')
  assert.equal(d.evidenceParams(ev('dns.local', 'ok', { rr: 'AAAA', addrs: '::1' })).rr, 'AAAA')
})

test('证据参数：scope 与 backup 生成后端标记', () => {
  const plain = d.evidenceParams(ev('backend.ok', 'ok', { url: 'http://a:80', ms: '5', scope: '' }))
  assert.equal(plain.tags, '')
  const loc = d.evidenceParams(ev('backend.ok', 'ok', { url: 'http://a:80', scope: 'location' }))
  assert.equal(loc.tags, 'siteDiag.tags{"list":"siteDiag.scope.location"}')
  const both = d.evidenceParams(ev('backend.timeout', 'warn', { url: 'http://a:80', scope: 'location', backup: '1', seconds: '5' }))
  assert.equal(both.tags, 'siteDiag.tags{"list":"siteDiag.scope.location / siteDiag.backupTag"}')
  const backup = d.evidenceParams(ev('backend.ok', 'ok', { url: 'http://a:80', scope: '', backup: '1' }))
  assert.equal(backup.tags, 'siteDiag.tags{"list":"siteDiag.backupTag"}')
})

test('证据参数：站点类型与访问地址覆盖', () => {
  assert.equal(d.evidenceParams(ev('backend.none', 'skip', { type: 'panel' })).type, 'web.typePanel')
  assert.equal(d.evidenceParams(ev('backend.none', 'skip', { type: 'custom' })).type, 'custom')
  const o = d.evidenceParams(ev('entry.accessOverride', 'info', { scheme: '', port: '0' }))
  assert.equal(o.scheme, 'siteDiag.sameAsListener')
  assert.equal(o.port, 'siteDiag.sameAsListener')
  const o2 = d.evidenceParams(ev('entry.accessOverride', 'info', { scheme: 'https', port: '443' }))
  assert.equal(o2.scheme, 'https')
  assert.equal(o2.port, '443')
})

test('证据参数：RFC3339 时间按本地时区显示', () => {
  const iso = '2026-12-20T03:04:05Z'
  const p = d.evidenceParams(ev('cert.expired', 'error', { notAfter: iso }), 'en-US')
  assert.equal(p.notAfter, new Date(iso).toLocaleString('en-US', { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' }))
  assert.notEqual(p.notAfter, iso)
  const q = d.evidenceParams(ev('cert.notYetValid', 'error', { notBefore: iso }), 'en-US')
  assert.equal(q.notBefore, p.notAfter)
  // 无法解析的值原样输出
  assert.equal(d.formatDateTime('garbage'), 'garbage')
  assert.equal(d.formatDateTime(''), '')
})

test('耗时格式化', () => {
  assert.equal(d.formatDuration(0), '0 ms')
  assert.equal(d.formatDuration(120), '120 ms')
  assert.equal(d.formatDuration(2500), '2.5 s')
  assert.equal(d.reportDuration({ startedAt: '2026-12-20T00:00:00Z', finishedAt: '2026-12-20T00:00:03.500Z' }), 3500)
  assert.equal(d.reportDuration({ startedAt: 'x', finishedAt: 'y' }), 0)
})

test('本机视角提醒：local 总是第一条并按固定顺序', () => {
  assert.deepEqual(d.trustList(['waf', 'local', 'knock']), ['local', 'knock', 'waf'])
  assert.deepEqual(d.trustList([]), ['local'])
  assert.deepEqual(d.trustList(null), ['local'])
  assert.deepEqual(d.trustList(['authBypass', 'ipWhitelist', 'unknown']), ['local', 'ipWhitelist', 'authBypass'])
  assert.equal(d.trustKey('knock'), 'siteDiag.trust.knock')
})

test('跳转目标解析', () => {
  const rep = { site: 'abc123' }
  assert.deepEqual(d.resolveLink({ kind: 'cert', query: 'a.example.com' }, rep), { kind: 'route', to: { path: '/ssl', query: { q: 'a.example.com' } } })
  assert.deepEqual(d.resolveLink({ kind: 'certAdd', query: 'a.example.com' }, rep), { kind: 'route', to: { path: '/ssl', query: { add: 'a.example.com' } } })
  assert.deepEqual(d.resolveLink({ kind: 'listener' }, rep), { kind: 'listener' })
  // site：query 为空表示当前站点，非空为同监听下另一个站点
  assert.deepEqual(d.resolveLink({ kind: 'site' }, rep), { kind: 'site', siteKey: 'abc123' })
  assert.deepEqual(d.resolveLink({ kind: 'site', query: 'other9' }, rep), { kind: 'site', siteKey: 'other9' })
  assert.deepEqual(d.resolveLink({ kind: 'visitors', query: 'l1/abc123' }, rep), { kind: 'route', to: { path: '/web/visitors', query: { site: 'l1/abc123' } } })
  // 默认站点在访客审计里记为 -
  assert.deepEqual(d.resolveLink({ kind: 'visitors', query: '-' }, rep), { kind: 'route', to: { path: '/web/visitors', query: { site: '-' } } })
  assert.equal(d.resolveLink({ kind: 'nope' }, rep), null)
})

test('跳转按钮文案键：指向另一个站点时单独成句', () => {
  const rep = { site: 'abc123' }
  assert.equal(d.linkLabelKey({ kind: 'site' }, rep), 'siteDiag.link.site')
  assert.equal(d.linkLabelKey({ kind: 'site', query: 'abc123' }, rep), 'siteDiag.link.site')
  assert.equal(d.linkLabelKey({ kind: 'site', query: 'zzz' }, rep), 'siteDiag.link.otherSite')
  assert.equal(d.linkLabelKey({ kind: 'certAdd', query: 'a.com' }, rep), 'siteDiag.link.certAdd')
})

test('只监听回环时补充端口转发或协议分流入口', () => {
  const evidence = [ev('entry.portOpen', 'ok', { addr: '127.0.0.1:8443', ms: '1' }), ev('entry.loopbackOnly', 'warn', { addr: '127.0.0.1:8443' }), ev('entry.firewallManual', 'info')]
  const listener = { key: 'l1', listenIp: '127.0.0.1', port: 8443, tls: true }
  const sources = [{ kind: 'portforward', rules: [{ name: 'pf', enable: true, listenPorts: '443', targetAddresses: ['127.0.0.1'], targetPorts: '8443', protocols: ['tcp'] }] }]
  const out = d.withForwardNote(evidence, listener, 'a.example.com', sources)
  assert.equal(out.length, 4)
  // 说明紧跟在 loopbackOnly 之后
  assert.equal(out[1].code, 'entry.loopbackOnly')
  assert.equal(out[2].code, 'entry.forwardedVia')
  assert.equal(out[2].status, 'info')
  assert.equal(out[2].params.rule, 'pf')
  assert.equal(out[2].params.port, '443')
  assert.equal(out[2].params.kind, 'siteDiag.forwardKind.portforward')
  assert.equal(d.evidenceKey(out[2]), 'siteDiag.ev.entry.forwardedVia')
  // 没有匹配的入口时原样返回
  assert.equal(d.withForwardNote(evidence, listener, 'a.example.com', []), evidence)
  assert.equal(d.withForwardNote(evidence, { ...listener, port: 9999 }, 'a.example.com', sources), evidence)
  // 没有 loopbackOnly 时不补充
  const plain = [ev('entry.portOpen', 'ok')]
  assert.equal(d.withForwardNote(plain, listener, 'a.example.com', sources), plain)
})

test('isLoopbackOnly 只看入口检查', () => {
  const checks = [
    { id: 'dns', evidence: [ev('dns.local')] },
    { id: 'entry', evidence: [ev('entry.loopbackOnly', 'warn')] },
  ]
  assert.equal(d.isLoopbackOnly(checks), true)
  assert.equal(d.isLoopbackOnly([{ id: 'entry', evidence: [ev('entry.portOpen')] }]), false)
})

// ---- 文案覆盖 ----

const localesDir = new URL('../src/locales/', import.meta.url).pathname

// 后端会输出的全部证据代码（含 common.canceled），与 internal/sitediag 及 webservice/diagnose.go 一致
const ALL_CODES = [
  'common.canceled',
  'dns.noDomain', 'dns.ipLiteral', 'dns.canceled', 'dns.cname', 'dns.timeout', 'dns.none', 'dns.wildcardNone', 'dns.cdn', 'dns.divergent', 'dns.divergentCdn',
  'dns.familyTimeout', 'dns.familyNone', 'dns.local', 'dns.viaCdn', 'dns.private', 'dns.publicUnknown', 'dns.notLocal',
  'entry.moduleDisabled', 'entry.listenerDisabled', 'entry.notRunning', 'entry.siteDisabled', 'entry.defaultDisabled', 'entry.portOpen',
  'entry.httpPortOpen', 'entry.portClosed', 'entry.httpPortClosed', 'entry.routedDefault', 'entry.routedElsewhere', 'entry.loopbackOnly',
  'entry.firewallFailed', 'entry.firewall', 'entry.firewallManual', 'entry.accessOverride', 'entry.proxyProtocol',
  'cert.notTLS', 'cert.noDomain', 'cert.noSource', 'cert.missing', 'cert.storedExpired', 'cert.disabled', 'cert.obtaining', 'cert.obtainFailed', 'cert.pending', 'cert.servedDiffers', 'cert.served', 'cert.handshakeFailed', 'cert.unparsable',
  'cert.summary', 'cert.nameMismatch', 'cert.nameOk', 'cert.expired', 'cert.notYetValid', 'cert.expiring', 'cert.valid', 'cert.selfSigned',
  'backend.staticMissing', 'backend.staticOk', 'backend.redirect', 'backend.none', 'backend.noTargets', 'backend.ok', 'backend.status4xx',
  'backend.status5xx', 'backend.timeout', 'backend.canceled', 'backend.failed', 'backend.truncated', 'backend.markedDown', 'backend.viaGateway',
  'auth.closeSite', 'auth.notRunning', 'auth.requestFailed', 'auth.tlsFailed', 'auth.backendFailed', 'auth.optional', 'auth.configured', 'auth.forbidden', 'auth.misdirected',
  'auth.basicChallenge', 'auth.unauthorized', 'auth.notEnforced', 'auth.unexpected', 'auth.loginRedirect', 'auth.redirectElsewhere',
  'auth.forwardChallenge', 'auth.forwardRedirect', 'auth.forwardDown', 'auth.backendAuth', 'auth.redirect', 'auth.serverError',
  'auth.publicStatus', 'auth.public',
  'recent.notRunning', 'recent.none', 'recent.requests', 'recent.blocked', 'recent.visitors',
]
// 前端自己补充或换句式的证据代码
const EXTRA_KEYS = ['entry.notRunningWhy', 'entry.forwardedVia']

function pick(obj, path) {
  return path.split('.').reduce((o, k) => (o && typeof o === 'object' ? o[k] : undefined), obj)
}
function load(lang) {
  return JSON.parse(readFileSync(join(localesDir, lang, 'siteDiag.json'), 'utf8'))
}

test('全部证据代码都有 zh-CN 与 en 文案', () => {
  for (const lang of ['zh-CN', 'en']) {
    const m = load(lang)
    for (const code of [...ALL_CODES, ...EXTRA_KEYS]) {
      const v = pick(m.ev, code)
      assert.equal(typeof v, 'string', `${lang} 缺少 siteDiag.ev.${code}`)
      assert.ok(v.length > 0, `${lang} siteDiag.ev.${code} 为空`)
    }
  }
})

test('证据代码清单与后端源码一致', (t) => {
  const root = new URL('../../internal/', import.meta.url).pathname
  const files = [join(root, 'modules/webservice/diagnose.go')]
  const dir = join(root, 'sitediag')
  if (!existsSync(dir) || !existsSync(files[0])) {
    t.skip('后端源码不在当前目录')
    return
  }
  for (const f of readdirSync(dir)) {
    if (f.endsWith('.go') && !f.endsWith('_test.go')) {
      files.push(join(dir, f))
    }
  }
  const found = new Set()
  for (const f of files) {
    for (const m of readFileSync(f, 'utf8').matchAll(/"((?:common|dns|entry|cert|backend|auth|recent)\.[A-Za-z0-9]+)"/g)) {
      found.add(m[1])
    }
  }
  const known = new Set(ALL_CODES)
  for (const code of found) {
    assert.ok(known.has(code), `后端新增了证据代码 ${code}，需要补充翻译与测试清单`)
  }
  for (const code of known) {
    assert.ok(found.has(code), `清单中的 ${code} 在后端源码里找不到`)
  }
})

test('参数与枚举文案在 zh-CN 与 en 中齐全', () => {
  for (const lang of ['zh-CN', 'en']) {
    const m = load(lang)
    for (const r of ['timeout', 'canceled', 'refused', 'reset', 'unreachable', 'dns', 'tls', 'other']) {
      assert.equal(typeof pick(m, 'reason.' + r), 'string', `${lang} 缺少 reason.${r}`)
    }
    for (const k of ['none', 'basic', 'web', 'forward']) {
      assert.equal(typeof pick(m, 'authKind.' + k), 'string', `${lang} 缺少 authKind.${k}`)
    }
    for (const k of ['protoroute', 'portforward']) {
      assert.equal(typeof pick(m, 'forwardKind.' + k), 'string', `${lang} 缺少 forwardKind.${k}`)
    }
    for (const k of d.TRUST_ORDER) {
      assert.equal(typeof pick(m, 'trust.' + k), 'string', `${lang} 缺少 trust.${k}`)
    }
    for (const k of ['ok', 'warn', 'error', 'info', 'skip']) {
      assert.equal(typeof pick(m, 'status.' + k), 'string', `${lang} 缺少 status.${k}`)
    }
    for (const k of d.CHECK_ORDER) {
      assert.equal(typeof pick(m, 'check.' + k), 'string', `${lang} 缺少 check.${k}`)
    }
    for (const k of ['cert', 'certAdd', 'listener', 'site', 'otherSite', 'visitors']) {
      assert.equal(typeof pick(m, 'link.' + k), 'string', `${lang} 缺少 link.${k}`)
    }
    for (const k of ['scope.location', 'backupTag', 'tags', 'sameAsListener', 'action', 'quickAction', 'external']) {
      assert.equal(typeof pick(m, k), 'string', `${lang} 缺少 ${k}`)
    }
  }
})

test('每种语言的文案键集合与 zh-CN 一致', () => {
  const flat = (o, p = '') => Object.entries(o).flatMap(([k, v]) => (typeof v === 'object' ? flat(v, p + k + '.') : [p + k]))
  const base = flat(load('zh-CN')).sort()
  for (const lang of readdirSync(localesDir).filter((x) => existsSync(join(localesDir, x, 'siteDiag.json')))) {
    assert.deepEqual(flat(load(lang)).sort(), base, `${lang} 的 siteDiag 键与 zh-CN 不一致`)
  }
})

test('后端不可用的认证说明只带状态码或原因之一时，另一个占位为空', () => {
  const a = d.evidenceParams({ code: 'auth.backendFailed', status: 'skip', params: { status: '502' } })
  assert.equal(a.status, '502')
  assert.equal(a.reason, '')
  const b = d.evidenceParams({ code: 'auth.backendFailed', status: 'skip', params: { reason: 'timeout' } })
  assert.equal(b.status, '')
  assert.notEqual(b.reason, 'timeout')
})

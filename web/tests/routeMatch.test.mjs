import { test } from 'node:test'
import assert from 'node:assert/strict'
import { conclusion, deniedStep, hasRuntimeStep, outcomeTone, refreshDecision, routeQuery, stepText } from '../src/routeMatch.ts'

// 翻译桩：返回「键|参数」，便于断言取了哪个文案以及代入了什么
const t = (key, p) => (p ? `${key}|${JSON.stringify(p)}` : key)
const params = (s) => JSON.parse(s.slice(s.indexOf('|') + 1))

const site = { key: 's1', name: 'Blog', type: 'proxy', matchKind: 'exact', domain: 'a.test' }

test('routeQuery 只带上填写的参数并去掉首尾空白', () => {
  assert.equal(routeQuery({ url: ' https://a.test/x ' }), 'url=https%3A%2F%2Fa.test%2Fx')
  const q = new URLSearchParams(routeQuery({ url: 'http://a.test', method: 'POST', listener: 'l1', ip: ' 1.2.3.4 ' }))
  assert.equal(q.get('method'), 'POST')
  assert.equal(q.get('listener'), 'l1')
  assert.equal(q.get('ip'), '1.2.3.4')
  assert.equal(new URLSearchParams(routeQuery({ url: 'http://a.test', ip: '  ' })).has('ip'), false)
})

test('站点命中：结论串起站点、分路径与后端', () => {
  const c = {
    outcome: 'site',
    site,
    steps: [
      { code: 'site', params: { kind: 'exact', domain: 'a.test' } },
      { code: 'location', params: { prefix: '/api', strip: 'false', targets: 'http://b:1' } },
    ],
  }
  const text = conclusion(c, t)
  assert.ok(text.includes('explain.route.concl.site'))
  assert.ok(text.includes('explain.route.concl.location'))
  assert.ok(text.includes('/api'))
  assert.ok(text.includes('http://b:1'))
  assert.ok(text.split(' → ').length === 3)
  assert.equal(outcomeTone(c), 'ok')
})

test('站点命中：没有分路径时取终点步骤', () => {
  const c = { outcome: 'site', site, steps: [{ code: 'site' }, { code: 'waf', runtime: true }, { code: 'upstream', params: { targets: 'http://b:1', policy: '' } }] }
  const text = conclusion(c, t)
  assert.ok(text.includes('explain.route.concl.upstream'))
  assert.equal(hasRuntimeStep(c), true)
})

test('静态与固定文本站点的终点说明', () => {
  assert.ok(conclusion({ outcome: 'site', site, steps: [{ code: 'static', params: { root: '/www' } }] }, t).includes('explain.route.concl.static'))
  const text = conclusion({ outcome: 'site', site, steps: [{ code: 'text', params: { status: '503' } }] }, t)
  assert.equal(params(text.split(' → ')[1]).status, '503')
})

test('按访客地址评估为拒绝时结论带上被拒绝的步骤并标为需要注意', () => {
  const c = { outcome: 'site', site, steps: [{ code: 'site' }, { code: 'ipAccess', params: { mode: 'whitelist' }, runtime: true, verdict: 'deny' }, { code: 'upstream', params: { targets: 'x' } }] }
  assert.equal(deniedStep(c).code, 'ipAccess')
  assert.ok(conclusion(c, t).includes('explain.route.concl.denied'))
  assert.equal(outcomeTone(c), 'warn')
})

test('状态码 444 的站点标为需要注意', () => {
  assert.equal(outcomeTone({ outcome: 'site', status: 444, steps: [] }), 'warn')
})

test('监听层的各种去向', () => {
  assert.ok(conclusion({ outcome: 'redirectHTTPS', redirectTo: 'https://a.test/', status: 308, steps: [] }, t).includes('https://a.test/'))
  assert.equal(params(conclusion({ outcome: 'notFound', steps: [{ code: 'notFound', params: { host: 'x.test' } }] }, t)).host, 'x.test')
  assert.equal(params(conclusion({ outcome: 'noCert', steps: [{ code: 'noCert', params: { sni: 'x.test' } }] }, t)).sni, 'x.test')
  assert.ok(conclusion({ outcome: 'notRunning', error: 'bind failed', steps: [] }, t).includes('notRunningError'))
  assert.ok(conclusion({ outcome: 'notRunning', steps: [] }, t).endsWith('notRunning'))
  assert.ok(conclusion({ outcome: 'brandNew', steps: [] }, t).includes('unknown'))
  assert.equal(outcomeTone({ outcome: 'redirectHTTPS', steps: [] }), 'info')
  assert.equal(outcomeTone({ outcome: 'notFound', steps: [] }), 'warn')
  assert.equal(outcomeTone({ outcome: 'noCert', steps: [] }), 'bad')
  assert.equal(outcomeTone({ outcome: 'notRunning', steps: [] }), 'bad')
})

test('步骤说明把枚举取值转成译文再代入', () => {
  const text = stepText({ code: 'ipAccess', params: { mode: 'blacklist', rule: '/admin' } }, t)
  const p = params(text)
  assert.equal(p.modeText, 'explain.route.ipMode.blacklist')
  assert.ok(p.where.includes('ruleScope'))
  assert.equal(params(stepText({ code: 'auth', params: { mode: 'forward' } }, t)).modeText, 'explain.route.authMode.forward')
  assert.equal(params(stepText({ code: 'auth', params: { mode: 'weird' } }, t)).modeText, 'explain.route.authMode.basic')
  assert.equal(params(stepText({ code: 'upstream', params: { targets: 'a', policy: 'ip_hash' } }, t)).policyText, 'explain.route.policy.ip_hash')
  assert.equal(params(stepText({ code: 'upstream', params: { targets: 'a', policy: '' } }, t)).policyText, 'explain.route.policy.round')
  assert.equal(params(stepText({ code: 'listener', params: { port: '443', entry: 'httpPort', tls: 'false' } }, t)).entryText, 'explain.route.entry.httpPort')
  assert.equal(params(stepText({ code: 'location', params: { prefix: '/a', strip: 'true', targets: 'x' } }, t)).stripText, 'explain.route.stripOn')
  assert.equal(params(stepText({ code: 'listenerCountry', params: { mode: 'deny', countries: 'AU' } }, t)).modeText, 'explain.route.countryMode.deny')
})

test('未知步骤显示原始类型', () => {
  // 桩翻译对缺失的键返回键本身，与 vue-i18n 一致
  const missing = (key, p) => (key === 'explain.route.step.future' ? key : t(key, p))
  assert.ok(stepText({ code: 'future' }, missing).includes('explain.route.step.unknown'))
})

test('refreshDecision：只有 revision 变化才更新并提示', () => {
  const a = { revision: 'r1' }
  assert.deepEqual(refreshDecision(null, a), { update: true, changed: false })
  assert.deepEqual(refreshDecision(a, { revision: 'r1' }), { update: false, changed: false })
  assert.deepEqual(refreshDecision(a, { revision: 'r2' }), { update: true, changed: true })
})

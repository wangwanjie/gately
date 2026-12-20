import { test } from 'node:test'
import assert from 'node:assert/strict'
import { mergeReusable, templateId, templateLabel, omittedLabel } from '../src/siteReuse.ts'

const payload = {
  name: 'app.example.com',
  enable: true,
  domains: ['app.example.com'],
  type: 'proxy',
  targets: ['http://10.0.0.5:8080'],
  forwardedHeaders: true,
  insecureSkipVerify: false,
  keepPath: true,
  redirectCode: 302,
  statusCode: 200,
}

test('标识字段以快速建站的请求体为准，其余沿用模板', () => {
  const reusable = {
    name: 'old',
    enable: false,
    domains: ['old.example.com'],
    type: 'proxy',
    targets: ['http://old:1'],
    insecureSkipVerify: true,
    waf: 'w1',
    ipMode: 'whitelist',
    clientTimeouts: { readIdle: 90, writeIdle: 90 },
  }
  const out = mergeReusable(payload, reusable)
  assert.equal(out.name, 'app.example.com')
  assert.equal(out.enable, true)
  assert.deepEqual(out.domains, ['app.example.com'])
  assert.deepEqual(out.targets, ['http://10.0.0.5:8080'])
  assert.equal(out.insecureSkipVerify, false)
  assert.equal(out.waf, 'w1')
  assert.equal(out.ipMode, 'whitelist')
  assert.deepEqual(out.clientTimeouts, { readIdle: 90, writeIdle: 90 })
})

test('推荐值若模板有设置则以模板为准，模板没有的字段保留默认值', () => {
  const out = mergeReusable(payload, { forwardedHeaders: false })
  assert.equal(out.forwardedHeaders, false)
  assert.equal(out.keepPath, true)
  assert.equal(out.redirectCode, 302)
})

test('不修改传入对象', () => {
  const p = { ...payload }
  const r = { waf: 'w1' }
  mergeReusable(p, r)
  assert.deepEqual(p, payload)
  assert.deepEqual(r, { waf: 'w1' })
})

test('模板显示名与未沿用字段归类', () => {
  const v = { listener: 'l1', listenerName: '主站', key: 's1', name: 'Blog', site: {}, omitted: [] }
  assert.equal(templateId(v), 'l1/s1')
  assert.equal(templateLabel(v), 'Blog · 主站')
  assert.equal(templateLabel({ ...v, name: '', listenerName: '' }), 's1 · l1')
  assert.equal(omittedLabel('users'), 'users')
  assert.equal(omittedLabel('future'), 'other')
})

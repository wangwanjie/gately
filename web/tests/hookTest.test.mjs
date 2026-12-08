// Webhook / 脚本测试辅助函数的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { envNames, prettyBody, unknownPlaceholders, webhookTemplates } from '../src/hookTest.ts'

test('unknownPlaceholders 找出不在可用变量中的占位符', () => {
  const tpl = ['https://x/?ip={ipAddr}&p={Port}', 'X-A: #{ruleName}', '{"a":{"b":1},"c":"{nope}","d":"{STUN_nas_PORT}","e":"{nope}"}']
  assert.deepEqual(unknownPlaceholders(tpl, ['ipAddr', 'port', 'ruleName']), ['Port', 'nope'])
  assert.deepEqual(unknownPlaceholders([null, undefined, ''], ['a']), [])
  // 中文变量名也能识别
  assert.deepEqual(unknownPlaceholders(['{域名}'], []), ['域名'])
})

test('webhookTemplates GET 请求不含正文', () => {
  assert.deepEqual(webhookTemplates({ url: 'u', headers: ['h'], body: 'b', method: 'GET' }), ['u', 'h'])
  assert.deepEqual(webhookTemplates({ url: 'u', headers: null, body: 'b', method: 'post' }), ['u', 'b'])
})

test('prettyBody 只格式化 JSON', () => {
  assert.equal(prettyBody('{"a":1}'), '{\n  "a": 1\n}')
  assert.equal(prettyBody('ok'), 'ok')
  assert.equal(prettyBody('{bad'), '{bad')
  assert.equal(prettyBody(undefined), '')
})

test('envNames 同时给出原名与 GATELY_ 前缀', () => {
  assert.deepEqual(envNames('ipAddr'), ['ipAddr', 'GATELY_IPADDR'])
})

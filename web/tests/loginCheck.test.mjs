// 登录后会话检查的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { sessionActive, sessionHints } from '../src/loginCheck.ts'

test('只有明确的 401 才认为登录状态没有生效', async () => {
  const cases = [
    [200, true],
    [401, false],
    [403, true],
    [502, true],
  ]
  for (const [status, want] of cases) {
    let asked
    globalThis.fetch = (url, init) => {
      asked = { url, init }
      return Promise.resolve({ status })
    }
    assert.equal(await sessionActive(), want, String(status))
    assert.equal(asked.url, '/api/session')
    assert.equal(asked.init.credentials, 'same-origin')
    assert.equal(asked.init.cache, 'no-store')
  }
  globalThis.fetch = () => Promise.reject(new TypeError('Failed to fetch'))
  assert.equal(await sessionActive(), true)
})

test('HTTP 打开时才提示改用 HTTPS', () => {
  assert.ok(sessionHints('http:').includes('sessionLostHttp'))
  assert.ok(!sessionHints('https:').includes('sessionLostHttp'))
})

test('登录页的每种登录方式都经过会话检查', () => {
  const src = readFileSync(new URL('../src/views/Login.vue', import.meta.url), 'utf8')
  for (const api of ['/api/login/demo', "/api/login'", '/api/login/passkey/finish', '/api/login/fnos']) {
    const at = src.indexOf(api)
    assert.ok(at > 0, api)
    assert.match(src.slice(at, at + 160), /await enterApp\(\)/, api)
  }
  // 跳转只在 enterApp 里进行
  assert.equal(src.split('router.replace(redirect)').length - 1, 1)
})

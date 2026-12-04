// ECH 的 HTTPS 记录示例：端口与 ALPN 随监听变化
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { echHttpsRecord } from '../src/ech.ts'

test('443 端口不带 port=，只有 h2 与 http/1.1', () => {
  assert.equal(echHttpsRecord('a.com', 'AAA', { port: 443, tls: true }), 'a.com. 300 IN HTTPS 1 . alpn="h2,http/1.1" ech="AAA"')
})

test('非 443 端口带 port=，开启 HTTP/3 时 alpn 含 h3，参数按键号升序', () => {
  assert.equal(echHttpsRecord('a.com', 'AAA', { port: 8443, tls: true, http3: true }), 'a.com. 300 IN HTTPS 1 . alpn="h3,h2,http/1.1" port=8443 ech="AAA"')
})

test('访问端口覆盖监听端口', () => {
  assert.equal(echHttpsRecord('a.com', 'AAA', { port: 8443, tls: true, accessPort: 443 }), 'a.com. 300 IN HTTPS 1 . alpn="h2,http/1.1" ech="AAA"')
  assert.equal(echHttpsRecord('a.com', 'AAA', { port: 443, tls: true, accessPort: 4433 }), 'a.com. 300 IN HTTPS 1 . alpn="h2,http/1.1" port=4433 ech="AAA"')
})

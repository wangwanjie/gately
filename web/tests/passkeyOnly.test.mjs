import test from 'node:test'
import assert from 'node:assert/strict'
import { passkeySupported, usersWithoutPasskey } from '../src/passkeyOnly.ts'

const site = (o) => ({ domains: ['app.example.com'], default: false, webAuth: true, basicAuth: false, ...o })

test('passkeySupported 与后端一致：需要精确域名与网页认证', () => {
  assert.equal(passkeySupported(site()), true)
  assert.equal(passkeySupported(site({ basicAuth: true })), true)
  // 两种认证都未开启时，勾选共享用户会自动开启网页认证
  assert.equal(passkeySupported(site({ webAuth: false })), true)
  assert.equal(passkeySupported(site({ webAuth: false, basicAuth: true })), false)
  assert.equal(passkeySupported(site({ default: true })), false)
  assert.equal(passkeySupported(site({ domains: null })), false)
  assert.equal(passkeySupported(site({ domains: ['*.example.com', '192.168.1.2', '[::1]', 'fd00::1'] })), false)
  assert.equal(passkeySupported(site({ domains: ['*.example.com', 'a.example.com'] })), true)
})

test('usersWithoutPasskey 列出没有 Passkey 的用户', () => {
  assert.deepEqual(usersWithoutPasskey([{ name: 'a' }, { name: 'b', passkeys: [] }, { name: 'c', passkeys: [{}] }, { name: '' }]), ['a', 'b'])
})

// 已保存的 DNS 服务商凭据（issue #217）纯函数的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { emptyDNSCredential, initialCred, suggestName, usableCreds } from '../src/dnscreds.ts'

const creds = [
  { ...emptyDNSCredential('namecheap'), key: 'd', name: 'Namecheap' },
  { ...emptyDNSCredential('cloudflare'), key: 'c', name: 'CF' },
]
const providers = [
  { name: 'namecheap', title: 'Namecheap', supportsAcme: false },
  { name: 'cloudflare', title: 'Cloudflare', supportsAcme: true },
]

test('usableCreds：证书只列支持 ACME DNS 验证的服务商，DDNS 列全部', () => {
  assert.deepEqual(usableCreds(creds, providers, true).map((c) => c.key), ['c'])
  assert.deepEqual(usableCreds(creds, providers, false).map((c) => c.key), ['d', 'c'])
})

test('initialCred：已引用的沿用，新建时默认第一份可用凭据，编辑就地凭据的保持就地填写', () => {
  assert.deepEqual(initialCred('x', false, creds), { mode: 'saved', key: 'x' })
  assert.deepEqual(initialCred('', true, creds), { mode: 'saved', key: 'd' })
  assert.deepEqual(initialCred(undefined, true, []), { mode: 'inline', key: '' })
  assert.deepEqual(initialCred('', false, creds), { mode: 'inline', key: '' })
})

test('suggestName：默认用服务商名称，重名（不区分大小写）时加序号', () => {
  assert.equal(suggestName('Cloudflare', []), 'Cloudflare')
  assert.equal(suggestName('Cloudflare', ['cloudflare', 'Cloudflare 2']), 'Cloudflare 3')
})

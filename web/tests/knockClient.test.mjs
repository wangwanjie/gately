// 端口敲门客户端配置生成规则的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { buildCommand, buildRc, clientKeyChoices, shellQuote, stanzaName } from '../src/knockClient.ts'

const rule = { key: 'k1', name: '跳板', user: '', hmacType: 'sha256', identities: [{ id: 'a', name: 'Alice', enable: true }, { id: 'b', name: 'Bob', enable: false }] }
const keys = { encKey: 'ZW5j+/=', hmacKey: 'aG1hYw==' }
const opts = { server: ' example.com ', via: 'udp', port: 62201, addr: 'resolve', fixed: '', ports: ['tcp/22', 'udp/51820'] }

test('shellQuote：安全字符原样输出，其余加单引号并转义', () => {
  assert.equal(shellQuote('abc+/=:@%-_.'), 'abc+/=:@%-_.')
  assert.equal(shellQuote('a b'), `'a b'`)
  assert.equal(shellQuote(`it's`), `'it'\\''s'`)
  assert.equal(shellQuote(''), `''`)
})

test('stanzaName：名称转为字母数字，全是中文时用 key，选了身份时追加', () => {
  assert.equal(stanzaName(rule, ''), 'gately-k1')
  assert.equal(stanzaName({ ...rule, name: 'Home SSH' }, 'a'), 'gately-home-ssh-alice')
  assert.equal(stanzaName({ ...rule, name: 'x' }, 'zzz'), 'gately-x')
  assert.equal(stanzaName(undefined, ''), 'gately-knock')
})

test('buildCommand：UDP + 自动查询地址', () => {
  assert.equal(buildCommand(rule, keys, opts), 'fwknop -A tcp/22,udp/51820 -D example.com -p 62201 -R --use-hmac --key-base64-rijndael ZW5j+/= --key-base64-hmac aG1hYw==')
})

test('buildCommand：TCP、固定地址、用户与非默认 HMAC', () => {
  const cmd = buildCommand({ ...rule, user: 'bob smith', hmacType: 'sha512' }, keys, { ...opts, via: 'tcp', port: 443, addr: 'fixed', fixed: ' 203.0.113.10 ' })
  assert.match(cmd, / -p 443 -P tcp -a 203\.0\.113\.10 -U 'bob smith' /)
  assert.ok(cmd.endsWith('--hmac-digest-type sha512'))
})

test('buildRc：源地址与非默认 HMAC', () => {
  const rc = buildRc({ ...rule, hmacType: 'sha384' }, keys, { ...opts, addr: 'source' }, 'gately-k1').split('\n')
  assert.equal(rc[0], '[gately-k1]')
  assert.ok(rc.includes('SPA_SERVER          example.com'))
  assert.ok(rc.includes('ALLOW_IP            source'))
  assert.equal(rc.at(-1), 'HMAC_DIGEST_TYPE    SHA384')
})

test('clientKeyChoices：共享密钥停用时只列启用且已保存的身份', () => {
  assert.deepEqual(clientKeyChoices(rule, '共享').map((x) => x.value), ['', 'a'])
  assert.deepEqual(clientKeyChoices({ ...rule, sharedKeyOff: true }, '共享').map((x) => x.value), ['a'])
  assert.deepEqual(clientKeyChoices(undefined, '共享'), [])
})

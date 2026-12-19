// WireGuard 页面辅助函数测试。node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { nextPeerAddress } from '../src/wireguard.ts'

test('按网段分配下一个空闲地址', () => {
  assert.equal(nextPeerAddress('10.8.0.1/24', []), '10.8.0.2/32')
  assert.equal(nextPeerAddress('10.8.0.1/24, fd08::1/64', ['10.8.0.2/32', '10.8.0.3/32, 192.168.2.0/24']), '10.8.0.4/32')
  // 本机地址不在网段开头时同样跳过
  assert.equal(nextPeerAddress('10.8.0.2/24', ['10.8.0.1']), '10.8.0.3/32')
})

test('没有 IPv4 网段或网段已满时返回空串', () => {
  assert.equal(nextPeerAddress('fd08::1/64', []), '')
  assert.equal(nextPeerAddress('10.8.0.1/32', []), '')
  assert.equal(nextPeerAddress('10.8.0.1/30', ['10.8.0.2/32']), '')
  assert.equal(nextPeerAddress('', []), '')
})

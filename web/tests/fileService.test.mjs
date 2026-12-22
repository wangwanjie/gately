// 文件服务页纯函数的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { hostFor, serviceAddress, serviceState } from '../src/fileService.ts'

test('serviceState 以已保存的启用状态为先，其次错误、运行', () => {
  assert.deepEqual(serviceState(false, 'boom', true), { type: 'off', key: 'statusOff' })
  assert.deepEqual(serviceState(true, 'boom', true), { type: 'error', key: 'statusError' })
  assert.deepEqual(serviceState(true, '', true), { type: 'running', key: 'running' })
  assert.deepEqual(serviceState(true, '', false), { type: 'warn', key: 'statusNotRunning' })
})

test('hostFor 监听全部地址时用页面主机，IPv6 加方括号并转义区域标识', () => {
  assert.equal(hostFor('', 'nas.local'), 'nas.local')
  assert.equal(hostFor('0.0.0.0', 'nas.local'), 'nas.local')
  assert.equal(hostFor('::', '[fe80::1]'), '[fe80::1]')
  assert.equal(hostFor('192.168.1.2', 'nas.local'), '192.168.1.2')
  assert.equal(hostFor('fe80::1%eth0', 'x'), '[fe80::1%25eth0]')
  assert.equal(hostFor('[2001:db8::1]', 'x'), '[2001:db8::1]')
})

test('serviceAddress WebDAV 按 HTTPS 与默认端口省略端口号', () => {
  assert.equal(serviceAddress('webdav', { listenIp: '', port: 5005 }, 'h'), 'http://h:5005/')
  assert.equal(serviceAddress('webdav', { listenIp: '', port: 80 }, 'h'), 'http://h/')
  assert.equal(serviceAddress('webdav', { listenIp: '', port: 443, tls: true }, 'h'), 'https://h/')
  assert.equal(serviceAddress('webdav', { listenIp: '', port: 80, tls: true }, 'h'), 'https://h:80/')
})

test('serviceAddress FTP 隐式 FTPS 用 ftps:// 与 990 默认端口', () => {
  assert.equal(serviceAddress('ftp', { listenIp: '10.0.0.2', port: 21 }, 'h'), 'ftp://10.0.0.2')
  assert.equal(serviceAddress('ftp', { listenIp: '', port: 2121, tlsMode: 1 }, 'h'), 'ftp://h:2121')
  assert.equal(serviceAddress('ftp', { listenIp: '', port: 990, tlsMode: 2 }, 'h'), 'ftps://h')
  assert.equal(serviceAddress('ftp', { listenIp: '', port: 21, tlsMode: 2 }, 'h'), 'ftps://h:21')
})

test('serviceAddress SMB 与端口无效、设置缺失时', () => {
  assert.equal(serviceAddress('smb', { listenIp: '', port: 445 }, 'h'), 'smb://h')
  assert.equal(serviceAddress('smb', { listenIp: '::1', port: 1445 }, 'h'), 'smb://[::1]:1445')
  assert.equal(serviceAddress('ftp', { listenIp: '', port: 0 }, 'h'), '')
  assert.equal(serviceAddress('webdav', { listenIp: '', port: 70000 }, 'h'), '')
  assert.equal(serviceAddress('webdav', undefined, 'h'), '')
})

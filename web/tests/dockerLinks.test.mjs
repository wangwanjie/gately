// 容器、Compose、卷、网络互相跳转与端口地址：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { bracketHost, canOpen, engineHostOf, mappingText, parsePortText, portUrl, safeUrl, targetHost } from '../src/views/docker/portTarget.ts'
import { findContainer } from '../src/views/docker/detailHost.ts'
import { overviewIssues } from '../src/views/docker/containerActions.ts'

test('端口文本解析：已发布、未发布、UDP；只有已发布的 TCP 可以打开', () => {
  assert.deepEqual(parsePortText('8080→80/tcp'), { host: 8080, container: 80, proto: 'tcp', hostIp: '' })
  assert.deepEqual(parsePortText('53/udp'), { host: 0, container: 53, proto: 'udp', hostIp: '' })
  assert.equal(parsePortText('garbage'), null)
  assert.equal(canOpen(parsePortText('8080→80/tcp')), true)
  assert.equal(canOpen(parsePortText('53→53/udp')), false)
  assert.equal(canOpen(parsePortText('80/tcp')), false)
  assert.equal(mappingText({ host: 8080, container: 80, proto: 'tcp', hostIp: '::' }), '[::]:8080 → 80/tcp')
})

test('访问主机：远程引擎优先，其次是明确的绑定地址，否则当前管理域名；IPv6 加方括号', () => {
  assert.equal(engineHostOf('tcp://10.0.0.5:2375'), '10.0.0.5')
  assert.equal(engineHostOf('ssh://root@nas.lan'), 'nas.lan')
  assert.equal(engineHostOf('tcp://[fd00::5]:2376'), 'fd00::5')
  assert.equal(engineHostOf('unix:///var/run/docker.sock'), '')
  assert.equal(engineHostOf('tcp://127.0.0.1:2375'), '')
  assert.equal(engineHostOf(''), '')
  assert.deepEqual(targetHost({ engineHost: 'nas.lan', hostIp: '0.0.0.0', pageHost: 'gw.example.com' }), { host: 'nas.lan', source: 'engine', loopback: false })
  assert.deepEqual(targetHost({ engineHost: '', hostIp: '192.168.1.9', pageHost: 'gw' }), { host: '192.168.1.9', source: 'binding', loopback: false })
  assert.deepEqual(targetHost({ engineHost: '', hostIp: '::', pageHost: 'gw' }), { host: 'gw', source: 'page', loopback: false })
  assert.equal(targetHost({ engineHost: '', hostIp: '127.0.0.1', pageHost: 'gw' }).loopback, true)
  assert.equal(bracketHost('fd00::1'), '[fd00::1]')
  assert.equal(portUrl('https', 'fd00::1', 8443), 'https://[fd00::1]:8443/')
  assert.equal(portUrl('http', 'gw.example.com', 8080), 'http://gw.example.com:8080/')
})

test('编辑后的地址只允许 http/https，并去掉账号密码', () => {
  assert.equal(safeUrl('javascript:alert(1)'), null)
  assert.equal(safeUrl('ftp://x'), null)
  assert.equal(safeUrl('not a url'), null)
  assert.equal(safeUrl('https://u:p@h:1/a'), 'https://h:1/a')
})

test('按完整 ID 或至少 12 位前缀查找容器，同名副本以 ID 区分，重建后旧 ID 查不到', () => {
  const list = [{ id: 'aaaaaaaaaaaa1111', name: 'web' }, { id: 'bbbbbbbbbbbb2222', name: 'web' }]
  assert.equal(findContainer(list, 'bbbbbbbbbbbb2222').id, 'bbbbbbbbbbbb2222')
  assert.equal(findContainer(list, 'aaaaaaaaaaaa').id, 'aaaaaaaaaaaa1111')
  assert.equal(findContainer(list, 'aaaa'), undefined)
  assert.equal(findContainer(list, 'cccccccccccc3333'), undefined)
  assert.equal(findContainer(list, ''), undefined)
})

test('概览异常摘要：健康检查、重启次数、退出码；137 单独说明，不自行判定 OOM', () => {
  const kinds = (d) => overviewIssues(d).map((i) => i.kind)
  assert.deepEqual(kinds({ state: 'running', healthStatus: 'unhealthy', restartCount: 3, exitCode: 0 }), ['unhealthy', 'restarts'])
  assert.deepEqual(kinds({ state: 'exited', exitCode: 1 }), ['exitCode'])
  assert.deepEqual(kinds({ state: 'exited', exitCode: 137 }), ['killed'])
  assert.deepEqual(kinds({ state: 'restarting', restartCount: 0, exitCode: 1 }), ['restarting', 'exitCode'])
  assert.deepEqual(kinds({ state: 'running', exitCode: 0 }), [])
})

test('详情抽屉宿主在 Docker 页：各标签经注入的方法打开同一个抽屉，关闭后焦点回到触发处', () => {
  const read = (n) => readFileSync(fileURLToPath(new URL(`../src/views/${n}`, import.meta.url)), 'utf8')
  const page = read('Docker.vue')
  assert.match(page, /<ContainerDetail ref="detailRef"/)
  assert.match(page, /provide\(DETAIL_HOST, \{ openContainer, gotoProject, editProject \}\)/)
  assert.match(page, /el\.isConnected[\s\S]*?el\.focus\(\)/)
  assert.doesNotMatch(read('docker/ContainersTab.vue'), /<ContainerDetail/)
  assert.match(read('docker/ComposeTab.vue'), /@click="host\?\.openContainer\(s\.containerId, 'logs'\)"/)
  assert.match(read('docker/VolumesTab.vue'), /@click="host\?\.openContainer\(u\.id\)"/)
  assert.match(read('docker/NetworksTab.vue'), /@click="host\?\.openContainer\(c\.id\)"/)
  assert.match(read('docker/ContainerOverview.vue'), /@click="host\?\.gotoProject\(d\.composeProject\)"/)
  // 切换到其他容器前先处理未保存文件与终端
  assert.match(page, /detailId\.value !== id && detailRef\.value && !\(await detailRef\.value\.confirmLeave\(\)\)/)
  // 只读账号不能经跳转打开 Compose 配置
  assert.match(read('docker/ComposeTab.vue'), /if \(req\.edit && !readonly\.value && needCli\(\)\)/)
})

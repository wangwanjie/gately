// 容器终端连接状态机、实例代次与详情抽屉保留终端的结构检查：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { canConnect, closedAsFailure, createGeneration, errorSummary, freezeReason, isLive, nextStatus } from '../src/views/docker/execSession.ts'

const run = (events, from = 'idle') => events.reduce((s, e) => nextStatus(s, e), from)

test('正常连接、意外断开、重连', () => {
  assert.equal(run(['connect', 'open']), 'connected')
  assert.equal(run(['connect', 'open', 'close']), 'closed')
  assert.equal(run(['connect', 'open', 'close', 'connect', 'open']), 'connected')
})

test('连接中或已连接时再次连接无效，防止第二条 exec', () => {
  assert.equal(canConnect('connecting'), false)
  assert.equal(canConnect('connected'), false)
  assert.equal(run(['connect', 'connect']), 'connecting')
  for (const s of ['idle', 'closed', 'failed', 'userClosed']) {
    assert.equal(canConnect(s), true, s)
  }
})

test('主动断开后显示新建；连接失败（握手失败或很快被关闭）保留为 failed', () => {
  assert.equal(run(['connect', 'open', 'userClose']), 'userClosed')
  assert.equal(run(['connect', 'close']), 'failed')
  assert.equal(run(['connect', 'error']), 'failed')
  assert.equal(run(['connect', 'open', 'fail']), 'failed')
  // 主动断开后的迟到 close 不改变状态
  assert.equal(run(['connect', 'open', 'userClose', 'close']), 'userClosed')
})

test('容器停止或更换后冻结，冻结后不再连接；未连接或主动断开过的不冻结', () => {
  assert.equal(run(['connect', 'open', 'freeze']), 'frozen')
  assert.equal(canConnect('frozen'), false)
  assert.equal(run(['freeze']), 'idle')
  assert.equal(run(['connect', 'open', 'userClose', 'freeze']), 'userClosed')
  assert.equal(isLive('connected') && isLive('connecting') && !isLive('frozen') && !isLive('userClosed'), true)
})

test('实例代次：新连接或失效后，旧套接字的回调被丢弃', () => {
  const g = createGeneration()
  const a = g.next()
  const b = g.next()
  assert.equal(g.isCurrent(a), false)
  assert.equal(g.isCurrent(b), true)
  g.invalidate()
  assert.equal(g.isCurrent(b), false)
})

test('冻结原因与失败判定', () => {
  assert.equal(freezeReason({ state: 'running' }, false), '')
  assert.equal(freezeReason({ state: 'exited' }, false), 'stopped')
  assert.equal(freezeReason({ state: 'running' }, true), 'gone')
  assert.equal(freezeReason(undefined, false), 'gone')
  assert.equal(closedAsFailure(1000, 1500, false), true)
  assert.equal(closedAsFailure(1000, 9000, false), false)
  assert.equal(closedAsFailure(1000, 9000, true), true)
  assert.equal(errorSummary('\x1b[31mOCI runtime exec failed: exec: "/bin/bash": no such file\x1b[0m\r\n'), 'OCI runtime exec failed: exec: "/bin/bash": no such file')
  assert.equal(errorSummary(''), '')
})

test('详情抽屉：标签首次进入才挂载，之后 v-show 保留；终端按需加载并只在可见时转发输入', () => {
  const read = (n) => readFileSync(fileURLToPath(new URL(`../src/views/docker/${n}`, import.meta.url)), 'utf8')
  const detail = read('ContainerDetail.vue')
  for (const name of ['ContainerOverview', 'ContainerLogs', 'ContainerTerm', 'ContainerStats', 'ContainerFiles']) {
    assert.match(detail, new RegExp(`<${name} v-if="visited\\.has\\('\\w+'\\)" v-show="tab === '\\w+'"`), `${name} 应首次进入才挂载、切页只隐藏`)
  }
  assert.match(detail, /defineAsyncComponent\(\(\) => import\('\.\/ContainerTerm\.vue'\)\)/)
  assert.doesNotMatch(detail, /^import ContainerTerm/m)
  assert.match(detail, /:before-close="beforeClose"/)
  assert.match(detail, /onBeforeRouteLeave/)
  const term = read('ContainerTerm.vue')
  // 隐藏或未连接时不转发键盘输入；零尺寸时跳过 fit
  assert.match(term, /if \(!props\.active \|\| status\.value !== 'connected'\) \{\n\s+return\n\s+\}/)
  assert.match(term, /el\.value\.clientWidth === 0/)
  // 卸载时清理套接字、监听与计时器
  const unmount = term.slice(term.indexOf('onBeforeUnmount('))
  for (const s of ['removeEventListener', 'clearTimeout', 'observer?.disconnect()', 'gen.invalidate()', 's?.close()', 'term?.dispose()']) {
    assert.ok(unmount.includes(s), `卸载时缺少 ${s}`)
  }
  // 日志与监控只在可见时轮询
  assert.match(read('ContainerLogs.vue'), /<ProcessLogView [^>]*:active="active"/)
  assert.match(readFileSync(fileURLToPath(new URL('../src/components/ProcessLogView.vue', import.meta.url)), 'utf8'), /\(\) => auto\.value && props\.active/)
  assert.match(read('ContainerStats.vue'), /stopPolling\(\)/)
})

// ---------- B5：两种终端共用输入件 ----------
import { registerHooks } from 'node:module'
// termInput.ts 以无扩展名导入 terminalKeys：测试里补上 .ts 后缀解析
registerHooks({
  resolve(specifier, context, next) {
    if (specifier.startsWith('.') && !/\.\w+$/.test(specifier) && context.parentURL?.includes('/src/')) {
      return next(specifier + '.ts', context)
    }
    return next(specifier, context)
  },
})
const { applyMods, pasteLines } = await import('../src/views/docker/termInput.ts')

test('修饰键只作用于下一次输入的单个字符，多字符输入原样发送并作废修饰键', () => {
  assert.deepEqual(applyMods('c', { ctrl: true, alt: false }), { out: '\x03', reset: true })
  assert.deepEqual(applyMods('x', { ctrl: false, alt: true }), { out: '\x1bx', reset: true })
  assert.deepEqual(applyMods('c', { ctrl: true, alt: true }), { out: '\x1b\x03', reset: true })
  assert.deepEqual(applyMods('ls\r', { ctrl: true, alt: false }), { out: 'ls\r', reset: true })
  assert.deepEqual(applyMods('a', { ctrl: false, alt: false }), { out: 'a', reset: false })
})

test('粘贴行数：末尾单个换行不算多一行', () => {
  assert.equal(pasteLines('ls\n'), 1)
  assert.equal(pasteLines('a\nb\r\nc'), 3)
  assert.equal(pasteLines(''), 0)
})

test('容器终端复用 Web 终端的按键栏、粘贴面板、字号偏好与可视视口，并在切页、失焦、断开时复位修饰键', () => {
  const term = readFileSync(fileURLToPath(new URL('../src/views/docker/ContainerTerm.vue', import.meta.url)), 'utf8')
  for (const m of ['MobileKeybar.vue', 'PasteSheet.vue', 'prefs', 'terminalKeys', 'useVisualViewport', 'clipboard']) {
    assert.ok(term.includes(`components/terminal/${m}`), `未复用 ${m}`)
  }
  assert.match(term, /:shortcuts="false"/, '容器终端不显示快捷命令键')
  assert.doesNotMatch(term, /recordClip/, '容器终端不记录粘贴内容')
  for (const fn of ['function disconnect() {\n  resetMods()', 'function onFocusOut() {\n  termFocused.value = false\n  resetMods()']) {
    assert.ok(term.includes(fn), `缺少复位：${fn.split('\n')[0]}`)
  }
  assert.match(term, /\(\) => props\.active,\n\s+\(v\) => \{\n\s+resetMods\(\)/)
  // 读剪贴板前后核对连接代次，目标变化则放弃
  assert.match(term, /const target = gen\.current\(\)[\s\S]*?if \(!gen\.isCurrent\(target\) \|\| status\.value !== 'connected'\) \{/)
  const kb = readFileSync(fileURLToPath(new URL('../src/components/terminal/MobileKeybar.vue', import.meta.url)), 'utf8')
  assert.match(kb, /<button v-if="shortcuts !== false" class="kb wide"/)
})

test('容器恢复运行后解除冻结为已断开，可以手动重新连接；其他状态不受影响', () => {
  assert.equal(run(['connect', 'open', 'freeze', 'thaw']), 'closed')
  assert.equal(canConnect(run(['connect', 'open', 'freeze', 'thaw'])), true)
  assert.equal(run(['connect', 'open', 'thaw']), 'connected')
  assert.equal(run(['thaw']), 'idle')
})

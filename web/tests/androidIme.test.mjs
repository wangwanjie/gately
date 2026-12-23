// Android 输入法连续按键去重：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { attachAndroidImeFix, isAndroid, shouldTakeOver } from '../src/components/terminal/androidIme.ts'

const ANDROID = 'Mozilla/5.0 (Linux; Android 16; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Mobile Safari/537.36'
const IOS = 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1'

// 模拟 xterm 的 textarea：先注册 xterm 自己的 keydown 差值逻辑（与 CompositionHelper._handleAnyTextareaChanges 相同），
// 再挂上去重处理；sent 记录经 onData 发出的数据
function setup(ua) {
  const ta = new EventTarget()
  ta.value = ''
  const sent = []
  const term = { textarea: ta, input: (d) => sent.push(d) }
  ta.addEventListener('keydown', (e) => {
    if (e.keyCode !== 229) {
      return
    }
    const oldValue = ta.value
    setTimeout(() => {
      const newValue = ta.value
      const diff = newValue.replace(oldValue, '')
      if (newValue.length > oldValue.length) {
        sent.push(diff)
      } else if (newValue.length < oldValue.length) {
        sent.push('\x7f')
      } else if (newValue !== oldValue) {
        sent.push(newValue)
      }
    }, 0)
  }, true)
  const detach = attachAndroidImeFix(term, ua)
  return { ta, sent, detach }
}

function key(ta, ch) {
  const kd = new Event('keydown')
  kd.keyCode = 229
  ta.dispatchEvent(kd)
  ta.value += ch
  const ie = new Event('input')
  ie.inputType = 'insertText'
  ie.data = ch
  ta.dispatchEvent(ie)
}

const tick = () => new Promise((r) => setTimeout(r, 5))

test('只在 Android 上生效', () => {
  assert.equal(isAndroid(ANDROID), true)
  assert.equal(isAndroid(IOS), false)
  assert.equal(isAndroid('Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)'), false)
})

test('同一任务周期内连按两个字符，各发送一次（修复前为 ab + b）', async () => {
  const { ta, sent } = setup(ANDROID)
  key(ta, 'a')
  key(ta, 'b')
  await tick()
  assert.deepEqual(sent, ['a', 'b'])
})

test('textarea 原有内容时不会被当成退格', async () => {
  const { ta, sent } = setup(ANDROID)
  ta.value = 'echo '
  key(ta, 'x')
  await tick()
  assert.deepEqual(sent, ['x'])
  assert.equal(ta.value, 'echo ')
})

test('逐字慢速输入结果不变', async () => {
  const { ta, sent } = setup(ANDROID)
  for (const ch of 'ls -la') {
    key(ta, ch)
    await tick()
  }
  assert.equal(sent.join(''), 'ls -la')
})

test('非 Android 不接管，保持 xterm 原有行为', async () => {
  const { ta, sent } = setup(IOS)
  key(ta, 'a')
  await tick()
  assert.deepEqual(sent, ['a'])
})

test('组词期间、非 229 按键、已被 xterm 处理的事件都不接管', () => {
  const st = { lastKeyCode: 229, composing: false, valueAtKeyDown: '' }
  assert.equal(shouldTakeOver({ inputType: 'insertText', data: 'a' }, st), true)
  assert.equal(shouldTakeOver({ inputType: 'insertText', data: 'a' }, { ...st, composing: true }), false)
  assert.equal(shouldTakeOver({ inputType: 'insertText', data: 'a', isComposing: true }, st), false)
  assert.equal(shouldTakeOver({ inputType: 'insertCompositionText', data: 'ni' }, st), false)
  assert.equal(shouldTakeOver({ inputType: 'insertText', data: 'a' }, { ...st, lastKeyCode: 65 }), false)
  assert.equal(shouldTakeOver({ inputType: 'insertText', data: 'a', defaultPrevented: true }, st), false)
  assert.equal(shouldTakeOver({ inputType: 'deleteContentBackward', data: null }, st), false)
  assert.equal(shouldTakeOver({ inputType: 'insertText', data: '' }, st), false)
})

test('解除后不再接管', async () => {
  const { ta, sent, detach } = setup(ANDROID)
  detach()
  key(ta, 'a')
  key(ta, 'b')
  await tick()
  // 解除后回到 xterm 原有差值行为（同周期连按会重复，这正是要修的问题）
  assert.deepEqual(sent, ['ab', 'b'])
})

test('Web 终端与容器终端都挂上并在卸载时解除', () => {
  for (const rel of ['components/terminal/TermPane.vue', 'views/docker/ContainerTerm.vue']) {
    const src = readFileSync(fileURLToPath(new URL(`../src/${rel}`, import.meta.url)), 'utf8')
    assert.match(src, /detachAndroidIme = attachAndroidImeFix\(term\)/, rel)
    assert.match(src, /detachAndroidIme\(\)\n\s+term\?\.dispose\(\)/, rel)
  }
})

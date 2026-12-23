// 手机底部抽屉避让软键盘：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { sheetLiftStyle } from '../src/components/terminal/sheetLift.ts'

test('键盘未弹出时不改样式', () => {
  assert.deepEqual(sheetLiftStyle({ layoutHeight: 789, vvTop: 0, vvHeight: 789, keyboardOpen: false }), {})
})

test('键盘弹出时抽屉下边缘抬到可视区底部并限制高度（Android 实测数值）', () => {
  // 布局视口 789，可视视口 477，浏览器把可视视口滚到 114 处
  assert.deepEqual(sheetLiftStyle({ layoutHeight: 789, vvTop: 114, vvHeight: 477, keyboardOpen: true }), { bottom: '198px', maxHeight: '477px' })
  assert.deepEqual(sheetLiftStyle({ layoutHeight: 789, vvTop: 0, vvHeight: 477, keyboardOpen: true }), { bottom: '312px', maxHeight: '477px' })
})

test('布局视口随键盘缩小的浏览器（iOS 等）不会出现负值', () => {
  assert.deepEqual(sheetLiftStyle({ layoutHeight: 477, vvTop: 0, vvHeight: 477, keyboardOpen: true }), { bottom: '0px', maxHeight: '477px' })
  assert.deepEqual(sheetLiftStyle({ layoutHeight: 470, vvTop: 10, vvHeight: 477, keyboardOpen: true }).bottom, '0px')
})

test('异常数据保持原样', () => {
  assert.deepEqual(sheetLiftStyle({ layoutHeight: 0, vvTop: 0, vvHeight: 477, keyboardOpen: true }), {})
  assert.deepEqual(sheetLiftStyle({ layoutHeight: 789, vvTop: 0, vvHeight: 0, keyboardOpen: true }), {})
})

test('粘贴面板在手机抽屉上使用避让样式', () => {
  const src = readFileSync(fileURLToPath(new URL('../src/components/terminal/PasteSheet.vue', import.meta.url)), 'utf8')
  assert.match(src, /class: 'sheet', style: liftStyle\.value/)
  assert.match(src, /keyboardOpen: vv\.keyboardOpen\.value/)
})

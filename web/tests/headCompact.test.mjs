// 页头紧凑模式：折行判断、悬停提示补加与移除、按实际排版切换。用最小的假 DOM 对象，不依赖浏览器。
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { AUTO_TITLE, applyCompact, setAutoTitles, wraps } from '../src/headCompact.ts'

// 假按钮：支持 title 等属性、文字，以及是否带图标
function fakeButton({ text, icon = true, primary = false, title = '' }) {
  const attrs = new Map(title ? [['title', title]] : [])
  return {
    textContent: text,
    primary,
    icon,
    getAttribute: (k) => (attrs.has(k) ? attrs.get(k) : null),
    setAttribute: (k, v) => attrs.set(k, v),
    removeAttribute: (k) => attrs.delete(k),
    hasAttribute: (k) => attrs.has(k),
    querySelector: (sel) => (sel === ':scope > .el-icon' && icon ? {} : null),
  }
}

// 假操作区：tops(compact) 返回按当前是否紧凑排版后各子元素的顶端位置
function fakeActions(buttons, tops) {
  const classes = new Set()
  const actions = {
    classList: { add: (c) => classes.add(c), remove: (c) => classes.delete(c), contains: (c) => classes.has(c) },
    querySelectorAll: () => buttons.filter((b) => !b.primary),
    get children() {
      return tops(classes.has('is-compact')).map((top) => ({ getBoundingClientRect: () => ({ top, width: 40, height: 32 }) }))
    },
  }
  return actions
}

test('wraps：同一行内的小幅错位不算折行，超过容差算折行', () => {
  assert.equal(wraps([]), false)
  assert.equal(wraps([100]), false)
  assert.equal(wraps([100, 103, 101]), false)
  assert.equal(wraps([100, 100, 140]), true)
  assert.equal(wraps([100, 104], 3), true)
})

test('setAutoTitles 只给没有 title 的按钮补提示，退出时只移除补上的', () => {
  const a = fakeButton({ text: ' Globale Einstellungen ' })
  const b = fakeButton({ text: 'Mehr', title: '更多操作' })
  setAutoTitles([a, b], true)
  assert.equal(a.getAttribute('title'), 'Globale Einstellungen')
  assert.equal(a.hasAttribute(AUTO_TITLE), true)
  assert.equal(b.getAttribute('title'), '更多操作')
  assert.equal(b.hasAttribute(AUTO_TITLE), false)
  setAutoTitles([a, b], false)
  assert.equal(a.getAttribute('title'), null)
  assert.equal(b.getAttribute('title'), '更多操作', '页面自己设置的提示不能被移除')
})

test('applyCompact：放得下一行时不启用，折行时启用并补提示', () => {
  const settings = fakeButton({ text: 'Globale Einstellungen' })
  const add = fakeButton({ text: 'Regel hinzufügen', primary: true })
  // 完整文字时折成两行，紧凑后一行
  const actions = fakeActions([settings, add], (compact) => (compact ? [10, 10, 10] : [10, 10, 50]))
  assert.equal(applyCompact(actions, true), true)
  assert.equal(actions.classList.contains('is-compact'), true)
  assert.equal(settings.getAttribute('title'), 'Globale Einstellungen')
  assert.equal(add.getAttribute('title'), null, '主按钮不收起，也不补提示')

  // 窗口变宽后放得下：退出紧凑模式并移除补上的提示
  const wide = fakeActions([settings, add], () => [10, 10, 10])
  assert.equal(applyCompact(wide, true), false)
  assert.equal(wide.classList.contains('is-compact'), false)
  assert.equal(settings.getAttribute('title'), null)
})

test('applyCompact：手机布局、没有可收起按钮时不启用', () => {
  const settings = fakeButton({ text: 'Einstellungen' })
  const wrapped = () => [10, 50]
  assert.equal(applyCompact(fakeActions([settings], wrapped), false), false, '手机布局不使用紧凑模式')
  const noIcon = fakeButton({ text: 'Bemfa', icon: false })
  const primary = fakeButton({ text: 'Hinzufügen', primary: true })
  assert.equal(applyCompact(fakeActions([noIcon, primary], wrapped), true), false, '没有图标的按钮收起后看不出含义，不收')
})

test('PageHeader 接入紧凑模式且样式只作用于非主色带图标按钮', () => {
  const src = readFileSync(new URL('../src/components/PageHeader.vue', import.meta.url), 'utf8')
  assert.match(src, /applyCompact\(actions\.value, !isMobile\.value\)/)
  assert.match(src, /\.page-head-actions\.is-compact :deep\(\.el-button:not\(\.el-button--primary\):has\(> \.el-icon\) > span:not\(\.el-icon\)\)/)
  // 文字视觉隐藏（读屏仍可读），不能用 display: none
  const rule = src.slice(src.indexOf('> span:not(.el-icon))'))
  assert.doesNotMatch(rule.slice(0, rule.indexOf('}')), /display:\s*none/)
})

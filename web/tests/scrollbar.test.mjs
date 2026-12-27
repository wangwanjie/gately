// 滚动条：颜色跟随皮肤、占位不遮挡内容；标准属性只在自绘滚动条不可用时启用。
import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { measureScrollbar } from '../src/scrollbar.ts'

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8')
const css = read('../src/style.css').replace(/\/\*[\s\S]*?\*\//g, '')

// blockAt 返回从 start 处的左大括号到与之配对的右大括号之间的内容
function blockAt(text, head) {
  const at = text.indexOf(head)
  assert.ok(at >= 0, `缺少 ${head}`)
  const open = text.indexOf('{', at)
  let depth = 0
  for (let i = open; i < text.length; i++) {
    if (text[i] === '{') {
      depth++
    } else if (text[i] === '}' && --depth === 0) {
      return text.slice(open + 1, i)
    }
  }
  throw new Error('大括号不配对')
}

test('滑块颜色由皮肤变量推导，不写死', () => {
  assert.match(css, /--g-scrollbar-tint: color-mix\([^;]*--el-color-primary[^;]*--el-text-color-secondary/)
  for (const v of ['thumb', 'thumb-hover', 'thumb-active']) {
    const m = new RegExp(`--g-scrollbar-${v}: ([^;]+);`).exec(css)
    assert.ok(m && /var\(--/.test(m[1]) && !/#[0-9a-f]{3}/i.test(m[1]), `--g-scrollbar-${v} 应引用皮肤变量`)
  }
})

test('scrollbar-color / scrollbar-width 只在触屏或不支持自绘的浏览器里设置', () => {
  // 无条件设置时 Chrome 会忽略 ::-webkit-scrollbar，退回遮挡内容的覆盖式滚动条
  const touch = blockAt(css, '@media not all and (hover: hover) and (pointer: fine)')
  const firefox = blockAt(css, '@supports not selector(::-webkit-scrollbar)')
  assert.match(touch, /scrollbar-color/)
  assert.match(firefox, /scrollbar-color/)
  const rest = css.replace(touch, '').replace(firefox, '')
  assert.doesNotMatch(rest, /scrollbar-(color|width)\s*:/)
})

test('弹窗锁定页面时 body 让出实测的滚动条宽度', () => {
  assert.match(blockAt(css, 'html.g-shell > body.el-popup-parent--hidden'), /width: calc\(100% - var\(--g-scrollbar-size\)\) !important/)
  assert.match(read('../src/views/Layout.vue'), /classList\.add\('g-shell'\)/)
  assert.match(read('../src/views/Layout.vue'), /classList\.remove\('g-shell'\)/)
})

// fakeDoc 模拟只含一个测量元素的文档，bar 为滚动条占位宽度
function fakeDoc(bar) {
  const state = { attached: 0 }
  const probe = { style: {}, offsetWidth: 60, clientWidth: 60 - bar, remove: () => state.attached-- }
  return { state, createElement: () => probe, body: { appendChild: () => state.attached++ } }
}

test('measureScrollbar：占位式返回宽度，覆盖式返回 0，测量元素用完即移除', () => {
  for (const [bar, want] of [[10, 10], [0, 0], [-1, 0]]) {
    const doc = fakeDoc(bar)
    assert.equal(measureScrollbar(doc), want)
    assert.equal(doc.state.attached, 0)
  }
})

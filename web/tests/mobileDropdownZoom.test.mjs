// 手机下拉菜单可滚动、iOS 输入框聚焦不放大页面：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const css = readFileSync(fileURLToPath(new URL('../src/style.css', import.meta.url)), 'utf8')

test('下拉菜单滚动区限制在可视区内，并有 vh 兜底', () => {
  const block = css.slice(css.indexOf('.el-dropdown__popper .el-scrollbar__wrap {'))
  const body = block.slice(0, block.indexOf('}'))
  assert.match(body, /max-height: calc\(100vh - 120px\);\n\s+max-height: calc\(100dvh - 120px\);/)
  assert.match(body, /overscroll-behavior: contain/)
})

test('iOS 上全局兜底：不限宽度，输入、多行文本、下拉选择与可编辑区域不小于 16px，压过组件字号，且不改 xterm 隐藏输入框', () => {
  const i = css.indexOf('@supports (-webkit-touch-callout: none)')
  assert.ok(i > 0, '缺少 iOS 专用规则')
  const block = css.slice(i, css.indexOf('}\n}', i))
  // 横屏 iPhone、iPad 宽度超过 768 也会放大，不能再加宽度条件
  assert.doesNotMatch(block, /@media/)
  for (const sel of ['html input:not(.xterm-helper-textarea)', 'html textarea:not(.xterm-helper-textarea)', 'html select', "html [contenteditable]:not([contenteditable='false'])"]) {
    assert.ok(block.includes(sel), `缺少 ${sel}`)
  }
  assert.match(block, /font-size: max\(var\(--g-fs-lg\), 1em\) !important/)
  assert.match(css, /--g-fs-lg: 16px;/)
})

test('组件里没有用 !important 把输入控件压到 16px 以下', () => {
  const bad = []
  const walk = (dir) => {
    for (const n of readdirSync(dir)) {
      const p = dir + '/' + n
      if (statSync(p).isDirectory()) {
        walk(p)
      } else if (/\.(vue|css)$/.test(n)) {
        const src = readFileSync(p, 'utf8')
        for (const m of src.matchAll(/font-size:\s*([0-9.]+)px\s*!important/g)) {
          if (Number(m[1]) < 16) {
            bad.push(`${p}: ${m[0]}`)
          }
        }
      }
    }
  }
  walk(fileURLToPath(new URL('../src', import.meta.url)))
  assert.deepEqual(bad, [])
})

// 手机下拉菜单可滚动、iOS 输入框聚焦不放大页面：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const css = readFileSync(fileURLToPath(new URL('../src/style.css', import.meta.url)), 'utf8')

test('下拉菜单滚动区限制在可视区内，并有 vh 兜底', () => {
  const block = css.slice(css.indexOf('.el-dropdown__popper .el-scrollbar__wrap {'))
  const body = block.slice(0, block.indexOf('}'))
  assert.match(body, /max-height: calc\(100vh - 120px\);\n\s+max-height: calc\(100dvh - 120px\);/)
  assert.match(body, /overscroll-behavior: contain/)
})

test('只在 iOS 手机宽度下把输入控件字号抬到不小于 16px，且不改 xterm 隐藏输入框', () => {
  const i = css.indexOf('@supports (-webkit-touch-callout: none)')
  assert.ok(i > 0, '缺少 iOS 专用规则')
  const block = css.slice(i, css.indexOf('}\n}', i))
  assert.match(block, /@media \(max-width: 767\.98px\)/)
  for (const sel of ['html input:not(.xterm-helper-textarea)', 'html textarea:not(.xterm-helper-textarea)', 'html .el-input__inner', 'html .el-textarea__inner', 'html .el-select__input']) {
    assert.ok(block.includes(sel), `缺少 ${sel}`)
  }
  // 16px 取设计令牌 --g-fs-lg
  assert.match(block, /font-size: max\(var\(--g-fs-lg\), 1em\)/)
  assert.match(css, /--g-fs-lg: 16px;/)
})

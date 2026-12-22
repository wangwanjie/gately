// 可清空输入框为空时，隐藏的清空按钮不占位，占位文字超长时以省略号结尾
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const css = readFileSync(new URL('../src/style.css', import.meta.url), 'utf8')

test('空输入框不给隐藏的清空按钮留位置', () => {
  assert.match(css, /\.el-input__wrapper:has\(> \.el-input__inner:placeholder-shown\) \.el-input__clear\s*\{[^}]*display:\s*none/)
})

test('输入框文字超长时显示省略号', () => {
  assert.match(css, /\.el-input__inner\s*\{[^}]*text-overflow:\s*ellipsis/)
})

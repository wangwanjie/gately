// 分组列表：分组内的卡片与分组标题左边缘对齐，桌面和手机端都不给卡片区额外缩进
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const src = readFileSync(new URL('../src/components/GroupedList.vue', import.meta.url), 'utf8')
const style = src.slice(src.indexOf('<style'))

test('分组内卡片区不设左缩进', () => {
  // 取出所有选择器含 .gl-rows 的规则，逐条检查声明
  const re = /([^{}]*\.gl-rows[^{}]*)\{([^{}]*)\}/g
  let m
  let count = 0
  while ((m = re.exec(style))) {
    count++
    assert.doesNotMatch(m[2], /margin-left|padding-left|margin-inline-start|padding-inline-start/, `规则 ${m[1].trim()} 不应让卡片相对分组标题缩进`)
  }
  assert.ok(count > 0, '应能找到 .gl-rows 的样式规则')
})

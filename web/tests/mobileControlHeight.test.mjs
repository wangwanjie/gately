// 手机端表单控件与按钮同高（40px）：全局样式统一处理，组件内不再把控件高度写死成更矮的值
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'

const root = new URL('../src/', import.meta.url).pathname
const css = readFileSync(join(root, 'style.css'), 'utf8')

// 取出手机断点下的样式块（按大括号配对，块内还有嵌套规则）
function mobileBlocks(text) {
  const out = []
  const re = /@media \(max-width: 767\.98px\)\s*\{/g
  let m
  while ((m = re.exec(text))) {
    let depth = 1
    let i = re.lastIndex
    while (i < text.length && depth > 0) {
      if (text[i] === '{') {
        depth++
      } else if (text[i] === '}') {
        depth--
      }
      i++
    }
    out.push(text.slice(re.lastIndex, i - 1))
  }
  return out.join('\n')
}

test('手机断点下 Element 控件高度抬到 40px', () => {
  const mobile = mobileBlocks(css)
  assert.match(mobile, /html:root\s*\{[^}]*--el-component-size:\s*40px/)
  assert.match(mobile, /html:root\s*\{[^}]*--el-component-size-small:\s*40px/)
  assert.match(mobile, /\.el-select \.el-select__wrapper\s*\{[^}]*min-height:\s*40px/)
  assert.match(mobile, /\.el-radio-button__inner\s*\{[^}]*min-height:\s*40px/)
  assert.match(mobile, /\.el-segmented\s*\{[^}]*min-height:\s*40px/)
  assert.match(mobile, /\.el-button:not\(\.is-link\)\s*\{[^}]*min-height:\s*40px/)
})

function walk(dir, files = []) {
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) {
      walk(p, files)
    } else if (/\.(vue|css)$/.test(name)) {
      files.push(p)
    }
  }
  return files
}

test('组件样式不把输入框、下拉框、单选按钮的高度写死成小于 40px', () => {
  const bad = []
  const ruleRe = /([^{}]*(?:el-input__wrapper|el-select__wrapper|el-radio-button__inner)[^{}]*)\{([^{}]*)\}/g
  for (const file of walk(root)) {
    const text = readFileSync(file, 'utf8')
    let m
    while ((m = ruleRe.exec(text))) {
      for (const d of m[2].matchAll(/(?:^|;|\s)(min-)?height:\s*(\d+)px/g)) {
        if (Number(d[2]) < 40) {
          bad.push(`${file.slice(root.length)}: ${m[1].trim()} → ${d[0].trim()}`)
        }
      }
    }
  }
  assert.deepEqual(bad, [])
})

test('手机上搜索框占满所在行剩余宽度，按钮贴右', () => {
  const read = (p) => readFileSync(join(root, p), 'utf8')
  assert.match(mobileBlocks(read('components/PageHeader.vue')), /\.page-head-actions > :deep\(\.el-input\)\s*\{[^}]*flex:\s*1 1 9em/)
  assert.match(mobileBlocks(read('components/ListTools.vue')), /\.list-filter\s*\{[^}]*flex:\s*1 1 9em/)
  assert.match(mobileBlocks(css), /\.g-card-head > :has\(> \.list-filter\)[\s\S]*?\{[^}]*flex:\s*1 1 100%/)
  // 手机断点下不再给页头搜索框写死宽度，否则会与占满剩余宽度的规则打架
  for (const f of ['components/ListTools.vue', 'views/Web.vue', 'views/WebTopologyPage.vue']) {
    assert.doesNotMatch(mobileBlocks(read(f)), /\.(list|site)-filter\s*\{[^}]*(?<![-\w])width:/, f)
  }
})

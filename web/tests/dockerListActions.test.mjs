// Docker 容器/Compose 列表行内操作布局（issue #197）的模板结构检查：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const dir = join(dirname(fileURLToPath(import.meta.url)), '../src/views/docker')
const read = (name) => readFileSync(join(dir, name), 'utf8')

// 取 <template #actions> 中下拉菜单之前的部分（行内按钮）与下拉菜单本身
function splitActions(src) {
  const start = src.indexOf('<template #actions>')
  assert.ok(start >= 0, '缺少操作栏')
  const actions = src.slice(start, src.indexOf('</EntityCard>', start))
  const dd = actions.indexOf('<el-dropdown ')
  assert.ok(dd >= 0, '缺少「更多」菜单')
  return { inline: actions.slice(0, dd), menu: actions.slice(dd) }
}

test('名称入口可点击且可用键盘操作', () => {
  const src = read('NameLink.vue')
  assert.match(src, /role="button"/)
  assert.match(src, /tabindex="0"/)
  assert.match(src, /@click="emit\('open'\)"/)
  assert.match(src, /@keydown\.enter\.prevent="emit\('open'\)"/)
  assert.match(src, /@keydown\.space\.prevent="emit\('open'\)"/)
})

test('容器：名称打开详情，日志在行内，停止在「更多」且与暂停、强制停止分开', () => {
  const src = read('ContainerCard.vue')
  assert.match(src, /<NameLink :text="c\.name"[^>]*@open="emit\('command', c, 'detail'\)"/)
  const { inline, menu } = splitActions(src)
  assert.match(inline, /emit\('command', c, 'logs'\)/)
  assert.match(inline, /emit\('command', c, 'restart'\)/)
  assert.doesNotMatch(inline, /'stop'|'detail'/)
  assert.doesNotMatch(menu, /command="logs"/)
  for (const cmd of ['stop', 'pause', 'kill']) {
    assert.equal(menu.match(new RegExp(`command="${cmd}"`, 'g'))?.length, 1, cmd)
  }
  // 自身容器的停止保持置灰
  assert.match(menu, /command="stop"[^>]*:disabled="c\.self"/)
})

test('容器：紧凑视图隐藏镜像一栏，卡片视图保留', () => {
  const src = read('ContainerCard.vue')
  assert.match(src, /<Field :label="t\('docker\.container\.card\.image'\)"[^>]*class="f-image"/)
  assert.match(src, /@media \(min-width: 768px\)\s*\{[^}]*\.is-compact \.f-image\s*\{\s*display: none;/)
})

test('Compose：名称打开编辑器，停止在「更多」且与 down 分组，日志在行内', () => {
  const src = read('ComposeTab.vue')
  assert.match(src, /<NameLink :text="p\.name"[^>]*@open="onCommand\(p, 'edit'\)"/)
  const { inline, menu } = splitActions(src)
  assert.match(inline, /showLogs\(p\)/)
  assert.match(inline, /simple\(p, 'restart'\)/)
  assert.doesNotMatch(inline, /stop\(p\)/)
  const stopAt = menu.indexOf('command="stop"')
  const downAt = menu.indexOf('command="down"')
  assert.ok(stopAt >= 0 && downAt > stopAt, '停止应在 down 之前')
  // down 另起一组（divided），与停止区分
  assert.match(menu, /command="down"[^>]*divided/)
  assert.match(src, /if \(cmd === 'stop'\) \{\s*await stop\(p\)/)
})

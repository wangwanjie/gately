// Web 终端的只读账号检查（静态）：node --test tests/
// 终端连接与附着走 WebSocket（需要写权限），SFTP、连接修改、快捷命令与设置的保存也都是写操作；
// 只读账号在这些入口上必须隐藏，新增的「继续会话」「回到已开」「填入终端」同样遵守。
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

function read(rel) {
  return readFileSync(fileURLToPath(new URL(`../src/${rel}`, import.meta.url)), 'utf8')
}

function tpl(src) {
  return src.slice(0, src.indexOf('<script'))
}

test('终端页：页头写入口、继续会话与新建入口都带只读判断', () => {
  const src = read('views/Terminal.vue')
  const t = tpl(src)
  assert.match(src, /const readonly = isReadonly/)
  assert.match(t, /<el-button v-if="!readonly" type="primary" :icon="Plus" @click="openEditor\(null\)">/)
  assert.match(t, /<el-button v-if="!readonly" :icon="Zap"/)
  assert.match(t, /<el-button v-if="!readonly" :icon="SlidersHorizontal"/)
  assert.match(t, /<div v-if="!readonly" class="welcome-ops">/)
  assert.match(t, /:readonly="readonly"/)
  // 继续会话列表在只读时为空，附着与新建函数本身也拒绝只读账号
  assert.match(src, /const continueList = computed\(\(\) => \(readonly\.value \? \[\] :/)
  for (const fn of ['connect', 'attachSession', 'restoreTabs']) {
    const i = src.indexOf(`function ${fn}(`)
    assert.ok(i > 0, fn)
    assert.match(src.slice(i, i + 200), /if \(readonly\.value\) \{\s*return/, `${fn} 缺少只读拦截`)
  }
})

test('连接列表：只读时不显示连接按钮与操作菜单，点击与双击不连接', () => {
  const src = read('components/terminal/ConnectionList.vue')
  assert.match(tpl(src), /<div v-if="!readonly" class="conn-ops" @click\.stop>/)
  assert.match(src, /function onTap\(c: Conn\) \{\s*if \([^)]*props\.readonly\)/)
  assert.match(src, /function onDblClick\(c: Conn\) \{\s*if \([^)]*props\.readonly\)/)
  // 回车打开也受限
  assert.match(src, /c\.enable && !props\.readonly/)
})

test('会话列表：附着、备注与结束只读时隐藏，统计保留', () => {
  const t = tpl(read('components/terminal/SessionList.vue'))
  for (const handler of [/\$emit\('attach', s\)/, /editRemark\(s\)/, /kill\(s\)/]) {
    const tag = t.match(new RegExp(`<el-button[^>]*${handler.source}[^>]*>`))?.[0] ?? ''
    assert.match(tag, /v-if="!readonly"/, `${handler} 缺少只读判断`)
  }
  assert.doesNotMatch(t.match(/<el-button[^>]*showStats\(s\)[^>]*>/)?.[0] ?? '', /readonly/)
})

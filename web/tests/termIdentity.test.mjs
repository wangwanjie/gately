// Web 终端目标识别（A5）：同名尾段、可用序号、工具栏宽度分配、分屏替换与会话搜索：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { fitToolbar, matchTab, nextTitle, splitDistinct, splitReplaceIndex, titleWithIndex } from '../src/components/terminal/termIdentity.ts'

function read(rel) {
  return readFileSync(fileURLToPath(new URL(`../src/${rel}`, import.meta.url)), 'utf8')
}

test('同前缀主机名保留可区分的尾段，从分隔符开始', () => {
  const names = ['生产-广州-边缘网关-01', '生产-广州-边缘网关-02', '生产-上海-核心-01']
  assert.deepEqual(splitDistinct(names[0], names), { head: '生产-广州-边缘网关', tail: '-01' })
  assert.deepEqual(splitDistinct(names[1], names), { head: '生产-广州-边缘网关', tail: '-02' })
  // 与「生产-广州…」只共享「生产-」，差异在开头附近，开头本身可见，不拆分
  assert.equal(splitDistinct(names[2], names).tail, '')
})

test('标签标题的序号后缀作为尾段；本名是别人前缀时不拆分', () => {
  const titles = ['nas-web', 'nas-web (2)', 'nas-web (3)']
  assert.deepEqual(splitDistinct('nas-web (2)', titles), { head: 'nas-web', tail: ' (2)' })
  assert.deepEqual(splitDistinct('nas-web', titles), { head: 'nas-web', tail: '' })
  // 名称很短（前半段比尾段短）时整名显示
  assert.deepEqual(splitDistinct('web (2)', ['web', 'web (2)']), { head: 'web (2)', tail: '' })
  // 尾段覆盖与每个同前缀名称的最早差异：既要区分 gw-02，也要区分 gw-01
  assert.deepEqual(splitDistinct('edge-gw-01 (2)', ['edge-gw-01', 'edge-gw-02']), { head: 'edge-gw', tail: '-01 (2)' })
  // 全角字符按 2 计宽；整节超过 12 个单位时只从差异处开始
  assert.equal(splitDistinct('机房-一号楼-二层-机柜甲', ['机房-一号楼-二层-机柜乙']).tail, '-机柜甲')
  assert.equal(splitDistinct('机房-一号楼-第二层机柜甲乙丙丁戊', ['机房-一号楼-第二层机柜甲乙丙丁己']).tail, '戊')
  // 差异处到结尾都超过上限：退回普通省略
  assert.equal(splitDistinct('机房-甲乙丙丁戊己庚辛壬癸', ['机房-乙乙丙丁戊己庚辛壬癸']).tail, '')
})

test('尾段边界：无同伴、完全同名、差异在开头、空串与代理对', () => {
  assert.deepEqual(splitDistinct('alpha', []), { head: 'alpha', tail: '' })
  assert.deepEqual(splitDistinct('alpha', ['alpha']), { head: 'alpha', tail: '' }, '完全同名无法区分，不拆')
  assert.deepEqual(splitDistinct('a-host', ['b-host']), { head: 'a-host', tail: '' })
  assert.deepEqual(splitDistinct('', ['x']), { head: '', tail: '' })
  // 无分隔符时尾段从差异处开始
  assert.deepEqual(splitDistinct('serverA', ['serverB']), { head: 'server', tail: 'A' })
  // 不把表情等代理对拆开
  const p = splitDistinct('box😀1', ['box😀2'])
  assert.equal(p.head + p.tail, 'box😀1')
  assert.ok(!/[\uD800-\uDBFF]$/.test(p.head), '前半段不能以高代理结尾')
  // 尾段不超过 12 个字符
  const long = splitDistinct('prod-node-aaaaaaaaaaaaaaaaaaaa-1', ['prod-node-aaaaaaaaaaaaaaaaaaaa-2'])
  assert.ok(long.tail.length <= 12)
})

test('标签序号：按现存标题找最小可用序号，改名的标签不占序号', () => {
  assert.equal(titleWithIndex('gw', 1), 'gw')
  assert.equal(titleWithIndex('gw', 3), 'gw (3)')
  assert.equal(nextTitle('gw', []), 'gw')
  assert.equal(nextTitle('gw', ['gw', 'gw (2)', 'gw (3)']), 'gw (4)')
  // 关掉中间的 (2) 后再开，补回 (2)
  assert.equal(nextTitle('gw', ['gw', 'gw (3)']), 'gw (2)')
  // 第一个被关掉时补回原名
  assert.equal(nextTitle('gw', ['gw (2)']), 'gw')
  // 改过名的标签不影响
  assert.equal(nextTitle('gw', ['我的网关', 'other']), 'gw')
})

test('工具栏分配：全放得下不需要更多；不足时按优先级保留，前面放不下就停止', () => {
  const groups = [
    { key: 'copy', width: 34 }, { key: 'font', width: 90 }, { key: 'theme', width: 34 },
    { key: 'shortcuts', width: 100 }, { key: 'split', width: 90 }, { key: 'clear', width: 34 }, { key: 'sessions', width: 34 },
  ]
  const prio = ['shortcuts', 'split', 'copy', 'font', 'theme', 'clear', 'sessions']
  assert.equal(fitToolbar(1000, 140, 34, groups, prio).size, 7)
  // 418px（1024 宽、全局侧栏展开时的实测可用宽度）：常驻 140 + 更多 34，剩 244 放得下快捷命令、分屏、复制
  assert.deepEqual([...fitToolbar(418, 140, 34, groups, prio)].sort(), ['copy', 'shortcuts', 'split'])
  // 刚好等于可用宽度也算放得下
  assert.equal(fitToolbar(140 + 416, 140, 34, groups, prio).size, 7)
  // 极窄：只剩常驻按钮
  assert.equal(fitToolbar(150, 140, 34, groups, prio).size, 0)
  // 宽度未量到（0）的组不占空间，负数按 0 处理
  assert.equal(fitToolbar(200, 140, 34, [{ key: 'copy', width: 0 }, { key: 'font', width: -5 }], prio).size, 2)
  // 不在优先级里的组排在最后
  assert.deepEqual([...fitToolbar(249, 100, 30, [{ key: 'x', width: 50 }, { key: 'copy', width: 50 }, { key: 'font', width: 50 }], prio)], ['copy', 'font'])
})

test('分屏已满：替换当前聚焦窗格，找不到时替换最后一个', () => {
  assert.equal(splitReplaceIndex(['a', 'b', 'c', 'd'], 'c'), 2)
  assert.equal(splitReplaceIndex(['a', 'b', 'c', 'd'], 'x'), 3)
})

test('会话搜索：多个词都要命中，大小写不敏感，空白查询全部命中', () => {
  const f = ['生产-广州-边缘网关-02', 'root@10.0.0.12:22', '值班机']
  assert.ok(matchTab('', f))
  assert.ok(matchTab('  ', f))
  assert.ok(matchTab('广州 .12', f))
  assert.ok(matchTab('ROOT', f))
  assert.ok(!matchTab('广州 上海', f))
})

test('界面接入：侧栏两行信息与选中标记，桌面标签溢出有索引，手机头部为当前会话按钮', () => {
  const list = read('components/terminal/ConnectionList.vue')
  assert.match(list, /<DistinctName class="name" :name="c\.name" :others="names" \/>/)
  assert.match(list, /current: c\.key === activeKey/)
  assert.match(list, /termConn\.list\.openTabs/)
  const tabs = read('components/terminal/TermTabs.vue')
  assert.match(tabs, /v-if="overflow"/)
  const page = read('views/Terminal.vue')
  assert.match(page, /class="cur-btn"/)
  assert.match(page, /<TermTabs\s+v-if="!isMobile"/)
  assert.match(page, /nextTitle\(base, tabs\.value\.map/)
  assert.match(page, /@focusin="onCellFocus\(pt\.id\)"/)
  assert.doesNotMatch(page, /height: calc\(100dvh - 130px\);\n\s*min-height: 420px;\n\s*\}\n\s*\.terminal-root > :first-child/, '高度由脚本计算后才使用兜底值')
  const bar = read('components/terminal/TermToolbar.vue')
  // 常驻：文件、查找、粘贴、全屏
  assert.equal((bar.match(/data-fixed/g) ?? []).length, 4)
  // 手机：搜索终端内容放更多第一项，头部不再有单独的搜索按钮
  const mobile = bar.slice(bar.indexOf('<template v-else>'))
  assert.match(mobile, /<el-dropdown-menu>\s*<el-dropdown-item command="search"/)
  assert.doesNotMatch(mobile.slice(0, mobile.indexOf('<el-dropdown ')), /Search/)
})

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

test('容器：名称打开详情，行内与「更多」都由状态矩阵生成', () => {
  const src = read('ContainerCard.vue')
  assert.match(src, /<NameLink :text="c\.name"[^>]*@open="emit\('command', c, 'detail'\)"/)
  const start = src.indexOf('<template #actions>')
  const actions = src.slice(start, src.indexOf('</EntityCard>', start))
  assert.match(actions, /v-for="a in actions\.inline"/)
  assert.match(actions, /v-for="a in actions\.menu"/)
  // 菜单为空（只读）时不渲染「更多」
  assert.match(actions, /<el-dropdown v-if="actions\.menu\.length"/)
  // 不再有写死状态判断的行内按钮
  assert.doesNotMatch(actions, /c\.state [!=]==/)
  assert.match(src, /containerActions\(props\.c, \{ readonly: !!props\.readonly, online: props\.online !== false, pending: !!props\.pending \}\)/)
})

test('容器：紧凑视图隐藏镜像一栏，卡片视图保留', () => {
  const src = read('ContainerCard.vue')
  assert.match(src, /<Field :label="t\('docker\.container\.card\.image'\)"[^>]*class="f-image"/)
  assert.match(src, /@media \(min-width: 768px\)\s*\{[^}]*\.is-compact \.f-image\s*\{\s*display: none;/)
})

test('Compose：名称打开编辑器，停止在「更多」且与 down 分组，日志在行内', () => {
  const src = read('ComposeTab.vue')
  assert.match(src, /<NameLink (?:v-if="!readonly" )?:text="p\.name"[^>]*@open="onCommand\(p, 'edit'\)"/)
  const { inline, menu } = splitActions(src)
  assert.match(inline, /showLogs\(p\)/)
  // 项目重启先列出受影响服务再执行
  assert.match(inline, /restartProject\(p\)/)
  assert.match(src, /async function restartProject\(p: ComposeProject\) \{[\s\S]*?projectRestartConfirm[\s\S]*?await simple\(p, 'restart'\)/)
  assert.doesNotMatch(inline, /stop\(p\)/)
  const stopAt = menu.indexOf('command="stop"')
  const downAt = menu.indexOf('command="down"')
  assert.ok(stopAt >= 0 && downAt > stopAt, '停止应在 down 之前')
  // down 另起一组（divided），与停止区分
  assert.match(menu, /command="down"[^>]*divided/)
  assert.match(src, /if \(cmd === 'stop'\) \{\s*await stop\(p\)/)
})

// ---------- A2：状态决定动作（矩阵） ----------
const { containerActions, matchesState, detailTabs, exitCodeOf, isWriteAction } = await import('../src/views/docker/containerActions.ts')
const keys = (list) => list.map((a) => a.key)
const admin = { readonly: false, online: true }
const prob = (c) => c.state === 'restarting' || /unhealthy/.test(c.status ?? '')

test('运行中（含健康检查失败）：行内日志、终端；重启、停止在「更多」', () => {
  for (const status of ['Up 1 hour', 'Up 1 hour (unhealthy)']) {
    const a = containerActions({ state: 'running', status }, admin)
    assert.deepEqual(keys(a.inline), ['logs', 'term'])
    assert.ok(keys(a.menu).includes('restart') && keys(a.menu).includes('stop'))
  }
})

test('已暂停：行内日志与恢复（unpause），不给启动与终端', () => {
  const a = containerActions({ state: 'paused' }, admin)
  assert.deepEqual(keys(a.inline), ['logs', 'unpause'])
  assert.ok(!keys([...a.inline, ...a.menu]).some((k) => k === 'start' || k === 'term' || k === 'restart'))
})

test('已创建、已退出：行内启动与日志；退出码可解析', () => {
  for (const state of ['created', 'exited']) {
    assert.deepEqual(keys(containerActions({ state }, admin).inline), ['start', 'logs'])
  }
  assert.equal(exitCodeOf('Exited (1) 1 hour ago'), 1)
  assert.equal(exitCodeOf('Exited (137) 2 days ago'), 137)
  assert.equal(exitCodeOf('Up 1 hour'), undefined)
})

test('重启中、dead、removing、未知：行内日志与详情，只开放后端支持的处理动作', () => {
  assert.deepEqual(keys(containerActions({ state: 'restarting' }, admin).menu), ['stop', 'kill'])
  assert.deepEqual(keys(containerActions({ state: 'dead' }, admin).menu), ['delete'])
  for (const state of ['removing', 'weird']) {
    const a = containerActions({ state }, admin)
    assert.deepEqual(keys(a.inline), ['logs', 'detail'])
    assert.deepEqual(a.menu, [])
  }
})

test('自身容器：停止、编辑置灰带原因，暂停、强制终止、删除不出现', () => {
  const a = containerActions({ state: 'running', self: true, update: { hasUpdate: true } }, admin)
  const m = Object.fromEntries(a.menu.map((x) => [x.key, x]))
  assert.equal(m.stop.disabled, true)
  assert.equal(m.stop.hint, 'self')
  assert.equal(m.edit.hint, 'selfRebuild')
  assert.ok(!m.pause && !m.kill && !m.delete)
  assert.ok(m.upgrade && !m.upgrade.disabled)
})

test('只读、失联、繁忙、提交中：只读只留查看；其余写动作置灰，日志始终可用', () => {
  const ro = containerActions({ state: 'running' }, { readonly: true, online: true })
  assert.deepEqual(keys(ro.inline), ['logs'])
  assert.deepEqual(ro.menu, [])
  assert.deepEqual(keys(containerActions({ state: 'restarting' }, { readonly: true, online: true }).inline), ['logs', 'detail'])
  for (const [ctx, c, hint] of [[{ readonly: false, online: false }, {}, 'offline'], [admin, { busy: true }, 'busy'], [{ ...admin, pending: true }, {}, 'pending']]) {
    const a = containerActions({ state: 'exited', ...c }, ctx)
    for (const it of [...a.inline, ...a.menu]) {
      if (isWriteAction(it.key)) {
        assert.equal(it.disabled, true, `${it.key} 应置灰`)
        assert.equal(it.hint, hint)
      } else {
        assert.ok(!it.disabled)
      }
    }
  }
  // 角色切换：同一容器从管理员换成只读，写动作消失
  const c = { state: 'paused' }
  assert.ok(keys(containerActions(c, admin).inline).includes('unpause'))
  assert.ok(!keys(containerActions(c, { readonly: true, online: true }).inline).includes('unpause'))
})

test('状态筛选：已停止精确匹配 exited，暂停与重启中不混入；异常与运行状态可交叉', () => {
  const list = [{ state: 'running' }, { state: 'running', status: 'Up (unhealthy)' }, { state: 'paused' }, { state: 'exited' }, { state: 'created' }, { state: 'restarting' }]
  const pick = (f) => list.filter((c) => matchesState(c, f, prob)).map((c) => c.state + (c.status ? '!' : ''))
  assert.deepEqual(pick('stopped'), ['exited'])
  assert.deepEqual(pick('running'), ['running', 'running!'])
  assert.deepEqual(pick('problem'), ['running!', 'restarting'])
  assert.deepEqual(pick('paused'), ['paused'])
  assert.deepEqual(pick('created'), ['created'])
  assert.equal(pick('all').length, list.length)
})

test('详情标签：只读不显示终端与文件，未运行时终端与监控不可用', () => {
  assert.deepEqual(detailTabs({ state: 'running' }, false), { term: true, stats: true, files: true, showTerm: true, showFiles: true })
  assert.deepEqual(detailTabs({ state: 'paused' }, false), { term: false, stats: false, files: true, showTerm: true, showFiles: true })
  assert.deepEqual(detailTabs({ state: 'running' }, true), { term: false, stats: true, files: false, showTerm: false, showFiles: false })
})

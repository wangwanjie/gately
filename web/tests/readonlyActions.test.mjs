// 只读账号的写操作入口检查（静态）：node --test tests/
// 后端对只读账号的写请求一律返回 403，界面上的写按钮、开关与「更多」菜单要同步隐藏或禁用，
// 编辑按钮改为「查看」。这里逐页检查模板，防止新增的手机端操作区或新页面漏掉只读判断。
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

function read(name) {
  return readFileSync(fileURLToPath(new URL(`../src/views/${name}.vue`, import.meta.url)), 'utf8')
}

// tags 取出模板里所有指定标签的开始标签
function tags(src, tag) {
  const tpl = src.slice(0, src.indexOf('<script'))
  return tpl.match(new RegExp(`<${tag}\\b[^>]*>`, 'gs')) ?? []
}

// fnBody 取出 function name(...) { ... } 的函数体（按缩进找到收尾的右大括号）
function fnBody(src, name) {
  const start = src.indexOf(`function ${name}(`)
  assert.ok(start >= 0, `缺少 ${name}()`)
  const end = src.indexOf('\n}\n', start)
  return src.slice(start, end)
}

// 每页的写操作处理函数：点击后会发出写请求或打开新建/复制编辑框
const writeHandlers = {
  SSL: ['renew', 'deployNow', 'remove', 'openSettings'],
  DDNS: ['sync', 'remove', 'openRecordSort', 'openSettings'],
  Notify: ['test', 'removeChannel', 'removeRule', 'openSettings', 'clearPending'],
  WAF: ['remove'],
  Cron: ['runNow', 'remove'],
  Rclone: ['restart', 'remove', 'saveSettings'],
  FileBrowser: ['restart', 'remove', 'saveSettings'],
  Storage: ['remove'],
}

test('写操作按钮都带只读判断', () => {
  for (const [name, handlers] of Object.entries(writeHandlers)) {
    const src = read(name)
    for (const tag of [...tags(src, 'el-button'), ...tags(src, 'el-popconfirm')]) {
      const click = tag.match(/@(?:click|confirm)="([^"]*)"/)?.[1] ?? ''
      const handler = click.match(/^(\w+)\(/)?.[1]
      // 打开复制编辑框（第二个参数为 true）或新建编辑框（无参数）同样是写操作
      const isCopy = /^open\w*\([^)]*,\s*true\)$/.test(click)
      const isCreate = /^open(Editor|Channel|Rule)\(\)$/.test(click)
      if ((handler && handlers.includes(handler)) || isCopy || isCreate) {
        // 弹窗里的按钮受 el-form :disabled 控制，这里只检查列表与页头上的按钮
        if (/\bdisabled\b(?!=)/.test(tag) || /:disabled="!readonly/.test(tag)) {
          continue
        }
        assert.match(tag, /v-(?:else-)?if="!readonly\b/, `${name}: ${click} 缺少只读判断`)
      }
    }
  }
})

test('启用开关只读时禁用，编辑按钮只读时显示为查看', () => {
  for (const name of ['SSL', 'DDNS', 'Notify', 'WAF', 'Cron', 'Rclone', 'FileBrowser', 'Storage']) {
    const src = read(name)
    for (const tag of tags(src, 'el-switch').filter((x) => x.includes(':model-value=') && x.includes('@change='))) {
      assert.match(tag, /:disabled="readonly"/, `${name}: 启用开关未在只读时禁用`)
    }
    assert.match(src, /import \{ isReadonly as readonly[^}]*\} from '\.\.\/nav'/, `${name} 未引用只读判断`)
    assert.match(src, /const editText = computed\(\(\) => \(readonly\.value \? t\('viewState\.view'\) : t\('common\.edit'\)\)\)/, `${name} 缺少 editText`)
    // 列表里打开已有条目的按钮（openXxx(item)）都用查看图标与文案
    for (const tag of tags(src, 'el-button').filter((x) => /@click="open(Editor|Channel|Rule)\(\w+\)"/.test(x))) {
      assert.match(tag, /:icon="readonly \? Eye : Pencil"/, `${name}: 编辑按钮未在只读时改为查看图标`)
    }
    assert.doesNotMatch(src, /@click="open(Editor|Channel|Rule)\(\w+\)">\{\{ t\('common\.edit'\) \}\}/, `${name}: 编辑按钮文案未用 editText`)
  }
})

test('Notify/WAF 编辑弹窗只读时禁用表单并使用 EditFooter，日志只读时不可清空', () => {
  for (const name of ['Notify', 'WAF', 'Cron', 'Rclone', 'FileBrowser', 'Storage']) {
    const src = read(name)
    assert.match(src, /<EditFooter\b/, `${name} 未使用 EditFooter`)
    for (const tag of tags(src, 'el-form').filter((x) => x.includes(':model='))) {
      assert.match(tag, /:disabled="readonly"/, `${name}: 编辑表单未在只读时禁用`)
    }
    // 没有日志卡片的页面（如存储挂载）不检查
    if (src.includes('<LogCard')) {
      assert.match(src, /<LogCard [^>]*:clearable="!readonly"/, `${name}: 日志清空未按只读控制`)
    }
  }
})

test('手机端「更多」菜单只读时只保留下载类与日志，空菜单不渲染', () => {
  const ssl = read('SSL')
  const sslMore = fnBody(ssl, 'moreItems')
  assert.match(sslMore, /if \(!readonly\.value && c\.info && enabledDeploys\(c\)\.length\)/, 'SSL: 立即部署未按只读隐藏')
  // 只读时在下载项之后直接返回，复制、删除不进入菜单
  const ro = sslMore.indexOf('if (readonly.value) {')
  assert.ok(ro > sslMore.indexOf("key: 'dl-issuer'"), 'SSL: 只读返回应位于下载项之后')
  assert.ok(ro < sslMore.indexOf("key: 'dup'") && ro < sslMore.indexOf("key: 'del'"), 'SSL: 复制、删除应位于只读返回之后')

  const ddnsMore = fnBody(read('DDNS'), 'moreItems')
  // 只读账号可以查看日志：只读时菜单只保留「日志」一项，其余写操作不进入菜单
  assert.match(ddnsMore, /^function moreItems\(tk: TaskView\): MoreItem\[\] \{\n\s+const logs = logAction\([^\n]*\)\n\s+if \(readonly\.value\) \{\n\s+return \[logs\]\n\s+\}/, 'DDNS: 只读时应只保留日志')

  const wafMore = fnBody(read('WAF'), 'moreItems')
  assert.match(wafMore, /^function moreItems\(w: InstanceView\): MoreItem\[\] \{\n\s+const logs = logAction\([^\n]*\)\n\s+if \(readonly\.value\) \{\n\s+return \[logs\]\n\s+\}/, 'WAF: 只读时应只保留日志')

  // 页头的「更多」菜单（带 header 属性）收纳页头次要操作，不算卡片菜单；其中的写操作同样要按只读隐藏
  const ddnsSrc = read('DDNS')
  const headStart = ddnsSrc.indexOf('const headerMore = computed')
  assert.ok(headStart >= 0, 'DDNS: 缺少页头菜单 headerMore')
  const ddnsHead = ddnsSrc.slice(headStart, ddnsSrc.indexOf('\n})\n', headStart))
  assert.match(ddnsHead, /if \(!readonly\.value\) \{\n\s+items\.push\(\{ key: 'settings'/, 'DDNS: 页头菜单的全局设置未按只读隐藏')
  for (const name of ['SSL', 'DDNS', 'WAF']) {
    const tag = tags(read(name), 'MoreActions').filter((x) => !/\sheader[\s>]/.test(x))
    assert.equal(tag.length, 1, `${name}: 应只有一个手机端「更多」菜单`)
    assert.match(tag[0], /v-if="moreItems\(\w+\)\.length"/, `${name}: 空菜单仍会渲染`)
  }
})

// RowActions 页面的行内操作由脚本里的函数生成，模板扫描覆盖不到，这里检查生成函数与开关、表单
test('RowActions 页面：操作函数只读时只返回查看，启用开关与编辑表单只读时禁用', async () => {
  const { readdirSync } = await import('node:fs')
  const dir = new URL('../src/views/', import.meta.url)
  const pages = readdirSync(dir).filter((f) => f.endsWith('.vue')).map((f) => f.slice(0, -4)).filter((n) => /<RowActions\b/.test(read(n)))
  assert.ok(pages.length >= 5, '应扫描到使用 RowActions 的页面')
  for (const name of pages) {
    const src = read(name)
    const ro = /useInstanceActions/.test(src) ? 'isReadonly' : 'readonly'
    // 每个返回 RowAction[] 的函数（只构造「查看」项的辅助函数除外）都要先判断只读
    const fns = [...src.matchAll(/function (\w+)\([^)]*\): RowAction\[\] \{/g)].map((m) => m[1]).filter((n) => n !== 'viewAction')
    for (const fn of fns) {
      assert.match(fnBody(src, fn), new RegExp(`if \\(${ro}\\.value\\) \\{\\n\\s+return `), `${name}: ${fn}() 缺少只读判断`)
    }
    assert.ok(fns.length || /useInstanceActions/.test(src), `${name}: 未找到生成行内操作的函数`)
    for (const tag of tags(src, 'el-switch').filter((x) => x.includes(':model-value=') && x.includes('@change='))) {
      assert.match(tag, new RegExp(`:disabled="${ro}\\b`), `${name}: 启用开关未在只读时禁用`)
    }
    for (const tag of tags(src, 'el-form').filter((x) => /:model="editing\w*"/.test(x))) {
      assert.match(tag, new RegExp(`:disabled="${ro}"`), `${name}: 编辑表单未在只读时禁用`)
    }
  }
  // 托管实例共用的操作：只读时只返回查看
  const inst = readFileSync(fileURLToPath(new URL('../src/composables/useInstanceActions.ts', import.meta.url)), 'utf8')
  assert.match(inst, /if \(isReadonly\.value\) \{\n\s+return \[\{ key: 'view'/, 'useInstanceActions 只读时应只返回查看与日志')
})

// Docker 页：只读账号可看列表、概览与容器日志；exec、容器文件、Compose 配置与所有写动作隐藏
test('Docker：各标签页的写操作按只读隐藏，详情不显示终端与文件', () => {
  const dock = (name) => readFileSync(fileURLToPath(new URL(`../src/views/docker/${name}.vue`, import.meta.url)), 'utf8')
  const guarded = {
    ContainersTab: ['checkAll'],
    ComposeTab: ['restartProject(p)', "simple(p, 'start')"],
    ImagesTab: ['buildVisible = true', 'pruneDangling', 'openTag(img)'],
    NetworksTab: ['prune', 'openConnect(n)', 'remove(n)', 'disconnect(n, c)'],
    VolumesTab: ['openImport()', 'prune', 'openImport(v.name)', 'openDelete(v)'],
  }
  for (const [name, handlers] of Object.entries(guarded)) {
    const src = dock(name)
    assert.match(src, /import \{ isReadonly as readonly \} from '\.\.\/\.\.\/nav'/, `${name} 未引用只读判断`)
    for (const h of handlers) {
      const tag = tags(src, 'el-button').find((x) => x.includes(`@click="${h}`))
      assert.ok(tag, `${name}: 找不到 ${h} 按钮`)
      assert.match(tag, /v-if="!readonly\b/, `${name}: ${h} 缺少只读判断`)
    }
  }
  // 「更多」菜单整体按只读隐藏
  for (const name of ['ComposeTab', 'ImagesTab']) {
    for (const tag of tags(dock(name), 'el-dropdown').filter((x) => x.startsWith('<el-dropdown '))) {
      assert.match(tag, /v-if="!readonly\b/, `${name}: 更多菜单缺少只读判断`)
    }
  }
  assert.match(dock('ComposeTab'), /<NameLink v-if="!readonly"/, 'Compose 名称在只读时不应打开配置')
  const detail = dock('ContainerDetail')
  assert.match(detail, /<el-tab-pane v-if="avail\.showTerm"/)
  assert.match(detail, /<el-tab-pane v-if="avail\.showFiles"/)
  assert.match(dock('ContainerCard'), /<el-checkbox v-if="!readonly && selectable !== false"/)
  // 批量操作条与手机「更多」里的写入口按只读隐藏；页头「新建」只读时不显示
  const ct = dock('ContainersTab')
  assert.match(ct, /<template v-if="!readonly" #actions><el-button type="primary" :icon="Plus" @click="openForm\(\)">/, '空列表的新建入口缺少只读判断')
  assert.match(ct, /<div v-if="!readonly && \(selected\.length \|\| batchMode\)" class="sel-bar"/)
  assert.match(ct, /if \(!readonly\.value && !engineFirstDown\.value\) \{\n\s+items\.push\(\{ key: 'check'/)
  assert.match(ct, /if \(!readonly\.value\) \{\n\s+items\.push\(\{ key: 'batch'/)
  const page = readFileSync(fileURLToPath(new URL('../src/views/Docker.vue', import.meta.url)), 'utf8')
  assert.match(page, /if \(!key \|\| readonly\.value \|\|/)
  assert.match(dock('SettingsPanel'), /<el-form [^>]*:disabled="readonly"/)
})

// 组件的布尔 disabled 缺省为 false 并显式传给 el-button，会盖过外层 el-form 的禁用状态，因此组件内部要自行判断只读
test('Webhook / 脚本测试按钮只读时禁用', () => {
  const src = readFileSync(new URL('../src/components/HookTestButton.vue', import.meta.url), 'utf8')
  assert.match(src, /const off = computed\(\(\) => props\.disabled \|\| isReadonly\.value\)/)
  assert.match(src, /<el-button[^>]*:disabled="off"[^>]*data-testid="hook-test-btn"/)
})

// 编辑框里的按钮自带 :disabled 时同样会盖过只读表单，需显式带上只读判断
test('入侵防护规则的测试按钮只读时禁用', () => {
  const tag = tags(read('Guard'), 'el-button').find((x) => x.includes('@click="runTest"'))
  assert.match(tag ?? '', /:disabled="readonly \|\| /)
})

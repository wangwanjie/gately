// Web 终端编辑器的未保存保护：连接编辑与 SFTP 文件编辑（静态接入检查 + 纯函数单测）：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { connAdvancedDiffs } from '../src/components/terminal/connForm.ts'

function read(rel) {
  return readFileSync(fileURLToPath(new URL(`../src/${rel}`, import.meta.url)), 'utf8')
}

function base(over = {}) {
  return {
    type: 'ssh',
    ssh: { workDir: '', timeout: 15, keepAlive: 60, proxy: { enabled: false } },
    telnet: { timeout: 15, proxy: { enabled: false } },
    local: { workDir: '' },
    envRows: [],
    quickText: '',
    ...over,
  }
}

test('连接编辑：before-close 与取消按钮走同一个 guard，不再直接关闭', () => {
  const src = read('components/terminal/ConnectionEditor.vue')
  assert.match(src, /const guard = useEditGuard\(\{\s*visible,/)
  assert.match(src, /<el-dialog[^>]*:before-close="guard\.beforeClose"/s)
  assert.match(src, /@click="guard\.close\(\)">\{\{ t\('common\.cancel'\) \}\}/)
  assert.doesNotMatch(src, /\$emit\('update:modelValue', false\)/, '取消按钮不能绕过保护直接关闭')
  // 填表在渲染前完成，保护的快照晚于填表；保护范围包含环境变量行与快速访问目录原文
  assert.match(src, /value: \(\) => \(\{ form, env: envRows\.value, quick: quickText\.value \}\)/)
  assert.doesNotMatch(src, /flush: 'sync'/, '同步填表会读到父组件尚未更新的 conn')
})

test('连接编辑：常用字段在前，高级字段收进 AdvancedToggle', () => {
  const src = read('components/terminal/ConnectionEditor.vue')
  const tpl = src.slice(0, src.indexOf('<script'))
  const toggle = tpl.indexOf('<AdvancedToggle')
  assert.ok(toggle > 0)
  for (const key of ['termConn.editor.host', 'termConn.editor.username', 'termConn.editor.authType', 'termConn.editor.remark']) {
    assert.ok(tpl.indexOf(key) < toggle, `${key} 应在高级设置之前`)
  }
  for (const key of ['termConn.editor.workDir', 'termConn.editor.keepAlive', 'termConn.editor.quickDirs', '<ProxyForm']) {
    assert.ok(tpl.indexOf(key) > toggle, `${key} 应收进高级设置`)
  }
  // 保留测试连接入口
  assert.match(tpl, /termConn\.editor\.testConnection/)
})

test('高级字段改动计数：默认值为 0，按连接类型分别统计', () => {
  assert.deepEqual(connAdvancedDiffs(base()).filter(Boolean).length, 0)
  assert.equal(connAdvancedDiffs(base({ ssh: { workDir: ' /srv ', timeout: 30, keepAlive: 0, proxy: { enabled: true } } })).filter(Boolean).length, 4)
  assert.equal(connAdvancedDiffs(base({ quickText: '\n  \n' })).filter(Boolean).length, 0, '只有空行不算改动')
  assert.equal(connAdvancedDiffs(base({ quickText: '/etc' })).filter(Boolean).length, 1)
  // Telnet 不统计快速访问目录（Telnet 没有文件管理）
  assert.equal(connAdvancedDiffs(base({ type: 'telnet', quickText: '/etc' })).filter(Boolean).length, 0)
  assert.equal(connAdvancedDiffs(base({ type: 'telnet', telnet: { timeout: 5, proxy: { enabled: true } } })).filter(Boolean).length, 2)
  // 本机：只计入填写了变量名的环境变量行
  assert.equal(connAdvancedDiffs(base({ type: 'local', envRows: [{ k: ' ', v: 'x' }] })).filter(Boolean).length, 0)
  assert.equal(connAdvancedDiffs(base({ type: 'local', envRows: [{ k: 'LANG', v: '' }], local: { workDir: '/tmp' } })).filter(Boolean).length, 2)
})

test('SFTP 编辑：迟到的读取与保存结果不覆盖后打开的文件，失败保留光标', () => {
  const src = read('components/terminal/SftpEditor.vue')
  assert.match(src, /const gen = \+\+loadGen/)
  assert.match(src, /if \(gen !== loadGen\) \{\s*return\s*\}/)
  // 保存成功只在仍是同一次打开时更新基线
  assert.match(src, /if \(gen === loadGen\) \{\s*original\.value = content/)
  assert.match(src, /setSelectionRange\(caret\.start, caret\.end\)/)
  // 路由离开与刷新也受保护；放弃确认默认聚焦「继续编辑」
  assert.match(src, /useLeaveGuard\(\(\) => dirty\.value\)/)
  assert.match(src, /askKeepEditing\(/)
  assert.match(read('components/terminal/confirmKeep.ts'), /autofocus: false/)
})

test('SFTP 面板：关闭抽屉前先处理打开中文件的未保存修改', () => {
  const src = read('components/terminal/SftpPanel.vue')
  assert.match(src, /:before-close="beforeClose"/)
  assert.match(src, /editorRef\.value\.confirmClose\(\)/)
  assert.match(src, /@click="requestClose"/)
})

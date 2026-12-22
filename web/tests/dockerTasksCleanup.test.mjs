// 任务入口与资源清理：任务状态（停止请求、已取消、部分完成）、入口计数、卷清理名单复核与结果：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { retryableIds, taskCounts, taskState } from '../src/views/docker/taskView.ts'
import { danglingEstimate, isAnonymousVolume, recheckVolumes, summarizeCleanup, unusedFromVolumes, unusedNetworkEstimate } from '../src/views/docker/cleanupPlan.ts'

test('任务状态：停止请求已发出、已取消、部分完成、失败与完成', () => {
  assert.equal(taskState({ id: '1', status: 'running' }), 'running')
  assert.equal(taskState({ id: '1', status: 'running', cancelling: true }), 'stopping')
  assert.equal(taskState({ id: '1', status: 'cancelled' }), 'cancelled')
  assert.equal(taskState({ id: '1', status: 'cancelled', items: [{ id: 'a', state: 'done' }, { id: 'b', state: 'pending' }] }), 'partial')
  assert.equal(taskState({ id: '1', status: 'error' }), 'failed')
  assert.equal(taskState({ id: '1', status: 'done', items: [{ id: 'a', state: 'done' }, { id: 'b', state: 'failed' }] }), 'partial')
  assert.equal(taskState({ id: '1', status: 'done' }), 'done')
})

test('重试只针对批量升级的失败与跳过项；入口计数不重复计已看过的失败', () => {
  const t1 = { id: 't1', kind: 'upgrade', status: 'done', items: [{ id: 'a', state: 'done' }, { id: 'b', state: 'failed' }, { id: 'c', state: 'skipped' }] }
  assert.deepEqual(retryableIds(t1), ['b', 'c'])
  assert.deepEqual(retryableIds({ ...t1, kind: 'pull' }), [])
  const list = [t1, { id: 't2', status: 'running' }, { id: 't3', status: 'error' }, { id: 't4', status: 'done' }]
  assert.deepEqual(taskCounts(list, new Set()), { running: 1, failed: 2 })
  assert.deepEqual(taskCounts(list, new Set(['t1', 't3'])), { running: 1, failed: 0 })
})

const vol = (name, refCount = 0, size = 100) => ({ name, driver: 'local', mountpoint: '', created: '', size, refCount, usedBy: refCount ? [{ id: 'c', name: 'x' }] : [], labels: null })

test('卷清理名单：只列无引用的卷，匿名卷可识别', () => {
  const anon = 'a'.repeat(64)
  assert.deepEqual(unusedFromVolumes([vol('data', 1), vol('orphan'), vol(anon, 0, -1)]), [{ name: 'orphan', size: 100, anonymous: false }, { name: anon, size: -1, anonymous: true }])
  assert.equal(isAnonymousVolume('my-data'), false)
})

test('执行前复核：确认期间新增引用或已删除的卷跳过，只删除仍无引用的确认项', () => {
  const r = recheckVolumes(['a', 'b', 'c'], [vol('a'), vol('b', 1)])
  assert.deepEqual(r.keep, ['a'])
  assert.deepEqual(r.skipped, [{ name: 'b', reason: 'inUse' }, { name: 'c', reason: 'gone' }])
})

test('清理结果：按清理前大小估算释放量，大小未知时标明估算口径', () => {
  const res = summarizeCleanup(['a', 'b'], [{ name: 'c', error: 'in use' }], [{ name: 'd', reason: 'inUse' }], new Map([['a', 100], ['b', -1]]))
  assert.equal(res.freed, 100)
  assert.equal(res.estimated, true)
  assert.equal(res.failed.length, 1)
  assert.equal(res.skipped.length, 1)
  assert.equal(summarizeCleanup([], [], [], new Map()).freed, 0)
})

test('全局清理的估算：悬空且未被使用的镜像、无容器的自定义网络（内置网络受保护）', () => {
  assert.deepEqual(danglingEstimate([{ dangling: true, size: 10, containers: 0 }, { dangling: true, size: 5, containers: 1 }, { dangling: false, size: 7, containers: 0 }]), { count: 1, size: 10 })
  assert.equal(unusedNetworkEstimate([{ builtin: true, containers: [] }, { builtin: false, containers: null }, { builtin: false, containers: [{}] }]), 1)
})

test('接线：卷清理改为逐项勾选；全局清理写明范围；任务入口与重试遵守只读', () => {
  const read = (n) => readFileSync(fileURLToPath(new URL(`../src/views/${n}`, import.meta.url)), 'utf8')
  const vols = read('docker/VolumesTab.vue')
  assert.doesNotMatch(vols, /target: 'volumes'/, '卷清理不应再走全局 prune')
  assert.match(vols, /<UnusedVolumesDialog v-model="unusedVisible" :volumes="unused"/)
  assert.match(read('docker/UnusedVolumesDialog.vue'), /const r = recheckVolumes\(names, fresh\)/)
  assert.match(read('docker/ImagesTab.vue'), /dockerUx\.cleanup\.globalImages/)
  assert.match(read('docker/NetworksTab.vue'), /dockerUx\.cleanup\.globalNetworks/)
  assert.match(read('docker/SystemTab.vue'), /dockerUx\.cleanup\.globalScope/)
  const hist = read('docker/TaskHistory.vue')
  assert.match(hist, /<el-button v-if="!readonly && retryableIds\(task\)\.length"/)
  assert.match(hist, /<template v-if="task\.status === 'running' && !readonly">/)
  assert.match(hist, /<el-button v-if="!readonly" size="small" :icon="Trash2" @click="clear">/)
  assert.match(read('Docker.vue'), /<TaskEntry ref="taskEntry" @retry="retryTask" \/>/)
  // 同一任务只展开一个面板
  assert.match(hist, /for \(const k of Object\.keys\(open\)\) \{\n\s+open\[k\] = false/)
})

// 容器日志查看：五态、匹配计数、上下文窗口与旧响应丢弃：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { contextIndexes, contextRows, createLatest, filterLog, logPhase, shownText, splitLines } from '../src/procLogState.ts'

const SAMPLE = 'INFO started\nERROR timeout\nINFO retry\n'

test('三行样本：nomatch 为零匹配，timeout 命中 1 行；关键词不区分大小写并去掉首尾空格', () => {
  assert.equal(filterLog(SAMPLE, 'nomatch').hits.length, 0)
  const f = filterLog(SAMPLE, ' TimeOut ')
  assert.deepEqual(f.hits, [1])
  assert.equal(f.total, 3)
  assert.equal(shownText(f), 'ERROR timeout')
  assert.equal(filterLog(SAMPLE, '').hits.length, 3)
  assert.deepEqual(splitLines('a\r\nb\n\n'), ['a', 'b'])
})

test('五态：首次加载、读取失败、暂无输出、筛选无匹配、已有数据；失败但有旧结果仍显示旧数据', () => {
  const p = (o) => logPhase({ loaded: false, error: '', total: 0, matched: 0, filtering: false, ...o })
  assert.equal(p({}), 'loading')
  assert.equal(p({ error: '500' }), 'error')
  assert.equal(p({ loaded: true }), 'empty')
  assert.equal(p({ loaded: true, total: 3, matched: 0, filtering: true }), 'nomatch')
  assert.equal(p({ loaded: true, total: 3, matched: 1, filtering: true }), 'data')
  assert.equal(p({ loaded: true, error: 'timeout', total: 3, matched: 3 }), 'data')
})

test('上下文：命中行前后各 2 行，相邻窗口合并，窗口之间标出省略行数', () => {
  const raw = Array.from({ length: 20 }, (_, i) => (i === 3 || i === 5 || i === 15 ? `hit ${i}` : `line ${i}`)).join('\n')
  const rows = contextRows(filterLog(raw, 'hit'), 2)
  assert.deepEqual(rows.filter((r) => !r.gap).map((r) => r.index), [1, 2, 3, 4, 5, 6, 7, 13, 14, 15, 16, 17])
  assert.deepEqual(rows.filter((r) => r.gap).map((r) => r.gap), [5])
  assert.deepEqual(rows.filter((r) => r.hit).map((r) => r.index), [3, 5, 15])
  assert.deepEqual(contextRows(filterLog(raw, 'zzz')), [])
})

test('5000 行筛选在可接受时间内完成', () => {
  const raw = Array.from({ length: 5000 }, (_, i) => `2026-12-22T10:00:${i} ${i % 50 ? 'INFO ok' : 'ERROR boom'}`).join('\n')
  const t0 = performance.now()
  const f = filterLog(raw, 'error')
  contextRows(f, 2)
  assert.equal(f.hits.length, 100)
  assert.ok(performance.now() - t0 < 200)
})

test('只采用最后一次请求：切换参数后旧响应被丢弃', () => {
  const l = createLatest()
  const a = l.next()
  const b = l.next()
  assert.equal(l.isLatest(a), false)
  assert.equal(l.isLatest(b), true)
})

test('按下标的上下文与按文本的结果一致', () => {
  assert.deepEqual(contextIndexes([3, 5, 15], 20, 2).filter((r) => !r.gap).map((r) => r.index), [1, 2, 3, 4, 5, 6, 7, 13, 14, 15, 16, 17])
  assert.deepEqual(contextIndexes([3, 5, 15], 20, 2).filter((r) => r.gap).map((r) => r.gap), [5])
  assert.deepEqual(contextIndexes([0], 1, 2), [{ index: 0, hit: true }])
  assert.deepEqual(contextIndexes([], 10, 2), [])
})

test('容器与 Compose 日志共用 ProcessLogView：纯文本渲染、五态、只采用最新响应、暂停跟随', () => {
  const read = (rel) => readFileSync(fileURLToPath(new URL(`../src/${rel}`, import.meta.url)), 'utf8')
  const view = read('components/ProcessLogView.vue')
  assert.doesNotMatch(view, /v-html/)
  assert.match(view, /if \(!latest\.isLatest\(n\)\) \{\n\s+return\n\s+\}/)
  assert.match(view, /phase === 'nomatch'/)
  assert.match(view, /fromPoll && loaded\.value && \(!atBottom \|\| selection\.value\)/)
  assert.match(view, /data-testid="log-filter"/)
  assert.match(read('views/docker/ContainerLogs.vue'), /<ProcessLogView /)
  assert.match(read('views/docker/ComposeTab.vue'), /<ProcessLogView /)
})

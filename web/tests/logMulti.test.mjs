// 跨模块查看与异常概览的纯逻辑单元测试
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { advanceHeads, cursorParam, entryKey, keyPhrase, trimHead, withDisplaySeq } from '../src/logMulti.ts'

const e = (module, seq, t = '2026-12-22T06:00:00.000Z') => ({ module, seq, time: t, level: 'info', message: `${module}-${seq}` })

test('游标：按模块排序拼接，只增不减并合并水位', () => {
  assert.equal(cursorParam({ waf: 3, system: 10 }), 'system:10,waf:3')
  assert.equal(cursorParam({}), '')
  const h = advanceHeads({ waf: 5 }, [e('waf', 4), e('waf', 7), e('ddns', 2)], { system: 9, waf: 6 })
  assert.deepEqual(h, { waf: 7, ddns: 2, system: 9 })
})

test('显示序号：不同模块同序号分开，按跨模块标识去重，追加递增、向前加载递减', () => {
  const seen = new Set()
  const a = withDisplaySeq([e('waf', 1), e('ddns', 1)], seen, 1, 1)
  assert.deepEqual(a.rows.map((r) => [r.module, r.origSeq, r.seq]), [['waf', 1, 1], ['ddns', 1, 2]])
  assert.equal(a.end, 3)
  const dup = withDisplaySeq([e('waf', 1), e('waf', 2)], seen, a.end, 1)
  assert.deepEqual(dup.rows.map((r) => r.origSeq), [2], '重复的不再出现')
  const older = withDisplaySeq([e('system', 7), e('system', 8)], seen, 0, -1)
  assert.deepEqual(older.rows.map((r) => [r.origSeq, r.seq]), [[7, -1], [8, 0]], '更早的一页保持时间顺序，显示序号小于已有的')
  assert.equal(entryKey({ module: 'a', seq: 1 }), 'a:1')
})

test('keyPhrase 取归一化消息里最长的固定片段', () => {
  assert.equal(keyPhrase('dial tcp <ip>: connect: connection refused'), 'connect: connection refused')
  assert.equal(keyPhrase('#'), '')
  assert.equal(keyPhrase('say "hi" to # friends now'), 'friends now')
  // 带引号的消息（Go 的 %q）取不含引号的最长片段，回填后仍是原消息的子串
  assert.equal(keyPhrase('open "config.yaml" failed: permission denied for user'), 'failed: permission denied for user')
})

test('trimHead 裁掉头部时从 seen 删除被裁行，往前翻页能重新取回', () => {
  const seen = new Set()
  const list = [1, 2, 3, 4].map((seq) => ({ module: 'a', seq, time: '', level: 'info', msg: String(seq) }))
  const shown = withDisplaySeq(list, seen, 1, 1).rows
  const r = trimHead(shown, 2, seen)
  assert.equal(r.trimmed, true)
  assert.deepEqual(r.rows.map((x) => x.origSeq), [3, 4])
  assert.deepEqual([...seen].sort(), ['a:3', 'a:4'])
  // 按当前第一条往前翻页取回被裁的 1、2，不会被当作已显示过滤掉
  const back = withDisplaySeq(list.slice(0, 2), seen, 0, -1)
  assert.equal(back.rows.length, 2)
  // 未超出上限时原样返回
  assert.deepEqual(trimHead(r.rows, 5, seen), { rows: r.rows, trimmed: false })
})

test('跨模块查看裁过头部后翻页游标一律改为从当前第一条往前', async () => {
  const { readFileSync } = await import('node:fs')
  const src = readFileSync(new URL('../src/components/LogMultiViewer.vue', import.meta.url), 'utf8')
  assert.match(src, /const r = trimHead\(rows\.value\.concat\(fresh\), MAX, seen\)/)
  assert.match(src, /if \(r\.trimmed\) \{\s*next\.value = 'trimmed'\s*\}/)
  assert.doesNotMatch(src, /next\.value \|\| 'trimmed'/)
})

test('跨模块查看首屏失败后可重试，过期轮询的失败不标记更新失败', async () => {
  const { readFileSync } = await import('node:fs')
  const src = readFileSync(new URL('../src/components/LogMultiViewer.vue', import.meta.url), 'utf8')
  assert.match(src, /v-if="loaded && error"[^>]*@click="reload"/)
  assert.match(src, /catch \(e\) \{\s*\/\/[^\n]*\n\s*if \(my !== gen\) \{\s*return\s*\}\s*failing\.value = true/)
})

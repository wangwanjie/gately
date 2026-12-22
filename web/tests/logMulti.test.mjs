// 跨模块查看与异常概览的纯逻辑单元测试
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { advanceHeads, cursorParam, entryKey, keyPhrase, withDisplaySeq } from '../src/logMulti.ts'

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
  assert.equal(keyPhrase('say "hi" to # friends now'), 'say  hi  to')
})

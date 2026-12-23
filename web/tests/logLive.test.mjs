// 查看边界与实时状态的单元测试
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { appendUnique, boundaryParams, checkBoundary, emptyKind, hasOutageGap, liveStatus, makeBoundary, mergeBySeq, parseLogMeta, pruneBefore, pushPending } from '../src/logLive.ts'

const headers = (o) => ({ get: (k) => o[k] ?? null })

test('parseLogMeta 读取响应头，旧版本后端返回 null', () => {
  assert.equal(parseLogMeta(headers({})), null)
  const m = parseLogMeta(headers({ 'X-Log-Head': '12', 'X-Log-Oldest': '3', 'X-Log-Epoch': 'e1', 'X-Log-Time': '2026-12-22T06:00:00.000Z' }))
  assert.deepEqual(m, { head: 12, oldest: 3, epoch: 'e1', time: '2026-12-22T06:00:00.000Z' })
  assert.equal(parseLogMeta(headers({ 'X-Log-Head': 'x' })), null)
})

test('边界：水位为 0 仍成立；进程标识变化或序号回退时改按时间', () => {
  const b = makeBoundary({ head: 0, oldest: 1, epoch: 'e1', time: 'T0' })
  assert.deepEqual(boundaryParams(b), { after: 0 })
  assert.equal(checkBoundary(b, { head: 5, oldest: 1, epoch: 'e1', time: 'T1' }), b)
  const b2 = makeBoundary({ head: 100, oldest: 1, epoch: 'e1', time: 'T0' })
  const restarted = checkBoundary(b2, { head: 120, oldest: 1, epoch: 'e2', time: 'T1' })
  assert.equal(restarted.reset, true)
  assert.deepEqual(boundaryParams(restarted), { afterTime: 'T0' })
  const rolled = checkBoundary(b2, { head: 50, oldest: 1, epoch: 'e1', time: 'T1' })
  assert.equal(rolled.reset, true)
  // 已失效的边界不再变化；没有元数据时保持
  assert.equal(checkBoundary(restarted, { head: 1, oldest: 1, epoch: 'e3', time: '' }), restarted)
  assert.equal(checkBoundary(b2, null), b2)
  assert.deepEqual(boundaryParams(null), {})
})

test('hasOutageGap 识别被挤出内存的缺口', () => {
  assert.equal(hasOutageGap(10, { head: 500, oldest: 11, epoch: '', time: '' }), false)
  assert.equal(hasOutageGap(10, { head: 500, oldest: 300, epoch: '', time: '' }), true)
  assert.equal(hasOutageGap(0, { head: 500, oldest: 300, epoch: '', time: '' }), false)
  assert.equal(hasOutageGap(10, null), false)
})

test('appendUnique 去重并按上限裁剪', () => {
  const a = [{ seq: 1 }, { seq: 2 }]
  const r = appendUnique(a, [{ seq: 2 }, { seq: 3 }, { seq: 4 }], 3)
  assert.deepEqual(r.list.map((e) => e.seq), [2, 3, 4])
  assert.equal(r.trimmed, true)
  const same = appendUnique(a, [{ seq: 1 }], 10)
  assert.equal(same.list, a, '全部重复时返回原数组')
})

test('pushPending 有界缓存，溢出后不再累计', () => {
  let p = { items: [], overflow: false }
  p = pushPending(p, [{ seq: 1 }, { seq: 2 }], 3)
  assert.equal(p.items.length, 2)
  p = pushPending(p, [{ seq: 3 }, { seq: 4 }], 3)
  assert.deepEqual(p, { items: [], overflow: true })
  assert.equal(pushPending(p, [{ seq: 5 }], 3), p)
})

test('pruneBefore 移出过期记录', () => {
  const list = [{ time: '2026-12-22T05:00:00Z' }, { time: '2026-12-22T05:30:00Z' }, { time: '2026-12-22T06:00:00Z' }]
  assert.equal(pruneBefore(list, 0), list)
  assert.equal(pruneBefore(list, Date.parse('2026-12-22T05:20:00Z')).length, 2)
  assert.equal(pruneBefore(list, Date.parse('2026-12-22T07:00:00Z')).length, 0)
  assert.equal(pruneBefore(list, Date.parse('2026-12-22T04:00:00Z')), list)
})

test('liveStatus 与 emptyKind', () => {
  const base = { loaded: true, paused: false, away: false, pastRange: false, failing: false }
  assert.equal(liveStatus(base), 'live')
  assert.equal(liveStatus({ ...base, away: true }), 'browsing')
  assert.equal(liveStatus({ ...base, paused: true }), 'paused')
  assert.equal(liveStatus({ ...base, pastRange: true, paused: true }), 'history')
  assert.equal(liveStatus({ ...base, failing: true, paused: true }), 'error')
  assert.equal(liveStatus({ ...base, loaded: false }), 'loading')
  assert.equal(emptyKind({ loaded: false, status: 403, error: 'x', filtered: false, boundary: false }), 'forbidden')
  assert.equal(emptyKind({ loaded: false, error: 'net', filtered: false, boundary: false }), 'error')
  assert.equal(emptyKind({ loaded: false, filtered: false, boundary: false }), 'loading')
  assert.equal(emptyKind({ loaded: true, filtered: true, boundary: true }), 'boundary')
  assert.equal(emptyKind({ loaded: true, filtered: true, boundary: false }), 'noMatch')
  assert.equal(emptyKind({ loaded: true, filtered: false, boundary: false }), 'empty')
})

test('appendUnique 同一批里的重复记录只保留一条', () => {
  const r = appendUnique([{ seq: 4 }], [{ seq: 5 }, { seq: 6 }, { seq: 5 }, { seq: 6 }], 100)
  assert.deepEqual(r.list.map((e) => e.seq), [4, 5, 6])
})

test('mergeBySeq 把早于已显示行的补取结果按序号插回（暂停溢出恢复与常规轮询并发）', () => {
  // 恢复补取期间常规轮询已接上 9、10，补取结果 6~9 晚到
  const r = mergeBySeq([{ seq: 2 }, { seq: 9 }, { seq: 10 }], [{ seq: 6 }, { seq: 7 }, { seq: 8 }, { seq: 9 }], 100)
  assert.deepEqual(r.list.map((e) => e.seq), [2, 6, 7, 8, 9, 10])
  assert.equal(r.trimmed, false)
  // 只多出重复项时返回原数组
  const a = [{ seq: 1 }]
  assert.equal(mergeBySeq(a, [{ seq: 1 }], 10).list, a)
  // 超出上限保留最新的
  assert.deepEqual(mergeBySeq([{ seq: 5 }], [{ seq: 1 }, { seq: 6 }], 2).list.map((e) => e.seq), [5, 6])
})

// 日志行显示转换与复制格式的单元测试
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { displayItems, extractJSON, highlightTerms, isLong, mergeKey, splitParts, rangeText, termsRegExp, toRows, formatTime, fullTime } from '../src/logRows.ts'
import { entriesText, entryJSON, entryLine, fieldText, groupText, orderedFields } from '../src/logCopy.ts'

const e = (seq, message, extra = {}) => ({ seq, time: `2026-12-22T06:00:${String(seq % 60).padStart(2, '0')}.123Z`, level: 'info', source: 'r', message, ...extra })

test('highlightTerms 与后端关键词解析一致', () => {
  assert.deepEqual(highlightTerms('GET "time out" -debug'), ['get', 'time out'])
  assert.deepEqual(highlightTerms('a\u3000b'), ['a', 'b'])
  assert.deepEqual(highlightTerms('-'), [])
  assert.deepEqual(splitParts('upstream TIMEOUT x', termsRegExp(['timeout'])).filter((p) => p.hit).map((p) => p.text), ['TIMEOUT'])
  assert.deepEqual(splitParts('x', null), [{ text: 'x', hit: false }])
})

test('长行、JSON 与堆栈识别', () => {
  assert.equal(isLong('a'.repeat(401)), true)
  assert.equal(isLong('a\nb\nc\nd\ne'), true)
  assert.equal(isLong('short'), false)
  assert.deepEqual(extractJSON('resp: {"a":1,"b":[2]} end'), { a: 1, b: [2] })
  assert.equal(extractJSON('no json {here'), undefined)
  const [r] = toRows([e(1, 'panic: boom\ngoroutine 1 [running]:\nmain.main()')], '')
  assert.equal(r.stack, true)
  const [j] = toRows([e(2, 'body={"x":1}')], '')
  assert.equal(j.json, true)
})

test('toRows 只为消息中没有出现的可筛选字段生成标签', () => {
  const [r] = toRows([e(1, '1.2.3.4 GET /x 502', { fields: { ip: '1.2.3.4', status: '502', site: 'nas', method: 'GET' } })], '')
  assert.deepEqual(r.extra.map((x) => x.key), ['site'])
})

test('mergeKey：字段不同（IP、路径、结果）的日志不合并', () => {
  assert.equal(mergeKey(e(1, 'm', { fields: { ip: '1' } })), mergeKey(e(2, 'm', { fields: { ip: '1' } })))
  assert.notEqual(mergeKey(e(1, 'm', { fields: { ip: '1' } })), mergeKey(e(2, 'm', { fields: { ip: '2' } })))
  assert.notEqual(mergeKey(e(1, 'm', { fields: { status: '200' } })), mergeKey(e(2, 'm', { fields: { status: '502' } })))
})

test('displayItems 合并相邻重复，插入分隔线与缺口，按日分隔', () => {
  const rows = toRows([e(1, 'a'), e(2, 'dup'), e(3, 'dup'), e(4, 'dup'), e(5, 'b'), e(6, 'c')], '')
  const items = displayItems(rows, { merge: true, markers: [{ id: 1, afterSeq: 4, label: 'T', time: '' }], gaps: [{ id: 2, after: 5, before: 6 }] })
  assert.deepEqual(items.map((i) => i.kind), ['row', 'group', 'marker', 'row', 'gap', 'row'])
  assert.equal(items[1].rows.length, 3)
  // 展开后逐行显示，末尾留一个收起入口
  const expanded = displayItems(rows, { merge: true, expanded: new Set([2]) })
  assert.deepEqual(expanded.map((i) => i.kind), ['row', 'row', 'row', 'row', 'group', 'row', 'row'])
  // 关闭合并
  assert.equal(displayItems(rows, { merge: false }).length, 6)
  // 跨天插入分隔行
  const days = toRows([{ ...e(1, 'x'), time: '2026-12-21T12:00:00' }, { ...e(2, 'y'), time: '2026-12-22T12:00:00' }], '')
  assert.deepEqual(displayItems(days, { merge: false, days: true }).map((i) => i.kind), ['row', 'day', 'row'])
  // 分隔线在全部日志之后
  assert.equal(displayItems(rows, { merge: false, markers: [{ id: 9, afterSeq: 99, label: '', time: '' }] }).at(-1).kind, 'marker')
})

// issue 234：日志全部在同一天时没有分隔行，行内时间必须自带日期
test('行内时间始终带日期，合并组同一天时结尾省略日期', () => {
  const at = (seq, time) => ({ ...e(seq, 'x'), time })
  const [a, b, c, bad] = toRows([at(1, '2026-12-24T22:20:48'), at(2, '2026-12-24T22:20:53'), at(3, '2026-12-25T00:00:01'), at(4, 'bad')], '')
  assert.equal(a.timeText, '2026-12-24 22:20:48')
  assert.deepEqual(displayItems([a, b], { merge: false, days: true }).map((i) => i.kind), ['row', 'row'])
  assert.equal(rangeText(a, b), '2026-12-24 22:20:48 – 22:20:53')
  assert.equal(rangeText(a, c), '2026-12-24 22:20:48 – 2026-12-25 00:00:01')
  assert.equal(bad.timeText, 'bad')
  assert.equal(rangeText(bad, bad), 'bad – bad')
  const [m, n] = toRows([at(1, '2026-12-24T22:20:48.007'), at(2, '2026-12-24T22:20:53.120')], '', { ms: true })
  assert.equal(rangeText(m, n), '2026-12-24 22:20:48.007 – 22:20:53.120')
})

test('formatTime 与 fullTime', () => {
  const iso = '2026-12-22T06:07:08.009Z'
  assert.match(formatTime(iso), /^\d\d:07:08$/)
  assert.match(formatTime(iso, { ms: true }), /^\d\d:07:08\.009$/)
  assert.match(fullTime(iso), /^2026-12-2\d \d\d:07:08\.009 [+-]\d\d:\d\d$/)
  assert.equal(formatTime('bad'), 'bad')
})

test('复制格式：完整记录、JSON、字段与整组', () => {
  const x = e(7, 'upstream timeout', { level: 'error', fields: { status: '502', ip: '203.0.113.5', path: '/a b' } })
  const line = entryLine(x)
  assert.match(line, /ERROR \[r\] upstream timeout ip=203\.0\.113\.5 status=502 path="\/a b"$/)
  assert.deepEqual(orderedFields(x.fields).map(([k]) => k), ['ip', 'status', 'path'])
  const j = JSON.parse(entryJSON(x, { module: 'web' }))
  assert.equal(j.module, 'web')
  assert.equal(j.fields.status, '502')
  assert.equal(j.seq, 7)
  assert.equal(fieldText(x, 'status'), '502')
  assert.equal(fieldText(x, 'message'), 'upstream timeout')
  assert.equal(fieldText(x, 'none'), '')
  assert.equal(entriesText([x, x]).split('\n').length, 2)
  assert.equal(groupText([x, x, x], false).split('\n').length, 1)
  assert.equal(groupText([x, x, x], true).split('\n').length, 3)
  // 日志内容按文本处理，不做任何 HTML 转义或解释
  assert.match(entryLine(e(8, '<script>alert(1)</script>')), /<script>alert\(1\)<\/script>/)
})

import { csvCell, entriesCSV, exportFileName } from '../src/logCopy.ts'

test('CSV 导出：公式注入防护、引号转义、BOM 与模块列；文件名含模块与时间', () => {
  assert.equal(csvCell('=1+1'), "'=1+1")
  assert.equal(csvCell('-cmd'), "'-cmd")
  assert.equal(csvCell('a,b'), '"a,b"')
  assert.equal(csvCell('say "hi"'), '"say ""hi"""')
  assert.equal(csvCell('line\nnext'), '"line\nnext"')
  const csv = entriesCSV([{ seq: 1, time: 'T', level: 'info', source: 's', message: '@evil', fields: { ip: '1.2.3.4', status: '502' } }], { module: 'Web' })
  assert.ok(csv.startsWith('\ufeffmodule,time,level,source,message,ip'))
  assert.match(csv, /\r\nWeb,T,info,s,'@evil,1\.2\.3\.4,,,502,/)
  assert.equal(exportFileName('webservice', 'txt', true, new Date(2026, 11, 22, 9, 5, 7)), 'gately-webservice-logs-20261222-090507-redacted.txt')
  assert.equal(exportFileName('../x', 'csv', false, new Date(2026, 0, 1, 0, 0, 0)), 'gately-x-logs-20260101-000000.csv')
})

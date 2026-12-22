// 网络唤醒编辑表单纯函数的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { WOL_DEFAULT_PORT, WOL_DEFAULT_REPEAT, wolAdvancedDiffs } from '../src/wolForm.ts'

test('默认值没有改动', () => {
  assert.deepEqual(wolAdvancedDiffs({ broadcastIps: [], port: WOL_DEFAULT_PORT, repeat: WOL_DEFAULT_REPEAT }), [false, false, false])
})

test('广播地址为 null（旧数据）视为未填', () => {
  assert.deepEqual(wolAdvancedDiffs({ broadcastIps: null, port: 9, repeat: 3 }), [false, false, false])
})

test('逐项识别改动', () => {
  assert.deepEqual(wolAdvancedDiffs({ broadcastIps: ['192.168.1.255'], port: 7, repeat: 1 }), [true, true, true])
})

test('默认值与新建表单一致', () => {
  const src = readFileSync(new URL('../src/views/WOL.vue', import.meta.url), 'utf8')
  assert.match(src, /port: 9,/)
  assert.match(src, /repeat: 3,/)
})

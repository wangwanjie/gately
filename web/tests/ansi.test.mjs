// ANSI 控制序列安全解析的单元测试
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { parseAnsi, stripAnsi } from '../src/ansi.ts'

test('只保留颜色与加粗，其余控制序列丢弃', () => {
  assert.deepEqual(parseAnsi('plain'), [{ text: 'plain', fg: '', bold: false }])
  assert.deepEqual(parseAnsi('\x1b[31mred\x1b[0m ok'), [
    { text: 'red', fg: 'ansi-red', bold: false },
    { text: ' ok', fg: '', bold: false },
  ])
  assert.deepEqual(parseAnsi('\x1b[1;92mBOLD\x1b[22m'), [{ text: 'BOLD', fg: 'ansi-bright-green', bold: true }])
  // 光标移动、清屏、OSC 标题、256 色都不产生样式
  assert.deepEqual(parseAnsi('\x1b[2J\x1b[H\x1b]0;title\x07x\x1b[38;5;200my'), [{ text: 'xy', fg: '', bold: false }])
  // HTML 按文本保留，由模板转义
  assert.equal(parseAnsi('<img src=x onerror=1>')[0].text, '<img src=x onerror=1>')
  assert.equal(stripAnsi('\x1b[33mwarn\x1b[0m\x07 done'), 'warn done')
  assert.equal(stripAnsi('tab\tkept\bgone'), 'tab\tkeptgone')
})

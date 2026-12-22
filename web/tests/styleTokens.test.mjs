// 样式令牌棘轮：真实源码不得超过基线，并验证计数规则本身。
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { resolve } from 'node:path'
import { compare, countLine, loadBaseline, scanFile, scanTree } from '../scripts/check-style-tokens.mjs'

const web = resolve(import.meta.dirname, '..')

test('真实源码写死的像素值不超过基线', () => {
  const { counts } = scanTree(web)
  assert.deepEqual(compare(counts, loadBaseline()), [])
})

test('基线里没有已不存在或已清零的文件（清理后要更新基线，防止留下可回涨的额度）', () => {
  const { counts } = scanTree(web)
  const stale = Object.keys(loadBaseline()).filter((f) => !(f in counts))
  assert.deepEqual(stale, [])
})

test('受约束属性中大于 1px 的像素值计数', () => {
  assert.equal(countLine('  font-size: 12px;'), 1)
  assert.equal(countLine('  padding: 10px 12px;'), 2)
  assert.equal(countLine('  margin-top: 16px;'), 1)
  assert.equal(countLine('  border-radius: 999px;'), 1)
  assert.equal(countLine('  gap: 8px 12px;'), 2)
})

test('令牌、细线、0 与计算值不计入', () => {
  assert.equal(countLine('  font-size: var(--g-fs-sm);'), 0)
  assert.equal(countLine('  padding: 0;'), 0)
  assert.equal(countLine('  margin-top: 1px;'), 0)
  assert.equal(countLine('  padding: calc(var(--g-space-3) + 2px);'), 0)
  assert.equal(countLine('  max-width: min(420px, 100%);'), 0)
  // 宽高、定位、边框不在约束范围
  assert.equal(countLine('  width: 52px;'), 0)
  assert.equal(countLine('  top: 12px;'), 0)
  assert.equal(countLine('  border: 2px solid red;'), 0)
})

test('只扫描 style 块并给出正确行号', () => {
  const vue = ['<template>', '  <div style="padding: 8px" />', '</template>', '<style scoped>', '.a {', '  gap: 8px;', '}', '</style>'].join('\n')
  const hits = scanFile(vue)
  assert.equal(hits.length, 1)
  assert.equal(hits[0].line, 6)
})

test('新文件基线视为 0，已有文件允许持平或减少', () => {
  assert.deepEqual(compare({ 'src/a.vue': 3 }, { 'src/a.vue': 3 }), [])
  assert.deepEqual(compare({ 'src/a.vue': 2 }, { 'src/a.vue': 3 }), [])
  assert.deepEqual(compare({ 'src/a.vue': 4 }, { 'src/a.vue': 3 }), [{ file: 'src/a.vue', n: 4, allowed: 3 }])
  assert.deepEqual(compare({ 'src/new.vue': 1 }, {}), [{ file: 'src/new.vue', n: 1, allowed: 0 }])
})

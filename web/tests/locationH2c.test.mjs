// 分路径 h2c 选项取值转换的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { h2cMode, setH2cMode } from '../src/locationH2c.ts'

test('未设置、null 都显示沿用站点，true 与 false 分别显示开启与关闭', () => {
  assert.equal(h2cMode({}), 'inherit')
  assert.equal(h2cMode({ upstreamH2c: null }), 'inherit')
  assert.equal(h2cMode({ upstreamH2c: undefined }), 'inherit')
  assert.equal(h2cMode({ upstreamH2c: true }), 'on')
  assert.equal(h2cMode({ upstreamH2c: false }), 'off')
})

test('开启与关闭写成 true 与 false，沿用站点时删除字段', () => {
  const loc = {}
  setH2cMode(loc, 'on')
  assert.equal(loc.upstreamH2c, true)
  setH2cMode(loc, 'off')
  assert.equal(loc.upstreamH2c, false)
  assert.ok('upstreamH2c' in loc)
  setH2cMode(loc, 'inherit')
  assert.ok(!('upstreamH2c' in loc))
  assert.equal(JSON.stringify(loc), '{}')
})

test('false 不会被当成未设置：关闭与沿用在 JSON 中可区分', () => {
  const off = { prefix: '/a' }
  setH2cMode(off, 'off')
  assert.equal(JSON.stringify(off), '{"prefix":"/a","upstreamH2c":false}')
  const inherit = { prefix: '/a', upstreamH2c: true }
  setH2cMode(inherit, 'inherit')
  assert.equal(JSON.stringify(inherit), '{"prefix":"/a"}')
})

test('未知取值按沿用站点处理', () => {
  const loc = { upstreamH2c: true }
  setH2cMode(loc, 'bogus')
  assert.ok(!('upstreamH2c' in loc))
})

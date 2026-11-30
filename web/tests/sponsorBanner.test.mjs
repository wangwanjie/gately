// 赞助提示显示规则的单元测试：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { showSponsor, sponsorUrl, SPONSOR_FIRST_DELAY, SPONSOR_REPEAT_GAP } from '../src/sponsorBanner.ts'

const DAY = 24 * 60 * 60 * 1000
const now = 1_800_000_000_000

test('用满 30 天才首次提示', () => {
  assert.equal(showSponsor({ version: '0.7.0', first: now - SPONSOR_FIRST_DELAY + DAY, dismiss: '', now }), false)
  assert.equal(showSponsor({ version: '0.7.0', first: now - SPONSOR_FIRST_DELAY, dismiss: '', now }), true)
  // 没有首次记录时不提示（组件会先写入首次时间）
  assert.equal(showSponsor({ version: '0.7.0', first: 0, dismiss: '', now }), false)
})

test('开发版与未知版本不提示', () => {
  assert.equal(showSponsor({ version: 'dev', first: now - 100 * DAY, dismiss: '', now }), false)
  assert.equal(showSponsor({ version: '', first: now - 100 * DAY, dismiss: '', now }), false)
})

test('关闭后要升级且满 60 天才再提示', () => {
  const first = now - 200 * DAY
  const recent = JSON.stringify({ version: '0.7.0', at: now - 10 * DAY })
  assert.equal(showSponsor({ version: '0.7.0', first, dismiss: recent, now }), false)
  // 升级了但不满 60 天
  assert.equal(showSponsor({ version: '0.7.1', first, dismiss: recent, now }), false)
  const old = JSON.stringify({ version: '0.7.0', at: now - SPONSOR_REPEAT_GAP })
  // 满 60 天但没升级
  assert.equal(showSponsor({ version: '0.7.0', first, dismiss: old, now }), false)
  assert.equal(showSponsor({ version: '0.7.1', first, dismiss: old, now }), true)
})

test('已赞助不再提示，记录损坏按未关闭处理', () => {
  const first = now - 200 * DAY
  assert.equal(showSponsor({ version: '0.9.0', first, dismiss: JSON.stringify({ forever: true, at: 1 }), now }), false)
  assert.equal(showSponsor({ version: '0.9.0', first, dismiss: '{bad', now }), true)
})

test('sponsorUrl 按语言跳转', () => {
  assert.equal(sponsorUrl('zh-CN'), 'https://gately.cn/sponsor')
  assert.equal(sponsorUrl('ja'), 'https://gately.cn/ja/sponsor')
})

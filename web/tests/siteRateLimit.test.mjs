// 站点限流两个开关的状态换算：node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { normalizeRateLimit, rateLimitRulesOn, rateLimitSiteOn, setRateLimitSwitches } from '../src/siteRateLimit.ts'
import { emptySite, normalizeSiteDraft } from '../src/webSite.ts'

const rule = () => ({ path: '/login', rate: 1, burst: 5, maxConns: 0 })
const state = (rl) => [rateLimitSiteOn(rl), rateLimitRulesOn(rl)]

test('新站点只开按路径限流时不带上整站默认限流', () => {
  const rl = emptySite().rateLimit
  rl.rules.push(rule())
  setRateLimitSwitches(rl, false, true)
  assert.deepEqual(state(rl), [false, true])
  assert.equal(rl.enable, true)
  assert.equal(rl.siteOff, true)
})

test('停用任一部分都保留数值与规则，重新开启后恢复', () => {
  const rl = { enable: true, rate: 33, burst: 66, maxConns: 7, rules: [rule()] }
  setRateLimitSwitches(rl, true, false)
  assert.deepEqual(state(rl), [true, false])
  assert.equal(rl.rules.length, 1)
  setRateLimitSwitches(rl, false, false)
  assert.equal(rl.enable, false)
  assert.deepEqual(state(rl), [false, false])
  setRateLimitSwitches(rl, true, false)
  assert.deepEqual([rl.rate, rl.burst, rl.maxConns], [33, 66, 7])
  assert.deepEqual(state(rl), [true, false])
})

test('旧配置只有整站默认限流时状态不变', () => {
  const s = normalizeSiteDraft({ ...emptySite(), rateLimit: { enable: true, rate: 5, burst: 6, maxConns: 0 } })
  assert.deepEqual(state(s.rateLimit), [true, false])
  assert.deepEqual(s.rateLimit.rules, [])
})

test('数值都为 0 且只有规则的配置，整站默认限流显示为关闭', () => {
  const src = { enable: true, rate: 0, burst: 0, maxConns: 0, rules: [rule()] }
  const rl = normalizeRateLimit(src)
  assert.deepEqual(state(rl), [false, true])
  assert.notEqual(rl.rules[0], src.rules[0])
})

import { test } from 'node:test'
import assert from 'node:assert/strict'
import { registerHooks } from 'node:module'

// 只替换网络与模块开关，实际运行影响确认的流程
const stubs = {
  '../api': 'export const api = { get: (url) => globalThis.impactGet(url) }',
  '../nav': 'export const moduleEnabled = (id) => globalThis.enabledModules.includes(id)',
}
registerHooks({
  resolve(specifier, context, next) {
    if (context.parentURL?.includes('/src/') && stubs[specifier]) {
      return { url: 'data:text/javascript,' + encodeURIComponent(stubs[specifier]), shortCircuit: true }
    }
    if (specifier.startsWith('.') && !/\.\w+$/.test(specifier) && context.parentURL?.includes('/src/')) {
      return next(specifier + '.ts', context)
    }
    return next(specifier, context)
  },
})
const { confirmImpact, answerImpact, impactState, eventTypeNames } = await import('../src/composables/useImpactConfirm.ts')
const impact = await import('../src/impact.ts')

const tick = () => new Promise((r) => setTimeout(r, 0))
const ref = { module: 'webservice', type: 'site', key: 's1', name: 'Blog', field: 'waf', enabled: true, effect: 'wafBypass' }
function refsReply(revision, refs = [ref], extra = {}) {
  return { kind: 'waf', key: 'w1', name: 'W', found: true, enabled: true, refs, revision, ...extra }
}
const opts = { kind: 'waf', key: 'w1', name: 'W', action: 'delete' }

test('没有引用的删除仍显示确认，确认后放行', async () => {
  globalThis.enabledModules = ['webservice']
  globalThis.impactGet = async () => refsReply('r1', [])
  const p = confirmImpact(opts)
  await tick()
  assert.equal(impactState.visible, true)
  assert.equal(impactState.loading, false)
  await answerImpact(true)
  assert.equal(await p, true)
  assert.equal(impactState.visible, false)
})

test('取消返回 false', async () => {
  globalThis.impactGet = async () => refsReply('r1')
  const p = confirmImpact(opts)
  await tick()
  await answerImpact(false)
  assert.equal(await p, false)
})

test('确认时配置已变化：更新列表并要求再次确认', async () => {
  let n = 0
  globalThis.impactGet = async () => {
    n++
    return n === 1 ? refsReply('r1') : refsReply('r2', [ref, { ...ref, key: 's2', name: 'Docs' }])
  }
  const p = confirmImpact(opts)
  await tick()
  assert.equal(impactState.info.refs.length, 1)
  await answerImpact(true)
  assert.equal(impactState.visible, true)
  assert.equal(impactState.changed, true)
  assert.equal(impactState.info.refs.length, 2)
  // 再次确认：revision 与展示时相同，放行
  globalThis.impactGet = async () => refsReply('r2', [ref, { ...ref, key: 's2' }])
  await answerImpact(true)
  assert.equal(await p, true)
})

test('停用且没有引用时不弹窗直接放行', async () => {
  globalThis.impactGet = async () => refsReply('r1', [])
  assert.equal(await confirmImpact({ ...opts, action: 'disable' }), true)
  assert.equal(impactState.visible, false)
})

test('停用设置 always 时即使没有引用也弹窗，取消返回 false', async () => {
  globalThis.impactGet = async () => refsReply('r1', [])
  const p = confirmImpact({ ...opts, action: 'disable', always: true, message: '仍有 3 个启用中的站点' })
  await tick()
  assert.equal(impactState.visible, true)
  assert.equal(impactState.opts.message, '仍有 3 个启用中的站点')
  await answerImpact(false)
  assert.equal(await p, false)
})

test('停用有引用时弹窗确认', async () => {
  globalThis.impactGet = async () => refsReply('r1')
  const p = confirmImpact({ ...opts, action: 'disable' })
  await tick()
  assert.equal(impactState.visible, true)
  await answerImpact(true)
  assert.equal(await p, true)
})

test('影响查询失败时退回普通确认，不阻塞原操作', async () => {
  globalThis.impactGet = async () => {
    throw new Error('boom')
  }
  const p = confirmImpact(opts)
  await tick()
  assert.equal(impactState.failed, true)
  assert.equal(impactState.visible, true)
  await answerImpact(true)
  assert.equal(await p, true)
})

test('确认时复核失败也放行', async () => {
  let n = 0
  globalThis.impactGet = async () => {
    n++
    if (n > 1) {
      throw new Error('boom')
    }
    return refsReply('r1')
  }
  const p = confirmImpact(opts)
  await tick()
  await answerImpact(true)
  assert.equal(await p, true)
})

test('新的确认取代尚未答复的旧确认', async () => {
  globalThis.impactGet = async () => refsReply('r1')
  const first = confirmImpact(opts)
  const second = confirmImpact({ ...opts, key: 'w2' })
  assert.equal(await first, false)
  await tick()
  await answerImpact(true)
  assert.equal(await second, true)
})

test('证书：读取站点影响，webservice 未开启时不请求', async () => {
  globalThis.enabledModules = ['webservice']
  let url = ''
  globalThis.impactGet = async (u) => {
    url = u
    return { cert: 'c1', revision: 'r1', sites: [{ listener: 'l', listenerName: 'L', site: 's', siteName: 'S', domain: 'a.test', enabled: true, alternative: null }] }
  }
  const p = confirmImpact({ kind: 'cert', key: 'c 1', name: 'C', action: 'delete' })
  await tick()
  assert.equal(url, '/api/webservice/cert-impact?cert=c%201')
  assert.equal(impactState.info.certSites.length, 1)
  assert.equal(impact.certLosesAll(impactState.info.certSites), 1)
  await answerImpact(false)
  await p

  globalThis.enabledModules = []
  url = ''
  const q = confirmImpact({ kind: 'cert', key: 'c1', name: 'C', action: 'delete' })
  await tick()
  assert.equal(url, '')
  assert.deepEqual(impactState.info.unavailable, ['webservice'])
  await answerImpact(true)
  assert.equal(await q, true)
})

test('引用结果整理：监听包含的站点数与不可用模块', () => {
  const info = impact.fromRefs(refsReply('r1', [], { contains: 3, unavailable: ['portforward'] }))
  assert.equal(info.contains, 3)
  assert.deepEqual(info.unavailable, ['portforward'])
  assert.equal(impact.hasImpact(info), true)
  assert.equal(impact.hasImpact(impact.fromRefs(refsReply('r1', []))), false)
  assert.equal(impact.refsUrl('listener', 'a/b'), '/api/system/refs/listener/a%2Fb')
  assert.equal(impact.effectKey('ruleSilent'), 'explain.impact.effect.ruleSilent')
  assert.equal(impact.effectKey('x'), null)
  assert.equal(impact.moduleLabelKey('notify'), 'explain.impact.module.notify')
  assert.equal(impact.moduleLabelKey('x'), null)
})

test('站点删除：key 编码为一个路径段，找到的站点数不作为「一起删除」提示', async () => {
  assert.equal(impact.siteRefsKey([{ listener: 'l1', site: 's1' }, { listener: 'l2', site: 's2' }]), 'l1/s1,l2/s2')
  assert.equal(impact.refsUrl('site', 'l1/s1,l2/s2'), '/api/system/refs/site/l1%2Fs1%2Cl2%2Fs2')
  assert.equal(impact.effectKey('perfRuleIdle'), 'explain.impact.effect.perfRuleIdle')
  assert.equal(impact.effectKey('siteUnwatched'), 'explain.impact.effect.siteUnwatched')
  assert.equal(impact.moduleLabelKey('perf'), 'explain.impact.module.perf')
  let asked = ''
  globalThis.impactGet = async (url) => {
    asked = url
    return { revision: 'r1', found: true, contains: 2, refs: [] }
  }
  const p = confirmImpact({ kind: 'site', key: 'l1/s1,l2/s2', name: 'A、B', action: 'delete' })
  await tick()
  await tick()
  assert.equal(asked, '/api/system/refs/site/l1%2Fs1%2Cl2%2Fs2')
  assert.equal(impactState.info.contains, 0)
  assert.equal(impact.hasImpact(impactState.info), false)
  answerImpact(false)
  assert.equal(await p, false)
})

test('站点停用：站点相关影响使用停用专用说明，其余影响沿用通用说明', () => {
  assert.equal(impact.effectKey('perfRuleIdle', 'disable'), 'explain.impact.effectDisable.perfRuleIdle')
  assert.equal(impact.effectKey('siteUnwatched', 'disable'), 'explain.impact.effectDisable.siteUnwatched')
  assert.equal(impact.effectKey('perfRuleIdle', 'delete'), 'explain.impact.effect.perfRuleIdle')
  assert.equal(impact.effectKey('wafBypass', 'disable'), 'explain.impact.effect.wafBypass')
  assert.equal(impact.effectKey('unknown', 'disable'), null)
})

test('通知规则：不再推送的事件计入影响，停用时没有这类事件直接放行', async () => {
  assert.equal(impact.refsUrl('notifyRule', 'r1'), '/api/system/refs/notifyRule/r1')
  const covered = impact.fromRefs({ revision: 'a', found: true, refs: [] })
  assert.deepEqual(covered.uncovered, [])
  assert.equal(impact.hasImpact(covered), false)
  assert.deepEqual(impact.fromCert({ revision: 'a' }).uncovered, [])

  // 停用：其他规则仍覆盖全部事件，不弹窗
  let asked = ''
  globalThis.impactGet = async (url) => {
    asked = url
    return { kind: 'notifyRule', key: 'r1', revision: 'a', found: true, enabled: true, refs: [] }
  }
  assert.equal(await confirmImpact({ kind: 'notifyRule', key: 'r1', name: '证书', action: 'disable' }), true)
  assert.equal(asked, '/api/system/refs/notifyRule/r1')
  assert.equal(impactState.visible, false)

  // 停用：有事件将不再推送，弹窗确认
  globalThis.impactGet = async () => ({ kind: 'notifyRule', key: 'r1', revision: 'b', found: true, enabled: true, refs: [], uncovered: ['ssl.expiring'] })
  const p = confirmImpact({ kind: 'notifyRule', key: 'r1', name: '证书', action: 'disable' })
  await tick()
  assert.equal(impactState.visible, true)
  assert.deepEqual(impactState.info.uncovered, ['ssl.expiring'])
  assert.equal(impact.hasImpact(impactState.info), true)
  await answerImpact(true)
  assert.equal(await p, true)

  // 删除：即使没有影响也显示原有的确认文案
  globalThis.impactGet = async () => ({ kind: 'notifyRule', key: 'r1', revision: 'a', found: true, enabled: true, refs: [] })
  const q = confirmImpact({ kind: 'notifyRule', key: 'r1', name: '证书', action: 'delete', message: '删除该规则？' })
  await tick()
  assert.equal(impactState.visible, true)
  await answerImpact(false)
  assert.equal(await q, false)
})

test('事件名称按语言缓存，请求失败时不缓存', async () => {
  let n = 0
  globalThis.impactGet = async (url) => {
    n++
    assert.equal(url, '/api/notify/event-types')
    if (n === 1) {
      throw new Error('offline')
    }
    return [{ type: 'ssl.expiring', name: '证书：即将到期', level: 'warn' }]
  }
  assert.deepEqual(await eventTypeNames('zh-CN'), {})
  assert.deepEqual(await eventTypeNames('zh-CN'), { 'ssl.expiring': '证书：即将到期' })
  await eventTypeNames('zh-CN')
  assert.equal(n, 2)
})

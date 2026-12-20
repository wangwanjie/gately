// 运行状态：数据新鲜度、实例别名标题、高影响操作确认。node --test tests/
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { registerHooks } from 'node:module'

const stubs = {
  'element-plus': 'export const ElMessageBox = { confirm: (...a) => { globalThis.impactCalls.push(a); return globalThis.impactAnswer() } }',
  './i18n': 'export const t = (k, p) => (p ? k + JSON.stringify(p) : k)',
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
globalThis.impactCalls = []
globalThis.impactAnswer = () => Promise.resolve()
const { freshness, STALE_PERIODS } = await import('../src/freshness.ts')
const { pageTitle, shortName } = await import('../src/instanceName.ts')
const { confirmDisableListener, confirmModulesOff, deleteListenerText, newlyDisabled } = await import('../src/impactConfirm.ts')

test('新鲜度：两个周期内为正常，超过即延迟；边界恰好两个周期不算延迟', () => {
  const iv = 3000
  assert.equal(STALE_PERIODS, 2)
  assert.deepEqual(freshness(10_000, 10_000 + 2 * iv, iv, true), { level: 'fresh', ageMs: 6000 })
  assert.equal(freshness(10_000, 10_000 + 2 * iv + 1, iv, true).level, 'stale')
  assert.equal(freshness(10_000, 10_500, iv, true).level, 'fresh')
})

test('新鲜度：尚未成功刷新时不提示延迟，离线优先显示；时钟回拨按刚刚刷新处理', () => {
  assert.deepEqual(freshness(0, 99_999, 3000, true), { level: 'pending', ageMs: -1 })
  assert.equal(freshness(0, 99_999, 3000, false).level, 'offline')
  assert.equal(freshness(10_000, 11_000, 3000, false).level, 'offline')
  assert.deepEqual(freshness(10_000, 5_000, 3000, true), { level: 'fresh', ageMs: 0 })
  assert.equal(freshness(10_000, 99_999, 0, true).level, 'fresh', '无轮询周期时不判延迟')
})

test('实例别名：标题为 页面 - 服务器名称 - Gately，缺少部分省略，过长按字符截断', () => {
  assert.equal(pageTitle('Web 服务', '家里 NAS'), 'Web 服务 - 家里 NAS - Gately')
  assert.equal(pageTitle('', '家里 NAS'), '家里 NAS - Gately')
  assert.equal(pageTitle('概览', '  '), '概览 - Gately')
  assert.equal(pageTitle('', ''), 'Gately')
  const long = '一二三四五六七八九十'.repeat(3)
  assert.equal([...shortName(long)].length, 24)
  assert.ok(shortName(long).endsWith('…'))
  assert.equal(shortName('😀'.repeat(30), 5), '😀😀😀😀…', '表情按字符截断，不拆代理对')
  assert.equal(shortName(' nas '), 'nas')
})

test('停用监听：没有启用中的站点直接放行；有站点时确认，取消返回 false', async () => {
  globalThis.impactCalls = []
  assert.equal(await confirmDisableListener('L', 0), true)
  assert.equal(globalThis.impactCalls.length, 0)
  globalThis.impactAnswer = () => Promise.resolve()
  assert.equal(await confirmDisableListener('L', 3), true)
  assert.match(globalThis.impactCalls[0][0], /disableListenerConfirm.*"count":3/)
  globalThis.impactAnswer = () => Promise.reject(new Error('cancel'))
  assert.equal(await confirmDisableListener('L', 3), false)
})

test('停用模块：只确认新停用的模块，保持顺序；没有新停用时不询问', async () => {
  assert.deepEqual(newlyDisabled(['ftp'], ['ddns', 'ftp', 'smb']), ['ddns', 'smb'])
  assert.deepEqual(newlyDisabled(['ftp', 'smb'], ['ftp']), [], '重新开启不需要确认')
  assert.deepEqual(newlyDisabled([], []), [])
  globalThis.impactCalls = []
  assert.equal(await confirmModulesOff([], '、'), true)
  assert.equal(globalThis.impactCalls.length, 0)
  globalThis.impactAnswer = () => Promise.reject(new Error('cancel'))
  assert.equal(await confirmModulesOff(['DDNS', 'SMB'], '、'), false)
  assert.match(globalThis.impactCalls[0][0], /"names":"DDNS、SMB"/)
  globalThis.impactAnswer = () => Promise.resolve()
})

test('删除监听文案带名称与站点数，没有站点时用简短文案', () => {
  assert.match(deleteListenerText('主入口', 5), /deleteListenerConfirm.*"count":5/)
  assert.match(deleteListenerText('空监听', 0), /deleteListenerEmpty/)
})

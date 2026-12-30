// 站点请求快筛（PreFilter）纯函数单元测试：node --test tests/sitePreFilter.test.mjs
import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  PREFILTER_PROBE_PATHS,
  PREFILTER_PROBE_SUBSTRINGS,
  PREFILTER_SCANNER_UAS,
  applyPreFilterPreset,
  cleanPreFilterForSave,
  emptyPreFilter,
  firstDenyPathError,
  firstExemptPathError,
  mergeUniqueFold,
  normalizePreFilter,
  preFilterDenyPathError,
  preFilterRulePathError,
} from '../src/sitePreFilter.ts'
import { cleanSiteForSave, emptySite, normalizeSiteDraft } from '../src/webSite.ts'

test('emptyPreFilter 与 normalizeSiteDraft 补全旧站点配置并深拷贝', () => {
  const s = emptySite()
  assert.deepEqual(s.preFilter, emptyPreFilter())

  const old = { ...s, preFilter: undefined }
  const draft = normalizeSiteDraft(old)
  assert.deepEqual(draft.preFilter, emptyPreFilter())

  const src = {
    ...s,
    preFilter: {
      enable: true,
      denyPaths: ['/.env'],
      headerRules: [{ path: '/api', requiredHeaders: ['X-Client-Id'] }],
      action: '403',
    },
  }
  const copy = normalizeSiteDraft(src)
  copy.preFilter.denyPaths.push('/.git/')
  copy.preFilter.headerRules[0].requiredHeaders.push('X-Token')
  assert.deepEqual(src.preFilter.denyPaths, ['/.env'])
  assert.deepEqual(src.preFilter.headerRules[0].requiredHeaders, ['X-Client-Id'])
  assert.deepEqual(copy.preFilter.headerRules[0].methods, [])
  assert.deepEqual(copy.preFilter.headerRules[0].exemptPaths, [])
})

test('normalizePreFilter 对未知 action 回退为空字符串', () => {
  assert.equal(normalizePreFilter({ enable: true, action: '500' }).action, '')
  assert.equal(normalizePreFilter({ enable: true, action: 'close' }).action, 'close')
})

test('cleanPreFilterForSave 关闭开关保留已填草稿规则并清理空白占位行', () => {
  const pf = {
    enable: false,
    denyPaths: [' /.env ', ''],
    denySubstrings: [' ..; '],
    denyUserAgents: [' sqlmap '],
    headerRules: [
      { path: '', methods: [], exemptPaths: [], exemptMethods: [], requiredHeaders: [] },
      { path: ' /api ', methods: ['POST'], exemptPaths: [' /api/public '], exemptMethods: ['GET'], requiredHeaders: [' X-Client-Id '] },
    ],
    action: '404',
  }
  const s = { ...emptySite(), preFilter: pf }
  cleanSiteForSave(s, false)
  assert.equal(s.preFilter.enable, false)
  assert.deepEqual(s.preFilter.denyPaths, ['/.env'])
  assert.deepEqual(s.preFilter.denySubstrings, ['..;'])
  assert.deepEqual(s.preFilter.denyUserAgents, ['sqlmap'])
  assert.equal(s.preFilter.headerRules.length, 1)
  assert.deepEqual(s.preFilter.headerRules[0], {
    path: '/api',
    methods: ['POST'],
    exemptPaths: ['/api/public'],
    exemptMethods: ['GET'],
    requiredHeaders: ['X-Client-Id'],
  })
})

test('preFilterDenyPathError 校验禁止路径必须以 / 开头且不能为或归一化为根路径 /', () => {
  assert.equal(preFilterDenyPathError(''), '')
  assert.equal(preFilterDenyPathError('/.env'), '')
  assert.equal(preFilterDenyPathError('/.git/'), '')
  assert.equal(preFilterDenyPathError('env'), 'slash')
  assert.equal(preFilterDenyPathError('/'), 'root')
  assert.equal(preFilterDenyPathError('//'), 'root')
  assert.equal(preFilterDenyPathError('/.'), 'root')
  assert.equal(preFilterDenyPathError('/..'), 'root')
  assert.equal(preFilterDenyPathError('/a/..'), 'root')
  assert.deepEqual(firstDenyPathError(['/.env', '/']), { item: '/', code: 'root' })
  assert.equal(firstDenyPathError(['/.env', '/.git/']), null)
})

test('preFilterRulePathError 与 firstExemptPathError 拦截脏路径', () => {
  assert.equal(preFilterRulePathError(''), '')
  assert.equal(preFilterRulePathError('/api'), '')
  assert.equal(preFilterRulePathError('/api/v1'), '')
  assert.equal(preFilterRulePathError('api'), 'format')
  assert.equal(preFilterRulePathError('/api?x=1'), 'format')
  assert.equal(preFilterRulePathError('/api#frag'), 'format')
  assert.equal(preFilterRulePathError('/api/%2e'), 'percent')
  assert.equal(preFilterRulePathError('/api\\v1'), 'dirty')
  assert.equal(preFilterRulePathError('/api;v=1'), 'dirty')
  assert.equal(preFilterRulePathError('/api//v1'), 'segment')
  assert.equal(preFilterRulePathError('/api/../v1'), 'segment')
  assert.equal(preFilterRulePathError('/api/./v1'), 'segment')
  assert.deepEqual(firstExemptPathError(['/api/public', '/api/..;/secret']), { item: '/api/..;/secret', code: 'dirty' })
  assert.equal(firstExemptPathError(['/api/public', '/api/health']), null)
})

test('mergeUniqueFold 与 applyPreFilterPreset 合并追加且不重复、不覆盖已有项', () => {
  assert.deepEqual(mergeUniqueFold(['/.ENV', '/custom'], ['/.env', '/.git/']), ['/.ENV', '/custom', '/.git/'])

  const pf = emptyPreFilter()
  pf.denyPaths = ['/.ENV', '/custom']
  pf.denyUserAgents = ['MyBot', 'SQLMap']
  pf.headerRules = [{ path: '', methods: [], exemptPaths: [], exemptMethods: [], requiredHeaders: [] }]

  applyPreFilterPreset(pf, 'probes')
  assert.equal(pf.denyPaths[0], '/.ENV')
  assert.equal(pf.denyPaths[1], '/custom')
  assert.equal(pf.denyPaths.filter((p) => p.toLowerCase() === '/.env').length, 1)
  for (const p of PREFILTER_PROBE_PATHS) {
    assert.ok(pf.denyPaths.some((x) => x.toLowerCase() === p.toLowerCase()), p)
  }
  assert.deepEqual(pf.denySubstrings, [...PREFILTER_PROBE_SUBSTRINGS])

  applyPreFilterPreset(pf, 'uas')
  assert.equal(pf.denyUserAgents[0], 'MyBot')
  assert.equal(pf.denyUserAgents[1], 'SQLMap')
  assert.equal(pf.denyUserAgents.filter((u) => u.toLowerCase() === 'sqlmap').length, 1)
  for (const u of PREFILTER_SCANNER_UAS) {
    assert.ok(pf.denyUserAgents.some((x) => x.toLowerCase() === u.toLowerCase()), u)
  }

  applyPreFilterPreset(pf, 'header')
  assert.equal(pf.headerRules.length, 1)
  assert.deepEqual(pf.headerRules[0], {
    path: '/api',
    methods: [],
    exemptPaths: [],
    exemptMethods: [],
    requiredHeaders: ['X-Requested-With'],
  })
  // 再次点击不重复生成相同默认规则
  applyPreFilterPreset(pf, 'header')
  assert.equal(pf.headerRules.length, 1)

  // cleanPreFilterForSave 幂等保留有效规则
  const saved = cleanPreFilterForSave(pf)
  assert.equal(saved.headerRules.length, 1)
})

test('没有豁免路径时保存前去掉豁免方法', () => {
  const pf = { ...emptyPreFilter(), enable: true, headerRules: [
    { path: '/api', methods: [], exemptPaths: [' '], exemptMethods: ['GET'], requiredHeaders: ['X-Client-Id'] },
    { path: '/v2', methods: [], exemptPaths: ['/v2/pub'], exemptMethods: ['GET'], requiredHeaders: ['X-Client-Id'] },
  ] }
  const out = cleanPreFilterForSave(pf)
  assert.deepEqual(out.headerRules.map((r) => r.exemptMethods), [[], ['GET']])
})

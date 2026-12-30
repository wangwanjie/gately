// 站点请求快筛（PreFilter）的纯函数辅助逻辑：默认值、草稿规范化、路径校验与常用预设合并。
// 不依赖 Vue，便于 node --test 直接测试。

export type PreFilterAction = '' | '403' | '404' | 'close'

export interface HeaderCheckRule {
  path: string
  methods?: string[]
  exemptPaths?: string[]
  exemptMethods?: string[]
  requiredHeaders: string[]
}

export interface PreFilterSettings {
  enable: boolean
  denyPaths: string[]
  denySubstrings: string[]
  denyUserAgents: string[]
  headerRules: HeaderCheckRule[]
  action: PreFilterAction
}

export type PreFilterDenyPathError = '' | 'slash' | 'root'
export type PreFilterRulePathError = '' | 'format' | 'percent' | 'dirty' | 'segment'

export const PREFILTER_PROBE_PATHS = [
  '/.env',
  '/.git/',
  '/.svn/',
  '/.kube/',
  '/.docker/',
  '/wp-login.php',
  '/phpinfo.php',
  '/actuator/',
] as const

export const PREFILTER_PROBE_SUBSTRINGS = ['..;', '%2eenv', '169.254.169.254'] as const

export const PREFILTER_SCANNER_UAS = [
  'sqlmap',
  'nikto',
  'nuclei',
  'masscan',
  'zgrab',
  'dirbuster',
  'ffuf',
  'acunetix',
] as const

export function emptyPreFilter(): PreFilterSettings {
  return {
    enable: false,
    denyPaths: [],
    denySubstrings: [],
    denyUserAgents: [],
    headerRules: [],
    action: '',
  }
}

export function emptyHeaderRule(): HeaderCheckRule {
  return {
    path: '',
    methods: [],
    exemptPaths: [],
    exemptMethods: [],
    requiredHeaders: [],
  }
}

export function normalizePreFilter(raw?: Partial<PreFilterSettings> | null): PreFilterSettings {
  const src = raw ?? {}
  const action: PreFilterAction =
    src.action === '403' || src.action === '404' || src.action === 'close' ? src.action : ''
  return {
    enable: !!src.enable,
    denyPaths: [...(src.denyPaths ?? [])],
    denySubstrings: [...(src.denySubstrings ?? [])],
    denyUserAgents: [...(src.denyUserAgents ?? [])],
    headerRules: (src.headerRules ?? []).map((r) => ({
      path: r.path ?? '',
      methods: [...(r.methods ?? [])],
      exemptPaths: [...(r.exemptPaths ?? [])],
      exemptMethods: [...(r.exemptMethods ?? [])],
      requiredHeaders: [...(r.requiredHeaders ?? [])],
    })),
    action,
  }
}

// cleanPreFilterForSave 整理保存前的数据：保留停用时的草稿，去掉完全未填写的空白请求头规则占位行。
export function cleanPreFilterForSave(pf: PreFilterSettings): PreFilterSettings {
  const trimList = (arr: string[]) => arr.map((s) => s.trim()).filter(Boolean)
  return {
    ...pf,
    denyPaths: trimList(pf.denyPaths),
    denySubstrings: trimList(pf.denySubstrings),
    denyUserAgents: trimList(pf.denyUserAgents),
    headerRules: pf.headerRules
      .map((r) => ({
        path: r.path.trim(),
        methods: [...(r.methods ?? [])],
        exemptPaths: trimList(r.exemptPaths ?? []),
        // 豁免方法只在填写了豁免路径时有意义，后端也会拒绝单独填写
        exemptMethods: trimList(r.exemptPaths ?? []).length > 0 ? [...(r.exemptMethods ?? [])] : [],
        requiredHeaders: trimList(r.requiredHeaders ?? []),
      }))
      .filter(
        (r) =>
          r.path !== '' ||
          r.requiredHeaders.length > 0 ||
          (r.exemptPaths?.length ?? 0) > 0 ||
          (r.methods?.length ?? 0) > 0 ||
          (r.exemptMethods?.length ?? 0) > 0,
      ),
  }
}

// isNormalizedRoot 判断在执行 loose + clean 归一化后是否退化为根路径 /
function isNormalizedRoot(p: string): boolean {
  const segs = p.replaceAll('\\', '/').split('/')
  const stack: string[] = []
  for (const raw of segs) {
    const seg = raw.split(';', 1)[0]
    if (!seg || seg === '.') {
      continue
    }
    if (seg === '..') {
      stack.pop()
      continue
    }
    stack.push(seg)
  }
  return stack.length === 0
}

// preFilterDenyPathError 校验禁止路径前缀：须以 / 开头，且不能为或归一化为根路径 /。
export function preFilterDenyPathError(raw: string): PreFilterDenyPathError {
  const p = raw.trim()
  if (p === '') {
    return ''
  }
  if (!p.startsWith('/')) {
    return 'slash'
  }
  if (p === '/' || isNormalizedRoot(p)) {
    return 'root'
  }
  return ''
}

export function firstDenyPathError(paths: string[]): { item: string; code: Exclude<PreFilterDenyPathError, ''> } | null {
  for (const raw of paths) {
    const code = preFilterDenyPathError(raw)
    if (code) {
      return { item: raw.trim(), code }
    }
  }
  return null
}

// preFilterRulePathError 校验请求头规则的路径与豁免路径，与后端 validatePreFilterRulePath 对齐。
export function preFilterRulePathError(raw: string): PreFilterRulePathError {
  const p = raw.trim()
  if (p === '') {
    return ''
  }
  if (!p.startsWith('/') || /[ \t?#]/.test(p)) {
    return 'format'
  }
  if (p.includes('%')) {
    return 'percent'
  }
  if (p.includes('\\') || p.includes(';')) {
    return 'dirty'
  }
  if (p.includes('//') || `${p}/`.includes('/./') || `${p}/`.includes('/../')) {
    return 'segment'
  }
  return ''
}

export function firstExemptPathError(paths: string[]): { item: string; code: Exclude<PreFilterRulePathError, ''> } | null {
  for (const raw of paths) {
    const code = preFilterRulePathError(raw)
    if (code) {
      return { item: raw.trim(), code }
    }
  }
  return null
}

// mergeUniqueFold 按大小写不敏感去重合并，保留原有条目顺序与写法。
export function mergeUniqueFold(existing: string[], additions: readonly string[]): string[] {
  const out = [...existing]
  const seen = new Set(existing.map((s) => s.trim().toLowerCase()).filter(Boolean))
  for (const item of additions) {
    const k = item.trim().toLowerCase()
    if (k && !seen.has(k)) {
      seen.add(k)
      out.push(item)
    }
  }
  return out
}

export function applyPreFilterPreset(pf: PreFilterSettings, kind: 'probes' | 'uas' | 'header') {
  if (kind === 'probes') {
    pf.denyPaths = mergeUniqueFold(pf.denyPaths, PREFILTER_PROBE_PATHS)
    pf.denySubstrings = mergeUniqueFold(pf.denySubstrings, PREFILTER_PROBE_SUBSTRINGS)
    return
  }
  if (kind === 'uas') {
    pf.denyUserAgents = mergeUniqueFold(pf.denyUserAgents, PREFILTER_SCANNER_UAS)
    return
  }
  pf.headerRules = pf.headerRules.filter(
    (r) =>
      r.path.trim() !== '' ||
      r.requiredHeaders.length > 0 ||
      (r.exemptPaths?.length ?? 0) > 0 ||
      (r.methods?.length ?? 0) > 0 ||
      (r.exemptMethods?.length ?? 0) > 0,
  )
  const exists = pf.headerRules.some(
    (r) =>
      r.path.trim() === '/api' &&
      r.requiredHeaders.some((h) => h.trim().toLowerCase() === 'x-requested-with'),
  )
  if (!exists) {
    pf.headerRules.push({
      path: '/api',
      methods: [],
      exemptPaths: [],
      exemptMethods: [],
      requiredHeaders: ['X-Requested-With'],
    })
  }
}

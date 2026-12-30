// 请求路由试匹配（管理体验第 5 阶段 5B）的展示逻辑：把后端返回的结论与步骤转换成界面文案。
// 匹配本身由后端完成（与运行时共用同一套判断），这里只负责把结果翻译成说明，不重写任何匹配规则。

export type Translate = (key: string, params?: Record<string, unknown>) => string

export interface RouteStep {
  code: string
  params?: Record<string, string>
  // 为 true 表示这一步要到请求到达时才能确定
  runtime?: boolean
  verdict?: 'allow' | 'deny' | ''
}

export interface RouteSite {
  key: string
  name: string
  type: string
  default?: boolean
  domain?: string
  matchKind: 'exact' | 'wildcard' | 'any' | 'default' | string
}

export interface RouteCandidate {
  listener: string
  listenerName: string
  port: number
  entry: 'main' | 'httpPort' | string
  running: boolean
  error?: string
  outcome: string
  site?: RouteSite
  location?: string
  rule?: string
  status?: number
  redirectTo?: string
  cert?: { domain: string; name?: string; notAfter?: string }
  steps: RouteStep[]
}

export interface RouteMatchResult {
  url: string
  method: string
  scheme: string
  host: string
  port: number
  path: string
  clientIp?: string
  revision: string
  candidates: RouteCandidate[]
}

export type Tone = 'ok' | 'info' | 'warn' | 'bad'

// routeQuery 生成试匹配接口的查询串，空的可选参数不带上
export function routeQuery(o: { url: string; method?: string; listener?: string; ip?: string }): string {
  const q = new URLSearchParams()
  q.set('url', o.url.trim())
  if (o.method) {
    q.set('method', o.method)
  }
  if (o.listener) {
    q.set('listener', o.listener)
  }
  if (o.ip && o.ip.trim()) {
    q.set('ip', o.ip.trim())
  }
  return q.toString()
}

// deniedStep 返回按访客地址评估后第一个被拒绝的步骤
export function deniedStep(c: RouteCandidate): RouteStep | undefined {
  return c.steps.find((s) => s.verdict === 'deny')
}

// 结论链中作为终点的步骤
const TERMINALS = new Set(['upstream', 'redirect', 'rewriteRedirect', 'redirectPending', 'text', 'static', 'panel', 'close', 'knockPage', 'siteFile', 'panelHome', 'authPath', 'locationDeny', 'locationClose', 'maintenance'])

// outcomeTone 返回结论的色调：正常处理、提示、需要注意、失败
export function outcomeTone(c: RouteCandidate): Tone {
  switch (c.outcome) {
    case 'site': {
      if (deniedStep(c) || c.status === 444) {
        return 'warn'
      }
      return 'ok'
    }
    case 'redirectHTTPS':
    case 'oauthCallback':
    case 'oidc':
      return 'info'
    case 'notFound':
    case 'misdirected':
      return 'warn'
    default:
      return 'bad'
  }
}

function stepParam(c: RouteCandidate, code: string, key: string): string {
  return c.steps.find((s) => s.code === code)?.params?.[key] ?? ''
}

// matchText 说明站点是怎样被选中的
export function matchText(site: RouteSite, t: Translate): string {
  return t(`explain.route.match.${site.matchKind}`, { domain: site.domain ?? '' })
}

// conclusion 返回候选监听的一句话结论，例如「命中站点 X（精确匹配 a.test）→ 分路径 /api → 后端 http://…」
export function conclusion(c: RouteCandidate, t: Translate): string {
  switch (c.outcome) {
    case 'site':
      return siteConclusion(c, t)
    case 'redirectHTTPS':
      return t('explain.route.concl.redirectHTTPS', { to: c.redirectTo || stepParam(c, 'redirectHTTPS', 'to'), status: c.status ?? 0 })
    case 'oauthCallback':
      return t('explain.route.concl.oauthCallback')
    case 'oidc':
      return t('explain.route.concl.oidc')
    case 'misdirected':
      return t('explain.route.concl.misdirected')
    case 'notFound':
      return t('explain.route.concl.notFound', { host: stepParam(c, 'notFound', 'host') })
    case 'notRunning':
      return c.error ? t('explain.route.concl.notRunningError', { error: c.error }) : t('explain.route.concl.notRunning')
    case 'plainRejected':
      return t('explain.route.concl.plainRejected')
    case 'tlsOnHTTP':
      return t('explain.route.concl.tlsOnHTTP')
    case 'noCert':
      return t('explain.route.concl.noCert', { sni: stepParam(c, 'noCert', 'sni') })
    default:
      return t('explain.route.concl.unknown', { outcome: c.outcome })
  }
}

function siteConclusion(c: RouteCandidate, t: Translate): string {
  const parts: string[] = []
  if (c.site) {
    parts.push(t('explain.route.concl.site', { site: c.site.name || c.site.key, match: matchText(c.site, t) }))
  }
  const loc = c.steps.find((s) => s.code === 'location')
  if (loc) {
    parts.push(t('explain.route.concl.location', { prefix: loc.params?.prefix ?? c.location ?? '' }))
    if (loc.params?.targets) {
      parts.push(t('explain.route.concl.upstream', { targets: loc.params.targets }))
    }
  } else {
    // 由 Gately 直接处理的分路径：先说明命中的路径，再说明去向
    const content = c.steps.find((s) => s.code === 'locationContent')
    if (content) {
      parts.push(t('explain.route.concl.location', { prefix: content.params?.prefix ?? c.location ?? '' }))
    }
    const end = [...c.steps].reverse().find((s) => TERMINALS.has(s.code))
    if (end) {
      parts.push(terminalText(end, c, t))
    }
  }
  const chain = parts.join(' → ')
  const denied = deniedStep(c)
  if (denied) {
    return t('explain.route.concl.denied', { chain, step: stepText(denied, t) })
  }
  return chain
}

function terminalText(s: RouteStep, c: RouteCandidate, t: Translate): string {
  const p = s.params ?? {}
  switch (s.code) {
    case 'upstream':
      return t('explain.route.concl.upstream', { targets: p.targets ?? '' })
    case 'redirect':
    case 'rewriteRedirect':
      return t('explain.route.concl.redirect', { to: p.to ?? c.redirectTo ?? '', status: c.status ?? 0 })
    case 'redirectPending':
      return t('explain.route.concl.redirectPending')
    case 'text':
      return t('explain.route.concl.text', { status: p.status ?? c.status ?? 0 })
    case 'static':
      return t('explain.route.concl.static', { root: p.root ?? '' })
    case 'panel':
      return t('explain.route.concl.panel', { panel: p.panel ?? '' })
    case 'close':
      return t('explain.route.concl.close')
    default:
      return stepText(s, t)
  }
}

// stepText 返回一个步骤的说明文字；枚举取值（匹配方式、模式等）先转成译文再代入
export function stepText(s: RouteStep, t: Translate): string {
  const p: Record<string, unknown> = { ...(s.params ?? {}) }
  switch (s.code) {
    case 'listener':
      p.entryText = t(`explain.route.entry.${p.entry === 'httpPort' ? 'httpPort' : 'main'}`)
      p.tlsText = t(p.tls === 'true' ? 'explain.route.tlsOn' : 'explain.route.tlsOff')
      break
    case 'site':
      p.match = t(`explain.route.match.${p.kind ?? 'default'}`, { domain: p.domain ?? '' })
      break
    case 'ipAccess':
      p.modeText = t(`explain.route.ipMode.${p.mode === 'blacklist' ? 'blacklist' : 'whitelist'}`)
      p.where = p.rule ? t('explain.route.ruleScope', { rule: p.rule }) : ''
      break
    case 'country':
    case 'listenerCountry':
      p.modeText = t(`explain.route.countryMode.${p.mode === 'deny' ? 'deny' : 'allow'}`)
      break
    case 'asn':
      p.modeText = t(`explain.route.asnMode.${p.mode === 'deny' ? 'deny' : 'allow'}`)
      break
    case 'auth':
      p.modeText = t(`explain.route.authMode.${['basic', 'web', 'forward'].includes(String(p.mode)) ? p.mode : 'basic'}`)
      p.where = p.rule ? t('explain.route.ruleScope', { rule: p.rule }) : ''
      break
    case 'authSkipped':
      p.where = p.rule ? t('explain.route.ruleScope', { rule: p.rule }) : ''
      break
    case 'upstream':
      p.policyText = t(`explain.route.policy.${['random', 'ip_hash', 'least_conn'].includes(String(p.policy)) ? p.policy : 'round'}`)
      break
    case 'location':
      p.stripText = p.strip === 'true' ? t('explain.route.stripOn') : ''
      break
    default:
      break
  }
  const key = `explain.route.step.${s.code}`
  const text = t(key, p)
  // 未知步骤（后端新增）显示原始类型，避免出现空白
  return text === key ? t('explain.route.step.unknown', { code: s.code }) : text
}

// 提示条的触发条件：步骤中存在运行时决定的环节
export function hasRuntimeStep(c: RouteCandidate): boolean {
  return c.steps.some((s) => s.runtime)
}

// refreshDecision 判断静默重新核对的结果是否需要替换界面：revision 变化时更新并提示
export function refreshDecision(prev: RouteMatchResult | null, next: RouteMatchResult): { update: boolean; changed: boolean } {
  if (!prev) {
    return { update: true, changed: false }
  }
  if (prev.revision !== next.revision) {
    return { update: true, changed: true }
  }
  return { update: false, changed: false }
}

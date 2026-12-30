// 站点限流两个开关（整站默认限流、按路径限流）的状态换算，不依赖 Vue，便于 node --test 直接测试。
// 停用其中一部分时保留它的设置：后端按 enable、siteOff、rulesOff 判断哪一部分生效

// RateLimitRule 为按路径与维度生效的限流规则
export interface RateLimitRule {
  path: string
  methods?: string[]
  keyBy?: string
  rate: number
  burst: number
  maxConns: number
}

export interface RateLimitSettings {
  enable: boolean
  rate: number
  burst: number
  maxConns: number
  rules: RateLimitRule[]
  // siteOff 停用整站默认限流，rulesOff 停用按路径规则，只在 enable 时有意义
  siteOff?: boolean
  rulesOff?: boolean
}

// rateLimitSiteOn 判断整站默认限流是否开启
export function rateLimitSiteOn(rl: RateLimitSettings): boolean {
  return rl.enable && !rl.siteOff
}

// rateLimitRulesOn 判断按路径限流是否开启；没有规则时视为关闭
export function rateLimitRulesOn(rl: RateLimitSettings): boolean {
  return rl.enable && !rl.rulesOff && rl.rules.length > 0
}

// setRateLimitSwitches 按两个开关的目标状态写回设置，数值与规则都保留
export function setRateLimitSwitches(rl: RateLimitSettings, siteOn: boolean, rulesOn: boolean) {
  rl.enable = siteOn || rulesOn
  rl.siteOff = rl.enable && !siteOn
  rl.rulesOff = rl.enable && !rulesOn && rl.rules.length > 0
}

// normalizeRateLimit 整理读回的设置：速率与并发都为 0、只有规则的配置，整站默认限流显示为关闭
export function normalizeRateLimit(rl: RateLimitSettings): RateLimitSettings {
  const out = { ...rl, rules: (rl.rules ?? []).map((r) => ({ ...r, methods: [...(r.methods ?? [])] })) }
  if (out.enable && out.rate <= 0 && out.maxConns <= 0 && rateLimitRulesOn(out)) {
    out.siteOff = true
  }
  return out
}

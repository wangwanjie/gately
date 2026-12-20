// 以现有站点为模板建站（管理体验第 5 阶段 5C）：把后端给出的可沿用设置与快速建站生成的请求体合并。

// 以快速建站为准的标识字段：名称、启用、域名、类型、后端地址与跳过证书校验
const IDENTITY_KEYS = ['name', 'enable', 'domains', 'type', 'targets', 'insecureSkipVerify'] as const

// mergeReusable 返回 { ...payload 中缺少的默认值, ...模板设置, ...payload 中的标识字段 }：
// 标识字段以快速建站生成的请求体为准，其余字段沿用模板；模板没有的字段（如 keepPath）保留快速建站的默认值。
export function mergeReusable(payload: Record<string, unknown>, reusable: Record<string, unknown>): Record<string, unknown> {
  const out: Record<string, unknown> = { ...payload, ...reusable }
  for (const k of IDENTITY_KEYS) {
    if (k in payload) {
      out[k] = payload[k]
    }
  }
  return out
}

// SiteTemplateView 是后端给出的一个可作为模板的现有站点
export interface SiteTemplateView {
  listener: string
  listenerName: string
  key: string
  name: string
  // 可沿用的站点设置，结构与站点配置相同
  site: Record<string, unknown>
  // 该站点设置了、但模板没有带上的字段
  omitted: string[]
}

// templateId 返回模板在选择器中的唯一标识
export function templateId(v: SiteTemplateView): string {
  return `${v.listener}/${v.key}`
}

// templateLabel 返回选择器中的显示文字：站点名 · 监听名
export function templateLabel(v: SiteTemplateView): string {
  return `${v.name || v.key} · ${v.listenerName || v.listener}`
}

// 未沿用字段的文案键后缀；后端新增字段时归入 other
const KNOWN_OMITTED = ['users', 'shareLinks', 'locations', 'userRoutes', 'upstreamProxy', 'favicon', 'robots', 'robotsText', 'knockGrant']

export function omittedLabel(field: string): string {
  return KNOWN_OMITTED.includes(field) ? field : 'other'
}

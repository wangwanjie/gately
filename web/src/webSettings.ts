// Web 服务全局设置的读取与提交（对应 /api/webservice/settings），站点页的全局设置弹窗与模块开关共用
import { api, type OAuthProvider } from './api'
import { oidcFromAPI, type OIDCSettings } from './oidc'
import { type AuthUser, fromAPI } from './sharedUsers'

export interface WebSettings {
  enable: boolean
  trustedProxies: string[] | null
  // lanCidrs 为全局额外视为内网的访客网段（如组网的 100.64.0.0/10）
  lanCidrs?: string[] | null
  // realIPFrom 为可信代理（CDN / WAF 回源地址段），为空不启用真实 IP；realIPHeaders 为按顺序查找的真实 IP 头
  realIPFrom: string[] | null
  realIPHeaders: string[] | null
  // realPortHeader 为可信代理写入访客源端口的请求头，为空表示代理不提供端口
  realPortHeader?: string
  // logRequestHeaders 为额外写入访问日志结构化字段（req.<小写头名>）的请求头名称列表
  logRequestHeaders?: string[] | null
  oauthCallbackBase: string
  oauthProviders: OAuthProvider[]
  autoBanSeconds: number
  authUsers: AuthUser[]
  ssoDomains: string[] | null
  oidc: OIDCSettings
  // selfServicePassword 为是否允许共享用户自助修改密码
  selfServicePassword: boolean
  // authMarkerKey 为认证标记密钥（双层 Gately 两端相同），已保存时为脱敏占位符
  authMarkerKey?: string
}

// fetchWebSettings 读取全局设置，旧配置中为 null 的列表与对象补默认值
export async function fetchWebSettings(): Promise<WebSettings> {
  const s = await api.get<
    Omit<WebSettings, 'oauthProviders' | 'authUsers' | 'oidc'> & { oauthProviders: OAuthProvider[] | null; authUsers: AuthUser[] | null; oidc?: Partial<OIDCSettings> | null }
  >('/api/webservice/settings')
  return { ...s, oauthProviders: s.oauthProviders ?? [], authUsers: fromAPI(s.authUsers), ssoDomains: s.ssoDomains ?? [], oidc: oidcFromAPI(s.oidc), selfServicePassword: !!s.selfServicePassword }
}

// settingsBody 生成全局设置的请求体：共享用户、单点登录域、自助改密与 OIDC 由认证用户页维护，
// 这里不提交，后端对省略的字段保留原值，避免对话框里的旧数据覆盖认证用户页刚保存的修改
export function settingsBody(s: WebSettings) {
  const { authUsers: _u, ssoDomains: _d, selfServicePassword: _p, oidc: _o, ...rest } = s
  return rest
}

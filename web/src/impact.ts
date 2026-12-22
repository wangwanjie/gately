// 引用与变更影响（管理体验第 5 阶段 5A）的数据结构与展示辅助：引用分析与证书影响都由后端计算，这里只做格式整理。

// site 的 key 为「监听key/站点key」，批量删除时多个站点用逗号连接（见 siteRefsKey）；
// notifyRule 没有引用方，影响为删除或停用后不再有任何规则推送的事件类型（ImpactInfo.uncovered）
// storage / rclone 为存储挂载与 rclone 挂载点：按 key 直接引用之外，还按目录推断（ImpactRef.field 为目录字段）
export type ImpactKind = 'waf' | 'listener' | 'channel' | 'cert' | 'site' | 'notifyRule' | 'storage' | 'rclone'
export type ImpactAction = 'delete' | 'disable'

export interface ImpactRef {
  module: string
  type: string
  key: string
  name: string
  parent?: string
  parentName?: string
  field: string
  enabled: boolean
  inferred?: boolean
  detail?: string
  effect: string
}

export interface CertSite {
  listener: string
  listenerName: string
  site: string
  siteName: string
  default?: boolean
  domain: string
  enabled: boolean
  alternative?: { key: string; name: string } | null
}

// ImpactInfo 是统一后的影响结果：对象引用（waf、监听、渠道）与证书影响的站点两类
export interface ImpactInfo {
  revision: string
  found: boolean
  contains: number
  unavailable: string[]
  refs: ImpactRef[]
  certSites: CertSite[]
  // uncovered 为删除或停用通知规则后不再有任何规则推送的事件类型
  uncovered: string[]
}

interface RefsResponse {
  revision: string
  found: boolean
  contains?: number
  unavailable?: string[]
  refs?: ImpactRef[]
  uncovered?: string[]
}

interface CertResponse {
  revision: string
  sites?: CertSite[]
}

export function refsUrl(kind: Exclude<ImpactKind, 'cert'>, key: string): string {
  return `/api/system/refs/${encodeURIComponent(kind)}/${encodeURIComponent(key)}`
}

export function certUrl(key: string): string {
  return `/api/webservice/cert-impact?cert=${encodeURIComponent(key)}`
}

// siteRefsKey 把要一起删除的站点转换为引用分析的 key：「监听key/站点key」，多个用逗号连接
export function siteRefsKey(refs: { listener: string; site: string }[]): string {
  return refs.map((r) => `${r.listener}/${r.site}`).join(',')
}

export function fromRefs(r: RefsResponse): ImpactInfo {
  return { revision: r.revision, found: r.found, contains: r.contains ?? 0, unavailable: r.unavailable ?? [], refs: r.refs ?? [], certSites: [], uncovered: r.uncovered ?? [] }
}

export function fromCert(r: CertResponse): ImpactInfo {
  return { revision: r.revision, found: true, contains: 0, unavailable: [], refs: [], certSites: r.sites ?? [], uncovered: [] }
}

// hasImpact 判断是否有需要提醒用户的内容
export function hasImpact(i: ImpactInfo): boolean {
  return i.refs.length > 0 || i.contains > 0 || i.certSites.length > 0 || i.uncovered.length > 0
}

// moduleLabelKey 返回模块名的文案键，未登记的模块用原始标识
export function moduleLabelKey(module: string): string | null {
  return ['waf', 'webservice', 'protoroute', 'portforward', 'notify', 'perf', 'storage', 'rclone', 'webdav', 'ftp', 'smb', 'fileusers', 'filebrowser', 'ssl', 'backup'].includes(module)
    ? `explain.impact.module.${module}`
    : null
}

// effectKey 返回影响说明的文案键，未知影响返回 null
// action 为 disable 时，站点相关的影响使用停用专用的说明（停用期间站点没有数据，重新启用后恢复）
export function effectKey(effect: string, action: ImpactAction = 'delete'): string | null {
  if (action === 'disable' && ['siteUnwatched', 'perfRuleIdle'].includes(effect)) {
    return `explain.impact.effectDisable.${effect}`
  }
  return ['wafBypass', 'targetLost', 'channelDropped', 'ruleSilent', 'siteUnwatched', 'perfRuleIdle', 'backupTargetLost', 'deployLost', 'dirShared', 'mountGone'].includes(effect)
    ? `explain.impact.effect.${effect}`
    : null
}

// 按目录推断的引用所在字段（文件服务用户目录、File Browser 来源、静态站点根目录、证书部署目录、存储挂载目录）
const PATH_FIELDS = ['root', 'mounts', 'sources', 'path', 'deploys']

// inferredKey 返回推断依据的文案键：目录推断显示「按目录推断」，其余为按目标地址推断
export function inferredKey(ref: Pick<ImpactRef, 'field' | 'inferred'>): string {
  return ref.inferred && PATH_FIELDS.includes(ref.field) ? 'explain.impact.inferredPath' : 'explain.impact.inferred'
}

// certLosesAll 统计删除或停用证书后没有备选证书的站点数（HTTPS 握手会失败）
export function certLosesAll(sites: CertSite[]): number {
  return sites.filter((s) => !s.alternative).length
}

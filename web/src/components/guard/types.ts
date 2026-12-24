// 入侵防护页面与子组件共用的接口类型（与 /api/guard/status 的返回一致）。

export interface FirewallStatus {
  enabled: boolean
  active: boolean
  reason?: string
  // backend 为写入规则的防火墙：nftables，或内核没有 nf_tables 时的 iptables（legacy + ipset）
  backend?: 'nftables' | 'iptables'
  error?: string
  version?: string
  dropped: Record<string, number>
  hits: Record<string, number>
  openPorts: number
  trapPorts: string
  trapSkipped: number[]
  // redirect 为诱饵端口与扫描检测的重定向规则（交给 Gately 确认握手）是否已写入
  redirect?: boolean
}

// 入侵防护白名单中一个域名的解析状态
export interface AllowHostStatus {
  host: string
  addresses: string[]
  updatedAt?: string
  error?: string
}

export interface GuardStatus {
  firewall: FirewallStatus
  bans: number
  userTrapPorts: number[]
  allowHosts: AllowHostStatus[]
  platform: { os: string; inDocker: boolean; journal: boolean; docker: boolean }
}

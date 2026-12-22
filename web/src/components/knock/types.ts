// 端口敲门页面与子组件共用的接口类型（与 /api/knock/status 的返回一致）。

export interface KnockGrant {
  addr: string
  rule: string
  ruleName: string
  until: string
  // ports 为写入防火墙的端口，只用于 Gately 自身入口的授权为空
  ports: string[]
  // source 为授权来源：spa（敲门报文）、web（在 Web 站点的放行入口登录）；addr 为网段时带前缀长度
  source?: string
  // identity 为敲门报文授权的身份名称（共享密钥为空）
  identity?: string
  // user、siteName 为网页登录放行的用户与入口站点
  user?: string
  site?: string
  siteName?: string
}

export interface KnockStatus {
  listening: boolean
  port: number
  listenError?: string
  openStatus?: string
  firewall: {
    needed: boolean
    active: boolean
    reason?: string
    error?: string
    backend?: string
    version?: string
    // noIPv6 为 true 时防火墙拦截只覆盖 IPv4
    noIPv6?: boolean
    ports: string[]
    dropped: number
    allowed: number
  }
  grants: KnockGrant[]
  counters: { accepted: number; rejected: number; ignored: number }
  os: string
  now: string
}

// 已发布端口的访问地址：解析端口文本、判断主机来源（远程引擎、绑定地址、当前管理域名）、处理 IPv6，
// 生成只含协议、主机与端口的地址（不带当前页面的路径、查询参数与管理入口参数）。纯函数。

export interface PortInfo {
  // 宿主机端口，0 表示未发布
  host: number
  container: number
  proto: string
  hostIp: string
}

// parsePortText 解析列表里的「8080→80/tcp」「80/tcp」形式
export function parsePortText(p: string): PortInfo | null {
  const m = /^(?:(\d+)→)?(\d+)\/(\w+)$/.exec(p.trim())
  if (!m) {
    return null
  }
  return { host: m[1] ? Number(m[1]) : 0, container: Number(m[2]), proto: m[3].toLowerCase(), hostIp: '' }
}

// engineHostOf 从 Docker 连接设置（tcp://、ssh://、http(s)://）取远程引擎主机；本机 unix/npipe 或未设置时返回空
export function engineHostOf(setting: string | undefined): string {
  const s = (setting ?? '').trim()
  if (!s || /^(unix|npipe):/i.test(s)) {
    return ''
  }
  try {
    const u = new URL(s.replace(/^tcp:/i, 'http:'))
    const h = u.hostname.replace(/^\[|\]$/g, '')
    return h === 'localhost' || h === '127.0.0.1' || h === '::1' ? '' : h
  } catch {
    return ''
  }
}

const ANY = new Set(['', '0.0.0.0', '::', '[::]'])
const LOOPBACK = /^(127\.|::1$|\[::1\]$|localhost$)/

export type HostSource = 'engine' | 'binding' | 'page'

export interface TargetHost {
  host: string
  source: HostSource
  // 端口只绑定在引擎主机的回环地址上，从浏览器所在机器多半访问不到
  loopback: boolean
}

// targetHost 选择访问主机：远程引擎优先，其次是明确的绑定地址，否则用当前管理页面的主机名
export function targetHost(opts: { engineHost: string; hostIp?: string; pageHost: string }): TargetHost {
  const ip = (opts.hostIp ?? '').trim()
  const loopback = LOOPBACK.test(ip)
  if (opts.engineHost) {
    return { host: opts.engineHost, source: 'engine', loopback }
  }
  if (!ANY.has(ip) && !loopback) {
    return { host: ip.replace(/^\[|\]$/g, ''), source: 'binding', loopback: false }
  }
  return { host: opts.pageHost, source: 'page', loopback }
}

// bracketHost IPv6 地址加方括号
export function bracketHost(h: string): string {
  const bare = h.replace(/^\[|\]$/g, '')
  return bare.includes(':') ? `[${bare}]` : bare
}

// portUrl 生成 http(s)://主机:端口/ 地址
export function portUrl(scheme: 'http' | 'https', host: string, port: number): string {
  return `${scheme}://${bracketHost(host)}:${port}/`
}

// safeUrl 校验用户编辑后的地址：只允许 http/https，去掉账号密码；不合法时返回 null
export function safeUrl(input: string): string | null {
  try {
    const u = new URL(input.trim())
    if (u.protocol !== 'http:' && u.protocol !== 'https:') {
      return null
    }
    u.username = ''
    u.password = ''
    return u.href
  } catch {
    return null
  }
}

// mappingText 复制用的映射说明，如「0.0.0.0:8080 → 80/tcp」；未发布时只有容器端口
export function mappingText(p: PortInfo): string {
  if (!p.host) {
    return `${p.container}/${p.proto}`
  }
  const ip = p.hostIp ? `${bracketHost(p.hostIp)}:` : ''
  return `${ip}${p.host} → ${p.container}/${p.proto}`
}

// canOpen 只有已发布的 TCP 端口可以用浏览器打开；UDP 与未发布端口只提供复制
export function canOpen(p: PortInfo): boolean {
  return p.proto === 'tcp' && p.host > 0
}

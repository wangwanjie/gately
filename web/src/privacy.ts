// 隐私展示：把文字中的内网 IP、端口目标与 URL 主机名换成掩码，纯函数，不依赖 Vue。
//
// 取舍：
// - 端口保留：端口是区分服务的主要线索（:8080 与 :443），本身不能定位机器，保留可读性。
// - IPv4 保留前两段（192.168.*.*）：能看出是内网哪个网段，又去掉具体主机；公网地址同样按此处理。
// - IPv6 只保留第一组（fd00:****）：IPv6 前缀即可定位到家庭或机构，只留第一组。
// - URL 的主机名整体替换为 ••••（域名后缀也不保留，后缀同样会暴露服务归属）；路径与端口保留，
//   URL 中的用户名密码一并去掉。
// - 不带协议的纯域名不处理：站点域名是标题本身，掩码只作用于副文字里的地址。

export const MASK_DOT = '••••'

// URL：协议 + 可选用户信息 + 主机（[IPv6] 或域名/IPv4）+ 可选端口
const urlRe = /\b([a-z][a-z0-9+.-]*):\/\/(?:[^\s/@]*@)?(\[[0-9a-f:.]*\]|[^\s/:?#\[\]@，。；、（）()<>"']+)(:\d{1,5})?/gi

// IPv6 候选：由冒号分隔的 0-4 位十六进制组，至少含两个冒号，两侧不能紧贴字母数字或冒号
const ipv6Re = /(?<![0-9A-Za-z:.])(\[)?([0-9A-Fa-f]{0,4}(?::[0-9A-Fa-f]{0,4}){2,7})(\])?(?![0-9A-Za-z:])/g

const ipv4Re = /(?<![\d.])(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})(?![\d]|\.\d)/g

// isIPv6 校验候选串是否为合法 IPv6（避免把 12:30:45 之类的时间当成地址）
export function isIPv6(s: string): boolean {
  if (!/^[0-9A-Fa-f:]+$/.test(s)) {
    return false
  }
  const dbl = s.split('::').length - 1
  if (dbl > 1 || s.includes(':::')) {
    return false
  }
  const groups = s.split(':')
  if (dbl === 0) {
    return groups.length === 8 && groups.every((g) => g.length >= 1 && g.length <= 4)
  }
  // 含 :: 时组数少于 8（空串来自 ::）
  return groups.filter(Boolean).length <= 7 && groups.every((g) => g.length <= 4)
}

// maskSensitive 掩码文字中的 IPv4、IPv6 与 URL 主机名；空串与不含地址的文字原样返回
export function maskSensitive(text: string): string {
  if (!text) {
    return ''
  }
  const urls: string[] = []
  // 先把 URL 换成占位符，避免后面的 IP 规则再处理主机部分
  let out = text.replace(urlRe, (_m, scheme: string, _host: string, port?: string) => {
    urls.push(`${scheme}://${MASK_DOT}${port ?? ''}`)
    return `\u0000${urls.length - 1}\u0000`
  })
  out = out.replace(ipv6Re, (m, lb: string | undefined, body: string, rb: string | undefined) => {
    if (!isIPv6(body)) {
      return m
    }
    const first = body.split(':')[0]
    return `${lb ?? ''}${first || ''}:${MASK_DOT}${rb ?? ''}`
  })
  out = out.replace(ipv4Re, (m, a: string, b: string, c: string, d: string) => {
    if ([a, b, c, d].some((x) => Number(x) > 255)) {
      return m
    }
    return `${Number(a)}.${Number(b)}.*.*`
  })
  return out.replace(/\u0000(\d+)\u0000/g, (_m, i: string) => urls[Number(i)])
}

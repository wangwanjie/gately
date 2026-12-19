// WireGuard 页面用到的纯函数，单独放在这里便于测试。

// parseV4 把 a.b.c.d 解析为 32 位整数，格式不对时返回 null
function parseV4(s: string): number | null {
  const m = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/.exec(s.trim())
  if (!m) {
    return null
  }
  let n = 0
  for (let i = 1; i <= 4; i++) {
    const b = Number(m[i])
    if (b > 255) {
      return null
    }
    n = n * 256 + b
  }
  return n
}

function formatV4(n: number): string {
  return [24, 16, 8, 0].map((s) => Math.floor(n / 2 ** s) % 256).join('.')
}

// splitList 按逗号与空白拆分列表
function splitList(s: string): string[] {
  return s.split(/[,\s]+/).filter((x) => x && !x.startsWith('#'))
}

// nextPeerAddress 按网卡地址（取第一个 IPv4 网段）分配下一个空闲的对端地址，写成 /32；
// 已被本机或其他对端占用的地址跳过。没有可用的 IPv4 网段或网段已满时返回空串。
export function nextPeerAddress(addresses: string, peerAllowed: string[]): string {
  let base = -1
  let bits = 0
  let self = -1
  for (const a of splitList(addresses)) {
    const [ip, len] = a.split('/')
    const n = parseV4(ip)
    const l = len === undefined ? 32 : Number(len)
    if (n === null || !(l >= 0 && l <= 30)) {
      continue
    }
    const size = 2 ** (32 - l)
    base = n - (n % size)
    bits = l
    self = n
    break
  }
  if (base < 0) {
    return ''
  }
  const used = new Set<number>([self])
  for (const list of peerAllowed) {
    for (const a of splitList(list)) {
      const [ip, len] = a.split('/')
      const n = parseV4(ip)
      if (n !== null && (len === undefined || len === '32')) {
        used.add(n)
      }
    }
  }
  const size = 2 ** (32 - bits)
  // 跳过网络地址与广播地址
  for (let i = 1; i < size - 1; i++) {
    if (!used.has(base + i)) {
      return `${formatV4(base + i)}/32`
    }
  }
  return ''
}

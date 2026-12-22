// 引擎错误的展示辅助：简短原因与脱敏后的技术详情（可复制给他人排查，不含口令与令牌）。纯函数。

// redactError 去掉错误文本里的口令、令牌与 URL 中的账号密码
export function redactError(msg: string): string {
  // 先处理 Bearer/Basic 凭据，再处理键值形式，避免「Authorization: Bearer xxx」只遮住 Bearer 一词
  return msg
    .replace(/(\w+:\/\/)[^\s/@:]+:[^\s/@]+@/g, '$1***:***@')
    .replace(/\b(Bearer|Basic)\s+[A-Za-z0-9._~+/=-]+/g, '$1 ***')
    .replace(/\b(password|passwd|pwd|token|secret|apikey|api_key)(\s*[=:]\s*)("?)[^\s"&,;]+/gi, '$1$2$3***')
}

// shortReason 取第一行并限制长度，作为提示区里的简短原因
export function shortReason(msg: string, max = 120): string {
  const line = msg.split(/\r?\n/).find((l) => l.trim()) ?? ''
  const s = line.trim()
  return s.length > max ? s.slice(0, max - 1) + '…' : s
}

// shortImage 把过长的镜像引用中间省略：保留仓库地址开头与镜像名、标签，digest 缩短到 12 位
export function shortImage(image: string, max = 40): string {
  // 没有标签的本地镜像只有镜像 ID（sha256:<64 位>），与 digest 一样缩短到 12 位
  let s = image.replace(/@sha256:([0-9a-f]{12})[0-9a-f]+/, '@sha256:$1').replace(/^sha256:([0-9a-f]{12})[0-9a-f]{20,}$/, 'sha256:$1')
  if (s.length <= max) {
    return s
  }
  const slash = s.lastIndexOf('/')
  if (slash < 0) {
    return s.slice(0, max - 1) + '…'
  }
  const tail = s.slice(slash + 1)
  const head = s.slice(0, s.indexOf('/'))
  if (head.length + tail.length + 2 <= max) {
    s = `${head}/…/${tail}`
    return s
  }
  // 镜像名与标签本身就很长时只保留它们
  return tail.length + 2 <= max ? `…/${tail}` : '…' + tail.slice(tail.length - max + 1)
}

// foldPorts 端口超过 limit 个时折叠：返回直接显示的部分与其余数量
export function foldPorts(ports: string[] | null | undefined, limit = 2): { shown: string[]; more: number } {
  const list = ports ?? []
  if (list.length <= limit) {
    return { shown: list, more: 0 }
  }
  return { shown: list.slice(0, limit), more: list.length - limit }
}

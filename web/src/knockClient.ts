// 端口敲门客户端配置的生成规则：fwknop 命令行与 ~/.fwknoprc 配置段（纯函数，供 KnockClientDialog 与单元测试使用）。

// 未设置敲门端口时 fwknop 的默认 UDP 端口
export const FWKNOP_DEFAULT_PORT = 62201

export interface KnockClientRule {
  key: string
  name: string
  user: string
  hmacType: string
  sharedKeyOff?: boolean
  identities?: { id?: string; name: string; enable: boolean }[]
}

export interface KnockClientOptions {
  server: string
  // via 为发送方式：udp 发往敲门端口，tcp 发往指定 TCP 端口
  via: 'udp' | 'tcp' | string
  port: number
  // addr 为放行地址：resolve 由客户端查询公网地址，source 取报文源地址，fixed 为 fixed 字段的固定地址
  addr: 'resolve' | 'source' | 'fixed' | string
  fixed: string
  ports: string[]
}

export interface KnockKeys {
  encKey: string
  hmacKey: string
}

// shellQuote 为命令行参数加单引号：只含安全字符（包括 base64 的 + / =）时原样输出，否则用单引号包住
export function shellQuote(s: string): string {
  return /^[A-Za-z0-9_./:+=@%-]+$/.test(s) ? s : `'${s.replace(/'/g, `'\\''`)}'`
}

function slug(s: string): string {
  return s.toLowerCase().replace(/[^a-z0-9-]+/g, '-').replace(/^-+|-+$/g, '')
}

// stanzaName 为 .fwknoprc 中的配置段名称，只保留字母数字与连字符；
// 选了身份时加上身份名称，同一台电脑保存多个身份的配置段时不会重名
export function stanzaName(r: KnockClientRule | undefined, identity: string): string {
  let name = 'gately-' + (slug(r?.name ?? '') || r?.key || 'knock')
  const id = identity ? r?.identities?.find((x) => x.id === identity) : undefined
  if (id) {
    name += '-' + (slug(id.name) || id.id)
  }
  return name
}

// buildCommand 生成 fwknop 命令行；密钥由服务端规范化为标准 base64，仍按参数加引号，防止手改配置带入空白或特殊字符
export function buildCommand(r: KnockClientRule, k: KnockKeys, o: KnockClientOptions): string {
  const args = ['fwknop', '-A', o.ports.join(','), '-D', shellQuote(o.server.trim()), '-p', String(o.port)]
  if (o.via === 'tcp') {
    args.push('-P', 'tcp')
  }
  if (o.addr === 'resolve') {
    args.push('-R')
  } else if (o.addr === 'source') {
    args.push('-s')
  } else {
    args.push('-a', shellQuote(o.fixed.trim()))
  }
  if (r.user) {
    args.push('-U', shellQuote(r.user))
  }
  args.push('--use-hmac', '--key-base64-rijndael', shellQuote(k.encKey), '--key-base64-hmac', shellQuote(k.hmacKey))
  if (r.hmacType !== 'sha256') {
    args.push('--hmac-digest-type', r.hmacType)
  }
  return args.join(' ')
}

// buildRc 生成 ~/.fwknoprc 配置段
export function buildRc(r: KnockClientRule, k: KnockKeys, o: KnockClientOptions, stanza: string): string {
  const lines = [`[${stanza}]`, `SPA_SERVER          ${o.server.trim()}`, `SPA_SERVER_PORT     ${o.port}`, `ACCESS              ${o.ports.join(',')}`]
  if (o.via === 'tcp') {
    lines.push('SPA_SERVER_PROTO    tcp')
  }
  if (o.addr === 'resolve') {
    lines.push('ALLOW_IP            resolve')
  } else if (o.addr === 'source') {
    lines.push('ALLOW_IP            source')
  } else {
    lines.push(`ALLOW_IP            ${o.fixed.trim()}`)
  }
  if (r.user) {
    lines.push(`SPOOF_USER          ${r.user}`)
  }
  lines.push(`KEY_BASE64          ${k.encKey}`, `HMAC_KEY_BASE64     ${k.hmacKey}`, 'USE_HMAC            Y')
  if (r.hmacType !== 'sha256') {
    lines.push(`HMAC_DIGEST_TYPE    ${r.hmacType.toUpperCase()}`)
  }
  return lines.join('\n')
}

// clientKeyChoices 返回规则可生成客户端配置的密钥：未停用的共享密钥（value 为空）与启用的身份
export function clientKeyChoices(r: KnockClientRule | undefined, sharedLabel: string): { value: string; label: string }[] {
  if (!r) {
    return []
  }
  const out: { value: string; label: string }[] = []
  if (!r.sharedKeyOff) {
    out.push({ value: '', label: sharedLabel })
  }
  for (const id of r.identities ?? []) {
    if (id.enable && id.id) {
      out.push({ value: id.id, label: id.name })
    }
  }
  return out
}

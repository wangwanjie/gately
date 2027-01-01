// 仅 Passkey 登录（共享用户不能再用密码登录）开启前后需要提醒管理员的用户与站点

// PasskeySite 为判断所需的站点字段，与后端 webservice.UserSite 对应
export interface PasskeySite {
  domains: string[] | null
  default: boolean
  webAuth: boolean
  basicAuth: boolean
}

// isIP 判断域名栏填写的是否为 IP 地址（IPv4，或可带方括号的 IPv6）
function isIP(d: string): boolean {
  return /^\d{1,3}(\.\d{1,3}){3}$/.test(d) || d.includes(':')
}

// passkeySupported 判断站点能否使用 Passkey：与后端 passkeyHostAllowed 一致，需要至少一个精确域名，默认站点、
// 通配域名与 IP 都不行；登录页由网页认证提供，只开启基本认证的站点没有。两种认证都没开启时，保存后会自动开启网页认证
export function passkeySupported(s: PasskeySite): boolean {
  if (s.default || (s.basicAuth && !s.webAuth)) {
    return false
  }
  return (s.domains ?? []).some((d) => d !== '' && !/[*{}]/.test(d) && !isIP(d))
}

// usersWithoutPasskey 返回还没有注册任何 Passkey 的用户名
export function usersWithoutPasskey(users: { name: string; passkeys?: unknown[] }[]): string[] {
  return users.filter((u) => u.name && !u.passkeys?.length).map((u) => u.name)
}

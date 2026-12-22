// 端口敲门规则编辑表单的纯函数（供 Knock.vue 与单元测试使用）。

// 新建规则的默认值：HMAC-SHA256、客户端最长可请求 300 秒、不指定用户名
export const KNOCK_DEFAULT_HMAC = 'sha256'
export const KNOCK_DEFAULT_MAX_TIMEOUT = 300

interface KnockAdvanced {
  hmacType: string
  maxTimeout: number
  user: string
}

// knockAdvancedDiffs 返回高级设置（HMAC 算法、最长时长、用户名）是否与默认值不同
export function knockAdvancedDiffs(r: KnockAdvanced): boolean[] {
  return [r.hmacType !== KNOCK_DEFAULT_HMAC, r.maxTimeout !== KNOCK_DEFAULT_MAX_TIMEOUT, r.user.trim() !== '']
}

// knockMaxTimeoutOk 与后端一致：最长时长为 0（不允许客户端请求更长）或不小于放行时长
export function knockMaxTimeoutOk(r: { timeout: number; maxTimeout: number }): boolean {
  return !(r.maxTimeout > 0 && r.maxTimeout < r.timeout)
}

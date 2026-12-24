// 设置页（全局设置）的纯函数：规范化、变动检测、按分区统计未保存项、合并保存。
// 不依赖 Vue 与接口，便于在 node --test 中直接测试（tests/settingsForm.test.mjs）。
import type { ModuleOption, SystemSettings, ThirdLogin } from './api'

// 只读字段：由后端计算，界面不修改，比较与合并时忽略
const READONLY_KEYS = new Set(['restartRequired', 'modules', 'gatewayAvailable'])

// normalizedLogin 把后端的空列表（序列化为 null）统一成数组，便于编辑与比较
export function normalizedLogin(t?: Partial<ThirdLogin> | null): ThirdLogin {
  return {
    enable: t?.enable ?? false,
    callbackBase: t?.callbackBase ?? '',
    providers: t?.providers ?? [],
    allowed: t?.allowed ?? [],
    skipTotp: t?.skipTotp ?? false,
  }
}

// normalizeSettings 返回用于比较的规范化副本：空列表转数组、模块列表排序、去掉只读的重启标志
export function normalizeSettings(s: SystemSettings): SystemSettings {
  return {
    ...s,
    dnsServers: s.dnsServers ?? [],
    trustedProxies: s.trustedProxies ?? [],
    thirdLogin: normalizedLogin(s.thirdLogin),
    disabledModules: [...(s.disabledModules ?? [])].sort(),
    restartRequired: false,
  }
}

// editableSettings 是载入表单时的形态：列表字段统一为数组，其余原样保留
export function editableSettings(s: SystemSettings): SystemSettings {
  return { ...s, dnsServers: s.dnsServers ?? [], disabledModules: s.disabledModules ?? [], thirdLogin: normalizedLogin(s.thirdLogin) }
}

// changedKeys 返回 current 相对 saved 有变动的顶层字段（按规范化后的值比较，忽略只读字段）
export function changedKeys(saved: SystemSettings, current: SystemSettings): string[] {
  const a = normalizeSettings(saved) as unknown as Record<string, unknown>
  const b = normalizeSettings(current) as unknown as Record<string, unknown>
  const keys = new Set([...Object.keys(a), ...Object.keys(b)])
  const out: string[] = []
  for (const k of keys) {
    if (READONLY_KEYS.has(k)) {
      continue
    }
    if (JSON.stringify(a[k]) !== JSON.stringify(b[k])) {
      out.push(k)
    }
  }
  return out.sort()
}

// mergeChanged 生成要提交的设置：只把本页改过的字段写到服务端最新值上。
// 设置页打开期间，其他页面（日志设置、更新设置等）可能改过同一份全局设置，
// 直接提交整份表单会把那些修改覆盖回旧值；接口仍收整份对象，数据结构不变。
export function mergeChanged(saved: SystemSettings, current: SystemSettings, latest: SystemSettings): SystemSettings {
  const out = { ...latest } as unknown as Record<string, unknown>
  const cur = current as unknown as Record<string, unknown>
  for (const k of changedKeys(saved, current)) {
    out[k] = cur[k]
  }
  return out as unknown as SystemSettings
}

// 设置页各分区包含的字段，用于在锚点导航与页签上标出未保存的分区
export const SECTION_FIELDS: Record<string, string[]> = {
  'sec-loginprotect': ['sessionHours', 'totpTrustDays', 'maxLoginFailures', 'lockMinutes', 'loginGlobalLimit'],
  'sec-thirdlogin': ['thirdLogin'],
  'sec-listen': ['listen', 'httpsListen', 'forceHTTPS', 'confirmTimeout'],
  'sec-restrict': ['safePath', 'lanOnly', 'gatewaySSO', 'disableProxyHeaders', 'trustedProxies', 'assumeProxyHttps', 'denyMode', 'denyStatus', 'denyPage'],
  'sec-network': ['dnsServers', 'restrictOutbound', 'timeZone', 'language'],
  'sec-runtime': ['gcPercent', 'maxProcs'],
  'sec-modules': ['disabledModules'],
}

// dirtySections 把变动字段映射为分区锚点；不属于任何分区的字段忽略
export function dirtySections(keys: string[], map: Record<string, string[]> = SECTION_FIELDS): string[] {
  const set = new Set(keys)
  return Object.entries(map)
    .filter(([, fields]) => fields.some((f) => set.has(f)))
    .map(([id]) => id)
}

// entryPathOf 把安全入口规范成以 / 开头的路径，空值返回空串
export function entryPathOf(safePath: string | undefined): string {
  const p = (safePath ?? '').trim()
  if (!p) {
    return ''
  }
  return p.startsWith('/') ? p : '/' + p
}

// formatKB 按 0.1 KB 向上取整，刚超出上限时不会显示成与上限相同的数值
export function formatKB(n: number): string {
  if (n < 1024) {
    return `${n} B`
  }
  return `${(Math.ceil((n / 1024) * 10) / 10).toFixed(1).replace(/\.0$/, '')} KB`
}

// denyWarningKeys 返回所选未授权响应方式的边界提示（文案键）：入口输错时不再有提示、端口本身仍然开放等
export function denyWarningKeys(f: Pick<SystemSettings, 'denyMode' | 'safePath' | 'forceHTTPS' | 'lanOnly'> | undefined): string[] {
  if (!f || !f.denyMode) {
    return []
  }
  const out: string[] = []
  const hasEntry = !!(f.safePath ?? '').trim()
  if (hasEntry) {
    out.push('settings.restrict.deny.warnEntry')
    // 入口 Cookie 在 HTTPS 下写入带 Secure，http:// 请求不带它，隐藏方式下拦截先于强制 HTTPS 跳转
    if (f.forceHTTPS) {
      out.push('settings.restrict.deny.warnHttp')
    }
  }
  if (f.denyMode === 'close' || f.denyMode === 'drop') {
    out.push('settings.restrict.deny.warnPort')
  }
  if (!hasEntry && !f.lanOnly) {
    out.push('settings.restrict.deny.warnNoTrigger')
  }
  return out
}

// toggleModuleIds 返回切换模块后的关闭列表（已排序）；开启时连同它依赖的模块逐层一起开启
export function toggleModuleIds(disabled: string[] | null | undefined, modules: Pick<ModuleOption, 'id' | 'requires'>[] | undefined, id: string, on: boolean): string[] {
  const off = new Set(disabled ?? [])
  if (on) {
    // 依赖可能是多级的，逐层开启；seen 防止循环依赖时死循环
    const seen = new Set<string>()
    const stack = [id]
    while (stack.length) {
      const cur = stack.pop() as string
      if (seen.has(cur)) {
        continue
      }
      seen.add(cur)
      off.delete(cur)
      stack.push(...(modules?.find((m) => m.id === cur)?.requires ?? []))
    }
  } else {
    off.add(id)
  }
  return [...off].sort()
}

// lockedByIds 返回仍依赖该模块且处于开启状态的模块 ID，非空时不能关闭
export function lockedByIds(disabled: string[] | null | undefined, modules: Pick<ModuleOption, 'id' | 'requires'>[] | undefined, id: string): string[] {
  const off = disabled ?? []
  return (modules ?? []).filter((m) => !off.includes(m.id) && (m.requires ?? []).includes(id)).map((m) => m.id)
}

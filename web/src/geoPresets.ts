// 常用国家/地区与 ASN 编号本地预设（无任何外部下载源硬编码）。

export const COMMON_COUNTRY_CODES = [
  'CN', 'HK', 'MO', 'TW', 'SG', 'JP', 'KR', 'US', 'CA', 'GB',
  'DE', 'FR', 'NL', 'CH', 'SE', 'FI', 'PL', 'RU', 'UA', 'TR',
  'IN', 'VN', 'TH', 'MY', 'ID', 'PH', 'AU', 'NZ', 'BR', 'AE',
]

// countryGroupCodes 为快捷分组预设
export const COUNTRY_QUICK_GROUPS: { id: 'cn' | 'greaterChina' | 'sea'; codes: string[] }[] = [
  { id: 'cn', codes: ['CN'] },
  { id: 'greaterChina', codes: ['CN', 'HK', 'MO', 'TW'] },
  { id: 'sea', codes: ['SG', 'MY', 'TH', 'VN', 'ID', 'PH'] },
]

// countryLabel 用浏览器内置 Intl.DisplayNames 生成当前语言的国家名，不支持时仅显示代码
export function countryLabel(code: string, locale: string): string {
  const upper = code.trim().toUpperCase()
  try {
    const dn = new Intl.DisplayNames([locale], { type: 'region' })
    const name = dn.of(upper)
    if (name && name !== upper) {
      return `${name} (${upper})`
    }
  } catch {
    // 忽略旧环境不支持
  }
  return upper
}

export interface ASNPreset {
  number: number
  org: string
}

export const COMMON_ASN_PRESETS: ASNPreset[] = [
  { number: 15169, org: 'Google' },
  { number: 396982, org: 'Google Cloud' },
  { number: 13335, org: 'Cloudflare' },
  { number: 16509, org: 'Amazon AWS' },
  { number: 8075, org: 'Microsoft Azure' },
  { number: 45102, org: 'Alibaba Cloud' },
  { number: 132203, org: 'Tencent Cloud' },
  { number: 24940, org: 'Hetzner' },
  { number: 14061, org: 'DigitalOcean' },
  { number: 16276, org: 'OVH' },
  { number: 63949, org: 'Akamai / Linode' },
  { number: 4134, org: 'China Telecom (163)' },
  { number: 4837, org: 'China Unicom' },
  { number: 9808, org: 'China Mobile' },
]

// parseASNToken 支持用户输入 15169 或 AS15169 / as15169
export function parseASNToken(raw: string | number): number | null {
  if (typeof raw === 'number') {
    return Number.isInteger(raw) && raw > 0 ? raw : null
  }
  const s = raw.trim().toUpperCase().replace(/^AS/, '')
  if (!/^\d+$/.test(s)) {
    return null
  }
  const n = Number(s)
  return Number.isSafeInteger(n) && n > 0 ? n : null
}

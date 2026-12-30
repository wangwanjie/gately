// 国家/地区与 ASN 多选框的选项、预设与输入解析。
import { countryName } from './ipGeo.ts'

// COMMON_COUNTRY_CODES 为常用国家/地区，没有输入关键词时排在最前
const COMMON_COUNTRY_CODES = 'CN HK MO TW SG JP KR US CA GB DE FR NL CH SE FI PL RU UA TR IN VN TH MY ID PH AU NZ BR AE'.split(' ')

// OTHER_COUNTRY_CODES 为 ISO 3166-1 其余代码，另含 GeoIP 库使用的 XK（科索沃）
const OTHER_COUNTRY_CODES = (
  'AD AF AG AI AL AM AO AQ AR AS AT AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BS BT BV BW BY BZ CC CD CF CG CI CK CL CM CO CR CU CV CW CX CY CZ ' +
  'DJ DK DM DO DZ EC EE EG EH ER ES ET FJ FK FM FO GA GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HM HN HR HT HU IE IL IM IO IQ IR IS IT JE JM JO ' +
  'KE KG KH KI KM KN KP KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MP MQ MR MS MT MU MV MW MX MZ NA NC NE NF NG NI NO NP NR NU ' +
  'OM PA PE PF PG PK PM PN PR PS PT PW PY QA RE RO RS RW SA SB SC SD SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TJ TK TL TM TN TO TT TV TZ ' +
  'UG UM UY UZ VA VC VE VG VI VU WF WS XK YE YT ZA ZM ZW'
).split(' ')

export const COUNTRY_CODES = [...COMMON_COUNTRY_CODES, ...OTHER_COUNTRY_CODES]

// COUNTRY_QUICK_GROUPS 为快捷分组预设
export const COUNTRY_QUICK_GROUPS: { id: 'cn' | 'greaterChina' | 'sea'; codes: string[] }[] = [
  { id: 'cn', codes: ['CN'] },
  { id: 'greaterChina', codes: ['CN', 'HK', 'MO', 'TW'] },
  { id: 'sea', codes: ['SG', 'MY', 'TH', 'VN', 'ID', 'PH'] },
]

export interface SelectOption {
  value: string
  label: string
}

// countryLabel 返回「国家名 (代码)」，浏览器不支持国家名称时只显示代码
export function countryLabel(code: string, locale: string): string {
  const name = countryName(code, locale)
  return name && name !== code ? `${name} (${code})` : code
}

// splitTokens 按逗号（含全角）、分号、顿号与空白拆分输入
function splitTokens(raw: string): string[] {
  return raw.split(/[,，;；、\s]+/).filter(Boolean)
}

// parseCountryList 解析「CN, hk US」这样的国家代码列表；含有不是两位字母的内容时返回 null
export function parseCountryList(raw: string): string[] | null {
  const codes = splitTokens(raw).map((s) => s.toUpperCase())
  if (codes.length === 0 || codes.some((c) => !/^[A-Z]{2}$/.test(c))) {
    return null
  }
  return [...new Set(codes)]
}

// countryOptions 返回关键词对应的国家选项。代码完全一致的排在最前（回车即选中），其次是名称或代码包含关键词的；
// 输入多个代码时给出一个合并选项，选中后一次加入全部。没有关键词时末尾附上不在列表中的已选代码；
// 有关键词时只列匹配项，否则没有匹配时回车会取消已选的国家。
export function countryOptions(query: string, selected: string[], locale: string): SelectOption[] {
  const q = query.trim()
  const option = (code: string) => ({ value: code, label: countryLabel(code, locale) })
  const out: SelectOption[] = []
  const typed = q ? parseCountryList(q) : null
  if (typed) {
    // 只输入一个代码时用普通选项；库中可能有列表之外的代码，两位字母都允许加入
    out.push(typed.length === 1 ? option(typed[0]) : { value: typed.join(','), label: typed.join(', ') })
  }
  const needle = q.toLowerCase()
  for (const code of COUNTRY_CODES) {
    const o = option(code)
    if (!out.some((x) => x.value === code) && (!needle || o.label.toLowerCase().includes(needle))) {
      out.push(o)
    }
  }
  return q ? out : withSelected(out, selected, option)
}

// withSelected 补上不在选项中的已选值
function withSelected(options: SelectOption[], selected: string[], option: (v: string) => SelectOption): SelectOption[] {
  const seen = new Set(options.map((o) => o.value))
  return [...options, ...selected.filter((v) => !seen.has(v)).map(option)]
}

export interface ASNItem {
  number: number
  org: string
}

// COMMON_ASN_PRESETS 为没有输入关键词时展示的常见云厂商与运营商
export const COMMON_ASN_PRESETS: ASNItem[] = [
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

// parseASNList 解析「15169, AS13335」这样的编号列表；含有无效编号时返回 null。编号为 32 位无符号整数且大于 0
export function parseASNList(raw: string): number[] | null {
  const out: number[] = []
  for (const s of splitTokens(raw)) {
    const m = /^(?:AS)?(\d{1,10})$/i.exec(s)
    const n = m ? Number(m[1]) : 0
    if (n < 1 || n > 0xffffffff) {
      return null
    }
    if (!out.includes(n)) {
      out.push(n)
    }
  }
  return out.length ? out : null
}

// asnText 返回「AS15169 · Google LLC」：组织名取自 orgs，没有时用常见预设的名称，都没有时只有编号
export function asnText(v: string, orgs: Record<string, string>): string {
  const org = orgs[v] || COMMON_ASN_PRESETS.find((p) => String(p.number) === v)?.org
  return org ? `AS${v} · ${org}` : `AS${v}`
}

// asnOptions 返回关键词对应的 ASN 选项：输入的编号排在最前（可以直接回车加入库中没有的编号），
// 然后是数据库检索结果 found（尚未返回或没有导入数据库时为空）与匹配的常见预设。orgs 为已查到的组织名，selected 的处理同 countryOptions。
export function asnOptions(query: string, found: ASNItem[], selected: string[], orgs: Record<string, string>): SelectOption[] {
  const q = query.trim()
  const names = { ...orgs }
  for (const f of found) {
    names[String(f.number)] ||= f.org
  }
  const option = (v: string) => ({ value: v, label: asnText(v, names) })
  const out: SelectOption[] = []
  const typed = q ? parseASNList(q) : null
  if (typed) {
    out.push(typed.length === 1 ? option(String(typed[0])) : { value: typed.join(','), label: typed.map((n) => `AS${n}`).join(', ') })
  }
  const needle = q.toLowerCase()
  const add = (v: string) => {
    if (!out.some((x) => x.value === v)) {
      out.push(option(v))
    }
  }
  for (const f of found) {
    add(String(f.number))
  }
  for (const p of COMMON_ASN_PRESETS) {
    const v = String(p.number)
    if (!needle || `${option(v).label} ${p.org}`.toLowerCase().includes(needle)) {
      add(v)
    }
  }
  return q ? out : withSelected(out, selected, option)
}

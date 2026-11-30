// 概览页赞助提示的显示规则（纯函数，便于单元测试）。
// 记录只存在浏览器 localStorage，不上报任何数据。

// localStorage 键：首次打开管理界面的时间（毫秒）与关闭记录（JSON：{version, at, forever}）
export const SPONSOR_FIRST_KEY = 'gately-sponsor-first'
export const SPONSOR_DISMISS_KEY = 'gately-sponsor-dismiss'

const DAY = 24 * 60 * 60 * 1000
// 用满 30 天才首次提示，刚安装的用户不打扰
export const SPONSOR_FIRST_DELAY = 30 * DAY
// 关闭后至少隔 60 天，且升级过版本才再提示一次；发版频繁，不能每个版本都提示
export const SPONSOR_REPEAT_GAP = 60 * DAY

export interface SponsorDismiss {
  version?: string
  at?: number
  // 点了「我已赞助」：不再提示
  forever?: boolean
}

export function parseDismiss(raw: string): SponsorDismiss {
  try {
    const v = JSON.parse(raw || '{}')
    return v && typeof v === 'object' ? (v as SponsorDismiss) : {}
  } catch {
    // 记录损坏时当作没有关闭过
    return {}
  }
}

// showSponsor 判断是否显示赞助提示：
// 未知版本或开发版不提示；用满 30 天后首次提示；关闭后，升级到新版本且距上次关闭满 60 天再提示一次
export function showSponsor(st: { version: string; first: number; dismiss: string; now: number }): boolean {
  if (!st.version || st.version === 'dev') {
    return false
  }
  if (!(st.first > 0) || st.now - st.first < SPONSOR_FIRST_DELAY) {
    return false
  }
  const d = parseDismiss(st.dismiss)
  if (d.forever) {
    return false
  }
  if (typeof d.at !== 'number') {
    return true
  }
  return d.version !== st.version && st.now - d.at >= SPONSOR_REPEAT_GAP
}

// sponsorUrl 返回官网对应语言的赞助页：简体中文在根路径，其他语言带语言前缀
export function sponsorUrl(locale: string): string {
  return locale === 'zh-CN' ? 'https://gately.cn/sponsor' : `https://gately.cn/${locale}/sponsor`
}

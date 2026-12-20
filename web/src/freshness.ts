// 轮询数据的新鲜度判断（纯函数，便于单测）：以最后一次成功刷新的时间为准，
// 超过两个轮询周期没有成功刷新即标记为延迟；浏览器离线时单独标记。

// STALE_PERIODS 为判定延迟的轮询周期数
export const STALE_PERIODS = 2

export type FreshnessLevel = 'fresh' | 'stale' | 'offline' | 'pending'

export interface FreshnessState {
  level: FreshnessLevel
  // ageMs 为距最后成功刷新的毫秒数，尚未成功刷新时为 -1
  ageMs: number
}

// freshness 计算新鲜度：
// - 尚未成功刷新过：离线时为 offline，否则为 pending（首次加载中，不提示延迟）；
// - 离线：offline；
// - 距最后成功刷新超过 STALE_PERIODS 个周期：stale；否则 fresh。
// 时钟回拨（now 早于 lastOk）按刚刚刷新处理，避免误报。
export function freshness(lastOk: number, now: number, intervalMs: number, online: boolean): FreshnessState {
  if (lastOk <= 0) {
    return { level: online ? 'pending' : 'offline', ageMs: -1 }
  }
  const ageMs = Math.max(0, now - lastOk)
  if (!online) {
    return { level: 'offline', ageMs }
  }
  if (intervalMs > 0 && ageMs > intervalMs * STALE_PERIODS) {
    return { level: 'stale', ageMs }
  }
  return { level: 'fresh', ageMs }
}

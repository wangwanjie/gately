// 端口敲门运行状态的纯函数（KnockStatusPanel 与单元测试使用）。

// remainSeconds 按服务器时间计算授权剩余秒数：offset 为服务器时间减本地时间（毫秒），已过期返回 0，无效时间返回 0
export function remainSeconds(until: string, nowMs: number, offset: number): number {
  const end = new Date(until).getTime()
  if (Number.isNaN(end)) {
    return 0
  }
  return Math.max(0, Math.round((end - nowMs - offset) / 1000))
}

// remainUnit 把剩余秒数拆成显示单位：hm 为时分，ms 为分秒，s 为秒
export function remainUnit(sec: number): { unit: 'hm'; h: number; m: number } | { unit: 'ms'; m: number; s: number } | { unit: 's'; s: number } {
  if (sec >= 3600) {
    return { unit: 'hm', h: Math.floor(sec / 3600), m: Math.floor((sec % 3600) / 60) }
  }
  if (sec >= 60) {
    return { unit: 'ms', m: Math.floor(sec / 60), s: sec % 60 }
  }
  return { unit: 's', s: sec }
}

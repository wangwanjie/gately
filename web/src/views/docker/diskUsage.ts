// 「空间构成」卡片的口径计算：和 docker system df 一致使用十进制单位，所有占比用同一单位相除。
import type { DiskItem, DiskUsage } from './types'

export type DiskKey = 'images' | 'containers' | 'volumes' | 'buildCache'

export interface DiskRow {
  key: DiskKey
  item: DiskItem
  // 该类型占 Docker 总占用的百分比
  share: number
  // 该类型中可回收部分的百分比
  reclaimPct: number
  // 卷里可能是真实数据，不计入「可安全回收」，清理前必须逐个确认
  needConfirm: boolean
}

export interface DiskSummary {
  rows: DiskRow[]
  total: number
  // 镜像 + 容器 + 构建缓存的可回收量，不含卷
  safeReclaimable: number
  // 卷里未被引用的部分，需要用户确认后才能删除
  volumeReclaimable: number
}

const KEYS: DiskKey[] = ['images', 'containers', 'volumes', 'buildCache']

export function formatSI(n: number): string {
  if (!(n > 0)) {
    return '0 B'
  }
  const units = ['B', 'kB', 'MB', 'GB', 'TB']
  let i = 0
  let v = n
  while (v >= 1000 && i < units.length - 1) {
    v /= 1000
    i++
  }
  return `${i === 0 ? v : v < 10 ? v.toFixed(2) : v.toFixed(1)} ${units[i]}`
}

function ratio(part: number, whole: number): number {
  return whole > 0 ? Math.min(100, (Math.max(part, 0) / whole) * 100) : 0
}

export function summarize(d: DiskUsage): DiskSummary {
  const total = KEYS.reduce((s, k) => s + Math.max(d[k].size, 0), 0)
  const rows = KEYS.map((key) => ({
    key,
    item: d[key],
    share: ratio(d[key].size, total),
    reclaimPct: ratio(d[key].reclaimable, d[key].size),
    needConfirm: key === 'volumes',
  }))
  const safeReclaimable = rows.filter((r) => !r.needConfirm).reduce((s, r) => s + Math.max(r.item.reclaimable, 0), 0)
  return { rows, total, safeReclaimable, volumeReclaimable: Math.max(d.volumes.reclaimable, 0) }
}

// 磁盘水位：已用占总量的百分比，总量未知时为 undefined。
export function diskLevel(d: DiskUsage): number | undefined {
  const disk = d.disk
  return disk && disk.total > 0 ? ratio(disk.used, disk.total) : undefined
}

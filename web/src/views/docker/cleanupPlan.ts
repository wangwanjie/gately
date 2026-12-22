// 资源清理的名单与复核：逐项确认的删除只传确认过的名称，执行前再次核对引用，结果分已删除、跳过与失败。纯函数。
import type { UnusedVolume, VolumeView } from './types'

// isAnonymousVolume 匿名卷的名称是 64 位十六进制
export function isAnonymousVolume(name: string): boolean {
  return /^[0-9a-f]{64}$/.test(name)
}

// unusedFromVolumes 从卷列表取当前没有容器引用的卷（大小未知时为 -1）
export function unusedFromVolumes(list: VolumeView[]): UnusedVolume[] {
  return list.filter((v) => !v.refCount && !(v.usedBy ?? []).length).map((v) => ({ name: v.name, size: v.size ?? -1, anonymous: isAnonymousVolume(v.name) }))
}

export type SkipReason = 'inUse' | 'gone'

export interface Recheck {
  // 仍然没有引用、可以删除的卷
  keep: string[]
  skipped: { name: string; reason: SkipReason }[]
}

// recheckVolumes 执行前用最新的卷列表复核：确认期间被容器引用的跳过，已不存在的也跳过
export function recheckVolumes(names: string[], fresh: VolumeView[]): Recheck {
  const byName = new Map(fresh.map((v) => [v.name, v]))
  const out: Recheck = { keep: [], skipped: [] }
  for (const n of names) {
    const v = byName.get(n)
    if (!v) {
      out.skipped.push({ name: n, reason: 'gone' })
    } else if (v.refCount > 0 || (v.usedBy ?? []).length > 0) {
      out.skipped.push({ name: n, reason: 'inUse' })
    } else {
      out.keep.push(n)
    }
  }
  return out
}

export interface CleanupResult {
  deleted: string[]
  // 按删除前的大小估算释放的空间；大小未知的不计入，estimated 标明口径
  freed: number
  estimated: boolean
  skipped: { name: string; reason: SkipReason }[]
  failed: { name: string; error: string }[]
}

// summarizeCleanup 汇总一次逐项删除的结果
export function summarizeCleanup(deleted: string[], failed: { name: string; error: string }[], skipped: { name: string; reason: SkipReason }[], sizes: Map<string, number>): CleanupResult {
  let freed = 0
  let estimated = false
  for (const n of deleted) {
    const s = sizes.get(n) ?? -1
    if (s >= 0) {
      freed += s
    } else {
      estimated = true
    }
  }
  return { deleted, freed, estimated, skipped, failed }
}

// danglingEstimate 按当前镜像列表估算悬空镜像的数量与大小（全局清理以引擎实际结果为准）
export function danglingEstimate(list: { dangling: boolean; size: number; containers: number }[]): { count: number; size: number } {
  let count = 0
  let size = 0
  for (const im of list) {
    if (im.dangling && im.containers <= 0) {
      count++
      size += Math.max(0, im.size)
    }
  }
  return { count, size }
}

// unusedNetworkEstimate 按当前网络列表估算未被容器使用的自定义网络数量（内置网络受保护，不在清理范围）
export function unusedNetworkEstimate(list: { builtin: boolean; containers: unknown[] | null }[]): number {
  return list.filter((n) => !n.builtin && !(n.containers ?? []).length).length
}

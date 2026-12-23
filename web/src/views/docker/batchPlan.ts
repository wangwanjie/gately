// 批量升级的名单计算：勾选范围、确认时冻结的 ID 清单、提交前的复核都在这里，组件只负责展示。
// 纯函数，不依赖界面与网络，便于单测覆盖 200/201 项、确认期间重建、重试同名新 ID 等场景。

// MAX_BATCH 与后端一次批量升级的数量上限一致
export const MAX_BATCH = 200

// BatchKind：升级选中、升级全部可更新项、重试上一轮失败与跳过项
export type BatchKind = 'selected' | 'all' | 'retry'

// 计算名单只用到容器的这些字段
export interface BatchContainer {
  id: string
  name: string
  project?: string
  self?: boolean
  busy?: boolean
  state?: string
}

// PlanRow 是确认框里的一行：名称、短 ID、所属项目、是否为 Gately 自身、是否正忙、上一轮原因
export interface PlanRow {
  id: string
  name: string
  short: string
  project: string
  self: boolean
  busy: boolean
  // 重试时为上一轮失败或跳过的原因
  reason: string
  // 不在当前筛选结果里（升级全部可更新项时提示）
  outside: boolean
}

// RebuiltRow 是重试时原 ID 已消失、但有同名新容器的项：不自动纳入，交给用户重新选择
export interface RebuiltRow {
  name: string
  oldId: string
  newId: string
  reason: string
}

export interface PlanGroup {
  project: string
  rows: PlanRow[]
  // 组内有自身、正忙或上一轮失败原因：确认框里默认展开
  attention: boolean
}

export interface BatchPlan {
  kind: BatchKind
  // 确认时冻结的完整 ID 清单（只含仍然存在的容器），提交时原样使用
  ids: string[]
  rows: PlanRow[]
  groups: PlanGroup[]
  // 当前筛选外的数量
  outside: number
  selfIncluded: boolean
  busyCount: number
  // 请求的 ID 已不存在、也找不到同名新容器
  missing: string[]
  rebuilt: RebuiltRow[]
  // 超过 MAX_BATCH，不能提交
  tooMany: boolean
}

export interface PlanOptions {
  // 当前筛选结果里的容器 ID，用于统计「筛选外」数量；不传时都算在筛选内
  visible?: Set<string>
  // 重试时上一轮的原因（旧 ID -> 原因）
  reasons?: Record<string, string>
  // 重试时上一轮开始前的名称（旧 ID -> 名称），用于找同名新容器
  names?: Record<string, string>
}

// shortCid 取容器 ID 前 12 位
export function shortCid(id: string): string {
  return id.replace(/^sha256:/, '').slice(0, 12)
}

// scopeKey 把关键词与状态筛选归一为一个键：只有实际筛选条件变化（不是首尾空格、大小写）时才清空勾选
export function scopeKey(keyword: string, filter: string): string {
  return `${filter}\u0000${keyword.trim().toLowerCase()}`
}

// pruneSelection 刷新列表后剔除已经不存在的 ID；没有变化时返回原集合，避免触发无谓的更新
export function pruneSelection(selected: Set<string>, list: { id: string }[]): Set<string> {
  const alive = new Set(list.map((c) => c.id))
  let changed = false
  const next = new Set<string>()
  for (const id of selected) {
    if (alive.has(id)) {
      next.add(id)
    } else {
      changed = true
    }
  }
  return changed ? next : selected
}

// countSelected 统计一组容器里被勾选的数量（折叠的组头显示「已选 N」）
export function countSelected(items: { id: string }[], selected: Set<string>): number {
  let n = 0
  for (const c of items) {
    if (selected.has(c.id)) {
      n++
    }
  }
  return n
}

// buildBatchPlan 按请求的 ID 生成确认用的名单。
// 重试时原 ID 已不存在的项：有同名新容器则放进 rebuilt 由用户重新选择，否则记入 missing。
export function buildBatchPlan(kind: BatchKind, requested: string[], list: BatchContainer[], opts: PlanOptions = {}): BatchPlan {
  const byId = new Map(list.map((c) => [c.id, c]))
  const rows: PlanRow[] = []
  const missing: string[] = []
  const rebuilt: RebuiltRow[] = []
  const seen = new Set<string>()
  for (const id of requested) {
    if (seen.has(id)) {
      continue
    }
    seen.add(id)
    const c = byId.get(id)
    const reason = opts.reasons?.[id] ?? ''
    if (!c) {
      const oldName = opts.names?.[id]
      const twin = oldName ? list.find((x) => x.name === oldName) : undefined
      if (kind === 'retry' && twin) {
        rebuilt.push({ name: twin.name, oldId: id, newId: twin.id, reason })
      } else {
        missing.push(id)
      }
      continue
    }
    rows.push({
      id: c.id,
      name: c.name,
      short: shortCid(c.id),
      project: c.project ?? '',
      self: !!c.self,
      busy: !!c.busy,
      reason,
      outside: !!opts.visible && !opts.visible.has(c.id),
    })
  }
  return finishPlan(kind, rows, missing, rebuilt)
}

// finishPlan 汇总统计并按项目分组：项目按名称排序，独立容器（无项目）放最后
function finishPlan(kind: BatchKind, rows: PlanRow[], missing: string[], rebuilt: RebuiltRow[]): BatchPlan {
  const map = new Map<string, PlanRow[]>()
  for (const r of rows) {
    if (!map.has(r.project)) {
      map.set(r.project, [])
    }
    map.get(r.project)!.push(r)
  }
  const keys = Array.from(map.keys()).sort((a, b) => {
    if (a === '' || b === '') {
      return a === '' ? 1 : -1
    }
    return a.localeCompare(b)
  })
  const groups = keys.map((project) => {
    const items = map.get(project)!
    return { project, rows: items, attention: items.some((r) => r.self || r.busy || !!r.reason) }
  })
  return {
    kind,
    ids: rows.map((r) => r.id),
    rows,
    groups,
    outside: rows.filter((r) => r.outside).length,
    selfIncluded: rows.some((r) => r.self),
    busyCount: rows.filter((r) => r.busy).length,
    missing,
    rebuilt,
    tooMany: rows.length > MAX_BATCH,
  }
}

// withRebuilt 把用户在确认框里重新选中的同名新容器并入名单（按新 ID），返回新的名单
export function withRebuilt(plan: BatchPlan, picked: Set<string>, list: BatchContainer[]): BatchPlan {
  const extra = plan.rebuilt.filter((r) => picked.has(r.newId))
  if (!extra.length) {
    return plan
  }
  const requested = [...plan.ids, ...extra.map((r) => r.newId)]
  const reasons: Record<string, string> = {}
  for (const r of plan.rows) {
    reasons[r.id] = r.reason
  }
  for (const r of extra) {
    reasons[r.newId] = r.reason
  }
  const next = buildBatchPlan(plan.kind, requested, list, { reasons })
  // 并入的项不再列在「需重新选择」里
  next.rebuilt = plan.rebuilt.filter((r) => !picked.has(r.newId))
  next.missing = plan.missing
  return next
}

// VerifyResult 为提交前复核的结果：目标消失、变为正忙、自身标记变化任一发生时 ok 为 false
export interface VerifyResult {
  ok: boolean
  missing: string[]
  busy: string[]
  selfChanged: string[]
}

// verifyBatch 用提交前重新读取的列表复核冻结的名单
export function verifyBatch(ids: string[], before: BatchContainer[], fresh: BatchContainer[]): VerifyResult {
  const prev = new Map(before.map((c) => [c.id, c]))
  const now = new Map(fresh.map((c) => [c.id, c]))
  const out: VerifyResult = { ok: true, missing: [], busy: [], selfChanged: [] }
  for (const id of ids) {
    const c = now.get(id)
    if (!c) {
      out.missing.push(id)
      continue
    }
    // 只拦确认期间新变为正忙的：预览里已标为正忙的，确认框已提示会被后端跳过，照常提交
    if (c.busy && !prev.get(id)?.busy) {
      out.busy.push(id)
    }
    if (!!c.self !== !!prev.get(id)?.self) {
      out.selfChanged.push(id)
    }
  }
  out.ok = !out.missing.length && !out.busy.length && !out.selfChanged.length
  return out
}

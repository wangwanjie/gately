// 日志查看器的实时状态与查看边界：纯函数，便于单元测试。
//
// 边界（「从现在看」）取服务端该模块未套搜索条件的最新序号（响应头 X-Log-Head），查询、翻页与导出都只要序号严格大于它的日志。
// 服务重启后（X-Log-Epoch 变化）序号可能回退，此时改按建立边界时的服务端时间过滤，并提示「日志来源已重置」，不静默混入旧记录。

export interface LogMeta {
  // 该模块最新一条日志的序号（不套过滤条件）
  head: number
  // 内存缓冲中最早一条的序号
  oldest: number
  // 本次进程运行的标识
  epoch: string
  // 服务端当前时间（ISO 字符串）
  time: string
}

// parseLogMeta 从响应头读取日志元数据；旧版本后端没有这些头时返回 null
export function parseLogMeta(h: { get(name: string): string | null }): LogMeta | null {
  const head = h.get('X-Log-Head')
  if (head == null || !/^\d+$/.test(head)) {
    return null
  }
  const oldest = h.get('X-Log-Oldest') ?? ''
  return {
    head: Number(head),
    oldest: /^\d+$/.test(oldest) ? Number(oldest) : 0,
    epoch: h.get('X-Log-Epoch') ?? '',
    time: h.get('X-Log-Time') ?? '',
  }
}

export interface Boundary {
  // 序号边界：只看序号大于它的日志；服务重启后失效，置为 0
  seq: number
  // 建立边界时服务端的进程标识
  epoch: string
  // 建立边界时的服务端时间：序号失效后按它过滤
  time: string
  // 序号边界已失效、改按时间过滤
  reset: boolean
}

// makeBoundary 按响应元数据建立边界；水位为 0（尚无日志）时边界仍然成立：之后的日志全部显示
export function makeBoundary(meta: LogMeta, fallbackTime = new Date().toISOString()): Boundary {
  return { seq: meta.head, epoch: meta.epoch, time: meta.time || fallbackTime, reset: false }
}

// checkBoundary 用最新的响应元数据校验边界：进程标识变化或最新序号小于边界（序号回退）时序号边界失效，
// 返回改按时间过滤的新边界；仍然有效时返回原对象
export function checkBoundary(b: Boundary, meta: LogMeta | null): Boundary {
  if (!meta || b.reset) {
    return b
  }
  if ((b.epoch && meta.epoch && meta.epoch !== b.epoch) || meta.head < b.seq) {
    return { ...b, seq: 0, reset: true }
  }
  return b
}

// boundaryParams 返回边界对应的查询条件：序号有效时用序号，失效后用时间
export function boundaryParams(b: Boundary | null): { after?: number; afterTime?: string } {
  if (!b) {
    return {}
  }
  return b.reset ? { afterTime: b.time } : { after: b.seq }
}

// hasOutageGap 判断增量拉取是否出现缺口：上次拉到的序号之后、内存中最早一条之前的日志已被挤出内存
// （离线或暂停期间写入太多），增量拉取只查内存，取不到这些日志
export function hasOutageGap(lastSeq: number, meta: LogMeta | null): boolean {
  return !!meta && lastSeq > 0 && meta.oldest > lastSeq + 1
}

// 序号相关的最小字段，便于测试时只构造必要的数据
export interface Seq {
  seq: number
}

// appendUnique 把新日志接到已有日志后面并按序号去重（恢复联网、重试时可能重复取到），最多保留 keep 条
export function appendUnique<T extends Seq>(list: T[], incoming: T[], keep: number): { list: T[]; trimmed: boolean } {
  // 游标递增过滤：同一批里的重复记录（暂停期间两次轮询重叠，同一批被缓存两次）也只保留一条
  let last = list.length ? list[list.length - 1].seq : 0
  const fresh: T[] = []
  for (const e of incoming) {
    if (e.seq > last) {
      fresh.push(e)
      last = e.seq
    }
  }
  const next = fresh.length ? list.concat(fresh) : list
  if (next.length > keep) {
    return { list: next.slice(-keep), trimmed: true }
  }
  return { list: next, trimmed: false }
}

// mergeBySeq 按序号把新日志并入已有日志（去重后整体按序号排列），最多保留 keep 条。
// 用于暂停溢出后恢复：补取最新一页的请求较慢时，常规轮询可能已先接上更新的日志，
// 只往末尾追加会把这一页整页丢掉，这里把它们按序号插回去
export function mergeBySeq<T extends Seq>(list: T[], incoming: T[], keep: number): { list: T[]; trimmed: boolean } {
  const have = new Set(list.map((e) => e.seq))
  const fresh: T[] = []
  for (const e of incoming) {
    if (!have.has(e.seq)) {
      have.add(e.seq)
      fresh.push(e)
    }
  }
  if (!fresh.length) {
    return { list, trimmed: false }
  }
  const next = list.concat(fresh).sort((a, b) => a.seq - b.seq)
  if (next.length > keep) {
    return { list: next.slice(-keep), trimmed: true }
  }
  return { list: next, trimmed: false }
}

// PendingState 为暂停期间缓存的新日志：有上限，超过时只记录溢出，恢复时按游标补取
export interface PendingState<T> {
  items: T[]
  // 缓存溢出：丢弃了部分新日志，无法给出准确数量
  overflow: boolean
}

// pushPending 暂停时把新日志放进有界缓存；超过上限时清空缓存并标记溢出（恢复时重新拉取最新一页并提示缺口）
export function pushPending<T extends Seq>(p: PendingState<T>, incoming: T[], cap: number): PendingState<T> {
  if (p.overflow) {
    return p
  }
  const items = p.items.concat(incoming)
  if (items.length > cap) {
    return { items: [], overflow: true }
  }
  return { items, overflow: false }
}

// pruneBefore 移出时间早于 start（毫秒）的记录：相对时间范围随时间滑动；start 为 0 时不处理
export function pruneBefore<T extends { time: string }>(list: T[], start: number): T[] {
  if (!start || !list.length || Date.parse(list[0].time) >= start) {
    return list
  }
  const i = list.findIndex((e) => Date.parse(e.time) >= start)
  return i < 0 ? [] : list.slice(i)
}

// LiveStatus 为查看器的实时状态，显示在工具栏上
export type LiveStatus = 'loading' | 'live' | 'browsing' | 'paused' | 'history' | 'error'

export interface LiveInput {
  loaded: boolean
  paused: boolean
  away: boolean
  pastRange: boolean
  failing: boolean
}

// liveStatus 计算实时状态：更新失败优先显示（保留上次成功的数据），其次是固定的历史范围、暂停、离开底部浏览
export function liveStatus(s: LiveInput): LiveStatus {
  if (!s.loaded) {
    return s.failing ? 'error' : 'loading'
  }
  if (s.failing) {
    return 'error'
  }
  if (s.pastRange) {
    return 'history'
  }
  if (s.paused) {
    return 'paused'
  }
  return s.away ? 'browsing' : 'live'
}

// EmptyKind 区分空列表的原因，界面给出不同说明，避免把加载失败、无权限误认为「没有日志」
export type EmptyKind = 'loading' | 'forbidden' | 'error' | 'boundary' | 'noMatch' | 'empty'

export function emptyKind(s: { loaded: boolean; status?: number; error?: string; filtered: boolean; boundary: boolean }): EmptyKind {
  if (s.status === 403) {
    return 'forbidden'
  }
  if (s.error) {
    return 'error'
  }
  if (!s.loaded) {
    return 'loading'
  }
  if (s.boundary) {
    return 'boundary'
  }
  return s.filtered ? 'noMatch' : 'empty'
}

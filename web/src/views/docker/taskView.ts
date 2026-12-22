// 后台任务在界面上的状态：区分「停止请求已发出」「已取消」「部分完成」，统计页头任务入口的进行中与失败数。纯函数。
import type { TaskItem } from './upgradeFlow'

export type TaskState = 'running' | 'stopping' | 'done' | 'failed' | 'cancelled' | 'partial'

export interface TaskLike {
  id: string
  kind?: string
  status: string
  cancelling?: boolean
  items?: TaskItem[]
}

// taskState 批量任务取消或失败时，已有对象处理成功的算「部分完成」
export function taskState(t: TaskLike): TaskState {
  if (t.status === 'running') {
    return t.cancelling ? 'stopping' : 'running'
  }
  const someDone = (t.items ?? []).some((it) => it.state === 'done')
  const someBad = (t.items ?? []).some((it) => it.state === 'failed' || it.state === 'skipped')
  if (t.status === 'cancelled') {
    return someDone ? 'partial' : 'cancelled'
  }
  if (t.status === 'error') {
    return someDone ? 'partial' : 'failed'
  }
  return someBad ? 'partial' : 'done'
}

// retryableIds 批量升级任务里失败或被跳过的容器 ID（重试时仍按 A1 的名单复核）
export function retryableIds(t: TaskLike): string[] {
  if (t.kind !== 'upgrade') {
    return []
  }
  return (t.items ?? []).filter((it) => it.state === 'failed' || it.state === 'skipped').map((it) => it.id)
}

// taskCounts 页头入口的数字：进行中的任务数；失败与部分完成里用户还没看过的数量
export function taskCounts(list: TaskLike[], seen: Set<string>): { running: number; failed: number } {
  let running = 0
  let failed = 0
  for (const t of list) {
    const s = taskState(t)
    if (s === 'running' || s === 'stopping') {
      running++
    } else if ((s === 'failed' || s === 'partial') && !seen.has(t.id)) {
      failed++
    }
  }
  return { running, failed }
}

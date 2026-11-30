// 镜像更新检查与批量升级的界面状态：把后台任务的进度整理成横幅与列表行要展示的内容。
import { ref } from 'vue'
import type { ContainerView, DockerTask } from './types'

export type ItemState = 'pending' | 'running' | 'done' | 'failed' | 'skipped'

// 后端批量升级任务里每个容器的进度（按请求的容器 ID 记录）
export interface TaskItem {
  id: string
  state: ItemState
  error?: string
}

// FlowItem 在 TaskItem 基础上补充容器名：升级会重建容器并换新 ID，列表行按名称对应
export interface FlowItem extends TaskItem {
  name: string
}

export interface FlowSummary {
  total: number
  done: number
  failed: number
  skipped: number
  running: number
  pending: number
  // 已处理（成功、失败、跳过）的数量
  finished: number
  // 正在升级的容器名，没有时为空
  current: string
}

// upgradableIds 返回有新版本、可以升级的容器 ID；检查失败的不算。
export function upgradableIds(list: ContainerView[]): string[] {
  return list.filter((c) => c.update?.hasUpdate && !c.update.error).map((c) => c.id)
}

// toFlowItems 把任务进度与容器名对应起来；名称取升级开始前的列表。
export function toFlowItems(items: TaskItem[] | undefined, names: Record<string, string>): FlowItem[] {
  return (items ?? []).map((it) => ({ ...it, name: names[it.id] ?? it.id.slice(0, 12) }))
}

export function summarize(items: FlowItem[]): FlowSummary {
  const s: FlowSummary = { total: items.length, done: 0, failed: 0, skipped: 0, running: 0, pending: 0, finished: 0, current: '' }
  for (const it of items) {
    switch (it.state) {
      case 'done':
        s.done++
        break
      case 'failed':
        s.failed++
        break
      case 'skipped':
        s.skipped++
        break
      case 'running':
        s.running++
        s.current = s.current || it.name
        break
      default:
        s.pending++
    }
  }
  s.finished = s.done + s.failed + s.skipped
  return s
}

// retryIds 返回需要重试的容器 ID：升级失败或被跳过的。
export function retryIds(items: FlowItem[]): string[] {
  return items.filter((it) => it.state === 'failed' || it.state === 'skipped').map((it) => it.id)
}

// checkProgress 估算检查进度：后端每检查完一个运行中容器追加一行，最后追加一行汇总。
export function checkProgress(lines: string[] | undefined, runningTotal: number): { done: number; total: number } {
  const total = Math.max(runningTotal, 0)
  const done = Math.min(lines?.length ?? 0, total)
  return { done, total }
}

// percent 把进度换算成 0-100 的整数。
export function percent(done: number, total: number): number {
  if (total <= 0) {
    return 0
  }
  return Math.max(0, Math.min(100, Math.round((done / total) * 100)))
}

// Flow 是一轮检查更新或批量升级在界面上的状态
export interface Flow {
  kind: 'check' | 'upgrade'
  taskId: string
  // 开始时的容器 ID -> 名称：升级会重建容器并换新 ID，列表行按名称对应
  names: Record<string, string>
  runningTotal: number
  status: 'running' | 'done' | 'error' | 'cancelled'
  error: string
  lines: string[]
  items: TaskItem[]
}

// dockerFlow 放在模块级：离开 Docker 页再回来时横幅与行内进度继续显示，
// 进行中的一轮也会继续禁用「检查更新」「升级所选」，避免重复提交（任务本身由 tasks.ts 全局轮询）
export const dockerFlow = ref<Flow | null>(null)

// syncFlow 把任务快照同步到当前一轮的界面状态；任务不是当前这一轮时忽略
export function syncFlow(task: DockerTask & { items?: TaskItem[] }) {
  const f = dockerFlow.value
  if (!f || f.taskId !== task.id) {
    return
  }
  f.status = task.status as Flow['status']
  f.error = task.error ?? ''
  f.lines = [...(task.lines ?? [])]
  f.items = (task.items ?? []).map((it) => ({ ...it }))
}

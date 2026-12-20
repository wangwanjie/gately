// 恢复备份与回滚历史版本前的变更说明（管理体验第 5 阶段 5C）：按对象列出将新增、修改、删除的内容。
// 差异由后端计算（只含对象的 key、名称与变化类型，不含字段取值），这里负责请求与确认对话框的状态。
import { reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { api, ApiError } from './api'

export interface ObjectChange {
  collection?: string
  field?: string
  key?: string
  name?: string
  change: 'added' | 'modified' | 'removed' | string
  children?: ObjectChange[]
}

export interface FileChange {
  name: string
  change: 'added' | 'modified' | 'unchanged' | 'kept' | 'invalid' | string
  objects?: ObjectChange[]
}

export interface ChangeSummary {
  added: number
  modified: number
  removed: number
}

export interface RestoreCheck {
  files: FileChange[]
  summary: ChangeSummary
  sessionsReset?: boolean
  restart?: boolean
}

export const changePreview = reactive({
  visible: false,
  // 对话框顶部的说明与确认按钮文字
  message: '',
  confirmText: '',
  files: [] as FileChange[],
  summary: { added: 0, modified: 0, removed: 0 } as ChangeSummary,
  sessionsReset: false,
  restart: false,
})

let pending: ((ok: boolean) => void) | null = null

// showChanges 显示变更说明并等待用户确认
export function showChanges(o: { message?: string; confirmText: string; files: FileChange[]; summary: ChangeSummary; sessionsReset?: boolean; restart?: boolean }): Promise<boolean> {
  pending?.(false)
  return new Promise<boolean>((resolve) => {
    pending = resolve
    changePreview.message = o.message ?? ''
    changePreview.confirmText = o.confirmText
    changePreview.files = o.files
    changePreview.summary = o.summary
    changePreview.sessionsReset = !!o.sessionsReset
    changePreview.restart = !!o.restart
    changePreview.visible = true
  })
}

export function answerChanges(ok: boolean) {
  const r = pending
  pending = null
  changePreview.visible = false
  r?.(ok)
}

// previewUnsupported 判断预检接口是否不存在（旧版本服务端）：此时不阻塞原有流程
function previewUnsupported(e: unknown): boolean {
  return e instanceof ApiError && (e.status === 404 || e.status === 405)
}

// confirmRestoreChanges 在恢复备份前调用预检接口并显示将发生的变化。
// 返回 true 表示用户已确认；false 表示取消或预检报错（错误已提示，例如备份需要口令）；null 表示预检不可用，由调用方走原有确认。
export async function confirmRestoreChanges(form: FormData, confirmText: string): Promise<boolean | null> {
  let r: RestoreCheck
  try {
    r = await api.post<RestoreCheck>('/api/system/restore/check', form)
  } catch (e) {
    if (previewUnsupported(e)) {
      return null
    }
    ElMessage.error((e as Error).message)
    return false
  }
  return showChanges({ confirmText, files: r.files ?? [], summary: r.summary, sessionsReset: r.sessionsReset, restart: r.restart })
}

// confirmHistoryChanges 在回滚历史版本前显示该版本与当前配置相比的对象变化，返回值含义同 confirmRestoreChanges。
export async function confirmHistoryChanges(url: string, message: string, confirmText: string): Promise<boolean | null> {
  let r: { file: FileChange; summary: ChangeSummary }
  try {
    r = await api.get(url)
  } catch {
    // 变化说明只是辅助信息，读取失败时退回原有确认
    return null
  }
  return showChanges({ message, confirmText, files: [r.file], summary: r.summary, restart: true })
}

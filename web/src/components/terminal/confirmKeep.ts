// 放弃修改确认：默认焦点放在「继续编辑」，误按回车或空格时保住内容。
// 连续触发（快速按两次 Esc、关闭抽屉与路由离开同时发生）时共用同一个确认框，每次离开至多询问一次。
import { ElMessageBox } from 'element-plus'

let asking: Promise<boolean> | null = null

export interface KeepText {
  message: string
  title: string
  discard: string
  keep: string
}

// askKeepEditing 返回 true 表示用户选择放弃修改
export function askKeepEditing(text: KeepText): Promise<boolean> {
  if (asking) {
    return asking
  }
  asking = (async () => {
    // 确认框渲染后把焦点移到取消按钮（即「继续编辑」）；Element Plus 默认聚焦确认按钮
    const timer = setTimeout(() => {
      const btn = document.querySelector<HTMLButtonElement>('.el-message-box__btns .el-button:not(.el-button--primary)')
      btn?.focus()
    }, 60)
    try {
      await ElMessageBox.confirm(text.message, text.title, {
        type: 'warning',
        confirmButtonText: text.discard,
        cancelButtonText: text.keep,
        autofocus: false,
        closeOnHashChange: false,
      })
      return true
    } catch {
      return false
    } finally {
      clearTimeout(timer)
      asking = null
    }
  })()
  return asking
}

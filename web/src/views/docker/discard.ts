// Docker 编辑器的放弃修改确认：写明对象（如 compose.yaml），默认焦点在「继续编辑」上，误按回车不会丢掉修改。
// 同时触发多次（如 Esc 与父抽屉关闭同时发生）时共用同一个确认框，每次离开至多询问一次。
import { ElMessageBox } from 'element-plus'
import { t } from '../../i18n'

let asking: Promise<boolean> | null = null

// askDiscardEdits 返回 true 表示放弃修改；选择继续编辑、按 Esc 或关闭确认框时返回 false
export function askDiscardEdits(target: string): Promise<boolean> {
  if (asking) {
    return asking
  }
  asking = (async () => {
    try {
      // 确认按钮是「继续编辑」（获得默认焦点），取消按钮是「放弃修改」
      await ElMessageBox.confirm(t('dockerUx.guard.discardMessage', { target }), t('common.leaveTitle'), {
        type: 'warning',
        confirmButtonText: t('dockerUx.guard.keepEditing'),
        cancelButtonText: t('dockerUx.guard.discard'),
        distinguishCancelAndClose: true,
        closeOnHashChange: false,
      })
      return false
    } catch (action) {
      return action === 'cancel'
    } finally {
      asking = null
    }
  })()
  return asking
}

// baseName 取路径最后一段，用于确认文案
export function baseName(path: string): string {
  const parts = path.split(/[\\/]/).filter(Boolean)
  return parts.length ? parts[parts.length - 1] : path
}

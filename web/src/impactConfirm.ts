// 高影响操作的确认：停用监听、删除监听、保存时停用模块等会让一批服务同时不可用的操作，
// 执行前说明影响范围并要求确认。文案在 viewState 语言命名空间。
import { ElMessageBox } from 'element-plus'
import { t } from './i18n'

// confirmImpact 弹出警告确认框，确认返回 true，取消或关闭返回 false
async function confirmImpact(message: string, title: string, ok: string): Promise<boolean> {
  try {
    await ElMessageBox.confirm(message, title, {
      type: 'warning',
      confirmButtonText: ok,
      cancelButtonText: t('common.cancel'),
      // 确认按钮用危险色，避免把停用当成普通保存
      confirmButtonClass: 'el-button--danger',
      closeOnHashChange: false,
    })
    return true
  } catch {
    return false
  }
}

// confirmDisableListener 停用监听前确认；没有启用中的站点时影响很小，直接放行
export async function confirmDisableListener(name: string, enabledSites: number): Promise<boolean> {
  if (enabledSites <= 0) {
    return true
  }
  return confirmImpact(
    t('viewState.disableListenerConfirm', { name, count: enabledSites }),
    t('viewState.disableListenerTitle'),
    t('viewState.disableListenerOk'),
  )
}

// deleteListenerText 删除监听的确认文案：带上名称与站点数
export function deleteListenerText(name: string, sites: number): string {
  return sites > 0 ? t('viewState.deleteListenerConfirm', { name, count: sites }) : t('viewState.deleteListenerEmpty', { name })
}

// newlyDisabled 返回本次保存新增停用的模块（原来开启、现在关闭），保持 next 中的顺序
export function newlyDisabled(saved: readonly string[], next: readonly string[]): string[] {
  const before = new Set(saved)
  return next.filter((id) => !before.has(id))
}

// confirmModulesOff 保存设置前确认新停用的模块；names 为模块显示名称，sep 为名称之间的分隔符，为空时直接放行
export async function confirmModulesOff(names: string[], sep: string): Promise<boolean> {
  if (names.length === 0) {
    return true
  }
  return confirmImpact(
    t('viewState.modulesOffConfirm', { names: names.join(sep) }),
    t('viewState.modulesOffTitle'),
    t('viewState.modulesOffOk'),
  )
}

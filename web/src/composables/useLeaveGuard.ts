// 未保存修改的离开确认：页面注册「是否有未保存修改」的判断，路由离开、刷新/关闭标签页，
// 以及全局搜索跳到同一页面的另一处（页面会重新挂载，不经过路由离开守卫）之前都会询问。
import { onBeforeUnmount, onMounted } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import { t } from '../i18n'

// 当前挂载的页面注册的判断函数
const checks = new Set<() => boolean>()

// DiscardText 为放弃确认框的文案键：离开页面与关闭编辑弹窗的说明不同
export interface DiscardText {
  message: string
  confirm: string
}

const LEAVE_TEXT: DiscardText = { message: 'common.leaveConfirm', confirm: 'common.leaveDiscard' }

// asking 为正在显示的放弃确认；连续触发（如快速按两次 Esc、关闭与返回同时发生）时共用同一个确认框
let asking: Promise<boolean> | null = null

// askDiscard 弹出确认框，用户选择放弃修改时返回 true
export function askDiscard(text: DiscardText = LEAVE_TEXT): Promise<boolean> {
  if (asking) {
    return asking
  }
  asking = (async () => {
    try {
      await ElMessageBox.confirm(t(text.message), t('common.leaveTitle'), {
        type: 'warning',
        confirmButtonText: t(text.confirm),
        cancelButtonText: t('common.cancel'),
        // 浏览器后退会先改变地址栏 hash，默认的 closeOnHashChange 会让确认框立刻关掉，这里保留到用户选择
        closeOnHashChange: false,
      })
      return true
    } catch {
      return false
    } finally {
      asking = null
    }
  })()
  return asking
}

// confirmDiscardChanges 在当前页面有未保存修改时询问是否放弃；没有修改或用户确认放弃时返回 true。
export async function confirmDiscardChanges(): Promise<boolean> {
  for (const dirty of checks) {
    if (dirty()) {
      return askDiscard()
    }
  }
  return true
}

// useLeaveGuard 在页面 setup 中调用，isDirty 返回是否有未保存的修改。
export function useLeaveGuard(isDirty: () => boolean) {
  function onBeforeUnload(e: BeforeUnloadEvent) {
    if (isDirty()) {
      e.preventDefault()
    }
  }
  onMounted(() => {
    checks.add(isDirty)
    window.addEventListener('beforeunload', onBeforeUnload)
  })
  onBeforeUnmount(() => {
    checks.delete(isDirty)
    window.removeEventListener('beforeunload', onBeforeUnload)
  })
  onBeforeRouteLeave(async () => (isDirty() ? askDiscard() : true))
}

// 未保存修改的离开确认：页面注册「是否有未保存修改」的判断，路由离开、刷新/关闭标签页，
// 以及全局搜索跳到同一页面的另一处（页面会重新挂载，不经过路由离开守卫）之前都会询问。
import { onBeforeUnmount, onMounted } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import { t } from '../i18n'

// 当前挂载的页面注册的判断函数
const checks = new Set<() => boolean>()

// askDiscard 弹出确认框，用户选择放弃修改时返回 true
async function askDiscard(): Promise<boolean> {
  try {
    await ElMessageBox.confirm(t('common.leaveConfirm'), t('common.leaveTitle'), {
      type: 'warning',
      confirmButtonText: t('common.leaveDiscard'),
      cancelButtonText: t('common.cancel'),
      // 浏览器后退会先改变地址栏 hash，默认的 closeOnHashChange 会让确认框立刻关掉，这里保留到用户选择
      closeOnHashChange: false,
    })
    return true
  } catch {
    return false
  }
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

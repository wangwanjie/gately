// 管理端安全评分的全局共享状态：顶部加固提示与设置页的安全评分卡片读取同一份数据，
// 修改安全相关设置后调用 loadSecurity() 刷新。
import { ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '../api'
import type { SecStatus } from '../security'

export const securityStatus = ref<SecStatus>()
const loading = ref(false)

// loadSecurity 拉取最新评分；失败（例如只读账号无权限）时保留旧值，不打扰用户
export async function loadSecurity(): Promise<SecStatus | undefined> {
  if (loading.value) {
    return securityStatus.value
  }
  loading.value = true
  try {
    securityStatus.value = await api.get<SecStatus>('/api/system/security')
  } catch {
    // 评分只是提示信息，读取失败不影响使用
  } finally {
    loading.value = false
  }
  return securityStatus.value
}

// setSecurityAck 在服务端忽略（true）或恢复（false）“建议加固”提醒，返回更新后的评分
export async function setSecurityAck(acknowledged: boolean): Promise<SecStatus> {
  const st = await api.put<SecStatus>('/api/system/security/ack', { acknowledged })
  securityStatus.value = st
  return st
}

// confirmSecurityAck 确认后忽略当前的加固建议（顶部提醒与设置页共用）；取消或失败时返回 false
export async function confirmSecurityAck(t: (key: string) => string): Promise<boolean> {
  try {
    await ElMessageBox.confirm(t('security.ack.confirm'), t('security.ack.title'), {
      type: 'warning',
      confirmButtonText: t('security.ack.ok'),
      cancelButtonText: t('common.cancel'),
    })
  } catch {
    return false
  }
  try {
    await setSecurityAck(true)
    ElMessage.success(t('security.ack.done'))
    return true
  } catch (e) {
    ElMessage.error((e as Error).message)
    return false
  }
}

export function useSecurity() {
  return { status: securityStatus, loading, load: loadSecurity }
}

// 在设置页以外修改个别全局设置（日志页的日志设置、流量统计对话框等）：
// 先读取最新的全局设置，只改动给出的字段再整体保存，避免覆盖其他页面或其他管理员的修改。
import { api, type SystemSettings } from './api'

// patchSystemSettings 读取最新设置、合并 patch 后保存，返回保存后的设置（含 restartRequired）
export async function patchSystemSettings(patch: Partial<SystemSettings> & Record<string, unknown>): Promise<SystemSettings> {
  const s = await api.get<SystemSettings>('/api/system/settings')
  return api.put<SystemSettings>('/api/system/settings', { ...s, ...patch })
}

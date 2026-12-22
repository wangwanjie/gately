// 容器详情抽屉的宿主在 Docker 页面：各标签（容器、Compose、卷、网络）通过注入的方法打开同一个抽屉，
// 也可以从详情跳回 Compose 标签定位项目。
import type { InjectionKey } from 'vue'

export interface DetailHost {
  // openContainer 按完整容器 ID 打开详情，tab 为初始标签（overview/logs/...）
  openContainer: (id: string, tab?: string) => Promise<void>
  // gotoProject 切到 Compose 标签并定位项目
  gotoProject: (name: string) => Promise<void>
  // editProject 打开项目的 Compose 配置编辑器
  editProject: (name: string) => Promise<void>
}

export const DETAIL_HOST: InjectionKey<DetailHost> = Symbol('docker-detail-host')

// findContainer 按完整 ID 或 ID 前缀查找容器（同名副本以 ID 区分）
export function findContainer<T extends { id: string }>(list: T[], id: string): T | undefined {
  if (!id) {
    return undefined
  }
  return list.find((c) => c.id === id) ?? (id.length >= 12 ? list.find((c) => c.id.startsWith(id)) : undefined)
}

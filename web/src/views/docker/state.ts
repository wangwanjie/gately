// 各标签页共享的 Docker 连接状态。错误按来源分开记录：引擎（/info）与各资源列表互不覆盖，
// 一个并行请求成功不会清掉另一处的错误。
import { computed, reactive, ref, shallowRef } from 'vue'
import type { ContainerView, DockerInfo } from './types'

// ErrorScope：engine 为引擎信息；其余为各标签的资源列表
export type ErrorScope = 'engine' | 'containers' | 'compose' | 'images' | 'networks' | 'volumes' | 'system'

export const errors = reactive<Partial<Record<ErrorScope, string>>>({})
export const dockerInfo = ref<DockerInfo>()
// lastOkAt 为最近一次成功读取引擎或容器列表的时间（毫秒）；中途失联时据此标明「最后成功」并保留旧列表
export const lastOkAt = ref(0)

// dockerError 为引擎级错误（连不上 Docker）；各标签据此隐藏空状态、锁住写动作
export const dockerError = computed(() => errors.engine ?? '')

// reportError 记录某个来源最近一次的错误；成功时传空字符串清除该来源的错误
export function reportError(msg: string, scope: ErrorScope = 'engine') {
  if (msg) {
    errors[scope] = msg
    return
  }
  delete errors[scope]
  if (scope === 'engine' || scope === 'containers') {
    lastOkAt.value = Date.now()
  }
}

// containerList 为最近一次读取的容器列表（容器标签与详情抽屉共用），null 表示尚未读取
export const containerList = shallowRef<ContainerView[] | null>(null)

// composeRequest 为其他标签请求 Compose 标签定位（并可打开编辑器）的项目；Compose 标签处理后清空
export const composeRequest = ref<{ project: string; edit: boolean } | null>(null)

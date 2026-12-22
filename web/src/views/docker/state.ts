// 各标签页共享的 Docker 连接状态。错误按来源分开记录：引擎（/info）与各资源列表互不覆盖，
// 一个并行请求成功不会清掉另一处的错误。
import { computed, reactive, ref } from 'vue'
import type { DockerInfo } from './types'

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

<template>
  <div class="g-card">
    <div class="g-card-head">
      <div class="g-card-title"><ListChecks :size="16" />{{ t('docker.taskHistory.title') }}</div>
      <div class="ops">
        <el-button size="small" :icon="RefreshCw" :loading="loading" @click="load">{{ t('common.refresh') }}</el-button>
        <el-button v-if="!readonly" size="small" :icon="Trash2" @click="clear">{{ t('docker.taskHistory.clearFinished') }}</el-button>
      </div>
    </div>
    <div class="g-card-body">
      <div v-for="task in tasks" :key="task.id" class="t">
        <div class="t-head" :data-task="task.id" @click="toggle(task)">
          <StatusBadge :type="badge(task).type" :text="badge(task).text" />
          <span class="t-title">{{ task.title }}</span>
          <span class="t-time muted">{{ formatTime(task.started) }}</span>
          <!-- 重试失败与跳过项：交给容器页按原 ID 复核名单后再确认 -->
          <el-button v-if="!readonly && retryableIds(task).length" text size="small" type="primary" :icon="RotateCw" data-testid="task-retry" @click.stop="emit('retry', task)">{{ t('dockerUx.task.retry', { count: retryableIds(task).length }) }}</el-button>
          <template v-if="task.status === 'running' && !readonly">
            <span v-if="task.cancelling" class="stopping">{{ t('docker.task.stopping') }}</span>
            <el-popconfirm v-else :title="t('docker.task.cancelConfirm')" width="260" @confirm="cancel(task)">
              <template #reference>
                <el-button text size="small" type="danger" :icon="Square" @click.stop>{{ t('docker.task.cancel') }}</el-button>
              </template>
            </el-popconfirm>
          </template>
          <ChevronRight :size="16" class="chev" :class="{ open: !!open[task.id] }" />
        </div>
        <div v-if="open[task.id]" class="t-body">
          <div v-if="task.error" class="t-err">{{ task.error }}</div>
          <pre class="t-lines mono">{{ (detail[task.id]?.lines ?? []).join('\n') || t('docker.taskHistory.noOutput') }}</pre>
        </div>
      </div>
      <EmptyState v-if="!tasks.length" :description="t('docker.taskHistory.empty')" size="sm" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { ChevronRight, ListChecks, RefreshCw, RotateCw, Square, Trash2 } from 'lucide-vue-next'
import { api } from '../../api'
import StatusBadge, { type StatusType } from '../../components/StatusBadge.vue'
import { formatTime } from './format'
import { cancelTask } from './tasks'
import { retryableIds, taskState } from './taskView'
import { isReadonly as readonly } from '../../nav'
import type { DockerTask } from './types'
import EmptyState from '../../components/EmptyState.vue'

const { t } = useI18n()

const tasks = ref<DockerTask[]>([])
const loading = ref(false)
const open = reactive<Record<string, boolean>>({})
const detail = reactive<Record<string, DockerTask>>({})

// retry 请求重试某个批量升级任务里失败与跳过的容器
const emit = defineEmits<{ retry: [task: DockerTask] }>()

// badge 区分进行中、停止请求已发出、已完成、失败、已取消与部分完成
function badge(task: DockerTask): { type: StatusType; text: string } {
  switch (taskState(task)) {
    case 'running':
      return { type: 'pending', text: t('docker.taskHistory.running') }
    case 'stopping':
      return { type: 'pending', text: t('dockerUx.task.stopping') }
    case 'cancelled':
      return { type: 'off', text: t('docker.taskHistory.cancelled') }
    case 'partial':
      return { type: 'warn', text: t('dockerUx.task.partial') }
    case 'failed':
      return { type: 'error', text: t('docker.taskHistory.failed') }
    default:
      return { type: 'ok', text: t('docker.taskHistory.success') }
  }
}

// cancel 中断进行中的任务，随后刷新列表；展开的详情一并刷新以显示“已请求取消”
async function cancel(task: DockerTask) {
  const snap = await cancelTask(task.id)
  if (snap) {
    Object.assign(task, { ...snap, lines: task.lines })
    if (open[task.id]) {
      detail[task.id] = snap
    }
  }
  // 拉取等任务通常很快结束，稍后再刷新一次拿到最终状态
  window.setTimeout(load, 1500)
}

async function load() {
  loading.value = true
  try {
    tasks.value = (await api.get<DockerTask[]>('/api/docker/tasks')) ?? []
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    loading.value = false
  }
}

// toggle 同一时间只展开一个任务的详情
async function toggle(task: DockerTask) {
  const next = !open[task.id]
  for (const k of Object.keys(open)) {
    open[k] = false
  }
  open[task.id] = next
  if (open[task.id]) {
    try {
      detail[task.id] = await api.get<DockerTask>(`/api/docker/tasks/${task.id}`)
    } catch (e) {
      ElMessage.error((e as Error).message)
    }
  }
}

async function clear() {
  try {
    await api.del('/api/docker/tasks')
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

defineExpose({ reload: load })
onMounted(load)
</script>

<style scoped>
.ops {
  display: flex;
  gap: var(--g-space-3);
}
.t + .t {
  border-top: 1px solid var(--g-border);
}
.t-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-1) var(--g-space-4);
  min-height: 44px;
  cursor: pointer;
}
.t-title {
  flex: 1;
  min-width: 120px;
  font-size: var(--g-fs-md);
  word-break: break-all;
}
.t-time {
  font-size: var(--g-fs-sm);
}
.stopping {
  font-size: var(--g-fs-sm);
  color: var(--el-color-warning);
}
.chev {
  transition: transform 0.15s;
  color: var(--el-text-color-secondary);
}
.chev.open {
  transform: rotate(90deg);
}
.t-body {
  padding-bottom: var(--g-space-4);
}
.t-err {
  color: var(--el-color-danger);
  font-size: var(--g-fs-sm);
  margin-bottom: var(--g-space-2);
  word-break: break-all;
}
.t-lines {
  margin: 0;
  max-height: 240px;
  overflow: auto;
  padding: var(--g-space-3);
  font-size: var(--g-fs-sm);
  white-space: pre-wrap;
  word-break: break-all;
  background: var(--el-fill-color-lighter);
  border-radius: 6px;
}
</style>

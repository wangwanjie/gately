<template>
  <!-- 页头的轻量任务入口：显示进行中与失败（含部分完成）的数量，点开是任务记录抽屉，切页后也能找回 -->
  <el-button :icon="ListChecks" data-testid="task-entry" :aria-label="label" :title="label" @click="openDrawer">
    <span class="te-label">{{ t('dockerUx.task.entry') }}</span>
    <span v-if="counts.running" class="te-num is-running" data-testid="task-running">{{ counts.running }}</span>
    <span v-if="counts.failed" class="te-num is-failed" data-testid="task-failed">{{ counts.failed }}</span>
  </el-button>
  <el-drawer v-model="visible" :size="isMobile ? '100%' : '560px'" direction="rtl" append-to-body :title="t('docker.taskHistory.title')" class="task-drawer">
    <TaskHistory v-if="visible" ref="history" @retry="onRetry" />
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ListChecks } from 'lucide-vue-next'
import { api } from '../../api'
import { useIsMobile } from '../../composables/useIsMobile'
import { usePolling } from '../../composables/usePolling'
import TaskHistory from './TaskHistory.vue'
import { trackedTasks } from './tasks'
import { taskCounts, type TaskLike } from './taskView'
import type { DockerTask } from './types'

const { t } = useI18n()
const emit = defineEmits<{ retry: [task: DockerTask] }>()
const isMobile = useIsMobile()

const visible = ref(false)
const list = ref<TaskLike[]>([])
// seen 为打开过任务记录时已经看到的失败任务，不再计入数字（只在内存里）
const seen = ref(new Set<string>())
const counts = computed(() => taskCounts(list.value, seen.value))
const label = computed(() => t('dockerUx.task.entryLabel', { running: counts.value.running, failed: counts.value.failed }))

async function load() {
  try {
    list.value = (await api.get<TaskLike[]>('/api/docker/tasks')) ?? []
  } catch {
    // 连不上引擎时由页面顶部的提示区说明，这里保持上次的数字
  }
}

// 有进行中的任务时 5 秒刷新一次；页面隐藏时暂停
const { start, stop } = usePolling(load, 5000)
watch(
  () => counts.value.running > 0,
  (on) => {
    if (on) {
      start()
    } else {
      stop()
    }
  },
)

// 本页提交或结束任务时立即刷新数字
watch(
  () => trackedTasks.map((x) => `${x.id}:${x.status}`).join(','),
  () => load(),
)

function openDrawer() {
  visible.value = true
  seen.value = new Set([...seen.value, ...list.value.map((x) => x.id)])
}

function onRetry(task: DockerTask) {
  visible.value = false
  emit('retry', task)
}

watch(visible, (v) => {
  if (!v) {
    load()
  }
})

defineExpose({ reload: load })
onMounted(load)
</script>

<style scoped>
.te-num {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 1.6em;
  margin-left: var(--g-space-2);
  padding: 0 var(--g-space-1);
  border-radius: var(--g-radius-pill);
  font-size: var(--g-fs-xs);
  font-variant-numeric: tabular-nums;
  line-height: 1.6;
}
.te-num.is-running {
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
}
.te-num.is-failed {
  background: var(--el-color-danger-light-9);
  color: var(--el-color-danger);
}
@media (max-width: 767.98px) {
  .te-label {
    display: none;
  }
}
</style>

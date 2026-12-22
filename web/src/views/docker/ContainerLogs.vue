<template>
  <!-- 容器日志：按行显示标准输出与标准错误，容器已退出时说明退出码与退出前的上下文 -->
  <ProcessLogView :fetch="fetchLogs" :name="`docker-${containerId.slice(0, 12)}`" :active="active" />
</template>

<script setup lang="ts">
import ProcessLogView from '../../components/ProcessLogView.vue'
import { api } from '../../api'
import type { ProcResult } from '../../procLog'

// active 为日志标签当前可见：隐藏时停止自动刷新，回到前台再继续
const props = withDefaults(defineProps<{ containerId: string; active?: boolean }>(), { active: true })

function fetchLogs(tail: number): Promise<ProcResult> {
  return api.get<ProcResult>(`/api/docker/containers/${props.containerId}/logs?tail=${tail}&format=lines`)
}
</script>

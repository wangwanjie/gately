<template>
  <!-- 容器日志：按行显示标准输出与标准错误，容器已退出时说明退出码与退出前的上下文 -->
  <ProcessLogView :fetch="fetchLogs" :name="`docker-${containerId.slice(0, 12)}`" />
</template>

<script setup lang="ts">
import ProcessLogView from '../../components/ProcessLogView.vue'
import { api } from '../../api'
import type { ProcResult } from '../../procLog'

const props = defineProps<{ containerId: string }>()

function fetchLogs(tail: number): Promise<ProcResult> {
  return api.get<ProcResult>(`/api/docker/containers/${props.containerId}/logs?tail=${tail}&format=lines`)
}
</script>

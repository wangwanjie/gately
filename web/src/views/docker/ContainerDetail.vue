<template>
  <el-drawer
    :model-value="modelValue"
    :size="isMobile ? '100%' : '860px'"
    direction="rtl"
    destroy-on-close
    append-to-body
    class="ct-drawer"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
  >
    <template #header>
      <div class="dh">
        <span class="dh-name">{{ container?.name }}</span>
        <StatusBadge v-if="container" v-bind="containerBadge(container.state, container.status)" />
      </div>
    </template>
    <el-tabs v-model="tab" class="tabs">
      <el-tab-pane :label="t('docker.container.detail.overview')" name="overview" />
      <el-tab-pane :label="t('docker.container.detail.logs')" name="logs" />
      <!-- 终端与文件需要写权限，只读账号不显示；终端、监控需要容器运行中 -->
      <el-tab-pane v-if="avail.showTerm" :label="t('docker.container.detail.terminal')" name="term" :disabled="!avail.term" />
      <el-tab-pane :label="t('docker.container.detail.stats')" name="stats" :disabled="!avail.stats" />
      <el-tab-pane v-if="avail.showFiles" :label="t('docker.container.detail.files')" name="files" />
    </el-tabs>
    <!-- 已暂停的容器：说明终端与监控需要恢复运行 -->
    <div v-if="container?.state === 'paused' && !readonly" class="paused-tip">{{ t('dockerUx.action.pausedTermHint') }}</div>
    <div v-if="container" class="pane">
      <ContainerOverview v-if="tab === 'overview'" :key="container.id + container.state" :container-id="container.id" />
      <ContainerLogs v-else-if="tab === 'logs'" :key="container.id" :container-id="container.id" />
      <ContainerTerm v-else-if="tab === 'term'" :key="container.id" :container-id="container.id" />
      <ContainerStats v-else-if="tab === 'stats'" :key="container.id" :container-id="container.id" />
      <ContainerFiles v-else-if="tab === 'files'" :key="container.id" :container-id="container.id" />
    </div>
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import StatusBadge from '../../components/StatusBadge.vue'
import { useIsMobile } from '../../composables/useIsMobile'
import { containerBadge } from './format'
import ContainerOverview from './ContainerOverview.vue'
import ContainerLogs from './ContainerLogs.vue'
import ContainerTerm from './ContainerTerm.vue'
import ContainerStats from './ContainerStats.vue'
import ContainerFiles from './ContainerFiles.vue'
import type { ContainerView } from './types'
import { detailTabs } from './containerActions'
import { isReadonly as readonly } from '../../nav'

const { t } = useI18n()

const props = defineProps<{ modelValue: boolean; container?: ContainerView; initialTab?: string }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean] }>()

const isMobile = useIsMobile()
const tab = ref('overview')
const avail = computed(() => detailTabs(props.container, readonly.value))

// 每次打开时回到指定标签
watch(
  () => props.modelValue,
  (v) => {
    if (v) {
      const want = props.initialTab || 'overview'
      const a = avail.value
      // 请求的标签当前不可用（只读、未运行）时回到概览
      const blocked = (want === 'term' && !a.term) || (want === 'stats' && !a.stats) || (want === 'files' && !a.files)
      tab.value = blocked ? 'overview' : want
    }
  },
)
</script>

<style scoped>
.dh {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  min-width: 0;
}
.dh-name {
  font-size: var(--g-fs-lg);
  font-weight: 600;
  word-break: break-all;
}
.tabs :deep(.el-tabs__header) {
  margin-bottom: var(--g-space-5);
}
.tabs :deep(.el-tabs__nav-wrap) {
  overflow-x: auto;
}
.pane {
  min-width: 0;
}
.paused-tip {
  margin: calc(-1 * var(--g-space-3)) 0 var(--g-space-4);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
</style>
<style>
.ct-drawer .el-drawer__body {
  padding-top: 0;
  padding-bottom: calc(16px + env(safe-area-inset-bottom));
}
@media (max-width: 767.98px) {
  .ct-drawer .el-drawer__body {
    padding-left: var(--g-space-5);
    padding-right: var(--g-space-5);
  }
}
</style>

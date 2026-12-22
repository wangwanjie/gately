<template>
  <div>
    <!-- 页头只保留一个刷新（统一刷新引擎信息与当前标签）；「新建」按当前资源类型切换 -->
    <PageHeader title="Docker" doc="modules/docker" :desc="t('docker.page.desc')" :icon="Container">
      <el-button v-if="createLabel" type="primary" :icon="Plus" data-testid="docker-create" :disabled="!!dockerError" @click="create">{{ createLabel }}</el-button>
      <el-button :icon="RefreshCw" :loading="refreshing" data-testid="docker-refresh" @click="refresh">{{ t('common.refresh') }}</el-button>
    </PageHeader>

    <EngineErrorPanel v-if="dockerError" :error="dockerError" :last-ok="lastOkAt" :retrying="refreshing" :show-settings="tab !== 'system'" @retry="refresh" @settings="tab = 'system'" />

    <el-tabs v-model="tab" class="docker-tabs">
      <el-tab-pane :label="t('docker.page.tabContainers')" name="containers" lazy><ContainersTab :ref="(el: unknown) => setRef('containers', el)" /></el-tab-pane>
      <el-tab-pane label="Compose" name="compose" lazy><ComposeTab :ref="(el: unknown) => setRef('compose', el)" /></el-tab-pane>
      <el-tab-pane :label="t('docker.page.tabImages')" name="images" lazy><ImagesTab :ref="(el: unknown) => setRef('images', el)" /></el-tab-pane>
      <el-tab-pane :label="t('docker.page.tabNetworks')" name="networks" lazy><NetworksTab :ref="(el: unknown) => setRef('networks', el)" /></el-tab-pane>
      <el-tab-pane :label="t('docker.page.tabVolumes')" name="volumes" lazy><VolumesTab :ref="(el: unknown) => setRef('volumes', el)" /></el-tab-pane>
      <el-tab-pane :label="t('docker.page.tabSystem')" name="system" lazy><SystemTab :ref="(el: unknown) => setRef('system', el)" @saved="loadInfo" /></el-tab-pane>
    </el-tabs>

    <TaskPanel />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Container, Plus, RefreshCw } from 'lucide-vue-next'
import { api } from '../api'
import PageHeader from '../components/PageHeader.vue'
import ComposeTab from './docker/ComposeTab.vue'
import ContainersTab from './docker/ContainersTab.vue'
import ImagesTab from './docker/ImagesTab.vue'
import NetworksTab from './docker/NetworksTab.vue'
import SystemTab from './docker/SystemTab.vue'
import TaskPanel from './docker/TaskPanel.vue'
import VolumesTab from './docker/VolumesTab.vue'
import EngineErrorPanel from './docker/EngineErrorPanel.vue'
import { dockerError, dockerInfo, lastOkAt, reportError } from './docker/state'
import { isReadonly as readonly } from '../nav'
import { resumeRunningTasks } from './docker/tasks'
import type { DockerInfo } from './docker/types'

interface Reloadable {
  reload?: () => unknown
  create?: () => unknown
}

const { t } = useI18n()
const tab = ref('containers')
const refreshing = ref(false)
// 各标签页实例，用于顶部“刷新”按钮触发当前标签重新加载
const refs: Record<string, Reloadable | null> = {}

function setRef(name: string, el: unknown) {
  refs[name] = el as Reloadable | null
}

// CREATE_LABELS：各标签页「新建」按钮的文案；系统页没有新建
const CREATE_LABELS: Record<string, string> = {
  containers: 'docker.container.list.newContainer',
  compose: 'docker.compose.tab.newProject',
  images: 'docker.image.list.pull',
  networks: 'docker.network.create',
  volumes: 'docker.volume.create',
}
// 只读账号与首次连不上引擎（从未成功读取）时不显示新建
const createLabel = computed(() => {
  const key = CREATE_LABELS[tab.value]
  if (!key || readonly.value || (dockerError.value && !lastOkAt.value)) {
    return ''
  }
  return t(key)
})

function create() {
  refs[tab.value]?.create?.()
}

async function loadInfo() {
  try {
    dockerInfo.value = await api.get<DockerInfo>('/api/docker/info')
    reportError('')
  } catch (e) {
    reportError((e as Error).message)
  }
}

async function refresh() {
  refreshing.value = true
  try {
    await loadInfo()
    await refs[tab.value]?.reload?.()
  } finally {
    refreshing.value = false
  }
}

onMounted(() => {
  loadInfo()
  resumeRunningTasks()
})
</script>

<style scoped>
.docker-tabs :deep(.el-tabs__header) {
  margin-bottom: 14px;
}
.docker-tabs :deep(.el-tabs__nav-wrap) {
  overflow-x: auto;
}
.docker-tabs :deep(.el-tabs__nav-wrap::after) {
  background-color: var(--g-border);
}
@media (max-width: 767.98px) {
  .docker-tabs :deep(.el-tabs__item) {
    min-height: 44px;
    line-height: 44px;
    padding: 0 14px;
  }
}
</style>

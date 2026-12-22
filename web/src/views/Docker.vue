<template>
  <div>
    <!-- 页头只保留一个刷新（统一刷新引擎信息与当前标签）；「新建」按当前资源类型切换 -->
    <PageHeader title="Docker" doc="modules/docker" :desc="t('docker.page.desc')" :icon="Container">
      <el-button v-if="createLabel" type="primary" :icon="Plus" data-testid="docker-create" :disabled="!!dockerError" @click="create">{{ createLabel }}</el-button>
      <TaskEntry ref="taskEntry" @retry="retryTask" />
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

    <!-- 容器详情抽屉的宿主：容器、Compose、卷、网络各标签都打开这同一个抽屉，关闭后焦点回到触发处 -->
    <ContainerDetail ref="detailRef" v-model="detailVisible" :container="detailContainer" :gone="detailGone" :initial-tab="detailTab" />
    <TaskPanel />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onMounted, provide, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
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
import { composeRequest, containerList, dockerError, dockerInfo, lastOkAt, reportError } from './docker/state'
import TaskEntry from './docker/TaskEntry.vue'
import { DETAIL_HOST, findContainer } from './docker/detailHost'
import type { ContainerView, DockerTask } from './docker/types'
import { isReadonly as readonly } from '../nav'
import { resumeRunningTasks } from './docker/tasks'
import type { DockerInfo } from './docker/types'

interface Reloadable {
  reload?: () => unknown
  create?: () => unknown
  retryTask?: (task: DockerTask) => unknown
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

// ---------- 容器详情抽屉 ----------
// 详情抽屉（概览、日志、监控、文件等）首次打开时才加载，列表首屏不下载这部分代码
const ContainerDetail = defineAsyncComponent(() => import('./docker/ContainerDetail.vue'))
const detailVisible = ref(false)
const detailId = ref('')
const detailTab = ref('overview')
// detailFallback 为打开时的快照：列表刷新前也有名称与状态可显示
const detailFallback = ref<ContainerView>()
const detailRef = ref<{ confirmLeave: () => Promise<boolean> } | null>(null)
// 抽屉展示列表里的最新对象：刷新后状态变化能及时反映，容器消失（多为被重建）时终端冻结输入
const detailContainer = computed(() => findContainer(containerList.value ?? [], detailId.value) ?? detailFallback.value)
const detailGone = computed(() => !!detailId.value && !!containerList.value && !findContainer(containerList.value, detailId.value))
// returnFocus 为打开抽屉前的焦点元素，关闭后回到这里
let returnFocus: HTMLElement | null = null

// openContainer 按完整容器 ID 打开详情（只做读取）；已打开其他容器时先处理未保存文件与终端
async function openContainer(id: string, tabName = 'overview') {
  if (detailVisible.value && detailId.value !== id && detailRef.value && !(await detailRef.value.confirmLeave())) {
    return
  }
  let c = findContainer(containerList.value ?? [], id)
  if (!c) {
    try {
      const list = (await api.get<ContainerView[]>('/api/docker/containers')) ?? []
      containerList.value = list
      c = findContainer(list, id)
    } catch (e) {
      ElMessage.error((e as Error).message)
      return
    }
  }
  if (!c) {
    // 重建后旧 ID 已不存在
    ElMessage.warning(t('dockerUx.link.gone'))
    return
  }
  if (!detailVisible.value) {
    returnFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null
  }
  detailTab.value = tabName
  detailFallback.value = c
  detailId.value = c.id
  detailVisible.value = true
}

watch(detailVisible, async (v) => {
  if (!v && returnFocus) {
    const el = returnFocus
    returnFocus = null
    await nextTick()
    if (el.isConnected) {
      el.focus()
    }
  }
})

// leaveDetail 关闭抽屉前处理未保存文件与终端，返回是否已关闭
async function leaveDetail(): Promise<boolean> {
  if (!detailVisible.value) {
    return true
  }
  if (detailRef.value && !(await detailRef.value.confirmLeave())) {
    return false
  }
  detailVisible.value = false
  return true
}

// gotoProject 从容器概览反向定位 Compose 项目
async function gotoProject(name: string) {
  if (!(await leaveDetail())) {
    return
  }
  composeRequest.value = { project: name, edit: false }
  tab.value = 'compose'
}

// editProject 打开项目的 Compose 配置编辑器（属于 Compose 的容器优先改项目配置）
async function editProject(name: string) {
  if (!(await leaveDetail())) {
    return
  }
  composeRequest.value = { project: name, edit: true }
  tab.value = 'compose'
}

provide(DETAIL_HOST, { openContainer, gotoProject, editProject })

const taskEntry = ref<InstanceType<typeof TaskEntry> | null>(null)

// retryTask 从任务记录重试批量升级的失败与跳过项：切到容器标签，按原 ID 复核名单后再确认
async function retryTask(task: DockerTask) {
  tab.value = 'containers'
  for (let i = 0; i < 20 && !refs.containers?.retryTask; i++) {
    await nextTick()
    await new Promise((r) => setTimeout(r, 50))
  }
  await refs.containers?.retryTask?.(task)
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
    taskEntry.value?.reload()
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

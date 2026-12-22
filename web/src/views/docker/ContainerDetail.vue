<template>
  <el-drawer
    :model-value="modelValue"
    :size="isMobile || fullscreen ? '100%' : '860px'"
    direction="rtl"
    destroy-on-close
    append-to-body
    class="ct-drawer"
    :before-close="beforeClose"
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
    <!-- 各标签首次进入时才挂载，之后切页只隐藏（v-show）：终端连接、日志关键词与阅读位置都保留在本次抽屉内。
         换容器或重新打开抽屉时 sessionKey 变化，全部重建 -->
    <div v-if="container" :key="sessionKey" class="pane">
      <ContainerOverview v-if="visited.has('overview')" v-show="tab === 'overview'" :key="container.id + container.state" :container-id="container.id" @tab="(v: string) => (tab = v)" />
      <ContainerLogs v-if="visited.has('logs')" v-show="tab === 'logs'" :container-id="container.id" :active="modelValue && tab === 'logs'" />
      <ContainerTerm v-if="visited.has('term')" v-show="tab === 'term'" ref="termRef" :container-id="container.id" :name="container.name" :active="modelValue && tab === 'term'" :frozen="frozen" :fullscreen="fullscreen" @fullscreen="(v: boolean) => (fullscreen = v)" />
      <ContainerStats v-if="visited.has('stats')" v-show="tab === 'stats'" :container-id="container.id" :active="modelValue && tab === 'stats' && avail.stats" />
      <ContainerFiles v-if="visited.has('files')" v-show="tab === 'files'" ref="filesRef" :container-id="container.id" />
    </div>
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { onBeforeRouteLeave } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import StatusBadge from '../../components/StatusBadge.vue'
import { useIsMobile } from '../../composables/useIsMobile'
import { containerBadge } from './format'
import ContainerOverview from './ContainerOverview.vue'
import ContainerLogs from './ContainerLogs.vue'
import ContainerStats from './ContainerStats.vue'
import ContainerFiles from './ContainerFiles.vue'
import type { ContainerView } from './types'
import { detailTabs } from './containerActions'
import { freezeReason, isLive, type ExecStatus } from './execSession'
import { isReadonly as readonly } from '../../nav'

// 容器终端依赖 xterm，按需加载：只打开列表、概览或日志时不下载终端代码
const ContainerTerm = defineAsyncComponent(() => import('./ContainerTerm.vue'))

const { t } = useI18n()

// gone 为容器已从列表消失（多为被重建或删除），终端据此冻结输入
const props = defineProps<{ modelValue: boolean; container?: ContainerView; initialTab?: string; gone?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean] }>()

const isMobile = useIsMobile()
const tab = ref('overview')
// fullscreen 为桌面上抽屉全屏（终端里切换），每次打开抽屉恢复默认宽度
const fullscreen = ref(false)
const avail = computed(() => detailTabs(props.container, readonly.value))
// visited 记录本次抽屉里已进入过的标签：首次进入才创建，之后切页只隐藏
const visited = reactive(new Set<string>())
// openSeq 每次打开抽屉加一，与容器 ID 一起作为本次会话的边界
const openSeq = ref(0)
const sessionKey = computed(() => `${props.container?.id ?? ''}#${openSeq.value}`)
const frozen = computed(() => freezeReason(props.container, !!props.gone))

const termRef = ref<{ status: ExecStatus; disconnect: () => void } | null>(null)
const filesRef = ref<{ confirmLeave?: () => Promise<boolean> } | null>(null)

watch(tab, (v) => {
  visited.add(v)
})

// startSession 开始一次新的抽屉会话：回到指定标签（不可用时回到概览），已访问标签清空，面板随 sessionKey 重建
function startSession() {
  const want = props.initialTab || 'overview'
  const a = avail.value
  // 请求的标签当前不可用（只读、未运行）时回到概览
  const blocked = (want === 'term' && !a.term) || (want === 'stats' && !a.stats) || (want === 'files' && !a.files)
  openSeq.value++
  visited.clear()
  tab.value = blocked ? 'overview' : want
  visited.add(tab.value)
}

// 抽屉打开期间换容器（从卷、网络或项目跳转）：按新的初始标签开始新会话
watch(
  () => props.container?.id,
  (id, old) => {
    if (props.modelValue && id && old && id !== old) {
      startSession()
    }
  },
)

// 每次打开时回到指定标签
watch(
  () => props.modelValue,
  (v) => {
    if (v) {
      fullscreen.value = false
      startSession()
    }
  },
  { immediate: true },
)

// termLive 为终端连接中或已连接
function termLive(): boolean {
  return !!termRef.value && isLive(termRef.value.status)
}

// confirmTerm 终端仍连接时询问是否断开；主动断开过或没有终端时直接放行
async function confirmTerm(): Promise<boolean> {
  if (!termLive()) {
    return true
  }
  try {
    await ElMessageBox.confirm(t('dockerUx.term.closeConfirm', { name: props.container?.name ?? '' }), t('dockerUx.term.closeTitle'), {
      type: 'warning',
      confirmButtonText: t('dockerUx.term.closeOk'),
      cancelButtonText: t('dockerUx.term.keepOpen'),
    })
    return true
  } catch {
    return false
  }
}

// confirmLeave 关闭抽屉、换容器前：先处理未保存的文件，再提示会断开容器终端
async function confirmLeave(): Promise<boolean> {
  if (filesRef.value?.confirmLeave && !(await filesRef.value.confirmLeave())) {
    return false
  }
  return confirmTerm()
}

async function beforeClose(done: () => void) {
  if (await confirmLeave()) {
    done()
  }
}

// 路由离开：未保存文件由文件面板自己的保护处理，这里只提示终端
onBeforeRouteLeave(async () => (props.modelValue ? confirmTerm() : true))

// 刷新或关闭浏览器标签页时，终端仍连接则让浏览器提示
function onBeforeUnload(e: BeforeUnloadEvent) {
  if (props.modelValue && termLive()) {
    e.preventDefault()
  }
}
onMounted(() => window.addEventListener('beforeunload', onBeforeUnload))
onBeforeUnmount(() => window.removeEventListener('beforeunload', onBeforeUnload))

defineExpose({ confirmLeave })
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

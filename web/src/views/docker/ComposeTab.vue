<template>
  <div>
    <div class="toolbar g-sticky-bar g-sticky-desktop">
      <el-input v-model="keyword" :placeholder="t('docker.compose.tab.search')" clearable :prefix-icon="Search" class="t-search" />
      <CompactToggle v-model="compact" />
    </div>
    <el-alert v-if="info && !info.composeCli" type="warning" :closable="false" show-icon class="gap" :title="t('docker.compose.tab.noCli')">
      {{ t('docker.compose.tab.noCliDesc') }}
    </el-alert>

    <ListSkeleton v-if="loading && !projects.length" />
    <div class="card-list" :class="{ 'is-compact': compact }">
      <!-- 连不上 Docker 时页面顶部已有错误说明，列表不再显示空状态，以免误以为条目都没了 -->
      <LoadError v-if="loadErr && !projects.length" :error="loadErr" @retry="load" />
      <LoadError v-else-if="loadErr" bar :error="loadErr" @retry="load" />
      <EmptyState v-else-if="!loading && !filtered.length && !dockerError" :description="t('docker.compose.tab.empty')" size="md" />
      <EntityCard :compact="compact" v-for="p in filtered" :key="p.name" :off="p.status === 'stopped'">
        <template #lead>
          <div class="ico" :class="{ on: p.status !== 'stopped' }"><Layers :size="18" /></div>
        </template>
        <template #title>
          <!-- 点击项目名称直接打开 Compose 文件编辑器（只打开，保存/部署仍由编辑器里的按钮触发） -->
          <!-- Compose 配置可能含密钥，只读账号不能打开，名称只显示文字 -->
          <NameLink v-if="!readonly" :text="p.name" :hint="t('docker.compose.tab.editFile')" @open="onCommand(p, 'edit')" />
          <span v-else class="p-name">{{ p.name }}</span>
          <el-tag v-if="p.managed" size="small" type="success">{{ t('docker.compose.tab.managed') }}</el-tag>
        </template>
        <template #sub>{{ p.workingDir || '-' }}</template>
        <template #status>
          <StatusBadge v-bind="projBadge(p)" />
        </template>
        <Field :label="t('docker.compose.tab.containers')" wide>{{ t('docker.compose.tab.runningCount', { running: p.running, total: p.total }) }}</Field>
        <Field :label="t('docker.compose.tab.services')" wide>
          <!-- 服务名打开对应实例的日志；同名副本附短 ID 区分 -->
          <div v-for="s in p.services" :key="s.containerId || s.name" class="svc">
            <span class="svc-dot" :class="s.state === 'running' ? 'on' : ''" />
            <button v-if="s.containerId" type="button" class="svc-link" :data-cid="s.containerId" :title="t('dockerUx.link.openLogs')" @click="host?.openContainer(s.containerId, 'logs')">{{ s.name }}</button>
            <b v-else>{{ s.name }}</b>
            <span v-if="s.containerId && replicaCount(p, s.name) > 1" class="mono svc-id">{{ s.containerId.slice(0, 12) }}</span>
            <span class="muted mono svc-img">{{ s.image }}</span>
            <span v-for="port in s.ports ?? []" :key="port" class="mono svc-port">{{ port }}</span>
          </div>
          <span v-if="!p.services?.length" class="muted">-</span>
        </Field>
        <template #actions>
          <el-button v-if="!readonly && p.status !== 'running'" text type="primary" :icon="Play" class="btn" :loading="busy[p.name]" :disabled="!online" @click="simple(p, 'start')">{{ t('common.start') }}</el-button>
          <!-- 项目重启先列出受影响的服务再执行 -->
          <el-button v-if="!readonly" text :icon="RotateCw" class="btn" :loading="busy[p.name]" :disabled="!online" @click="restartProject(p)">{{ t('common.restart') }}</el-button>
          <el-button text :icon="ScrollText" class="btn" @click="showLogs(p)">{{ t('docker.compose.tab.logs') }}</el-button>
          <el-dropdown v-if="!readonly" trigger="click" :disabled="!online" @command="(c: string) => onCommand(p, c)">
            <el-button text :icon="Ellipsis" class="btn">{{ t('common.more') }}</el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="up" :icon="Rocket" :disabled="p.self" :title="p.self ? t('docker.compose.tab.selfUpHint') : ''">{{ t('docker.compose.tab.up') }}</el-dropdown-item>
                <!-- 停止只停容器、保留容器；与下面会删除容器的 down 分在不同分组 -->
                <el-dropdown-item v-if="p.status !== 'stopped'" command="stop" :icon="Square" :disabled="p.self || busy[p.name]" :title="p.self ? t('docker.compose.tab.selfHint') : ''">{{ t('common.stop') }}</el-dropdown-item>
                <el-dropdown-item command="pull" :icon="CloudDownload">{{ t('docker.compose.tab.pull') }}</el-dropdown-item>
                <el-dropdown-item command="edit" :icon="FilePen">{{ t('docker.compose.tab.editFile') }}</el-dropdown-item>
                <el-dropdown-item v-if="!p.self" command="down" :icon="ArrowDownToLine" divided>{{ t('docker.compose.tab.down') }}</el-dropdown-item>
                <el-dropdown-item v-if="p.managed && !p.self" command="delete" :icon="Trash2">{{ t('docker.compose.tab.deleteProject') }}</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
      </EntityCard>
    </div>

    <ComposeEditor v-model="editorVisible" :project="editorProject" @done="load" />

    <!-- Compose 日志：按服务筛选，区分标准输出与标准错误；每次打开重新挂载 -->
    <el-dialog v-model="logsVisible" :title="t('docker.compose.tab.logsTitle', { name: logsName })" width="1000px" :fullscreen="isMobile" top="5vh" append-to-body destroy-on-close>
      <ProcessLogView v-if="logsProject" :key="logsSeq" :fetch="fetchComposeLogs" :name="`compose-${logsName}`" />
    </el-dialog>

    <el-dialog v-model="downVisible" :title="t('docker.compose.tab.downTitle')" width="440px" append-to-body>
      <i18n-t keypath="docker.compose.tab.downText" tag="p" class="dlg-text">
        <template #name><b>{{ downTarget?.name }}</b></template>
      </i18n-t>
      <el-checkbox v-model="downVolumes">{{ t('docker.compose.tab.downVolumes') }}</el-checkbox>
      <template #footer>
        <el-button @click="downVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="danger" :loading="downBusy" @click="doDown">down</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, inject, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowDownToLine, CloudDownload, Ellipsis, FilePen, Layers, Play, Rocket, RotateCw, ScrollText, Search, Square, Trash2 } from 'lucide-vue-next'
import { api, ApiError } from '../../api'
import CompactToggle from '../../components/CompactToggle.vue'
import EntityCard from '../../components/EntityCard.vue'
import { useCompactView } from '../../composables/useCompactView'
import Field from '../../components/Field.vue'
import StatusBadge, { type StatusType } from '../../components/StatusBadge.vue'
import { useIsMobile } from '../../composables/useIsMobile'
import ComposeEditor from './ComposeEditor.vue'
import NameLink from './NameLink.vue'
import { dockerInfo, reportError, dockerError, errors, composeRequest } from './state'
import { DETAIL_HOST } from './detailHost'
import LoadError from '../../components/LoadError.vue'
import { isReadonly as readonly } from '../../nav'
import { trackTask } from './tasks'
import type { ComposeProject } from './types'
import EmptyState from '../../components/EmptyState.vue'
import ProcessLogView from '../../components/ProcessLogView.vue'
import type { ProcResult } from '../../procLog'
import ListSkeleton from '../../components/ListSkeleton.vue'

const { t } = useI18n()
const compact = useCompactView('docker.compose')

const isMobile = useIsMobile()
const info = dockerInfo
const projects = ref<ComposeProject[]>([])
const loading = ref(false)
const keyword = ref('')
const busy = reactive<Record<string, boolean>>({})
const editorVisible = ref(false)
const editorProject = ref<string>()
const logsVisible = ref(false)
const logsName = ref('')
const downVisible = ref(false)
const downTarget = ref<ComposeProject>()
const downVolumes = ref(false)
const downBusy = ref(false)

// 详情抽屉由 Docker 页面统一承载
const host = inject(DETAIL_HOST, undefined)

// replicaCount 同一项目里同名服务的实例数（多副本时附短 ID）
function replicaCount(p: ComposeProject, name: string): number {
  return (p.services ?? []).filter((s) => s.name === name).length
}

// 其他标签请求定位项目：筛选到该项目，需要时打开编辑器（只读账号不能打开配置）
watch(
  composeRequest,
  (req) => {
    if (!req) {
      return
    }
    composeRequest.value = null
    keyword.value = req.project
    if (req.edit && !readonly.value && needCli()) {
      editorProject.value = req.project
      editorVisible.value = true
    }
  },
  { immediate: true },
)

// online 为引擎可用：失联时保留列表，写动作置灰
const online = computed(() => !dockerError.value)

const filtered = computed(() => {
  const k = keyword.value.trim().toLowerCase()
  return k ? projects.value.filter((p) => p.name.toLowerCase().includes(k) || (p.services ?? []).some((s) => s.name.toLowerCase().includes(k))) : projects.value
})

function projBadge(p: ComposeProject): { type: StatusType; text: string } {
  if (p.status === 'running') {
    return { type: 'running', text: t('common.running') }
  }
  if (p.status === 'partial') {
    return { type: 'warn', text: t('docker.compose.tab.partial') }
  }
  return { type: 'off', text: t('common.stopped') }
}

// 失败时对 501（缺少 compose CLI）给出友好提示
function fail(e: unknown) {
  if (e instanceof ApiError && e.status === 501) {
    ElMessageBox.alert(t('docker.compose.tab.unsupportedMsg', { message: e.message }), t('docker.compose.tab.unsupported'), { type: 'warning' })
    return
  }
  ElMessage.error((e as Error).message)
}

function needCli(): boolean {
  if (info.value && !info.value.composeCli) {
    ElMessageBox.alert(t('docker.compose.tab.needCli'), t('docker.compose.tab.unsupported'), { type: 'warning' })
    return false
  }
  return true
}

async function load() {
  loading.value = true
  try {
    projects.value = (await api.get<ComposeProject[]>('/api/docker/compose/projects')) ?? []
    reportError('', 'compose')
  } catch (e) {
    reportError((e as Error).message, 'compose')
  } finally {
    loading.value = false
  }
}

const url = (p: ComposeProject, tail = '') => `/api/docker/compose/${encodeURIComponent(p.name)}${tail}`

async function simple(p: ComposeProject, action: string) {
  busy[p.name] = true
  try {
    await api.post(url(p, `/${action}`))
    ElMessage.success(t('docker.compose.tab.executed'))
    await load()
  } catch (e) {
    fail(e)
  } finally {
    busy[p.name] = false
  }
}

// restartProject 重启项目前列出受影响的服务（同名副本按次数计）
async function restartProject(p: ComposeProject) {
  if (busy[p.name]) {
    return
  }
  const names = Array.from(new Set((p.services ?? []).map((s) => s.name)))
  try {
    await ElMessageBox.confirm(t('dockerUx.action.projectRestartConfirm', { name: p.name, count: p.total, services: names.join(', ') || '-' }), t('dockerUx.action.restartTitle'), { type: 'warning' })
  } catch {
    return
  }
  await simple(p, 'restart')
}

async function stop(p: ComposeProject) {
  try {
    await ElMessageBox.confirm(t('docker.compose.tab.stopConfirm', { name: p.name }), t('docker.compose.tab.stopTitle'), { type: 'warning' })
  } catch {
    return
  }
  await simple(p, 'stop')
}

async function runTask(p: ComposeProject, action: string, title: string) {
  if (!needCli()) {
    return
  }
  try {
    const r = await api.post<{ task: string }>(url(p, `/${action}`))
    trackTask(r.task, title, () => load())
  } catch (e) {
    fail(e)
  }
}

async function onCommand(p: ComposeProject, cmd: string) {
  if (cmd === 'stop') {
    await stop(p)
  } else if (cmd === 'up') {
    await runTask(p, 'up', `up ${p.name}`)
  } else if (cmd === 'pull') {
    await runTask(p, 'pull', t('docker.compose.tab.taskPull', { name: p.name }))
  } else if (cmd === 'edit') {
    if (needCli()) {
      editorProject.value = p.name
      editorVisible.value = true
    }
  } else if (cmd === 'down') {
    downTarget.value = p
    downVolumes.value = false
    downVisible.value = true
  } else if (cmd === 'delete') {
    try {
      await ElMessageBox.confirm(t('docker.compose.tab.deleteConfirm', { name: p.name }), t('docker.compose.tab.deleteProject'), { type: 'warning' })
      await api.del(url(p))
      ElMessage.success(t('common.deleted'))
      await load()
    } catch (e) {
      if (e !== 'cancel' && e !== 'close') {
        fail(e)
      }
    }
  }
}

async function doDown() {
  if (!downTarget.value) {
    return
  }
  downBusy.value = true
  try {
    await api.post(url(downTarget.value, `/down${downVolumes.value ? '?volumes=1' : ''}`))
    downVisible.value = false
    ElMessage.success(t('docker.compose.tab.downDone'))
    await load()
  } catch (e) {
    fail(e)
  } finally {
    downBusy.value = false
  }
}

function newProject() {
  if (!needCli()) {
    return
  }
  editorProject.value = undefined
  editorVisible.value = true
}

const logsProject = ref<ComposeProject>()
const logsSeq = ref(0)
function showLogs(p: ComposeProject) {
  logsProject.value = p
  logsName.value = p.name
  logsSeq.value++
  logsVisible.value = true
}

// fetchComposeLogs 按服务读取 Compose 项目的日志（按行，带服务与输出流）
function fetchComposeLogs(tail: number, service: string): Promise<ProcResult> {
  const q = new URLSearchParams({ tail: String(tail), format: 'lines' })
  if (service) {
    q.set('service', service)
  }
  return api.get<ProcResult>(url(logsProject.value!, `/logs?${q.toString()}`))
}

// 本标签的列表读取失败（引擎失联时由页面顶部统一提示，这里不再重复）
const loadErr = computed(() => (dockerError.value ? '' : errors.compose ?? ''))

// reload 供页头「刷新」调用；create 供页头「新建」按当前标签执行
defineExpose({ reload: load, create: () => newProject() })
onMounted(load)
</script>

<style scoped>
.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3) var(--g-space-5);
  margin-bottom: var(--g-space-5);
}
.t-search {
  width: 240px;
}
.t-ops {
  display: flex;
  gap: var(--g-space-3);
  margin-left: auto;
}
.p-name {
  font-weight: 600;
  word-break: break-all;
}
.gap {
  margin-bottom: var(--g-space-5);
}
.ico {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-secondary);
}
.ico.on {
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
}
.svc {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-0) var(--g-space-3);
  padding: var(--g-space-0) 0;
}
.svc-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--el-text-color-placeholder);
  flex-shrink: 0;
}
.svc-dot.on {
  background: var(--el-color-success);
}
.svc-link {
  padding: 0;
  border: none;
  background: none;
  font: inherit;
  font-weight: 600;
  color: var(--g-text-primary);
  cursor: pointer;
}
.svc-link:hover {
  text-decoration: underline;
}
.svc-link:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
.svc-id {
  font-size: var(--g-fs-xs);
  color: var(--el-text-color-secondary);
}
.svc-img,
.svc-port {
  font-size: var(--g-fs-sm);
}
.svc-port {
  color: var(--el-text-color-secondary);
}
.logs {
  margin: 0;
  max-height: 65vh;
  overflow: auto;
  background: var(--el-fill-color-lighter);
  border: 1px solid var(--g-border);
  padding: var(--g-space-4);
  border-radius: var(--g-radius-sm);
  font-size: var(--g-fs-sm);
  white-space: pre-wrap;
  word-break: break-all;
}
.dlg-text {
  margin: 0 0 var(--g-space-5);
  line-height: 1.6;
  word-break: break-all;
}
@media (max-width: 767.98px) {
  .t-search {
    width: 100%;
  }
  .t-ops {
    width: 100%;
    margin-left: 0;
  }
  .t-ops .el-button {
    flex: 1;
    min-height: 40px;
  }
  .btn {
    min-height: 40px;
    padding: 0 var(--g-space-3);
  }
  .logs {
    max-height: none;
  }
  .toolbar :deep(input) {
    font-size: var(--g-fs-lg);
  }
}
</style>

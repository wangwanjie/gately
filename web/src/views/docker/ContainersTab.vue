<template>
  <div>
    <!-- 工具区：手机上搜索与状态下拉共用一行，检查更新、项目分组与批量选择收进「更多」 -->
    <div class="toolbar g-sticky-bar g-sticky-desktop">
      <el-input v-model="keyword" :placeholder="t('docker.container.list.search')" clearable :prefix-icon="Search" class="t-search" />
      <RangeSwitch v-model="stateFilter" class="t-filter" :options="stateOptions" :label="t('common.status')" />
      <!-- 已暂停、已创建、重启中经「更多状态」定位（手机上并入状态下拉） -->
      <el-dropdown v-if="!isMobile" trigger="click" @command="(v: string) => (stateFilter = v)">
        <el-button :type="extraActive ? 'primary' : undefined" :plain="extraActive" data-testid="more-states">{{ extraActive ? extraLabel : t('dockerUx.filter.moreStates') }}<ChevronDown :size="14" class="dd-icon" /></el-button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item v-for="o in extraOptions" :key="o.value" :command="o.value">{{ o.label }}</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
      <template v-if="!isMobile">
        <el-checkbox v-model="grouped">{{ t('docker.container.list.groupByProject') }}</el-checkbox>
        <CompactToggle v-model="compact" />
        <div v-if="!readonly && !engineFirstDown" class="t-ops">
          <el-button v-if="!readonly && !engineFirstDown" :icon="SearchCheck" :loading="checkingAll" :disabled="flowBusy || !online" @click="checkAll">{{ t('docker.container.list.checkAll') }}</el-button>
        </div>
      </template>
      <MoreActions v-else-if="mobileMore.length" header :items="mobileMore" class="t-more" />
    </div>

    <!-- 批量操作条：有勾选（手机上进入批量选择）后才出现；清空入口始终在条上，折叠的组里也可能有勾选项 -->
    <div v-if="!readonly && (selected.length || batchMode)" class="sel-bar" data-testid="selection-bar">
      <span class="sel-count">{{ t('dockerUx.selection.count', { count: selected.length }) }}</span>
      <el-button type="primary" :icon="ArrowUpCircle" data-testid="upgrade-selected" :disabled="!selected.length || flowBusy || !online" @click="upgradeSelected">{{ selected.length ? t('docker.container.list.upgradeSelectedCount', { count: selected.length }) : t('docker.container.list.upgradeSelected') }}</el-button>
      <el-button v-if="selected.length" :icon="X" data-testid="clear-selection" @click="clearSelection">{{ t('dockerUx.selection.clear') }}</el-button>
      <el-button v-if="batchMode" text data-testid="batch-done" @click="exitBatch">{{ t('dockerUx.selection.done') }}</el-button>
    </div>

    <UpdateBanner
      v-if="banner"
      :phase="banner.phase"
      :check-done="banner.checkDone"
      :check-total="banner.checkTotal"
      :upgradable="upgradable.length"
      :running="runningCount"
      :summary="banner.summary"
      :aborted="banner.aborted"
      :error="banner.error"
      :lines="banner.lines"
      :items="flowItems"
      :readonly="readonly"
      @upgrade-all="upgradeAll"
      @retry="retryFailed()"
      @retry-one="(id: string) => retryFailed([id])"
      @cancel="cancelFlow"
      @close="closeFlow"
    />

    <ListSkeleton v-if="loading && !containers.length" />
    <div class="groups">
      <!-- 连不上 Docker 时页面顶部已有错误说明，列表不再显示空状态，以免误以为条目都没了 -->
      <LoadError v-if="loadErr && !containers.length" :error="loadErr" @retry="load" />
      <LoadError v-else-if="loadErr" bar :error="loadErr" @retry="load" />
      <EmptyState v-else-if="!loading && !filtered.length && containers.length" :description="t('dockerUx.list.noMatch')" size="md" data-testid="no-match">
        <template #actions><el-button @click="clearFilters">{{ t('dockerUx.list.clearFilters') }}</el-button></template>
      </EmptyState>
      <EmptyState v-else-if="!loading && !containers.length && !dockerError" :description="t('docker.container.list.empty')" size="md">
        <template v-if="!readonly" #actions><el-button type="primary" :icon="Plus" @click="openForm()">{{ t('docker.container.list.newContainer') }}</el-button></template>
      </EmptyState>
      <div v-for="g in groups" :key="g.key" class="group">
        <button v-if="grouped" type="button" class="g-head" @click="toggle(g.key)">
          <ChevronRight :size="16" class="chev" :class="{ open: !collapsed[g.key] }" />
          <span class="g-name">{{ g.name }}</span>
          <span class="g-count">{{ t('dockerUx.list.groupRunning', { running: g.running, total: g.items.length }) }}</span>
          <span v-if="g.problems" class="g-prob" role="button" tabindex="0" data-testid="group-problems" @click.stop="stateFilter = 'problem'" @keydown.enter.stop.prevent="stateFilter = 'problem'">{{ t('dockerUx.list.groupProblems', { count: g.problems }) }}</span>
          <span v-if="groupUpgradable(g.items)" class="g-upd">{{ t('dockerUpdate.groupUpgradable', { count: groupUpgradable(g.items) }) }}</span>
          <span v-if="countSelected(g.items, selectedIds)" class="g-sel" data-testid="group-selected">{{ t('dockerUx.selection.groupSelected', { count: countSelected(g.items, selectedIds) }) }}</span>
        </button>
        <div v-show="!grouped || !collapsed[g.key]" class="card-list" :class="{ 'is-compact': compact }">
          <ContainerCard v-for="c in g.items" :key="c.id" :c="c" :selected="selectedIds.has(c.id)" :hide-project="grouped" :compact="compact" :flow="flowByName.get(c.name)" :readonly="readonly" :selectable="!readonly && (!isMobile || batchMode)" :online="online" :pending="!!pending[c.id]" @command="onCommand" @select="onSelect" />
        </div>
      </div>
    </div>

    <BatchUpgradeDialog v-model="batchVisible" :plan="batchPlan" :submitting="submitting" :changed="batchChanged" @confirm="confirmBatch" />
    <ContainerForm v-model="formVisible" :edit-id="formEditId" :edit-name="formEditName" @saved="load" />

    <el-dialog v-model="delVisible" :title="t('docker.container.list.deleteTitle')" width="440px" :fullscreen="false" append-to-body>
      <i18n-t keypath="docker.container.list.deleteText" tag="p" class="dlg-text">
        <template #name><b>{{ delTarget?.name }}</b></template>
      </i18n-t>
      <el-checkbox v-model="delVolumes">{{ t('docker.container.list.deleteVolumes') }}</el-checkbox>
      <template #footer>
        <el-button @click="delVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="danger" :loading="delBusy" @click="doDelete">{{ t('common.delete') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="commitVisible" :title="t('docker.container.list.commitTitle')" width="480px" :fullscreen="isMobile" append-to-body>
      <el-form :label-position="labelPosition" label-width="80px">
        <el-form-item :label="t('docker.container.list.repo')" required><el-input v-model="commitForm.repo" :placeholder="t('docker.container.list.repoPlaceholder')" class="mono" /></el-form-item>
        <el-form-item :label="t('docker.container.list.tag')"><el-input v-model="commitForm.tag" placeholder="latest" class="mono" /></el-form-item>
        <el-form-item :label="t('common.remark')"><el-input v-model="commitForm.comment" /></el-form-item>
        <el-form-item :label="t('docker.container.list.pauseContainer')"><el-switch v-model="commitForm.pause" /><span class="help">{{ t('docker.container.list.pauseHelp') }}</span></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="commitVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="commitBusy" @click="doCommit">{{ t('docker.container.list.commit') }}</el-button>
      </template>
    </el-dialog>
    <RestartOverlay ref="overlay" />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, inject, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowUpCircle, CheckSquare, ChevronDown, ChevronRight, FolderTree, Plus, Search, SearchCheck, X } from 'lucide-vue-next'
import { api } from '../../api'
import { useFormLayout } from '../../composables/useIsMobile'
import CompactToggle from '../../components/CompactToggle.vue'
import { useCompactView } from '../../composables/useCompactView'
import RestartOverlay from '../../components/RestartOverlay.vue'
import ContainerCard from './ContainerCard.vue'
import RangeSwitch from '../../components/RangeSwitch.vue'
import { MAX_BATCH, buildBatchPlan, countSelected, pruneSelection, scopeKey, verifyBatch, withRebuilt, type BatchKind, type BatchPlan } from './batchPlan'
import { isProblem } from './format'
import { matchesState } from './containerActions'
import { isReadonly as readonly } from '../../nav'
import { reportError, dockerError, errors, lastOkAt, containerList } from './state'
import { DETAIL_HOST } from './detailHost'
import LoadError from '../../components/LoadError.vue'
import MoreActions, { type MoreItem } from '../../components/MoreActions.vue'
import { cancelTask, trackedTasks, trackTask } from './tasks'
import type { ContainerView, DockerTask } from './types'
import UpdateBanner, { type BannerPhase } from './UpdateBanner.vue'
import { checkProgress, dockerFlow, mergeItems, retryIds, summarize, syncFlow, toFlowItems, upgradableIds, type FlowItem, type FlowSummary, type TaskItem } from './upgradeFlow'
import EmptyState from '../../components/EmptyState.vue'
import ListSkeleton from '../../components/ListSkeleton.vue'

const { t } = useI18n()
// 批量升级确认框与容器表单按需加载
const BatchUpgradeDialog = defineAsyncComponent(() => import('./BatchUpgradeDialog.vue'))
const ContainerForm = defineAsyncComponent(() => import('./ContainerForm.vue'))

const { isMobile, labelPosition } = useFormLayout()
const containers = ref<ContainerView[]>([])
const loading = ref(false)
const keyword = ref('')
const stateFilter = ref('all')
// 容器状态筛选：五个选项在手机上会折成两行，由 RangeSwitch 改为下拉
const stateOptions = computed(() => [
  { value: 'all', label: t('docker.container.list.all') },
  { value: 'running', label: t('common.running') },
  { value: 'stopped', label: t('common.stopped') },
  { value: 'problem', label: t('docker.container.list.problem') },
  { value: 'upgrade', label: `${t('dockerUpdate.filterUpgradable')} ${upgradable.value.length}` },
  ...(isMobile.value ? extraOptions.value : []),
])
// 更多状态：桌面在下拉按钮里，手机并入状态下拉
const extraOptions = computed(() => [
  { value: 'paused', label: t('docker.state.paused') },
  { value: 'created', label: t('docker.state.created') },
  { value: 'restarting', label: t('docker.state.restarting') },
])
const extraActive = computed(() => extraOptions.value.some((o) => o.value === stateFilter.value))
const extraLabel = computed(() => extraOptions.value.find((o) => o.value === stateFilter.value)?.label ?? '')
// online 为引擎可用：失联时保留列表与查看入口，写动作置灰
const online = computed(() => !dockerError.value)
// engineFirstDown 为首次进入就连不上引擎（从未成功读取过）：收起依赖引擎的动作
const engineFirstDown = computed(() => !!dockerError.value && !lastOkAt.value)
// loadErr 为容器列表读取失败（引擎失联时由页面顶部统一提示，这里不重复）
const loadErr = computed(() => (dockerError.value ? '' : errors.containers ?? ''))
// batchMode 为手机上的批量选择模式：进入后卡片才显示勾选框
const batchMode = ref(false)

function exitBatch() {
  batchMode.value = false
  clearSelection()
}

function clearFilters() {
  keyword.value = ''
  stateFilter.value = 'all'
}

// 手机「更多」：检查全部更新、项目分组开关、批量选择
const mobileMore = computed<MoreItem[]>(() => {
  const items: MoreItem[] = []
  if (!readonly.value && !engineFirstDown.value) {
    items.push({ key: 'check', label: t('docker.container.list.checkAll'), icon: SearchCheck, disabled: flowBusy.value || !online.value, run: checkAll })
  }
  items.push({ key: 'group', label: grouped.value ? t('dockerUx.list.ungroup') : t('docker.container.list.groupByProject'), icon: FolderTree, run: () => (grouped.value = !grouped.value) })
  if (!readonly.value) {
    items.push({ key: 'batch', label: batchMode.value ? t('dockerUx.selection.done') : t('dockerUx.selection.batch'), icon: CheckSquare, run: () => (batchMode.value ? exitBatch() : (batchMode.value = true)) })
  }
  return items
})

// pending 记录每行提交中的请求（容器 ID -> true），成功后以服务端回读为准
const pending = reactive<Record<string, boolean>>({})
const grouped = ref(true)
const compact = useCompactView('docker.containers')
const collapsed = reactive<Record<string, boolean>>({})
const selectedIds = ref(new Set<string>())
const checkingAll = ref(false)

// 详情抽屉由 Docker 页面统一承载（与 Compose、卷、网络共用）
const host = inject(DETAIL_HOST)
const formVisible = ref(false)
const formEditId = ref<string>()
const formEditName = ref('')
const delVisible = ref(false)
const delTarget = ref<ContainerView>()
const delVolumes = ref(false)
const delBusy = ref(false)
const commitVisible = ref(false)
const commitTarget = ref<ContainerView>()
const commitBusy = ref(false)
const commitForm = reactive({ repo: '', tag: 'latest', comment: '', pause: true })

const selected = computed(() => Array.from(selectedIds.value))
const upgradable = computed(() => upgradableIds(containers.value))
const upgradableSet = computed(() => new Set(upgradable.value))
const runningCount = computed(() => containers.value.filter((c) => c.state === 'running').length)

function groupUpgradable(items: ContainerView[]): number {
  return items.filter((c) => upgradableSet.value.has(c.id)).length
}

// ---------- 检查更新与批量升级的进度（横幅 + 列表行内状态） ----------

// 当前一轮的状态放在模块级（dockerFlow），离开页面再回来仍能看到进度
const flow = dockerFlow
// submitting 为批量升级请求已发出、还没拿到任务 ID：防止连点「全部升级」「重试失败项」提交两轮
const submitting = ref(false)
const flowBusy = computed(() => submitting.value || flow.value?.status === 'running')
const flowItems = computed<FlowItem[]>(() => (flow.value?.kind === 'upgrade' ? toFlowItems(flow.value.items, flow.value.names) : []))
const flowByName = computed(() => new Map(flowItems.value.map((it) => [it.name, it])))

const emptySummary: FlowSummary = { total: 0, done: 0, failed: 0, skipped: 0, running: 0, pending: 0, finished: 0 }

const banner = computed(() => {
  const f = flow.value
  if (!f) {
    return null
  }
  const summary = f.kind === 'upgrade' ? summarize(flowItems.value) : emptySummary
  const prog = checkProgress(f.lines, f.runningTotal)
  let phase: BannerPhase
  if (f.status === 'running') {
    phase = f.kind === 'check' ? 'checking' : 'upgrading'
  } else if (f.kind === 'check') {
    phase = f.status === 'done' ? 'checked' : 'error'
  } else {
    phase = f.items.length ? 'finished' : 'error'
  }
  return { phase, checkDone: prog.done, checkTotal: prog.total, summary, aborted: f.status === 'cancelled', error: f.error, lines: f.lines }
})

// 同步后台任务的进度到界面状态；轮询由 tasks.ts 完成，任务条目被挤出最近列表后保留最后一次的数据
watch(
  () => {
    const f = flow.value
    return f ? trackedTasks.find((x) => x.id === f.taskId) : undefined
  },
  (task) => {
    if (task) {
      syncFlow(task)
    }
  },
  { deep: true },
)

function closeFlow() {
  flow.value = null
}

function cancelFlow() {
  if (flow.value) {
    cancelTask(flow.value.taskId)
  }
}

const filtered = computed(() => {
  const k = keyword.value.trim().toLowerCase()
  return containers.value.filter((c) => {
    // 「已停止」精确匹配 exited；暂停、重启中等不再混入（矩阵见 containerActions.ts）
    if (!matchesState(c, stateFilter.value, isProblem)) {
      return false
    }
    // 可升级：升级过程中与结束后仍显示本轮处理过的容器，便于看到每个的结果
    if (stateFilter.value === 'upgrade' && !upgradableSet.value.has(c.id) && !flowByName.value.has(c.name)) {
      return false
    }
    return !k || c.name.toLowerCase().includes(k) || c.image.toLowerCase().includes(k) || (c.project ?? '').toLowerCase().includes(k)
  })
})

const groups = computed(() => {
  if (!grouped.value) {
    return filtered.value.length ? [{ key: '*', name: '', items: filtered.value, running: 0, problems: 0 }] : []
  }
  const map = new Map<string, ContainerView[]>()
  for (const c of filtered.value) {
    const key = c.project || ''
    if (!map.has(key)) {
      map.set(key, [])
    }
    map.get(key)!.push(c)
  }
  // 项目在前按名称排序，独立容器放最后
  const keys = Array.from(map.keys()).sort((a, b) => {
    if (a === '' || b === '') {
      return a === '' ? 1 : -1
    }
    return a.localeCompare(b)
  })
  return keys.map((key) => {
    const items = map.get(key)!
    return { key: key || '__none', name: key || t('docker.container.list.standalone'), items, running: items.filter((c) => c.state === 'running').length, problems: items.filter((c) => isProblem(c)).length }
  })
})

function toggle(key: string) {
  collapsed[key] = !collapsed[key]
}

function onSelect(id: string, v: boolean) {
  const s = new Set(selectedIds.value)
  if (v) {
    s.add(id)
  } else {
    s.delete(id)
  }
  selectedIds.value = s
}

function clearSelection() {
  selectedIds.value = new Set()
}

// 关键词或状态筛选变化时清空勾选：屏幕上看不到的勾选项不应继续留在「升级选中」里；
// 折叠分组只改变展示，不清空
watch(
  () => scopeKey(keyword.value, stateFilter.value),
  () => {
    const n = selectedIds.value.size
    if (n) {
      clearSelection()
      ElMessage.info(t('dockerUx.selection.cleared', { count: n }))
    }
  },
)

async function load() {
  loading.value = true
  try {
    containers.value = (await api.get<ContainerView[]>('/api/docker/containers')) ?? []
    containerList.value = containers.value
    reportError('', 'containers')
    // 按 ID 保存选择，刷新时剔除已不存在的容器
    selectedIds.value = pruneSelection(selectedIds.value, containers.value)
  } catch (e) {
    reportError((e as Error).message, 'containers')
  } finally {
    loading.value = false
  }
}

function openForm(c?: ContainerView) {
  formEditId.value = c?.id
  formEditName.value = c?.name ?? ''
  formVisible.value = true
}

function openDetail(c: ContainerView, tab: string) {
  host?.openContainer(c.id, tab)
}

// simpleAction 发出一次启停类请求：同一行提交中时忽略重复点击，成功后重新读取列表，以服务端状态为准
async function simpleAction(c: ContainerView, action: string) {
  if (pending[c.id]) {
    return
  }
  pending[c.id] = true
  try {
    await api.post(`/api/docker/containers/${c.id}/${action}`)
    ElMessage.success(t('docker.container.list.executed'))
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    delete pending[c.id]
  }
}

async function confirmThen(msg: string, title: string, fn: () => Promise<void>) {
  try {
    await ElMessageBox.confirm(msg, title, { type: 'warning' })
  } catch {
    return
  }
  await fn()
}

async function onCommand(c: ContainerView, cmd: string) {
  switch (cmd) {
    case 'start':
    case 'pause':
    case 'unpause':
      await simpleAction(c, cmd)
      break
    case 'restart':
      // 重启会短暂中断服务：写明目标后再执行
      await confirmThen(t('dockerUx.action.restartConfirm', { name: c.name }), t('dockerUx.action.restartTitle'), () => simpleAction(c, 'restart'))
      break
    case 'stop':
      await confirmThen(t('docker.container.list.stopConfirm', { name: c.name }), t('docker.container.list.stopTitle'), () => simpleAction(c, 'stop'))
      break
    case 'kill':
      await confirmThen(t('docker.container.list.killConfirm', { name: c.name }), t('docker.container.list.killTitle'), () => simpleAction(c, 'kill'))
      break
    case 'detail':
      openDetail(c, 'overview')
      break
    case 'logs':
    case 'term':
    case 'files':
      openDetail(c, cmd)
      break
    case 'edit':
      openForm(c)
      break
    case 'rename':
      await rename(c)
      break
    case 'commit':
      commitTarget.value = c
      commitForm.repo = c.image.split(':')[0].replace(/^sha256$/, '')
      commitForm.tag = 'latest'
      commitForm.comment = ''
      commitForm.pause = true
      commitVisible.value = true
      break
    case 'check':
      await check(c)
      break
    case 'upgrade':
      await upgrade(c)
      break
    case 'delete':
      delTarget.value = c
      delVolumes.value = false
      delVisible.value = true
      break
  }
}

async function rename(c: ContainerView) {
  try {
    const { value } = await ElMessageBox.prompt(t('docker.container.list.renamePrompt'), t('docker.container.list.renameTitle'), { inputValue: c.name, inputPattern: /^[a-zA-Z0-9][a-zA-Z0-9_.-]*$/, inputErrorMessage: t('docker.container.list.renameInvalid') })
    await api.post(`/api/docker/containers/${c.id}/rename`, { name: value })
    await load()
  } catch (e) {
    if (e !== 'cancel' && e !== 'close') {
      ElMessage.error((e as Error).message)
    }
  }
}

async function doDelete() {
  if (!delTarget.value) {
    return
  }
  delBusy.value = true
  try {
    await api.del(`/api/docker/containers/${delTarget.value.id}${delVolumes.value ? '?volumes=1' : ''}`)
    delVisible.value = false
    ElMessage.success(t('common.deleted'))
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    delBusy.value = false
  }
}

async function doCommit() {
  if (!commitTarget.value || !commitForm.repo.trim()) {
    ElMessage.warning(t('docker.container.list.repoRequired'))
    return
  }
  commitBusy.value = true
  try {
    await api.post(`/api/docker/containers/${commitTarget.value.id}/commit`, { repo: commitForm.repo.trim(), tag: commitForm.tag.trim() || 'latest', comment: commitForm.comment, pause: commitForm.pause })
    ElMessage.success(t('docker.container.list.committed'))
    commitVisible.value = false
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    commitBusy.value = false
  }
}

async function check(c: ContainerView) {
  c.busy = true
  try {
    await api.post(`/api/docker/containers/${c.id}/check`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    c.busy = false
  }
}

// overlay 是升级 Gately 自身后的重启等待层
const overlay = ref<InstanceType<typeof RestartOverlay>>()

async function upgrade(c: ContainerView) {
  const msg = c.self ? t('docker.container.list.selfUpgradeConfirm', { name: c.name }) : t('docker.container.list.upgradeConfirm', { name: c.name })
  await confirmThen(msg, t('docker.container.list.upgradeTitle'), async () => {
    c.busy = true
    try {
      const r = await api.post<{ self?: boolean; upToDate?: boolean }>(`/api/docker/containers/${c.id}/upgrade`)
      if (r?.self) {
        // 自身由辅助容器重建：已是最新时不会重启，否则等待 Gately 重启后刷新页面
        if (r.upToDate) {
          ElMessage.info(t('docker.container.list.selfUpToDate'))
          await load()
        } else {
          overlay.value?.start(t('docker.container.list.selfUpgradeRestarting'))
        }
        return
      }
      ElMessage.success(t('docker.container.list.upgradeDone'))
      await load()
    } catch (e) {
      ElMessage.error((e as Error).message)
    } finally {
      c.busy = false
    }
  })
}

async function checkAll() {
  checkingAll.value = true
  try {
    const r = await api.post<{ task: string }>('/api/docker/containers/check-all')
    flow.value = { kind: 'check', taskId: r.task, names: {}, runningTotal: runningCount.value, status: 'running', error: '', lines: [], items: [] }
    trackTask(r.task, t('docker.container.list.checkAllTask'), (task) => {
      // 任务条目可能已被挤出最近列表，结束时直接用最终快照收尾，横幅不会卡在进行中
      syncFlow(task)
      checkingAll.value = false
      if (task.status === 'cancelled') {
        flow.value = null
      }
      load()
    }, undefined, true)
  } catch (e) {
    checkingAll.value = false
    ElMessage.error((e as Error).message)
  }
}

// ---------- 批量升级：勾选、确认和提交用同一份名单 ----------

const batchVisible = ref(false)
const batchPlan = ref<BatchPlan | null>(null)
// batchChanged 为提交前复核发现名单变化时的说明，展示在确认框里
const batchChanged = ref('')
// batchRequest 记录本次确认的范围与原始请求，复核失败时据此重新生成预览
let batchRequest: { kind: BatchKind; ids: string[]; reasons: Record<string, string>; names: Record<string, string>; prior?: TaskItem[] } | null = null
// batchBase 为生成当前预览时用的容器列表快照：确认框打开期间后台刷新 containers 不影响复核基准，
// 否则已消失的 ID 会在并入同名新容器时被悄悄剔出名单，复核也看不到
let batchBase: ContainerView[] = []

// openBatch 冻结名单并打开确认框；不发任何写请求，取消即零请求
function openBatch(kind: BatchKind, ids: string[], reasons: Record<string, string> = {}, names: Record<string, string> = {}, prior?: TaskItem[]) {
  if (flowBusy.value || batchVisible.value) {
    return
  }
  const visible = new Set(filtered.value.map((c) => c.id))
  const plan = buildBatchPlan(kind, ids, containers.value, { visible, reasons, names })
  if (plan.tooMany) {
    ElMessage.warning(t('dockerUpdate.tooMany', { max: MAX_BATCH }))
    return
  }
  if (!plan.ids.length && !plan.rebuilt.length) {
    ElMessage.info(t('dockerUx.batch.nothing'))
    return
  }
  batchRequest = { kind, ids, reasons, names, prior }
  batchBase = containers.value
  batchChanged.value = ''
  batchPlan.value = plan
  batchVisible.value = true
}

function upgradeSelected() {
  openBatch('selected', selected.value)
}

// 升级全部可更新项：范围是所有有新版本的容器（含当前筛选外的），确认框里写明筛选外的数量
function upgradeAll() {
  openBatch('all', upgradable.value)
}

// 重试上一轮失败或被跳过的容器（only 非空时只重试其中指定的）：按原 ID 重新校验，显示上轮原因；同名新 ID 交给用户重新选择
function retryFailed(only?: string[]) {
  const f = flow.value
  if (!f) {
    return
  }
  const reasons: Record<string, string> = {}
  for (const it of flowItems.value) {
    if (it.error) {
      reasons[it.id] = it.error
    }
  }
  openBatch('retry', only ?? retryIds(flowItems.value), reasons, f.names, f.items)
}

// retryTask 从任务记录重试：先读取最新列表，再按原 ID 生成名单（带上轮原因），同名新 ID 交给用户重新选择
async function retryTask(task: DockerTask & { items?: TaskItem[] }) {
  await load()
  const items = task.items ?? []
  const ids = items.filter((it) => it.state === 'failed' || it.state === 'skipped').map((it) => it.id)
  const reasons: Record<string, string> = {}
  for (const it of items) {
    if (it.error) {
      reasons[it.id] = it.error
    }
  }
  // 名称取本页这一轮的记录；不是本页发起的任务时用当前列表里还在的容器名
  const names: Record<string, string> = flow.value?.taskId === task.id ? { ...flow.value.names } : {}
  for (const c of containers.value) {
    names[c.id] = names[c.id] ?? c.name
  }
  openBatch('retry', ids, reasons, names, flow.value?.taskId === task.id ? flow.value.items : undefined)
}

// confirmBatch 提交前重新读取列表，复核冻结名单的目标、忙碌状态与自身标记；有变化时回到预览让用户重新确认
async function confirmBatch(picked: Set<string>) {
  const plan = batchPlan.value
  if (!plan || submitting.value || flowBusy.value) {
    return
  }
  submitting.value = true
  try {
    const before = batchBase
    const finalPlan = withRebuilt(plan, picked, before)
    let fresh: ContainerView[]
    try {
      fresh = (await api.get<ContainerView[]>('/api/docker/containers')) ?? []
    } catch (e) {
      ElMessage.error((e as Error).message)
      return
    }
    containers.value = fresh
    containerList.value = fresh
    selectedIds.value = pruneSelection(selectedIds.value, fresh)
    const v = verifyBatch(finalPlan.ids, before, fresh)
    if (!v.ok) {
      // 名单有变化：用同样的请求范围按最新列表重新生成预览，不提交
      const req = batchRequest
      const ids = req ? Array.from(new Set([...req.ids, ...picked])) : finalPlan.ids
      const visible = new Set(filtered.value.map((c) => c.id))
      batchPlan.value = buildBatchPlan(finalPlan.kind, ids, fresh, { visible, reasons: req?.reasons, names: req?.names })
      batchBase = fresh
      batchChanged.value = t('dockerUx.batch.changed', { missing: v.missing.length, busy: v.busy.length, self: v.selfChanged.length })
      return
    }
    const ok = await submitBatch(finalPlan.ids, fresh, batchRequest?.prior)
    if (ok) {
      batchVisible.value = false
      if (finalPlan.kind === 'selected') {
        clearSelection()
      }
    }
  } finally {
    submitting.value = false
  }
}

// submitBatch 按确认过的 ID 清单提交批量升级任务，返回是否已提交
async function submitBatch(ids: string[], list: ContainerView[], prior?: TaskItem[]): Promise<boolean> {
  if (!ids.length) {
    return false
  }
  // 预览行数没超但并入重新选中的同名新容器后超过上限：明确提示，不要像点了没反应
  if (ids.length > MAX_BATCH) {
    ElMessage.warning(t('dockerUpdate.tooMany', { max: MAX_BATCH }))
    return false
  }
  const withSelf = list.some((c) => c.self && ids.includes(c.id))
  try {
    const r = await api.post<{ task: string }>('/api/docker/containers/upgrade-batch', { ids })
    // 保留上一轮的结果时，旧 ID 的名称也要留着
    const names: Record<string, string> = prior ? { ...flow.value?.names } : {}
    for (const c of list) {
      names[c.id] = c.name
    }
    flow.value = { kind: 'upgrade', taskId: r.task, names, runningTotal: 0, status: 'running', error: '', lines: [], items: mergeItems(prior, ids.map((id) => ({ id, state: 'pending' as const })), names), prior }
    trackTask(r.task, t('docker.container.list.batchTask'), (task) => {
      syncFlow(task)
      // 包含自身且任务成功时 Gately 会随后重启（自身已是最新时等待层几秒后直接刷新）
      if (withSelf && task.status === 'done') {
        overlay.value?.start(t('docker.container.list.selfUpgradeRestarting'))
        return
      }
      load()
    }, withSelf ? () => {
      // 没轮询到 done 时 Gately 已重启（标签页在后台被节流或网络慢），新进程里查不到旧任务，同样显示等待层
      overlay.value?.start(t('docker.container.list.selfUpgradeRestarting'))
    } : undefined, true)
    return true
  } catch (e) {
    ElMessage.error((e as Error).message)
    return false
  }
}

// reload 供页头「刷新」调用；create 供页头「新建」
defineExpose({ reload: load, create: () => openForm(), retryTask })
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
.sel-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
  margin-bottom: var(--g-space-5);
  padding: var(--g-space-3) var(--g-space-4);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
}
.sel-bar .el-button + .el-button {
  margin-left: 0;
}
.sel-count {
  margin-right: auto;
  font-weight: 600;
}
.g-prob {
  padding: 0 var(--g-space-2);
  border-radius: var(--g-radius-xs);
  font-size: var(--g-fs-sm);
  color: var(--el-color-danger);
  background: var(--el-color-danger-light-9);
  cursor: pointer;
}
.g-prob:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
.t-ops {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  margin-left: auto;
}
.t-ops .el-button + .el-button {
  margin-left: 0;
}
.group + .group {
  margin-top: var(--g-space-6);
}
.g-head {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  width: 100%;
  min-height: 40px;
  padding: var(--g-space-1) var(--g-space-1);
  margin-bottom: var(--g-space-3);
  border: none;
  background: transparent;
  color: var(--el-text-color-primary);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.chev {
  transition: transform 0.15s;
  color: var(--el-text-color-secondary);
}
.chev.open {
  transform: rotate(90deg);
}
.g-name {
  font-weight: 600;
  word-break: break-all;
}
.g-count {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.g-upd {
  padding: 0 var(--g-space-2);
  border: 1px solid var(--el-text-color-primary);
  border-radius: var(--g-radius-xs);
  font-size: var(--g-fs-sm);
  font-weight: 600;
  line-height: 18px;
}
.g-sel {
  padding: 0 var(--g-space-2);
  border-radius: var(--g-radius-xs);
  font-size: var(--g-fs-sm);
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
}
.dd-icon {
  margin-left: var(--g-space-1);
}
.dlg-text {
  margin: 0 0 var(--g-space-5);
  line-height: 1.6;
  word-break: break-all;
}
@media (max-width: 767.98px) {
  /* 搜索框占满剩余宽度，状态下拉与「更多」紧随其后，三者同一行 */
  .toolbar {
    flex-wrap: nowrap;
    gap: var(--g-space-3);
  }
  .t-search {
    flex: 1 1 auto;
    width: auto;
    min-width: 0;
  }
  .t-filter {
    flex: 0 1 auto;
    max-width: 40%;
  }
  .t-more {
    flex: 0 0 auto;
  }
  .sel-bar .el-button {
    min-height: 40px;
  }
  .toolbar :deep(input) {
    font-size: var(--g-fs-lg);
  }
}
</style>

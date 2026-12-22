<template>
  <div>
    <PageHeader :title="t('uptime.title')" doc="modules/uptime" :desc="t('uptime.desc')" :icon="HeartPulse">
      <el-button :icon="RefreshCw" :loading="refreshing" @click="refresh">{{ t('common.refresh') }}</el-button>
      <el-button v-if="!isReadonly" :icon="Settings2" @click="openSettings">{{ t('uptime.settings') }}</el-button>
      <el-button v-if="!isReadonly" type="primary" :icon="Plus" @click="openMonitor()">{{ t('uptime.addMonitor') }}</el-button>
    </PageHeader>

    <!-- 默认关闭：开启前不会按计划采样 -->
    <el-alert v-if="settings && !settings.enable" type="warning" :closable="false" show-icon class="banner" :title="t('uptime.disabledTitle')">
      <div class="banner-body">
        <span>{{ t('uptime.disabledDesc') }}</span>
        <el-button v-if="!isReadonly" type="primary" size="small" :loading="enabling" @click="turnOn">{{ t('uptime.turnOn') }}</el-button>
      </div>
    </el-alert>
    <el-alert v-if="!notifyEnabled" type="warning" :closable="false" show-icon class="banner" :title="t('uptime.noNotify')" />

    <div v-if="status" class="summary">
      <div class="sum"><span class="k">{{ t('uptime.sumTotal') }}</span><b>{{ status.total }}</b></div>
      <div class="sum ok"><span class="k">{{ t('uptime.sumUp') }}</span><b>{{ status.up }}</b></div>
      <div class="sum" :class="{ bad: status.down > 0 }"><span class="k">{{ t('uptime.sumDown') }}</span><b>{{ status.down }}</b></div>
      <div class="sum"><span class="k">{{ t('uptime.sumPaused') }}</span><b>{{ status.paused }}</b></div>
      <div class="sum"><span class="k">{{ t('uptime.sumStorage') }}</span><b>{{ formatBytes(status.storageBytes) }}</b></div>
      <div v-if="status.activeWindows?.length" class="sum wide">
        <Wrench :size="14" aria-hidden="true" />
        <span>{{ t('uptime.activeWindows', { names: status.activeWindows.join(t('uptime.separator')) }) }}</span>
      </div>
    </div>

    <section>
      <div class="section-head g-sticky-bar">
        <h3 class="section">{{ t('uptime.monitors') }}</h3>
        <div class="section-tools">
          <ListTools v-if="!isReadonly" :gl="gl" size="small" />
          <CompactToggle v-model="compact" size="small" />
        </div>
      </div>
      <GroupedList :gl="gl" :error="loadError" :compact="compact" grid :empty-text="t('uptime.noMonitors')" @retry="loadMonitors">
        <template #item="{ it, item: m, sorting, bind }">
          <EntityCard v-bind="bind" :off="!m.enable" :compact="compact || sorting">
            <template #lead>
              <SortCheck v-if="sorting" :gl="gl" :id="it.id" />
              <el-switch v-else-if="!isReadonly" :model-value="m.enable" :aria-label="t('common.toggleItem', { name: m.name || '-' })" @change="(v: string | number | boolean) => toggleMonitor(m, Boolean(v))" />
            </template>
            <template #title>{{ m.name }}</template>
            <template #sub>
              <el-tag size="small" effect="plain">{{ typeLabel(m.type) }}</el-tag>
              <span class="mono target" :title="m.target">{{ m.target }}</span>
            </template>
            <template #status>
              <StatusBadge :type="badgeType(m.status.state)" :text="stateText(m.status.state)" />
            </template>
            <div class="bar" role="img" :aria-label="t('uptime.recentBar')">
              <i v-for="(c, i) in barCells(m.status.recent)" :key="i" :class="c.cls" />
            </div>
            <Field :label="t('uptime.uptime24h')">{{ formatPercent(m.status.uptime24h) }}</Field>
            <Field :label="t('uptime.latency')">{{ formatMs(m.status.latencyMs) }}</Field>
            <Field :label="t('uptime.interval')">{{ t('uptime.everySeconds', { n: m.interval }) }}</Field>
            <Field v-if="m.status.since" :label="t('uptime.since')">{{ fmt(m.status.since) }}</Field>
            <Field v-if="m.status.maintenance || !m.notify" :label="t('uptime.notify')">
              <el-tag v-if="m.status.maintenance" size="small" type="info" effect="plain">{{ t('uptime.inMaintenance') }}</el-tag>
              <el-tag v-if="!m.notify" size="small" type="info" effect="plain">{{ t('uptime.notifyOff') }}</el-tag>
            </Field>
            <Field v-if="m.status.state === 'down' && m.status.lastError" :label="t('uptime.lastError')" wide>
              <span class="text-danger err">{{ m.status.lastError }}</span>
            </Field>
            <Field v-if="m.remark" :label="t('common.remark')" wide>{{ m.remark }}</Field>
            <template v-if="sorting" #actions>
              <SortMoves :gl="gl" :it="it" />
            </template>
            <template v-else #actions>
              <el-button text size="small" :icon="Activity" @click="openDetail(m)">{{ t('uptime.detail') }}</el-button>
              <el-button v-if="!isReadonly" text size="small" :icon="Play" :loading="checking.has(m.key)" @click="checkNow(m)">{{ t('uptime.checkNow') }}</el-button>
              <router-link class="tl-link" :to="timelineLink(m.key)">
                <el-button text size="small" :icon="GanttChart">{{ t('uptime.viewTimeline') }}</el-button>
              </router-link>
              <el-button text size="small" :icon="ScrollText" @click="openObjectLogs(objectTarget('uptime', m, { text: true }))">{{ t('logx.object.menu') }}</el-button>
              <template v-if="!isReadonly">
                <el-button text size="small" :icon="Pencil" @click="openMonitor(m)">{{ t('common.edit') }}</el-button>
                <el-popconfirm :title="t('uptime.confirmDeleteMonitor')" @confirm="removeMonitor(m)">
                  <template #reference>
                    <el-button text size="small" type="danger" :icon="Trash2">{{ t('common.delete') }}</el-button>
                  </template>
                </el-popconfirm>
              </template>
            </template>
          </EntityCard>
        </template>
      </GroupedList>
    </section>

    <section>
      <div class="section-head">
        <h3 class="section">{{ t('uptime.windows') }}</h3>
        <el-button v-if="!isReadonly" size="small" :icon="Plus" @click="openWindow()">{{ t('uptime.addWindow') }}</el-button>
      </div>
      <p class="form-help win-help">{{ t('uptime.windowBehavior') }}</p>
      <EmptyState v-if="!windows.length" size="sm" :icon="Wrench" :title="t('uptime.noWindows')" />
      <div v-else class="card-grid">
        <EntityCard v-for="w in windows" :key="w.key" :off="!w.enable">
          <template #lead>
            <el-switch v-if="!isReadonly" :model-value="w.enable" :aria-label="t('common.toggleItem', { name: w.name || '-' })" @change="(v: string | number | boolean) => toggleWindow(w, Boolean(v))" />
          </template>
          <template #title>{{ w.name }}</template>
          <template #sub>
            <el-tag size="small" effect="plain">{{ kindLabel(w.kind) }}</el-tag>
          </template>
          <template #status>
            <StatusBadge v-if="w.active" type="running" :text="t('uptime.windowActive')" />
          </template>
          <Field :label="t('uptime.windowWhen')" wide>{{ windowText(w) }}</Field>
          <Field :label="t('uptime.windowScope')" wide>{{ windowScope(w) }}</Field>
          <Field v-if="w.nextStart && !w.active" :label="t('uptime.windowNext')" wide>{{ fmt(w.nextStart) }}</Field>
          <Field v-if="w.remark" :label="t('common.remark')" wide>{{ w.remark }}</Field>
          <template v-if="!isReadonly" #actions>
            <el-button text size="small" :icon="Pencil" @click="openWindow(w)">{{ t('common.edit') }}</el-button>
            <el-popconfirm :title="t('uptime.confirmDeleteWindow')" @confirm="removeWindow(w)">
              <template #reference>
                <el-button text size="small" type="danger" :icon="Trash2">{{ t('common.delete') }}</el-button>
              </template>
            </el-popconfirm>
          </template>
        </EntityCard>
      </div>
    </section>

    <section>
      <div class="section-head">
        <h3 class="section">{{ t('uptime.incidents') }}</h3>
      </div>
      <div class="g-card">
        <EmptyState v-if="!incidents.length" size="sm" :icon="ShieldCheck" :title="t('uptime.noIncidents')" />
        <ul v-else class="incidents">
          <li v-for="(i, n) in incidents" :key="n">
            <el-tag size="small" :type="i.state === 'down' ? 'danger' : 'success'" effect="light">{{ i.state === 'down' ? t('uptime.incDown') : t('uptime.incUp') }}</el-tag>
            <b class="inc-name">{{ i.name || i.monitor }}</b>
            <span class="meta mono">{{ fmt(i.time) }}</span>
            <el-tag v-if="i.suppressed" size="small" type="info" effect="plain">{{ t('uptime.suppressed') }}</el-tag>
            <el-tag v-else-if="i.notified" size="small" type="success" effect="plain">{{ t('uptime.notified') }}</el-tag>
            <el-tag v-else size="small" type="info" effect="plain">{{ t('uptime.notNotified') }}</el-tag>
            <span v-if="i.reason" class="inc-reason">{{ i.reason }}</span>
          </li>
        </ul>
      </div>
    </section>

    <UptimeMonitorDialog v-model="monitorVisible" :monitor="editingMonitor" :groups="gl.groupNames.value" :copy-from="null" @saved="loadMonitors(); loadStatus()" />
    <UptimeWindowDialog v-model="windowVisible" :window="editingWindow" :monitors="monitors" :zone-label="zoneLabel" @saved="loadWindows" />
    <UptimeDetailDrawer v-model="detailVisible" :monitor="detailMonitor" :timezone="status?.timezone ?? ''" :offset="status?.offset ?? ''" />

    <el-dialog v-model="settingsVisible" :title="t('uptime.settings')" width="480px" :fullscreen="isMobile">
      <el-form :model="settingsForm" label-width="130px" :label-position="labelPosition" @submit.prevent>
        <el-form-item :label="t('common.enable')">
          <el-switch v-model="settingsForm.enable" />
          <div class="form-help">{{ t('uptime.disabledDesc') }}</div>
        </el-form-item>
        <el-form-item :label="t('uptime.concurrency')">
          <el-input-number v-model="settingsForm.concurrency" :min="1" :max="32" controls-position="right" />
          <div class="form-help">{{ t('uptime.concurrencyHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('uptime.retentionDays')">
          <el-input-number v-model="settingsForm.retentionDays" :min="1" :max="90" controls-position="right" />
        </el-form-item>
        <el-form-item :label="t('uptime.maxStorage')">
          <el-input-number v-model="settingsForm.maxStorageMB" :min="1" :max="1024" controls-position="right" />
          <span class="meta unit">MB</span>
          <div class="form-help">{{ t('uptime.maxStorageHelp') }}</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="settingsVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="savingSettings" @click="saveSettings">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { Activity, GanttChart, HeartPulse, Pencil, Play, Plus, RefreshCw, ScrollText, Settings2, ShieldCheck, Trash2, Wrench } from 'lucide-vue-next'
import { objectTarget, openObjectLogs } from '../objectLogs'
import { api, errorText } from '../api'
import { isReadonly, moduleEnabled } from '../nav'
import PageHeader from '../components/PageHeader.vue'
import EntityCard from '../components/EntityCard.vue'
import GroupedList from '../components/GroupedList.vue'
import ListTools from '../components/ListTools.vue'
import CompactToggle from '../components/CompactToggle.vue'
import SortCheck from '../components/SortCheck.vue'
import SortMoves from '../components/SortMoves.vue'
import Field from '../components/Field.vue'
import StatusBadge, { type StatusType } from '../components/StatusBadge.vue'
import UptimeMonitorDialog from '../components/UptimeMonitorDialog.vue'
import UptimeWindowDialog from '../components/UptimeWindowDialog.vue'
import UptimeDetailDrawer from '../components/UptimeDetailDrawer.vue'
import EmptyState from '../components/EmptyState.vue'
import { useGroupedList } from '../composables/useGroupSort'
import { useCompactView } from '../composables/useCompactView'
import { useFormLayout } from '../composables/useIsMobile'
import { usePolling } from '../composables/usePolling'
import { formatInZone } from '../timeline'
import {
  barCells,
  defaultMonitor,
  defaultSettings,
  defaultWindow,
  formatBytes,
  formatMs,
  formatPercent,
  timelineLink,
  type CheckResult,
  type Incident,
  type MaintWindow,
  type Monitor,
  type MonitorState,
  type MonitorView,
  type UptimeSettings,
  type UptimeStatus,
  type WindowView,
} from '../uptime'

const { t, locale } = useI18n()
const { isMobile, labelPosition } = useFormLayout()
// 通知中心模块来自会话信息，用 computed 保证加载后同步更新
const notifyEnabled = computed(() => moduleEnabled('notify'))

const settings = ref<UptimeSettings | null>(null)
const status = ref<UptimeStatus | null>(null)
const monitors = ref<MonitorView[]>([])
const windows = ref<WindowView[]>([])
const incidents = ref<Incident[]>([])
const loadError = ref('')
const refreshing = ref(false)
const compact = useCompactView('uptime.monitors')
const checking = ref(new Set<string>())

const gl = useGroupedList<MonitorView>({
  storageKey: 'uptime.monitors.groups',
  items: () => monitors.value,
  base: '/api/uptime/monitors',
  reload: loadMonitors,
  matches: (m, q) => [m.name, m.group ?? '', m.target, m.remark].join('\n').toLowerCase().includes(q),
})

const zoneLabel = computed(() => {
  const s = status.value
  if (!s) {
    return ''
  }
  return s.offset ? `${s.timezone} (UTC${s.offset})` : s.timezone
})

// fmt 按实例时区显示时间
function fmt(iso: string | null | undefined): string {
  return iso ? formatInZone(iso, status.value?.timezone ?? '', status.value?.offset ?? '', locale.value) : '-'
}

function typeLabel(type: string): string {
  return type === 'http' ? 'HTTP(S)' : type === 'tcp' ? 'TCP' : 'ICMP'
}

function badgeType(s: MonitorState): StatusType {
  switch (s) {
    case 'up':
      return 'ok'
    case 'down':
      return 'error'
    case 'paused':
      return 'warn'
    case 'disabled':
      return 'off'
    default:
      return 'pending'
  }
}

// 状态文案使用静态键，便于 check-i18n 识别
function stateText(s: MonitorState): string {
  switch (s) {
    case 'up':
      return t('uptime.state.up')
    case 'down':
      return t('uptime.state.down')
    case 'paused':
      return t('uptime.state.paused')
    case 'disabled':
      return t('uptime.state.disabled')
    default:
      return t('uptime.state.pending')
  }
}

function kindLabel(k: string): string {
  return k === 'once' ? t('uptime.kindOnce') : k === 'daily' ? t('uptime.kindDaily') : t('uptime.kindWeekly')
}

function dayName(d: number): string {
  switch (d) {
    case 1:
      return t('uptime.day1')
    case 2:
      return t('uptime.day2')
    case 3:
      return t('uptime.day3')
    case 4:
      return t('uptime.day4')
    case 5:
      return t('uptime.day5')
    case 6:
      return t('uptime.day6')
    default:
      return t('uptime.day0')
  }
}

function windowText(w: WindowView): string {
  if (w.kind === 'once') {
    return t('uptime.windowRange', { from: fmt(w.start), to: fmt(w.end) })
  }
  if (w.kind === 'weekly') {
    const order = [1, 2, 3, 4, 5, 6, 0]
    const days = order.filter((d) => w.days.includes(d)).map(dayName).join(t('uptime.separator'))
    return t('uptime.windowWeekly', { days, start: w.start, minutes: w.duration })
  }
  return t('uptime.windowDaily', { start: w.start, minutes: w.duration })
}

function windowScope(w: WindowView): string {
  if (!w.monitors?.length) {
    return t('uptime.windowAll')
  }
  const names = w.monitors.map((k) => monitors.value.find((m) => m.key === k)?.name ?? k)
  return names.join(t('uptime.separator'))
}

async function loadSettings() {
  try {
    settings.value = await api.get<UptimeSettings>('/api/uptime/settings')
  } catch {
    // 设置读取失败时不显示关闭提示，其余列表各自显示错误
  }
}

async function loadStatus() {
  try {
    status.value = await api.get<UptimeStatus>('/api/uptime/status')
  } catch {
    // 状态条读取失败时保留上次数据
  }
}

async function loadMonitors() {
  try {
    monitors.value = (await api.get<MonitorView[]>('/api/uptime/monitors')) ?? []
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  }
}

async function loadWindows() {
  try {
    windows.value = (await api.get<WindowView[]>('/api/uptime/windows')) ?? []
  } catch {
    // 维护窗口读取失败时保留上次数据
  }
}

async function loadIncidents() {
  try {
    incidents.value = (await api.get<Incident[]>('/api/uptime/incidents?limit=50')) ?? []
  } catch {
    // 事件记录读取失败时保留上次数据
  }
}

async function refresh() {
  refreshing.value = true
  try {
    await Promise.all([loadSettings(), loadStatus(), loadMonitors(), loadWindows(), loadIncidents()])
  } finally {
    refreshing.value = false
  }
}

// 状态与事件定时刷新；编辑对话框打开时同样刷新，不影响表单（表单使用独立副本）
const polling = usePolling(() => Promise.all([loadStatus(), loadMonitors(), loadWindows(), loadIncidents()]), 15000)

// ---- 监控项 ----
const monitorVisible = ref(false)
const editingMonitor = ref<Monitor>(defaultMonitor())

function openMonitor(m?: MonitorView) {
  if (m) {
    const { status: _status, ...rest } = m
    void _status
    editingMonitor.value = { ...rest }
  } else {
    editingMonitor.value = defaultMonitor()
  }
  monitorVisible.value = true
}

async function toggleMonitor(m: MonitorView, enable: boolean) {
  try {
    await api.put(`/api/uptime/monitors/${m.key}/enable`, { enable })
    await Promise.all([loadMonitors(), loadStatus()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeMonitor(m: MonitorView) {
  try {
    await api.del(`/api/uptime/monitors/${m.key}`)
    await Promise.all([loadMonitors(), loadStatus(), loadWindows()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function checkNow(m: MonitorView) {
  checking.value = new Set(checking.value).add(m.key)
  try {
    const r = await api.post<CheckResult>(`/api/uptime/monitors/${m.key}/check`)
    if (r.ok) {
      ElMessage.success(t('uptime.testOk', { ms: formatMs(r.ms) }))
    } else {
      ElMessage.warning(r.err ? `${t('uptime.testFail')}: ${r.err}` : t('uptime.testFail'))
    }
    await Promise.all([loadMonitors(), loadStatus(), loadIncidents()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    const next = new Set(checking.value)
    next.delete(m.key)
    checking.value = next
  }
}

// ---- 详情 ----
const detailVisible = ref(false)
const detailKey = ref('')
// 详情抽屉跟随列表刷新后的最新状态
const detailMonitor = computed(() => monitors.value.find((m) => m.key === detailKey.value) ?? null)

function openDetail(m: MonitorView) {
  detailKey.value = m.key
  detailVisible.value = true
}

// ---- 维护窗口 ----
const windowVisible = ref(false)
const editingWindow = ref<MaintWindow>(defaultWindow())

function openWindow(w?: WindowView) {
  if (w) {
    const { active: _a, nextStart: _n, ...rest } = w
    void _a
    void _n
    editingWindow.value = { ...rest }
  } else {
    editingWindow.value = defaultWindow()
  }
  windowVisible.value = true
}

async function toggleWindow(w: WindowView, enable: boolean) {
  try {
    await api.put(`/api/uptime/windows/${w.key}/enable`, { enable })
    await Promise.all([loadWindows(), loadStatus()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeWindow(w: WindowView) {
  try {
    await api.del(`/api/uptime/windows/${w.key}`)
    await Promise.all([loadWindows(), loadStatus()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// ---- 设置 ----
const settingsVisible = ref(false)
const settingsForm = ref<UptimeSettings>(defaultSettings())
const savingSettings = ref(false)
const enabling = ref(false)

function openSettings() {
  settingsForm.value = { ...defaultSettings(), ...(settings.value ?? {}) }
  settingsVisible.value = true
}

async function putSettings(body: UptimeSettings) {
  await api.put('/api/uptime/settings', body)
  await Promise.all([loadSettings(), loadStatus(), loadMonitors()])
}

async function saveSettings() {
  savingSettings.value = true
  try {
    await putSettings(settingsForm.value)
    settingsVisible.value = false
    ElMessage.success(t('common.saved'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    savingSettings.value = false
  }
}

async function turnOn() {
  enabling.value = true
  try {
    await putSettings({ ...defaultSettings(), ...(settings.value ?? {}), enable: true })
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    enabling.value = false
  }
}

onMounted(async () => {
  await refresh()
  polling.start()
})
</script>

<style scoped>
.banner {
  margin-bottom: var(--g-space-5);
}
.banner-body {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3) var(--g-space-5);
}
.summary {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  margin-bottom: var(--g-space-3);
}
.sum {
  display: flex;
  align-items: baseline;
  gap: var(--g-space-3);
  padding: var(--g-space-3) var(--g-space-5);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
  background: var(--el-bg-color);
  font-size: var(--g-fs-md);
}
.sum b {
  font-size: var(--g-fs-xl);
  font-variant-numeric: tabular-nums;
}
.sum .k {
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
.sum.ok b {
  color: var(--g-text-success, var(--el-color-success));
}
.sum.bad b {
  color: var(--g-text-danger, var(--el-color-danger));
}
.sum.wide {
  align-items: center;
  flex: 1 1 100%;
  color: var(--el-text-color-regular);
}
.section-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-3);
}
.section-tools {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
}
.section {
  margin: var(--g-space-7) 0 var(--g-space-4);
  font-size: var(--g-fs-base);
  font-weight: 600;
}
.target {
  /* 与类型标签留出间距；长地址单行截断，完整地址见悬停提示 */
  display: inline-block;
  min-width: 0;
  max-width: calc(100% - 80px);
  margin-left: var(--g-space-2);
  overflow: hidden;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  white-space: nowrap;
  text-overflow: ellipsis;
  vertical-align: middle;
}
/* 最近 60 次采样的状态条 */
.bar {
  display: flex;
  gap: 1px;
  grid-column: 1 / -1;
  height: 22px;
}
.bar i {
  flex: 1 1 0;
  min-width: 1px;
  border-radius: 1px;
  background: var(--el-fill-color);
}
.bar i.ok {
  background: var(--el-color-success);
}
.bar i.fail {
  background: var(--el-color-danger);
}
.bar i.maint {
  background: var(--el-text-color-placeholder);
}
.err {
  word-break: break-all;
}
.tl-link {
  display: inline-flex;
  margin-left: var(--g-space-5);
}
.win-help {
  margin: 0 0 var(--g-space-4);
}
.incidents {
  list-style: none;
  margin: 0;
  padding: var(--g-space-1) var(--g-space-6);
}
.incidents li {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-1) var(--g-space-4);
  padding: var(--g-space-3) 0;
  border-bottom: 1px solid var(--g-border);
  font-size: var(--g-fs-md);
}
.incidents li:last-child {
  border-bottom: none;
}
.inc-reason {
  flex: 1 1 100%;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  word-break: break-all;
}
.unit {
  margin-left: var(--g-space-3);
}
@media (max-width: 767.98px) {
  .sum {
    flex: 1 1 calc(50% - 8px);
  }
  .incidents {
    padding: var(--g-space-0) var(--g-space-5);
  }
}
</style>

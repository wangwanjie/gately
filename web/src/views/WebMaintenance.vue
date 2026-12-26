<template>
  <!-- 维护计划：在设定时段内，匹配的站点连不上后端时显示维护页，不记错误、不发故障通知 -->
  <div>
    <PageHeader :title="t('maintenance.title')" doc="modules/web#maintenance" :desc="t('maintenance.desc')" :icon="Construction">
      <el-button :icon="RefreshCw" :loading="loading" @click="load">{{ t('common.refresh') }}</el-button>
      <el-button v-if="!isReadonly" type="primary" :icon="Plus" data-test="maintenance-add" @click="open()">{{ t('maintenance.add') }}</el-button>
    </PageHeader>

    <LoadError v-if="loadError && plans.length" bar :error="loadError" @retry="load" />
    <div v-if="loadError && !plans.length" class="g-card"><LoadError :error="loadError" @retry="load" /></div>
    <ListSkeleton v-else-if="!loaded" grid :rows="2" />
    <div v-else-if="!plans.length" class="g-card">
      <EmptyState :icon="Construction" :title="t('maintenance.empty')" :description="t('maintenance.emptyHelp')">
        <template v-if="!isReadonly" #actions>
          <el-button type="primary" :icon="Plus" @click="open()">{{ t('maintenance.add') }}</el-button>
        </template>
      </EmptyState>
    </div>
    <div v-else class="card-grid">
      <EntityCard v-for="p in plans" :key="p.key" :off="!p.enable" data-test="maintenance-card">
        <template #lead>
          <el-switch v-if="!isReadonly" :model-value="p.enable" :aria-label="t('common.toggleItem', { name: p.name })" @change="(v: string | number | boolean) => toggle(p, Boolean(v))" />
        </template>
        <template #title>{{ p.name }}</template>
        <template #sub>
          <el-tag size="small" effect="plain">{{ kindLabel(p.kind) }}</el-tag>
        </template>
        <template #status>
          <StatusBadge v-if="p.active" type="warn" :text="t('maintenance.active')" />
          <StatusBadge v-else-if="!p.enable" type="off" :text="t('common.disabled')" />
          <StatusBadge v-else-if="!p.nextStart" type="off" :text="t('maintenance.ended')" />
          <StatusBadge v-else type="pending" :text="t('maintenance.waiting')" />
        </template>
        <Field :label="t('uptime.windowWhen')" wide>{{ scheduleText(planBody(p), (iso) => fmt(iso, zoneOf(p))) }}</Field>
        <Field v-if="p.active && p.until" :label="t('maintenance.until')" wide>{{ fmt(p.until, isoOffset(p.until)) }}</Field>
        <Field v-else-if="p.nextStart && p.kind !== 'once'" :label="t('uptime.windowNext')" wide>{{ fmt(p.nextStart, isoOffset(p.nextStart)) }}</Field>
        <Field v-if="p.backends.length" :label="t('maintenance.backends')" wide><span class="mono">{{ p.backends.join(', ') }}</span></Field>
        <Field :label="t('maintenance.matched')" wide>
          <span v-if="p.matched.length">{{ p.matched.map((s) => labelOf(s.label)).join(t('uptime.separator')) }}</span>
          <span v-else class="meta">{{ t('maintenance.matchedNone') }}</span>
        </Field>
        <Field :label="t('maintenance.mode')" wide>{{ p.force ? t('maintenance.modeForce') : t('maintenance.modeDown') }}</Field>
        <Field v-if="p.remark" :label="t('common.remark')" wide>{{ p.remark }}</Field>
        <template v-if="!isReadonly" #actions>
          <el-button text size="small" :icon="Pencil" @click="open(p)">{{ t('common.edit') }}</el-button>
          <el-popconfirm :title="t('maintenance.confirmDelete')" @confirm="remove(p)">
            <template #reference>
              <el-button text size="small" type="danger" :icon="Trash2">{{ t('common.delete') }}</el-button>
            </template>
          </el-popconfirm>
        </template>
      </EntityCard>
    </div>

    <MaintenanceDialog v-model="dialogVisible" :plan="editing" :sites="sites" :zone-label="zone" @saved="load" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, shallowRef } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { Construction, Pencil, Plus, RefreshCw, Trash2 } from 'lucide-vue-next'
import { api, errorText, type Status } from '../api'
import { isReadonly } from '../nav'
import PageHeader from '../components/PageHeader.vue'
import EntityCard from '../components/EntityCard.vue'
import EmptyState from '../components/EmptyState.vue'
import Field from '../components/Field.vue'
import ListSkeleton from '../components/ListSkeleton.vue'
import LoadError from '../components/LoadError.vue'
import StatusBadge from '../components/StatusBadge.vue'
import MaintenanceDialog from '../components/MaintenanceDialog.vue'
import { usePolling } from '../composables/usePolling'
import { useSchedule } from '../composables/useSchedule'
import { isoOffset } from '../maintSchedule'
import { defaultPlan, planBody, siteOptions, type MaintenancePlan, type MaintenanceView } from '../maintenance'
import { formatInZone } from '../timeline'
import type { ListenerView } from '../webSite'

const { t, locale } = useI18n()
const { kindLabel, scheduleText } = useSchedule()
const plans = ref<MaintenanceView[]>([])
const listeners = shallowRef<ListenerView[]>([])
const zone = ref('')
const loading = ref(false)
const loaded = ref(false)
const loadError = ref('')
const dialogVisible = ref(false)
const editing = ref<MaintenancePlan>(defaultPlan())

const sites = computed(() => siteOptions(listeners.value, t('web.defaultSite')))

// fmt 按实例时区显示时间，偏移取自接口返回的时间
function fmt(iso: string, offset: string): string {
  return formatInZone(iso, '', offset, locale.value, { dateStyle: 'medium', timeStyle: 'short' })
}

// zoneOf 返回实例时区的偏移；计划已结束时接口没有带偏移的时间，改用浏览器当前时区
function zoneOf(p: MaintenanceView): string {
  const known = isoOffset(p.until ?? p.nextStart)
  if (known) {
    return known
  }
  const min = -new Date(p.start).getTimezoneOffset()
  const pad = (n: number) => String(Math.floor(n)).padStart(2, '0')
  return `${min < 0 ? '-' : '+'}${pad(Math.abs(min) / 60)}:${pad(Math.abs(min) % 60)}`
}

// labelOf 把接口中代表默认站点的标记换成界面语言的名称
function labelOf(label: string): string {
  return label.replace(/@default$/, t('web.defaultSite'))
}

async function loadPlans() {
  try {
    plans.value = await api.get<MaintenanceView[]>('/api/webservice/maintenance')
    loadError.value = ''
    loaded.value = true
  } catch (e) {
    loadError.value = errorText(e)
  }
}

async function load() {
  loading.value = true
  try {
    await Promise.all([
      loadPlans(),
      api.get<ListenerView[]>('/api/webservice/listeners').then((v) => { listeners.value = v }).catch(() => undefined),
      api.get<Status>('/api/status').then((v) => { zone.value = v.timeZone }).catch(() => undefined),
    ])
  } finally {
    loading.value = false
  }
}

function open(p?: MaintenanceView) {
  editing.value = p ? planBody(p) : defaultPlan()
  dialogVisible.value = true
}

async function toggle(p: MaintenanceView, enable: boolean) {
  try {
    await api.put(`/api/webservice/maintenance/${p.key}/enable`, { enable })
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
  await loadPlans()
}

async function remove(p: MaintenanceView) {
  try {
    await api.del(`/api/webservice/maintenance/${p.key}`)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
  await loadPlans()
}

// 维护的开始与结束由时间决定，定时刷新状态
const polling = usePolling(loadPlans, 30_000)
onMounted(async () => {
  await load()
  polling.start()
})
</script>

<template>
  <div>
    <div class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><Server :size="16" />{{ t('docker.system.infoTitle') }}</div>
      </div>
      <div v-if="info" class="grid">
        <Field :label="t('docker.system.version')">{{ info.version }}</Field>
        <Field :label="t('docker.system.apiVersion')">{{ info.apiVersion }}</Field>
        <Field :label="t('docker.system.osArch')">{{ info.os }} / {{ info.arch }}</Field>
        <Field :label="t('docker.system.kernel')" mono>{{ info.kernel }}</Field>
        <Field :label="t('docker.system.hostname')">{{ info.name }}</Field>
        <Field :label="t('docker.system.cpuMem')">{{ t('docker.system.cpuMemValue', { cpus: info.cpus, mem: formatBytes(info.memTotal) }) }}</Field>
        <Field :label="t('docker.system.storageDriver')">{{ info.storageDriver }}</Field>
        <Field :label="t('docker.system.dataDir')" mono>{{ info.rootDir }}</Field>
        <Field :label="t('docker.system.containers')">{{ t('docker.system.containersSummary', { total: info.containers.total, running: info.containers.running, paused: info.containers.paused, stopped: info.containers.stopped }) }}</Field>
        <Field :label="t('docker.system.images')">{{ info.images }}</Field>
        <Field label="Compose CLI">{{ info.composeCli ? info.composeCliVersion || t('docker.system.composeAvailable') : t('docker.system.composeMissing') }}</Field>
      </div>
      <EmptyState v-else-if="!loading" :description="t('docker.system.infoFailed')" size="sm" />
    </div>

    <div class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><HardDrive :size="16" />{{ t('docker.system.diskTitle') }}</div>
      </div>
      <div v-if="disk && summary" class="g-card-body space">
        <div v-if="level !== undefined" class="watermark">
          <div class="w-head">
            <span>{{ t('docker.system.watermark', { path: disk.disk?.path }) }}</span>
            <span class="muted">{{ t('docker.system.watermarkValue', { used: formatSI(disk.disk?.used || 0), total: formatSI(disk.disk?.total || 0), percent: Math.round(level) }) }}</span>
          </div>
          <el-progress :percentage="Math.round(level)" :show-text="false" :stroke-width="8" :status="level >= 90 ? 'exception' : level >= 75 ? 'warning' : undefined" />
        </div>
        <div class="headline">
          <div>
            <div class="h-label muted">{{ t('docker.system.safeReclaimable') }}</div>
            <div class="h-num">{{ formatSI(summary.safeReclaimable) }}</div>
          </div>
          <div class="h-total muted">{{ t('docker.system.dockerTotal', { size: formatSI(summary.total) }) }}</div>
        </div>
        <div class="stack" role="img" :aria-label="t('docker.system.composition')">
          <span v-for="r in summary.rows" :key="r.key" class="seg" :class="r.key" :style="{ width: r.share + '%' }" :title="`${rowName(r.key)} ${formatSI(r.item.size)}`" />
        </div>
        <div class="legend">
          <span v-for="r in summary.rows" :key="r.key"><i class="dot" :class="r.key" />{{ rowName(r.key) }} {{ Math.round(r.share) }}%</span>
        </div>
        <div class="rows">
          <div class="row row-head muted">
            <span>{{ t('docker.system.colType') }}</span>
            <span class="num">{{ t('docker.system.colSize') }}</span>
            <span class="num">{{ t('docker.system.colReclaimPct') }}</span>
            <span class="num">{{ t('docker.system.colReclaimable') }}</span>
          </div>
          <div v-for="r in summary.rows" :key="r.key" class="row" :data-row="r.key">
            <span class="name">
              <i class="dot" :class="r.key" />{{ rowName(r.key) }}
              <span class="muted">{{ t('docker.system.items', { count: r.item.count }) }}</span>
              <el-tag v-if="r.needConfirm" size="small" type="warning" effect="plain">{{ t('docker.system.needConfirm') }}</el-tag>
            </span>
            <span class="num">{{ formatSI(r.item.size) }}</span>
            <span class="num">{{ Math.round(r.reclaimPct) }}%</span>
            <span class="num">
              {{ formatSI(r.item.reclaimable) }}
              <el-button v-if="!readonly && r.needConfirm && r.item.reclaimable > 0" class="vol-btn" size="small" link type="warning" @click="volumesVisible = true">{{ t('docker.system.reviewVolumes') }}</el-button>
            </span>
          </div>
        </div>
        <div class="muted foot">{{ t('docker.system.unitNote') }}</div>
      </div>
      <div class="g-card-body prune">
        <div class="p-title">{{ t('docker.system.prune') }}</div>
        <div class="p-btns">
          <el-button v-for="p in readonly ? [] : prunes" :key="p.key" :icon="Eraser" :loading="pruning === p.key" @click="prune(p)">{{ p.label }}</el-button>
        </div>
      </div>
    </div>

    <UnusedVolumesDialog v-model="volumesVisible" :volumes="disk?.unusedVolumes || []" @deleted="load" />
    <SettingsPanel @saved="onSaved" />
    <TaskHistory ref="history" />
    <LogCard url="/api/docker/logs" :title="t('docker.system.logTitle')" clearable />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Eraser, HardDrive, Server } from 'lucide-vue-next'
import { api } from '../../api'
import Field from '../../components/Field.vue'
import LogCard from '../../components/LogCard.vue'
import SettingsPanel from './SettingsPanel.vue'
import UnusedVolumesDialog from './UnusedVolumesDialog.vue'
import TaskHistory from './TaskHistory.vue'
import { diskLevel, formatSI, summarize } from './diskUsage'
import type { DiskKey } from './diskUsage'
import { formatBytes } from './format'
import { dockerInfo, reportError } from './state'
import { isReadonly as readonly } from '../../nav'
import type { DiskUsage } from './types'
import EmptyState from '../../components/EmptyState.vue'

const { t } = useI18n()

const emit = defineEmits<{ saved: [] }>()
const info = dockerInfo
const disk = ref<DiskUsage>()
const loading = ref(false)
const pruning = ref('')
const history = ref<InstanceType<typeof TaskHistory>>()

interface PruneDef {
  key: string
  label: string
  target: string
  all?: boolean
  tip: string
}

// 文案随界面语言变化，所以用 computed 在使用处翻译
const prunes = computed<PruneDef[]>(() => [
  { key: 'containers', label: t('docker.system.pruneContainers'), target: 'containers', tip: t('docker.system.pruneContainersTip') },
  { key: 'dangling', label: t('docker.system.pruneDangling'), target: 'images', tip: t('docker.system.pruneDanglingTip') },
  { key: 'allImages', label: t('docker.system.pruneAllImages'), target: 'images', all: true, tip: t('docker.system.pruneAllImagesTip') },
  { key: 'networks', label: t('docker.system.pruneNetworks'), target: 'networks', tip: t('docker.system.pruneNetworksTip') },
  { key: 'buildCache', label: t('docker.system.pruneBuildCache'), target: 'buildcache', tip: t('docker.system.pruneBuildCacheTip') },
])

const summary = computed(() => (disk.value ? summarize(disk.value) : undefined))
const level = computed(() => (disk.value ? diskLevel(disk.value) : undefined))
const volumesVisible = ref(false)

function rowName(key: DiskKey): string {
  return key === 'images' ? t('docker.system.images') : key === 'containers' ? t('docker.system.containers') : key === 'volumes' ? t('docker.system.volumes') : t('docker.system.buildCache')
}

async function load() {
  loading.value = true
  try {
    dockerInfo.value = await api.get('/api/docker/info')
    reportError('', 'engine')
  } catch (e) {
    // 引擎信息读不到即引擎失联，由页面顶部的提示区说明
    reportError((e as Error).message, 'engine')
    loading.value = false
    return
  }
  try {
    disk.value = await api.get<DiskUsage>('/api/docker/disk-usage')
    reportError('', 'system')
  } catch (e) {
    reportError((e as Error).message, 'system')
  } finally {
    loading.value = false
  }
}

async function prune(p: PruneDef) {
  try {
    // 这些都是引擎级的全局清理，不限于当前页面看到的对象
    await ElMessageBox.confirm(`${t('dockerUx.cleanup.globalScope')} ${t('docker.system.confirmContinue', { tip: p.tip })}`, p.label, { type: 'warning' })
  } catch {
    return
  }
  pruning.value = p.key
  try {
    const r = await api.post<{ deleted: number; spaceReclaimed: number }>('/api/docker/prune', { target: p.target, all: p.all })
    ElMessage.success(t('docker.system.pruned', { count: r.deleted, size: formatBytes(r.spaceReclaimed) }))
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    pruning.value = ''
  }
}

function onSaved() {
  load()
  emit('saved')
}

defineExpose({ reload: () => Promise.all([load(), history.value?.reload()]) })
onMounted(load)
</script>

<style scoped>
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: var(--g-space-5) var(--g-space-7);
  padding: 14px var(--g-space-6);
}
.space {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-5);
}
.w-head,
.headline {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: var(--g-space-5);
  flex-wrap: wrap;
  font-size: var(--g-fs-md);
}
.h-num {
  font-size: var(--g-fs-2xl);
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.h-label,
.h-total,
.foot {
  font-size: var(--g-fs-sm);
}
.stack {
  display: flex;
  height: 10px;
  border-radius: 5px;
  overflow: hidden;
  background: var(--g-border);
}
.seg {
  height: 100%;
  min-width: 0;
}
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-1) var(--g-space-6);
  font-size: var(--g-fs-sm);
}
.dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  margin-right: var(--g-space-2);
}
.images {
  background: var(--el-color-primary);
}
.containers {
  background: var(--el-color-success);
}
.volumes {
  background: var(--el-color-warning);
}
.buildCache {
  background: var(--el-color-info);
}
.rows {
  display: flex;
  flex-direction: column;
}
.row {
  display: grid;
  grid-template-columns: minmax(0, 1.6fr) repeat(3, minmax(0, 1fr));
  gap: var(--g-space-3);
  align-items: center;
  padding: var(--g-space-3) 0;
  border-top: 1px solid var(--g-border);
  font-size: var(--g-fs-md);
}
.row-head {
  border-top: 0;
  font-size: var(--g-fs-sm);
}
.name {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-1) var(--g-space-3);
  min-width: 0;
}
.name .dot {
  margin-right: 0;
}
.num {
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.vol-btn {
  margin-left: var(--g-space-2);
}
.prune {
  border-top: 1px solid var(--g-border);
}
.p-title {
  font-size: var(--g-fs-md);
  font-weight: 600;
  margin-bottom: var(--g-space-3);
}
.p-btns {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.p-btns .el-button + .el-button {
  margin-left: 0;
}
@media (max-width: 767.98px) {
  .grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    padding: var(--g-space-5);
    gap: var(--g-space-4) var(--g-space-5);
  }
  .row {
    grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr) minmax(0, 1.2fr);
  }
  .row > :nth-child(3) {
    display: none;
  }
  .h-num {
    font-size: 22px;
  }
  /* 窄屏下「逐个确认」放到数值下一行并允许换行，俄文等长文案不会伸出卡片 */
  .row .vol-btn {
    display: flex;
    margin: var(--g-space-0) 0 0 auto;
    max-width: 100%;
    white-space: normal;
    text-align: right;
    height: auto;
  }
  .row .vol-btn :deep(span) {
    white-space: normal;
  }
  .p-btns .el-button {
    flex: 1 1 100%;
    min-height: 40px;
  }
}
</style>

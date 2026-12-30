<template>
  <!-- 日志存储状态：是否落盘、日志目录与分区剩余空间、每个模块的内存条数、文件大小、最早与最新记录、实际生效级别、
       临时调试与写盘失败；按需加载（打开时读取一次，可刷新） -->
  <div class="storage" data-test="log-storage">
    <div v-if="loading && !v" class="state">{{ t('logx.empty.loading') }}</div>
    <div v-else-if="error" class="state err">{{ error }} <el-button size="small" link type="primary" @click="load">{{ t('common.retry') }}</el-button></div>
    <template v-else-if="v">
      <el-alert v-if="!v.persist" type="warning" :closable="false" show-icon :title="t('logx.storage.memoryOnly')" class="tip" />
      <el-alert v-if="v.lowDisk" type="error" :closable="false" show-icon :title="t('logx.storage.lowDisk', { free: size(v.disk?.free ?? 0) })" class="tip" data-test="log-storage-lowdisk" />
      <el-alert v-for="m in failing" :key="m.module" type="error" :closable="false" show-icon :title="t('logx.storage.writeError', { module: label(m.module), error: m.writeError, time: fmt(m.writeErrorAt) })" class="tip" />
      <div class="summary">
        <span>{{ t('logx.storage.dir') }}：<span class="mono">{{ v.dir }}</span></span>
        <span v-if="v.disk">{{ t('logx.storage.disk', { free: size(v.disk.free), total: size(v.disk.total) }) }}</span>
        <span>{{ t('logx.storage.total', { size: size(v.totalBytes) }) }}</span>
        <span>{{ t('logx.storage.policy', { lines: v.logLines || '-', file: v.fileMB, days: v.accessDays, access: size(v.accessBytes) }) }}</span>
        <el-button size="small" link type="primary" :loading="loading" @click="load">{{ t('common.refresh') }}</el-button>
      </div>
      <!-- syslog 转发状态：失败原因保留到下次失败，按时间与最近一次发送对照 -->
      <div v-if="v.syslog?.enabled" class="summary" data-test="log-syslog">
        <span>{{ t('logx.syslog.status') }}：<span class="mono">{{ v.syslog.server }}</span> ({{ v.syslog.protocol.toUpperCase() }})</span>
        <span>{{ t('logx.syslog.counts', { sent: v.syslog.sent, pending: v.syslog.pending, dropped: v.syslog.dropped }) }}</span>
        <span v-if="v.syslog.lastAt">{{ t('logx.syslog.lastAt', { time: fmt(v.syslog.lastAt) }) }}</span>
        <span v-if="v.syslog.error" class="err">{{ t('logx.syslog.lastError', { time: fmt(v.syslog.errorAt), error: v.syslog.error }) }}</span>
      </div>
      <div class="rows">
        <div v-for="m in v.modules" :key="m.module" class="row">
          <div class="r-head">
            <b>{{ label(m.module) }}</b>
            <el-tag size="small" :type="m.minLevel === 'debug' ? 'warning' : 'info'" effect="plain">{{ t(`logx.level.${m.minLevel}`) }}</el-tag>
            <el-tag v-if="m.debugUntil" size="small" type="warning">{{ t('logx.storage.debugUntil', { time: fmt(m.debugUntil) }) }}</el-tag>
            <el-tag v-if="m.writeError" size="small" type="danger">{{ t('logx.storage.writeFailed') }}</el-tag>
            <span class="size">{{ m.persisting ? size(m.totalBytes) : t('logx.storage.notPersisted') }}</span>
          </div>
          <div class="r-meta">
            <span>{{ t('logx.storage.memory', { n: m.memCount, cap: m.memCap }) }}</span>
            <span v-if="m.oldest">{{ t('logx.storage.range', { from: fmt(m.oldest), to: fmt(m.newest) }) }}</span>
            <span v-else>{{ t('logx.storage.noRecords') }}</span>
            <span v-if="m.files.length">{{ t('logx.storage.files', { n: m.files.length }) }}{{ m.archive ? ' · ' + t('logx.storage.archived', { days: m.keepDays }) : '' }}</span>
          </div>
        </div>
      </div>
      <!-- 查不到日志时的几种原因，避免把「未采集」「已过期」误认为「没有发生」 -->
      <div class="why">
        <div class="why-title">{{ t('logx.storage.whyTitle') }}</div>
        <ul>
          <li>{{ t('logx.storage.why.notCollected') }}</li>
          <li>{{ t('logx.storage.why.expired') }}</li>
          <li>{{ t('logx.storage.why.filtered') }}</li>
          <li>{{ t('logx.storage.why.failed') }}</li>
        </ul>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '../api'
import { navByModule } from '../nav'
import { formatTime } from '../logRows'

interface ModuleStorage {
  module: string
  persisting: boolean
  archive: boolean
  keepDays?: number
  files: { name: string; size: number; kind: string }[]
  totalBytes: number
  memCount: number
  memCap: number
  minLevel: string
  oldest?: string
  newest?: string
  writeError?: string
  writeErrorAt?: string
  debugUntil?: string
}
interface StorageView {
  persist: boolean
  dir: string
  level: string
  logLines: number
  fileMB: number
  accessDays: number
  accessBytes: number
  disk?: { total: number; free: number }
  lowDisk: boolean
  modules: ModuleStorage[]
  totalBytes: number
  syslog?: { enabled: boolean; server: string; protocol: string; sent: number; pending: number; dropped: number; lastAt?: string; error?: string; errorAt?: string }
}

const { t } = useI18n()
const v = ref<StorageView | null>(null)
const loading = ref(false)
const error = ref('')
const failing = computed(() => v.value?.modules.filter((m) => m.writeError) ?? [])

async function load() {
  loading.value = true
  error.value = ''
  try {
    v.value = await api.get<StorageView>('/api/logs/storage')
  } catch (e) {
    error.value = errorText(e)
  } finally {
    loading.value = false
  }
}

function label(id: string): string {
  if (id === 'system') {
    return t('logs.system')
  }
  const n = navByModule(id)
  return n ? t(n.titleKey) : id
}
function fmt(iso?: string): string {
  return iso ? formatTime(iso, { date: true }) : '-'
}
function size(n: number): string {
  if (n >= 1 << 30) {
    return `${(n / (1 << 30)).toFixed(1)} GB`
  }
  if (n >= 1 << 20) {
    return `${(n / (1 << 20)).toFixed(1)} MB`
  }
  if (n >= 1024) {
    return `${(n / 1024).toFixed(1)} KB`
  }
  return `${n} B`
}

onMounted(load)
</script>

<style scoped>
.state {
  color: var(--el-text-color-secondary);
}
.err {
  color: var(--g-text-danger);
}
.tip {
  margin-bottom: var(--g-space-3);
}
.summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-1) var(--g-space-5);
  margin-bottom: var(--g-space-4);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  overflow-wrap: anywhere;
}
.rows {
  max-height: 46vh;
  overflow: auto;
}
.row {
  padding: var(--g-space-3) 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
}
.r-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2);
}
.size {
  margin-left: auto;
  font-variant-numeric: tabular-nums;
}
.r-meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-1) var(--g-space-4);
  margin-top: var(--g-space-1);
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-xs);
}
.why {
  margin-top: var(--g-space-4);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.why-title {
  font-weight: 600;
}
.why ul {
  margin: var(--g-space-1) 0 0;
  padding-left: var(--g-space-6);
}
</style>

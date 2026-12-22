<template>
  <div>
    <PageHeader :title="t('history.title')" doc="guide/audit" :desc="t('history.desc')" :icon="History">
      <el-button :icon="RefreshCw" :loading="loading" @click="load">{{ t('common.refresh') }}</el-button>
    </PageHeader>

    <div class="g-card">
      <div class="g-card-head filters g-sticky-bar">
        <el-select v-model="current" :placeholder="t('history.pickConfig')" class="f-name" filterable>
          <el-option v-for="f in files" :key="f.name" :label="f.title ? `${f.title} (${f.name}.json)` : `${f.name}.json`" :value="f.name" />
        </el-select>
        <span class="g-card-desc">{{ t('history.keepHint') }}</span>
      </div>
      <div class="g-card-body table-body">
        <el-table v-loading="loading" :data="versions" :empty-text="t('history.empty')" :row-class-name="rowClass">
          <template v-if="loadError" #empty>
            <LoadError compact :error="loadError" @retry="load" />
          </template>
          <el-table-column :label="t('history.savedAt')" min-width="200">
            <template #default="{ row }">{{ new Date(row.time).toLocaleString() }}</template>
          </el-table-column>
          <el-table-column :label="t('history.size')" width="120">
            <template #default="{ row }">{{ formatSize(row.size) }}</template>
          </el-table-column>
          <!-- 操作列固定在右侧，手机上不用横向滑动就能看到「回滚」 -->
          <el-table-column :label="t('common.actions')" :width="isMobile ? 220 : 340" align="right" fixed="right">
            <template #default="{ row }">
              <!-- 这次保存前后各 5 分钟的运行日志：对照改配置前后的变化 -->
              <el-button text :icon="ScrollText" data-test="history-logs" @click="openLogsAround(row)">{{ t('logx.history.logs') }}</el-button>
              <el-button text :icon="FileDiff" @click="showDiff(row)">{{ t('history.diff') }}</el-button>
              <el-button text type="warning" :icon="Undo2" @click="restore(row)">{{ t('history.restore') }}</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </div>

    <el-dialog v-model="diffVisible" :title="t('history.diffTitle', { name: current })" width="min(900px, 94vw)">
      <div class="legend">
        <span class="lg-del">- {{ t('history.legendOld') }}</span>
        <span class="lg-add">+ {{ t('history.legendNew') }}</span>
      </div>
      <div v-loading="diffLoading" class="diff mono">
        <div v-if="!diffLoading && diffLines.length === 0" class="muted">{{ t('history.noDiff') }}</div>
        <div v-for="(l, i) in diffLines" :key="i" class="line" :class="'op-' + (l.op === '+' ? 'add' : l.op === '-' ? 'del' : l.op === '@' ? 'skip' : 'eq')">
          <template v-if="l.op === '@'">{{ t('history.skipped', { count: l.text }) }}</template>
          <template v-else>{{ l.op }} {{ l.text }}</template>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { FileDiff, History, RefreshCw, ScrollText, Undo2 } from 'lucide-vue-next'
import { ElMessage, ElMessageBox } from 'element-plus'
import PageHeader from '../components/PageHeader.vue'
import LoadError from '../components/LoadError.vue'
import { api, errorText } from '../api'
import { confirmHistoryChanges } from '../changePreview'
import { useRoute } from 'vue-router'
import { openObjectLogs } from '../objectLogs'
import { navByModule } from '../nav'
import { useIsMobile } from '../composables/useIsMobile'

interface Version {
  id: string
  time: string
  size: number
}
interface HistoryFile {
  name: string
  title?: string
  versions: Version[]
}
interface DiffLine {
  op: string
  text: string
}

const { t } = useI18n()
// 列表最近一次加载失败的原因，空为成功；接口出错时显示错误而不是空状态
const loadError = ref('')
const files = ref<HistoryFile[]>([])
const current = ref('')
const loading = ref(false)
const diffVisible = ref(false)
const diffLoading = ref(false)
const diffLines = ref<DiffLine[]>([])
const selected = ref<Version | null>(null)

const versions = computed(() => files.value.find((f) => f.name === current.value)?.versions ?? [])
const isMobile = useIsMobile()
const route = useRoute()
// 从故障时间线跳来时带着配置名与时间：选中该配置并突出离这个时间最近的版本
const focusAt = ref(Number(route.query.at) || 0)
const focusId = computed(() => {
  if (!focusAt.value || !versions.value.length) {
    return ''
  }
  let best = versions.value[0]
  for (const v of versions.value) {
    if (Math.abs(Date.parse(v.time) - focusAt.value) < Math.abs(Date.parse(best.time) - focusAt.value)) {
      best = v
    }
  }
  return best.id
})
function rowClass({ row }: { row: Version }): string {
  return row.id === focusId.value ? 'focus-row' : ''
}

// openLogsAround 打开该配置所属模块在这次保存前后各 5 分钟的运行日志（全局设置对应系统日志）
function openLogsAround(v: Version) {
  const at = Date.parse(v.time)
  const mod = current.value === 'settings' || !navByModule(current.value) ? '' : current.value
  openObjectLogs({
    module: mod,
    title: t('logx.history.logsTitle', { name: current.value, time: new Date(v.time).toLocaleString() }),
    scope: {},
    filters: { range: 'custom', custom: [new Date(at - 300e3), new Date(at + 300e3)] },
  })
}

function formatSize(n: number): string {
  return n >= 1024 ? `${(n / 1024).toFixed(1)} KB` : `${n} B`
}

async function load() {
  loading.value = true
  try {
    files.value = await api.get<HistoryFile[]>('/api/history')
    const wanted = typeof route.query.name === 'string' ? route.query.name : ''
    if (wanted && files.value.some((f) => f.name === wanted) && !current.value) {
      current.value = wanted
    }
    if (!files.value.some((f) => f.name === current.value)) {
      current.value = files.value[0]?.name ?? ''
    }
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  } finally {
    loading.value = false
  }
}

function url(v: Version, tail: string): string {
  return `/api/history/${encodeURIComponent(current.value)}/${encodeURIComponent(v.id)}/${tail}`
}

async function showDiff(v: Version) {
  selected.value = v
  diffVisible.value = true
  diffLoading.value = true
  diffLines.value = []
  try {
    diffLines.value = (await api.get<{ lines: DiffLine[] }>(url(v, 'diff'))).lines
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    diffLoading.value = false
  }
}

async function restore(v: Version) {
  const confirmText = t('history.restoreConfirm', { name: current.value, time: new Date(v.time).toLocaleString() })
  // 先显示回滚后将新增、修改、删除哪些对象；说明不可用时沿用原有确认
  const shown = await confirmHistoryChanges(url(v, 'changes'), confirmText, t('history.restore'))
  if (shown === false) {
    return
  }
  try {
    if (shown === null) {
      await ElMessageBox.confirm(confirmText, t('history.restoreTitle'), {
        type: 'warning',
        confirmButtonText: t('history.restore'),
        cancelButtonText: t('common.cancel'),
      })
    }
  } catch {
    return
  }
  try {
    await api.post(url(v, 'restore'))
    ElMessage.success(t('history.restored'))
    // 服务端回滚后会重启，稍后刷新列表
    setTimeout(load, 3000)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

watch(current, () => {
  diffVisible.value = false
})
onMounted(load)
</script>

<style scoped>
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-4);
  align-items: center;
}
.f-name {
  width: 300px;
  max-width: 100%;
}
.legend {
  display: flex;
  gap: var(--g-space-6);
  margin-bottom: var(--g-space-3);
  font-size: var(--g-fs-sm);
}
.lg-del {
  color: var(--el-color-danger);
}
.lg-add {
  color: var(--el-color-success);
}
.diff {
  max-height: 60vh;
  overflow: auto;
  font-size: var(--g-fs-sm);
  line-height: 1.6;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--g-radius-xs);
}
.line {
  padding: 0 var(--g-space-4);
  white-space: pre-wrap;
  word-break: break-all;
}
.op-add {
  background: var(--el-color-success-light-9);
  color: var(--el-color-success-dark-2);
}
.op-del {
  background: var(--el-color-danger-light-9);
  color: var(--el-color-danger-dark-2);
}
.op-skip {
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-light);
  text-align: center;
}
</style>

<style>
/* 从故障时间线跳来时突出对应的版本 */
.el-table .focus-row > td.el-table__cell {
  background: var(--el-color-warning-light-9);
}
</style>

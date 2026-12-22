<template>
  <!-- 导出：区分「当前显示的日志」「当前条件的全部历史（含落盘与归档，流式下载）」「已选的原始记录（可带上下文）」，
       格式 TXT / CSV / JSON Lines，可脱敏导出（与脱敏复制规则相同）；文件名含模块与时间 -->
  <el-dialog :model-value="modelValue" :title="t('logx.export.title')" width="520px" append-to-body :fullscreen="isMobile" data-test="log-export-dialog" @update:model-value="(v: boolean) => emit('update:modelValue', v)">
    <el-form label-position="top">
      <el-form-item :label="t('logx.export.scope')">
        <el-radio-group v-model="scope" class="col">
          <el-radio value="all" data-test="log-export-all">{{ t('logx.export.scopeAll') }}</el-radio>
          <el-radio value="view" :disabled="!viewEntries.length">{{ t('logx.export.scopeView', { n: viewEntries.length }) }}</el-radio>
          <el-radio value="selected" :disabled="!selectedCount">{{ t('logx.export.scopeSelected', { n: selectedCount }) }}</el-radio>
        </el-radio-group>
        <el-checkbox v-if="scope === 'selected'" v-model="withContext">{{ t('logx.export.withContext') }}</el-checkbox>
        <div class="form-help">{{ scopeHelp }}</div>
      </el-form-item>
      <el-form-item :label="t('logx.export.format')">
        <el-radio-group v-model="format">
          <el-radio-button value="txt">TXT</el-radio-button>
          <el-radio-button value="csv">CSV</el-radio-button>
          <el-radio-button value="jsonl">JSON Lines</el-radio-button>
        </el-radio-group>
      </el-form-item>
      <el-checkbox v-model="redacted" data-test="log-export-redacted">{{ t('logx.export.redacted') }}</el-checkbox>
      <div class="form-help">{{ t('logx.export.redactedTip') }}</div>
      <div class="file mono">{{ fileName }}</div>
    </el-form>
    <template #footer>
      <el-button @click="emit('update:modelValue', false)">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :icon="Download" :loading="busy" data-test="log-export-go" @click="go">{{ t('logx.export.download') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { Download } from 'lucide-vue-next'
import { api, ApiError, errorText, type LogEntry } from '../api'
import { useIsMobile } from '../composables/useIsMobile'
import { entriesCSV, entriesJSONL, entriesText, exportFileName } from '../logCopy'

// url 为日志接口；module 为模块 ID（文件名用）；moduleLabel 为模块名称；query 为当前视图的查询参数（以 & 开头，含查看边界）；
// viewEntries 为当前显示的日志；selectedCount 与 loadSelected 为选中的记录（可带上下文）
const props = defineProps<{
  modelValue: boolean
  url: string
  module: string
  moduleLabel: string
  query: string
  viewEntries: LogEntry[]
  selectedCount: number
  loadSelected: (context: boolean) => Promise<LogEntry[]>
}>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean] }>()
const { t, locale } = useI18n()
const isMobile = useIsMobile()

const scope = ref<'all' | 'view' | 'selected'>('all')
const format = ref<'txt' | 'csv' | 'jsonl'>('txt')
const redacted = ref(false)
const withContext = ref(false)
const busy = ref(false)
watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      scope.value = props.selectedCount ? 'selected' : 'all'
    }
  },
)
const scopeHelp = computed(() => t(`logx.export.help.${scope.value}`))
const fileName = computed(() => exportFileName(props.module || 'system', format.value, redacted.value))

// download 把文本保存为文件（当前显示与选中记录在浏览器里生成，不经过服务器）
function download(text: string, name: string, type: string) {
  const blob = new Blob([text], { type })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = name
  document.body.appendChild(a)
  a.click()
  a.remove()
  window.setTimeout(() => URL.revokeObjectURL(a.href), 10000)
}

async function go() {
  if (busy.value) {
    return
  }
  busy.value = true
  try {
    if (scope.value === 'all') {
      // 先用轻量的来源接口确认会话仍有效：会话过期时跳转登录页，避免把 401 的错误内容当作文件保存
      await api.get(`${props.url}/sources`)
      const q = new URLSearchParams({ format: format.value, lang: String(locale.value) })
      if (redacted.value) {
        q.set('redact', 'share')
      }
      const a = document.createElement('a')
      a.href = `${props.url}/export?${q.toString()}${props.query}`
      a.rel = 'noopener'
      a.download = ''
      document.body.appendChild(a)
      a.click()
      a.remove()
    } else {
      let list = scope.value === 'view' ? props.viewEntries : await props.loadSelected(withContext.value)
      if (!list.length) {
        ElMessage.warning(t('logx.export.empty'))
        return
      }
      if (redacted.value) {
        const res = await api.post<{ entries: LogEntry[] }>('/api/logs/redact', { entries: list.map((e) => ({ time: e.time, level: e.level, source: e.source, message: e.message, fields: e.fields })) })
        list = res.entries.map((e, i) => ({ ...e, seq: list[i]?.seq ?? i }))
      }
      const opt = { module: props.moduleLabel }
      if (format.value === 'csv') {
        download(entriesCSV(list, opt), fileName.value, 'text/csv;charset=utf-8')
      } else if (format.value === 'jsonl') {
        download(entriesJSONL(list, opt) + '\n', fileName.value, 'application/x-ndjson;charset=utf-8')
      } else {
        download(entriesText(list, opt) + '\n', fileName.value, 'text/plain;charset=utf-8')
      }
    }
    emit('update:modelValue', false)
  } catch (e) {
    if (!(e instanceof ApiError && e.status === 401)) {
      ElMessage.error(errorText(e))
    }
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.col {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
}
.file {
  margin-top: var(--g-space-4);
  padding: var(--g-space-2) var(--g-space-3);
  border-radius: var(--g-radius-xs);
  background: var(--el-fill-color-light);
  font-size: var(--g-fs-xs);
  overflow-wrap: anywhere;
}
</style>

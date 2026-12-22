<template>
  <!-- 脱敏复制：先由服务端按诊断包规则脱敏（同一批次相同的地址、站点、用户、路径用同一代号），预览后复制；
       预览与实际复制的内容完全一致，失败时保留选择并提示 -->
  <el-dialog :model-value="modelValue" :title="t('logx.share.title')" width="760px" append-to-body :fullscreen="isMobile" data-test="log-share-dialog" @update:model-value="(v: boolean) => emit('update:modelValue', v)">
    <p class="form-help">{{ t('logx.share.tip', { n: entries.length }) }}</p>
    <div v-if="loading" class="state">{{ t('logx.empty.loading') }}</div>
    <el-alert v-else-if="error" type="error" :closable="false" show-icon :title="t('logx.share.failed', { error })" />
    <pre v-else ref="preRef" class="preview mono" data-test="log-share-preview">{{ text }}</pre>
    <template #footer>
      <el-button @click="emit('update:modelValue', false)">{{ t('common.close') }}</el-button>
      <el-button v-if="error" @click="load">{{ t('common.retry') }}</el-button>
      <el-button type="primary" :icon="Copy" :disabled="loading || !!error || !text" data-test="log-share-copy" @click="copy">{{ t('logx.share.copy') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Copy } from 'lucide-vue-next'
import { api, errorText, type LogEntry } from '../api'
import { copyText } from '../composables/useClipboard'
import { useIsMobile } from '../composables/useIsMobile'
import { entriesText } from '../logCopy'

// entries 为要分享的日志（选中项及其上下文）；module 为模块名称，写进每一行便于对方看出来源
const props = defineProps<{ modelValue: boolean; entries: LogEntry[]; module?: string }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean] }>()
const { t } = useI18n()
const isMobile = useIsMobile()

const loading = ref(false)
const error = ref('')
const text = ref('')
const preRef = ref<HTMLElement>()
let gen = 0

async function load() {
  const my = ++gen
  loading.value = true
  error.value = ''
  text.value = ''
  try {
    const body = { entries: props.entries.map((e) => ({ time: e.time, level: e.level, source: e.source, message: e.message, fields: e.fields })) }
    const res = await api.post<{ entries: LogEntry[] }>('/api/logs/redact', body)
    if (my !== gen) {
      return
    }
    text.value = entriesText(res.entries.map((e, i) => ({ ...e, seq: props.entries[i]?.seq ?? i })), { module: props.module })
  } catch (e) {
    if (my === gen) {
      error.value = errorText(e)
    }
  } finally {
    if (my === gen) {
      loading.value = false
    }
  }
}

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      void load()
    } else {
      gen++
    }
  },
  { immediate: true },
)

function copy() {
  // 复制的就是预览里显示的文本
  void copyText(text.value, { el: preRef.value })
}
</script>

<style scoped>
.preview {
  max-height: 55vh;
  overflow: auto;
  margin: 0;
  padding: var(--g-space-4);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  font-size: var(--g-fs-sm);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.state {
  color: var(--el-text-color-secondary);
}
</style>

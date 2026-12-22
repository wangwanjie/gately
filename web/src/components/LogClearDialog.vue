<template>
  <!-- 清空模块全部日志的确认框：点名模块与影响范围，默认焦点在「取消」；取消、点遮罩、Esc 都不会发出删除请求。
       打开时锁定请求地址，查看的模块变了旧确认即失效（关闭），提交中防止重复点击，失败时保留列表并可重试 -->
  <el-dialog
    :model-value="modelValue"
    :title="t('logx.clear.title', { module: moduleTitle })"
    width="480px"
    append-to-body
    align-center
    class="log-clear-dialog"
    data-test="log-clear-dialog"
    @update:model-value="(v: boolean) => !v && close()"
    @opened="focusCancel"
  >
    <p class="body">{{ isWeb ? t('logx.clear.bodyWeb') : t('logx.clear.body', { module: moduleTitle }) }}</p>
    <p class="note">{{ t('logx.clear.note') }}</p>
    <el-alert v-if="error" type="error" :closable="false" show-icon :title="t('logx.clear.failed', { error })" class="err" />
    <template #footer>
      <el-button ref="cancelRef" data-test="log-clear-cancel" @click="close">{{ t('common.cancel') }}</el-button>
      <el-button type="danger" :loading="busy" data-test="log-clear-confirm" @click="submit">{{ error ? t('common.retry') : t('logx.clear.confirm') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '../api'

// url 为模块日志接口（/api/<模块>/logs）；moduleTitle 为模块名称，写进标题与说明
const props = defineProps<{ modelValue: boolean; url: string; moduleTitle: string }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean]; cleared: [url: string] }>()
const { t } = useI18n()

const busy = ref(false)
const error = ref('')
// 打开时锁定的请求地址：确认针对的始终是打开时的模块
const locked = ref('')
const cancelRef = ref<{ $el?: HTMLElement }>()
const isWeb = computed(() => locked.value === '/api/webservice/logs')

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      locked.value = props.url
      error.value = ''
      busy.value = false
    }
  },
  { immediate: true },
)
// 打开期间查看的模块变了：旧确认失效
watch(
  () => props.url,
  (u) => {
    if (props.modelValue && u !== locked.value) {
      close()
    }
  },
)

function close() {
  if (busy.value) {
    return
  }
  emit('update:modelValue', false)
}

async function focusCancel() {
  await nextTick()
  cancelRef.value?.$el?.focus?.()
}

async function submit() {
  if (busy.value || !locked.value) {
    return
  }
  busy.value = true
  error.value = ''
  const url = locked.value
  try {
    await api.del(url)
    busy.value = false
    emit('cleared', url)
    emit('update:modelValue', false)
  } catch (e) {
    busy.value = false
    error.value = errorText(e)
  }
}
</script>

<style scoped>
.body {
  margin: 0 0 var(--g-space-3);
  line-height: var(--g-lh-base);
}
.note {
  margin: 0;
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
.err {
  margin-top: var(--g-space-4);
}
</style>

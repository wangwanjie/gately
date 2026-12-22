<template>
  <!-- 引擎失联提示区：简短原因、重试与打开设置；技术详情脱敏后可展开与复制。
       中途失联时说明下方列表是最后一次成功读取的结果，写操作已锁住 -->
  <div class="eng-err" role="alert" data-testid="engine-error">
    <div class="ee-main">
      <CircleAlert :size="18" class="ee-icon" aria-hidden="true" />
      <div class="ee-text">
        <div class="ee-title">{{ t('docker.page.connectFailed') }}</div>
        <div class="ee-reason">{{ reason }}</div>
        <div v-if="lastOk" class="ee-stale">{{ t('dockerUx.engine.stale', { time: lastOkText }) }}</div>
        <div v-else class="ee-hint">{{ t('docker.page.connectHint') }}</div>
      </div>
    </div>
    <div class="ee-ops">
      <el-button size="small" type="primary" :icon="RotateCw" :loading="retrying" @click="emit('retry')">{{ t('common.retry') }}</el-button>
      <el-button v-if="showSettings" size="small" :icon="SlidersHorizontal" @click="emit('settings')">{{ t('docker.page.openSettings') }}</el-button>
      <el-button size="small" text @click="open = !open">{{ open ? t('dockerUx.engine.hideDetail') : t('dockerUx.engine.showDetail') }}</el-button>
      <el-button size="small" text :icon="Copy" @click="copy">{{ t('dockerUx.engine.copyDetail') }}</el-button>
    </div>
    <pre v-if="open" ref="detailEl" class="ee-detail mono">{{ detail }}</pre>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { CircleAlert, Copy, RotateCw, SlidersHorizontal } from 'lucide-vue-next'
import { copyText } from '../../composables/useClipboard'
import { redactError, shortReason } from './engineError'
import { formatTime } from './format'

const { t } = useI18n()

// error 为原始错误文本；lastOk 为最近一次成功读取的时间（毫秒，0 表示从未成功）；showSettings 为是否显示「打开设置」
const props = defineProps<{ error: string; lastOk: number; retrying?: boolean; showSettings?: boolean }>()
const emit = defineEmits<{ retry: []; settings: [] }>()

const open = ref(false)
const detailEl = ref<HTMLElement>()
const detail = computed(() => redactError(props.error))
const reason = computed(() => shortReason(detail.value))
const lastOkText = computed(() => formatTime(props.lastOk))

// 复制脱敏后的技术详情；自动复制失败时展开详情供手动选择
function copy() {
  open.value = true
  copyText(detail.value, { el: detailEl.value })
}
</script>

<style scoped>
.eng-err {
  margin-bottom: var(--g-space-6);
  padding: var(--g-space-4) var(--g-space-5);
  border-radius: var(--g-radius-sm);
  background: var(--el-color-danger-light-9);
  color: var(--el-text-color-primary);
}
.ee-main {
  display: flex;
  gap: var(--g-space-3);
  min-width: 0;
}
.ee-icon {
  flex-shrink: 0;
  margin-top: var(--g-space-0);
  color: var(--el-color-danger);
}
.ee-text {
  min-width: 0;
}
.ee-title {
  font-weight: 600;
}
.ee-reason {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-md);
  word-break: break-all;
}
.ee-hint,
.ee-stale {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.ee-ops {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2) var(--g-space-3);
  margin-top: var(--g-space-3);
}
.ee-ops .el-button + .el-button {
  margin-left: 0;
}
.ee-detail {
  margin: var(--g-space-3) 0 0;
  padding: var(--g-space-3);
  max-height: 30vh;
  overflow: auto;
  font-size: var(--g-fs-sm);
  white-space: pre-wrap;
  word-break: break-all;
  border-radius: var(--g-radius-xs);
  background: var(--el-bg-color);
}
@media (max-width: 767.98px) {
  .ee-ops .el-button {
    min-height: 40px;
  }
}
</style>

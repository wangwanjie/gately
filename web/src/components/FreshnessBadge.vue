<template>
  <!-- 数据延迟标记：数据正常时不显示；超过两个轮询周期未刷新成功或浏览器离线时提示，并给出最后成功刷新时间 -->
  <span v-if="level === 'stale' || level === 'offline'" class="freshness" :class="`is-${level}`" role="status" aria-live="polite" :title="title" data-test="freshness">
    <component :is="level === 'offline' ? WifiOff : Clock" :size="13" aria-hidden="true" />
    <span>{{ level === 'offline' ? t('viewState.offlineTag') : t('viewState.staleTag') }}</span>
    <span class="sr-only">{{ title }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Clock, WifiOff } from 'lucide-vue-next'
import type { FreshnessState } from '../freshness'

const props = defineProps<{ state: FreshnessState; lastOk: number; intervalMs: number }>()
const { t } = useI18n()
const level = computed(() => props.state.level)
const lastText = computed(() => (props.lastOk > 0 ? new Date(props.lastOk).toLocaleTimeString() : t('viewState.neverRefreshed')))
const title = computed(() =>
  level.value === 'offline'
    ? t('viewState.offlineTitle', { time: lastText.value })
    : t('viewState.staleTitle', { seconds: Math.round(props.state.ageMs / 1000), time: lastText.value }),
)
</script>

<style scoped>
.freshness {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 8px;
  border-radius: 999px;
  font-size: 12px;
  line-height: 18px;
  color: var(--el-color-warning);
  background: var(--el-color-warning-light-9);
  border: 1px solid var(--el-color-warning-light-7);
}
.freshness.is-offline {
  color: var(--el-color-danger);
  background: var(--el-color-danger-light-9);
  border-color: var(--el-color-danger-light-7);
}
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
}
</style>

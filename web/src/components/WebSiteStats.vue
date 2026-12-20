<template>
  <!-- 站点行的请求统计：请求数与错误数是本次运行以来的累计值；「当前后端不可用」是健康检查的实时结果，另在站点标签里显示 -->
  <div class="site-stats-box" :title="title">
    <template v-if="parts">
      <span>{{ t('web.requestsCount', { count: parts.requests }) }}</span>
      <span v-if="parts.errors" class="stat-errors"> · {{ t('ux3.cumErrors', { count: parts.errors }) }}</span>
      <span v-if="parts.active" class="stat-active"> · {{ t('web.activeCount', { count: parts.active }) }}</span>
    </template>
    <span v-else class="muted">-</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { siteStatParts, type SiteStatLike } from '../webToolbar'

const props = defineProps<{ stat?: SiteStatLike | null }>()
const { t } = useI18n()
const parts = computed(() => siteStatParts(props.stat))
// 悬停说明：先给出各项数值，再说明累计口径
const title = computed(() => {
  const p = parts.value
  if (!p) {
    return ''
  }
  const items = [t('web.requestsCount', { count: p.requests })]
  if (p.errors) {
    items.push(t('ux3.cumErrors', { count: p.errors }))
  }
  if (p.active) {
    items.push(t('web.activeCount', { count: p.active }))
  }
  return `${items.join(' · ')}\n${t('ux3.statsHint')}`
})
</script>

<style scoped>
.site-stats-box {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
.stat-errors {
  color: var(--g-text-danger);
}
.stat-active {
  color: var(--g-text-primary);
}
.muted {
  color: var(--el-text-color-secondary);
}
</style>

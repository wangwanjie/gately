<template>
  <!-- 批量与排序模式也可按 Esc 或浏览器返回退出（见 useBackDismiss），悬停提示这一点 -->
  <el-button v-if="state.selecting.value" :size="size" type="primary" :disabled="busy" :icon="Check" :title="t('editGuard.exitModeHint')" @click="state.setMode('')">
    {{ state.sortMode.value ? t('groupSort.sortDone') : t('groupSort.batchDone') }}
  </el-button>
  <!-- 批量与排序都是写操作，只读账号不显示入口 -->
  <div v-else-if="!isReadonly" class="list-modes">
    <el-button v-if="batch" :size="size" :disabled="busy" :icon="ListChecks" :title="t('groupSort.batch')" :aria-label="t('groupSort.batch')" @click="state.setMode('batch')"><span class="mode-label">{{ t('groupSort.batch') }}</span></el-button>
    <el-button v-if="sort" :size="size" :disabled="busy" :icon="ArrowUpDown" :title="t('groupSort.sort')" :aria-label="t('groupSort.sort')" @click="state.setMode('sort')"><span class="mode-label">{{ t('groupSort.sort') }}</span></el-button>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ArrowUpDown, Check, ListChecks } from 'lucide-vue-next'
import type { useSortSelect } from '../composables/useGroupSort'
import { isReadonly } from '../nav'

withDefaults(defineProps<{
  state: Pick<ReturnType<typeof useSortSelect>, 'selecting' | 'sortMode' | 'setMode'>
  size?: 'default' | 'small'
  busy?: boolean
  batch?: boolean
  sort?: boolean
}>(), { batch: true, sort: true })
const { t } = useI18n()
</script>

<style scoped>
.list-modes {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-1);
}
.list-modes .el-button + .el-button {
  margin-left: 0;
}
/* 平板与笔记本宽度（768～1365px）只显示图标，名称在悬停提示与读屏名称里，长文案语言下页头也保持一行 */
@media (min-width: 768px) and (max-width: 1365.98px) {
  .list-modes .mode-label {
    display: none;
  }
  .list-modes :deep(.el-icon + span) {
    margin-left: 0;
  }
}
</style>

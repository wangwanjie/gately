<template>
  <!-- 批量与排序模式也可按 Esc 或浏览器返回退出（见 useBackDismiss），悬停提示这一点 -->
  <el-button v-if="state.selecting.value" :size="size" type="primary" :disabled="busy" :icon="Check" :title="t('editGuard.exitModeHint')" @click="state.setMode('')">
    {{ state.sortMode.value ? t('groupSort.sortDone') : t('groupSort.batchDone') }}
  </el-button>
  <!-- 批量与排序都是写操作，只读账号不显示入口 -->
  <div v-else-if="!isReadonly" class="list-modes">
    <el-button v-if="batch" :size="size" :disabled="busy" :icon="ListChecks" @click="state.setMode('batch')">{{ t('groupSort.batch') }}</el-button>
    <el-button v-if="sort" :size="size" :disabled="busy" :icon="ArrowUpDown" @click="state.setMode('sort')">{{ t('groupSort.sort') }}</el-button>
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
</style>

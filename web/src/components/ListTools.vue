<template>
  <!-- 列表工具：搜索框与“排序 / 完成排序”按钮，放在页头或卡片标题栏中。排序模式下不筛选，搜索框禁用 -->
  <el-input
    v-if="placeholder && gl.total.value"
    v-model="gl.filterText.value"
    class="list-filter"
    :class="{ 'is-small': size === 'small' }"
    :size="size"
    clearable
    :disabled="gl.sortMode.value"
    :prefix-icon="Search"
    :placeholder="placeholder"
  />
  <ListModes v-if="gl.total.value > 1 || gl.selecting.value" :state="gl" :size="size" :busy="gl.busy.value" />
</template>

<script setup lang="ts" generic="T">
import ListModes from './ListModes.vue'
import { Search } from 'lucide-vue-next'
import type { GroupedListState } from '../composables/useGroupSort'

// placeholder 为搜索框提示，不提供时不显示搜索框
defineProps<{ gl: GroupedListState<T>; placeholder?: string; size?: 'default' | 'small' }>()
</script>

<style scoped>
.list-filter {
  width: 220px;
}
.list-filter.is-small {
  width: 180px;
}
/* 笔记本宽度下收窄页头搜索框，给操作按钮让出空间，长文案语言（德、俄、法）下页头也保持一行 */
@media (min-width: 768px) and (max-width: 1365.98px) {
  .list-filter:not(.is-small) {
    width: 140px;
  }
}
@media (min-width: 768px) and (max-width: 1099.98px) {
  .list-filter:not(.is-small) {
    width: 104px;
  }
}
/* 手机上搜索框占满所在行的剩余宽度，后面的排序等按钮贴到最右；所在的卡片标题栏、工具栏操作区由全局样式撑满整行 */
@media (max-width: 767.98px) {
  .list-filter {
    flex: 1 1 9em;
    min-width: 0;
  }
}
</style>

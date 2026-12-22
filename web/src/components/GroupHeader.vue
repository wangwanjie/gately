<template>
  <!-- 分组标题行：平时点击收起或展开；命名分组可重命名；排序模式下可勾选整组、整体上移下移，也可作为拖动的放置目标（移到该分组末尾） -->
  <!-- 平时可用键盘聚焦，Enter/空格收起或展开（只响应标题行本身，组内按钮不受影响） -->
  <div
    class="group-header"
    :class="{ 'is-sorting': sorting || batching }"
    :role="sorting || batching ? undefined : 'button'"
    :tabindex="sorting || batching ? undefined : 0"
    :aria-expanded="sorting || batching ? undefined : !collapsed"
    @click="!sorting && !batching && emit('toggle')"
    @keydown.enter.space="onKey"
  >
    <el-checkbox v-if="sorting || batching" :model-value="checked" :indeterminate="indeterminate" :aria-label="batching ? t('groupSort.selectGroupItems', { name: name || t('groupSort.ungrouped'), count: batchCount }) : t('groupSort.selectGroup')" @click.stop @change="(v: string | number | boolean) => emit('check', Boolean(v))" />
    <ChevronRight v-else :size="14" class="group-arrow" :class="{ open: !collapsed }" />
    <Folder :size="14" class="group-icon" />
    <span class="group-name">{{ name || t('groupSort.ungrouped') }}</span>
    <span class="group-count">{{ countText }}</span>
    <span v-if="name && !batching && (canRename || sorting)" class="group-ops" :class="{ 'is-hover': !sorting }" @click.stop>
      <el-button v-if="canRename" text size="small" :icon="Pencil" :aria-label="t('groupSort.rename')" :title="t('groupSort.rename')" @click="emit('rename')" />
      <template v-if="sorting">
      <el-button text size="small" :icon="ChevronUp" :disabled="!canUp" :aria-label="t('groupSort.moveGroupUp')" :title="t('groupSort.moveGroupUp')" @click="emit('up')" />
      <el-button text size="small" :icon="ChevronDown" :disabled="!canDown" :aria-label="t('groupSort.moveGroupDown')" :title="t('groupSort.moveGroupDown')" @click="emit('down')" />
      </template>
    </span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { isReadonly } from '../nav'
import { ChevronDown, ChevronRight, ChevronUp, Folder, Pencil } from 'lucide-vue-next'

// name 为空表示“未分组”；countText 为分组内条目数的说明文字；renamable 为 false 时不显示重命名按钮（只读展示的分组）
// onKey 处理标题行聚焦时的 Enter/空格：切换收起状态
function onKey(e: KeyboardEvent) {
  if (props.sorting || props.batching || e.target !== e.currentTarget) {
    return
  }
  e.preventDefault()
  emit('toggle')
}

const props = withDefaults(
  defineProps<{
    name: string
    countText: string
    collapsed?: boolean
    sorting?: boolean
    batching?: boolean
    batchCount?: number
    canUp?: boolean
    canDown?: boolean
    checked?: boolean
    indeterminate?: boolean
    renamable?: boolean
  }>(),
  { renamable: true },
)
// 只读账号不能修改分组，不显示重命名按钮
const canRename = computed(() => props.renamable && !isReadonly.value)
const emit = defineEmits<{ toggle: []; up: []; down: []; check: [value: boolean]; rename: [] }>()
const { t } = useI18n()
</script>

<style scoped>
.group-header {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  min-height: 30px;
  padding: var(--g-space-0) var(--g-space-5);
  font-size: var(--g-fs-sm);
  font-weight: 600;
  color: var(--el-text-color-regular);
  background: var(--el-fill-color-light);
  cursor: pointer;
  user-select: none;
  transition: background-color var(--g-dur-fast) var(--g-ease);
}
.group-header:not(.is-sorting):hover {
  background: color-mix(in srgb, var(--el-color-primary) 6%, var(--el-fill-color-light));
}
.group-header:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
.group-header.is-sorting {
  cursor: default;
}
.group-header.drop-before {
  box-shadow: inset 0 0 0 2px var(--el-color-primary);
}
.group-arrow {
  transition: transform var(--g-dur) var(--g-ease);
}
.group-arrow.open {
  transform: rotate(90deg);
}
.group-icon {
  color: var(--el-text-color-secondary);
}
.group-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.group-count {
  flex-shrink: 0;
  font-weight: 400;
  color: var(--el-text-color-secondary);
}
.group-ops {
  display: flex;
  margin-left: auto;
}
/* 非排序模式下重命名按钮在悬停时显示；触屏设备没有悬停，始终显示 */
@media (hover: hover) {
  .group-ops.is-hover {
    opacity: 0;
    transition: opacity var(--g-dur-fast) var(--g-ease);
  }
  .group-header:hover .group-ops.is-hover,
  .group-ops.is-hover:focus-within {
    opacity: 1;
  }
}
.group-ops :deep(.el-button + .el-button) {
  margin-left: 0;
}
</style>

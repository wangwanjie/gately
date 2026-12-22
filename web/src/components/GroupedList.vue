<template>
  <!-- 分组列表：按 useGroupedList 的结果依次渲染分组标题与条目，处理排序模式下的拖动、勾选与分组操作。
       条目内容由 item 插槽提供，插槽根元素需绑定 bind（拖动事件与插入线样式）；排序模式下可用 SortCheck / SortMoves 显示勾选框与上下移按钮 -->
  <SortToolbar
    v-if="toolbar && gl.selecting.value"
    :batching="gl.batchMode.value"
    :class="{ 'is-flush': flush }"
    :selected-count="gl.selected.value.size"
    :total="gl.scopeIds.value.length"
    :groups="gl.groupNames.value"
    :busy="gl.busy.value"
    :batch="gl.batchMode.value ? gl.batchOps.value : null"
    @select-all="gl.selectAll()"
    @clear="gl.clearSelection()"
    @set-group="gl.setGroup"
    @enable="gl.batchEnable"
    @remove="gl.batchRemove"
  />
  <div v-loading="loading" v-bind="$attrs" class="grouped-list" :class="{ 'is-sorting': sorting, 'is-compact': dense, 'is-flush': flush }">
    <!-- 加载失败：没有数据时显示错误块代替空状态；已有数据（轮询偶发失败）时保留数据，顶部显示一行提示 -->
    <LoadError v-if="error && gl.total.value" bar :error="error" @retry="emit('retry')" />
    <LoadError v-if="!loading && error && !gl.total.value" :error="error" :compact="!!emptyImageSize && emptyImageSize < 80" @retry="emit('retry')" />
    <!-- 空列表用统一的 EmptyState：emptyImageSize 为兼容旧写法的属性，小于 80（卡片内的小列表）时用小号 -->
    <EmptyState v-else-if="!loading && !gl.total.value" :size="emptySize" :icon="emptyIcon" :title="emptyText">
      <!-- empty / empty-actions 插槽：空状态下的操作按钮（如「新建」、场景模板） -->
      <template v-if="$slots.empty || $slots['empty-actions']" #actions>
        <slot name="empty" />
        <slot name="empty-actions" />
      </template>
    </EmptyState>
    <EmptyState v-else-if="!loading && !gl.items.value.length" size="sm" :icon="SearchX" :title="t('groupSort.noMatched')" />
    <div v-for="b in blocks" :key="b.id" class="gl-block">
      <GroupHeader
        v-if="b.header"
        :name="b.header.name"
        :count-text="countText ? countText(b.header.count) : t('groupSort.count', { count: b.header.count })"
        :collapsed="b.header.collapsed"
        :sorting="gl.sortMode.value"
        :batching="gl.batchMode.value"
        :batch-count="b.header.ids.length"
        :can-up="b.header.canUp"
        :can-down="b.header.canDown"
        :checked="b.header.checked"
        :indeterminate="b.header.indeterminate"
        :class="gl.dropClass(b.header.id)"
        @toggle="gl.toggleGroup(b.header.name)"
        @rename="gl.renameGroup(b.header.name)"
        @up="gl.moveGroup(b.header.index, -1)"
        @down="gl.moveGroup(b.header.index, 1)"
        @check="(v: boolean) => gl.setSelected(b.header!.ids, v)"
        @dragover.prevent="gl.dragOver(b.header.id, $event, false)"
        @dragleave="gl.dragLeave(b.header.id)"
        @drop.prevent="gl.drop()"
      />
      <div v-if="b.rows.length" class="gl-rows" :class="[layout, { 'is-grouped': !!b.header }]">
        <template v-for="it in b.rows" :key="it.id">
          <slot name="item" :it="it" :item="it.item" :sorting="sorting" :bind="bindOf(it)" />
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts" generic="T">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import GroupHeader from './GroupHeader.vue'
import LoadError from './LoadError.vue'
import EmptyState from './EmptyState.vue'
import { SearchX } from 'lucide-vue-next'
import type { Component } from 'vue'
import SortToolbar from './SortToolbar.vue'
import { useIsMobile } from '../composables/useIsMobile'
import type { GroupedListState } from '../composables/useGroupSort'
import type { GroupItem } from '../groupSort'

defineOptions({ inheritAttrs: false })

// gl 为 useGroupedList 的返回值；emptyImageSize 为空列表插图大小（放在卡片内时用小图）；compact 为紧凑视图（排序模式下总是紧凑）；
// grid 为 true 时卡片视图按多列网格排列，紧凑视图与排序模式下为单列；flush 为 true 时条目紧贴排列、不缩进（用于侧栏中带分隔线的行列表）；toolbar 为 false 时不显示排序工具栏（由页面自行放置）
const props = withDefaults(
  defineProps<{
    gl: GroupedListState<T>
    loading?: boolean
    emptyText?: string
    emptyImageSize?: number
    // 空列表的图标（lucide 组件），不传时为默认的收件箱图标
    emptyIcon?: Component
    compact?: boolean
    grid?: boolean
    flush?: boolean
    toolbar?: boolean
    countText?: (count: number) => string
    // error 为最近一次加载失败的原因，空为成功；页面在 load 里捕获错误后传入，并处理 retry 事件重新加载
    error?: string
  }>(),
  { toolbar: true, error: '' },
)
const emit = defineEmits<{ retry: [] }>()
// 旧的插图尺寸映射为空状态大小：放在卡片内的小列表（小于 80）用 sm
const emptySize = computed(() => (props.emptyImageSize && props.emptyImageSize < 80 ? 'sm' : 'md'))

defineSlots<{
  item(props: { it: Extract<GroupItem<T>, { kind: 'item' }>; item: T; sorting: boolean; bind: Record<string, unknown> }): unknown
  // empty 为空状态下显示在说明文字下方的内容（可选）
  empty?(): unknown
  // empty-actions 与 empty 相同，放空状态下的引导操作
  'empty-actions'?(): unknown
}>()

const { t } = useI18n()
const isMobile = useIsMobile()
// 既有插槽用 sorting 切换勾选框和行操作，拖放与移动按钮单独由 sortMode 控制。
const sorting = computed(() => props.gl.selecting.value)
const dense = computed(() => props.compact || sorting.value)
const layout = computed(() => {
  if (props.flush) {
    return 'is-flush'
  }
  return props.grid && !dense.value ? 'card-grid' : ['card-list', { 'is-compact': dense.value }]
})

type Header = Extract<GroupItem<T>, { kind: 'group' }>
type Row = Extract<GroupItem<T>, { kind: 'item' }>

// blocks 把依次显示的标题与条目切成块：每个分组标题与其下的条目为一块，没有命名分组时只有一块且不显示标题
const blocks = computed(() => {
  const out: { id: string; header?: Header; rows: Row[] }[] = []
  for (const it of props.gl.items.value) {
    if (it.kind === 'group') {
      out.push({ id: it.id, header: it, rows: [] })
    } else {
      if (!out.length) {
        out.push({ id: '_', rows: [] })
      }
      out[out.length - 1].rows.push(it)
    }
  }
  return out
})

// bindOf 返回条目根元素要绑定的属性：插入线样式、是否可拖动与拖放事件；窄屏不支持拖动，改用上下移按钮
function bindOf(it: Row) {
  const gl = props.gl
  return {
    class: ['gl-item', gl.dropClass(it.id)],
    draggable: gl.sortMode.value && !isMobile.value,
    onDragstart: (e: DragEvent) => gl.dragStart(it.id, e),
    onDragover: (e: DragEvent) => {
      e.preventDefault()
      gl.dragOver(it.id, e)
    },
    onDragleave: () => gl.dragLeave(it.id),
    onDrop: (e: DragEvent) => {
      e.preventDefault()
      gl.drop()
    },
    onDragend: () => gl.resetDrag(),
  }
}
</script>

<style scoped>
.grouped-list {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-5);
  min-height: 40px;
}
.grouped-list.is-compact {
  gap: var(--g-space-3);
}
.gl-block {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-3);
  min-width: 0;
}
.grouped-list.is-compact .gl-block {
  gap: var(--g-space-2);
}
.gl-block :deep(.group-header) {
  border-radius: var(--g-radius);
}
.gl-rows.is-grouped {
  margin-left: var(--g-space-6);
}
.grouped-list.is-sorting .gl-rows :deep(.gl-item[draggable='true']) {
  cursor: grab;
}
.gl-rows :deep(.gl-item.dragging) {
  opacity: 0.4;
}
.gl-rows :deep(.gl-item.drop-before) {
  box-shadow: 0 -3px 0 var(--el-color-primary);
}
.gl-rows :deep(.gl-item.drop-after) {
  box-shadow: 0 3px 0 var(--el-color-primary);
}
.sort-bar.is-flush {
  margin: var(--g-space-3);
}
.grouped-list.is-flush,
.grouped-list.is-flush .gl-block {
  gap: 0;
}
.grouped-list.is-flush .gl-block :deep(.group-header) {
  border-radius: 0;
}
.gl-rows.is-flush.is-grouped {
  margin-left: 0;
}
.gl-rows.is-flush :deep(.gl-item.drop-before) {
  box-shadow: inset 0 3px 0 var(--el-color-primary);
}
.gl-rows.is-flush :deep(.gl-item.drop-after) {
  box-shadow: inset 0 -3px 0 var(--el-color-primary);
}
@media (max-width: 767.98px) {
  .gl-rows.is-grouped {
    margin-left: var(--g-space-3);
  }
}
</style>

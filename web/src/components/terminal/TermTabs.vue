<template>
  <div class="tabs" role="tablist">
    <div class="tab-scroll" ref="scroller">
      <div
        v-for="tb in tabs"
        :key="tb.id"
        class="tab"
        :class="{ active: tb.id === active, insplit: splitMode && splitIds.includes(tb.id) }"
        role="tab"
        :title="tabTip(tb)"
        @click="$emit('select', tb.id)"
        @dblclick="!isMobile && $emit('command', tb.id, 'rename')"
      >
        <span class="dot" :class="tb.status" />
        <DistinctName class="tab-title" :name="tb.title" :others="titles" />
        <el-dropdown trigger="click" @command="(c: string) => $emit('command', tb.id, c)">
          <button class="tab-btn" :aria-label="t('terminal.tabs.menu')" @click.stop><ChevronDown :size="14" /></button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="rename" :icon="Pencil">{{ t('terminal.tabs.rename') }}</el-dropdown-item>
              <el-dropdown-item command="remark" :icon="StickyNote">{{ t('terminal.tabs.remark') }}</el-dropdown-item>
              <el-dropdown-item command="duplicate" :icon="Copy">{{ t('terminal.tabs.duplicate') }}</el-dropdown-item>
              <el-dropdown-item v-if="!isMobile && !splitIds.includes(tb.id) && splitMode" command="join" :icon="Columns2">{{ t('terminal.tabs.join') }}</el-dropdown-item>
              <el-dropdown-item v-if="!isMobile && splitMode && splitIds.includes(tb.id) && splitIds.length > 1" command="leave" :icon="Columns2">{{ t('terminal.tabs.leave') }}</el-dropdown-item>
              <!-- 已结束的会话无法重连，这一项实际是新建会话，按实际效果显示 -->
              <el-dropdown-item command="reconnect" :icon="RefreshCw">{{ tb.status === 'ended' ? t('terminal.tabs.newSession') : t('terminal.tabs.reconnect') }}</el-dropdown-item>
              <el-dropdown-item command="kill" :icon="Power" divided>{{ t('terminal.tabs.kill') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <button class="tab-btn close" :aria-label="t('terminal.tabs.close')" @click.stop="$emit('close', tb.id)"><X :size="14" /></button>
      </div>
    </div>
    <!-- 标签放不下时提供会话索引：列出全部标签，点选即切换 -->
    <el-dropdown v-if="overflow" trigger="click" @command="(id: string) => $emit('select', id)">
      <button class="add-btn index-btn" :aria-label="t('terminal.tabs.index', { count: tabs.length })" :title="t('terminal.tabs.index', { count: tabs.length })">
        <ListTree :size="16" /><span class="index-count">{{ tabs.length }}</span>
      </button>
      <template #dropdown>
        <el-dropdown-menu>
          <el-dropdown-item v-for="(tb, i) in tabs" :key="tb.id" :command="tb.id" :class="{ 'is-current': tb.id === active }">
            <span class="dot idx-dot" :class="tb.status" />{{ i + 1 }}. {{ tb.title }}
          </el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>
    <el-dropdown v-if="!isMobile" trigger="click" @command="(k: string) => $emit('add', k)">
      <button class="add-btn" :aria-label="t('terminal.tabs.newSession')" :title="t('terminal.tabs.newSession')"><Plus :size="16" /></button>
      <template #dropdown>
        <el-dropdown-menu>
          <el-dropdown-item v-for="c in conns" :key="c.key" :command="c.key" :disabled="!c.enable">{{ c.name }}</el-dropdown-item>
          <el-dropdown-item v-if="!conns.length" disabled>{{ t('terminal.tabs.noConns') }}</el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>
    <button v-else class="add-btn" :aria-label="t('terminal.tabs.newSession')" @click="$emit('add-list')"><Plus :size="18" /></button>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ChevronDown, Columns2, Copy, ListTree, Pencil, Plus, Power, RefreshCw, StickyNote, X } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import DistinctName from './DistinctName.vue'
import type { Conn, TermTab } from './types'

const { t } = useI18n()

const props = defineProps<{
  tabs: TermTab[]
  active: string
  conns: Conn[]
  splitMode: boolean
  splitIds: string[]
  isMobile: boolean
}>()
defineEmits<{
  select: [id: string]
  close: [id: string]
  command: [id: string, cmd: string]
  add: [connKey: string]
  'add-list': []
}>()

const scroller = ref<HTMLElement>()
// titles 为全部标签标题，同前缀的标题截断后保留可区分的尾段
const titles = computed(() => props.tabs.map((x) => x.title))
// overflow 为标签是否超出可见宽度（横向滚动才能看到全部）
const overflow = ref(false)
let ro: ResizeObserver | undefined

function checkOverflow() {
  const el = scroller.value
  overflow.value = !!el && el.scrollWidth > el.clientWidth + 1
}

onMounted(() => {
  if (scroller.value) {
    ro = new ResizeObserver(checkOverflow)
    ro.observe(scroller.value)
  }
  checkOverflow()
})
onBeforeUnmount(() => ro?.disconnect())
// 标签增减或改名后重新判断
watch(
  () => props.tabs.map((x) => x.title).join('\n'),
  async () => {
    await nextTick()
    checkOverflow()
  },
)

function tabTip(tab: TermTab): string {
  return tab.remark ? `${tab.title}\n${t('terminal.tabs.remarkTip', { remark: tab.remark })}` : tab.title
}

// 切换标签时把活动标签滚动到可见区域
watch(
  () => props.active,
  async () => {
    await nextTick()
    scroller.value?.querySelector('.tab.active')?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  },
)
</script>

<style scoped>
.tabs {
  display: flex;
  align-items: center;
  gap: var(--g-space-1);
  min-width: 0;
  flex: 1;
}
.tab-scroll {
  display: flex;
  align-items: center;
  gap: var(--g-space-1);
  overflow-x: auto;
  min-width: 0;
  scrollbar-width: none;
}
.tab-scroll::-webkit-scrollbar {
  display: none;
}
.tab {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  height: 34px;
  max-width: 200px;
  padding: 0 var(--g-space-1) 0 var(--g-space-4);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-lighter);
  color: var(--el-text-color-regular);
  cursor: pointer;
  user-select: none;
  -webkit-user-select: none;
}
.tab.active {
  background: var(--el-color-primary-light-9);
  border-color: var(--el-color-primary-light-5);
  color: var(--g-text-primary);
}
.tab.insplit:not(.active) {
  border-style: dashed;
  border-color: var(--el-color-primary-light-5);
}
.tab-title {
  min-width: 0;
  font-size: var(--g-fs-md);
}
.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
  background: var(--el-color-info);
}
.dot.connected {
  background: var(--el-color-success);
}
.dot.connecting,
.dot.reconnecting {
  background: var(--el-color-warning);
}
.dot.closed,
.dot.ended {
  background: var(--el-color-danger);
}
.tab-btn {
  width: 24px;
  height: 24px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: inherit;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  opacity: 0.75;
}
.tab-btn:hover {
  background: var(--el-fill-color);
  opacity: 1;
}
.add-btn {
  flex: 0 0 auto;
  width: 34px;
  height: 34px;
  border: 1px dashed var(--el-border-color);
  border-radius: var(--g-radius-sm);
  background: transparent;
  color: var(--el-text-color-secondary);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}
.index-btn {
  width: auto;
  gap: var(--g-space-1);
  padding: 0 var(--g-space-2);
  border-style: solid;
}
.index-count {
  font-size: var(--g-fs-xs);
  font-variant-numeric: tabular-nums;
}
.idx-dot {
  display: inline-block;
  margin-right: var(--g-space-2);
}
.is-current {
  color: var(--g-text-primary);
}
.add-btn:hover {
  color: var(--g-text-primary);
  border-color: var(--el-color-primary);
}
@media (max-width: 767.98px) {
  .tab {
    height: 40px;
    max-width: 150px;
  }
  .tab-btn {
    width: 32px;
    height: 32px;
  }
  .tab:not(.active) .tab-btn.close {
    display: none;
  }
  .add-btn {
    width: 40px;
    height: 40px;
  }
}
</style>

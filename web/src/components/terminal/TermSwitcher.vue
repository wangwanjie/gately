<template>
  <!-- 手机会话列表：点头部的当前会话名打开，可搜索；完整显示名称、用户与地址、状态和备注。
       切换（点行）与关闭（行尾按钮）分开，点击目标至少 40px -->
  <el-drawer
    :model-value="modelValue"
    direction="btt"
    size="auto"
    :with-header="false"
    append-to-body
    class="sheet term-switcher"
    @update:model-value="(v: boolean) => $emit('update:modelValue', v)"
    @open="query = ''"
  >
    <div class="sw-head">
      <span class="sw-title">{{ t('terminal.switcher.title', { count: tabs.length }) }}</span>
      <el-button text :icon="ListTree" @click="$emit('manage')">{{ t('terminal.switcher.manage') }}</el-button>
    </div>
    <el-input v-if="tabs.length > 3" v-model="query" class="sw-search" clearable :prefix-icon="Search" :placeholder="t('terminal.switcher.search')" />
    <div class="sw-list" role="listbox" :aria-label="t('terminal.switcher.title', { count: tabs.length })">
      <div v-for="row in rows" :key="row.tab.id" class="sw-row" :class="{ active: row.tab.id === active }">
        <button class="sw-main" role="option" :aria-selected="row.tab.id === active" @click="$emit('select', row.tab.id)">
          <span class="sw-line1">
            <span class="dot" :class="row.tab.status" />
            <span class="sw-name">{{ row.index }}. {{ row.tab.title }}</span>
            <span class="sw-status">{{ t(`terminal.switcher.status.${row.tab.status}`) }}</span>
          </span>
          <span v-if="row.addr" class="sw-addr mono">{{ row.addr }}</span>
          <span v-if="row.tab.remark" class="sw-remark">{{ row.tab.remark }}</span>
        </button>
        <button class="sw-close" :aria-label="t('terminal.switcher.close', { title: row.tab.title })" @click="$emit('close', row.tab.id)"><X :size="18" /></button>
      </div>
      <EmptyState v-if="!rows.length" :description="t('terminal.switcher.noMatch')" size="sm" />
    </div>
    <el-button class="sw-add" :icon="Plus" @click="$emit('add')">{{ t('terminal.switcher.add') }}</el-button>
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ListTree, Plus, Search, X } from 'lucide-vue-next'
import EmptyState from '../EmptyState.vue'
import { connAddr, typeLabel, type Conn, type TermTab } from './types'
import { matchTab } from './termIdentity'

const props = defineProps<{ modelValue: boolean; tabs: TermTab[]; active: string; conns: Conn[] }>()
defineEmits<{ 'update:modelValue': [v: boolean]; select: [id: string]; close: [id: string]; add: []; manage: [] }>()

const { t } = useI18n()
const query = ref('')

// rows 为按搜索词过滤后的标签，序号按标签原顺序（与头部的「当前 / 总数」一致）
const rows = computed(() => {
  const out: { tab: TermTab; index: number; addr: string }[] = []
  props.tabs.forEach((tab, i) => {
    const c = props.conns.find((x) => x.key === tab.connKey)
    const addr = c ? `${typeLabel[c.type] ?? c.type} · ${connAddr(c)}` : ''
    if (matchTab(query.value, [tab.title, tab.connName, addr, tab.remark])) {
      out.push({ tab, index: i + 1, addr })
    }
  })
  return out
})
</script>

<style scoped>
.sw-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-bottom: var(--g-space-2);
}
.sw-title {
  font-weight: 600;
}
.sw-search {
  margin-bottom: var(--g-space-2);
}
.sw-list {
  max-height: 55vh;
  overflow: auto;
}
.sw-row {
  display: flex;
  align-items: stretch;
  border-bottom: 1px solid var(--g-border);
}
.sw-row.active {
  background: var(--el-color-primary-light-9);
  box-shadow: inset 3px 0 0 var(--el-color-primary);
}
.sw-main {
  flex: 1;
  min-width: 0;
  min-height: 48px;
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: var(--g-space-0);
  padding: var(--g-space-3) var(--g-space-4);
  border: none;
  background: transparent;
  color: var(--el-text-color-primary);
  text-align: left;
  cursor: pointer;
}
.sw-line1 {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  min-width: 0;
}
.sw-name {
  flex: 1;
  min-width: 0;
  font-size: var(--g-fs-base);
  word-break: break-all;
}
.sw-status {
  flex-shrink: 0;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.sw-addr,
.sw-remark {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  word-break: break-all;
}
.sw-close {
  flex-shrink: 0;
  width: 48px;
  min-height: 48px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
  color: var(--el-text-color-secondary);
  cursor: pointer;
}
.sw-close:active,
.sw-main:active {
  background: var(--el-fill-color-light);
}
.sw-add {
  width: 100%;
  margin-top: var(--g-space-3);
  margin-bottom: env(safe-area-inset-bottom);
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
</style>

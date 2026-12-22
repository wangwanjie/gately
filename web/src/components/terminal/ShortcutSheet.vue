<template>
  <!-- 移动端的快捷命令底部面板：点击即发送 -->
  <el-drawer :model-value="modelValue" direction="btt" size="auto" :with-header="false" class="sheet" @update:model-value="(v: boolean) => $emit('update:modelValue', v)">
    <div class="sheet-head">
      <span>{{ t('terminal.sheet.title') }}</span>
      <el-button text :icon="Settings2" @click="$emit('manage')">{{ t('terminal.sheet.manage') }}</el-button>
    </div>
    <div class="list">
      <button v-for="(s, i) in shortcuts" :key="i" class="item" @click="$emit('send', s)">
        <span class="name">{{ s.name }}</span>
        <span class="cmd mono">{{ s.command }}</span>
        <!-- 标明发送效果：只填入、发送并回车，或多行逐行执行 -->
        <span class="effect" :class="{ runs: shortcutPlan(s.command, s.sendEnter).runs }">{{ effectLabel(s) }}</span>
      </button>
      <EmptyState v-if="!shortcuts.length" :description="t('terminal.sheet.empty')" size="sm" />
    </div>
  </el-drawer>
</template>

<script setup lang="ts">
import { Settings2 } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import type { Shortcut } from './types'
import { shortcutEffect, shortcutPlan } from './termSessions'
import EmptyState from '../EmptyState.vue'

const { t } = useI18n()

defineProps<{ modelValue: boolean; shortcuts: Shortcut[] }>()
defineEmits<{ 'update:modelValue': [v: boolean]; send: [s: Shortcut]; manage: [] }>()

function effectLabel(s: Shortcut): string {
  const e = shortcutEffect(s.command, s.sendEnter)
  return t(`terminal.sc.${e.kind}`, { count: e.lines })
}
</script>

<style scoped>
.sheet-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-weight: 600;
  padding-bottom: var(--g-space-2);
}
.list {
  max-height: 55vh;
  overflow: auto;
  padding-bottom: env(safe-area-inset-bottom);
}
.item {
  width: 100%;
  min-height: 48px;
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  padding: var(--g-space-3) var(--g-space-1);
  border: none;
  border-bottom: 1px solid var(--g-border);
  background: transparent;
  color: var(--el-text-color-primary);
  text-align: left;
  cursor: pointer;
}
.item:active {
  background: var(--el-fill-color-light);
}
.name {
  flex-shrink: 0;
  max-width: 40%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--g-fs-base);
}
.cmd {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.effect {
  flex-shrink: 0;
  font-size: var(--g-fs-xs);
  color: var(--el-text-color-secondary);
}
.effect.runs {
  color: var(--el-color-warning);
}
</style>

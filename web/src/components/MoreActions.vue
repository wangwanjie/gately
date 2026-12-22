<template>
  <!-- 手机上卡片操作栏的「更多」菜单：次要操作收进下拉，操作栏只保留最常用的 1～2 个按钮 -->
  <el-dropdown trigger="click" @command="onCommand">
    <el-button text size="small" :icon="Ellipsis" :aria-label="t('common.more')" data-test="more-actions">{{ t('common.more') }}</el-button>
    <template #dropdown>
      <el-dropdown-menu>
        <el-dropdown-item v-for="it in items" :key="it.key" :command="it.key" :icon="it.icon" :disabled="it.disabled" :title="it.title" :class="{ 'more-danger': it.danger }">{{ it.label }}</el-dropdown-item>
      </el-dropdown-menu>
    </template>
  </el-dropdown>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { Ellipsis } from 'lucide-vue-next'
import { ElMessageBox } from 'element-plus'

export interface MoreItem {
  key: string
  label: string
  icon?: Component
  danger?: boolean
  disabled?: boolean
  // 可选的悬停说明，用于菜单文字之外还需要解释的操作
  title?: string
  // 有值时先弹确认框（与桌面端的 popconfirm 文案一致），确认后才执行
  confirm?: string
  run: () => void
}

const props = defineProps<{ items: MoreItem[] }>()
const { t } = useI18n()

async function onCommand(key: string | number | object) {
  const it = props.items.find((x) => x.key === key)
  if (!it) {
    return
  }
  if (it.confirm) {
    try {
      await ElMessageBox.confirm(it.confirm, it.label, { type: 'warning', confirmButtonText: t('common.confirm'), cancelButtonText: t('common.cancel') })
    } catch {
      return
    }
  }
  it.run()
}
</script>

<style>
.el-dropdown-menu__item.more-danger {
  color: var(--el-color-danger);
}
</style>

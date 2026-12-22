<template>
  <!-- 「更多」菜单：手机上卡片操作栏的次要操作收进下拉，操作栏只保留最常用的 1～2 个按钮；
       header 为 true 时是页头里的普通尺寸按钮，用来收纳页头的次要操作，避免窄屏下页头折行 -->
  <el-dropdown trigger="click" :placement="header ? 'bottom-end' : undefined" @command="onCommand">
    <el-button :text="!header" :size="header ? undefined : 'small'" :icon="Ellipsis" :aria-label="t('common.more')" :title="header ? t('common.more') : undefined" data-test="more-actions" :class="{ 'is-header': header }"><span class="more-label">{{ t('common.more') }}</span></el-button>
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

// header 为可选属性，默认是卡片操作栏里的小号文字按钮
const props = defineProps<{ items: MoreItem[]; header?: boolean }>()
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
/* 页头的「更多」按钮在 768～1099px 只显示图标（读屏名称由 aria-label 提供），与 ListModes 一致 */
@media (min-width: 768px) and (max-width: 1099.98px) {
  .el-button.is-header .more-label {
    display: none;
  }
  .el-button.is-header .el-icon + span {
    margin-left: 0;
  }
}
</style>

<template>
  <!-- 列表卡片的行内操作：桌面端平铺全部按钮；手机端操作超过 2 个时只保留 primary 的按钮，其余收进「更多」 -->
  <template v-for="it in inline" :key="it.key">
    <el-popconfirm v-if="it.confirm" :title="it.confirm" width="280" @confirm="it.run()">
      <template #reference>
        <el-button text size="small" :type="it.danger ? 'danger' : undefined" :icon="it.icon" :disabled="it.disabled" :title="it.title" :data-action="it.key">{{ it.label }}</el-button>
      </template>
    </el-popconfirm>
    <el-button v-else text size="small" :type="it.danger ? 'danger' : undefined" :icon="it.icon" :disabled="it.disabled" :title="it.title" :data-action="it.key" @click="it.run()">{{ it.label }}</el-button>
  </template>
  <MoreActions v-if="folded.length" :items="folded" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import MoreActions, { type MoreItem } from './MoreActions.vue'
import { useIsMobile } from '../composables/useIsMobile'
import { splitRowActions } from '../rowActions'

// RowAction 在「更多」菜单项的基础上增加 primary（手机上仍直接显示）与 title（悬停说明）
export interface RowAction extends MoreItem {
  primary?: boolean
  title?: string
}

// items 按显示顺序排列；只读账号下不应出现的写操作由页面在生成列表时去掉
const props = defineProps<{ items: RowAction[] }>()
const isMobile = useIsMobile()
const parts = computed(() => splitRowActions(props.items, isMobile.value))
const inline = computed(() => parts.value.inline)
const folded = computed(() => parts.value.folded)
</script>

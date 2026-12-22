<template>
  <!-- 托管程序（frp、cloudflared、Tailscale 等）的程序路径卡片：标题、版本号与保存按钮，表单项由默认插槽提供 -->
  <div class="g-card">
    <div class="g-card-head">
      <div class="g-card-title">
        <Terminal :size="16" />{{ title }}
        <span v-if="version" class="g-card-desc">{{ version }}</span>
      </div>
      <el-button v-if="!readonly" size="small" :icon="Save" :loading="saving" @click="emit('save')">{{ t('common.save') }}</el-button>
    </div>
    <div class="g-card-body">
      <el-form :label-width="labelWidth" :label-position="labelPosition" :disabled="readonly" class="program-form" @submit.prevent>
        <slot />
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Save, Terminal } from 'lucide-vue-next'
import { useFormLayout } from '../composables/useIsMobile'

// title 为卡片标题；version 为检测到的程序版本（可空）；readonly 为只读账号（隐藏保存、禁用输入）；saving 为保存中
withDefaults(defineProps<{ title: string; version?: string; readonly?: boolean; saving?: boolean; labelWidth?: string }>(), {
  version: '',
  readonly: false,
  saving: false,
  labelWidth: '130px',
})
const emit = defineEmits<{ save: [] }>()
const { t } = useI18n()
const { labelPosition } = useFormLayout()
</script>

<style scoped>
.program-form {
  max-width: 640px;
}
.program-form :deep(.el-form-item:last-child) {
  margin-bottom: 0;
}
</style>

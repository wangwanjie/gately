<template>
  <!-- WebDAV、FTP、SMB 服务页的「服务」卡片：标题 + 运行状态，下方是运行错误、客户端连接地址，再是各服务自己的表单（默认插槽）。
       状态与地址都按已保存的设置显示，表单里未保存的修改不影响 -->
  <div class="g-card fs-card">
    <div class="g-card-head">
      <div class="g-card-title"><Server :size="16" />{{ title }}</div>
      <StatusBadge v-bind="status" />
    </div>
    <div class="g-card-body">
      <el-alert v-if="warning" type="warning" :title="warning" :closable="false" show-icon class="fs-alert" />
      <el-alert v-else-if="error" type="error" :title="error" :closable="false" show-icon class="fs-alert" />
      <div v-if="address" class="fs-addr">
        <span class="fs-addr-label">{{ t('fileService.address') }}</span>
        <code ref="addrEl" class="mono fs-addr-value">{{ address }}</code>
        <button type="button" class="fs-copy" :title="t('components.urlLink.copy')" :aria-label="t('components.urlLink.copy')" @click="copy">
          <Copy :size="14" />
        </button>
      </div>
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Copy, Server } from 'lucide-vue-next'
import StatusBadge, { type StatusType } from './StatusBadge.vue'
import { copyText } from '../composables/useClipboard'

// title 为卡片标题；status 为状态徽标；error 为运行错误（服务启用时显示）；warning 优先于 error（如平台不支持）；
// address 为客户端连接地址，空串时不显示
const props = defineProps<{
  title: string
  status: { type: StatusType; text: string; title?: string }
  error?: string
  warning?: string
  address?: string
}>()
const { t } = useI18n()
const addrEl = ref<HTMLElement>()

function copy() {
  copyText(props.address ?? '', { el: addrEl.value, success: t('components.urlLink.copied') })
}
</script>

<style scoped>
.fs-alert {
  margin-bottom: var(--g-space-5);
}
.fs-addr {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-2) var(--g-space-3);
  margin-bottom: var(--g-space-6);
  padding: var(--g-space-3) var(--g-space-5);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
}
.fs-addr-label {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.fs-addr-value {
  min-width: 0;
  font-size: var(--g-fs-md);
  word-break: break-all;
  user-select: all;
}
.fs-copy {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: var(--g-space-1);
  border: 0;
  border-radius: var(--g-radius-xs);
  background: transparent;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  transition: background-color var(--g-dur-fast) var(--g-ease), color var(--g-dur-fast) var(--g-ease);
}
.fs-copy:hover {
  background: var(--g-hover-bg);
  color: var(--g-text-primary);
}
</style>

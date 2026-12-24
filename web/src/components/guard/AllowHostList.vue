<template>
  <!-- 白名单中各域名的解析状态：当前采用的地址，或正在解析、解析失败 -->
  <ul v-if="hosts.length" class="allow-hosts">
    <li v-for="h in hosts" :key="h.host">
      <span class="mono">{{ h.host }}</span>
      <span v-if="h.addresses.length" class="mono addrs">{{ h.addresses.join(', ') }}</span>
      <span v-if="h.error" class="text-warning" :title="h.error">{{ h.addresses.length ? t('guard.settings.hostKept') : t('guard.settings.hostFailed') }}</span>
      <span v-else-if="!h.updatedAt" class="addrs">{{ t('guard.settings.hostPending') }}</span>
    </li>
  </ul>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { AllowHostStatus } from './types'

defineProps<{ hosts: AllowHostStatus[] }>()
const { t } = useI18n()
</script>

<style scoped>
.allow-hosts {
  width: 100%;
  margin: var(--g-space-2) 0 0;
  padding: 0;
  list-style: none;
  font-size: var(--g-fs-sm);
  line-height: 1.7;
}

.allow-hosts li {
  display: flex;
  flex-wrap: wrap;
  column-gap: var(--g-space-4);
  overflow-wrap: anywhere;
}

.addrs {
  color: var(--el-text-color-secondary);
}

.text-warning {
  color: var(--el-color-warning);
}
</style>

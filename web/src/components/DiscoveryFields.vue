<template>
  <!-- 局域网广播（mDNS / Bonjour）开关与广播名称，用于 SMB、WebDAV、FTP 设置表单 -->
  <el-form-item :label="t('components.discovery.label')">
    <el-switch v-model="enabled" :disabled="disabled" />
    <span class="help">{{ help }}</span>
  </el-form-item>
  <el-form-item v-if="enabled" :label="t('components.discovery.name')">
    <el-input v-model="name" :placeholder="t('components.discovery.namePlaceholder')" clearable class="w-260" />
    <span class="help">{{ t('components.discovery.nameHelp') }}</span>
  </el-form-item>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{
  // help 为开关旁的说明，各服务能被哪些客户端发现不同
  help: string
  disabled?: boolean
}>()

const enabled = defineModel<boolean>('enabled', { required: true })
const name = defineModel<string>('name', { required: true })

const { t } = useI18n()
</script>

<template>
  <!-- 导出诊断包：原在设置页的「诊断」标签，移到诊断页与网络诊断、系统自检放在一起 -->
  <div>
    <PageHeader :title="t('diagnostics.title')" :desc="t('diagnostics.pageDesc')" :icon="PackageOpen" />
    <DiagnosticsCard hide-title />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PackageOpen } from 'lucide-vue-next'
import PageHeader from '../components/PageHeader.vue'
import DiagnosticsCard from '../components/DiagnosticsCard.vue'

const { t } = useI18n()
</script>

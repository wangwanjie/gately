<template>
  <!-- 系统自检：与概览页的「运行自检」相同，内嵌在诊断页里，进入即运行一次 -->
  <div>
    <PageHeader :title="t('selfcheck.title')" :desc="t('selfcheck.pageDesc')" :icon="ListChecks" />
    <SelfCheck inline />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ListChecks } from 'lucide-vue-next'
import PageHeader from '../components/PageHeader.vue'
import SelfCheck from '../components/SelfCheck.vue'

const { t } = useI18n()
</script>

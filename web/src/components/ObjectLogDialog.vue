<template>
  <!-- 对象日志对话框：从对象卡片「更多 → 日志」打开，复用日志查看器，入口约束（来源、站点、监听器）以标签显示、可明确移除；
       按名称关联时提示同名、改名、删除的局限；可跳到运行日志页看完整记录 -->
  <el-dialog v-model="objectLogs.visible" :title="title" width="1000px" top="6vh" :fullscreen="isMobile" append-to-body destroy-on-close data-test="object-log-dialog">
    <template v-if="tg">
      <el-alert v-if="tg.nameMatched" type="info" :closable="false" show-icon :title="t('logx.object.nameMatched', { name: tg.scope.source ?? tg.title })" class="tip" />
      <el-alert v-if="tg.note" type="info" :closable="false" show-icon :title="tg.note" class="tip" />
      <div v-if="!tg.multi" class="links">
        <el-button size="small" link type="primary" :icon="ExternalLink" data-test="object-log-open-page" @click="openPage">{{ t('logx.object.openPage') }}</el-button>
      </div>
      <div v-if="tg.multi" class="multi-box">
        <LogMultiViewer :key="objectLogs.seq" :modules="[]" :module-label="moduleLabel" :initial="{ ...(tg.filters ?? {}), ...tg.scope }" />
      </div>
      <LogViewer v-else :key="objectLogs.seq" :url="objectLogUrl(tg.module)" :initial="{ ...(tg.filters ?? {}), ...tg.scope }" height="60vh" />
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { ExternalLink } from 'lucide-vue-next'
import { defineAsyncComponent } from 'vue'
import LogViewer from './LogViewer.vue'
import { navByModule } from '../nav'
const LogMultiViewer = defineAsyncComponent(() => import('./LogMultiViewer.vue'))
import { useFormLayout } from '../composables/useIsMobile'
import { objectLogUrl, objectLogs } from '../objectLogs'

const { t } = useI18n()
const router = useRouter()
const { isMobile } = useFormLayout()
const tg = computed(() => objectLogs.target)
const title = computed(() => (tg.value ? (tg.value.multi ? tg.value.title : t('logx.object.title', { name: tg.value.title })) : ''))
// 跨模块查看时把模块 ID 显示为导航上的名称
function moduleLabel(id: string): string {
  if (id === 'system') {
    return t('logs.system')
  }
  const n = navByModule(id)
  return n ? t(n.titleKey) : id
}

// openPage 在运行日志页查看该模块的完整记录（只带模块，关键词等条件不写进地址栏）
function openPage() {
  const m = tg.value?.module
  objectLogs.visible = false
  void router.push({ name: 'logs', query: m ? { source: m } : {} })
}
</script>

<style scoped>
.tip {
  margin-bottom: var(--g-space-4);
}
.multi-box {
  height: 60vh;
}
.links {
  display: flex;
  justify-content: flex-end;
  margin-bottom: var(--g-space-2);
}
</style>

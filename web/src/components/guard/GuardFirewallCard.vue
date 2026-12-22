<template>
  <!-- 入侵防护的防火墙状态：是否生效、封禁与拦截统计、未生效的原因与处理办法，可查看写入的规则 -->
  <div class="g-card">
    <div class="g-card-head">
      <div class="g-card-title"><Flame :size="16" />{{ t('guard.fw.title') }} <span v-if="status.firewall.version" class="g-card-desc">{{ status.firewall.version }}</span></div>
      <div class="head-actions">
        <StatusBadge v-bind="fwBadge" />
        <el-button v-if="status.firewall.active" size="small" :icon="FileCode" @click="showRules">{{ t('guard.fw.viewRules') }}</el-button>
      </div>
    </div>
    <div class="g-card-body">
      <StatTiles :items="stats" />
      <el-alert v-if="fwProblem" :type="fwProblem.type" :title="fwProblem.title" :closable="false" show-icon class="fw-alert">
        <div>{{ fwProblem.hint }}</div>
        <div v-if="status.firewall.error" class="mono err-detail">{{ status.firewall.error }}</div>
      </el-alert>
    </div>
  </div>

  <el-dialog v-model="rulesVisible" :title="status.firewall.backend === 'iptables' ? t('guard.fw.rulesTitleIpt') : t('guard.fw.rulesTitle')" width="820px" :fullscreen="isMobile">
    <pre class="rules mono">{{ rulesText }}</pre>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { FileCode, Flame } from 'lucide-vue-next'
import { api } from '../../api'
import StatusBadge, { type StatusType } from '../StatusBadge.vue'
import StatTiles from '../StatTiles.vue'
import { useIsMobile } from '../../composables/useIsMobile'
import type { GuardStatus } from './types'

const props = defineProps<{ status: GuardStatus }>()
const { t } = useI18n()
const isMobile = useIsMobile()
const rulesVisible = ref(false)
const rulesText = ref('')

const stats = computed(() => {
  const fw = props.status.firewall
  const dropped = Object.values(fw.dropped ?? {}).reduce((a, b) => a + b, 0)
  return [
    { key: 'bans', value: props.status.bans, label: t('guard.fw.activeBans') },
    { key: 'dropped', value: dropped, label: t('guard.fw.dropped') },
    { key: 'trap', value: fw.hits?.trap ?? 0, label: t('guard.fw.trapHits') },
    { key: 'scan', value: fw.hits?.scan ?? 0, label: t('guard.fw.scanHits') },
  ]
})

const fwBadge = computed((): { type: StatusType; text: string } => {
  const fw = props.status.firewall
  if (!fw.enabled) {
    return { type: 'off', text: t('guard.fw.disabled') }
  }
  if (fw.active) {
    return { type: 'running', text: t('guard.fw.active') }
  }
  // 非 Linux 与内核不支持 nf_tables 都是平台限制，无法通过配置解决，用提示色
  const platform = fw.reason === 'os' || fw.reason === 'unsupported'
  return { type: platform ? 'info' : 'warn', text: platform ? t('guard.fw.unavailable') : t('guard.fw.inactive') }
})

// fwProblem 解释防火墙未生效的原因与处理办法
const fwProblem = computed(() => {
  const st = props.status
  const fw = st.firewall
  if (fw.active) {
    return undefined
  }
  if (!fw.enabled) {
    return { type: 'info' as const, title: t('guard.fw.disabledTitle'), hint: t('guard.fw.disabledHint') }
  }
  const docker = st.platform.inDocker
  switch (fw.reason) {
    case 'os':
      return { type: 'info' as const, title: t('guard.fw.reasonOS'), hint: t('guard.fw.hintOS') }
    case 'missing':
      return { type: 'warning' as const, title: t('guard.fw.reasonMissing'), hint: docker ? t('guard.fw.hintMissingDocker') : t('guard.fw.hintMissing') }
    case 'unsupported':
      return { type: 'info' as const, title: t('guard.fw.reasonUnsupported'), hint: t('guard.fw.hintUnsupported') }
    case 'permission':
      return { type: 'warning' as const, title: t('guard.fw.reasonPermission'), hint: docker ? t('guard.fw.hintPermissionDocker') : t('guard.fw.hintPermission') }
    default:
      return { type: 'error' as const, title: t('guard.fw.reasonError'), hint: t('guard.fw.hintError') }
  }
})

async function showRules() {
  try {
    rulesText.value = (await api.get<{ rules: string }>('/api/guard/firewall/rules')).rules
    rulesVisible.value = true
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}
</script>

<style scoped>
.head-actions {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
}
.fw-alert {
  margin-top: var(--g-space-5);
}
.err-detail {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  word-break: break-all;
}
.rules {
  margin: 0;
  max-height: 65vh;
  overflow: auto;
  font-size: var(--g-fs-sm);
  white-space: pre;
}
</style>

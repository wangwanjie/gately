<template>
  <!-- 端口敲门运行状态：敲门端口、防火墙拦截与报文统计，以及当前有效的授权 -->
  <div class="g-card status-card">
    <div class="g-card-head">
      <div class="g-card-title"><Activity :size="16" />{{ t('knock.status.title') }}</div>
      <div class="head-actions">
        <el-button v-if="status.firewall.active" size="small" :icon="FileCode" @click="showRules">{{ t('knock.status.viewRules') }}</el-button>
      </div>
    </div>
    <div class="g-card-body">
      <div class="status-rows">
        <div class="status-row">
          <span class="status-label">{{ t('knock.status.listen') }}</span>
          <StatusBadge v-bind="listenBadge" />
          <span v-if="status.openStatus" class="muted">{{ status.openStatus }}</span>
        </div>
        <div class="status-row">
          <span class="status-label">{{ t('knock.status.firewall') }}</span>
          <StatusBadge v-bind="fwBadge" />
          <span v-if="status.firewall.active" class="muted mono">{{ status.firewall.backend }} · {{ status.firewall.ports.join(', ') }}</span>
        </div>
      </div>
      <el-alert v-if="listenProblem" type="error" :title="listenProblem" :closable="false" show-icon class="status-alert" />
      <el-alert v-if="fwProblem" :type="fwProblem.type" :title="fwProblem.title" :closable="false" show-icon class="status-alert">
        <div>{{ fwProblem.hint }}</div>
        <div v-if="status.firewall.error" class="mono err-detail">{{ status.firewall.error }}</div>
      </el-alert>
      <!-- iptables 后端没有 ip6tables 时只拦截 IPv4，受保护端口经 IPv6 仍可直接访问 -->
      <el-alert v-if="status.firewall.active && status.firewall.noIPv6" type="warning" :title="t('knock.status.noIPv6')" :closable="false" show-icon class="status-alert">
        <div>{{ t('knock.status.noIPv6Hint') }}</div>
      </el-alert>
      <StatTiles :items="stats" />
    </div>
  </div>

  <div class="g-card grants-card">
    <div class="g-card-head">
      <div class="g-card-title"><Unlock :size="16" />{{ t('knock.grants.title', { count: status.grants.length }) }}</div>
    </div>
    <div class="g-card-body">
      <div v-if="!status.grants.length" class="empty-hint">{{ t('knock.grants.empty') }}</div>
      <div v-else class="grants">
        <div v-for="g in status.grants" :key="g.addr + g.rule" class="grant">
          <div class="grant-main">
            <span class="mono grant-addr">{{ g.addr }}</span>
            <IpGeo :ip="g.addr" />
            <el-tag size="small" effect="plain">{{ g.ruleName || g.rule }}</el-tag>
            <el-tag v-if="g.source === 'web'" size="small" type="success" effect="plain" data-test="grant-web">{{ t('knock.grants.web') }}</el-tag>
            <el-tag v-else-if="g.identity" size="small" type="primary" effect="plain" class="ident-tag" data-test="grant-identity"><UserRound :size="12" />{{ g.identity }}</el-tag>
          </div>
          <div v-if="g.source === 'web'" class="grant-who muted" data-test="grant-who">{{ t('knock.grants.webWho', { user: g.user || '-', site: g.siteName || g.site || '-' }) }}</div>
          <div class="grant-meta">
            <span v-if="g.ports.length" class="mono">{{ g.ports.join(', ') }}</span>
            <span v-else class="muted">{{ t('knock.grants.gatelyOnly') }}</span>
            <span class="remain">{{ t('knock.grants.remain', { t: remainText(g.until) }) }}</span>
          </div>
          <!-- 撤销授权会改写防火墙，只读账号不显示 -->
          <el-popconfirm v-if="!readonly" :title="t('knock.grants.revokeConfirm')" @confirm="emit('revoke', g)">
            <template #reference>
              <el-button text size="small" type="danger" :icon="Lock" class="grant-revoke">{{ t('knock.grants.revoke') }}</el-button>
            </template>
          </el-popconfirm>
        </div>
      </div>
    </div>
  </div>

  <el-dialog v-model="rulesVisible" :title="t('knock.status.viewRules')" width="760px" :fullscreen="isMobile">
    <pre class="rules mono">{{ rulesText }}</pre>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { Activity, FileCode, Lock, Unlock, UserRound } from 'lucide-vue-next'
import { api } from '../../api'
import IpGeo from '../IpGeo.vue'
import StatusBadge, { type StatusType } from '../StatusBadge.vue'
import StatTiles from '../StatTiles.vue'
import { useIsMobile } from '../../composables/useIsMobile'
import { usePolling } from '../../composables/usePolling'
import { remainSeconds, remainUnit } from '../../knockStatus'
import type { KnockGrant, KnockStatus } from './types'

// status 为 /api/knock/status 的结果；hasEnabledRules 为是否有启用的规则（区分「只经网页放行」与「没有规则」）
const props = defineProps<{ status: KnockStatus; hasEnabledRules: boolean; readonly?: boolean }>()
const emit = defineEmits<{ revoke: [g: KnockGrant] }>()
const { t } = useI18n()
const isMobile = useIsMobile()
const rulesVisible = ref(false)
const rulesText = ref('')
// serverOffset 为服务器时间减本地时间，剩余时间按服务器时间计算；tick 每秒递增，让剩余时间刷新
const serverOffset = ref(0)
const tick = ref(0)
const ticker = usePolling(() => {
  tick.value++
}, 1000)
ticker.start()

watch(
  () => props.status.now,
  (now) => {
    serverOffset.value = new Date(now).getTime() - Date.now()
  },
  { immediate: true },
)

const stats = computed(() => [
  { key: 'accepted', value: props.status.counters.accepted, label: t('knock.status.accepted') },
  { key: 'rejected', value: props.status.counters.rejected, label: t('knock.status.rejected') },
  { key: 'dropped', value: props.status.firewall.dropped, label: t('knock.status.dropped') },
  { key: 'allowed', value: props.status.firewall.allowed, label: t('knock.status.allowed') },
])

const listenBadge = computed((): { type: StatusType; text: string } => {
  const s = props.status
  if (s.listenError) {
    return { type: 'error', text: t('knock.status.listenFailed', { port: s.port }) }
  }
  if (s.listening) {
    return { type: 'running', text: t('knock.status.listening', { port: s.port }) }
  }
  if (!s.port) {
    return { type: 'info', text: t('knock.status.udpOff') }
  }
  // 启用的规则都没有端口（只经网页登录放行）时不需要接收敲门报文
  if (props.hasEnabledRules) {
    return { type: 'info', text: t('knock.status.webOnly') }
  }
  return { type: 'off', text: t('knock.status.noRules') }
})

const listenProblem = computed(() => (props.status.listenError ? t('knock.status.listenError', { err: props.status.listenError }) : ''))

const fwBadge = computed((): { type: StatusType; text: string } => {
  const f = props.status.firewall
  if (!f.needed) {
    return { type: 'off', text: t('knock.status.fwNotNeeded') }
  }
  if (f.active) {
    return { type: 'running', text: t('knock.status.fwActive') }
  }
  return { type: 'warn', text: t('knock.status.fwInactive') }
})

const fwProblem = computed(() => {
  const f = props.status.firewall
  if (!f.needed || f.active) {
    return null
  }
  const reason = f.reason || 'error'
  return {
    type: reason === 'os' || reason === 'unsupported' ? ('info' as const) : ('warning' as const),
    title: t(`knock.reason.${reason}.title`),
    hint: t(`knock.reason.${reason}.hint`),
  }
})

// remainText 返回授权剩余时间，按服务器时间计算
function remainText(until: string) {
  void tick.value
  const r = remainUnit(remainSeconds(until, Date.now(), serverOffset.value))
  if (r.unit === 'hm') {
    return t('knock.unit.hm', { h: r.h, m: r.m })
  }
  if (r.unit === 'ms') {
    return t('knock.unit.ms', { m: r.m, s: r.s })
  }
  return t('knock.unit.s', { s: r.s })
}

async function showRules() {
  try {
    rulesText.value = (await api.get<{ rules: string }>('/api/knock/firewall/rules')).rules
    rulesVisible.value = true
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}
</script>

<style scoped>
.status-card {
  margin-bottom: var(--g-space-6);
}
.grants-card {
  margin-bottom: var(--g-space-6);
}
.head-actions {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
}
.status-rows {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-3);
  margin-bottom: var(--g-space-5);
}
.status-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.status-label {
  min-width: 96px;
  white-space: nowrap;
  flex-shrink: 0;
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-md);
}
.status-alert {
  margin-bottom: var(--g-space-5);
}
.err-detail {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  word-break: break-all;
}
.muted {
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
.empty-hint {
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-md);
}
.grants {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: var(--g-space-4);
}
/* 卡片里不再套带边框的卡片，授权条目用浅底色块 */
.grant {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-1);
  padding: var(--g-space-4) var(--g-space-5);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  min-width: 0;
}
.grant-main {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  flex-wrap: wrap;
}
.grant-addr {
  font-weight: 600;
  word-break: break-all;
}
.grant-meta {
  display: flex;
  justify-content: space-between;
  gap: var(--g-space-3);
  flex-wrap: wrap;
  font-size: var(--g-fs-sm);
}
.remain {
  color: var(--el-color-success);
  font-variant-numeric: tabular-nums;
}
.grant-revoke {
  align-self: flex-end;
}
.ident-tag :deep(.el-tag__content) {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
}
.rules {
  margin: 0;
  max-height: 65vh;
  overflow: auto;
  font-size: var(--g-fs-sm);
  white-space: pre;
}
@media (max-width: 767.98px) {
  .grants {
    grid-template-columns: 1fr;
  }
}
</style>

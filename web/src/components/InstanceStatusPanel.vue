<template>
  <!-- 实例收藏卡片中的状态：资源占用、网速与组网。内容来自对方实例，全部按纯文本显示 -->
  <div class="inst-status" data-test="instance-status">
    <div class="line">
      <StatusBadge v-if="!status" type="pending" :text="t('instances.status.loading')" />
      <StatusBadge v-else :type="level" :text="t(`instances.status.${level}`)" />
      <span v-if="online" class="sub">{{ subtitle }}</span>
    </div>
    <div v-if="status && !online" class="reason">{{ t(`instances.failure.${failureKey(status.state)}`) }}</div>
    <template v-else-if="status">
      <dl class="metrics">
        <div v-for="m in metrics" :key="m.label">
          <dt>{{ m.label }}</dt>
          <dd :title="m.title">{{ m.value }}</dd>
        </div>
      </dl>
      <div v-if="status.tunnels.length" class="tunnels">
        <StatusBadge v-for="(x, i) in status.tunnels" :key="i" :type="x.state === 'running' ? 'ok' : x.state === 'starting' ? 'pending' : 'warn'" :title="`${kindName(x.kind)} · ${x.name}`" :text="tunnelText(x)" />
      </div>
      <div v-if="denied.length" class="sub">{{ t('instances.status.noAccess', { list: denied.join(', ') }) }}</div>
      <div v-if="failed.length" class="reason">{{ t('instances.status.tunnelError', { list: failed.join(', ') }) }}</div>
      <div v-if="status.errorModules.length" class="reason">{{ t('instances.status.moduleErrors', { list: status.errorModules.map(moduleName).join(', ') }) }}</div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatBytes, formatDuration, formatRate } from '../api'
import { navByModule } from '../nav'
import StatusBadge from './StatusBadge.vue'
import { failureKey, instanceLevel, usagePercent, type InstanceStatus, type InstanceTunnel, type InstanceUsage } from '../instances'

// status 为空表示还没有取到第一次结果
const props = defineProps<{ status?: InstanceStatus }>()
const { t } = useI18n()

const online = computed(() => props.status?.state === 'online')
const level = computed(() => (props.status ? instanceLevel(props.status) : 'error'))

const subtitle = computed(() => {
  const s = props.status
  if (!s) {
    return ''
  }
  const up = s.bootTime ? t('instances.status.uptime', { time: formatDuration(Date.now() / 1000 - s.bootTime) }) : ''
  return [s.serverName, s.version, up, `${s.latencyMs} ms`].filter(Boolean).join(' · ')
})

function percent(v: number | undefined): string {
  return v === undefined ? '-' : `${Math.round(v)}%`
}

function usageTitle(u: InstanceUsage | undefined): string | undefined {
  return u ? `${formatBytes(u.used)} / ${formatBytes(u.total)}` : undefined
}

const metrics = computed(() => {
  const s = props.status
  return [
    { label: 'CPU', value: percent(s?.cpu), title: undefined },
    { label: t('instances.status.memory'), value: percent(usagePercent(s?.memory)), title: usageTitle(s?.memory) },
    { label: t('instances.status.disk'), value: percent(usagePercent(s?.disk)), title: usageTitle(s?.disk) },
    { label: t('instances.status.down'), value: formatRate(s?.rxRate), title: undefined },
    { label: t('instances.status.up'), value: formatRate(s?.txRate), title: undefined },
  ]
})

function kindName(kind: string): string {
  return kind === 'easytier' ? 'EasyTier' : 'Tailscale'
}

function tunnelText(x: InstanceTunnel): string {
  if (x.state !== 'running') {
    const key = ['starting', 'login'].includes(x.state) ? x.state : 'stopped'
    return `${kindName(x.kind)} · ${t(`instances.tunnel.${key}`)}`
  }
  // EasyTier 只报告已连上的节点，Tailscale 报告在线数与总数
  return `${kindName(x.kind)} · ${t('instances.tunnel.peers', { count: x.kind === 'easytier' ? x.total : `${x.online}/${x.total}` })}`
}

function kindsWith(access: string): string[] {
  return Object.entries(props.status?.tunnelAccess ?? {})
    .filter(([, v]) => v === access)
    .map(([k]) => kindName(k))
}
const denied = computed(() => kindsWith('forbidden'))
const failed = computed(() => kindsWith('error'))

function moduleName(id: string): string {
  const nav = navByModule(id)
  return nav ? t(nav.titleKey) : id
}
</script>

<style scoped>
.inst-status {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-3);
  padding: var(--g-space-4);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  font-size: var(--g-fs-sm);
}
.line,
.tunnels {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2);
}
.sub {
  color: var(--el-text-color-secondary);
  overflow-wrap: anywhere;
}
.reason {
  color: var(--g-text-danger);
  overflow-wrap: anywhere;
}
.metrics {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(76px, 1fr));
  gap: var(--g-space-3);
  margin: 0;
}
.metrics dt {
  color: var(--el-text-color-secondary);
}
.metrics dd {
  margin: 0;
  font-size: var(--g-fs-base);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
</style>

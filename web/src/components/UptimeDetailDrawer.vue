<template>
  <el-drawer v-model="visible" :title="monitor?.name ?? ''" :size="isMobile ? '100%' : '560px'" destroy-on-close>
    <div v-if="monitor" class="detail">
      <div class="head">
        <StatusBadge :type="badgeType(monitor.status.state)" :text="stateText(monitor.status.state)" />
        <span class="mono target">{{ monitor.target }}</span>
      </div>
      <div class="stats">
        <div class="stat"><div class="k">{{ t('uptime.uptime24h') }}</div><div class="v">{{ formatPercent(monitor.status.uptime24h) }}</div></div>
        <div class="stat"><div class="k">{{ t('uptime.latency') }}</div><div class="v">{{ formatMs(monitor.status.latencyMs) }}</div></div>
        <div class="stat"><div class="k">{{ t('uptime.avgLatency') }}</div><div class="v">{{ avgLatency }}</div></div>
        <div class="stat"><div class="k">{{ t('uptime.checks24h') }}</div><div class="v">{{ monitor.status.checks24h ?? '-' }}</div></div>
      </div>
      <div class="toolbar">
        <RangeSwitch v-model="range" size="small" :options="rangeOptions" @change="load" />
        <router-link class="link" :to="timelineLink(monitor.key)" @click="visible = false">{{ t('uptime.viewTimeline') }}</router-link>
      </div>
      <div v-loading="loading" class="chart-box">
        <LoadError v-if="loadError" compact :error="loadError" @retry="load" />
        <template v-else-if="chart.count">
          <svg class="chart" :viewBox="`0 0 ${W} ${H}`" preserveAspectRatio="none" role="img" :aria-label="t('uptime.latencyChart')">
            <rect v-for="(x, i) in chart.maints" :key="'m' + i" :x="x - 1" y="0" width="2" :height="H" class="maint" />
            <path :d="chart.line" class="line" fill="none" vector-effect="non-scaling-stroke" stroke-linejoin="round" />
            <line v-for="(x, i) in chart.fails" :key="'f' + i" :x1="x" :x2="x" :y1="H - 14" :y2="H" class="fail" vector-effect="non-scaling-stroke" />
          </svg>
          <div class="axis"><span>{{ t('uptime.chartMax', { ms: formatMs(chart.max) }) }}</span><span>{{ t('uptime.chartCount', { count: chart.count }) }}</span></div>
        </template>
        <EmptyState v-else-if="!loading" size="sm" :icon="Activity" :title="t('uptime.noSamples')" />
      </div>
      <div class="legend">
        <span><i class="sw line-sw" />{{ t('uptime.legendOk') }}</span>
        <span><i class="sw fail-sw" />{{ t('uptime.legendFail') }}</span>
        <span><i class="sw maint-sw" />{{ t('uptime.legendMaint') }}</span>
      </div>
      <p v-if="truncated" class="form-help">{{ t('uptime.samplesTruncated') }}</p>

      <h4>{{ t('uptime.recentFailures') }}</h4>
      <EmptyState v-if="!failures.length" size="sm" :icon="ShieldCheck" :title="t('uptime.noFailures')" />
      <ul v-else class="fails">
        <li v-for="(s, i) in failures" :key="i">
          <span class="mono when">{{ when(s.t) }}</span>
          <el-tag v-if="s.code" size="small" type="danger" effect="plain">{{ s.code }}</el-tag>
          <el-tag v-if="s.m" size="small" type="info" effect="plain">{{ t('uptime.inMaintenance') }}</el-tag>
          <span class="err">{{ s.err || t('uptime.noReason') }}</span>
        </li>
      </ul>
    </div>
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '../api'
import StatusBadge from './StatusBadge.vue'
import LoadError from './LoadError.vue'
import EmptyState from './EmptyState.vue'
import RangeSwitch from './RangeSwitch.vue'
import { Activity, ShieldCheck } from 'lucide-vue-next'
import { useIsMobile } from '../composables/useIsMobile'
import { formatInZone } from '../timeline'
import { formatMs, formatPercent, latencyChart, timelineLink, type MonitorState, type MonitorView, type Sample } from '../uptime'
import type { StatusType } from './StatusBadge.vue'

const props = defineProps<{ monitor: MonitorView | null; timezone: string; offset: string }>()
const visible = defineModel<boolean>({ default: false })
const { t, locale } = useI18n()
const isMobile = useIsMobile()
const W = 600
const H = 140

const range = ref<'1h' | '24h' | '7d'>('24h')
// 时间范围选项：手机上显示为下拉（RangeSwitch）
const rangeOptions = computed(() => [
  { value: '1h', label: t('timeline.range1h') },
  { value: '24h', label: t('timeline.range24h') },
  { value: '7d', label: t('timeline.range7d') },
])
const samples = ref<Sample[]>([])
const truncated = ref(false)
const loading = ref(false)
const loadError = ref('')
let seq = 0

const SPAN: Record<string, number> = { '1h': 3600e3, '24h': 86400e3, '7d': 7 * 86400e3 }

const chart = computed(() => latencyChart(samples.value, W, H))
const failures = computed(() => samples.value.filter((s) => !s.ok).slice(-20).reverse())
const avgLatency = computed(() => {
  const ok = samples.value.filter((s) => s.ok)
  return ok.length ? formatMs(ok.reduce((n, s) => n + s.ms, 0) / ok.length) : '-'
})

function badgeType(s: MonitorState): StatusType {
  switch (s) {
    case 'up':
      return 'ok'
    case 'down':
      return 'error'
    case 'paused':
      return 'warn'
    case 'disabled':
      return 'off'
    default:
      return 'pending'
  }
}

function stateText(s: MonitorState): string {
  switch (s) {
    case 'up':
      return t('uptime.state.up')
    case 'down':
      return t('uptime.state.down')
    case 'paused':
      return t('uptime.state.paused')
    case 'disabled':
      return t('uptime.state.disabled')
    default:
      return t('uptime.state.pending')
  }
}

function when(v: string | number): string {
  const ms = typeof v === 'number' ? (v < 1e12 ? v * 1000 : v) : v
  return formatInZone(ms, props.timezone, props.offset, locale.value)
}

async function load() {
  if (!props.monitor) {
    return
  }
  const my = ++seq
  loading.value = true
  try {
    const now = Date.now()
    const qs = new URLSearchParams({ from: new Date(now - SPAN[range.value]).toISOString(), to: new Date(now).toISOString(), limit: '1000' })
    const res = await api.get<{ samples: Sample[]; truncated: boolean }>(`/api/uptime/monitors/${props.monitor.key}/samples?${qs.toString()}`)
    if (my === seq) {
      samples.value = res.samples ?? []
      truncated.value = !!res.truncated
      loadError.value = ''
    }
  } catch (e) {
    if (my === seq) {
      loadError.value = errorText(e)
    }
  } finally {
    if (my === seq) {
      loading.value = false
    }
  }
}

watch(
  () => [visible.value, props.monitor?.key],
  () => {
    if (visible.value && props.monitor) {
      samples.value = []
      load()
    }
  },
)
</script>

<style scoped>
.head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3) var(--g-space-5);
  margin-bottom: var(--g-space-5);
}
.target {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  word-break: break-all;
}
.stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--g-space-3);
  margin-bottom: var(--g-space-5);
}
.stat {
  padding: var(--g-space-3) var(--g-space-4);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
}
.stat .k {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.stat .v {
  margin-top: var(--g-space-0);
  font-size: var(--g-fs-base);
  font-weight: 600;
}
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-3);
  margin-bottom: var(--g-space-3);
}
.link {
  font-size: var(--g-fs-md);
  color: var(--el-color-primary);
}
.chart-box {
  min-height: 100px;
}
.chart {
  display: block;
  width: 100%;
  height: 140px;
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-lighter);
}
.chart .line {
  stroke: var(--el-color-primary);
  stroke-width: 1.6;
}
.chart .fail {
  stroke: var(--el-color-danger);
  stroke-width: 2;
}
.chart .maint {
  fill: var(--el-text-color-placeholder);
  opacity: 0.35;
}
.axis {
  display: flex;
  justify-content: space-between;
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-1) var(--g-space-5);
  margin-top: var(--g-space-2);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.sw {
  display: inline-block;
  width: 12px;
  height: 3px;
  margin-right: var(--g-space-1);
  vertical-align: middle;
  border-radius: 2px;
}
.line-sw {
  background: var(--el-color-primary);
}
.fail-sw {
  background: var(--el-color-danger);
}
.maint-sw {
  background: var(--el-text-color-placeholder);
}
h4 {
  margin: var(--g-space-6) 0 var(--g-space-3);
  font-size: var(--g-fs-base);
}
.fails {
  list-style: none;
  margin: 0;
  padding: 0;
}
.fails li {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-1) var(--g-space-3);
  padding: var(--g-space-2) 0;
  border-bottom: 1px solid var(--g-border);
  font-size: var(--g-fs-md);
}
.when {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.err {
  min-width: 0;
  flex: 1 1 200px;
  word-break: break-all;
}
@media (max-width: 767.98px) {
  .stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>

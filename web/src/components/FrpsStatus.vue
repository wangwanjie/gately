<template>
  <el-dialog v-model="visible" :title="t('frpStatus.title', { name })" width="1100px" :fullscreen="isMobile" append-to-body @closed="stop">
    <div v-if="data?.error" class="err" data-test="frps-status-error">{{ data.error }}</div>
    <div class="stats">
      <div class="stat">
        <div class="stat-label">{{ t('frpStatus.clients') }}</div>
        <div class="stat-value">{{ data?.running && !data.error ? data.clients : '-' }}</div>
      </div>
      <div class="stat">
        <div class="stat-label">{{ t('frpStatus.proxies') }}</div>
        <div class="stat-value">{{ data?.running && !data.error ? data.proxies : '-' }}</div>
      </div>
      <div class="stat">
        <div class="stat-label">{{ t('frpStatus.curConns') }}</div>
        <div class="stat-value">{{ data?.running && !data.error ? data.curConns : '-' }}</div>
      </div>
      <div class="stat">
        <div class="stat-label">{{ t('frpStatus.recentConns') }}</div>
        <div class="stat-value">{{ recentTotal }}</div>
      </div>
      <div class="stat">
        <div class="stat-label">{{ t('frpStatus.totalTraffic') }}</div>
        <div class="stat-value small mono">{{ t('frpStatus.trafficInOut', { in: formatBytes(data?.totalTrafficIn ?? 0), out: formatBytes(data?.totalTrafficOut ?? 0) }) }}</div>
      </div>
      <span class="meta refresh">{{ data?.version ? `frps ${data.version} · ` : '' }}{{ t('frpStatus.autoRefresh') }}</span>
    </div>

    <div class="chart">
      <div class="chart-title">{{ t('frpStatus.chartTitle') }}</div>
      <TrendChart :times="times" :series="series" :from="times[0]" :to="times[times.length - 1]" :height="isMobile ? 100 : 120" :format="intText" :empty-text="t('frpStatus.noConns')" />
    </div>

    <el-tabs v-model="tab">
      <el-tab-pane :label="t('frpStatus.proxyTab', { count: data?.proxyList.length ?? 0 })" name="proxies">
        <div class="toolbar">
          <el-input v-model="query" :placeholder="t('frpStatus.searchPlaceholder')" clearable size="small" class="search" :prefix-icon="Search" />
          <el-checkbox v-model="onlineOnly" size="small">{{ t('frpStatus.onlineOnly') }}</el-checkbox>
        </div>
        <!-- 手机上用卡片列表，避免宽表格横向滚动 -->
        <div v-if="isMobile" class="cards">
          <div v-if="!rows.length" class="meta empty">{{ emptyText }}</div>
          <div v-for="p in rows" :key="p.name" class="pcard" data-test="frps-proxy-card">
            <div class="pcard-head">
              <span class="pname">{{ p.name }}</span>
              <el-tag size="small" type="info">{{ p.type }}</el-tag>
              <StatusBadge v-bind="proxyBadge(p)" />
            </div>
            <div class="pcard-grid">
              <Field :label="t('frpStatus.entry')" mono>{{ entryText(p) || '-' }}</Field>
              <Field :label="t('frpStatus.curConns')" mono>{{ p.status ? p.curConns : '-' }}</Field>
              <Field :label="t('frpStatus.minuteHour')" mono>{{ p.conns ? `${p.conns.lastMinute} / ${p.conns.recent}` : '-' }}</Field>
              <Field :label="t('frpStatus.todayTraffic')" mono>{{ trafficText(p) }}</Field>
              <Field v-if="p.lastStartTime" :label="t('frpStatus.onlineSince')" mono>{{ p.lastStartTime }}</Field>
              <Field :label="t('frpStatus.sources')" wide>
                <SourceList :sources="p.conns?.sources ?? []" :limit="expanded[p.name] ? 0 : 3" :empty="sourceEmpty(p)" @more="expanded[p.name] = true" />
              </Field>
            </div>
          </div>
        </div>
        <el-table v-else :data="rows" size="small" :empty-text="emptyText" max-height="440" row-key="name" data-test="frps-proxy-table">
          <el-table-column :label="t('frpStatus.proxyName')" min-width="150">
            <template #default="{ row }">
              <div class="pname">{{ row.name }}</div>
              <div class="meta">
                <el-tag size="small" type="info">{{ row.type }}</el-tag>
                <span v-if="row.clientVersion" class="ver">frpc {{ row.clientVersion }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column :label="t('common.status')" width="86">
            <template #default="{ row }"><StatusBadge v-bind="proxyBadge(row)" /></template>
          </el-table-column>
          <el-table-column :label="t('frpStatus.entry')" min-width="120">
            <template #default="{ row }">
              <div class="mono ellipsis" :title="entryText(row)">{{ entryText(row) || '-' }}</div>
            </template>
          </el-table-column>
          <el-table-column :label="t('frpStatus.curConns')" width="78" align="right">
            <template #default="{ row }"><b class="mono">{{ row.status ? row.curConns : '-' }}</b></template>
          </el-table-column>
          <el-table-column :label="t('frpStatus.minuteHour')" width="100" align="right">
            <template #default="{ row }">
              <span class="mono">{{ row.conns ? `${row.conns.lastMinute} / ${row.conns.recent}` : '-' }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="t('frpStatus.todayTraffic')" width="120">
            <template #default="{ row }">
              <template v-if="row.status">
                <div class="mono">↓ {{ formatBytes(row.todayTrafficIn) }}</div>
                <div class="mono meta">↑ {{ formatBytes(row.todayTrafficOut) }}</div>
              </template>
              <template v-else>-</template>
            </template>
          </el-table-column>
          <el-table-column :label="t('frpStatus.sources')" min-width="240">
            <template #default="{ row }">
              <SourceList :sources="row.conns?.sources ?? []" :limit="expanded[row.name] ? 0 : 3" :empty="sourceEmpty(row)" @more="expanded[row.name] = true" />
            </template>
          </el-table-column>
          <el-table-column :label="t('frpStatus.onlineSince')" width="120">
            <template #default="{ row }">
              <div class="mono">{{ row.lastStartTime || '-' }}</div>
              <div v-if="row.status === 'offline' && row.lastCloseTime" class="meta mono" :title="t('frpStatus.offlineAt')">{{ row.lastCloseTime }}</div>
            </template>
          </el-table-column>
        </el-table>
        <div class="meta note">{{ t('frpStatus.sourcesHelp') }}</div>
      </el-tab-pane>

      <el-tab-pane :label="t('frpStatus.clientTab', { count: data?.clientList.length ?? 0 })" name="clients">
        <div v-if="data && data.running && !data.error && !data.clientsSupported" class="meta note">{{ t('frpStatus.clientsUnsupported') }}</div>
        <div v-if="isMobile" class="cards">
          <div v-if="!data?.clientList.length" class="meta empty">{{ t('frpStatus.noClients') }}</div>
          <div v-for="(c, i) in data?.clientList ?? []" :key="c.runId || i" class="pcard" data-test="frps-client-card">
            <div class="pcard-head">
              <span class="pname">{{ c.hostname || '-' }}</span>
              <StatusBadge :type="c.online ? 'running' : 'off'" :text="c.online ? t('frpStatus.online') : t('frpStatus.offline')" />
            </div>
            <div class="pcard-grid">
              <Field :label="t('frpStatus.clientIp')" mono wide>
                <span>{{ c.clientIp || '-' }}</span>
                <IpGeo v-if="c.clientIp" :ip="c.clientIp" class="geo" />
              </Field>
              <Field v-if="c.user" :label="t('frp.user')" mono>{{ c.user }}</Field>
              <Field :label="t('frpStatus.version')" mono>{{ c.version || '-' }}</Field>
              <Field :label="c.online ? t('frpStatus.connectedAt') : t('frpStatus.disconnectedAt')" mono>{{ timeText(c.online ? c.lastConnectedAt : c.disconnectedAt) }}</Field>
            </div>
          </div>
        </div>
        <el-table v-else :data="data?.clientList ?? []" size="small" :empty-text="t('frpStatus.noClients')" max-height="440" data-test="frps-client-table">
          <el-table-column :label="t('frpStatus.hostname')" min-width="140">
            <template #default="{ row }">
              <div>{{ row.hostname || '-' }}</div>
              <div v-if="row.user" class="meta mono">{{ t('frp.user') }}: {{ row.user }}</div>
            </template>
          </el-table-column>
          <el-table-column :label="t('common.status')" width="86">
            <template #default="{ row }"><StatusBadge :type="row.online ? 'running' : 'off'" :text="row.online ? t('frpStatus.online') : t('frpStatus.offline')" /></template>
          </el-table-column>
          <el-table-column :label="t('frpStatus.clientIp')" min-width="180">
            <template #default="{ row }">
              <span class="mono">{{ row.clientIp || '-' }}</span>
              <IpGeo v-if="row.clientIp" :ip="row.clientIp" class="geo" />
            </template>
          </el-table-column>
          <el-table-column :label="t('frpStatus.version')" width="90">
            <template #default="{ row }"><span class="mono">{{ row.version || '-' }}</span></template>
          </el-table-column>
          <el-table-column :label="t('frpStatus.firstConnectedAt')" width="160">
            <template #default="{ row }"><span class="mono">{{ timeText(row.firstConnectedAt) }}</span></template>
          </el-table-column>
          <el-table-column :label="t('frpStatus.lastChange')" width="170">
            <template #default="{ row }">
              <div class="mono">{{ timeText(row.online ? row.lastConnectedAt : row.disconnectedAt) }}</div>
              <div class="meta">{{ row.online ? t('frpStatus.connectedAt') : t('frpStatus.disconnectedAt') }}</div>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Search } from 'lucide-vue-next'
import { api, errorText, formatBytes } from '../api'
import { useFormLayout } from '../composables/useIsMobile'
import Field from './Field.vue'
import IpGeo from './IpGeo.vue'
import StatusBadge, { type StatusType } from './StatusBadge.vue'
import TrendChart, { type TrendSeries } from './TrendChart.vue'
import SourceList, { type ConnSource } from './FrpsSourceList.vue'

// 与后端 frp.ServerStatus 一致
interface ProxyConns {
  total: number
  lastMinute: number
  recent: number
  last: string
  // minutes 为最近 60 分钟每分钟的连接数，第一个对应 timelineStart
  minutes: number[]
  sources: ConnSource[]
}
interface ProxyStatus {
  name: string
  type: string
  // status 为 online、offline；frps 中已没有、只剩连接统计的代理为空
  status: string
  user?: string
  remotePort?: number
  domains?: string[]
  clientVersion?: string
  curConns: number
  todayTrafficIn: number
  todayTrafficOut: number
  lastStartTime?: string
  lastCloseTime?: string
  conns?: ProxyConns
}
interface ClientStatus {
  user?: string
  clientId?: string
  runId?: string
  version?: string
  hostname?: string
  clientIp?: string
  online: boolean
  firstConnectedAt?: number
  lastConnectedAt?: number
  disconnectedAt?: number
}
interface ServerStatus {
  running: boolean
  error?: string
  version?: string
  clients: number
  proxies: number
  curConns: number
  totalTrafficIn: number
  totalTrafficOut: number
  proxyList: ProxyStatus[]
  clientList: ClientStatus[]
  clientsSupported: boolean
  timelineStart: number
}

const { t } = useI18n()
const { isMobile } = useFormLayout()
const visible = ref(false)
const name = ref('')
const tab = ref('proxies')
const query = ref('')
const onlineOnly = ref(false)
const data = ref<ServerStatus>()
// expanded 记录展开了全部来源的代理
const expanded = reactive<Record<string, boolean>>({})
let key = ''
let timer: number | undefined
// seq 丢弃过期的响应：弹窗重开后，先发出的慢请求不能覆盖新实例的结果
let seq = 0

const rows = computed(() => {
  const q = query.value.trim().toLowerCase()
  return (data.value?.proxyList ?? []).filter((p) => {
    if (onlineOnly.value && p.status !== 'online') {
      return false
    }
    if (!q) {
      return true
    }
    const hay = [p.name, p.type, String(p.remotePort ?? ''), ...(p.domains ?? []), ...(p.conns?.sources ?? []).map((s) => s.ip)]
    return hay.join('\n').toLowerCase().includes(q)
  })
})

const emptyText = computed(() => {
  if (!data.value) {
    return t('common.loading')
  }
  return data.value.proxyList.length ? t('frpStatus.noMatch') : t('frpStatus.noProxies')
})

// 横轴为最近 60 分钟，每分钟一个点
const times = computed(() => {
  const start = data.value?.timelineStart ?? Math.floor(Date.now() / 60000) * 60 - 59 * 60
  return Array.from({ length: 60 }, (_, i) => start + i * 60)
})

const chartColors = ['var(--el-color-primary)', 'var(--g-chart-2)', 'var(--el-color-success)', 'var(--el-color-warning)']

// 图表画全部代理的合计，再加上最近一小时连接最多的 3 个代理
const series = computed<TrendSeries[]>(() => {
  const list = (data.value?.proxyList ?? []).filter((p) => p.conns && p.conns.recent > 0)
  if (!list.length) {
    return []
  }
  const total = new Array<number>(60).fill(0)
  for (const p of list) {
    p.conns!.minutes.forEach((v, i) => {
      total[i] += v
    })
  }
  const out: TrendSeries[] = [{ name: t('frpStatus.allProxies'), color: chartColors[0], values: total }]
  const top = [...list].sort((a, b) => b.conns!.recent - a.conns!.recent).slice(0, 3)
  // 只有一个代理有连接时合计与它相同，不重复画
  if (list.length > 1) {
    top.forEach((p, i) => out.push({ name: p.name, color: chartColors[i + 1], values: p.conns!.minutes }))
  }
  return out
})

const recentTotal = computed(() => (data.value?.proxyList ?? []).reduce((n, p) => n + (p.conns?.recent ?? 0), 0))

function intText(v: number) {
  return v.toFixed(0)
}

function proxyBadge(p: ProxyStatus): { type: StatusType; text: string } {
  if (p.status === 'online') {
    return { type: 'running', text: t('frpStatus.online') }
  }
  if (p.status === 'offline') {
    return { type: 'off', text: t('frpStatus.offline') }
  }
  return { type: 'info', text: t('frpStatus.unknown') }
}

// entryText 为访问入口：tcp / udp 的远程端口，http / https 的域名
function entryText(p: ProxyStatus) {
  if (p.remotePort) {
    return String(p.remotePort)
  }
  return (p.domains ?? []).join(', ')
}

function trafficText(p: ProxyStatus) {
  if (!p.status) {
    return '-'
  }
  return `↓ ${formatBytes(p.todayTrafficIn)} · ↑ ${formatBytes(p.todayTrafficOut)}`
}

// sourceEmpty 为没有来源记录时的说明：非 tcp 代理不统计
function sourceEmpty(p: ProxyStatus) {
  return p.type === 'tcp' ? t('frpStatus.noSources') : t('frpStatus.sourcesTcpOnly')
}

function timeText(sec?: number) {
  if (!sec) {
    return '-'
  }
  const d = new Date(sec * 1000)
  return d.toDateString() === new Date().toDateString() ? d.toLocaleTimeString() : d.toLocaleString()
}

async function load() {
  const my = ++seq
  try {
    const v = await api.get<ServerStatus>(`/api/frp/servers/${encodeURIComponent(key)}/status`)
    if (my === seq && visible.value) {
      data.value = v
    }
  } catch (e) {
    if (my === seq && visible.value) {
      data.value = { ...(data.value ?? emptyStatus()), error: errorText(e) }
    }
  }
}

function emptyStatus(): ServerStatus {
  return { running: false, clients: 0, proxies: 0, curConns: 0, totalTrafficIn: 0, totalTrafficOut: 0, proxyList: [], clientList: [], clientsSupported: false, timelineStart: 0 }
}

// schedule 每 5 秒刷新一次；上一次请求结束后才安排下一次，避免慢网络下请求堆积；标签页在后台时跳过
function schedule() {
  window.clearTimeout(timer)
  timer = window.setTimeout(async () => {
    if (!visible.value) {
      return
    }
    if (!document.hidden) {
      await load()
    }
    if (visible.value && timer !== undefined) {
      schedule()
    }
  }, 5000)
}

function stop() {
  window.clearTimeout(timer)
  timer = undefined
}

// 对话框开着时离开页面（后退、侧滑返回）组件直接卸载，不会触发 @closed，这里停止轮询
onBeforeUnmount(() => {
  visible.value = false
  stop()
})

function open(serverKey: string, serverName: string) {
  key = serverKey
  name.value = serverName
  data.value = undefined
  query.value = ''
  onlineOnly.value = false
  tab.value = 'proxies'
  for (const k of Object.keys(expanded)) {
    delete expanded[k]
  }
  visible.value = true
  load()
  schedule()
}

defineExpose({ open })
</script>

<style scoped>
.err {
  margin-bottom: var(--g-space-4);
  padding: var(--g-space-3) var(--g-space-5);
  border-radius: var(--g-radius-sm);
  font-size: var(--g-fs-md);
  color: var(--el-color-danger);
  background: var(--el-color-danger-light-9);
}
.stats {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: var(--g-space-4) var(--g-space-8);
  margin-bottom: var(--g-space-5);
}
.stat-label {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.stat-value {
  font-size: var(--g-fs-xl);
  font-weight: 600;
  line-height: 1.4;
  font-variant-numeric: tabular-nums;
}
.stat-value.small {
  font-size: var(--g-fs-md);
  font-weight: 500;
  line-height: 28px;
}
.refresh {
  margin-left: auto;
}
.chart {
  margin-bottom: var(--g-space-1);
}
.chart-title {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  margin-bottom: var(--g-space-1);
}
.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-5);
  margin-bottom: var(--g-space-3);
}
.search {
  width: 240px;
}
.meta {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.note {
  margin-top: var(--g-space-3);
  line-height: 1.5;
}
.pname {
  font-weight: 500;
  word-break: break-all;
}
.ver {
  margin-left: var(--g-space-2);
}
.ellipsis {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.geo {
  margin-left: var(--g-space-2);
}
.cards {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-4);
}
.empty {
  text-align: center;
  padding: var(--g-space-8) 0;
}
.pcard {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--g-radius-sm);
  padding: var(--g-space-4) var(--g-space-5);
}
.pcard-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  margin-bottom: var(--g-space-3);
}
.pcard-head .pname {
  flex: 1 1 auto;
  min-width: 0;
}
.pcard-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--g-space-3) var(--g-space-5);
}
@media (max-width: 767px) {
  .search {
    width: 100%;
  }
  .refresh {
    margin-left: 0;
    width: 100%;
  }
}
</style>

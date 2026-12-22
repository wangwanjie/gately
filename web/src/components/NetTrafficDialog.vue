<template>
  <el-dialog v-model="visible" :title="t('netTraffic.title')" width="760px" :fullscreen="isMobile" append-to-body>
    <el-alert v-if="data && !data.supported" type="info" :closable="false" show-icon class="tip" :title="t('netTraffic.unsupported')" />
    <el-alert v-else-if="data && !data.enabled" type="warning" :closable="false" show-icon class="tip" :title="t('netTraffic.disabled')" />
    <el-alert v-if="data?.error" type="error" :closable="false" show-icon class="tip" :title="t('netTraffic.saveError', { error: data.error })" />

    <div class="toolbar">
      <el-select v-model="days" size="small" class="f-days" :disabled="!!date" @change="load">
        <el-option v-for="n in dayOptions" :key="n" :label="t('netTraffic.lastDays', { n })" :value="n" />
      </el-select>
      <el-date-picker
        v-model="date"
        type="date"
        size="small"
        value-format="YYYY-MM-DD"
        class="f-date"
        :placeholder="t('netTraffic.pickDay')"
        :disabled-date="disabledDate"
        @change="load"
      />
      <el-select v-if="(data?.nics.length ?? 0) > 1 || nic" v-model="nic" size="small" class="f-nic" clearable :placeholder="t('netTraffic.allNics')" @change="load">
        <el-option v-for="n in data?.nics ?? []" :key="n.name" :label="n.name" :value="n.name" />
      </el-select>
      <el-button v-if="date" size="small" :icon="ArrowLeft" @click="backToDaily">{{ t('netTraffic.backToDays') }}</el-button>
      <el-button size="small" :icon="RefreshCw" :loading="loading" @click="load">{{ t('common.refresh') }}</el-button>
    </div>

    <div class="summary">
      <div class="tile">
        <span class="dot rx" /><ArrowDown :size="14" />
        <div>
          <div class="val">{{ formatBytes(data?.rx ?? 0) }}</div>
          <div class="sub">{{ t('netTraffic.received') }}</div>
        </div>
      </div>
      <div class="tile">
        <span class="dot tx" /><ArrowUp :size="14" />
        <div>
          <div class="val">{{ formatBytes(data?.tx ?? 0) }}</div>
          <div class="sub">{{ t('netTraffic.sent') }}</div>
        </div>
      </div>
      <div class="tile">
        <div>
          <div class="val">{{ peak ? labelOf(peak) : '-' }}</div>
          <div class="sub">{{ peak ? t('netTraffic.peak', { size: formatBytes(peak.rx + peak.tx) }) : t('netTraffic.peakNone') }}</div>
        </div>
      </div>
    </div>

    <div v-loading="loading" class="chart-wrap">
      <div class="detail">
        <template v-if="shown">
          <b>{{ labelOf(shown) }}</b>
          <span class="rx"><ArrowDown :size="12" />{{ formatBytes(shown.rx) }}</span>
          <span class="tx"><ArrowUp :size="12" />{{ formatBytes(shown.tx) }}</span>
        </template>
        <span v-else class="muted">{{ data?.mode === 'daily' ? t('netTraffic.clickHint') : '' }}</span>
      </div>
      <div class="scroller">
        <div class="inner" :style="{ minWidth: points.length * minBar + 'px' }">
          <div class="bars" role="list">
            <button
              v-for="(p, i) in points"
              :key="p.label"
              type="button"
              role="listitem"
              class="bar"
              :class="{ on: i === hover, empty: !p.rx && !p.tx }"
              :title="tip(p)"
              :aria-label="tip(p)"
              @mouseenter="hover = i"
              @mouseleave="hover = -1"
              @focus="hover = i"
              @blur="hover = -1"
              @click="pick(p)"
            >
              <span class="stack" :style="{ height: pct(p.rx + p.tx) }">
                <span class="seg tx" :style="{ flexGrow: p.tx }" />
                <span class="seg rx" :style="{ flexGrow: p.rx }" />
              </span>
            </button>
          </div>
          <div class="axis">
            <span v-for="(a, i) in axis" :key="i">{{ a }}</span>
          </div>
        </div>
      </div>
      <div v-if="data && !loading && !hasData" class="empty">{{ t('netTraffic.empty') }}</div>
    </div>

    <div v-if="(data?.nics.length ?? 0) > 0" class="nics">
      <span v-for="n in data?.nics ?? []" :key="n.name" class="nic" :class="{ on: nic === n.name }">
        <b>{{ n.name }}</b>
        <ArrowDown :size="11" />{{ formatBytes(n.rx) }}
        <ArrowUp :size="11" />{{ formatBytes(n.tx) }}
      </span>
    </div>

    <!-- 记录开关与保留天数：原在设置页「网络与运行」，放到查看流量的地方就近修改，仅管理员可改 -->
    <div v-if="isAdmin && data?.supported && cfg" class="cfg" data-test="nettraffic-settings">
      <span class="cfg-item">
        {{ t('settings.runtime.netTraffic') }}
        <el-switch v-model="cfg.enabled" size="small" :loading="cfgSaving" @change="saveCfg" />
      </span>
      <span v-if="cfg.enabled" class="cfg-item">
        {{ t('settings.runtime.netTrafficDays') }}
        <el-input-number v-model="cfg.days" size="small" :min="0" :max="365" controls-position="right" class="cfg-days" @change="saveCfg" />
      </span>
      <span class="cfg-help">{{ t('settings.runtime.netTrafficDaysHelp') }}</span>
    </div>

    <div class="note">
      <div>{{ t('netTraffic.scope') }}</div>
      <div v-if="data?.since">{{ t('netTraffic.since', { time: new Date(data.since * 1000).toLocaleString(), days: data.days, size: formatBytes(data.fileBytes) }) }}</div>
    </div>

    <template #footer>
      <el-button type="danger" text :icon="Trash2" :disabled="!hasAny" @click="clear">{{ t('netTraffic.clear') }}</el-button>
      <el-button @click="visible = false">{{ t('common.close') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowDown, ArrowLeft, ArrowUp, RefreshCw, Trash2 } from 'lucide-vue-next'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, errorText, formatBytes, type SystemSettings } from '../api'
import { sessionRole } from '../nav'
import { patchSystemSettings } from '../systemSettings'
import { useFormLayout } from '../composables/useIsMobile'

interface Point {
  label: string
  rx: number
  tx: number
}
interface View {
  enabled: boolean
  supported: boolean
  days: number
  fileBytes: number
  error?: string
  mode: 'daily' | 'hourly'
  date?: string
  points: Point[]
  rx: number
  tx: number
  nics: { name: string; rx: number; tx: number }[]
  since?: number
}

const { t } = useI18n()
const { isMobile } = useFormLayout()
const visible = ref(false)
const loading = ref(false)
const data = ref<View>()
const dayOptions = [7, 30, 90, 180, 365]
const days = ref(30)
// date 非空时查看当天每小时，为空时查看最近 days 天
const date = ref<string | null>(null)
const nic = ref('')
const hover = ref(-1)
// 每根柱子（含间隔）的最小宽度，天数多时窄屏横向滚动
const minBar = 6

const points = computed(() => data.value?.points ?? [])
const hasData = computed(() => points.value.some((p) => p.rx || p.tx))
// 清空按钮：有任何记录（不限当前范围）时可用
const hasAny = computed(() => !!data.value?.since)
const peak = computed(() => {
  let best: Point | undefined
  for (const p of points.value) {
    if (p.rx + p.tx > (best ? best.rx + best.tx : 0)) {
      best = p
    }
  }
  return best
})
const shown = computed(() => (hover.value >= 0 ? points.value[hover.value] : undefined))
// 横轴只标首、中、尾（按小时时标 0、6、12、18、23 点）
const axis = computed(() => {
  const ps = points.value
  if (!ps.length) {
    return []
  }
  if (data.value?.mode === 'hourly') {
    return ['00', '06', '12', '18', '23']
  }
  const short = (l: string) => l.slice(5)
  return ps.length > 6 ? [short(ps[0].label), short(ps[Math.floor((ps.length - 1) / 2)].label), short(ps[ps.length - 1].label)] : [short(ps[0].label), short(ps[ps.length - 1].label)]
})

const peakTotal = computed(() => (peak.value ? peak.value.rx + peak.value.tx : 0))
// 有流量的柱子至少显示一小段，避免和没有流量的分不清
function pct(n: number): string {
  if (!n || !peakTotal.value) {
    return '0'
  }
  return Math.max(4, (n / peakTotal.value) * 100) + '%'
}
// 按小时查看时标签为两位小时数，显示成 HH:00
function labelOf(p: Point): string {
  return data.value?.mode === 'hourly' ? `${p.label}:00` : p.label
}
function tip(p: Point): string {
  return t('netTraffic.tip', { label: labelOf(p), rx: formatBytes(p.rx), tx: formatBytes(p.tx) })
}

// 不能选未来的日期；后端按服务器时区划分日期，浏览器与服务器时区可能不同，多放宽一天（未来的日期只会是空数据）
function disabledDate(d: Date): boolean {
  return d.getTime() > Date.now() + 86400000
}

// seq 为请求序号：快速切换天数、日期或网卡时只采用最后一次请求的结果，避免晚到的旧响应覆盖新状态
let seq = 0

async function load() {
  const my = ++seq
  loading.value = true
  hover.value = -1
  try {
    const q = new URLSearchParams()
    if (date.value) {
      q.set('date', date.value)
    } else {
      q.set('days', String(days.value))
    }
    if (nic.value) {
      q.set('nic', nic.value)
    }
    const res = await api.get<View>('/api/system/nettraffic?' + q.toString())
    if (my === seq) {
      data.value = res
    }
  } catch (e) {
    if (my === seq) {
      ElMessage.error(errorText(e))
    }
  } finally {
    if (my === seq) {
      loading.value = false
    }
  }
}

// 点击某一天进入当天的按小时视图
function pick(p: Point) {
  if (data.value?.mode === 'daily') {
    date.value = p.label
    load()
  }
}

function backToDaily() {
  date.value = null
  load()
}

async function clear() {
  try {
    await ElMessageBox.confirm(t('netTraffic.clearConfirm'), t('netTraffic.clear'), { type: 'warning' })
  } catch {
    return
  }
  try {
    await api.del('/api/system/nettraffic')
    ElMessage.success(t('netTraffic.cleared'))
    await load()
  } catch (e) {
    ElMessage.error(errorText(e))
  }
}

// ---- 记录开关与保留天数（全局设置 disableNetTraffic / netTrafficDays） ----
// 只读账号不能读写全局设置，不显示也不请求
const isAdmin = computed(() => sessionRole.value === 'admin')
const cfg = ref<{ enabled: boolean; days: number }>()
const cfgSaving = ref(false)

async function loadCfg() {
  if (!isAdmin.value) {
    return
  }
  try {
    const s = await api.get<SystemSettings>('/api/system/settings')
    cfg.value = { enabled: !s.disableNetTraffic, days: s.netTrafficDays }
  } catch {
    // 读取失败时只是不显示设置行，不影响查看流量
    cfg.value = undefined
  }
}

async function saveCfg() {
  const c = cfg.value
  if (!c) {
    return
  }
  cfgSaving.value = true
  try {
    await patchSystemSettings({ disableNetTraffic: !c.enabled, netTrafficDays: c.days ?? 0 })
    ElMessage.success(t('settings.save.saved'))
    // 开关状态影响顶部「已关闭」提示与保留天数说明，重新读取一次
    await load()
  } catch (e) {
    ElMessage.error(errorText(e))
    await loadCfg()
  } finally {
    cfgSaving.value = false
  }
}

function open() {
  cfg.value = undefined
  void loadCfg()
  date.value = null
  nic.value = ''
  data.value = undefined
  visible.value = true
  load()
}

defineExpose({ open })
</script>

<style scoped>
.tip {
  margin-bottom: var(--g-space-4);
}
.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  align-items: center;
  margin-bottom: var(--g-space-5);
}
.f-days {
  width: 120px;
}
.f-date {
  width: 150px;
}
.f-nic {
  width: 130px;
}
.summary {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--g-space-4);
  margin-bottom: var(--g-space-5);
}
.tile {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  padding: var(--g-space-4) var(--g-space-5);
  background: var(--el-fill-color-lighter);
  border-radius: var(--g-radius-sm);
  min-width: 0;
}
.val {
  font-size: var(--g-fs-xl);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.sub {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}
.dot.rx,
.seg.rx {
  background: var(--el-color-primary);
}
.dot.tx,
.seg.tx {
  background: var(--g-chart-2);
}
.chart-wrap {
  position: relative;
  min-height: 170px;
}
.detail {
  display: flex;
  align-items: center;
  gap: var(--g-space-5);
  height: 22px;
  font-size: var(--g-fs-md);
  font-variant-numeric: tabular-nums;
}
.detail span {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-0);
}
.detail .rx {
  color: var(--g-text-primary);
}
.detail .tx {
  color: var(--g-chart-2);
}
.muted {
  color: var(--el-text-color-placeholder);
}
.scroller {
  overflow-x: auto;
  overscroll-behavior-x: contain;
}
.bars {
  display: flex;
  align-items: flex-end;
  gap: var(--g-space-0);
  height: 130px;
}
.bar {
  flex: 1 1 0;
  min-width: 0;
  height: 100%;
  padding: 0;
  display: flex;
  align-items: flex-end;
  background: none;
  border: none;
  border-radius: var(--g-radius-xs);
  cursor: pointer;
}
.bar:hover,
.bar.on {
  background: var(--el-fill-color-light);
}
.bar:focus-visible {
  outline: 2px solid var(--el-color-primary);
}
.stack {
  display: flex;
  flex-direction: column;
  width: 100%;
  border-radius: var(--g-radius-xs) var(--g-radius-xs) 0 0;
  overflow: hidden;
}
.seg {
  flex-basis: 0;
  min-height: 0;
}
.axis {
  display: flex;
  justify-content: space-between;
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-xs);
  color: var(--el-text-color-secondary);
}
.empty {
  position: absolute;
  inset: 22px 0 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 var(--g-space-6);
  text-align: center;
  font-size: var(--g-fs-md);
  color: var(--el-text-color-secondary);
  pointer-events: none;
}
.nics {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
  margin-top: var(--g-space-5);
}
.nic {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
  padding: var(--g-space-0) var(--g-space-3);
  font-size: var(--g-fs-sm);
  font-variant-numeric: tabular-nums;
  background: var(--el-fill-color-lighter);
  border-radius: var(--g-radius);
}
.nic.on {
  background: var(--el-color-primary-light-9);
}
.cfg {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3) var(--g-space-6);
  margin-top: var(--g-space-5);
  padding: var(--g-space-4) var(--g-space-5);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  font-size: var(--g-fs-md);
}
.cfg-item {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-3);
}
.cfg-days {
  width: 110px;
}
.cfg-help {
  flex-basis: 100%;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.note {
  margin-top: var(--g-space-5);
  font-size: var(--g-fs-sm);
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}
/* 窄屏：上下行各占一半，峰值通栏，避免数字被挤成多行 */
@media (max-width: 640px) {
  .summary {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .summary .tile:last-child {
    grid-column: 1 / -1;
  }
  .val {
    font-size: var(--g-fs-lg);
  }
}
</style>

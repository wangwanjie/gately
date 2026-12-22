<template>
  <div>
    <PageHeader :title="t('netTools.title')" doc="modules/nettools" :desc="t('netTools.desc')" :icon="Activity">
      <el-button v-if="!readonly" :icon="ShieldBan" @click="openSettings">{{ t('netTools.denyList') }}</el-button>
    </PageHeader>

    <el-card shadow="never" class="card">
      <el-tabs v-model="tool" @tab-change="onToolChange">
        <el-tab-pane label="Ping" name="ping" />
        <el-tab-pane :label="t('netTools.traceroute')" name="traceroute" />
        <el-tab-pane :label="t('netTools.tcp')" name="tcp" />
        <el-tab-pane :label="t('netTools.dns')" name="dns" />
        <el-tab-pane :label="t('netTools.speed')" name="speed" />
        <el-tab-pane :label="t('netTools.scan')" name="scan" />
      </el-tabs>

      <el-form :model="form" inline class="form" @submit.prevent="run">
        <el-form-item v-if="['ping', 'traceroute', 'tcp', 'dns'].includes(tool)" :label="tool === 'dns' ? t('netTools.domainOrIp') : t('netTools.target')">
          <el-input v-model="form.target" :placeholder="tool === 'dns' ? 'example.com' : t('netTools.hostPlaceholder')" class="w-260" clearable />
        </el-form-item>
        <el-form-item v-if="tool === 'ping'" :label="t('netTools.count')"><el-input-number v-model="form.count" :min="1" :max="20" /></el-form-item>
        <el-form-item v-if="tool === 'tcp'" :label="t('netTools.port')">
          <el-input v-model="form.ports" placeholder="22,80,443,8000-8100" class="w-260 mono" />
        </el-form-item>
        <template v-if="tool === 'dns'">
          <el-form-item :label="t('netTools.type')">
            <el-select v-model="form.type" class="w-110">
              <el-option v-for="rt in ['A', 'AAAA', 'CNAME', 'MX', 'TXT', 'NS', 'PTR']" :key="rt" :label="rt" :value="rt" />
            </el-select>
          </el-form-item>
          <el-form-item :label="t('netTools.dnsServer')">
            <el-input v-model="form.server" :placeholder="t('netTools.dnsServerPlaceholder')" class="w-360" clearable />
          </el-form-item>
        </template>
        <template v-if="tool === 'speed'">
          <el-form-item :label="t('netTools.downloadUrl')">
            <!-- 输入框可直接填写任意下载地址，也可从常用公开测速节点中选择；留空由后端使用 Cloudflare。
                 用 autocomplete 而非 allow-create 的 select：粘贴地址后不按回车直接开始也能生效 -->
            <el-autocomplete v-model="form.url" :fetch-suggestions="suggestSpeedNodes" value-key="url" clearable :placeholder="t('netTools.downloadUrlPlaceholder')" class="w-360">
              <template #default="{ item }">
                <span>{{ item.provider }} · {{ t(`netTools.speedNodes.${item.place}`) }}</span>
                <span class="opt-host mono">{{ item.host }}</span>
              </template>
            </el-autocomplete>
          </el-form-item>
          <el-form-item :label="t('netTools.duration')"><el-input-number v-model="form.seconds" :min="2" :max="30" /></el-form-item>
        </template>
        <el-form-item v-if="tool === 'scan'" :label="t('netTools.cidr')">
          <el-select v-model="form.cidr" filterable allow-create default-first-option clearable value-on-clear="" :placeholder="t('netTools.cidrPlaceholder')" class="w-260">
            <el-option v-for="n in networks" :key="n" :label="n" :value="n" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" native-type="submit" :icon="Play" :loading="starting" :disabled="running || readonly">{{ t('netTools.start') }}</el-button>
          <el-button v-if="running && !readonly" :icon="Square" @click="cancel">{{ t('common.stop') }}</el-button>
        </el-form-item>
      </el-form>
      <!-- 运行诊断会在服务器上发起探测，后端只允许管理员执行 -->
      <div v-if="readonly" class="form-help">{{ t('netTools.readonlyHint') }}</div>
      <div v-if="tool === 'scan'" class="form-help">{{ t('netTools.scanHelp') }}</div>
    </el-card>

    <el-card v-if="current" shadow="never" class="card">
      <template #header>
        <div class="head">
          <span>{{ current.title }}</span>
          <StatusBadge :type="badge.type" :text="badge.text" />
          <!-- 复制报告：标题、状态、起止时间（含时区）、耗时、错误、输出与扫描结果；相关记录：运行日志里本次诊断的开始与结果 -->
          <span class="head-ops">
            <el-button size="small" text :icon="Copy" :disabled="current.status === 'running'" data-test="nettools-copy-report" @click="copyReport">{{ t('logx.nettools.copyReport') }}</el-button>
            <el-button size="small" text :icon="ScrollText" data-test="nettools-related" @click="openRelated">{{ t('logx.nettools.related') }}</el-button>
          </span>
        </div>
      </template>
      <pre ref="outEl" class="out mono">{{ current.lines.join('\n') }}</pre>
      <div class="form-help">{{ t('logx.nettools.scopeNote') }}</div>
      <div v-if="current.error" class="err">{{ current.error }}</div>

      <el-table v-if="current.tool === 'scan' && hosts.length" :data="hosts" size="small" stripe class="tbl">
        <el-table-column prop="ip" label="IP" width="140" />
        <el-table-column prop="mac" label="MAC" width="160"><template #default="{ row }"><span class="mono">{{ row.mac || '-' }}</span></template></el-table-column>
        <el-table-column prop="hostname" :label="t('netTools.hostname')" min-width="160" show-overflow-tooltip />
        <el-table-column :label="t('netTools.openPorts')" min-width="140"><template #default="{ row }">{{ (row.ports ?? []).join(', ') || '-' }}</template></el-table-column>
        <el-table-column label="" width="120">
          <template #default="{ row }">
            <el-button v-if="row.mac && moduleEnabled('wol') && !readonly" text size="small" :icon="Power" @click="addWol(row)">{{ t('netTools.addWol') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-card v-if="history.length" shadow="never" class="card">
      <template #header>{{ t('netTools.recentTasks') }}</template>
      <div v-for="task in history" :key="task.id" class="hist" @click="select(task.id)">
        <StatusBadge :type="statusType(task.status)" :text="statusText(task.status)" />
        <span class="t-title">{{ task.title }}</span>
        <span class="meta">{{ new Date(task.started).toLocaleTimeString() }}</span>
      </div>
    </el-card>

    <!-- 模块运行日志：每次诊断的开始与结果；逐行输出与扫描结果只在上面的诊断结果里 -->
    <LogCard url="/api/nettools/logs" :clearable="!readonly" />

    <el-dialog v-model="settingsVisible" :title="t('netTools.denyList')" width="480px" :fullscreen="isMobile">
      <p class="form-help">{{ t('netTools.denyHelp') }}</p>
      <el-input v-model="denyText" type="textarea" :rows="5" class="mono" placeholder="10.0.0.0/8" />
      <template #footer>
        <EditFooter :saving="savingSettings" @cancel="settingsVisible = false" @save="saveSettings" />
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { Activity, Copy, Play, Power, ScrollText, ShieldBan, Square } from 'lucide-vue-next'
import LogCard from '../components/LogCard.vue'
import { copyText } from '../composables/useClipboard'
import { openObjectLogs } from '../objectLogs'
import { nettoolsReport } from '../nettoolsReport'
import { api } from '../api'
import { moduleEnabled, isReadonly as readonly } from '../nav'
import EditFooter from '../components/EditFooter.vue'
import { usePolling } from '../composables/usePolling'
import PageHeader from '../components/PageHeader.vue'
import StatusBadge, { type StatusType } from '../components/StatusBadge.vue'
import { useFormLayout } from '../composables/useIsMobile'

interface Host {
  ip: string
  mac?: string
  hostname?: string
  ports?: number[]
}
interface Task {
  id: string
  tool: string
  title: string
  status: string
  error?: string
  lines: string[]
  result?: unknown
  started: string
  finished?: string
}

// 常用公开测速文件：都能直接返回 200（后端不跟随重定向），单个文件下完后会重复下载直到时长结束。
// Cloudflare 的 bytes 需小于 1 亿，否则返回 403。
const speedNodes = [
  { provider: 'Cloudflare', place: 'anycast', url: 'https://speed.cloudflare.com/__down?bytes=50000000' },
  { provider: 'Vultr', place: 'tokyo', url: 'https://hnd-jp-ping.vultr.com/vultr.com.1000MB.bin' },
  { provider: 'Vultr', place: 'singapore', url: 'https://sgp-ping.vultr.com/vultr.com.1000MB.bin' },
  { provider: 'Vultr', place: 'losAngeles', url: 'https://lax-ca-us-ping.vultr.com/vultr.com.1000MB.bin' },
  { provider: 'Hetzner', place: 'singapore', url: 'https://sin-speed.hetzner.com/1GB.bin' },
  { provider: 'Hetzner', place: 'germany', url: 'https://fsn1-speed.hetzner.com/1GB.bin' },
  { provider: 'OVH', place: 'france', url: 'https://proof.ovh.net/files/1Gb.dat' },
].map((n) => ({ ...n, host: new URL(n.url).host }))

// suggestSpeedNodes 给测速地址输入框提供候选：输入为空或正是某个节点的地址时列出全部，否则按服务商、地点与域名筛选。
function suggestSpeedNodes(q: string, cb: (items: typeof speedNodes) => void) {
  const kw = q.trim().toLowerCase()
  if (!kw || speedNodes.some((n) => n.url === q.trim())) {
    cb(speedNodes)
    return
  }
  cb(speedNodes.filter((n) => `${n.provider} ${t(`netTools.speedNodes.${n.place}`)} ${n.url}`.toLowerCase().includes(kw)))
}

const { t } = useI18n()
const { isMobile } = useFormLayout()
const tool = ref('ping')
const form = reactive({ target: '', count: 4, ports: '22,80,443', type: 'A', server: '', url: '', seconds: 8, cidr: '' })
const networks = ref<string[]>([])
const starting = ref(false)
const current = ref<Task>()
const history = ref<Task[]>([])
const outEl = ref<HTMLElement>()
const settingsVisible = ref(false)
const denyText = ref('')
const savingSettings = ref(false)
// pollId 为正在跟踪进度的任务；任务结束或出错后停止轮询，标签页在后台时暂停，卸载时自动停止
const pollId = ref('')
const taskPolling = usePolling(pollTask, 700)

const running = computed(() => current.value?.status === 'running')
// copyReport 复制本次诊断的完整报告（纯文本）
function copyReport() {
  const c = current.value
  if (!c) {
    return
  }
  void copyText(
    nettoolsReport(c, {
      heading: t('logx.nettools.reportHeading'),
      task: t('logx.nettools.reportTask'),
      status: t('logx.nettools.reportStatus'),
      statusText: statusText(c.status),
      started: t('logx.nettools.reportStarted'),
      finished: t('logx.nettools.reportFinished'),
      duration: t('logx.nettools.reportDuration'),
      error: t('logx.nettools.reportError'),
      output: t('logx.nettools.reportOutput'),
      hosts: t('logx.nettools.reportHosts'),
      hostColumns: ['IP', 'MAC', t('netTools.hostname'), t('netTools.openPorts')].join('\t'),
    }),
    { el: outEl.value },
  )
}

// openRelated 运行日志里本次诊断的开始与结果（任务 ID 作为关联 ID）
function openRelated() {
  const c = current.value
  if (c) {
    openObjectLogs({ module: 'nettools', title: c.title, scope: { rid: c.id }, note: t('logx.nettools.relatedNote') })
  }
}

const hosts = computed(() => (current.value?.tool === 'scan' ? ((current.value.result as Host[] | undefined) ?? []) : []))
const badge = computed(() => ({ type: statusType(current.value?.status ?? ''), text: statusText(current.value?.status ?? '') }))

function statusType(s: string): StatusType {
  return s === 'running' ? 'pending' : s === 'done' ? 'running' : s === 'error' ? 'error' : 'off'
}
function statusText(s: string) {
  return ({ running: t('common.running'), done: t('netTools.done'), error: t('netTools.failed'), canceled: t('netTools.canceled') } as Record<string, string>)[s] ?? s
}

function onToolChange() {
  current.value = undefined
}

async function run() {
  if (readonly.value) {
    return
  }
  starting.value = true
  try {
    const task = await api.post<Task>('/api/nettools/run', { tool: tool.value, ...form })
    current.value = task
    poll(task.id)
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    starting.value = false
  }
}

// poll 开始跟踪任务进度（替换之前跟踪的任务）
function poll(id: string) {
  pollId.value = id
  taskPolling.start()
}

async function pollTask() {
  const id = pollId.value
  if (!id) {
    taskPolling.stop()
    return
  }
  try {
    const task = await api.get<Task>(`/api/nettools/tasks/${id}`)
    // 等待期间切换到了别的任务时丢弃旧结果
    if (pollId.value !== id) {
      return
    }
    current.value = task
    if (task.status !== 'running') {
      pollId.value = ''
      taskPolling.stop()
      loadHistory()
    }
  } catch {
    pollId.value = ''
    taskPolling.stop()
  }
}

async function cancel() {
  if (current.value) {
    await api.del(`/api/nettools/tasks/${current.value.id}`)
  }
}

async function loadHistory() {
  history.value = await api.get<Task[]>('/api/nettools/tasks')
}

async function select(id: string) {
  const task = await api.get<Task>(`/api/nettools/tasks/${id}`)
  tool.value = task.tool
  current.value = task
  if (task.status === 'running') {
    poll(id)
  } else {
    // 查看已结束的任务时停止跟踪之前的任务，避免轮询结果把当前显示的任务换掉
    pollId.value = ''
    taskPolling.stop()
  }
}

async function addWol(h: Host) {
  try {
    await api.post('/api/wol/devices', { name: h.hostname || h.ip, macs: [h.mac], broadcastIps: [], port: 9, repeat: 3, checkAddr: '', remark: t('netTools.wolRemark', { ip: h.ip }), enable: true })
    ElMessage.success(t('netTools.wolAdded'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function openSettings() {
  const s = await api.get<{ deny: string[] }>('/api/nettools/settings')
  denyText.value = (s.deny ?? []).join('\n')
  settingsVisible.value = true
}

async function saveSettings() {
  savingSettings.value = true
  try {
    await api.put('/api/nettools/settings', { deny: denyText.value.split('\n').map((s) => s.trim()).filter(Boolean) })
    settingsVisible.value = false
    ElMessage.success(t('common.saved'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    savingSettings.value = false
  }
}

// 输出更新时滚动到底部
watch(
  () => current.value?.lines.length,
  async () => {
    await nextTick()
    if (outEl.value) {
      outEl.value.scrollTop = outEl.value.scrollHeight
    }
  },
)

onMounted(async () => {
  networks.value = await api.get<string[]>('/api/nettools/networks')
  await loadHistory()
})
</script>

<style scoped>
.card {
  margin-bottom: var(--g-space-6);
}
.form {
  margin-top: var(--g-space-1);
}
.w-260 {
  width: 260px;
}
.w-360 {
  width: 360px;
  max-width: 100%;
}
.opt-host {
  float: right;
  margin-left: var(--g-space-6);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.w-110 {
  width: 110px;
}
.head-ops {
  display: inline-flex;
  flex-wrap: wrap;
  gap: var(--g-space-1);
  margin-left: auto;
}
.head-ops .el-button + .el-button {
  margin-left: 0;
}
.head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2) var(--g-space-4);
}
.out {
  margin: 0;
  max-height: 340px;
  overflow: auto;
  padding: var(--g-space-4) var(--g-space-5);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  font-size: var(--g-fs-sm);
  line-height: 1.55;
  white-space: pre-wrap;
  word-break: break-all;
}
.err {
  margin-top: var(--g-space-3);
  color: var(--el-color-danger);
  font-size: var(--g-fs-md);
}
.tbl {
  margin-top: var(--g-space-5);
}
.hist {
  display: flex;
  gap: var(--g-space-4);
  align-items: center;
  padding: var(--g-space-1) 0;
  cursor: pointer;
}
.t-title {
  flex: 1;
}
.meta {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
</style>

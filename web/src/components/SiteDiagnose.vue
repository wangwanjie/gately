<template>
  <el-dialog v-model="visible" width="760px" :fullscreen="isMobile" append-to-body class="diag-dialog" @closed="onClosed">
    <template #header>
      <div class="diag-head">
        <span class="diag-title">{{ t('siteDiag.title', { name: title }) }}</span>
        <el-tag size="small" type="info" effect="plain" :title="t('siteDiag.trust.local')">{{ t('siteDiag.vantageTag') }}</el-tag>
      </div>
    </template>

    <div class="diag-bar">
      <div class="diag-meta">
        <span v-if="report">{{ t('siteDiag.checkedAt', { time: formatDateTime(report.finishedAt, locale), duration: formatDuration(reportDuration(report)) }) }}</span>
        <span v-else-if="loading">{{ t('siteDiag.running') }}</span>
      </div>
      <div class="diag-ops">
        <template v-if="domains.length > 1">
          <span class="diag-label">{{ t('siteDiag.domain') }}</span>
          <el-select v-model="domain" class="diag-domain" :disabled="loading" @change="run">
            <el-option v-for="d in domains" :key="d" :label="d" :value="d" />
          </el-select>
        </template>
        <el-button :icon="RefreshCw" :loading="loading" @click="run">{{ t('siteDiag.rerun') }}</el-button>
      </div>
    </div>

    <el-alert v-if="error" type="error" :closable="false" show-icon :title="t('siteDiag.failed', { message: error })" class="diag-block" />

    <template v-if="report">
      <div v-if="domains.length <= 1 && report.domain" class="diag-domain-line">
        <Globe :size="14" />
        <span class="diag-wrap">{{ report.domain }}</span>
      </div>
      <el-alert v-for="code in trustCodes" :key="code" type="warning" :closable="false" show-icon :title="t(trustKey(code))" class="diag-block diag-trust" />
      <div class="diag-summary" :class="'is-' + summaryStatus">
        <component :is="icons[statusIcon(summaryStatus)]" :size="16" />
        <span>{{ problems.error + problems.warn > 0 ? t('siteDiag.summaryProblems', problems) : t('siteDiag.summaryOk') }}</span>
      </div>

      <div v-for="c in checks" :key="c.id" class="diag-check" :class="'is-' + c.status" :data-check="c.id">
        <div class="diag-check-head">
          <component :is="icons[statusIcon(c.status)]" :size="18" class="diag-icon" :style="{ color: statusColor(c.status) }" />
          <span class="diag-check-title">{{ t(checkKey(c.id)) }}</span>
          <span class="diag-status" :style="{ color: statusColor(c.status) }">{{ t(statusKey(c.status)) }}</span>
          <span class="diag-time">{{ formatClock(c.at, locale) }} · {{ formatDuration(c.durationMs) }}</span>
        </div>
        <ul class="diag-evidence">
          <li v-for="(e, i) in c.evidence" :key="i" class="diag-ev">
            <span class="diag-dot" :style="{ background: statusColor(e.status) }" :title="t(statusKey(e.status))" />
            <span class="diag-wrap">{{ evidenceText(e) }}</span>
          </li>
          <li v-if="!c.evidence.length" class="diag-ev diag-muted">{{ t('siteDiag.noEvidence') }}</li>
        </ul>
        <div v-if="c.links?.length" class="diag-links">
          <el-button v-for="(l, i) in c.links" :key="i" size="small" text type="primary" @click="follow(l)">
            {{ t(linkLabelKey(l, report)) }}<template v-if="linkTail(l)">：{{ linkTail(l) }}</template>
          </el-button>
        </div>
      </div>

      <div class="diag-external">
        <CircleMinus :size="16" />
        <span>{{ t('siteDiag.external') }}</span>
      </div>
      <div class="diag-muted diag-note">{{ t('siteDiag.externalHelp') }}</div>
    </template>
    <div v-else-if="loading" class="diag-loading" v-loading="true" />
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { CircleCheck, CircleMinus, CircleX, Globe, Info, RefreshCw, TriangleAlert } from 'lucide-vue-next'
import { api, errorText } from '../api'
import { loadForwardSources } from '../forwardSources'
import { useFormLayout } from '../composables/useIsMobile'
import type { ForwardSource } from '../siteUrl'
import {
  checkKey,
  evidenceKey,
  evidenceParams,
  formatClock,
  formatDateTime,
  formatDuration,
  isLoopbackOnly,
  linkLabelKey,
  problemCounts,
  reportDuration,
  resolveLink,
  statusColor,
  statusIcon,
  statusKey,
  trustKey,
  trustList,
  withForwardNote,
  type DiagEvidence,
  type DiagLink,
  type DiagListener,
  type DiagReport,
} from '../siteDiag'

const emit = defineEmits<{
  'edit-site': [listenerKey: string, siteKey: string]
  'edit-listener': [listenerKey: string]
}>()

const { t, te, locale } = useI18n()
const router = useRouter()
const { isMobile } = useFormLayout()
// 状态图标名到组件的映射（图标名由 siteDiag.statusIcon 决定）
const icons = { CircleCheck, TriangleAlert, CircleX, Info, CircleMinus }

const visible = ref(false)
const loading = ref(false)
const error = ref('')
const title = ref('')
const report = ref<DiagReport>()
// domain 为当前选中的探测域名，空表示由后端取第一个可探测的域名
const domain = ref('')
const domains = ref<string[]>([])

let target: DiagListener = { key: '', port: 0, tls: false }
let siteKey = ''
let publicIps: string[] = []
let forwards: ForwardSource[] | undefined
// 进行中的体检请求：重新体检或关闭对话框时取消，避免继续占用后端的并发名额
let controller: AbortController | undefined
// 请求序号：只采用最后一次请求的结果
let seq = 0

const trustCodes = computed(() => trustList(report.value?.trust))
const problems = computed(() => problemCounts(report.value?.checks ?? []))
const summaryStatus = computed(() => (problems.value.error ? 'error' : problems.value.warn ? 'warn' : 'ok'))
// 入口检查补上识别到的转发入口后的展示数据
const checks = computed(() => {
  const r = report.value
  if (!r) {
    return []
  }
  return r.checks.map((c) => {
    if (c.id !== 'entry' || !forwards) {
      return c
    }
    return { ...c, evidence: withForwardNote(c.evidence, target, r.domain, forwards) }
  })
})

// evidenceText 返回一条证据的文案；后端新增了界面尚未翻译的代码时显示代码本身
function evidenceText(e: DiagEvidence): string {
  const key = evidenceKey(e)
  if (!te(key)) {
    return e.code
  }
  return t(key, evidenceParams(e, locale.value))
}

// linkTail 返回跳转按钮上的附加说明：证书与证书新增显示域名，其余不显示
function linkTail(l: DiagLink): string {
  return l.kind === 'cert' || l.kind === 'certAdd' ? (l.query ?? '') : ''
}

// follow 执行跳转：证书与访客审计走路由并关闭对话框，监听与站点交给页面打开编辑框
function follow(l: DiagLink) {
  if (!report.value) {
    return
  }
  const dest = resolveLink(l, report.value)
  if (!dest) {
    return
  }
  visible.value = false
  if (dest.kind === 'route') {
    void router.push(dest.to)
  } else if (dest.kind === 'listener') {
    emit('edit-listener', target.key)
  } else {
    emit('edit-site', target.key, dest.siteKey)
  }
}

// loadPublicIps 读取本机公网地址缓存（只读缓存，不访问外部服务），供后端判断解析是否指向本机
async function loadPublicIps(sig: AbortSignal) {
  try {
    const r = await api.get<{ ipv4?: string; ipv6?: string }>('/api/system/public-ip', sig)
    publicIps = [r.ipv4, r.ipv6].filter((x): x is string => !!x)
  } catch {
    publicIps = []
  }
}

async function run() {
  controller?.abort()
  const ctl = new AbortController()
  controller = ctl
  const my = ++seq
  loading.value = true
  error.value = ''
  try {
    const rep = await api.post<DiagReport>('/api/webservice/diagnose', { listener: target.key, site: siteKey, domain: domain.value, publicIps }, ctl.signal)
    if (my !== seq) {
      return
    }
    report.value = rep
    domains.value = rep.domains ?? []
    domain.value = rep.domain
    // 只监听回环时需要读取转发规则来识别外网入口；调用方没有提供时自行读取
    if (!forwards && isLoopbackOnly(rep.checks)) {
      const list = await loadForwardSources()
      if (my === seq) {
        forwards = list
      }
    }
  } catch (e) {
    if (my !== seq || ctl.signal.aborted) {
      return
    }
    error.value = errorText(e)
  } finally {
    if (my === seq) {
      loading.value = false
    }
  }
}

function onClosed() {
  seq++
  controller?.abort()
  loading.value = false
}

// 对话框开着时离开页面组件直接卸载，取消进行中的请求
onBeforeUnmount(onClosed)

// open 打开体检对话框并立即运行：l 为监听视图（需要 key、listenIp、port、tls），site 为站点 key（默认站点为 default），
// name 为标题里的站点名，fwd 为页面已读取的端口转发与协议分流规则（省略时只在需要时读取）
async function open(l: DiagListener, site: string, name: string, fwd?: ForwardSource[]) {
  controller?.abort()
  target = { key: l.key, listenIp: l.listenIp, port: l.port, tls: l.tls }
  siteKey = site
  title.value = name
  forwards = fwd
  report.value = undefined
  error.value = ''
  domain.value = ''
  domains.value = []
  publicIps = []
  visible.value = true
  const ctl = new AbortController()
  controller = ctl
  const my = ++seq
  loading.value = true
  await loadPublicIps(ctl.signal)
  if (my !== seq || ctl.signal.aborted) {
    return
  }
  await run()
}

defineExpose({ open })
</script>

<style scoped>
.diag-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  padding-right: var(--g-space-8);
}
.diag-title {
  font-size: var(--g-fs-lg);
  font-weight: 600;
  overflow-wrap: anywhere;
}
.diag-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: var(--g-space-3) var(--g-space-5);
  margin-bottom: var(--g-space-4);
}
.diag-meta {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.diag-ops {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.diag-label {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.diag-domain {
  width: 220px;
  max-width: 100%;
}
.diag-block {
  margin-bottom: var(--g-space-3);
}
.diag-domain-line {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  margin-bottom: var(--g-space-3);
  font-size: var(--g-fs-md);
  color: var(--el-text-color-regular);
}
.diag-wrap {
  min-width: 0;
  overflow-wrap: anywhere;
  word-break: break-word;
}
.diag-summary {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  margin: var(--g-space-4) 0;
  font-size: var(--g-fs-base);
  font-weight: 600;
}
.diag-summary.is-ok {
  color: var(--el-color-success);
}
.diag-summary.is-warn {
  color: var(--el-color-warning);
}
.diag-summary.is-error {
  color: var(--el-color-danger);
}
.diag-check {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--g-radius-sm);
  padding: var(--g-space-4) var(--g-space-5);
  margin-bottom: var(--g-space-3);
}
.diag-check.is-error {
  border-color: var(--el-color-danger-light-5);
}
.diag-check.is-warn {
  border-color: var(--el-color-warning-light-5);
}
.diag-check-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-1) var(--g-space-3);
}
.diag-icon {
  flex: none;
}
.diag-check-title {
  font-weight: 600;
}
.diag-status {
  font-size: var(--g-fs-sm);
}
.diag-time {
  margin-left: auto;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.diag-evidence {
  list-style: none;
  margin: var(--g-space-3) 0 0;
  padding: 0;
}
.diag-ev {
  display: flex;
  align-items: baseline;
  gap: var(--g-space-3);
  padding: var(--g-space-0) 0;
  font-size: var(--g-fs-md);
  line-height: 1.5;
}
.diag-dot {
  flex: none;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  transform: translateY(-1px);
}
.diag-muted {
  color: var(--el-text-color-secondary);
}
.diag-links {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-1) var(--g-space-3);
  margin-top: var(--g-space-2);
}
.diag-links :deep(.el-button + .el-button) {
  margin-left: 0;
}
.diag-links :deep(.el-button) {
  height: auto;
  min-height: 24px;
  white-space: normal;
  text-align: left;
  overflow-wrap: anywhere;
}
.diag-external {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  margin-top: var(--g-space-5);
  font-size: var(--g-fs-md);
  color: var(--el-text-color-regular);
}
.diag-note {
  margin-top: var(--g-space-0);
  font-size: var(--g-fs-sm);
}
.diag-loading {
  min-height: 120px;
}
@media (max-width: 767px) {
  .diag-time {
    margin-left: 0;
    flex-basis: 100%;
  }
  .diag-domain {
    width: 100%;
  }
  .diag-ops {
    width: 100%;
  }
}
</style>

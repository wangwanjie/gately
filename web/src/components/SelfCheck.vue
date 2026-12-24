<template>
  <!-- inline 为诊断页内嵌模式：不用对话框，结果列表直接显示在页面里；默认为概览等处的对话框 -->
  <div v-if="inline" class="g-card inline-card">
    <div class="g-card-head">
      <span v-if="summary" class="summary">{{ summary }}</span>
      <span v-else />
      <el-button :icon="RefreshCw" :loading="loading" @click="run">{{ t('selfcheck.rerun') }}</el-button>
    </div>
    <div class="g-card-body">
      <p class="intro">{{ t('selfcheck.intro') }}</p>
      <div v-loading="loading" class="list inline-list">
        <div v-for="(r, i) in sorted" :key="i" class="row" :class="'s-' + shown(r)">
          <span class="icon">
            <CircleCheck v-if="shown(r) === 'ok'" :size="17" />
            <Info v-else-if="shown(r) === 'info'" :size="17" />
            <TriangleAlert v-else-if="shown(r) === 'warn'" :size="17" />
            <CircleX v-else :size="17" />
          </span>
          <div class="text">
            <div class="msg">{{ message(r) }}</div>
            <div v-if="hint(r)" class="hint">{{ hint(r) }}</div>
          </div>
          <el-button v-if="r.key" class="ignore" size="small" text :loading="saving === r.key" :disabled="!!saving" @click="toggleIgnore(r)">
            {{ r.ignored ? t('selfcheck.restore') : t('selfcheck.ignore') }}
          </el-button>
        </div>
        <div v-if="!loading && !results.length && !error" class="empty">{{ t('selfcheck.empty') }}</div>
        <el-alert v-if="error" type="error" :closable="false" show-icon :title="error" />
      </div>
    </div>
  </div>
  <el-dialog v-else v-model="visible" :title="t('selfcheck.title')" width="min(720px, 94vw)" append-to-body @opened="run">
    <p class="intro">{{ t('selfcheck.intro') }}</p>
    <div v-loading="loading" class="list">
      <div v-for="(r, i) in sorted" :key="i" class="row" :class="'s-' + shown(r)">
        <span class="icon">
          <CircleCheck v-if="shown(r) === 'ok'" :size="17" />
          <Info v-else-if="shown(r) === 'info'" :size="17" />
          <TriangleAlert v-else-if="shown(r) === 'warn'" :size="17" />
          <CircleX v-else :size="17" />
        </span>
        <div class="text">
          <div class="msg">{{ message(r) }}</div>
          <div v-if="hint(r)" class="hint">{{ hint(r) }}</div>
        </div>
        <el-button v-if="r.key" class="ignore" size="small" text :loading="saving === r.key" :disabled="!!saving" @click="toggleIgnore(r)">
          {{ r.ignored ? t('selfcheck.restore') : t('selfcheck.ignore') }}
        </el-button>
      </div>
      <div v-if="!loading && !results.length && !error" class="empty">{{ t('selfcheck.empty') }}</div>
      <el-alert v-if="error" type="error" :closable="false" show-icon :title="error" />
    </div>
    <template #footer>
      <span v-if="summary" class="summary">{{ summary }}</span>
      <el-button :icon="RefreshCw" :loading="loading" @click="run">{{ t('selfcheck.rerun') }}</el-button>
      <el-button type="primary" @click="visible = false">{{ t('common.close') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { CircleCheck, CircleX, Info, RefreshCw, TriangleAlert } from 'lucide-vue-next'
import { api } from '../api'
import { markOnboardingDone, onboardingState } from '../composables/useOnboarding'

interface CheckResult {
  id: string
  status: 'ok' | 'info' | 'warn' | 'fail'
  params?: Record<string, string>
  // key 非空的结果可以忽略；ignored 表示已被忽略
  key?: string
  ignored?: boolean
}

// inline 为 true 时内嵌在页面中显示（诊断页），挂载后自动运行一次
const props = defineProps<{ inline?: boolean }>()

const { t } = useI18n()
const visible = ref(false)
const loading = ref(false)
const results = ref<CheckResult[]>([])
const error = ref('')
// 正在保存忽略状态的检查项
const saving = ref('')

// 结果编码到文案键：键名使用静态字符串，便于 check-i18n 校验
const MESSAGES: Record<string, string> = {
  'net.publicIPv4.ok': 'selfcheck.r.publicIPv4Ok',
  'net.publicIPv4.fail': 'selfcheck.r.publicIPv4Fail',
  'net.publicIPv6.ok': 'selfcheck.r.publicIPv6Ok',
  'net.publicIPv6.info': 'selfcheck.r.publicIPv6None',
  'net.direct.ok': 'selfcheck.r.direct',
  'net.direct6.ok': 'selfcheck.r.direct6',
  'net.behindNat.info': 'selfcheck.r.behindNat',
  'net.behindNat4.info': 'selfcheck.r.behindNat4',
  'net.cgnat.warn': 'selfcheck.r.cgnat',
  'time.clock.ok': 'selfcheck.r.clockOk',
  'time.clock.warn': 'selfcheck.r.clockSkew',
  'time.clock.info': 'selfcheck.r.clockUnknown',
  'port.gately.ok': 'selfcheck.r.portGately',
  'port.80.ok': 'selfcheck.r.port80Free',
  'port.80.info': 'selfcheck.r.port80InUse',
  'port.80.warn': 'selfcheck.r.port80Denied',
  'port.443.ok': 'selfcheck.r.port443Free',
  'port.443.info': 'selfcheck.r.port443InUse',
  'port.443.warn': 'selfcheck.r.port443Denied',
  'ddns.match.ok': 'selfcheck.r.ddnsMatch',
  'ddns.proxied.info': 'selfcheck.r.ddnsProxied',
  'ddns.mismatch.warn': 'selfcheck.r.ddnsMismatch',
  'ddns.unresolved.warn': 'selfcheck.r.ddnsUnresolved',
  'ddns.lookupFailed.warn': 'selfcheck.r.ddnsLookupFailed',
  'cert.ok.ok': 'selfcheck.r.certOk',
  'cert.expiring.warn': 'selfcheck.r.certExpiring',
  'cert.expired.fail': 'selfcheck.r.certExpired',
  'web.certOk.ok': 'selfcheck.r.webCertOk',
  'web.certMissing.warn': 'selfcheck.r.webCertMissing',
  'frp.ok.ok': 'selfcheck.r.frpOk',
  'frp.duplicate.warn': 'selfcheck.r.frpDuplicate',
  'frp.conflict.warn': 'selfcheck.r.frpConflict',
  'frp.startError.warn': 'selfcheck.r.frpStartError',
  'guard.firewall.ok': 'selfcheck.r.guardOk',
  'guard.os.info': 'selfcheck.r.guardOS',
  'guard.unsupported.info': 'selfcheck.r.guardUnsupported',
  'guard.missing.warn': 'selfcheck.r.guardMissing',
  'guard.permission.warn': 'selfcheck.r.guardPermission',
  'guard.error.warn': 'selfcheck.r.guardError',
  'guard.trapSkipped.info': 'selfcheck.r.guardTrapSkipped',
  'guard.trapUserspace.info': 'selfcheck.r.guardTrapUserspace',
  'guard.scanUnavailable.warn': 'selfcheck.r.guardScanUnavailable',
  'guard.jailError.warn': 'selfcheck.r.guardJailError',
  'module.summary.warn': 'selfcheck.r.moduleIssue',
  'module.summary.fail': 'selfcheck.r.moduleIssue',
}

const HINTS: Record<string, string> = {
  'net.direct6.ok': 'selfcheck.h.direct6',
  'net.publicIPv4.fail': 'selfcheck.h.publicIPv4Fail',
  'net.behindNat.info': 'selfcheck.h.behindNat',
  'net.behindNat4.info': 'selfcheck.h.behindNat4',
  'net.cgnat.warn': 'selfcheck.h.cgnat',
  'time.clock.warn': 'selfcheck.h.clockSkew',
  'port.80.info': 'selfcheck.h.portInUse',
  'port.443.info': 'selfcheck.h.portInUse',
  'port.80.warn': 'selfcheck.h.portDenied',
  'port.443.warn': 'selfcheck.h.portDenied',
  'ddns.mismatch.warn': 'selfcheck.h.ddnsMismatch',
  'ddns.unresolved.warn': 'selfcheck.h.ddnsUnresolved',
  'ddns.lookupFailed.warn': 'selfcheck.h.ddnsLookupFailed',
  'cert.expiring.warn': 'selfcheck.h.certExpiring',
  'cert.expired.fail': 'selfcheck.h.certExpired',
  'web.certMissing.warn': 'selfcheck.h.webCertMissing',
  'frp.duplicate.warn': 'selfcheck.h.frpDuplicate',
  'frp.conflict.warn': 'selfcheck.h.frpConflict',
  'frp.startError.warn': 'selfcheck.h.frpStartError',
  'guard.unsupported.info': 'selfcheck.h.guardUnsupported',
  'guard.missing.warn': 'selfcheck.h.guardMissing',
  'guard.permission.warn': 'selfcheck.h.guardPermission',
  'guard.error.warn': 'selfcheck.h.guardError',
  'guard.trapSkipped.info': 'selfcheck.h.guardTrapSkipped',
  'guard.scanUnavailable.warn': 'selfcheck.h.guardScanUnavailable',
  'guard.jailError.warn': 'selfcheck.h.guardJailError',
}

function message(r: CheckResult): string {
  const key = MESSAGES[`${r.id}.${r.status}`]
  return key ? t(key, r.params ?? {}) : `${r.id}: ${JSON.stringify(r.params ?? {})}`
}

function hint(r: CheckResult): string {
  if (r.ignored) {
    return t('selfcheck.ignoredHint')
  }
  const key = HINTS[`${r.id}.${r.status}`]
  return key ? t(key, r.params ?? {}) : ''
}

// 已忽略的问题按普通提示展示，不计入需要关注的数量
function shown(r: CheckResult): CheckResult['status'] {
  return r.ignored ? 'info' : r.status
}

// 问题排在前面
const order: Record<string, number> = { fail: 0, warn: 1, info: 2, ok: 3 }
const sorted = computed(() => [...results.value].sort((a, b) => order[shown(a)] - order[shown(b)]))
const summary = computed(() => {
  if (!results.value.length) {
    return ''
  }
  const bad = results.value.filter((r) => shown(r) === 'fail' || shown(r) === 'warn').length
  return bad ? t('selfcheck.issues', { count: bad }) : t('selfcheck.allGood')
})

async function run() {
  loading.value = true
  error.value = ''
  try {
    results.value = (await api.post<{ results: CheckResult[] }>('/api/system/selfcheck', {})).results
    // 「开始使用」清单显示时，运行过一次自检即完成该项
    if (onboardingState.value?.pending) {
      void markOnboardingDone('check')
    }
  } catch (e) {
    error.value = (e as Error).message
    results.value = []
  } finally {
    loading.value = false
  }
}

// 忽略一项或恢复提醒，保存成功后就地更新，不必重新检查
async function toggleIgnore(r: CheckResult) {
  if (!r.key) {
    return
  }
  const ignored = !r.ignored
  saving.value = r.key
  try {
    await api.put('/api/system/selfcheck/ignore', { key: r.key, ignored })
    r.ignored = ignored
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = ''
  }
}

function open() {
  results.value = []
  visible.value = true
}

onMounted(() => {
  if (props.inline) {
    void run()
  }
})

defineExpose({ open })
</script>

<style scoped>
.intro {
  margin: 0 0 var(--g-space-5);
  font-size: var(--g-fs-md);
  color: var(--el-text-color-secondary);
}
.list {
  min-height: 120px;
  max-height: 55vh;
  overflow: auto;
}
.row {
  display: flex;
  gap: var(--g-space-4);
  padding: var(--g-space-3) var(--g-space-1);
  border-bottom: 1px solid var(--el-border-color-extra-light);
}
.text {
  flex: 1;
  min-width: 0;
}
.ignore {
  flex-shrink: 0;
}
.icon {
  flex-shrink: 0;
  margin-top: 1px;
}
.s-ok .icon {
  color: var(--el-color-success);
}
.s-info .icon {
  color: var(--el-color-info);
}
.s-warn .icon {
  color: var(--el-color-warning);
}
.s-fail .icon {
  color: var(--el-color-danger);
}
.msg {
  font-size: var(--g-fs-base);
  line-height: 1.5;
  word-break: break-all;
}
.hint {
  margin-top: var(--g-space-0);
  font-size: var(--g-fs-sm);
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}
.empty {
  padding: var(--g-space-8);
  text-align: center;
  color: var(--el-text-color-placeholder);
}
.inline-list {
  max-height: none;
}
.summary {
  margin-right: var(--g-space-5);
  font-size: var(--g-fs-md);
  color: var(--el-text-color-secondary);
}
</style>

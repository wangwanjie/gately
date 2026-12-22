<template>
  <div>
    <PageHeader :title="t('ntfy.title')" doc="modules/notify#ntfy" :desc="t('ntfy.desc')" :icon="BellRing">
      <ResetConfigButton v-if="!isReadonly" base="/api/ntfy" :desc="t('components.resetConfig.ntfy')" @done="onReset" />
    </PageHeader>

    <el-alert v-if="binError" type="warning" :title="binError" :closable="false" show-icon class="block-gap">
      <el-button v-if="!isReadonly" size="small" type="primary" :icon="Download" @click="installer?.install()">{{ t('components.programInstall.install') }}</el-button>
    </el-alert>

    <div class="g-card">
      <div class="g-card-head">
        <div class="g-card-title">
          <BellRing :size="16" />{{ t('ntfy.server') }}
          <StatusBadge v-bind="badge()" />
        </div>
        <div v-if="!isReadonly" class="head-actions">
          <el-button size="small" :icon="RefreshCw" :disabled="!form.enable" @click="restart">{{ t('common.restart') }}</el-button>
          <el-button size="small" type="primary" :icon="Save" :loading="saving" @click="save">{{ t('common.save') }}</el-button>
        </div>
      </div>
      <div class="g-card-body">
        <el-form :model="form" label-width="130px" :label-position="labelPosition" class="svc-form" :disabled="isReadonly">
          <el-form-item :label="t('common.enable')"><el-switch v-model="form.enable" /></el-form-item>
          <el-form-item :label="t('ntfy.listen')">
            <div class="listen-row">
              <el-input v-model="form.listenIp" :placeholder="t('ntfy.listenPlaceholder')" class="mono" />
              <el-input-number v-model="form.port" :min="1" :max="65535" controls-position="right" />
            </div>
            <div class="form-help">{{ t('ntfy.listenHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('ntfy.baseUrl')">
            <el-input v-model="form.baseUrl" placeholder="https://ntfy.example.com" class="mono" />
            <div class="form-help">{{ t('ntfy.baseUrlHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('ntfy.adminUser')"><el-input v-model="form.adminUser" placeholder="admin" /></el-form-item>
          <el-form-item :label="t('ntfy.adminPassword')">
            <SecretInput v-model="form.adminPassword" autocomplete="new-password" :reveal="secretOf('/api/ntfy/server/secrets', 'adminPassword')" />
            <div class="form-help">{{ t('ntfy.adminPasswordHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('ntfy.token')">
            <SecretInput :model-value="form.token" readonly :reveal="secretOf('/api/ntfy/server/secrets', 'token')" />
            <div class="form-help">{{ t('ntfy.tokenHelp') }}</div>
          </el-form-item>
          <!-- 反代与附加配置较少改动，收在高级设置里；已有改动时默认展开 -->
          <AdvancedToggle v-model="advanced" :count="advCount" />
          <template v-if="advanced">
            <el-form-item :label="t('ntfy.behindProxy')">
              <el-switch v-model="form.behindProxy" />
              <div class="form-help">{{ t('ntfy.behindProxyHelp') }}</div>
            </el-form-item>
            <ExtraConfigField
              v-model="form.extraConfig"
              format="yaml"
              program="ntfy"
              :placeholder="'visitor-request-limit-burst: 120\nsmtp-sender-addr: smtp.example.com:587\nsmtp-sender-from: ntfy@example.com'"
              docs="https://docs.ntfy.sh/config/"
            />
          </template>
          <el-form-item :label="t('common.remark')"><el-input v-model="form.remark" /></el-form-item>
        </el-form>
        <el-alert v-if="view.error" type="error" :title="view.error" :closable="false" show-icon class="block-gap" />
        <div v-if="form.enable" class="access">
          <Field :label="t('ntfy.accessUrl')" mono><UrlLink :href="accessUrl" /></Field>
        </div>
      </div>
    </div>

    <!-- 把本机 ntfy 登记为通知中心的渠道，写入通知中心需要写权限 -->
    <div v-if="!isReadonly && hasNotify" class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><Bell :size="16" />{{ t('ntfy.channelTitle') }}</div>
      </div>
      <div class="g-card-body">
        <div class="form-help block">{{ t('ntfy.channelHelp') }}</div>
        <el-form label-width="130px" :label-position="labelPosition" class="svc-form" @submit.prevent>
          <el-form-item :label="t('ntfy.topic')">
            <el-input v-model="topic" placeholder="gately" class="mono" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :icon="Plus" :disabled="!view.enable || !topic.trim()" :loading="adding" @click="addChannel">{{ t('ntfy.addChannel') }}</el-button>
            <span v-if="!view.enable" class="form-help inline">{{ t('ntfy.addChannelNeedRun') }}</span>
          </el-form-item>
        </el-form>
      </div>
    </div>

    <div class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><Terminal :size="16" />{{ t('ntfy.program') }} <span v-if="version" class="g-card-desc">{{ version }}</span></div>
        <el-button v-if="!isReadonly" size="small" :icon="Save" @click="saveSettings">{{ t('common.save') }}</el-button>
      </div>
      <div class="g-card-body">
        <el-form label-width="130px" :label-position="labelPosition" class="svc-form" :disabled="isReadonly">
          <el-form-item :label="t('ntfy.binary')">
            <el-input v-model="binPath" :placeholder="binary || t('ntfy.binaryPlaceholder')" class="mono" />
            <div class="form-help">{{ t('ntfy.binaryHelp', { path: installPath }) }}</div>
          </el-form-item>
        </el-form>
      </div>
    </div>

    <ProgramInstall v-if="!isReadonly" ref="installer" :key="resetCount" base="/api/ntfy" :active-paths="[binary]" @changed="onInstalled" />

    <LogCard url="/api/ntfy/logs" :clearable="!isReadonly" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { Bell, BellRing, Download, Plus, RefreshCw, Save, Terminal } from 'lucide-vue-next'
import { api, errorText } from '../api'
import { secretOf } from '../secrets'
import { isReadonly, moduleEnabled } from '../nav'
import PageHeader from '../components/PageHeader.vue'
import UrlLink from '../components/UrlLink.vue'
import Field from '../components/Field.vue'
import SecretInput from '../components/SecretInput.vue'
import ExtraConfigField from '../components/ExtraConfigField.vue'
import StatusBadge, { type StatusType } from '../components/StatusBadge.vue'
import LogCard from '../components/LogCard.vue'
import ProgramInstall from '../components/ProgramInstall.vue'
import ResetConfigButton from '../components/ResetConfigButton.vue'
import { useFormLayout } from '../composables/useIsMobile'
import AdvancedToggle from '../components/AdvancedToggle.vue'
import { usePolling } from '../composables/usePolling'

interface ServerCfg {
  enable: boolean
  listenIp: string
  port: number
  baseUrl: string
  behindProxy: boolean
  adminUser: string
  adminPassword: string
  token: string
  // extraConfig 为附加配置（ntfy server.yml 的 YAML 片段），合并进 Gately 生成的配置
  extraConfig: string
  remark: string
}
// ServerView 是后端返回的服务配置，附带运行状态
interface ServerView extends ServerCfg {
  state: { running: boolean }
  error: string
  localUrl: string
}

const { t } = useI18n()
const { labelPosition } = useFormLayout()

function empty(): ServerCfg {
  return { enable: false, listenIp: '', port: 2586, baseUrl: '', behindProxy: false, adminUser: 'admin', adminPassword: '', token: '', extraConfig: '', remark: '' }
}

const form = ref<ServerCfg>(empty())
const advanced = ref(false)
// 已改动的高级选项数：经反向代理访问、附加配置
const advCount = computed(() => [form.value.behindProxy, !!form.value.extraConfig.trim()].filter(Boolean).length)

const view = ref<ServerView>({ ...empty(), state: { running: false }, error: '', localUrl: '' })
const saving = ref(false)
const adding = ref(false)
const topic = ref('gately')
const binPath = ref('')
const binary = ref('')
const version = ref('')
const installPath = ref('')
const binError = ref('')
const installer = ref<InstanceType<typeof ProgramInstall>>()
// resetCount 在恢复默认配置后递增，让在线安装卡片重新读取下载代理
const resetCount = ref(0)
// baseline 为最近一次从服务端载入的表单内容；表单与它不同说明用户正在编辑，轮询不覆盖
let baseline = ''
const polling = usePolling(loadStatus, 4000)

// 通知中心模块未编译或未启用时不显示“添加为渠道”
const hasNotify = computed(() => moduleEnabled('notify'))

// accessUrl 为浏览器访问 ntfy 的地址：优先使用外部地址，否则按监听地址推测
const accessUrl = computed(() => {
  if (form.value.baseUrl) {
    return form.value.baseUrl
  }
  let host = form.value.listenIp
  if (!host || host === '0.0.0.0' || host === '::') {
    host = window.location.hostname
  }
  if (host.includes(':') && !host.startsWith('[')) {
    host = `[${host}]`
  }
  return `http://${host}:${form.value.port}`
})

function badge(): { type: StatusType; text: string; title?: string } {
  if (!view.value.enable) {
    return { type: 'off', text: t('ntfy.deactivated') }
  }
  if (view.value.error) {
    return { type: 'error', text: t('ntfy.startFailed'), title: view.value.error }
  }
  if (!view.value.state.running) {
    return { type: 'warn', text: t('ntfy.notRunning') }
  }
  return { type: 'running', text: t('common.running') }
}

// loadStatus 刷新运行状态；用户正在编辑时只更新状态，不覆盖表单
async function loadStatus() {
  const v = await api.get<ServerView>('/api/ntfy/server')
  view.value = v
  if (JSON.stringify(form.value) === baseline) {
    setForm(v)
  }
}

function setForm(v: ServerCfg) {
  form.value = {
    enable: v.enable,
    listenIp: v.listenIp,
    port: v.port,
    baseUrl: v.baseUrl,
    behindProxy: v.behindProxy,
    adminUser: v.adminUser,
    adminPassword: v.adminPassword,
    token: v.token,
    extraConfig: v.extraConfig ?? '',
    remark: v.remark,
  }
  baseline = JSON.stringify(form.value)
  if (advCount.value > 0) {
    advanced.value = true
  }
}

async function loadSettings() {
  const r = await api.get<{ settings: { binPath: string }; binary: string; version: string; installPath: string; error: string }>('/api/ntfy/settings')
  binPath.value = r.settings.binPath
  binary.value = r.binary
  version.value = r.version
  installPath.value = r.installPath
  binError.value = r.error
}

async function save() {
  saving.value = true
  try {
    const v = await api.put<ServerView>('/api/ntfy/server', form.value)
    view.value = v
    setForm(v)
    ElMessage.success(t('common.saved'))
  } catch (e) {
    ElMessage.error(errorText(e))
  } finally {
    saving.value = false
  }
}

async function restart() {
  try {
    await api.post('/api/ntfy/restart')
    await loadStatus()
  } catch (e) {
    ElMessage.error(errorText(e))
  }
}

async function saveSettings() {
  try {
    await api.put('/api/ntfy/settings', { binPath: binPath.value })
    ElMessage.success(t('common.saved'))
    await Promise.all([loadSettings(), loadStatus()])
  } catch (e) {
    ElMessage.error(errorText(e))
  }
}

// addChannel 把本机 ntfy 登记为通知中心的 ntfy 渠道，使用 Gately 生成的访问令牌
async function addChannel() {
  adding.value = true
  try {
    const secrets = await api.get<Record<string, string>>('/api/ntfy/server/secrets')
    await api.post('/api/notify/channels', {
      name: 'ntfy',
      enable: true,
      kind: 'ntfy',
      url: view.value.localUrl,
      target: topic.value.trim(),
      secret: secrets.token,
    })
    ElMessage.success(t('ntfy.channelAdded'))
  } catch (e) {
    ElMessage.error(errorText(e))
  } finally {
    adding.value = false
  }
}

async function onInstalled() {
  await Promise.all([loadSettings(), loadStatus()])
}

async function onReset() {
  resetCount.value++
  baseline = ''
  await onInstalled()
}

onMounted(async () => {
  await Promise.all([loadSettings(), loadStatus()])
  polling.start()
})
</script>

<style scoped>
.block-gap {
  margin-bottom: var(--g-space-6);
}
.block-gap :deep(.el-alert__description) {
  margin-top: var(--g-space-2);
}
.svc-form {
  max-width: 640px;
}
.svc-form .el-form-item:last-child {
  margin-bottom: 0;
}
.listen-row {
  display: flex;
  gap: var(--g-space-3);
  width: 100%;
}
.listen-row .el-input {
  flex: 1;
}
.access {
  margin-top: var(--g-space-6);
}
.inline {
  margin-left: var(--g-space-5);
}
</style>

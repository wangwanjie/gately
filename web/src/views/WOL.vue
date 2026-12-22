<template>
  <div>
    <PageHeader :title="t('wol.title')" doc="modules/tools" :desc="t('wol.desc')" :icon="Power">
      <CompactToggle v-model="compact" />
      <ListTools :gl="gl" :placeholder="t('groupSort.search')" />
      <!-- 巴法云语音控制：按钮上的圆点表示连接状态 -->
      <el-button :icon="Mic" @click="openBemfa">
        {{ t('wol.bemfa') }}<span v-if="bemfa.settings.enable" class="dot" :class="bemfaDot" />
      </el-button>
      <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openEditor()">{{ t('wol.addDevice') }}</el-button>
    </PageHeader>

    <!-- 首次加载完成前显示骨架屏，避免先闪出空状态 -->
    <ListSkeleton v-if="!loaded" grid />
    <GroupedList v-else :gl="gl" :error="loadError" @retry="load" :compact="compact" grid :empty-text="t('wol.empty')">
      <template v-if="!readonly" #empty>
        <el-button type="primary" :icon="Plus" @click="openEditor()">{{ t('wol.addDevice') }}</el-button>
      </template>
      <template #item="{ it, item: d, sorting, bind }">
        <EntityCard v-bind="bind" :compact="compact || sorting" class="wol-card" :clickable="!sorting" :click-label="t('common.edit')" @open="openEditor(d)">
          <template #lead>
            <SortCheck v-if="sorting" :gl="gl" :id="it.id" />
            <div v-else class="dev-icon" :class="{ online: status[d.key ?? ''] === 'online' }"><Monitor :size="18" /></div>
          </template>
          <template #title>{{ d.name }}</template>
          <template v-if="d.remark" #sub>{{ d.remark }}</template>
          <template #status>
            <StatusBadge v-bind="devStatus(d)" />
          </template>
          <Field :label="t('wol.macAddress')" mono>
            <div v-for="m in d.macs" :key="m">{{ m }}</div>
          </Field>
          <Field :label="t('wol.broadcast')" mono>{{ (d.broadcastIps ?? []).length ? (d.broadcastIps ?? []).join(', ') : t('wol.auto') }}:{{ d.port }} ×{{ d.repeat }}</Field>
          <Field v-if="d.checkAddr" :label="t('wol.onlineCheck')" mono>{{ d.checkMode === 'icmp' ? `ICMP ${d.checkAddr}` : d.checkAddr }}</Field>
          <Field v-if="d.shutdownMode" :label="t('wol.shutdownField')" :mono="d.shutdownMode === 'http'">{{ shutdownSummary(d) }}</Field>
          <Field v-if="d.bemfaTopic" :label="t('wol.bemfa')" mono>{{ d.bemfaTopic }}</Field>
          <template v-if="sorting" #actions>
            <SortMoves :gl="gl" :it="it" />
          </template>
          <template v-else #actions>
            <RowActions :items="actionsOf(d)" />
            <!-- 关机与唤醒会向设备发指令，只读账号不显示 -->
            <template v-if="!readonly">
            <!-- 客户端方式支持关机、重启、睡眠，收在下拉菜单里，选择后再确认 -->
            <el-dropdown v-if="d.shutdownMode === 'agent'" trigger="click" class="wake" @command="(a: string) => confirmPower(d, a)">
              <el-button size="small" :icon="PowerOff" :loading="stopping[d.key ?? '']">
                {{ t('wol.power') }}<ChevronDown :size="14" class="caret" />
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="shutdown" :icon="PowerOff">{{ t('wol.shutdown') }}</el-dropdown-item>
                  <el-dropdown-item command="reboot" :icon="RotateCcw">{{ t('wol.reboot') }}</el-dropdown-item>
                  <el-dropdown-item command="sleep" :icon="Moon">{{ t('wol.sleep') }}</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
            <el-popconfirm v-else-if="d.shutdownMode" :title="t('wol.shutdownConfirm')" @confirm="power(d, 'shutdown')">
              <template #reference>
                <el-button size="small" :icon="PowerOff" :loading="stopping[d.key ?? '']" class="wake">{{ t('wol.shutdown') }}</el-button>
              </template>
            </el-popconfirm>
            <el-button type="primary" size="small" :icon="Zap" :loading="waking[d.key ?? '']" class="wake" @click="wake(d)">{{ t('wol.wake') }}</el-button>
            </template>
          </template>
        </EntityCard>
      </template>
    </GroupedList>

    <LogCard url="/api/wol/logs" :clearable="!readonly" />

    <el-dialog v-model="editorVisible" :title="readonly ? t('viewState.viewItem') : editing.key ? t('wol.editDevice') : t('wol.addDevice')" width="560px" :fullscreen="isMobile" :before-close="editorGuard.beforeClose">
      <CopyHint :from="copyFrom" />
      <el-form ref="formRef" :model="editing" :rules="rules" label-width="110px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
        <el-form-item :label="t('common.name')" prop="name"><el-input v-model="editing.name" /></el-form-item>
        <GroupInput v-model="editing.group" :groups="gl.groupNames.value" />
        <el-form-item :label="t('wol.macAddress')" prop="macs" required><el-input v-model="macsText" type="textarea" :rows="2" class="mono" :placeholder="t('wol.macPlaceholder')" /></el-form-item>
        <el-form-item :label="t('wol.onlineCheck')">
          <div class="check-row">
            <el-select v-model="editing.checkMode" class="check-mode">
              <el-option label="TCP" value="tcp" />
              <el-option label="ICMP" value="icmp" />
            </el-select>
            <el-input v-model="editing.checkAddr" :placeholder="editing.checkMode === 'icmp' ? t('wol.checkPlaceholderIcmp') : t('wol.checkPlaceholder')" />
          </div>
          <div class="form-help">{{ editing.checkMode === 'icmp' ? t('wol.checkHelpIcmp') : t('wol.checkHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('common.remark')"><el-input v-model="editing.remark" /></el-form-item>

        <!-- 远程关机方式：SSH 命令、设备上的客户端、HTTP 请求；未选择方式时不显示下属字段 -->
        <el-divider content-position="left">{{ t('wol.sectionPower') }}</el-divider>
        <el-form-item :label="t('wol.shutdownMode')">
          <el-select v-model="editing.shutdownMode" class="full" popper-class="wol-mode-popper" :placeholder="t('wol.modeNone')" @change="onModeChange">
            <el-option v-for="o in modeOptions" :key="o.value" :label="o.label" :value="o.value" :disabled="o.disabled">
              <div class="mode-opt">
                <span>{{ o.label }}</span>
                <span class="mode-desc">{{ o.desc }}</span>
              </div>
            </el-option>
          </el-select>
          <div v-if="editing.shutdownMode" class="form-help">{{ modeOptions.find((o) => o.value === editing.shutdownMode)?.desc }}</div>
        </el-form-item>
        <!-- SSH：经 Web 终端中已记录主机密钥的 SSH 连接执行关机命令 -->
        <template v-if="editing.shutdownMode === 'ssh'">
          <el-form-item :label="t('wol.shutdownConn')" prop="shutdownConn" required>
            <el-select v-model="editing.shutdownConn" filterable :placeholder="t('wol.shutdownConnPick')" :no-data-text="t('wol.noConnections')" class="full" @change="onConnChange">
              <el-option v-for="o in sshTargets" :key="o.key" :label="o.name" :value="o.key">
                <span>{{ o.name }}</span>
                <span class="opt-meta mono">{{ o.host }}</span>
                <span v-if="!o.trusted" class="opt-warn">{{ t('wol.untrusted') }}</span>
              </el-option>
            </el-select>
            <div v-if="editing.shutdownConn && sshTargets.find((o) => o.key === editing.shutdownConn && !o.trusted)" class="form-help warn">{{ t('wol.untrustedHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('wol.shutdownCommand')" prop="shutdownCommand" required>
            <el-input v-model="editing.shutdownCommand" class="mono" placeholder="shutdown -h now" />
            <div class="presets">
              <span class="form-help">{{ t('wol.shutdownPresets') }}</span>
              <el-button v-for="p in presets" :key="p.label" size="small" text type="primary" @click="editing.shutdownCommand = p.cmd">{{ p.label }}</el-button>
            </div>
            <div class="form-help">{{ t('wol.shutdownHelp') }}</div>
          </el-form-item>
        </template>
        <el-form-item v-else-if="editing.shutdownMode === 'agent'" :label="t('wol.agent')">
          <div class="form-help">{{ editing.key && editing.agentToken ? t('wol.agentEditHint') : t('wol.agentSaveHint') }}</div>
        </el-form-item>
        <!-- HTTP：向设备或其他服务（Home Assistant、智能插座等）发送请求 -->
        <template v-else-if="editing.shutdownMode === 'http'">
          <el-form-item :label="t('wol.httpURL')" prop="shutdownHttp.url" required>
            <div class="http-url">
              <el-select v-model="editing.shutdownHttp.method" class="http-method" :placeholder="t('wol.httpAuto')">
                <el-option :label="t('wol.httpAuto')" value="" />
                <el-option v-for="m in httpMethods" :key="m" :label="m" :value="m" />
              </el-select>
              <el-input v-model="editing.shutdownHttp.url" class="mono" :placeholder="t('wol.httpURLPlaceholder')" />
            </div>
            <div class="form-help">{{ t('wol.httpHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('wol.httpHeaders')">
            <HeaderEditor v-model="editing.shutdownHttp.headers" direction="request" :placeholder="t('wol.httpHeadersHelp')" />
          </el-form-item>
          <el-form-item :label="t('wol.httpBody')">
            <el-input v-model="editing.shutdownHttp.body" type="textarea" :autosize="{ minRows: 2, maxRows: 8 }" class="mono" :placeholder="t('wol.httpBodyPlaceholder')" />
          </el-form-item>
          <el-form-item v-if="editing.shutdownHttp.url.trim().startsWith('https://')" :label="t('wol.httpInsecure')">
            <el-switch v-model="editing.shutdownHttp.insecure" />
            <div class="form-help">{{ t('wol.httpInsecureHelp') }}</div>
          </el-form-item>
        </template>
        <el-form-item :label="t('wol.bemfaTopic')">
          <el-input v-model="editing.bemfaTopic" class="mono" :placeholder="t('wol.bemfaTopicPlaceholder')" />
          <div class="form-help">{{ t('wol.bemfaTopicHelp') }}</div>
        </el-form-item>

        <!-- 广播地址、端口与发送次数很少需要改，默认收起；改动过时打开编辑框自动展开 -->
        <AdvancedToggle v-model="adv.open.value" :count="adv.count.value" />
        <div v-show="adv.open.value">
          <el-form-item :label="t('wol.broadcastAddress')"><el-input v-model="bcText" :placeholder="t('wol.broadcastPlaceholder')" /></el-form-item>
          <el-form-item :label="t('wol.port')"><el-input-number v-model="editing.port" :min="1" :max="65535" /></el-form-item>
          <el-form-item :label="t('wol.repeat')"><el-input-number v-model="editing.repeat" :min="1" :max="20" /></el-form-item>
        </div>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="editorGuard.close()" @save="save" />
      </template>
    </el-dialog>

    <el-dialog v-model="bemfaVisible" :title="t('wol.bemfaTitle')" width="540px" :fullscreen="isMobile">
      <el-alert type="info" :closable="false" class="bemfa-steps">
        <ol>
          <li>{{ t('wol.bemfaStep1') }}</li>
          <li>{{ t('wol.bemfaStep2') }}</li>
          <li>{{ t('wol.bemfaStep3') }}</li>
        </ol>
      </el-alert>
      <el-form :model="bemfaForm" label-width="110px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
        <el-form-item :label="t('wol.bemfaStatus')">
          <StatusBadge v-bind="bemfaStatus()" />
          <div v-if="bemfa.status.error" class="form-help warn">{{ bemfa.status.error }}</div>
        </el-form-item>
        <el-form-item :label="t('wol.bemfaEnable')"><el-switch v-model="bemfaForm.enable" /></el-form-item>
        <el-form-item :label="t('wol.bemfaUid')">
          <SecretInput v-model="bemfaForm.uid" class="mono" autocomplete="off" :placeholder="t('wol.bemfaUidPlaceholder')" :reveal="secretOf('/api/wol/bemfa/secrets', 'uid')" />
          <div class="form-help">{{ t('wol.bemfaUidHelp') }}</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <EditFooter :saving="bemfaSaving" @cancel="bemfaVisible = false" @save="saveBemfa" />
      </template>
    </el-dialog>

    <WolAgentDialog v-model="agentVisible" :device="agentDevice" :info="agentDevice?.key ? agents[agentDevice.key] : undefined" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import type { FormInstance, FormRules } from 'element-plus'
import { ChevronDown, CopyPlus, Eye, Mic, Monitor, Moon, Pencil, Plug, Plus, Power, PowerOff, RotateCcw, Trash2, Zap } from 'lucide-vue-next'
import { api, errorText } from '../api'
import { moduleBuilt, isReadonly as readonly } from '../nav'
import SecretInput from '../components/SecretInput.vue'
import HeaderEditor from '../components/HeaderEditor.vue'
import WolAgentDialog, { type AgentInfo } from '../components/WolAgentDialog.vue'
import { secretOf } from '../secrets'
import PageHeader from '../components/PageHeader.vue'
import EntityCard from '../components/EntityCard.vue'
import GroupedList from '../components/GroupedList.vue'
import GroupInput from '../components/GroupInput.vue'
import ListTools from '../components/ListTools.vue'
import SortCheck from '../components/SortCheck.vue'
import SortMoves from '../components/SortMoves.vue'
import { useGroupedList } from '../composables/useGroupSort'
import CompactToggle from '../components/CompactToggle.vue'
import { useCompactView } from '../composables/useCompactView'
import Field from '../components/Field.vue'
import StatusBadge, { type StatusType } from '../components/StatusBadge.vue'
import LogCard from '../components/LogCard.vue'
import CopyHint from '../components/CopyHint.vue'
import { createItem, uniqueName, type CopySource } from '../copyDraft'
import { useFormLayout } from '../composables/useIsMobile'
import { useListText, splitLinesOrCommas } from '../composables/useListText'
import { usePolling } from '../composables/usePolling'
import ListSkeleton from '../components/ListSkeleton.vue'
import RowActions, { type RowAction } from '../components/RowActions.vue'
import { logAction, objectTarget } from '../objectLogs'
import AdvancedToggle from '../components/AdvancedToggle.vue'
import EditFooter from '../components/EditFooter.vue'
import { useEditGuard } from '../composables/useEditGuard'
import { useAdvancedFields } from '../composables/useAdvancedFields'
import { validateForm } from '../composables/useFormValidate'
import { wolAdvancedDiffs } from '../wolForm'

interface Device {
  key?: string
  name: string
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  macs: string[]
  broadcastIps: string[] | null
  port: number
  repeat: number
  checkAddr: string
  // checkMode 为在线探测方式：tcp 连接 checkAddr（host:port），icmp 对 checkAddr（主机）发送 ping；
  // 旧数据没有该字段时后端按 tcp 处理
  checkMode?: 'tcp' | 'icmp'
  // shutdownMode 为远程关机方式：ssh、agent（设备上的客户端）、http，空表示不支持关机
  shutdownMode?: '' | 'ssh' | 'agent' | 'http'
  // shutdownConn 为 ssh 方式使用的 Web 终端 SSH 连接 key
  shutdownConn?: string
  shutdownCommand?: string
  // agentToken 为客户端凭据，接口中脱敏，明文经 secrets 接口查看
  agentToken?: string
  shutdownHttp: HTTPAction
  // bemfaTopic 为巴法云主题，空表示不接入语音控制
  bemfaTopic?: string
  remark: string
  enable: boolean
}

interface HTTPAction {
  method: string
  url: string
  headers: string[] | null
  body: string
  insecure: boolean
}

interface SSHTarget {
  key: string
  name: string
  host: string
  // trusted 表示已记录主机密钥，可以无人值守地执行命令
  trusted: boolean
}

interface BemfaView {
  settings: { enable: boolean; uid: string }
  status: { connected: boolean; topics: number; error?: string }
}

const { t } = useI18n()
// 列表最近一次加载失败的原因，空为成功；接口出错时列表显示错误而不是空状态
const loadError = ref('')
// 首次加载完成前显示骨架屏
const loaded = ref(false)
const { isMobile, labelPosition } = useFormLayout()
const devices = ref<Device[]>([])
const compact = useCompactView('wol')
// 列表的搜索、分组与排序
const gl = useGroupedList<Device>({
  storageKey: 'wol.groups',
  items: () => devices.value,
  base: '/api/wol/devices',
  // 唤醒设备没有启用开关
  batch: { enable: false },
  reload: load,
  matches: (d, q) =>
    [d.name, d.group ?? '', d.remark, ...d.macs, d.checkAddr, d.bemfaTopic ?? '', d.shutdownHttp?.url ?? '', agents.value[d.key ?? '']?.host ?? '']
      .join('\n')
      .toLowerCase()
      .includes(q),
})
const status = ref<Record<string, string>>({})
const agents = ref<Record<string, AgentInfo>>({})
const agentVisible = ref(false)
const agentDevice = ref<Device | null>(null)
const waking = reactive<Record<string, boolean>>({})
const stopping = reactive<Record<string, boolean>>({})
const sshTargets = ref<SSHTarget[]>([])
const bemfa = ref<BemfaView>({ settings: { enable: false, uid: '' }, status: { connected: false, topics: 0 } })
const bemfaVisible = ref(false)
const bemfaSaving = ref(false)
const bemfaForm = ref({ enable: false, uid: '' })
// 常用关机命令：Linux 需以 root 登录（非 root 用户可改为 sudo -n shutdown -h now 并配置免密 sudo）
const presets = [
  { label: 'Linux', cmd: 'shutdown -h now' },
  { label: 'Windows', cmd: 'shutdown /s /t 0' },
  { label: 'macOS', cmd: 'sudo -n shutdown -h now' },
]
const editorVisible = ref(false)
const editing = ref<Device>(empty())
const formRef = ref<FormInstance>()
const saving = ref(false)
// 编辑框的未保存保护；只读账号只查看，不提示
const editorGuard = useEditGuard({ visible: editorVisible, value: () => editing.value, disabled: () => readonly.value })
// 高级设置：广播地址、端口与发送次数与默认值不同时计数并自动展开
const adv = useAdvancedFields(() => wolAdvancedDiffs(editing.value))
// 与后端校验一致：名称与 MAC 必填；SSH 方式需选连接并填命令，HTTP 方式需填地址
const rules = computed<FormRules>(() => ({
  name: [{ required: true, whitespace: true, message: t('wol.nameRequired'), trigger: 'blur' }],
  macs: [{ required: true, trigger: 'blur', validator: (_r: unknown, _v: unknown, cb: (e?: Error) => void) => cb(editing.value.macs.length ? undefined : new Error(t('wol.macRequired'))) }],
  shutdownConn: [{ required: true, message: t('wol.connRequired'), trigger: 'change' }],
  shutdownCommand: [{ required: true, whitespace: true, message: t('wol.commandRequired'), trigger: 'blur' }],
  'shutdownHttp.url': [{ required: true, whitespace: true, message: t('wol.httpURLRequired'), trigger: 'blur' }],
}))
// 复制条目时的模板，普通新增与编辑时为 null
const copyFrom = ref<CopySource | null>(null)
// 定时刷新，标签页在后台时暂停
const polling = usePolling(load, 10000)

// 输入框保留原始文本，回车、逗号可正常输入（见 useListText）
const macsText = useListText(() => editing.value.macs, (v) => (editing.value.macs = v), { split: splitLinesOrCommas })
const bcText = useListText(() => editing.value.broadcastIps, (v) => (editing.value.broadcastIps = v), {
  split: (v) => v.split(',').map((s) => s.trim()).filter(Boolean),
  separator: ', ',
})

function emptyHTTP(): HTTPAction {
  return { method: '', url: '', headers: [], body: '', insecure: false }
}

function empty(): Device {
  return {
    name: '',
    macs: [],
    broadcastIps: [],
    port: 9,
    repeat: 3,
    checkAddr: '',
    checkMode: 'tcp',
    shutdownMode: '',
    shutdownConn: '',
    shutdownCommand: '',
    agentToken: '',
    shutdownHttp: emptyHTTP(),
    bemfaTopic: '',
    remark: '',
    enable: true,
  }
}

const httpMethods = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE']

// 关机方式选项；SSH 方式需要 Web 终端模块，未编译时只在已选中时保留
const modeOptions = computed(() => [
  { value: '', label: t('wol.modeNone'), desc: '' },
  { value: 'agent', label: t('wol.modeAgent'), desc: t('wol.modeAgentDesc') },
  { value: 'ssh', label: t('wol.modeSSH'), desc: t('wol.modeSSHDesc'), disabled: !moduleBuilt('webterminal') && editing.value.shutdownMode !== 'ssh' },
  { value: 'http', label: t('wol.modeHTTP'), desc: t('wol.modeHTTPDesc') },
])

// shutdownSummary 返回卡片上远程关机一栏的内容
function shutdownSummary(d: Device): string {
  switch (d.shutdownMode) {
    case 'ssh':
      return connName(d.shutdownConn ?? '')
    case 'agent': {
      const a = agents.value[d.key ?? '']
      if (a?.online) {
        return t('wol.agentOnlineAt', { host: a.host || '-' })
      }
      return a ? t('wol.agentOfflineAt', { host: a.host || '-' }) : t('wol.agentNotInstalled')
    }
    case 'http': {
      let host = d.shutdownHttp?.url ?? ''
      try {
        host = new URL(host).host
      } catch {
        // 地址无效时原样显示
      }
      return `HTTP ${d.shutdownHttp?.method || 'GET'} ${host}`
    }
  }
  return ''
}

// devStatus 计算设备在线状态；未配置探测地址时明确提示，而不是显示为等待
function devStatus(d: Device): { type: StatusType; text: string } {
  // 客户端方式以客户端连接为准，不需要探测地址
  if (!d.checkAddr && d.shutdownMode !== 'agent') {
    return { type: 'info', text: t('wol.noCheck') }
  }
  const s = status.value[d.key ?? '']
  if (s === 'online') {
    return { type: 'running', text: t('wol.online') }
  }
  if (s === 'offline') {
    return { type: 'off', text: t('wol.offline') }
  }
  return { type: 'pending', text: t('wol.probing') }
}

// bemfaStatus 计算巴法云连接状态：未启用、未设置主题、连接中、已连接或连接失败
function bemfaStatus(): { type: StatusType; text: string } {
  const v = bemfa.value
  if (!v.settings.enable) {
    return { type: 'off', text: t('wol.bemfaOff') }
  }
  if (v.status.connected) {
    return { type: 'running', text: t('wol.bemfaConnected', { count: v.status.topics }) }
  }
  if (v.status.error) {
    return { type: 'error', text: t('wol.bemfaFailed') }
  }
  if (!devices.value.some((d) => d.bemfaTopic)) {
    return { type: 'warn', text: t('wol.bemfaNoTopics') }
  }
  return { type: 'pending', text: t('wol.bemfaConnecting') }
}

const bemfaDot = computed(() => {
  const s = bemfaStatus().type
  return s === 'running' ? 'ok' : s === 'error' || s === 'warn' ? 'bad' : ''
})

// connName 返回关机连接的名称；连接已被删除时显示 key 并注明
function connName(key: string) {
  return sshTargets.value.find((o) => o.key === key)?.name ?? t('wol.connMissing', { key })
}

async function load() {
  try {
    const [d, s, b, a] = await Promise.all([
      api.get<Device[]>('/api/wol/devices'),
      api.get<Record<string, string>>('/api/wol/status'),
      api.get<BemfaView>('/api/wol/bemfa'),
      api.get<Record<string, AgentInfo>>('/api/wol/agents'),
    ])
    devices.value = d.map((x) => ({ ...x, shutdownHttp: { ...emptyHTTP(), ...(x.shutdownHttp ?? {}) } }))
    status.value = s
    bemfa.value = b
    agents.value = a
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  } finally {
    loaded.value = true
  }
}

// actionsOf 返回卡片的行内操作（关机与唤醒单独放在后面）；只读账号只保留查看
function actionsOf(d: Device): RowAction[] {
  if (readonly.value) {
    return [{ key: 'view', label: t('viewState.view'), icon: Eye, primary: true, run: () => openEditor(d) }, logAction(() => objectTarget('wol', d))]
  }
  const items: RowAction[] = [
    { key: 'edit', label: t('common.edit'), icon: Pencil, primary: true, run: () => openEditor(d) },
    { key: 'copy', label: t('common.duplicate'), icon: CopyPlus, run: () => openEditor(d, true) },
  ]
  if (d.shutdownMode === 'agent') {
    items.push({ key: 'agent', label: t('wol.agent'), icon: Plug, run: () => openAgent(d) })
  }
  items.push(logAction(() => objectTarget('wol', d)))
  items.push({ key: 'delete', label: t('common.delete'), icon: Trash2, danger: true, confirm: t('wol.confirmDelete'), run: () => remove(d) })
  return items
}

async function loadTargets() {
  try {
    sshTargets.value = await api.get<SSHTarget[]>('/api/wol/ssh-targets')
  } catch {
    sshTargets.value = []
  }
}

// onConnChange 选择关机连接后若还没有命令，默认填 Linux 命令
function onConnChange(v: string | undefined) {
  if (v && !editing.value.shutdownCommand) {
    editing.value.shutdownCommand = presets[0].cmd
  }
}

// onModeChange 换成 SSH 方式时加载可选连接
function onModeChange(v: string) {
  if (v === 'ssh') {
    loadTargets()
  }
}

// openEditor 打开编辑框：copy 为 true 时以 d 为模板新建副本
function openEditor(d?: Device, copy = false) {
  editing.value = d ? JSON.parse(JSON.stringify(d)) : empty()
  editing.value.shutdownHttp = { ...emptyHTTP(), ...(editing.value.shutdownHttp ?? {}) }
  copyFrom.value = null
  if (d && copy) {
    copyFrom.value = { key: d.key ?? '', name: d.name }
    editing.value.key = ''
    editing.value.name = uniqueName(d.name, devices.value.map((x) => x.name))
    // 巴法云主题不能被两台设备同时使用，副本不沿用；客户端凭据由后端为副本重新生成
    editing.value.bemfaTopic = ''
  }
  loadTargets()
  adv.reset()
  editorVisible.value = true
  formRef.value?.clearValidate()
}

async function save() {
  if (readonly.value || !(await validateForm(formRef.value, adv.reveal))) {
    return
  }
  saving.value = true
  try {
    const { key, ...body } = editing.value
    // 只提交所选方式的设置：旧版后端把只填了连接的设备视为 SSH 方式
    if (body.shutdownMode !== 'ssh') {
      body.shutdownConn = ''
      body.shutdownCommand = ''
    }
    if (body.shutdownMode !== 'http') {
      body.shutdownHttp = emptyHTTP()
    }
    const wasAgent = !!key && devices.value.find((x) => x.key === key)?.shutdownMode === 'agent'
    let saved: Device
    if (key) {
      saved = await api.put<Device>(`/api/wol/devices/${key}`, body)
    } else {
      saved = await createItem<Device>('/api/wol/devices', body, copyFrom.value)
    }
    editorVisible.value = false
    await load()
    // 刚换成客户端方式：直接打开安装说明
    if (saved?.shutdownMode === 'agent' && !wasAgent) {
      openAgent(saved)
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function wake(d: Device) {
  const k = d.key ?? ''
  waking[k] = true
  try {
    const r = await api.post<{ sent: number }>(`/api/wol/devices/${k}/wake`)
    ElMessage.success(t('wol.sent', { count: r.sent }))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    waking[k] = false
  }
}

// confirmPower 确认后执行客户端的电源操作
async function confirmPower(d: Device, action: string) {
  const text: Record<string, string> = { shutdown: t('wol.shutdownConfirm'), reboot: t('wol.rebootConfirm'), sleep: t('wol.sleepConfirm') }
  try {
    await ElMessageBox.confirm(text[action] ?? text.shutdown, d.name, { type: 'warning' })
  } catch {
    return
  }
  await power(d, action)
}

// power 执行电源操作：关机三种方式都支持，重启与睡眠只有客户端方式支持
async function power(d: Device, action: string) {
  const k = d.key ?? ''
  stopping[k] = true
  try {
    await api.post(`/api/wol/devices/${k}/shutdown`, { action })
    const done: Record<string, string> = { shutdown: t('wol.shutdownDone'), reboot: t('wol.rebootDone'), sleep: t('wol.sleepDone') }
    ElMessage.success(done[action] ?? done.shutdown)
    // 客户端确认后即离线，刷新状态
    load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    stopping[k] = false
  }
}

function openAgent(d: Device) {
  agentDevice.value = d
  agentVisible.value = true
}

function openBemfa() {
  bemfaForm.value = { ...bemfa.value.settings }
  bemfaVisible.value = true
}

async function saveBemfa() {
  if (readonly.value) {
    return
  }
  bemfaSaving.value = true
  try {
    bemfa.value = await api.put<BemfaView>('/api/wol/bemfa', bemfaForm.value)
    bemfaVisible.value = false
    ElMessage.success(t('common.saved'))
    // 连接在后台建立，稍后刷新状态
    setTimeout(load, 1500)
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    bemfaSaving.value = false
  }
}

async function remove(d: Device) {
  try {
    await api.del(`/api/wol/devices/${d.key}`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

onMounted(() => {
  load()
  loadTargets()
  polling.start()
})
</script>

<style scoped>
.dev-icon {
  width: 34px;
  height: 34px;
  border-radius: var(--g-radius-sm);
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-secondary);
}
.dev-icon.online {
  background: var(--el-color-success-light-9);
  color: var(--el-color-success);
}
.wake {
  margin-left: var(--g-space-2) !important;
}
/* 按钮较多时窄屏会换行，换行后的“关机”“唤醒”与其他卡片一样靠右 */
.wol-card :deep(.entity-actions) {
  justify-content: flex-end;
}
/* 同一行卡片等高时，把底部操作区推到卡片底部，各卡片的按钮对齐，空白留在字段区与操作区之间（紧凑视图为单行布局，不处理） */
.wol-card:not(.is-compact) {
  display: flex;
  flex-direction: column;
}
.wol-card:not(.is-compact) :deep(.entity-foot) {
  margin-top: auto;
}
.full {
  width: 100%;
}
.opt-meta {
  margin-left: var(--g-space-3);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.opt-warn {
  margin-left: var(--g-space-3);
  font-size: var(--g-fs-sm);
  color: var(--el-color-warning);
}
.form-help.warn {
  color: var(--el-color-warning);
}
.caret {
  margin-left: var(--g-space-0);
}
.mode-opt {
  display: flex;
  flex-direction: column;
  line-height: 1.4;
  padding: var(--g-space-1) 0;
}
.mode-desc {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  white-space: normal;
}
.http-url {
  display: flex;
  gap: var(--g-space-2);
  width: 100%;
}
.http-method {
  width: 110px;
  flex: none;
}
.check-row {
  display: flex;
  gap: var(--g-space-2);
  width: 100%;
}
.check-mode {
  width: 100px;
  flex: none;
}
.presets {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-0) var(--g-space-1);
  width: 100%;
}
.presets .el-button {
  margin-left: 0;
}
.dot {
  display: inline-block;
  width: 7px;
  height: 7px;
  margin-left: var(--g-space-2);
  border-radius: 50%;
  background: var(--el-color-info);
}
.dot.ok {
  background: var(--el-color-success);
}
.dot.bad {
  background: var(--el-color-danger);
}
.bemfa-steps {
  margin-bottom: var(--g-space-6);
}
.bemfa-steps ol {
  margin: 0;
  padding-left: calc(var(--g-space-6) + var(--g-space-0));
  line-height: 1.7;
}
</style>

<style>
/* 关机方式下拉的选项有两行（名称与说明），取消固定行高；窄屏时说明换行 */
.wol-mode-popper .el-select-dropdown__item {
  height: auto;
  max-width: min(520px, 92vw);
}
</style>

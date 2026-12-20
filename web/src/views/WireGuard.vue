<template>
  <div>
    <PageHeader title="WireGuard" doc="modules/tunnels#wireguard" :desc="t('wireguard.desc')" :icon="Lock">
      <ResetConfigButton v-if="!isReadonly" base="/api/wireguard" :desc="t('components.resetConfig.wireguard')" @done="load" />
    </PageHeader>

    <div class="g-card">
      <div class="g-card-head g-sticky-bar">
        <div class="g-card-title"><Lock :size="16" />{{ t('wireguard.instances') }}</div>
        <div class="head-actions">
          <ListTools :gl="gl" size="small" />
          <CompactToggle v-model="compact" size="small" />
          <el-button v-if="!isReadonly" type="primary" size="small" :icon="Plus" @click="openEditor()">{{ t('wireguard.addInstance') }}</el-button>
        </div>
      </div>
      <div class="g-card-body">
        <GroupedList :gl="gl" :error="loadError" @retry="load" :compact="compact" grid :empty-text="t('wireguard.noInstances')" :empty-image-size="60">
          <template #item="{ it, item: v, sorting, bind }">
            <EntityCard v-bind="bind" :off="!v.enable" :compact="compact || sorting">
              <template v-if="sorting" #lead>
                <SortCheck :gl="gl" :id="it.id" />
              </template>
              <template #title>{{ v.name }}</template>
              <template #sub><span class="mono">{{ v.iface || v.ifName }}</span><template v-if="v.remark"> · {{ v.remark }}</template></template>
              <template #status><StatusBadge v-bind="badgeOf(v)" /></template>
              <Field :label="t('wireguard.addresses')" mono>{{ v.addresses }}</Field>
              <Field :label="t('wireguard.listenPort')" mono>{{ portText(v) }}</Field>
              <Field :label="t('wireguard.peers')">{{ peersText(v) }}</Field>
              <Field v-if="v.kind" :label="t('wireguard.driver')">{{ kindText(v.kind) }}</Field>
              <Field :label="t('wireguard.publicKey')" mono wide>
                <span class="key-line">{{ v.publicKey }}<el-button text size="small" :icon="Copy" :aria-label="t('wireguard.copyPublicKey')" @click="copyText(v.publicKey)" /></span>
              </Field>
              <Field v-if="v.enable && v.autoFirewall && v.firewall" :label="t('common.firewallTag')" wide>
                <span class="fw-status" :class="{ 'is-failed': v.firewallFailed }">{{ v.firewall }}</span>
              </Field>
              <template v-if="sorting" #actions>
                <SortMoves :gl="gl" :it="it" />
              </template>
              <template v-else #actions>
                <el-switch :model-value="v.enable" :disabled="isReadonly" :aria-label="t('common.toggleItem', { name: v.name || '-' })" size="small" @change="(x: boolean | string | number) => toggle(v.key, Boolean(x))" />
                <el-button v-if="!isReadonly" text size="small" :icon="RefreshCw" :disabled="!v.enable" @click="restart(v.key)">{{ t('common.restart') }}</el-button>
                <el-button text size="small" :icon="isReadonly ? Eye : Pencil" @click="openEditor(v)">{{ editText }}</el-button>
                <el-button v-if="!isReadonly" text size="small" :icon="CopyPlus" @click="openEditor(v, true)">{{ t('common.duplicate') }}</el-button>
                <el-popconfirm v-if="!isReadonly" :title="t('wireguard.confirmDelete')" width="300" @confirm="remove(v.key)">
                  <template #reference>
                    <el-button text size="small" type="danger" :icon="Trash2">{{ t('common.delete') }}</el-button>
                  </template>
                </el-popconfirm>
              </template>
            </EntityCard>
          </template>
        </GroupedList>
      </div>
    </div>

    <!-- 每个已启用实例的运行详情与对端状态 -->
    <div v-for="st in enabledStatuses" :key="st.key" class="g-card">
      <div class="g-card-head">
        <div class="g-card-title">
          <Waypoints :size="16" />{{ st.name }}
          <span v-if="st.peers.length" class="g-card-desc">{{ t('wireguard.onlineCount', { online: st.online, count: st.peers.length }) }}</span>
        </div>
      </div>
      <div class="g-card-body">
        <el-alert v-if="st.error" type="error" :title="st.error" :closable="false" show-icon class="block-gap" />
        <el-alert v-for="n in st.notes" :key="n" type="warning" :title="n" :closable="false" show-icon class="block-gap" />
        <div v-if="st.status === 'running' && !st.peers.length" class="help block">{{ t('wireguard.noPeers') }}</div>
        <div v-if="st.peers.length" class="peers">
          <div v-for="p in st.peers" :key="p.publicKey" class="peer">
            <StatusBadge v-bind="peerBadge(p)" />
            <div class="peer-main">
              <div class="peer-name">{{ p.name || p.publicKey.slice(0, 8) }}</div>
              <div class="peer-sub mono">
                {{ p.endpoint || t('wireguard.noEndpoint') }} · {{ handshakeText(p.lastHandshake) }}
              </div>
            </div>
            <div class="peer-os mono">
              <div>↓ {{ formatBytes(p.rx) }} ↑ {{ formatBytes(p.tx) }}</div>
            </div>
            <el-button v-if="!isReadonly && exportable(st.key, p.name)" text size="small" :icon="QrCode" @click="openExport(st.key, p.name)">{{ t('wireguard.peerConfig') }}</el-button>
          </div>
        </div>
      </div>
    </div>

    <LogCard url="/api/wireguard/logs" :clearable="!isReadonly" />

    <!-- 实例编辑 -->
    <el-dialog v-model="editorVisible" :title="isReadonly ? t('viewState.viewItem') : editing.key ? t('wireguard.editInstance') : t('wireguard.addInstance')" width="720px" :fullscreen="isMobile" :before-close="editorGuard.beforeClose">
      <CopyHint :from="copyFrom" secrets />
      <el-form :model="editing" label-width="140px" :label-position="labelPosition" :disabled="isReadonly">
        <el-form-item :label="t('common.name')"><el-input v-model="editing.name" :placeholder="t('wireguard.namePlaceholder')" /></el-form-item>
        <GroupInput v-model="editing.group" :groups="gl.groupNames.value" />
        <el-form-item :label="t('common.enable')"><el-switch v-model="editing.enable" /></el-form-item>
        <el-form-item :label="t('wireguard.addresses')">
          <el-input v-model="editing.addresses" :placeholder="t('wireguard.addressesPlaceholder')" class="mono" />
          <div class="form-help">{{ t('wireguard.addressesHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('wireguard.listenPort')">
          <el-input-number v-model="editing.listenPort" :min="0" :max="65535" :controls="false" class="port-input" />
          <div class="form-help">{{ t('wireguard.listenPortHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('wireguard.publicEndpoint')">
          <el-input v-model="editing.publicEndpoint" :placeholder="t('wireguard.publicEndpointPlaceholder')" class="mono" />
          <div class="form-help">{{ t('wireguard.publicEndpointHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('wireguard.privateKey')">
          <SecretInput v-model="editing.privateKey" :placeholder="t('wireguard.privateKeyPlaceholder')" class="mono" :reveal="secretOf(secretKey && `/api/wireguard/instances/${secretKey}/secrets`, 'privateKey')" />
          <div class="form-help">{{ t('wireguard.privateKeyHelp') }}</div>
        </el-form-item>

        <el-divider content-position="left">{{ t('wireguard.routing') }}</el-divider>
        <el-form-item :label="t('wireguard.forward')">
          <el-switch v-model="editing.forward" @change="onForwardChange" />
          <div class="form-help">{{ t('wireguard.forwardHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('wireguard.masquerade')">
          <el-switch v-model="editing.masquerade" :disabled="!editing.forward" />
          <div class="form-help">{{ t('wireguard.masqueradeHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('common.autoFirewall')">
          <el-switch v-model="editing.autoFirewall" />
          <div class="form-help">{{ t('wireguard.autoFirewallHelp') }}</div>
        </el-form-item>

        <el-divider content-position="left">{{ t('wireguard.peers') }}</el-divider>
        <div v-if="!editing.peers.length" class="help block peer-empty">{{ t('wireguard.noPeerConfigured') }}</div>
        <div v-for="(p, i) in editing.peers" :key="i" class="peer-edit">
          <div class="peer-edit-head">
            <el-switch v-model="p.enable" size="small" :aria-label="t('common.toggleItem', { name: p.name || '-' })" />
            <el-input v-model="p.name" size="small" :placeholder="t('wireguard.peerNamePlaceholder')" class="peer-name-input" />
            <!-- 已保存且密钥对由 Gately 生成的对端可以导出配置，网卡未运行时也能导出 -->
            <el-button v-if="!isReadonly && editing.key && p.privateKey && savedPeers.has(p.name)" text size="small" :icon="QrCode" @click="openExport(editing.key, p.name)">{{ t('wireguard.peerConfig') }}</el-button>
            <!-- 展开收起只是查看，只读查看时也可用（显式 false 不随表单禁用） -->
            <el-button text size="small" :icon="Settings2" :disabled="false" @click="p.$open = !p.$open">{{ p.$open ? t('wireguard.collapse') : t('wireguard.expand') }}</el-button>
            <el-button text size="small" type="danger" :icon="Trash2" :aria-label="t('common.delete')" @click="editing.peers.splice(i, 1)" />
          </div>
          <div v-show="p.$open" class="peer-edit-body">
            <el-form-item :label="t('wireguard.publicKey')">
              <div class="key-row">
                <el-input v-model="p.publicKey" :placeholder="t('wireguard.peerPublicKeyPlaceholder')" class="mono" @input="onPublicKeyInput(p)" />
                <el-button :icon="KeyRound" :loading="p.$gen" @click="genKeyPair(p)">{{ t('wireguard.generateKeyPair') }}</el-button>
              </div>
              <div class="form-help">{{ p.privateKey ? t('wireguard.generatedKeyHelp') : t('wireguard.peerPublicKeyHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('wireguard.presharedKey')">
              <div class="key-row">
                <SecretInput v-model="p.presharedKey" :placeholder="t('wireguard.presharedKeyPlaceholder')" class="mono" />
                <el-button :icon="KeyRound" @click="genPSK(p)">{{ t('wireguard.generate') }}</el-button>
              </div>
            </el-form-item>
            <el-form-item :label="t('wireguard.allowedIPs')">
              <el-input v-model="p.allowedIPs" :placeholder="t('wireguard.allowedIPsPlaceholder')" class="mono" />
              <div class="form-help">{{ t('wireguard.allowedIPsHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('wireguard.endpoint')">
              <el-input v-model="p.endpoint" :placeholder="t('wireguard.endpointPlaceholder')" class="mono" />
              <div class="form-help">{{ t('wireguard.endpointHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('wireguard.keepalive')">
              <el-input-number v-model="p.keepalive" :min="0" :max="65535" :controls="false" class="port-input" />
              <div class="form-help">{{ t('wireguard.keepaliveHelp') }}</div>
            </el-form-item>
            <template v-if="p.privateKey">
              <el-form-item :label="t('wireguard.clientAllowedIPs')">
                <el-input v-model="p.clientAllowedIPs" :placeholder="clientAllowedDefault" class="mono" />
                <div class="form-help">{{ t('wireguard.clientAllowedIPsHelp') }}</div>
              </el-form-item>
              <el-form-item :label="t('wireguard.clientDNS')">
                <el-input v-model="p.clientDNS" :placeholder="t('wireguard.clientDNSPlaceholder')" class="mono" />
              </el-form-item>
            </template>
            <el-form-item :label="t('common.remark')"><el-input v-model="p.remark" /></el-form-item>
          </div>
        </div>
        <el-button class="add-peer" :icon="Plus" @click="addPeer">{{ t('wireguard.addPeer') }}</el-button>

        <el-divider content-position="left">{{ t('wireguard.advanced') }}</el-divider>
        <el-form-item :label="t('wireguard.ifName')">
          <el-input v-model="editing.ifName" placeholder="wg0" class="mono" />
          <div class="form-help">{{ t('wireguard.ifNameHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('wireguard.driver')">
          <el-select v-model="editing.driver">
            <el-option value="auto" :label="t('wireguard.driverAuto')" />
            <el-option value="kernel" :label="t('wireguard.driverKernel')" />
            <el-option value="userspace" :label="t('wireguard.driverUserspace')" />
          </el-select>
          <div class="form-help">{{ t('wireguard.driverHelp') }}</div>
        </el-form-item>
        <el-form-item label="MTU">
          <el-input-number v-model="editing.mtu" :min="0" :max="9000" :controls="false" class="port-input" />
          <div class="form-help">{{ t('wireguard.mtuHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('common.remark')"><el-input v-model="editing.remark" /></el-form-item>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="editorGuard.close()" @save="save" />
      </template>
    </el-dialog>

    <!-- 对端配置导出 -->
    <el-dialog v-model="exportVisible" :title="t('wireguard.peerConfigTitle', { name: exportName })" width="560px" :fullscreen="isMobile">
      <div v-if="exportText" class="export">
        <img v-if="exportQR" :src="exportQR" class="export-qr" :alt="t('wireguard.qrAlt')" />
        <div class="form-help">{{ t('wireguard.exportHelp') }}</div>
        <el-input :model-value="exportText" type="textarea" :rows="12" readonly class="mono" />
      </div>
      <template #footer>
        <el-button :icon="Copy" @click="copyText(exportText)">{{ t('common.copy') }}</el-button>
        <el-button type="primary" :icon="Download" @click="downloadExport">{{ t('wireguard.download') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'
import { Copy, CopyPlus, Download, Eye, KeyRound, Lock, Pencil, Plus, QrCode, RefreshCw, Settings2, Trash2, Waypoints } from 'lucide-vue-next'
import { api, errorText, formatBytes } from '../api'
import { isReadonly } from '../nav'
import EditFooter from '../components/EditFooter.vue'
import { useEditGuard } from '../composables/useEditGuard'
import SecretInput from '../components/SecretInput.vue'
import { secretOf } from '../secrets'
import CopyHint from '../components/CopyHint.vue'
import { createItem, uniqueName, type CopySource } from '../copyDraft'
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
import ResetConfigButton from '../components/ResetConfigButton.vue'
import { useFormLayout } from '../composables/useIsMobile'
import { usePolling } from '../composables/usePolling'
import { nextPeerAddress } from '../wireguard'

// Peer 与后端对端字段一致；$ 开头的字段只在编辑框中使用，提交前去掉
interface Peer {
  name: string
  enable: boolean
  publicKey: string
  // privateKey 非空表示密钥对由 Gately 生成，可以导出对端配置
  privateKey: string
  presharedKey: string
  endpoint: string
  allowedIPs: string
  keepalive: number
  clientAllowedIPs: string
  clientDNS: string
  remark: string
  $open?: boolean
  $gen?: boolean
}
interface Instance {
  key?: string
  name: string
  group?: string
  enable: boolean
  ifName: string
  privateKey: string
  listenPort: number
  addresses: string
  mtu: number
  driver: string
  forward: boolean
  masquerade: boolean
  autoFirewall: boolean
  publicEndpoint: string
  peers: Peer[]
  remark: string
}
type InstanceView = Instance & {
  key: string
  publicKey: string
  // status 为 stopped、error 或 running
  status: string
  error?: string
  iface?: string
  kind?: string
  firewall?: string
  firewallFailed?: boolean
}
interface PeerStatus {
  name: string
  publicKey: string
  endpoint?: string
  lastHandshake?: string
  rx: number
  tx: number
  online: boolean
}
interface Status {
  key: string
  name: string
  enable: boolean
  status: string
  error?: string
  notes: string[]
  iface?: string
  kind?: string
  listenPort?: number
  publicKey: string
  online: number
  peers: PeerStatus[]
}

const { t } = useI18n()
const loadError = ref('')
const { isMobile, labelPosition } = useFormLayout()

const instances = ref<InstanceView[]>([])
const statuses = ref<Status[]>([])
const saving = ref(false)
const polling = usePolling(refresh, 5000)

const compact = useCompactView('wireguard.instances')
const gl = useGroupedList<InstanceView>({
  storageKey: 'wireguard.instances.groups',
  items: () => instances.value,
  base: '/api/wireguard/instances',
  reload: load,
  matches: (v, q) => [v.name, v.group ?? '', v.remark, v.ifName, v.addresses, ...v.peers.map((p) => p.name)].join('\n').toLowerCase().includes(q),
})

const enabledStatuses = computed(() => statuses.value.filter((s) => s.enable))

function statusOf(key: string): Status | undefined {
  return statuses.value.find((s) => s.key === key)
}

function kindText(kind: string): string {
  return kind === 'kernel' ? t('wireguard.kindKernel') : t('wireguard.kindUserspace')
}

// portText 显示监听端口：随机端口运行后显示实际端口
function portText(v: InstanceView): string {
  if (v.listenPort) {
    return String(v.listenPort)
  }
  const p = statusOf(v.key)?.listenPort
  return p ? t('wireguard.randomPortIs', { port: p }) : t('wireguard.randomPort')
}

function peersText(v: InstanceView): string {
  const st = statusOf(v.key)
  const enabled = v.peers.filter((p) => p.enable).length
  if (v.enable && st?.status === 'running') {
    return t('wireguard.onlineCount', { online: st.online, count: enabled })
  }
  return String(enabled)
}

function badgeOf(v: InstanceView): { type: StatusType; text: string; title?: string } {
  if (!v.enable) {
    return { type: 'off', text: t('wireguard.notEnabled') }
  }
  const s = statusOf(v.key)
  const err = v.error || s?.error
  if (err) {
    return { type: 'error', text: t('wireguard.error'), title: err }
  }
  if ((s?.status || v.status) === 'running') {
    return { type: 'running', text: t('wireguard.running') }
  }
  return { type: 'pending', text: t('wireguard.starting') }
}

function peerBadge(p: PeerStatus): { type: StatusType; text: string } {
  if (p.online) {
    return { type: 'running', text: t('wireguard.online') }
  }
  return { type: 'off', text: t('wireguard.offline') }
}

// handshakeText 把最近一次握手时间写成“N 秒/分钟/小时前”
function handshakeText(iso?: string): string {
  if (!iso) {
    return t('wireguard.neverHandshake')
  }
  const sec = Math.max(0, Math.round((Date.now() - new Date(iso).getTime()) / 1000))
  if (sec < 60) {
    return t('wireguard.handshakeSec', { n: sec })
  }
  if (sec < 3600) {
    return t('wireguard.handshakeMin', { n: Math.floor(sec / 60) })
  }
  if (sec < 86400) {
    return t('wireguard.handshakeHour', { n: Math.floor(sec / 3600) })
  }
  return t('wireguard.handshakeDay', { n: Math.floor(sec / 86400) })
}

// exportable 判断对端能否导出配置：密钥对由 Gately 生成（视图中私钥为占位符）
function exportable(key: string, name: string): boolean {
  const inst = instances.value.find((v) => v.key === key)
  return !!inst?.peers.find((p) => p.name === name && p.privateKey)
}

async function copyText(s: string) {
  try {
    await navigator.clipboard.writeText(s)
    ElMessage.success(t('common.copied'))
  } catch {
    ElMessage.error(t('wireguard.copyFailed'))
  }
}

async function load() {
  try {
    const [list, st] = await Promise.all([api.get<InstanceView[]>('/api/wireguard/instances'), api.get<Status[]>('/api/wireguard/status')])
    instances.value = list
    statuses.value = st
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  }
}

async function refresh() {
  await load()
}

// ---- 实例编辑 ----

const editorVisible = ref(false)
const editing = ref<Instance>(emptyInstance())
// 编辑弹窗的未保存保护：Esc、遮罩、关闭按钮、路由离开、刷新与搜索跳转都会先询问；只读查看不保护
// 对端的 $open 与 $gen 只是界面状态（展开、生成密钥中），比较时去掉，展开收起不算修改
const editorGuard = useEditGuard({
  visible: editorVisible,
  value: () => ({ ...editing.value, peers: editing.value.peers.map(({ $open: _open, $gen: _gen, ...q }) => q) }),
  disabled: () => isReadonly.value,
})
// 只读查看时编辑入口显示为「查看」
const editText = computed(() => (isReadonly.value ? t('viewState.view') : t('common.edit')))
const copyFrom = ref<CopySource | null>(null)
const secretKey = computed(() => editing.value.key || copyFrom.value?.key)
// savedPeers 是打开编辑框时已保存的对端名称：新增或改名后未保存的对端还不能导出
const savedPeers = ref(new Set<string>())

// clientAllowedDefault 是导出配置 AllowedIPs 的默认值：本实例的网段
const clientAllowedDefault = computed(() => t('wireguard.clientAllowedIPsPlaceholder'))

function emptyInstance(): Instance {
  return {
    name: '',
    group: '',
    enable: true,
    ifName: nextIfName(),
    privateKey: '',
    listenPort: 51820,
    addresses: '10.8.0.1/24',
    mtu: 1420,
    driver: 'auto',
    forward: false,
    masquerade: false,
    autoFirewall: true,
    publicEndpoint: '',
    peers: [],
    remark: '',
  }
}

function emptyPeer(): Peer {
  return {
    name: '',
    enable: true,
    publicKey: '',
    privateKey: '',
    presharedKey: '',
    endpoint: '',
    allowedIPs: '',
    keepalive: 0,
    clientAllowedIPs: '',
    clientDNS: '',
    remark: '',
  }
}

// nextIfName 返回未被其他实例使用的 wgN
function nextIfName(): string {
  const used = new Set(instances.value.map((v) => v.ifName))
  for (let i = 0; ; i++) {
    if (!used.has(`wg${i}`)) {
      return `wg${i}`
    }
  }
}

function pickInstance(v: InstanceView): Instance {
  const base = emptyInstance()
  const out = { key: v.key } as Instance
  for (const k of Object.keys(base) as (keyof Instance)[]) {
    ;(out as unknown as Record<string, unknown>)[k] = v[k] ?? base[k]
  }
  out.peers = (v.peers || []).map((p) => ({ ...emptyPeer(), ...p, $open: false }))
  return out
}

function openEditor(v?: InstanceView, copy = false) {
  editing.value = v ? pickInstance(v) : emptyInstance()
  copyFrom.value = null
  savedPeers.value = new Set(v && !copy ? v.peers.map((p) => p.name) : [])
  if (v && copy) {
    copyFrom.value = { key: v.key, name: v.name }
    editing.value.key = ''
    editing.value.name = uniqueName(v.name, instances.value.map((x) => x.name))
    editing.value.ifName = nextIfName()
    // 副本是另一台设备的身份，私钥由后端重新生成；先停用，改完端口与地址再启用
    editing.value.privateKey = ''
    editing.value.enable = false
  }
  editorVisible.value = true
}

// 关闭转发时一并关闭源地址转换（后端要求转换依赖转发）
function onForwardChange(on: boolean | string | number) {
  if (!on) {
    editing.value.masquerade = false
  }
}

// addPeer 新增对端：自动生成密钥对，并按本实例网段分配下一个空闲地址
async function addPeer() {
  const p = emptyPeer()
  p.$open = true
  p.name = uniqueName('peer', editing.value.peers.map((x) => x.name))
  p.allowedIPs = nextPeerAddress(editing.value.addresses, editing.value.peers.map((x) => x.allowedIPs))
  editing.value.peers.push(p)
  await genKeyPair(editing.value.peers[editing.value.peers.length - 1])
}

// 手动修改公钥时，原来生成的私钥不再匹配，清空它（之后不能导出配置）
function onPublicKeyInput(p: Peer) {
  p.privateKey = ''
}

async function genKeyPair(p: Peer) {
  p.$gen = true
  try {
    const kp = await api.post<{ privateKey: string; publicKey: string }>('/api/wireguard/keypair')
    p.privateKey = kp.privateKey
    p.publicKey = kp.publicKey
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    p.$gen = false
  }
}

async function genPSK(p: Peer) {
  try {
    const r = await api.post<{ presharedKey: string }>('/api/wireguard/psk')
    p.presharedKey = r.presharedKey
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function save() {
  const { key, ...rest } = editing.value
  const body = {
    ...rest,
    peers: rest.peers.map((p) => {
      const { $open, $gen, ...q } = p
      void $open
      void $gen
      return q
    }),
  }
  if (!body.name.trim()) {
    body.name = body.ifName || 'wireguard'
  }
  saving.value = true
  try {
    if (key) {
      await api.put(`/api/wireguard/instances/${key}`, body)
    } else {
      await createItem('/api/wireguard/instances', body, copyFrom.value)
    }
    editorVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function toggle(key: string, enable: boolean) {
  try {
    await api.put(`/api/wireguard/instances/${key}/enable`, { enable })
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function restart(key: string) {
  try {
    await api.post(`/api/wireguard/instances/${key}/restart`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function remove(key: string) {
  try {
    await api.del(`/api/wireguard/instances/${key}`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// ---- 对端配置导出 ----

const exportVisible = ref(false)
const exportName = ref('')
const exportText = ref('')
const exportQR = ref('')

async function openExport(key: string, name: string) {
  try {
    const r = await api.get<{ name: string; config: string }>(`/api/wireguard/instances/${key}/peers/${encodeURIComponent(name)}/config`)
    exportName.value = r.name
    exportText.value = r.config
    exportQR.value = await QRCode.toDataURL(r.config, { margin: 1, width: 280, errorCorrectionLevel: 'M' })
    exportVisible.value = true
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function downloadExport() {
  const blob = new Blob([exportText.value], { type: 'text/plain' })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  // WireGuard 客户端按文件名命名隧道，只保留字母、数字与 _ = + . -
  a.download = (exportName.value.replace(/[^A-Za-z0-9_=+.-]/g, '_').slice(0, 15) || 'wg') + '.conf'
  a.click()
  URL.revokeObjectURL(a.href)
}

onMounted(() => {
  load().catch((e) => ElMessage.error((e as Error).message))
  polling.start()
})
</script>

<style scoped>
.block-gap {
  margin-bottom: 12px;
}
.head-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.key-line {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  overflow-wrap: anywhere;
}
.peers {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.peer {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 0;
  border-bottom: 1px solid var(--g-border);
}
.peer:last-child {
  border-bottom: none;
}
.peer-main {
  flex: 1;
  min-width: 0;
}
.peer-name {
  font-weight: 500;
}
.peer-sub {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  overflow-wrap: anywhere;
}
.peer-os {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  text-align: right;
  white-space: nowrap;
}
.fw-status {
  overflow-wrap: anywhere;
}
.fw-status.is-failed {
  color: var(--el-color-warning);
}
.port-input {
  width: 140px;
}
.peer-empty {
  margin-bottom: 12px;
}
.peer-edit {
  border: 1px solid var(--g-border);
  border-radius: 8px;
  padding: 8px 10px;
  margin-bottom: 10px;
}
.peer-edit-head {
  display: flex;
  align-items: center;
  gap: 8px;
}
.peer-name-input {
  flex: 1;
  min-width: 0;
}
.peer-edit-body {
  margin-top: 12px;
}
.key-row {
  display: flex;
  gap: 8px;
  width: 100%;
}
.key-row > :first-child {
  flex: 1;
  min-width: 0;
}
.add-peer {
  margin-bottom: 8px;
}
.export {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}
.export-qr {
  width: 240px;
  height: 240px;
  image-rendering: pixelated;
}
@media (max-width: 640px) {
  .peer {
    flex-wrap: wrap;
    row-gap: 4px;
  }
  .peer-main {
    flex: 1 1 0;
  }
  .peer-os {
    flex-basis: 100%;
    text-align: left;
    padding-left: 2px;
  }
  .key-row {
    flex-wrap: wrap;
  }
}
</style>

<template>
  <div>
    <PageHeader :title="t('cloudflared.title')" doc="modules/tunnels" :desc="t('cloudflared.desc')" :icon="Cloud">
      <CompactToggle v-model="compact" />
      <ListTools :gl="gl" :placeholder="t('groupSort.search')" />
      <ResetConfigButton v-if="!readonly" base="/api/cloudflared" :desc="t('components.resetConfig.cloudflared')" @done="onReset" />
      <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openEditor()">{{ t('cloudflared.addTunnel') }}</el-button>
    </PageHeader>

    <el-alert v-if="binError" type="warning" :title="binError" :closable="false" show-icon class="block-gap">
      <el-button v-if="!readonly" size="small" type="primary" :icon="Download" @click="installer?.install()">{{ t('components.programInstall.install') }}</el-button>
    </el-alert>

    <ListSkeleton v-if="!loaded" grid />
    <GroupedList v-else :gl="gl" :error="loadError" @retry="loadTunnels" :compact="compact" grid :empty-text="t('cloudflared.empty')">
      <template v-if="!readonly" #empty>
        <el-button type="primary" :icon="Plus" @click="openEditor()">{{ t('cloudflared.addTunnel') }}</el-button>
      </template>
      <template #item="{ it, item: tn, sorting, bind }">
        <EntityCard v-bind="bind" :off="!tn.enable" :compact="compact || sorting" :clickable="!sorting" :click-label="t('common.edit')" @open="openEditor(tn)">
          <template v-if="sorting" #lead>
            <SortCheck :gl="gl" :id="it.id" />
          </template>
          <template #title>{{ tn.name }}</template>
          <template #sub>{{ tn.mode === 'token' ? t('cloudflared.modeToken') : t('cloudflared.modeQuick') }}<template v-if="tn.remark"> · {{ tn.remark }}</template></template>
          <template #status><StatusBadge v-bind="tunnelBadge(tn)" /></template>
          <Field v-if="tn.mode === 'quick'" :label="t('cloudflared.localService')" mono>{{ tn.service }}</Field>
          <Field v-if="tn.mode === 'quick'" :label="t('cloudflared.publicAddr')" mono wide>
            <UrlLink v-if="tn.url" :href="tn.url" />
            <span v-else class="muted">{{ tn.state.running ? t('cloudflared.requesting') : '—' }}</span>
          </Field>
          <Field v-if="tn.mode === 'token'" :label="t('cloudflared.edgeConnections')" mono>{{ tn.connections }}</Field>
          <Field v-if="tn.tunnelId" :label="t('cloudflared.tunnelId')" mono wide>{{ tn.tunnelId }}</Field>
          <Field :label="t('cloudflared.protocol')" mono>{{ tn.protocol || 'auto' }}</Field>
          <template v-if="sorting" #actions>
            <SortMoves :gl="gl" :it="it" />
          </template>
          <template v-else #actions>
            <el-switch :model-value="tn.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: tn.name || '-' })" size="small" @change="(v: boolean | string | number) => toggle(tn, Boolean(v))" />
            <RowActions :items="actionsOf(tn)" />
          </template>
        </EntityCard>
      </template>
    </GroupedList>

    <ProgramPathCard :title="t('cloudflared.program')" :version="version" :readonly="readonly" :saving="savingSettings" label-width="110px" @save="saveSettings">
      <el-form-item :label="t('cloudflared.binary')">
        <el-input v-model="binPath" :placeholder="binary || t('cloudflared.binaryPlaceholder')" class="mono" />
      </el-form-item>
    </ProgramPathCard>

    <!-- 在线安装、更新与卸载都会修改程序，只读账号不显示 -->
    <ProgramInstall v-if="!readonly" ref="installer" :key="resetCount" base="/api/cloudflared" :active-paths="[binary]" @changed="onInstalled" />

    <LogCard url="/api/cloudflared/logs" :clearable="!readonly" />

    <CloudflaredIngress ref="ingress" />

    <el-dialog v-model="editorVisible" :title="readonly ? t('viewState.viewItem') : editing.key ? t('cloudflared.editTunnel') : t('cloudflared.addTunnel')" width="560px" :fullscreen="isMobile" :before-close="editorGuard.beforeClose">
      <CopyHint :from="copyFrom" secrets />
      <el-form ref="formRef" :model="editing" :rules="rules" label-width="110px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
        <el-form-item :label="t('common.name')" prop="name"><el-input v-model="editing.name" /></el-form-item>
        <GroupInput v-model="editing.group" :groups="gl.groupNames.value" />
        <el-form-item :label="t('cloudflared.mode')">
          <el-radio-group v-model="editing.mode">
            <el-radio-button value="token">{{ t('cloudflared.modeToken') }}</el-radio-button>
            <el-radio-button value="quick">{{ t('cloudflared.modeQuick') }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <template v-if="editing.mode === 'token'">
          <el-form-item :label="t('cloudflared.token')" prop="token">
            <SecretInput v-model="editing.token" placeholder="eyJh…" :reveal="secretOf(secretKey && `/api/cloudflared/tunnels/${secretKey}/secrets`, 'token')" />
            <div class="form-help">{{ t('cloudflared.tokenHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('cloudflared.apiToken')">
            <SecretInput v-model="editing.apiToken" :placeholder="t('cloudflared.apiTokenPh')" :reveal="secretOf(secretKey && `/api/cloudflared/tunnels/${secretKey}/secrets`, 'apiToken')" />
            <div class="form-help">{{ t('cloudflared.apiTokenHelp') }} <a href="https://dash.cloudflare.com/profile/api-tokens" target="_blank" rel="noopener noreferrer">dash.cloudflare.com</a></div>
          </el-form-item>
        </template>
        <el-form-item v-else :label="t('cloudflared.localService')" prop="service">
          <el-input v-model="editing.service" placeholder="http://localhost:8080" class="mono" />
          <div class="form-help">{{ t('cloudflared.serviceHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('common.remark')"><el-input v-model="editing.remark" /></el-form-item>

        <!-- 连接协议、IP 版本与附加参数很少需要改，默认收起；改动过时打开编辑框自动展开 -->
        <AdvancedToggle v-model="adv.open.value" :count="adv.count.value" />
        <div v-show="adv.open.value">
          <el-form-item :label="t('cloudflared.protocol')">
            <el-select v-model="editing.protocol">
              <el-option label="auto" value="auto" />
              <el-option label="quic" value="quic" />
              <el-option label="http2" value="http2" />
            </el-select>
            <div class="form-help">{{ t('cloudflared.protocolHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('cloudflared.edgeIp')">
            <el-select v-model="editing.edgeIpVersion">
              <el-option label="auto" value="auto" />
              <el-option label="IPv4" value="4" />
              <el-option label="IPv6" value="6" />
            </el-select>
          </el-form-item>
          <ExtraConfigField
            v-model="editing.extraArgs"
            format="args"
            program="cloudflared tunnel"
            placeholder="--retries 10 --grace-period 60s"
            docs="https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/configure-tunnels/run-parameters/"
          />
        </div>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="editorGuard.close()" @save="save" />
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { Cloud, CopyPlus, Download, Eye, Pencil, Plus, RefreshCw, Route, Trash2 } from 'lucide-vue-next'
import { api, errorText } from '../api'
import SecretInput from '../components/SecretInput.vue'
import ExtraConfigField from '../components/ExtraConfigField.vue'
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
import UrlLink from '../components/UrlLink.vue'
import ProgramInstall from '../components/ProgramInstall.vue'
import ResetConfigButton from '../components/ResetConfigButton.vue'
import CloudflaredIngress from '../components/CloudflaredIngress.vue'
import { useFormLayout } from '../composables/useIsMobile'
import ListSkeleton from '../components/ListSkeleton.vue'
import RowActions, { type RowAction } from '../components/RowActions.vue'
import { logAction, objectTarget } from '../objectLogs'
import ProgramPathCard from '../components/ProgramPathCard.vue'
import AdvancedToggle from '../components/AdvancedToggle.vue'
import EditFooter from '../components/EditFooter.vue'
import { useEditGuard } from '../composables/useEditGuard'
import { useAdvancedFields } from '../composables/useAdvancedFields'
import { validateForm } from '../composables/useFormValidate'
import { isReadonly as readonly } from '../nav'
import { usePolling } from '../composables/usePolling'

interface Tunnel {
  key?: string
  name: string
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  enable: boolean
  mode: string
  token: string
  apiToken: string
  service: string
  protocol: string
  edgeIpVersion: string
  // extraArgs 为附加的 cloudflared tunnel 参数，插在 run / --url 之前
  extraArgs: string
  remark: string
}
// TunnelView 是后端返回的隧道，附带运行状态
interface TunnelView extends Tunnel {
  state: { running: boolean }
  error: string
  url?: string
  connections: number
  tunnelId?: string
}

const { t } = useI18n()
// 列表最近一次加载失败的原因，空为成功；接口出错时列表显示错误而不是空状态
const loadError = ref('')
// 首次加载完成前显示骨架屏，避免先闪出空状态
const loaded = ref(false)
const { isMobile, labelPosition } = useFormLayout()
const tunnels = ref<TunnelView[]>([])
const compact = useCompactView('cloudflared')
// 列表的搜索、分组与排序；顺序与分组的修改不会重启隧道
const gl = useGroupedList<TunnelView>({
  storageKey: 'cloudflared.groups',
  items: () => tunnels.value,
  base: '/api/cloudflared/tunnels',
  reload: loadTunnels,
  matches: (tn, q) => [tn.name, tn.group ?? '', tn.remark, tn.service, tn.url ?? '', tn.tunnelId ?? ''].join('\n').toLowerCase().includes(q),
})
const binPath = ref('')
const binary = ref('')
const version = ref('')
const binError = ref('')
const installer = ref<InstanceType<typeof ProgramInstall>>()
const ingress = ref<InstanceType<typeof CloudflaredIngress>>()
const editorVisible = ref(false)
const editing = ref<Tunnel>(empty())
const formRef = ref<FormInstance>()
const saving = ref(false)
const savingSettings = ref(false)
// 编辑框的未保存保护；只读账号只查看，不提示
const editorGuard = useEditGuard({ visible: editorVisible, value: () => editing.value, disabled: () => readonly.value })
// 高级设置：连接协议、边缘 IP 版本、附加参数与默认值不同时计数并自动展开
const adv = useAdvancedFields(() => {
  const e = editing.value
  return [e.protocol && e.protocol !== 'auto', e.edgeIpVersion && e.edgeIpVersion !== 'auto', e.extraArgs?.trim()]
}, ['extraArgs'])
// 与后端校验一致：名称必填，令牌模式需填令牌，快速隧道需填本地服务地址
const rules = computed<FormRules>(() => ({
  name: [{ required: true, whitespace: true, message: t('cloudflared.nameRequired'), trigger: 'blur' }],
  token: [{ required: true, whitespace: true, message: t('cloudflared.tokenRequired'), trigger: 'blur' }],
  service: [{ required: true, whitespace: true, message: t('cloudflared.serviceRequired'), trigger: 'blur' }],
}))
// 复制条目时的模板，普通新增与编辑时为 null
const copyFrom = ref<CopySource | null>(null)
// 查看密钥明文时取自哪个条目：复制时为模板，提交占位符即沿用模板的密钥
const secretKey = computed(() => editing.value.key || copyFrom.value?.key)
// 定时刷新，标签页在后台时暂停
const polling = usePolling(loadTunnels, 4000)

function empty(): Tunnel {
  return { name: '', enable: true, mode: 'token', token: '', apiToken: '', service: 'http://localhost:8080', protocol: 'auto', edgeIpVersion: 'auto', extraArgs: '', remark: '' }
}

function tunnelBadge(tn: TunnelView): { type: StatusType; text: string; title?: string } {
  if (!tn.enable) {
    return { type: 'off', text: t('cloudflared.deactivated') }
  }
  if (tn.error) {
    return { type: 'error', text: t('cloudflared.startFailed'), title: tn.error }
  }
  if (!tn.state.running) {
    return { type: 'warn', text: t('cloudflared.notRunning') }
  }
  if (tn.mode === 'token' && tn.connections === 0) {
    return { type: 'pending', text: t('cloudflared.connecting') }
  }
  return { type: 'running', text: t('common.running') }
}

async function loadTunnels() {
  try {
    tunnels.value = await api.get<TunnelView[]>('/api/cloudflared/tunnels')
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
    // 轮询失败时保留上一次的状态
  } finally {
    loaded.value = true
  }
}

// actionsOf 返回卡片的行内操作；只读账号只保留查看
function actionsOf(tn: TunnelView): RowAction[] {
  if (readonly.value) {
    return [{ key: 'view', label: t('viewState.view'), icon: Eye, primary: true, run: () => openEditor(tn) }, logAction(() => objectTarget('cloudflared', tn))]
  }
  const items: RowAction[] = [{ key: 'restart', label: t('common.restart'), icon: RefreshCw, disabled: !tn.enable, run: () => restart(tn) }]
  if (tn.mode === 'token') {
    items.push({ key: 'ingress', label: t('cloudflared.ingressButton'), icon: Route, title: tn.apiToken ? '' : t('cloudflared.ingressNeedsApi'), run: () => ingress.value?.open(tn.key!, tn.name) })
  }
  items.push(
    { key: 'edit', label: t('common.edit'), icon: Pencil, primary: true, run: () => openEditor(tn) },
    { key: 'copy', label: t('common.duplicate'), icon: CopyPlus, run: () => openEditor(tn, true) },
    logAction(() => objectTarget('cloudflared', tn)),
    { key: 'delete', label: t('common.delete'), icon: Trash2, danger: true, confirm: t('cloudflared.confirmDelete'), run: () => remove(tn) },
  )
  return items
}

async function loadSettings() {
  const r = await api.get<{ settings: { binPath: string }; binary: string; version: string; error: string }>('/api/cloudflared/settings')
  binPath.value = r.settings.binPath
  binary.value = r.binary
  version.value = r.version
  binError.value = r.error
}

// onInstalled 在安装、回滚、卸载后刷新程序信息与隧道状态
// resetCount 在恢复默认配置后递增，让在线安装卡片重新读取下载代理
const resetCount = ref(0)

async function onReset() {
  resetCount.value++
  await onInstalled()
}

async function onInstalled() {
  await Promise.all([loadSettings(), loadTunnels()])
}

async function saveSettings() {
  savingSettings.value = true
  try {
    await api.put('/api/cloudflared/settings', { binPath: binPath.value })
    ElMessage.success(t('common.saved'))
    await Promise.all([loadSettings(), loadTunnels()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    savingSettings.value = false
  }
}

// openEditor 打开编辑框：copy 为 true 时以 tn 为模板新建副本
function openEditor(tn?: TunnelView, copy = false) {
  copyFrom.value = null
  if (tn) {
    // 去掉运行状态、公网地址等只读字段，后端按未知字段拒绝请求
    const { state: _s, error: _e, url: _u, connections: _c, tunnelId: _i, ...tunnel } = tn
    editing.value = JSON.parse(JSON.stringify(tunnel))
    // 旧版本返回的数据没有附加参数
    editing.value.extraArgs ??= ''
    if (copy) {
      copyFrom.value = { key: tn.key ?? '', name: tn.name }
      editing.value.key = ''
      editing.value.name = uniqueName(tn.name, tunnels.value.map((x) => x.name))
    }
  } else {
    editing.value = empty()
  }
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
    if (key) {
      await api.put(`/api/cloudflared/tunnels/${key}`, body)
    } else {
      await createItem('/api/cloudflared/tunnels', body, copyFrom.value)
    }
    editorVisible.value = false
    await loadTunnels()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function toggle(tn: Tunnel, enable: boolean) {
  try {
    await api.put(`/api/cloudflared/tunnels/${tn.key}/enable`, { enable })
    await loadTunnels()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function restart(tn: Tunnel) {
  try {
    await api.post(`/api/cloudflared/tunnels/${tn.key}/restart`)
    await loadTunnels()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function remove(tn: Tunnel) {
  try {
    await api.del(`/api/cloudflared/tunnels/${tn.key}`)
    await loadTunnels()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

onMounted(() => {
  loadSettings()
  loadTunnels()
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
.muted {
  color: var(--el-text-color-secondary);
}
</style>

<template>
  <div class="ts-serve" data-testid="ts-services">
    <div class="serve-head">
      <div class="serve-title">
        <Boxes :size="15" />{{ t('tailscale.svcTitle') }}
        <el-tag v-if="view?.busy" size="small" type="info">{{ t('tailscale.serveApplying') }}</el-tag>
      </div>
      <el-button v-if="!isReadonly" size="small" :icon="Plus" data-testid="ts-service-add" @click="openEditor()">{{ t('tailscale.svcAdd') }}</el-button>
    </div>
    <div class="form-help">{{ t('tailscale.svcDesc') }}</div>

    <!-- 只在已有启用的 Service 时提示前提条件，没有用到该功能的实例不打扰 -->
    <template v-if="view && hasEnabled">
      <el-alert v-if="!view.running" type="info" :closable="false" show-icon class="gap" :title="t('tailscale.svcNotRunning')" />
      <template v-else>
        <el-alert v-if="!view.tagged" type="warning" :closable="false" show-icon class="gap" data-testid="ts-service-untagged" :title="t('tailscale.svcNotTagged')" />
        <el-alert v-if="!view.httpsReady && usesHttps" type="warning" :closable="false" show-icon class="gap" :title="t('tailscale.svcNoHttps')" />
        <el-alert v-if="hasWaiting" type="info" :closable="false" show-icon class="gap" data-testid="ts-service-waiting" :title="view.autoDefine ? t('tailscale.svcWaitingHelpAuto') : t('tailscale.svcWaitingHelp')" />
      </template>
    </template>
    <!-- 定义同步失败不影响本机发布，用警告级别 -->
    <el-alert v-if="(hasEnabled || view?.pendingDefinitions.length) && view?.definitionError" type="warning" :closable="false" show-icon class="gap error-text" data-testid="ts-service-definition-error" :title="t('tailscale.svcDefinitionFailed', { error: view.definitionError })" />
    <div v-for="p in pending" :key="p.name" class="pending" data-testid="ts-service-pending">
      <span class="rule-main error-text">{{ t('tailscale.svcPendingDelete', { name: p.name }) }}<template v-if="p.error"><br />{{ p.error }}</template></span>
      <div v-if="!isReadonly" class="rule-actions">
        <el-button v-if="view?.running" text size="small" :icon="RotateCw" data-testid="ts-service-pending-retry" @click="act('sync')">{{ t('common.retry') }}</el-button>
        <el-button text size="small" data-testid="ts-service-pending-keep" @click="act(`${p.name}/keep-definition`)">{{ t('tailscale.svcKeepDefinition') }}</el-button>
      </div>
    </div>
    <el-alert v-if="view?.error" type="error" :closable="false" show-icon class="gap error-text" :title="view.error" />

    <div v-if="view?.services.length" class="rules">
      <div v-for="s in view.services" :key="s.id" class="rule" :class="{ off: !s.enable }" data-testid="ts-service">
        <div class="rule-main">
          <div class="rule-line">
            <span class="svc-name mono">{{ s.name }}</span>
            <StatusBadge v-if="s.enable" :type="badges[s.state].type" :text="badges[s.state].text" />
            <el-tag v-for="tag in s.tags ?? []" :key="tag" size="small" type="info" class="mono">{{ tag }}</el-tag>
            <!-- 定义中不由 Gately 管理的标签：灰显，只能在管理后台移除 -->
            <el-tag v-for="tag in s.externalTags ?? []" :key="`ext-${tag}`" size="small" type="info" class="mono tag-external" :title="t('tailscale.svcExternalTags')" data-testid="ts-service-external-tag">{{ tag }}</el-tag>
          </div>
          <div v-for="e in s.endpoints" :key="e.port" class="rule-sub mono">
            <UrlLink v-if="e.url && e.proto !== 'tcp'" :href="e.url" />
            <template v-else>{{ e.proto }}://{{ e.url || `:${e.port}` }}</template>
            → {{ e.target }}<template v-if="e.proxyProtocol"> · PROXY v{{ e.proxyProtocol }}</template>
          </div>
          <div v-if="s.ips?.length || s.remark" class="rule-sub">{{ [s.ips?.join(', '), s.remark].filter(Boolean).join(' · ') }}</div>
          <div v-if="s.definition === 'external'" class="rule-sub external" data-testid="ts-service-external">
            <span>{{ s.definitionMismatch ? t('tailscale.svcExternalMismatch') : t('tailscale.svcExternal') }}</span>
            <el-popconfirm v-if="!isReadonly" :title="t('tailscale.svcClaimConfirm')" width="280" @confirm="act(`${s.name}/claim`)">
              <template #reference>
                <el-button link type="primary" size="small" data-testid="ts-service-claim">{{ t('tailscale.svcClaim') }}</el-button>
              </template>
            </el-popconfirm>
          </div>
          <div v-if="s.error" class="rule-error error-text">{{ s.error }}</div>
          <div v-if="s.definitionError" class="rule-error error-text">{{ t('tailscale.svcDefinitionFailed', { error: s.definitionError }) }}</div>
        </div>
        <div v-if="!isReadonly" class="rule-actions">
          <el-switch :model-value="s.enable" size="small" :aria-label="t('common.toggleItem', { name: s.name })" @change="(x: boolean | string | number) => toggle(s.id, Boolean(x))" />
          <el-button text size="small" :icon="Pencil" @click="openEditor(s)">{{ t('common.edit') }}</el-button>
          <el-popconfirm :title="view.autoDefine ? t('tailscale.svcConfirmDeleteAuto') : t('tailscale.svcConfirmDelete')" width="260" @confirm="remove(s.id)">
            <template #reference>
              <el-button text size="small" type="danger" :icon="Trash2">{{ t('common.delete') }}</el-button>
            </template>
          </el-popconfirm>
        </div>
      </div>
    </div>
    <div v-else-if="view" class="empty">{{ t('tailscale.svcEmpty') }}</div>
    <div v-if="view?.foreign.length" class="form-help">{{ t('tailscale.svcForeign', { names: view.foreign.join(', ') }) }}</div>

    <el-dialog v-model="editorVisible" :title="editing.id ? t('tailscale.svcEditTitle') : t('tailscale.svcAddTitle')" width="680px" :fullscreen="isMobile" append-to-body class="ts-service-dialog">
      <el-form :model="editing" label-width="110px" :label-position="labelPosition" @submit.prevent>
        <el-form-item :label="t('common.enable')"><el-switch v-model="editing.enable" /></el-form-item>
        <el-form-item :label="t('common.name')">
          <el-input v-model="editing.name" placeholder="flowplan" class="mono" data-testid="ts-service-name" />
          <div class="form-help">{{ view?.autoDefine ? t('tailscale.svcNameHelpAuto') : t('tailscale.svcNameHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('tailscale.svcEndpoints')">
          <div class="endpoints">
            <div v-for="(ep, idx) in editing.endpoints" :key="idx" class="endpoint" data-testid="ts-service-endpoint">
              <el-select v-model="ep.proto" class="ep-proto" :aria-label="t('tailscale.serveProto')" @change="onProtoChange(ep)">
                <el-option value="https" label="HTTPS" />
                <el-option value="http" label="HTTP" />
                <el-option value="tcp" label="TCP" />
              </el-select>
              <el-input-number v-model="ep.port" :min="1" :max="65535" :controls="false" class="ep-port" :aria-label="t('tailscale.servePort')" />
              <el-input v-model="ep.target" class="ep-target mono" :placeholder="targetPlaceholders[ep.proto]" :aria-label="t('tailscale.serveTarget')" />
              <el-select v-if="ep.proto === 'tcp'" v-model="ep.proxyProtocol" class="ep-proxy" :aria-label="t('tailscale.svcProxy')" data-testid="ts-service-proxy">
                <el-option :value="0" :label="t('tailscale.svcProxyOff')" />
                <el-option :value="1" label="PROXY v1" />
                <el-option :value="2" label="PROXY v2" />
              </el-select>
              <el-button text :icon="Trash2" :disabled="editing.endpoints.length === 1" :aria-label="t('common.delete')" @click="editing.endpoints.splice(idx, 1)" />
            </div>
            <el-button size="small" :icon="Plus" data-testid="ts-service-add-endpoint" @click="addEndpoint">{{ t('tailscale.svcAddEndpoint') }}</el-button>
          </div>
          <div class="form-help">{{ t('tailscale.svcEndpointsHelp') }}</div>
        </el-form-item>
        <!-- 标签写入 Service 定义，只在自动创建定义时有用 -->
        <el-form-item v-if="view?.autoDefine" :label="t('tailscale.svcTags')">
          <el-select v-model="editing.tags" multiple filterable allow-create default-first-option :reserve-keyword="false" class="tags-select" placeholder="tag:web" data-testid="ts-service-tags">
            <!-- 禁用的选项在输入框中显示为没有关闭按钮的标签 -->
            <el-option v-for="tag in tagOptions" :key="tag" :label="tag" :value="tag" :disabled="editingExternal.includes(tag)" />
          </el-select>
          <div class="form-help">{{ t('tailscale.svcTagsHelp') }}</div>
          <div v-if="editingExternal.length" class="form-help" data-testid="ts-service-external-help">{{ t('tailscale.svcExternalTags') }}</div>
        </el-form-item>
        <el-form-item :label="t('common.remark')"><el-input v-model="editing.remark" /></el-form-item>
        <div class="form-help prereq">{{ t('tailscale.svcPrereq') }}</div>
      </el-form>
      <template #footer>
        <el-button @click="editorVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" data-testid="ts-service-save" @click="save">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
// TailscaleServices 管理一个 Tailscale 实例发布的 Services：每个应用在 tailnet 内有独立的名称。
// 列表整体保存，服务端校验后只把有变化的端口应用到 tailscaled；实例填写了 OAuth 凭据时服务端自动创建、更新与删除 Service 定义，否则在 Tailscale 管理后台手动定义。
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { Boxes, Pencil, Plus, RotateCw, Trash2 } from 'lucide-vue-next'
import { api, errorText } from '../api'
import { isReadonly } from '../nav'
import StatusBadge, { type StatusType } from './StatusBadge.vue'
import UrlLink from './UrlLink.vue'
import { useFormLayout } from '../composables/useIsMobile'
import { usePolling } from '../composables/usePolling'

type Proto = 'https' | 'http' | 'tcp'
interface Endpoint {
  proto: Proto
  port: number
  target: string
  // proxyProtocol 为 PROXY 协议版本，只用于 tcp，0 为关闭
  proxyProtocol: number
}
interface Service {
  id: string
  enable: boolean
  name: string
  remark: string
  // tags 写入 Service 定义，只在自动创建定义时使用
  tags?: string[]
  endpoints: Endpoint[]
}
type State = 'disabled' | 'pending' | 'error' | 'waiting' | 'active'
interface ServiceView extends Service {
  endpoints: (Endpoint & { active: boolean; url?: string })[]
  state: State
  error?: string
  // definitionError 为自动同步该 Service 定义失败的原因
  definitionError?: string
  // definition 为定义的归属：external 由外部创建，不会改动；definitionMismatch 表示它与这里的端口不同
  definition?: 'managed' | 'external'
  definitionMismatch?: boolean
  // externalTags 为定义中有、但没有在 Gately 中填写的标签，Gately 不会移除
  externalTags?: string[]
  ips?: string[]
}
interface ServicesView {
  services: ServiceView[]
  foreign: string[]
  busy: boolean
  error?: string
  running: boolean
  tagged: boolean
  httpsReady: boolean
  // autoDefine 表示实例填写了 OAuth 凭据，定义自动创建、更新与删除
  autoDefine: boolean
  definitionError?: string
  // pendingDefinitions 为已删除、定义还没有从 tailnet 删除的 Service
  pendingDefinitions: { name: string; error?: string }[]
  tagSuggestions: string[]
}

const props = defineProps<{ instanceKey: string }>()
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()

const view = ref<ServicesView | null>(null)
const saving = ref(false)
const base = computed(() => `/api/tailscale/instances/${props.instanceKey}/services`)
const polling = usePolling(load, 4000)

const badges = computed<Record<State, { type: StatusType; text: string }>>(() => ({
  disabled: { type: 'off', text: t('tailscale.notEnabled') },
  pending: { type: 'pending', text: t('tailscale.serveInactive') },
  error: { type: 'error', text: t('tailscale.error') },
  waiting: { type: 'warn', text: t('tailscale.svcWaiting') },
  active: { type: 'running', text: t('tailscale.serveActive') },
}))

const enabled = computed(() => (view.value?.services ?? []).filter((s) => s.enable))
const hasEnabled = computed(() => enabled.value.length > 0)
const hasWaiting = computed(() => enabled.value.some((s) => s.state === 'waiting'))
// 正常删除只需片刻，失败或实例没有运行时才提示
const pending = computed(() => {
  const v = view.value
  return (v?.pendingDefinitions ?? []).filter((p) => p.error || v?.definitionError || !v?.running)
})
const usesHttps = computed(() => enabled.value.some((s) => s.endpoints.some((e) => e.proto === 'https')))

async function load() {
  try {
    view.value = await api.get<ServicesView>(base.value)
  } catch (e) {
    // 轮询失败保留上一次的内容；首次加载失败时提示
    if (!view.value) {
      ElMessage.error(errorText(e))
    }
  }
}

// plain 去掉展示字段，得到可保存的 Service
function plain(s: Service): Service {
  return {
    id: s.id,
    enable: s.enable,
    name: s.name,
    remark: s.remark,
    tags: [...(s.tags ?? [])],
    endpoints: s.endpoints.map((e) => ({ proto: e.proto, port: e.port, target: e.target, proxyProtocol: e.proto === 'tcp' ? e.proxyProtocol : 0 })),
  }
}

// put 保存完整的列表；服务端校验失败时提示原因并保持原列表
async function put(services: Service[]): Promise<boolean> {
  try {
    view.value = await api.put<ServicesView>(base.value, { services })
    return true
  } catch (e) {
    ElMessage.error(errorText(e))
    return false
  }
}

// act 对定义执行操作：重新同步、接管或放弃删除
async function act(path: string) {
  try {
    view.value = await api.post<ServicesView>(`${base.value}/${path}`)
  } catch (e) {
    ElMessage.error(errorText(e))
  }
}

async function toggle(id: string, enable: boolean) {
  await put((view.value?.services ?? []).map((s) => ({ ...plain(s), enable: s.id === id ? enable : s.enable })))
}

async function remove(id: string) {
  await put((view.value?.services ?? []).filter((s) => s.id !== id).map(plain))
}

// ---- 编辑 ----
const editorVisible = ref(false)
const editing = ref<Service>(emptyService())
// editingExternal 为正在编辑的 Service 的外部标签：和自己的标签一起显示在输入框里，保存时去掉
const editingExternal = ref<string[]>([])
const tagOptions = computed(() => [...new Set([...(view.value?.tagSuggestions ?? []), ...editingExternal.value])])

function emptyService(): Service {
  return { id: '', enable: true, name: '', remark: '', tags: [], endpoints: [{ proto: 'https', port: 443, target: '', proxyProtocol: 0 }] }
}

function openEditor(s?: ServiceView) {
  editing.value = s ? plain(s) : emptyService()
  editingExternal.value = [...(s?.externalTags ?? [])]
  editing.value.tags = [...editingExternal.value, ...(editing.value.tags ?? [])]
  editorVisible.value = true
}

const targetPlaceholders: Record<Proto, string> = { https: 'http://127.0.0.1:8080', http: 'http://127.0.0.1:8080', tcp: '127.0.0.1:22' }
const defaultPorts: Record<Proto, number> = { https: 443, http: 80, tcp: 22 }

// 切换协议时，端口仍是某个协议的默认端口就换成新协议的默认端口
function onProtoChange(e: Endpoint) {
  if (!e.port || Object.values(defaultPorts).includes(e.port)) {
    e.port = defaultPorts[e.proto]
  }
}

// 新端口默认取还没有使用的协议
function addEndpoint() {
  const used = editing.value.endpoints.map((e) => e.port)
  const proto = (['https', 'http', 'tcp'] as Proto[]).find((p) => !used.includes(defaultPorts[p])) ?? 'tcp'
  editing.value.endpoints.push({ proto, port: defaultPorts[proto], target: '', proxyProtocol: 0 })
}

async function save() {
  const list = (view.value?.services ?? []).map(plain)
  const item = plain(editing.value)
  item.tags = (item.tags ?? []).filter((tag) => !editingExternal.value.includes(tag))
  const i = list.findIndex((s) => s.id === item.id)
  if (item.id && i >= 0) {
    list[i] = item
  } else {
    list.push(item)
  }
  saving.value = true
  try {
    if (await put(list)) {
      editorVisible.value = false
    }
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  load()
  polling.start()
})
</script>

<style scoped src="./tailscaleRules.css"></style>
<style scoped>
.pending {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-2) var(--g-space-5);
  margin-top: var(--g-space-4);
  font-size: var(--g-fs-sm);
  color: var(--el-color-warning);
}
.external {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-0) var(--g-space-3);
}
.tags-select {
  width: 100%;
}
.tag-external,
.tags-select :deep(.el-tag:not(.is-closable)) {
  opacity: 0.6;
}
.svc-name {
  font-weight: 600;
  overflow-wrap: anywhere;
}
.endpoints {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--g-space-3);
  width: 100%;
}
.endpoint {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-2);
  width: 100%;
}
.ep-proto {
  width: 96px;
}
.ep-port {
  width: 84px;
}
.ep-target {
  flex: 1;
  min-width: 140px;
}
.ep-proxy {
  width: 120px;
}
</style>

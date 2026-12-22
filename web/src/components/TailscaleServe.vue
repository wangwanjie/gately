<template>
  <div class="ts-serve" data-testid="ts-serve">
    <div class="serve-head">
      <div class="serve-title">
        <Globe :size="15" />{{ t('tailscale.serveTitle') }}
        <el-tag v-if="view?.busy" size="small" type="info">{{ t('tailscale.serveApplying') }}</el-tag>
      </div>
      <el-button size="small" :icon="Plus" data-testid="ts-serve-add" @click="openEditor()">{{ t('tailscale.serveAdd') }}</el-button>
    </div>
    <div class="form-help">{{ t('tailscale.serveDesc') }}</div>

    <el-alert v-if="view && !view.running" type="info" :closable="false" show-icon class="gap" :title="t('tailscale.serveNotRunning')" />
    <el-alert v-if="view?.error" type="error" :closable="false" show-icon class="gap error-text" :title="view.error" />
    <el-alert v-if="foreignCount > 0" type="warning" :closable="false" show-icon class="gap" :title="t('tailscale.serveForeign', { count: foreignCount })" />

    <div v-if="view?.rules.length" class="rules">
      <div v-for="r in view.rules" :key="r.id" class="rule" :class="{ off: !r.enable }" data-testid="ts-serve-rule">
        <div class="rule-main">
          <div class="rule-line">
            <el-tag size="small" :type="r.funnel ? 'warning' : 'info'">{{ r.funnel ? t('tailscale.serveScopePublic') : t('tailscale.serveScopeTailnet') }}</el-tag>
            <StatusBadge v-if="r.enable" :type="r.active ? 'running' : 'pending'" :text="r.active ? t('tailscale.serveActive') : t('tailscale.serveInactive')" />
            <span class="rule-addr mono">
              <UrlLink v-if="r.url" :href="r.url" />
              <template v-else>{{ r.proto }}://:{{ r.port }}{{ r.path }}</template>
            </span>
          </div>
          <div class="rule-sub mono">→ {{ r.target }}<template v-if="r.remark"> · {{ r.remark }}</template></div>
          <div v-if="r.error" class="rule-error error-text">{{ r.error }}</div>
        </div>
        <div class="rule-actions">
          <el-switch :model-value="r.enable" size="small" :aria-label="t('common.toggleItem', { name: r.path })" @change="(x: boolean | string | number) => toggle(r.id, Boolean(x))" />
          <el-button text size="small" :icon="Pencil" @click="openEditor(r)">{{ t('common.edit') }}</el-button>
          <el-popconfirm :title="t('tailscale.serveConfirmDelete')" width="240" @confirm="remove(r.id)">
            <template #reference>
              <el-button text size="small" type="danger" :icon="Trash2">{{ t('common.delete') }}</el-button>
            </template>
          </el-popconfirm>
        </div>
      </div>
    </div>
    <div v-else-if="view" class="empty">{{ t('tailscale.serveEmpty') }}</div>

    <el-dialog v-model="editorVisible" :title="editing.id ? t('tailscale.serveEditTitle') : t('tailscale.serveAddTitle')" width="520px" :fullscreen="isMobile" append-to-body class="ts-serve-dialog">
      <el-form :model="editing" label-width="110px" :label-position="labelPosition">
        <el-form-item :label="t('common.enable')"><el-switch v-model="editing.enable" /></el-form-item>
        <el-form-item :label="t('tailscale.serveProto')">
          <el-radio-group v-model="editing.proto" data-testid="ts-serve-proto" @change="onProtoChange">
            <el-radio-button value="https">HTTPS</el-radio-button>
            <el-radio-button value="http" :disabled="editing.funnel">HTTP</el-radio-button>
          </el-radio-group>
          <div class="form-help">{{ t('tailscale.serveProtoHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('tailscale.serveFunnel')">
          <el-switch v-model="editing.funnel" data-testid="ts-serve-funnel" @change="onFunnelChange" />
          <div class="form-help">{{ t('tailscale.serveFunnelHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('tailscale.servePort')">
          <!-- Funnel 只允许三个端口，用下拉；仅 tailnet 可填任意端口 -->
          <el-select v-if="editing.funnel" v-model="editing.port" style="width: 140px">
            <el-option v-for="p in funnelPorts" :key="p" :label="String(p)" :value="p" />
          </el-select>
          <el-input-number v-else v-model="editing.port" :min="1" :max="65535" controls-position="right" />
        </el-form-item>
        <el-form-item :label="t('tailscale.servePath')"><el-input v-model="editing.path" placeholder="/" class="mono" /></el-form-item>
        <el-form-item :label="t('tailscale.serveTarget')">
          <el-input v-model="editing.target" :placeholder="t('tailscale.serveTargetPlaceholder')" class="mono" data-testid="ts-serve-target" />
          <div class="form-help">{{ t('tailscale.serveTargetHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('common.remark')"><el-input v-model="editing.remark" /></el-form-item>
        <div class="form-help prereq">{{ t('tailscale.servePrereq') }}</div>
      </el-form>
      <template #footer>
        <el-button @click="editorVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" data-testid="ts-serve-save" @click="saveRule">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
// TailscaleServe 管理一个 Tailscale 实例的 Serve / Funnel 规则：规则列表整体保存，服务端校验后逐条应用到 tailscaled。
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { Globe, Pencil, Plus, Trash2 } from 'lucide-vue-next'
import { api, errorText } from '../api'
import StatusBadge from './StatusBadge.vue'
import UrlLink from './UrlLink.vue'
import { useFormLayout } from '../composables/useIsMobile'
import { usePolling } from '../composables/usePolling'

interface Rule {
  id: string
  enable: boolean
  // proto 为 https（默认）或 http；http 只在 tailnet 内可用，不能开启 Funnel
  proto: 'https' | 'http'
  funnel: boolean
  port: number
  path: string
  target: string
  remark: string
}
type RuleView = Rule & { active: boolean; url?: string; error?: string }
interface Applied {
  host: string
  proto: string
  port: number
  path: string
  target: string
  funnel: boolean
}
interface ServeView {
  rules: RuleView[]
  applied: Applied[]
  busy: boolean
  error?: string
  dnsName?: string
  running: boolean
}

const props = defineProps<{ instanceKey: string }>()
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()

// Funnel 允许的端口
const funnelPorts = [443, 8443, 10000]

const view = ref<ServeView | null>(null)
const saving = ref(false)
const base = computed(() => `/api/tailscale/instances/${props.instanceKey}/serve`)

// 应用在后台进行，进行中时缩短刷新间隔以便尽快看到结果
const polling = usePolling(load, 4000)

async function load() {
  try {
    view.value = await api.get<ServeView>(base.value)
  } catch (e) {
    // 轮询失败保留上一次的内容；首次加载失败时提示
    if (!view.value) {
      ElMessage.error(errorText(e))
    }
  }
}

// foreignCount 为 tailscaled 里存在、但不对应任何规则的配置条数（保存规则时会被清除）
const foreignCount = computed(() => {
  const v = view.value
  if (!v) {
    return 0
  }
  return v.applied.filter((a) => !v.rules.some((r) => r.proto === a.proto && r.port === a.port && r.path === a.path)).length
})

function plain(r: Rule): Rule {
  return { id: r.id, enable: r.enable, proto: r.proto || 'https', funnel: r.funnel, port: r.port, path: r.path, target: r.target, remark: r.remark }
}

// put 保存完整的规则列表；服务端校验失败时提示原因并保持原列表
async function put(rules: Rule[]): Promise<boolean> {
  try {
    view.value = await api.put<ServeView>(base.value, { rules })
    return true
  } catch (e) {
    ElMessage.error(errorText(e))
    return false
  }
}

async function toggle(id: string, enable: boolean) {
  const rules = (view.value?.rules ?? []).map((r) => ({ ...plain(r), enable: r.id === id ? enable : r.enable }))
  await put(rules)
}

async function remove(id: string) {
  await put((view.value?.rules ?? []).filter((r) => r.id !== id).map(plain))
}

// ---- 编辑 ----
const editorVisible = ref(false)
const editing = ref<Rule>(emptyRule())

function emptyRule(): Rule {
  return { id: '', enable: true, proto: 'https', funnel: false, port: 443, path: '/', target: '', remark: '' }
}

function openEditor(r?: RuleView) {
  editing.value = r ? plain(r) : emptyRule()
  editorVisible.value = true
}

// 开启 Funnel 时只能用 https，端口只能是 443、8443、10000，当前不满足就改回 https 与 443
function onFunnelChange(on: boolean | string | number) {
  if (!on) {
    return
  }
  editing.value.proto = 'https'
  if (!funnelPorts.includes(editing.value.port)) {
    editing.value.port = 443
  }
}

// 切换协议时，端口仍是另一协议的默认端口就跟着换（https 443 ↔ http 80）
function onProtoChange(p: string | number | boolean | undefined) {
  if (p === 'http' && editing.value.port === 443) {
    editing.value.port = 80
  } else if (p === 'https' && editing.value.port === 80) {
    editing.value.port = 443
  }
}

async function saveRule() {
  const rule = { ...editing.value, path: editing.value.path.trim() || '/' }
  const list = (view.value?.rules ?? []).map(plain)
  const i = list.findIndex((r) => r.id === rule.id)
  if (rule.id && i >= 0) {
    list[i] = rule
  } else {
    list.push(rule)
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

<style scoped>
.ts-serve {
  margin-top: var(--g-space-6);
  padding-top: var(--g-space-5);
  border-top: 1px solid var(--g-border);
}
.serve-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-3);
  flex-wrap: wrap;
}
.serve-title {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  font-weight: 600;
}
.gap {
  margin-top: var(--g-space-4);
}
.error-text {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.rules {
  display: flex;
  flex-direction: column;
  margin-top: var(--g-space-3);
}
.rule {
  display: flex;
  align-items: center;
  gap: var(--g-space-5);
  padding: var(--g-space-4) 0;
  border-bottom: 1px solid var(--g-border);
}
.rule:last-child {
  border-bottom: none;
}
.rule.off .rule-main {
  opacity: 0.6;
}
.rule-main {
  flex: 1;
  min-width: 0;
}
.rule-line {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  flex-wrap: wrap;
}
.rule-addr {
  overflow-wrap: anywhere;
}
.rule-sub {
  margin-top: var(--g-space-0);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  overflow-wrap: anywhere;
}
.rule-error {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  color: var(--el-color-danger);
}
.rule-actions {
  display: flex;
  align-items: center;
  gap: var(--g-space-1);
  flex-shrink: 0;
}
.empty {
  margin-top: var(--g-space-4);
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-md);
}
.prereq {
  margin: 0 0 var(--g-space-1);
}
@media (max-width: 640px) {
  .rule {
    flex-direction: column;
    align-items: stretch;
    gap: var(--g-space-2);
  }
  .rule-actions {
    justify-content: flex-end;
  }
}
</style>

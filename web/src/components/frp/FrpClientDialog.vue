<template>
  <!-- frpc 实例编辑：连接信息 → 访问地址（只用于生成代理链接）→ 高级（用户、传输协议、附加配置） -->
  <el-dialog v-model="visible" :title="readonly ? t('viewState.viewItem') : editing.key ? t('frp.editClient') : t('frp.addClient')" width="600px" :fullscreen="isMobile" :before-close="guard.beforeClose">
    <CopyHint :from="copyFrom" secrets />
    <el-form ref="formRef" :model="editing" :rules="rules" label-width="110px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
      <el-form-item :label="t('common.name')"><el-input v-model="editing.name" :placeholder="t('frp.clientNamePlaceholder')" /></el-form-item>
      <GroupInput v-model="editing.group" :groups="groups" />
      <el-form-item :label="t('common.enable')"><el-switch v-model="editing.enable" /></el-form-item>
      <el-form-item :label="t('frp.serverAddr')" prop="serverAddr"><el-input v-model="editing.serverAddr" :placeholder="t('frp.serverAddrPlaceholder')" /></el-form-item>
      <el-form-item :label="t('frp.serverPort')"><el-input-number v-model="editing.serverPort" :min="1" :max="65535" /></el-form-item>
      <el-form-item :label="t('frp.token')">
        <SecretInput v-model="editing.token" :reveal="secretOf(secretKey && `/api/frp/clients/${secretKey}/secrets`, 'token')" :placeholder="t('frp.tokenClientPlaceholder')" />
      </el-form-item>
      <el-form-item :label="t('common.remark')"><el-input v-model="editing.remark" /></el-form-item>

      <!-- 只用于生成代理链接：frpc 不知道 frps 的 vhost 端口与子域名根域名，按 frps 一侧填写 -->
      <el-divider content-position="left">{{ t('frp.accessAddr') }}</el-divider>
      <el-form-item :label="t('frp.accessHttp')">
        <div class="access-row">
          <el-select v-model="editing.access.httpScheme" class="w-120" :empty-values="[null, undefined]">
            <el-option label="http" value="" />
            <el-option label="https" value="https" />
          </el-select>
          <el-input-number v-model="accessHttpPort" :min="1" :max="65535" :placeholder="t('frp.accessPortPlaceholder')" controls-position="right" class="w-160" />
        </div>
      </el-form-item>
      <el-form-item :label="t('frp.accessHttps')">
        <el-input-number v-model="accessHttpsPort" :min="1" :max="65535" :placeholder="t('frp.accessPortPlaceholder')" controls-position="right" class="w-160" />
      </el-form-item>
      <el-form-item :label="t('frp.subdomainHost')">
        <el-input v-model="editing.access.subdomainHost" :placeholder="t('frp.subdomainHostPlaceholder')" class="mono" />
        <div class="form-help">{{ t('frp.accessHelp') }}</div>
        <!-- 本机也管理着 frps 时可一键填入其 vhost 端口与子域名根域名 -->
        <el-dropdown v-if="servers.length && !readonly" trigger="click" @command="fillAccessFrom">
          <el-button link type="primary" size="small">{{ t('frp.accessFillFromServer') }}</el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item v-for="sv in servers" :key="sv.key" :command="sv.key">{{ sv.name }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </el-form-item>

      <!-- 用户、传输协议与附加配置很少需要改，默认收起；改动过时打开编辑框自动展开 -->
      <AdvancedToggle v-model="adv.open.value" :count="adv.count.value" />
      <div v-show="adv.open.value">
        <el-form-item :label="t('frp.user')"><el-input v-model="editing.user" :placeholder="t('frp.userPlaceholder')" /></el-form-item>
        <el-form-item :label="t('frp.protocol')">
          <el-select v-model="editing.protocol" class="w-200" :empty-values="[null, undefined]">
            <el-option :label="t('frp.tcpDefault')" value="" />
            <el-option label="kcp" value="kcp" />
            <el-option label="quic" value="quic" />
            <el-option label="websocket" value="websocket" />
            <el-option label="wss" value="wss" />
          </el-select>
          <div class="form-help">{{ t('frp.protocolHelp') }}</div>
        </el-form-item>
        <FrpQuicFields v-if="editing.protocol === 'quic'" :model="editing" />
        <ExtraConfigField v-model="editing.extraConfig" format="toml" program="frpc" :placeholder="FRPC_EXTRA_PLACEHOLDER" :docs="frpDocs('client')" :docs-zh="frpDocs('client', true)" />
      </div>
    </el-form>
    <template #footer>
      <EditFooter :saving="saving" @cancel="guard.close()" @save="save" />
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { api } from '../../api'
import { secretOf } from '../../secrets'
import { createItem, uniqueName, type CopySource } from '../../copyDraft'
import { clientAdvancedDiffs, clientDisplayName, emptyClient, frpDocs, FRPC_EXTRA_PLACEHOLDER, pickClient, type Client, type ClientView, type ServerView } from '../../frp'
import { isReadonly as readonly } from '../../nav'
import { useFormLayout } from '../../composables/useIsMobile'
import { useEditGuard } from '../../composables/useEditGuard'
import { useAdvancedFields } from '../../composables/useAdvancedFields'
import { validateForm } from '../../composables/useFormValidate'
import CopyHint from '../CopyHint.vue'
import GroupInput from '../GroupInput.vue'
import SecretInput from '../SecretInput.vue'
import ExtraConfigField from '../ExtraConfigField.vue'
import AdvancedToggle from '../AdvancedToggle.vue'
import EditFooter from '../EditFooter.vue'
import FrpQuicFields from './FrpQuicFields.vue'

// servers 为本机管理的 frps 实例（用于一键填写访问地址）；groups 为已有分组名；names 为已有实例名（复制时去重）
const props = defineProps<{ servers: ServerView[]; groups: string[]; names: string[] }>()
const emit = defineEmits<{ saved: [] }>()
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()

const visible = ref(false)
const saving = ref(false)
const formRef = ref<FormInstance>()
const editing = ref<Client>(emptyClient())
// 复制实例时的模板，普通新增与编辑时为 null；查看密钥明文时复制取自模板
const copyFrom = ref<CopySource | null>(null)
const secretKey = computed(() => editing.value.key || copyFrom.value?.key)
// 编辑框的未保存保护；只读账号只查看，不提示
const guard = useEditGuard({ visible, value: () => editing.value, disabled: () => readonly.value })
const adv = useAdvancedFields(() => clientAdvancedDiffs(editing.value), ['extraConfig', 'quicKeepalivePeriod', 'quicMaxIdleTimeout', 'quicMaxIncomingStreams'])
// 与后端校验一致：启用的实例需要填写服务端地址（名称留空时保存为服务端地址）
const rules = computed<FormRules>(() => ({
  serverAddr: [
    {
      trigger: 'blur',
      validator: (_r: unknown, v: string, cb: (e?: Error) => void) => cb(editing.value.enable && !v?.trim() ? new Error(t('frp.serverAddrRequired')) : undefined),
    },
  ],
}))

// accessPortModel 把访问端口的 0（不生成链接）映射为输入框的空值
function accessPortModel(field: 'httpPort' | 'httpsPort') {
  return computed<number | undefined>({
    get: () => editing.value.access[field] || undefined,
    set: (v) => {
      editing.value.access[field] = v ?? 0
    },
  })
}
const accessHttpPort = accessPortModel('httpPort')
const accessHttpsPort = accessPortModel('httpsPort')

// fillAccessFrom 用本机 frps 实例的 vhost 端口与子域名根域名填写访问地址
function fillAccessFrom(key: string) {
  const sv = props.servers.find((x) => x.key === key)
  if (!sv) {
    return
  }
  const a = editing.value.access
  a.httpPort = sv.vhostHttpPort || 0
  a.httpsPort = sv.vhostHttpsPort || 0
  a.subdomainHost = sv.subdomainHost || ''
}

// open 打开编辑框：copy 为 true 时以 c 为模板新建副本（不复制其下的代理）
function open(c?: ClientView, copy = false) {
  editing.value = c ? pickClient(c) : emptyClient()
  copyFrom.value = null
  if (c && copy) {
    copyFrom.value = { key: c.key ?? '', name: c.name }
    editing.value.key = ''
    editing.value.name = uniqueName(c.name, props.names)
  }
  adv.reset()
  visible.value = true
  formRef.value?.clearValidate()
}

async function save() {
  if (readonly.value || !(await validateForm(formRef.value, adv.reveal))) {
    return
  }
  const { key, ...body } = editing.value
  // 名称留空时用服务端地址
  body.name = clientDisplayName(body.name, body.serverAddr)
  saving.value = true
  try {
    if (key) {
      await api.put(`/api/frp/clients/${key}`, body)
    } else {
      await createItem('/api/frp/clients', body, copyFrom.value)
    }
    visible.value = false
    emit('saved')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

defineExpose({ open })
</script>

<style scoped>
.access-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.w-120 {
  width: 120px;
}
.w-160 {
  width: 160px;
}
.w-200 {
  width: 200px;
}
</style>

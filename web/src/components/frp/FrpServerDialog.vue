<template>
  <!-- frps 实例编辑：监听与令牌 → HTTP / HTTPS 虚拟主机 → 访问控制与防火墙 → 高级（代理地址、端口范围、KCP / QUIC、控制台、附加配置） -->
  <el-dialog v-model="visible" :title="readonly ? t('viewState.viewItem') : editing.key ? t('frp.editServer') : t('frp.addServer')" width="680px" :fullscreen="isMobile" :before-close="guard.beforeClose">
    <CopyHint :from="copyFrom" secrets />
    <el-form ref="formRef" :model="editing" :rules="rules" label-width="130px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
      <el-form-item :label="t('common.name')" prop="name"><el-input v-model="editing.name" /></el-form-item>
      <GroupInput v-model="editing.group" :groups="groups" />
      <el-form-item :label="t('common.enable')"><el-switch v-model="editing.enable" /></el-form-item>
      <el-form-item :label="t('frp.bindAddr')">
        <el-input v-model="editing.bindAddr" :placeholder="t('frp.allAddrs')" class="w-200 mono" />
        <div class="form-help">{{ t('frp.bindAddrHelp') }}</div>
      </el-form-item>
      <el-form-item :label="t('frp.bindPort')"><el-input-number v-model="editing.bindPort" :min="1" :max="65535" /></el-form-item>
      <el-form-item :label="t('frp.token')">
        <SecretInput v-model="editing.token" :reveal="secretOf(secretKey && `/api/frp/servers/${secretKey}/secrets`, 'token')" :placeholder="t('frp.tokenServerPlaceholder')" />
      </el-form-item>
      <el-form-item :label="t('common.remark')"><el-input v-model="editing.remark" /></el-form-item>

      <el-divider content-position="left">{{ t('frp.sectionVhost') }}</el-divider>
      <el-form-item :label="t('frp.httpPort')"><el-input-number v-model="editing.vhostHttpPort" :min="0" :max="65535" /><span class="help">{{ t('frp.httpPortHelp') }}</span></el-form-item>
      <el-form-item :label="t('frp.httpsPort')"><el-input-number v-model="editing.vhostHttpsPort" :min="0" :max="65535" /><span class="help">{{ t('frp.httpsPortHelp') }}</span></el-form-item>
      <el-form-item :label="t('frp.subdomainHost')"><el-input v-model="editing.subdomainHost" :placeholder="t('frp.subdomainHostPlaceholder')" /></el-form-item>

      <el-divider content-position="left">{{ t('frp.sectionSecurity') }}</el-divider>
      <el-form-item :label="t('common.autoFirewall')">
        <el-switch v-model="editing.autoFirewall" />
        <div class="form-help">{{ t('frp.autoFirewallHelp') }}</div>
      </el-form-item>
      <el-form-item :label="t('frp.ipAccess')">
        <el-radio-group v-model="editing.ipMode">
          <el-radio-button value="">{{ t('frp.ipOff') }}</el-radio-button>
          <el-radio-button value="whitelist">{{ t('frp.ipWhitelist') }}</el-radio-button>
          <el-radio-button value="blacklist">{{ t('frp.ipBlacklist') }}</el-radio-button>
        </el-radio-group>
        <div class="form-help">{{ t('frp.ipAccessHelp') }}</div>
      </el-form-item>
      <template v-if="editing.ipMode">
        <el-form-item :label="t('frp.ipRange')" prop="ipList">
          <el-input v-model="ipText" type="textarea" :rows="3" class="mono" :placeholder="t('frp.ipRangePlaceholder')" />
        </el-form-item>
        <el-form-item :label="t('frp.ipSets')">
          <FrpIpSetSelect v-model="editing.ipSets" :lists="ipLists" />
          <div class="form-help">{{ editing.ipMode === 'whitelist' ? t('frp.ipSetsWhitelistHelp') : t('frp.ipSetsHelp') }}</div>
        </el-form-item>
      </template>
      <!-- 优先拒绝名单：先于白名单、黑名单判断，与访问控制模式无关 -->
      <el-form-item :label="t('ipAccessEditor.ipDeny')" data-test="ip-deny">
        <el-input v-model="ipDenyText" type="textarea" :rows="2" class="mono" :placeholder="t('frp.ipRangePlaceholder')" />
        <div class="form-help">{{ t('ipAccessEditor.ipDenyHelp') }}</div>
      </el-form-item>
      <el-form-item :label="t('ipAccessEditor.ipDenySets')" data-test="ip-deny-sets">
        <FrpIpSetSelect v-model="editing.ipDenySets" :lists="ipLists" />
      </el-form-item>

      <!-- 代理监听地址、端口范围、KCP / QUIC、控制台与附加配置很少需要改，默认收起；改动过时打开编辑框自动展开 -->
      <AdvancedToggle v-model="adv.open.value" :count="adv.count.value" />
      <div v-show="adv.open.value">
        <el-form-item :label="t('frp.proxyBindAddr')">
          <el-input v-model="editing.proxyBindAddr" :placeholder="t('frp.allAddrs')" class="w-200 mono" />
          <div class="form-help">{{ t('frp.proxyBindAddrHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('frp.allowPorts')">
          <el-input v-model="editing.allowPorts" :placeholder="t('frp.allowPortsPlaceholder')" class="mono" />
        </el-form-item>
        <el-form-item :label="t('frp.kcpBindPort')">
          <el-input-number v-model="editing.kcpBindPort" :min="0" :max="65535" />
          <div class="form-help">{{ t('frp.kcpBindPortHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('frp.quicBindPort')">
          <el-input-number v-model="editing.quicBindPort" :min="0" :max="65535" />
          <div class="form-help">{{ t('frp.quicBindPortHelp') }}</div>
        </el-form-item>
        <FrpQuicFields v-if="editing.quicBindPort" :model="editing" tuning-help />
        <el-form-item :label="t('frp.dashboardPort')"><el-input-number v-model="editing.dashboardPort" :min="0" :max="65535" /><span class="help">{{ t('frp.dashboardPortHelp') }}</span></el-form-item>
        <template v-if="editing.dashboardPort">
          <el-form-item :label="t('frp.dashboardAddr')"><el-input v-model="editing.dashboardAddr" placeholder="127.0.0.1" class="w-200" /></el-form-item>
          <el-form-item :label="t('frp.dashboardUser')" prop="dashboardUser"><el-input v-model="editing.dashboardUser" class="w-200" /></el-form-item>
          <el-form-item :label="t('frp.dashboardPwd')" prop="dashboardPwd">
            <SecretInput v-model="editing.dashboardPwd" :reveal="secretOf(secretKey && `/api/frp/servers/${secretKey}/secrets`, 'dashboardPwd')" class="w-200" />
          </el-form-item>
        </template>
        <ExtraConfigField v-model="editing.extraConfig" format="toml" program="frps" :placeholder="FRPS_EXTRA_PLACEHOLDER" :docs="frpDocs('server')" :docs-zh="frpDocs('server', true)" />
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
import { emptyServer, frpDocs, FRPS_EXTRA_PLACEHOLDER, pickServer, serverAdvancedDiffs, type Server, type ServerView } from '../../frp'
import { isReadonly as readonly } from '../../nav'
import { useFormLayout } from '../../composables/useIsMobile'
import { useEditGuard } from '../../composables/useEditGuard'
import { useAdvancedFields } from '../../composables/useAdvancedFields'
import { validateForm } from '../../composables/useFormValidate'
import { useListText, splitLines } from '../../composables/useListText'
import CopyHint from '../CopyHint.vue'
import GroupInput from '../GroupInput.vue'
import SecretInput from '../SecretInput.vue'
import ExtraConfigField from '../ExtraConfigField.vue'
import AdvancedToggle from '../AdvancedToggle.vue'
import EditFooter from '../EditFooter.vue'
import FrpQuicFields from './FrpQuicFields.vue'
import FrpIpSetSelect, { type IpSetOption } from './FrpIpSetSelect.vue'

// groups 为已有分组名；names 为已有实例名（复制时去重）
const props = defineProps<{ groups: string[]; names: string[] }>()
const emit = defineEmits<{ saved: [] }>()
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()

const visible = ref(false)
const saving = ref(false)
const formRef = ref<FormInstance>()
const editing = ref<Server>(emptyServer())
// 复制实例时的模板，普通新增与编辑时为 null；查看密钥明文时复制取自模板
const copyFrom = ref<CopySource | null>(null)
const secretKey = computed(() => editing.value.key || copyFrom.value?.key)
const guard = useEditGuard({ visible, value: () => editing.value, disabled: () => readonly.value })
const adv = useAdvancedFields(() => serverAdvancedDiffs(editing.value), [
  'quicKeepalivePeriod',
  'quicMaxIdleTimeout',
  'quicMaxIncomingStreams',
  'dashboardUser',
  'dashboardPwd',
  'extraConfig',
])

// ipLists 为 Web 服务中订阅的 IP 列表，供 frps 的来源 IP 访问控制引用
const ipLists = ref<IpSetOption[]>([])
// 输入框保留原始文本，回车可正常换行（见 useListText）
const ipText = useListText(() => editing.value.ipList, (v) => (editing.value.ipList = v), { split: splitLines })
const ipDenyText = useListText(() => editing.value.ipDenyList, (v) => (editing.value.ipDenyList = v), { split: splitLines })

// 与后端校验一致：名称必填；启用控制台时需要用户名和密码；白名单模式需要 IP / 网段或订阅列表
const rules = computed<FormRules>(() => {
  const need = (ok: () => boolean, msg: string) => ({
    trigger: 'blur',
    validator: (_r: unknown, _v: unknown, cb: (e?: Error) => void) => cb(ok() ? undefined : new Error(msg)),
  })
  const e = editing.value
  return {
    name: [{ required: true, whitespace: true, message: t('frp.nameRequired'), trigger: 'blur' }],
    dashboardUser: [need(() => !e.dashboardPort || !!e.dashboardUser, t('frp.dashboardAuthRequired'))],
    dashboardPwd: [need(() => !e.dashboardPort || !!e.dashboardPwd, t('frp.dashboardAuthRequired'))],
    ipList: [need(() => e.ipMode !== 'whitelist' || !!e.ipList?.length || !!e.ipSets?.length, t('frp.whitelistRequired'))],
  }
})

// loadIPLists 读取订阅 IP 列表；读取失败（如令牌没有 Web 服务权限）时只是不显示可选项
async function loadIPLists() {
  try {
    ipLists.value = await api.get('/api/webservice/iplists')
  } catch {
    ipLists.value = []
  }
}

// open 打开编辑框：copy 为 true 时以 s 为模板新建副本
function open(s?: ServerView, copy = false) {
  editing.value = s ? pickServer(s) : emptyServer()
  copyFrom.value = null
  if (s && copy) {
    copyFrom.value = { key: s.key ?? '', name: s.name }
    editing.value.key = ''
    editing.value.name = uniqueName(s.name, props.names)
  }
  adv.reset()
  visible.value = true
  formRef.value?.clearValidate()
  loadIPLists()
}

async function save() {
  if (readonly.value || !(await validateForm(formRef.value, adv.reveal))) {
    return
  }
  const { key, ...body } = editing.value
  saving.value = true
  try {
    if (key) {
      await api.put(`/api/frp/servers/${key}`, body)
    } else {
      await createItem('/api/frp/servers', body, copyFrom.value)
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
.w-200 {
  width: 200px;
}
</style>

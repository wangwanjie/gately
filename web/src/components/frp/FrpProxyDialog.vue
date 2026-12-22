<template>
  <!-- frp 代理编辑：所属实例、名称与类型 → 本地服务与对外入口（按类型显示远程端口、域名或密钥）→ 高级（加密、压缩） -->
  <el-dialog v-model="visible" :title="readonly ? t('viewState.viewItem') : editing.key ? t('frp.editProxy') : t('frp.addProxy')" width="560px" :fullscreen="isMobile" :before-close="guard.beforeClose">
    <CopyHint :from="copyFrom" :secrets="!!editing.secretKey" />
    <el-form ref="formRef" :model="editing" :rules="rules" label-width="100px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
      <el-form-item :label="t('frp.owner')">
        <el-select v-model="editing.client">
          <el-option v-for="c in clients" :key="c.key" :label="c.name" :value="c.key" />
        </el-select>
      </el-form-item>
      <el-form-item :label="t('common.name')" prop="name"><el-input v-model="editing.name" /></el-form-item>
      <GroupInput v-model="editing.group" :groups="groups" />
      <el-form-item :label="t('frp.type')">
        <el-select v-model="editing.type">
          <el-option label="tcp" value="tcp" />
          <el-option label="udp" value="udp" />
          <el-option label="http" value="http" />
          <el-option label="https" value="https" />
          <el-option :label="t('frp.stcpLabel')" value="stcp" />
          <el-option :label="t('frp.xtcpLabel')" value="xtcp" />
        </el-select>
      </el-form-item>
      <el-form-item :label="t('frp.localAddr')"><el-input v-model="editing.localIp" placeholder="127.0.0.1" /></el-form-item>
      <el-form-item :label="t('frp.localPort')"><el-input-number v-model="editing.localPort" :min="1" :max="65535" /></el-form-item>
      <el-form-item v-if="isPortProxy(editing.type)" :label="t('frp.remotePort')">
        <el-input-number v-model="editing.remotePort" :min="1" :max="65535" />
      </el-form-item>
      <template v-if="isWebProxy(editing.type)">
        <el-form-item :label="t('frp.customDomains')" prop="customDomains"><el-input v-model="domainsText" :placeholder="t('frp.domainsPlaceholder')" /></el-form-item>
        <el-form-item :label="t('frp.subdomain')"><el-input v-model="editing.subdomain" :placeholder="t('frp.subdomainPlaceholder')" /></el-form-item>
      </template>
      <el-form-item v-if="isSecretProxy(editing.type)" :label="t('frp.secretKey')" prop="secretKey">
        <SecretInput v-model="editing.secretKey" :reveal="secretOf(secretKey && `/api/frp/proxies/${secretKey}/secrets`, 'secretKey')" />
        <div class="form-help">{{ t('frp.secretHelp') }}</div>
      </el-form-item>
      <el-form-item :label="t('common.remark')"><el-input v-model="editing.remark" /></el-form-item>

      <!-- 加密与压缩很少需要开启，默认收起；开启过时打开编辑框自动展开 -->
      <AdvancedToggle v-model="adv.open.value" :count="adv.count.value" />
      <div v-show="adv.open.value">
        <el-form-item :label="t('frp.useEncryption')">
          <el-switch v-model="editing.useEncryption" />
          <div class="form-help">{{ t('frp.useEncryptionHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('frp.useCompression')">
          <el-switch v-model="editing.useCompression" />
          <div class="form-help">{{ t('frp.useCompressionHelp') }}</div>
        </el-form-item>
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
import { asciiCopyName, createItem, uniqueName, type CopySource } from '../../copyDraft'
import { emptyProxy, isPortProxy, isSecretProxy, isWebProxy, proxyAdvancedDiffs, type ClientView, type Proxy } from '../../frp'
import { isReadonly as readonly } from '../../nav'
import { useFormLayout } from '../../composables/useIsMobile'
import { useEditGuard } from '../../composables/useEditGuard'
import { useAdvancedFields } from '../../composables/useAdvancedFields'
import { validateForm } from '../../composables/useFormValidate'
import { useListText, splitCommasOrSpaces } from '../../composables/useListText'
import CopyHint from '../CopyHint.vue'
import GroupInput from '../GroupInput.vue'
import SecretInput from '../SecretInput.vue'
import AdvancedToggle from '../AdvancedToggle.vue'
import EditFooter from '../EditFooter.vue'

// clients 为 frpc 实例；proxies 为全部代理（复制时按所属实例去重名称）；groups 为已有分组名；
// defaultClient 为新代理默认归属的实例（当前筛选的实例，未筛选时为第一个）
const props = defineProps<{ clients: ClientView[]; proxies: Proxy[]; groups: string[]; defaultClient: string }>()
const emit = defineEmits<{ saved: [] }>()
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()

const visible = ref(false)
const saving = ref(false)
const formRef = ref<FormInstance>()
const editing = ref<Proxy>(emptyProxy(''))
// 复制代理时的模板，普通新增与编辑时为 null；查看密钥明文时复制取自模板
const copyFrom = ref<CopySource | null>(null)
const secretKey = computed(() => editing.value.key || copyFrom.value?.key)
const guard = useEditGuard({ visible, value: () => editing.value, disabled: () => readonly.value })
const adv = useAdvancedFields(() => proxyAdvancedDiffs(editing.value))

// 输入框保留原始文本，逗号、空格可正常输入（见 useListText）
const domainsText = useListText(() => editing.value.customDomains, (v) => (editing.value.customDomains = v), {
  split: splitCommasOrSpaces,
  separator: ', ',
})

// 与后端校验一致：名称必填；http / https 需要自定义域名或子域名；stcp / xtcp 需要密钥
const rules = computed<FormRules>(() => {
  const e = editing.value
  return {
    name: [{ required: true, whitespace: true, message: t('frp.proxyNameRequired'), trigger: 'blur' }],
    customDomains: [
      {
        trigger: 'blur',
        validator: (_r: unknown, _v: unknown, cb: (err?: Error) => void) =>
          cb(!isWebProxy(e.type) || e.customDomains?.length || (e.subdomain ?? '').trim() ? undefined : new Error(t('frp.domainRequired'))),
      },
    ],
    secretKey: [
      {
        trigger: 'blur',
        validator: (_r: unknown, _v: unknown, cb: (err?: Error) => void) => cb(!isSecretProxy(e.type) || e.secretKey ? undefined : new Error(t('frp.secretRequired'))),
      },
    ],
  }
})

// open 打开代理编辑框：copy 为 true 时以 p 为模板新建副本。
// 同一 frpc 实例中的代理不能重名（重名的不会生效），副本名称按所属实例去重，并只用 ASCII 后缀
function open(p?: Proxy, copy = false) {
  editing.value = p ? JSON.parse(JSON.stringify(p)) : emptyProxy(props.defaultClient)
  copyFrom.value = null
  if (p && copy) {
    copyFrom.value = { key: p.key ?? '', name: p.name }
    editing.value.key = ''
    const taken = props.proxies.filter((x) => x.client === p.client).map((x) => x.name)
    editing.value.name = uniqueName(p.name, taken, asciiCopyName)
  }
  adv.reset()
  visible.value = true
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
      await api.put(`/api/frp/proxies/${key}`, body)
    } else {
      await createItem('/api/frp/proxies', body, copyFrom.value)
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

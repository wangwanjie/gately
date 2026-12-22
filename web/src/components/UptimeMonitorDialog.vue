<template>
  <el-dialog v-model="visible" :title="form.key ? t('uptime.editMonitor') : t('uptime.addMonitor')" width="600px" :fullscreen="isMobile" @closed="testResult = null">
    <el-form ref="formRef" :model="form" :rules="rules" label-width="130px" :label-position="labelPosition" @submit.prevent>
      <el-form-item :label="t('common.name')" prop="name"><el-input v-model="form.name" maxlength="64" /></el-form-item>
      <GroupInput v-model="form.group" :groups="groups" />
      <el-form-item :label="t('uptime.type')" prop="type">
        <el-radio-group v-model="form.type" @change="onTypeChange">
          <el-radio-button value="http">HTTP(S)</el-radio-button>
          <el-radio-button value="tcp">TCP</el-radio-button>
          <el-radio-button value="icmp">ICMP</el-radio-button>
        </el-radio-group>
      </el-form-item>
      <el-form-item :label="t('uptime.target')" prop="target">
        <el-input v-model="form.target" :placeholder="targetPlaceholder" maxlength="512" />
        <div class="form-help">{{ targetHelp }}</div>
      </el-form-item>
      <template v-if="form.type === 'http'">
        <el-form-item :label="t('uptime.method')">
          <el-radio-group v-model="form.method">
            <el-radio value="GET">GET</el-radio>
            <el-radio value="HEAD">HEAD</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="t('uptime.expectStatus')" prop="expectStatus">
          <el-input v-model="form.expectStatus" placeholder="200-399" maxlength="64" />
          <div class="form-help">{{ t('uptime.expectStatusHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('uptime.keyword')">
          <el-input v-model="form.keyword" maxlength="200" />
          <div class="form-help">{{ t('uptime.keywordHelp') }}</div>
        </el-form-item>
        <el-form-item v-if="https" :label="t('uptime.ignoreTLS')">
          <el-switch v-model="form.ignoreTLS" />
          <div class="form-help">{{ t('uptime.ignoreTLSHelp') }}</div>
        </el-form-item>
      </template>
      <el-form-item :label="t('uptime.interval')" prop="interval">
        <div class="num"><el-input-number v-model="form.interval" :min="10" :max="86400" controls-position="right" /><span class="meta">{{ t('uptime.seconds') }}</span></div>
      </el-form-item>
      <el-form-item :label="t('uptime.timeout')" prop="timeout">
        <div class="num"><el-input-number v-model="form.timeout" :min="1" :max="60" controls-position="right" /><span class="meta">{{ t('uptime.seconds') }}</span></div>
        <div class="form-help">{{ t('uptime.timeoutHelp') }}</div>
      </el-form-item>
      <el-form-item :label="t('uptime.retries')" prop="retries">
        <el-input-number v-model="form.retries" :min="1" :max="10" controls-position="right" />
        <div class="form-help">{{ t('uptime.retriesHelp') }}</div>
      </el-form-item>
      <el-form-item :label="t('uptime.notify')">
        <el-switch v-model="form.notify" />
        <div class="form-help">{{ t('uptime.notifyHelp') }}</div>
      </el-form-item>
      <el-form-item :label="t('common.remark')"><el-input v-model="form.remark" maxlength="200" /></el-form-item>
      <el-form-item :label="t('common.enable')"><el-switch v-model="form.enable" /></el-form-item>
    </el-form>
    <el-alert v-if="testResult" :type="testResult.ok ? 'success' : 'error'" :closable="false" show-icon class="test-result">
      <template #title>
        <span v-if="testResult.ok">{{ t('uptime.testOk', { ms: formatMs(testResult.ms) }) }}<template v-if="testResult.code"> · HTTP {{ testResult.code }}</template></span>
        <span v-else>{{ t('uptime.testFail') }}<template v-if="testResult.code"> · HTTP {{ testResult.code }}</template></span>
      </template>
      <div v-if="testResult.err" class="test-err">{{ testResult.err }}</div>
    </el-alert>
    <template #footer>
      <el-button :loading="testing" @click="runTest">{{ t('uptime.testNow') }}</el-button>
      <el-button @click="visible = false">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="saving" @click="save">{{ t('common.save') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { api } from '../api'
import GroupInput from './GroupInput.vue'
import { useFormLayout } from '../composables/useIsMobile'
import { validateForm } from '../composables/useFormValidate'
import { createItem, type CopySource } from '../copyDraft'
import { defaultMonitor, expectStatusValid, formatMs, isHTTPS, targetError, type CheckResult, type Monitor } from '../uptime'

const props = defineProps<{ monitor: Monitor; groups: string[]; copyFrom?: CopySource | null }>()
const emit = defineEmits<{ saved: [] }>()
const visible = defineModel<boolean>({ default: false })
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()
const formRef = ref<FormInstance>()
const form = ref<Monitor>(defaultMonitor())
const saving = ref(false)
const testing = ref(false)
const testResult = ref<CheckResult | null>(null)

// 每次打开对话框时用传入的监控项重置表单
watch(visible, (v) => {
  if (v) {
    form.value = { ...defaultMonitor(), ...props.monitor }
    testResult.value = null
  }
})

const https = computed(() => isHTTPS(form.value.target))

const targetPlaceholder = computed(() => {
  if (form.value.type === 'http') {
    return 'https://example.com/health'
  }
  return form.value.type === 'tcp' ? '192.168.1.10:22' : 'example.com'
})

const targetHelp = computed(() => {
  if (form.value.type === 'http') {
    return t('uptime.targetHelpHttp')
  }
  return form.value.type === 'tcp' ? t('uptime.targetHelpTcp') : t('uptime.targetHelpIcmp')
})

// 切换类型后清掉不再适用的目标写法，避免沿用旧类型的值
function onTypeChange() {
  if (targetError(form.value.type, form.value.target) !== '') {
    form.value.target = ''
  }
}

function targetMessage(code: string): string {
  switch (code) {
    case 'empty':
      return t('uptime.errTargetEmpty')
    case 'url':
      return t('uptime.errTargetUrl')
    case 'hostPort':
      return t('uptime.errTargetHostPort')
    default:
      return t('uptime.errTargetHost')
  }
}

const rules = computed<FormRules>(() => ({
  name: [{ required: true, message: t('uptime.errName'), trigger: 'blur' }],
  target: [
    {
      validator: (_r, v: string, cb: (e?: Error) => void) => {
        const code = targetError(form.value.type, v ?? '')
        cb(code ? new Error(targetMessage(code)) : undefined)
      },
      trigger: 'blur',
    },
  ],
  expectStatus: [
    {
      validator: (_r, v: string, cb: (e?: Error) => void) => {
        cb(form.value.type !== 'http' || expectStatusValid(v ?? '') ? undefined : new Error(t('uptime.errExpectStatus')))
      },
      trigger: 'blur',
    },
  ],
  timeout: [
    {
      validator: (_r, v: number, cb: (e?: Error) => void) => {
        cb(v < form.value.interval ? undefined : new Error(t('uptime.errTimeout')))
      },
      trigger: 'change',
    },
  ],
}))

// payload 去掉 key，并把不适用的 HTTP 字段还原为默认值
function payload(): Omit<Monitor, 'key'> {
  const { key, ...body } = form.value
  void key
  const d = defaultMonitor()
  if (body.type !== 'http') {
    body.method = d.method
    body.expectStatus = d.expectStatus
    body.keyword = ''
    body.ignoreTLS = false
  } else if (!isHTTPS(body.target)) {
    body.ignoreTLS = false
  }
  body.target = body.target.trim()
  return body
}

async function runTest() {
  if (!(await validateForm(formRef.value))) {
    return
  }
  testing.value = true
  try {
    testResult.value = await api.post<CheckResult>('/api/uptime/test', payload())
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    testing.value = false
  }
}

async function save() {
  if (!(await validateForm(formRef.value))) {
    return
  }
  saving.value = true
  try {
    if (form.value.key) {
      await api.put(`/api/uptime/monitors/${form.value.key}`, payload())
    } else {
      await createItem('/api/uptime/monitors', payload(), props.copyFrom)
    }
    visible.value = false
    emit('saved')
  } catch (e) {
    // 保存失败时保留表单内容
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.num {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
}
.test-result {
  margin-top: var(--g-space-3);
}
.test-err {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  word-break: break-all;
}
</style>

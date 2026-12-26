<template>
  <div class="hook-test">
    <el-button size="small" :loading="running" :disabled="off" data-testid="hook-test-btn" @click="start">
      <Send v-if="kind === 'webhook'" :size="14" class="btn-icon" />
      <Play v-else :size="14" class="btn-icon" />
      {{ label || (kind === 'webhook' ? t('hookTest.sendTest') : t('hookTest.runTest')) }}
    </el-button>
    <!-- 上次测试结果摘要，点击重新打开详情 -->
    <el-link v-if="result && !visible" :type="passed ? 'success' : 'danger'" class="last" data-testid="hook-test-last" @click="visible = true">
      {{ passed ? t('hookTest.lastOk') : t('hookTest.lastFail') }} · {{ metaText }}
    </el-link>
    <span v-if="requestError" class="req-error" data-testid="hook-test-error">{{ requestError }}</span>

    <el-dialog
      v-model="visible"
      :title="kind === 'webhook' ? t('hookTest.webhookTitle') : t('hookTest.scriptTitle')"
      width="720px"
      :fullscreen="isMobile"
      append-to-body
      class="hook-test-dialog"
    >
      <template v-if="result">
        <div class="status" data-testid="hook-test-status">
          <el-tag :type="passed ? 'success' : 'danger'" effect="dark">{{ passed ? t('hookTest.ok') : t('hookTest.fail') }}</el-tag>
          <span class="meta">{{ metaText }}</span>
        </div>
        <el-alert v-if="errorText" type="error" :closable="false" class="block" :title="errorText" data-testid="hook-test-err" />
        <el-alert
          v-if="unknown.length"
          type="warning"
          :closable="false"
          show-icon
          class="block"
          :title="t('hookTest.unknownVars', { list: unknown.map((n) => '{' + n + '}').join(' ') })"
          data-testid="hook-test-unknown"
        />
        <el-alert
          v-if="result.missingStunRules?.length"
          type="warning"
          :closable="false"
          show-icon
          class="block"
          :title="t('hookTest.missingStun', { list: result.missingStunRules.join('、') })"
        />

        <div class="section">
          <div class="section-title">{{ t('hookTest.vars') }}</div>
          <div v-if="vars.length" class="vars" data-testid="hook-test-vars">
            <div v-for="v in vars" :key="v.name" class="var-row">
              <div class="var-name mono">
                <template v-if="kind === 'webhook'">{{ '{' + v.name + '}' }}</template>
                <template v-else>{{ envNames(v.name).map((n) => '$' + n).join(' / ') }}</template>
                <el-tag v-if="v.sample" size="small" type="warning" class="sample">{{ t('hookTest.sample') }}</el-tag>
              </div>
              <div class="var-value mono" :class="{ empty: !v.value }">{{ v.value || t('hookTest.emptyValue') }}</div>
            </div>
          </div>
          <div v-else class="form-help">{{ t('hookTest.noVars') }}</div>
          <div v-if="hasSample" class="form-help">{{ t('hookTest.sampleHelp') }}</div>
        </div>

        <template v-if="result.webhook">
          <div class="section">
            <div class="section-title">{{ t('hookTest.request') }}</div>
            <pre class="code mono" data-testid="hook-test-request">{{ requestText }}</pre>
          </div>
          <div class="section">
            <div class="section-title">
              {{ t('hookTest.response') }}
              <span v-if="result.webhook.status" class="meta">HTTP {{ result.webhook.status }}</span>
            </div>
            <pre v-if="result.webhook.status" class="code mono" data-testid="hook-test-response">{{ prettyBody(result.webhook.response) || t('hookTest.emptyBody') }}</pre>
            <div v-else class="form-help">{{ t('hookTest.noResponse') }}</div>
          </div>
        </template>

        <div v-if="result.script" class="section">
          <div class="section-title">{{ t('hookTest.output') }}</div>
          <pre class="code mono" data-testid="hook-test-output">{{ result.script.output || t('hookTest.noOutput') }}</pre>
          <div v-if="result.script.truncated" class="form-help">{{ t('hookTest.truncated') }}</div>
        </div>
      </template>
      <template #footer>
        <el-button @click="visible = false">{{ t('common.close') }}</el-button>
        <el-button type="primary" :loading="running" data-testid="hook-test-again" @click="execute">{{ t('hookTest.again') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
// 手动测试 Webhook 或脚本：点击后用表单中（可以尚未保存的）配置实际调用一次，弹窗展示变量取值、渲染后的请求与响应或脚本输出。
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessageBox } from 'element-plus'
import { Play, Send } from 'lucide-vue-next'
import { errorText as apiErrorText } from '../api'
import { useIsMobile } from '../composables/useIsMobile'
import { isReadonly } from '../nav'
import { envNames, prettyBody, unknownPlaceholders, type HookTestResult } from '../hookTest'

const props = defineProps<{
  // 发起测试请求，返回测试结果；请求本身失败（如校验不通过）时抛出错误
  run: () => Promise<HookTestResult>
  kind: 'webhook' | 'script'
  // Webhook 中会替换变量的文本，用于提示拼错的变量名
  templates?: (string | null | undefined)[]
  label?: string
  disabled?: boolean
}>()

const { t } = useI18n()
const isMobile = useIsMobile()
const running = ref(false)
// 按钮显式传了 disabled，不再继承外层只读表单的禁用状态，这里自行判断：测试会真正执行命令或发出请求，只读账号无权调用
const off = computed(() => props.disabled || isReadonly.value)
const visible = ref(false)
const result = ref<HookTestResult | null>(null)
const requestError = ref('')

const trial = computed(() => result.value?.webhook ?? result.value?.script)
const passed = computed(() => !!trial.value?.ok)
const vars = computed(() => result.value?.vars ?? [])
const hasSample = computed(() => vars.value.some((v) => v.sample))
// 脚本正常退出时退出码已在摘要中显示，不再重复「exit status N」；启动失败、超时等（退出码 -1）才显示错误
const errorText = computed(() => {
  const s = result.value?.script
  if (s && s.exitCode >= 0) {
    return ''
  }
  return trial.value?.error ?? ''
})

// 摘要：Webhook 为状态码与耗时，脚本为退出码与耗时
const metaText = computed(() => {
  const r = result.value
  if (!r) {
    return ''
  }
  const ms = t('hookTest.duration', { ms: trial.value?.durationMs ?? 0 })
  if (r.webhook) {
    return r.webhook.status ? `HTTP ${r.webhook.status} · ${ms}` : ms
  }
  if (r.script?.timedOut) {
    return `${t('hookTest.timedOut')} · ${ms}`
  }
  return `${t('hookTest.exitCode', { code: r.script?.exitCode ?? -1 })} · ${ms}`
})

// 渲染后的请求：首行为方法与地址，其后为请求头，空行后为正文
const requestText = computed(() => {
  const w = result.value?.webhook
  if (!w) {
    return ''
  }
  const lines = [`${w.method} ${w.url}`, ...(w.headers ?? [])]
  if (w.body) {
    lines.push('', prettyBody(w.body))
  }
  return lines.join('\n')
})

const unknown = computed(() => (props.kind === 'webhook' ? unknownPlaceholders(props.templates ?? [], vars.value.map((v) => v.name)) : []))

async function start() {
  // 脚本会在本机真实执行（重载服务、改文件等都会发生），先让用户确认
  if (props.kind === 'script') {
    try {
      await ElMessageBox.confirm(t('hookTest.scriptConfirm'), t('hookTest.scriptConfirmTitle'), { type: 'warning' })
    } catch {
      return
    }
  }
  await execute()
}

async function execute() {
  running.value = true
  requestError.value = ''
  try {
    result.value = await props.run()
    visible.value = true
  } catch (e) {
    // 校验不通过等：没有测试结果可看，直接在按钮旁说明，并关闭可能还开着的旧结果
    requestError.value = apiErrorText(e)
    visible.value = false
  } finally {
    running.value = false
  }
}
</script>

<style scoped>
.hook-test {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-1) var(--g-space-5);
}
.btn-icon {
  margin-right: var(--g-space-1);
}
.last {
  font-size: var(--g-fs-sm);
}
.req-error {
  font-size: var(--g-fs-sm);
  color: var(--el-color-danger);
  word-break: break-all;
}
.status {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  margin-bottom: var(--g-space-5);
}
.meta {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  font-weight: normal;
}
.block {
  margin-bottom: var(--g-space-5);
}
.block :deep(.el-alert__title) {
  word-break: break-all;
}
.section {
  margin-bottom: var(--g-space-6);
}
.section-title {
  font-weight: 600;
  margin-bottom: var(--g-space-2);
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
}
.vars {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  overflow: hidden;
}
.var-row {
  display: grid;
  grid-template-columns: minmax(140px, 38%) 1fr;
  font-size: var(--g-fs-sm);
  border-top: 1px solid var(--el-border-color-lighter);
}
.var-row:first-child {
  border-top: none;
}
.var-name,
.var-value {
  padding: var(--g-space-2) var(--g-space-4);
  word-break: break-all;
}
.var-name {
  background: var(--el-fill-color-light);
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-2);
}
.var-value {
  white-space: pre-wrap;
}
.var-value.empty {
  color: var(--el-text-color-placeholder);
}
.code {
  margin: 0;
  padding: var(--g-space-3) var(--g-space-4);
  font-size: var(--g-fs-sm);
  line-height: 1.5;
  background: var(--el-fill-color-light);
  border-radius: 6px;
  max-height: 260px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
@media (max-width: 767.98px) {
  .var-row {
    grid-template-columns: 1fr;
  }
  .var-value {
    padding-top: var(--g-space-0);
  }
  .var-name {
    background: transparent;
    padding-bottom: 0;
    color: var(--el-text-color-secondary);
  }
}
</style>

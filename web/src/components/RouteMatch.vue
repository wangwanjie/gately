<template>
  <!-- 请求路由试匹配：输入一个访问地址，说明它会进入哪个监听、命中哪个站点与分路径，以及每一步的原因；结果全部由后端按运行时同样的判断给出 -->
  <el-dialog
    v-model="visible"
    :title="t('explain.route.title')"
    width="min(760px, 96vw)"
    top="5vh"
    append-to-body
    :fullscreen="isMobile"
    class="route-match"
    data-test="route-match"
    @closed="onClosed"
  >
    <el-form label-position="top" class="form" @submit.prevent="run(false)">
      <el-form-item :label="t('explain.route.url')">
        <el-input v-model="url" class="mono" clearable placeholder="https://app.example.com/api/x" data-test="route-url" @keyup.enter="run(false)" />
      </el-form-item>
      <div class="row">
        <el-form-item :label="t('explain.route.method')" class="col-method">
          <el-select v-model="method">
            <el-option v-for="m in METHODS" :key="m" :value="m" :label="m" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('explain.route.ip')" class="col-ip">
          <el-input v-model="ip" class="mono" clearable :placeholder="t('explain.route.ipPlaceholder')" @keyup.enter="run(false)" />
        </el-form-item>
        <el-form-item :label="t('explain.route.listener')" class="col-listener">
          <el-select v-model="listener" clearable :empty-values="[null, undefined]" :placeholder="t('explain.route.listenerAuto')">
            <el-option v-for="l in listenerOptions" :key="l.key" :value="l.key" :label="l.name || l.key" />
          </el-select>
        </el-form-item>
      </div>
      <div class="help">{{ t('explain.route.listenerHelp') }}</div>
      <el-button type="primary" :loading="loading" :disabled="!url.trim()" data-test="route-run" @click="run(false)">{{ t('explain.route.run') }}</el-button>
    </el-form>

    <el-alert v-if="error" type="error" :closable="false" show-icon :title="error" class="msg" />
    <el-alert v-if="refreshed" type="success" :closable="false" show-icon :title="t('explain.route.refreshed')" class="msg" data-test="route-refreshed" />

    <template v-if="result">
      <el-alert v-if="!result.candidates.length" type="warning" :closable="false" show-icon :title="t('explain.route.noListener', { port: result.port })" :description="t('explain.route.noListenerHelp')" class="msg" data-test="route-empty" />
      <div v-for="c in result.candidates" :key="c.listener + c.entry" class="card" :class="outcomeTone(c)" data-test="route-candidate">
        <div class="card-head">
          <span class="lname">{{ c.listenerName || c.listener }}</span>
          <el-tag size="small" effect="plain">{{ t('explain.route.portTag', { port: c.port }) }}</el-tag>
          <el-tag v-if="c.entry === 'httpPort'" size="small" type="info" effect="plain">{{ t('explain.route.entry.httpPort') }}</el-tag>
        </div>
        <div class="conclusion" data-test="route-conclusion">{{ conclusion(c, t) }}</div>
        <div v-if="c.cert" class="cert">{{ t('explain.route.cert', { name: c.cert.name || c.cert.domain }) }}</div>
        <ol class="steps">
          <li v-for="(s, i) in c.steps" :key="i" class="step">
            <span class="text">{{ stepText(s, t) }}</span>
            <el-tooltip v-if="s.runtime" :content="t('explain.route.runtimeTip')" placement="top">
              <el-tag size="small" type="info" effect="plain" class="tag">{{ t('explain.route.runtime') }}</el-tag>
            </el-tooltip>
            <el-tag v-if="s.verdict === 'allow'" size="small" type="success" class="tag">{{ t('explain.route.allow') }}</el-tag>
            <el-tag v-else-if="s.verdict === 'deny'" size="small" type="danger" class="tag">{{ t('explain.route.deny') }}</el-tag>
          </li>
        </ol>
      </div>
    </template>

    <template #footer>
      <el-button @click="visible = false">{{ t('common.close') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '../api'
import { useIsMobile } from '../composables/useIsMobile'
import { conclusion, outcomeTone, refreshDecision, routeQuery, stepText, type RouteMatchResult } from '../routeMatch'

const props = defineProps<{ listeners?: { key: string; name: string }[] }>()

const { t } = useI18n()
const isMobile = useIsMobile()

const METHODS = ['GET', 'POST', 'PUT', 'DELETE', 'PATCH', 'HEAD', 'OPTIONS']
// 对话框打开期间静默重新核对的间隔
const RECHECK_MS = 10000

const visible = ref(false)
const url = ref('')
const method = ref('GET')
const ip = ref('')
const listener = ref('')
const loading = ref(false)
const error = ref('')
const result = ref<RouteMatchResult | null>(null)
const refreshed = ref(false)
const fetched = ref<{ key: string; name: string }[]>([])

// 最近一次发起的请求序号，较早发出的请求返回后丢弃
let seq = 0
let timer: ReturnType<typeof setInterval> | undefined
// 静默核对沿用的查询参数：手动运行时记录，输入框之后的改动不影响核对
let lastQuery = ''

const listenerOptions = ref<{ key: string; name: string }[]>([])
watch(
  () => [props.listeners, fetched.value] as const,
  () => {
    listenerOptions.value = props.listeners?.length ? props.listeners : fetched.value
  },
  { immediate: true },
)

async function loadListeners() {
  if (props.listeners?.length) {
    return
  }
  try {
    const list = await api.get<{ key: string; name: string }[] | null>('/api/webservice/listeners')
    fetched.value = (list ?? []).map((l) => ({ key: l.key, name: l.name }))
  } catch {
    fetched.value = []
  }
}

// run 发起试匹配；silent 为 true 时是定时或获得焦点后的重新核对：不显示加载状态与错误，只在配置有变时更新结果
async function run(silent: boolean) {
  const query = silent ? lastQuery : routeQuery({ url: url.value, method: method.value, listener: listener.value, ip: ip.value })
  if (!silent) {
    if (!url.value.trim()) {
      return
    }
    lastQuery = query
    loading.value = true
    error.value = ''
    refreshed.value = false
  } else if (!query || loading.value) {
    return
  }
  const my = ++seq
  try {
    const r = await api.get<RouteMatchResult>(`/api/webservice/route-match?${query}`)
    if (my !== seq || !visible.value) {
      return
    }
    if (silent) {
      const d = refreshDecision(result.value, r)
      if (d.update) {
        result.value = r
      }
      if (d.changed) {
        refreshed.value = true
      }
    } else {
      result.value = r
    }
  } catch (e) {
    if (my === seq && !silent) {
      result.value = null
      error.value = errorText(e)
    }
  } finally {
    if (my === seq && !silent) {
      loading.value = false
    }
  }
}

function onFocus() {
  if (visible.value && result.value) {
    void run(true)
  }
}

function stopWatching() {
  if (timer) {
    clearInterval(timer)
    timer = undefined
  }
  window.removeEventListener('focus', onFocus)
}

watch(visible, (v) => {
  stopWatching()
  if (v) {
    timer = setInterval(() => {
      if (result.value) {
        void run(true)
      }
    }, RECHECK_MS)
    window.addEventListener('focus', onFocus)
  }
})

function onClosed() {
  // 关闭后丢弃进行中的请求结果
  seq++
  result.value = null
  error.value = ''
  refreshed.value = false
  loading.value = false
  lastQuery = ''
}

// open 打开对话框；给出访问地址时直接开始试匹配
function open(initial?: string) {
  visible.value = true
  void loadListeners()
  if (initial) {
    url.value = initial
    void run(false)
  }
}

onBeforeUnmount(stopWatching)
defineExpose({ open })
</script>

<style scoped>
.form .row {
  display: flex;
  gap: var(--g-space-5);
  flex-wrap: wrap;
}
.col-method {
  width: 120px;
}
.col-ip {
  flex: 1 1 160px;
}
.col-listener {
  flex: 1 1 180px;
}
.col-method :deep(.el-select),
.col-listener :deep(.el-select) {
  width: 100%;
}
.help {
  margin: -6px 0 var(--g-space-4);
  font-size: var(--g-fs-sm);
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}
.msg {
  margin: var(--g-space-4) 0;
}
.card {
  margin-top: var(--g-space-5);
  padding: var(--g-space-5) 14px;
  border: 1px solid var(--el-border-color-lighter);
  border-left-width: 4px;
  border-radius: var(--g-radius-sm);
  min-width: 0;
}
.card.ok {
  border-left-color: var(--el-color-success);
}
.card.info {
  border-left-color: var(--el-color-primary);
}
.card.warn {
  border-left-color: var(--el-color-warning);
}
.card.bad {
  border-left-color: var(--el-color-danger);
}
.card-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2);
  margin-bottom: var(--g-space-2);
}
.lname {
  font-weight: 600;
  overflow-wrap: anywhere;
}
.conclusion {
  font-size: var(--g-fs-base);
  font-weight: 600;
  line-height: 1.6;
  overflow-wrap: anywhere;
}
.cert {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.steps {
  margin: var(--g-space-4) 0 0;
  padding-left: var(--g-space-7);
}
.step {
  margin: var(--g-space-1) 0;
  font-size: var(--g-fs-md);
  line-height: 1.7;
}
.step .text {
  overflow-wrap: anywhere;
}
.tag {
  margin-left: var(--g-space-2);
}
</style>

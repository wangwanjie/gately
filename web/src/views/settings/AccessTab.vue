<template>
  <!-- 设置 › 管理入口：当前访问路径、管理界面监听、访问限制与未授权访问的响应方式 -->
  <div>
    <!-- 当前访问路径：修改其中经过的转发、监听或站点时，保存前会提醒 -->
    <div v-if="accessPath" id="sec-accesspath" class="g-card" data-test="access-path-card">
      <div class="g-card-head">
        <div class="g-card-title"><Route :size="16" />{{ t('accessPath.cardTitle') }}</div>
        <div class="head-ops">
          <!-- 几处要一起改的修改：先开始批量修改，改完再一起生效 -->
          <el-button v-if="!confirmState.hold" size="small" :icon="Layers" data-test="hold-begin" @click="startHold">{{ t('changeset.begin') }}</el-button>
          <el-button text size="small" :icon="RefreshCw" @click="loadAccessPath">{{ t('common.refresh') }}</el-button>
        </div>
      </div>
      <div class="g-card-body">
        <AccessPathChain :path="accessPath" />
        <div class="form-help">{{ t('accessPath.cardHelp') }}</div>
        <div class="form-help">{{ t('changeset.help') }}</div>
      </div>
    </div>
    <div v-if="form" id="sec-listen" class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><Network :size="16" />{{ t('settings.listen.title') }}</div>
      </div>
      <div class="g-card-body">
        <el-form :model="form" label-width="140px" :label-position="labelPosition">
          <el-form-item :label="t('settings.listen.http')">
            <el-input v-model="form.listen" placeholder=":16680" class="w-280 mono" />
            <span class="help"><el-tag size="small" type="warning">{{ t('settings.listen.needRestart') }}</el-tag> {{ t('settings.listen.httpHelp') }}</span>
          </el-form-item>
          <el-form-item :label="t('settings.listen.https')">
            <el-input v-model="form.httpsListen" :placeholder="t('settings.listen.httpsPlaceholder')" class="w-280 mono" />
            <span class="help"><el-tag size="small" type="warning">{{ t('settings.listen.needRestart') }}</el-tag> {{ t('settings.listen.httpsHelp') }}</span>
          </el-form-item>
          <el-form-item id="sec-forcehttps" :label="t('settings.listen.forceHttps')">
            <el-switch v-model="form.forceHTTPS" :disabled="!form.httpsListen && !form.forceHTTPS" />
            <span class="help">{{ t('settings.listen.forceHttpsHelp') }}</span>
          </el-form-item>
          <!-- 保存可能切断访问路径的配置后，限时确认管理界面仍可访问，超时自动回滚 -->
          <el-form-item id="sec-confirm" :label="t('settings.confirm.label')">
            <el-switch v-model="confirmOn" data-test="confirm-switch" />
            <template v-if="confirmOn">
              <el-input-number v-model="confirmValue" :min="30" :max="600" :step="10" class="limit-num" data-test="confirm-timeout" />
              <span class="help">{{ t('settings.confirm.seconds') }}</span>
            </template>
            <div class="form-help">{{ t('settings.confirm.help') }}</div>
          </el-form-item>
        </el-form>
      </div>
    </div>
    <div v-if="form" id="sec-restrict" class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><DoorClosed :size="16" />{{ t('settings.restrict.title') }}</div>
      </div>
      <div class="g-card-body">
        <el-form :model="form" label-width="140px" :label-position="labelPosition">
          <el-form-item id="sec-entry" :label="t('settings.restrict.safePath')">
            <el-input v-model="form.safePath" :placeholder="t('settings.restrict.safePathPlaceholder')" class="w-280 mono">
              <template #append>
                <el-button :icon="Sparkles" :aria-label="t('settings.restrict.random')" @click="randomEntry" />
              </template>
            </el-input>
            <i18n-t keypath="settings.restrict.safePathHelp" tag="div" class="form-help">
              <template #url>
                <span class="mono code">{{ t('settings.restrict.urlPrefix') }}{{ entryPath || '/<' + t('settings.restrict.entryName') + '>' }}</span>
              </template>
            </i18n-t>
          </el-form-item>
          <el-form-item id="sec-lanonly" :label="t('settings.restrict.lanOnly')">
            <el-switch v-model="form.lanOnly" />
            <span class="help">{{ t('settings.restrict.lanOnlyHelp') }}</span>
          </el-form-item>
          <!-- 仅飞牛 fpk 包（统一网关方式运行）显示 -->
          <el-form-item v-if="form.gatewayAvailable" id="sec-gatewaysso" :label="t('settings.restrict.gatewaySSO')">
            <el-switch v-model="form.gatewaySSO" />
            <span class="help">{{ t('settings.restrict.gatewaySSOHelp') }}</span>
          </el-form-item>
          <el-form-item id="sec-trustproxy" :label="t('settings.restrict.trustProxy')">
            <el-switch v-model="trustProxy" />
            <span class="help">{{ t('settings.restrict.trustProxyHelp') }}</span>
          </el-form-item>
          <el-form-item v-if="trustProxy" :label="t('settings.restrict.trustedProxies')">
            <el-select v-model="trustedProxies" multiple filterable allow-create default-first-option :reserve-keyword="false" :placeholder="t('settings.restrict.trustedProxiesPlaceholder')" class="w-480" />
            <div class="help">{{ t('settings.restrict.trustedProxiesHelp') }}</div>
          </el-form-item>
          <el-form-item v-if="trustProxy" :label="t('settings.restrict.assumeHttps')">
            <el-switch v-model="form.assumeProxyHttps" data-test="assume-https" />
            <span class="help">{{ t('settings.restrict.assumeHttpsHelp') }}</span>
          </el-form-item>
          <!-- 未授权访问（封禁、仅内网拦截、未通过安全入口）的响应方式，用于隐藏管理端口 -->
          <el-form-item id="sec-deny" :label="t('settings.restrict.deny.label')">
            <el-select v-model="denyModeSel" class="w-280" data-test="deny-mode">
              <el-option v-for="m in denyModes" :key="m.value" :value="m.value" :label="m.label" />
            </el-select>
            <div class="form-help">{{ denyModeHelp }}</div>
            <div v-if="denyWarnings.length" class="deny-warns">
              <div v-for="w in denyWarnings" :key="w" class="deny-warn"><TriangleAlert :size="13" /><span>{{ w }}</span></div>
            </div>
          </el-form-item>
          <template v-if="form.denyMode === 'custom'">
            <el-form-item :label="t('settings.restrict.deny.status')">
              <el-select v-model="form.denyStatus" class="w-280" data-test="deny-status">
                <el-option v-for="c in denyStatuses" :key="c.value" :value="c.value" :label="c.label" />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('settings.restrict.deny.page')">
              <!-- 输入框与大小栏放在同一容器，大小栏始终贴在输入框下方 -->
              <div class="w-480">
                <el-input v-model="form.denyPage" type="textarea" :rows="8" class="mono deny-page" spellcheck="false" :placeholder="t('settings.restrict.deny.pagePlaceholder')" data-test="deny-page" />
                <div class="deny-page-bar">
                  <span :class="['deny-size', { over: denyPageBytes > denyPageMax }]">{{ formatKB(denyPageBytes) }} / {{ formatKB(denyPageMax) }}</span>
                  <span class="deny-page-ops">
                    <el-button size="small" link type="primary" @click="fillDenySample">{{ t('settings.restrict.deny.sample') }}</el-button>
                    <el-button size="small" link type="primary" :icon="Eye" :disabled="!form.denyPage" @click="denyPreview = true">{{ t('settings.restrict.deny.preview') }}</el-button>
                  </span>
                </div>
              </div>
              <div class="form-help">{{ t('settings.restrict.deny.pageHelp') }}</div>
            </el-form-item>
          </template>
        </el-form>
      </div>
    </div>

    <!-- 自定义页面预览：iframe 不带任何 sandbox 许可，页面中的脚本、表单与外部资源都不会执行 -->
    <el-dialog v-model="denyPreview" :title="t('settings.restrict.deny.previewTitle', { code: form?.denyStatus ?? 200 })" width="760px" class="deny-preview-dialog" append-to-body>
      <iframe v-if="denyPreview" class="deny-preview" sandbox="" referrerpolicy="no-referrer" :srcdoc="denyPreviewDoc" :title="t('settings.restrict.deny.preview')" />
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { DoorClosed, Eye, Layers, Network, RefreshCw, Route, Sparkles, TriangleAlert } from 'lucide-vue-next'
import { api, type SystemSettings } from '../../api'
import { useFormLayout } from '../../composables/useIsMobile'
import { beginHold, confirmState } from '../../configConfirm'
import AccessPathChain from '../../components/AccessPathChain.vue'
import type { AccessPath } from '../../accessPath'
import { denyWarningKeys, entryPathOf, formatKB } from '../../settingsForm'
import { useSettingsStore } from './settingsStore'

const emit = defineEmits<{ path: [has: boolean] }>()
const { t } = useI18n()
const { labelPosition } = useFormLayout()
const { form } = useSettingsStore()

// 配置变更确认：confirmTimeout 为 0 表示默认 90 秒，负数表示关闭
const confirmOn = computed({
  get: () => (form.value?.confirmTimeout ?? 0) >= 0,
  set: (v: boolean) => {
    if (form.value) {
      form.value.confirmTimeout = v ? 0 : -1
    }
  },
})
const confirmValue = computed({
  get: () => ((form.value?.confirmTimeout ?? 0) > 0 ? form.value!.confirmTimeout : 90),
  set: (v: number | undefined) => {
    if (form.value) {
      form.value.confirmTimeout = !v || v === 90 ? 0 : v
    }
  },
})

// 界面上用"信任"开关，配置中存的是关闭标志（默认信任）
const trustProxy = computed({
  get: () => !form.value?.disableProxyHeaders,
  set: (v: boolean) => {
    if (form.value) {
      form.value.disableProxyHeaders = !v
    }
  },
})

const trustedProxies = computed({
  get: () => form.value?.trustedProxies ?? [],
  set: (v: string[]) => {
    if (form.value) {
      form.value.trustedProxies = v.map((s) => s.trim()).filter(Boolean)
    }
  },
})

const entryPath = computed(() => entryPathOf(form.value?.safePath))

function randomEntry() {
  if (form.value) {
    form.value.safePath = '/' + Math.random().toString(36).slice(2, 10)
  }
}

// ---------- 未授权访问的响应方式 ----------
// 与后端 deny.go 一致：自定义页面可选的状态码与大小上限（按 UTF-8 字节计）
const denyPageMax = 64 * 1024
const denyPreview = ref(false)
const denyModes = computed(() =>
  ['default', 'notfound', 'blank', 'close', 'drop', 'custom'].map((value) => ({ value, label: t(`settings.restrict.deny.modes.${value}`) })),
)
// 默认方式在配置中是空串，el-select 会把空串当作未选择而显示占位文字，界面上用 default 代替
const denyModeSel = computed({
  get: () => form.value?.denyMode || 'default',
  set: (v: string) => {
    if (form.value) {
      form.value.denyMode = (v === 'default' ? '' : v) as SystemSettings['denyMode']
    }
  },
})
// 状态码说明用 HTTP 标准原因短语，不随界面语言变化
const denyStatuses = [
  [200, 'OK'],
  [403, 'Forbidden'],
  [404, 'Not Found'],
  [410, 'Gone'],
  [500, 'Internal Server Error'],
  [502, 'Bad Gateway'],
  [503, 'Service Unavailable'],
].map(([value, reason]) => ({ value: value as number, label: `${value} ${reason}` }))
const denyModeHelp = computed(() => t(`settings.restrict.deny.help.${form.value?.denyMode || 'default'}`))
// 预览时加上与服务端相同的 CSP（deny.go 的 denyPageCSP，sandbox 由 iframe 属性提供），
// 外部图片、样式表等不会加载，预览效果与访客所见一致，也不会让第三方得知管理员的地址；
// meta 放在 doctype 之后，避免页面退回怪异模式
const denyPreviewCSP = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src data:; media-src data:; form-action 'none'; base-uri 'none'">`
const denyPreviewDoc = computed(() => {
  const page = form.value?.denyPage ?? ''
  const m = /^\s*<!doctype[^>]*>/i.exec(page)
  return m ? m[0] + denyPreviewCSP + page.slice(m[0].length) : denyPreviewCSP + page
})
const denyPageBytes = computed(() => new TextEncoder().encode(form.value?.denyPage ?? '').length)

// denyWarnings 提示所选方式的边界：入口输错时不再有提示、端口本身仍然开放
const denyWarnings = computed(() => denyWarningKeys(form.value).map((k) => t(k)))

async function fillDenySample() {
  const f = form.value
  if (!f) {
    return
  }
  if (f.denyPage.trim()) {
    try {
      await ElMessageBox.confirm(t('settings.restrict.deny.sampleConfirm'), { type: 'warning' })
    } catch {
      return
    }
  }
  f.denyPage = denySample
}

// 示例页面：仿照常见 Web 服务器的默认欢迎页，不含任何产品信息
const denySample = `<!doctype html>
<html>
<head>
<meta charset="utf-8">
<title>Welcome</title>
<style>
body { margin: 0; padding: 48px 24px; font-family: sans-serif; color: #333; }
h1 { font-size: 28px; font-weight: normal; }
</style>
</head>
<body>
<h1>It works!</h1>
<p>This is the default web page for this server.</p>
</body>
</html>
`

// startHold 开始批量修改：此后端口转发、协议分流与 Web 服务的保存暂缓生效，页面顶部显示横幅
async function startHold() {
  try {
    await beginHold()
    ElMessage.success(t('changeset.started'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// 当前访问路径：读取失败（例如只读账号）时不显示
const accessPath = ref<AccessPath>()
async function loadAccessPath() {
  try {
    accessPath.value = await api.get<AccessPath>('/api/system/access-path')
  } catch {
    accessPath.value = undefined
  }
  // 父组件据此决定锚点导航里是否列出访问路径卡片
  emit('path', !!accessPath.value)
}

onMounted(loadAccessPath)
</script>

<style scoped>
.head-ops {
  display: flex;
  gap: var(--g-space-2);
}
.head-ops .el-button + .el-button {
  margin-left: 0;
}
.deny-warns {
  display: grid;
  gap: var(--g-space-1);
  width: 100%;
  margin-top: var(--g-space-2);
}
.deny-warn {
  display: flex;
  align-items: flex-start;
  gap: var(--g-space-2);
  font-size: var(--g-fs-sm);
  line-height: 1.5;
  color: var(--el-color-warning-dark-2, var(--el-color-warning));
}
.deny-warn svg {
  flex: none;
  margin-top: var(--g-space-0);
}
.deny-page :deep(textarea) {
  font-size: var(--g-fs-sm);
  line-height: 1.5;
}
.deny-page-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-3);
  margin-top: var(--g-space-1);
}
.deny-page-ops {
  display: inline-flex;
  gap: var(--g-space-1);
}
.deny-page-ops .el-button + .el-button {
  margin-left: 0;
}
.deny-size {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
}
.deny-size.over {
  color: var(--el-color-danger);
  font-weight: 600;
}
.deny-preview {
  display: block;
  width: 100%;
  height: min(60vh, 520px);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
  background: #fff;
}
.limit-num {
  margin-left: var(--g-space-5);
}
</style>

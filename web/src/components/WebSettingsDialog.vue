<template>
  <!-- Web 服务全局设置：可信代理与真实 IP、认证标记密钥、第三方登录、共享用户摘要、访问控制与错误页面库 -->
  <el-dialog v-model="settingsVisible" :title="t('web.settingsTitle')" width="640px" :fullscreen="isMobile" :before-close="settingsGuard.beforeClose">
    <el-form v-if="settings" :model="settings" label-width="150px" :label-position="labelPosition">
      <el-form-item :label="t('web.enableModule')"><el-switch v-model="settings.enable" /></el-form-item>
      <el-form-item :label="t('web.trustedProxies')">
        <el-input v-model="trustedText" type="textarea" :rows="4" class="mono" :placeholder="t('web.trustedPlaceholder')" />
      </el-form-item>
      <!-- 全局内网网段：导航面板内外网判断与站点准入“局域网地址无需放行”共用 -->
      <el-form-item :label="t('web.lanCidrs')" data-test="web-lan-cidrs">
        <el-input v-model="lanCidrsText" type="textarea" :rows="2" class="mono" placeholder="100.64.0.0/10" />
        <div class="form-help">{{ t('web.lanCidrsHelp') }}</div>
      </el-form-item>
      <!-- 额外写进访问日志字段 req.<小写头名> 的请求头 -->
      <el-divider content-position="left">{{ t('web.logHeadersDivider') }}</el-divider>
      <el-form-item :label="t('web.logRequestHeaders')" data-test="log-request-headers">
        <el-select
          v-model="logRequestHeaders"
          multiple
          filterable
          allow-create
          default-first-option
          :reserve-keyword="false"
          :placeholder="t('web.logRequestHeadersPlaceholder')"
          class="w-full"
        >
          <el-option v-for="h in logRequestHeaderOptions" :key="h" :label="h" :value="h" />
        </el-select>
        <div class="form-help">{{ t('web.logRequestHeadersHelp') }}</div>
      </el-form-item>
      <!-- 站点在 CDN / WAF 之后时，按可信代理的请求头取得访客真实地址 -->
      <el-divider content-position="left">{{ t('web.realIPDivider') }}</el-divider>
      <el-form-item :label="t('web.realIPFrom')">
        <el-input v-model="realIPFromText" type="textarea" :rows="3" class="mono" :placeholder="t('web.realIPFromPlaceholder')" />
        <div class="form-help">{{ t('web.realIPFromHelp') }}</div>
      </el-form-item>
      <el-form-item :label="t('web.realIPHeaders')">
        <el-select
          v-model="realIPHeaders"
          multiple
          filterable
          allow-create
          default-first-option
          :reserve-keyword="false"
          :disabled="!settings.realIPFrom?.length"
          :placeholder="t('web.realIPHeadersPlaceholder')"
          class="w-full"
        >
          <el-option v-for="h in realIPHeaderOptions" :key="h" :label="h" :value="h" />
        </el-select>
        <div class="form-help">{{ t('web.realIPHeadersHelp') }}</div>
      </el-form-item>
      <!-- 可信代理写入访客源端口的请求头（#83）；从请求头取得访客地址时源端口只能来自这里 -->
      <el-form-item :label="t('web.realPortHeader')">
        <el-select
          v-model="realPortHeader"
          filterable
          allow-create
          clearable
          default-first-option
          :reserve-keyword="false"
          :disabled="!settings.realIPFrom?.length"
          :placeholder="t('web.realPortHeaderPlaceholder')"
          class="w-full"
        >
          <el-option v-for="h in realPortHeaderOptions" :key="h" :label="h" :value="h" />
        </el-select>
        <div class="form-help">{{ t('web.realPortHeaderHelp') }}</div>
      </el-form-item>
      <!-- 双层 Gately（#81）：外层只做 WAF、内层负责登录时，两端填写相同的密钥，内层签发认证标记、外层校验放行 -->
      <el-divider content-position="left">{{ t('web.authMarkerDivider') }}</el-divider>
      <el-form-item :label="t('web.authMarkerKey')" data-test="auth-marker-key">
        <div class="marker-key">
          <SecretInput v-model="settings.authMarkerKey" class="mono" :placeholder="t('web.authMarkerKeyPlaceholder')" :reveal="secretOf('/api/webservice/settings/secrets/marker', 'authMarkerKey')" />
          <el-button @click="generateMarkerKey">{{ t('web.authMarkerGenerate') }}</el-button>
          <el-button :disabled="!settings.authMarkerKey" @click="copyMarkerKey">{{ t('common.copy') }}</el-button>
        </div>
        <div class="form-help">{{ t('web.authMarkerKeyHelp') }}</div>
      </el-form-item>
      <el-divider content-position="left">{{ t('web.thirdPartyDivider') }}</el-divider>
      <el-form-item :label="t('web.callbackBase')">
        <el-input v-if="settings" v-model="settings.oauthCallbackBase" :placeholder="t('web.callbackPlaceholder')" />
        <div class="form-help">{{ t('web.callbackHelp', { url: (settings?.oauthCallbackBase || 'https://...').replace(/\/$/, '') + '/__gately_auth/oauth/callback' }) }}</div>
      </el-form-item>
      <OAuthProviders v-if="settings" v-model="settings.oauthProviders" secrets-url="/api/webservice/settings/secrets/oauth" />
      <el-divider content-position="left">{{ t('web.sharedUsersDivider') }}</el-divider>
      <!-- 共享用户与 OIDC 身份提供方在「认证用户」页面集中管理，这里只显示摘要 -->
      <el-form-item :label="t('web.sharedUsers')">
        <div class="users-summary">
          <span>{{ t('web.usersSummary', { users: settings.authUsers.length, clients: settings.oidc.clients.length }) }}</span>
          <el-tag size="small" :type="settings.oidc.enable ? 'success' : 'info'">{{ settings.oidc.enable ? t('web.oidcOn') : t('web.oidcOff') }}</el-tag>
          <router-link to="/web/users" class="users-link" @click="settingsVisible = false">{{ t('web.manageUsers') }}</router-link>
        </div>
        <div class="form-help">{{ t('web.manageUsersHelp') }}</div>
      </el-form-item>
      <AccessSettings v-if="settings" v-model:auto-ban-seconds="settings.autoBanSeconds" />
      <IPListsManager v-if="settings" @changed="emit('iplists-changed')" />
      <!-- 自定义错误页面库：各站点在「错误页」页签中引用 -->
      <el-divider content-position="left">{{ t('errorPages.managerTitle') }}</el-divider>
      <el-form-item :label="t('errorPages.library')">
        <el-button size="small" :icon="FileCode" data-test="settings-error-pages" @click="errorPagesVisible = true">{{ t('errorPages.manage') }}</el-button>
        <div class="form-help">{{ t('errorPages.managerHelp') }}</div>
      </el-form-item>
    </el-form>
    <template #footer>
      <EditFooter :saving="saving" @cancel="settingsGuard.close()" @save="saveSettings" />
    </template>
  </el-dialog>
  <!-- 自定义错误页面库：各站点在「错误页」页签中引用 -->
  <ErrorPagesManager v-model="errorPagesVisible" />
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { FileCode } from 'lucide-vue-next'
import { api } from '../api'
import { isReadonly as readonly } from '../nav'
import EditFooter from './EditFooter.vue'
import SecretInput from './SecretInput.vue'
import OAuthProviders from './OAuthProviders.vue'
import AccessSettings from './AccessSettings.vue'
import IPListsManager from './IPListsManager.vue'
import ErrorPagesManager from './ErrorPagesManager.vue'
import { SECRET_MASK, fetchSecret, secretOf } from '../secrets'
import { copyText } from '../composables/useClipboard'
import { useEditGuard } from '../composables/useEditGuard'
import { useFormLayout } from '../composables/useIsMobile'
import { useListText, splitLines } from '../composables/useListText'
import { fetchWebSettings, settingsBody, type WebSettings } from '../webSettings'

// saved：设置已保存，宿主刷新模块状态与列表；iplists-changed：订阅 IP 列表有增删，宿主刷新站点可选项
const emit = defineEmits<{ saved: []; 'iplists-changed': [] }>()
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()
const settingsVisible = ref(false)
const saving = ref(false)
const settings = ref<WebSettings>()
// errorPagesVisible 为自定义错误页面库对话框
const errorPagesVisible = ref(false)
const settingsGuard = useEditGuard({ visible: settingsVisible, value: () => settings.value, disabled: () => readonly.value })

// 输入框保留原始文本，回车可正常换行（见 useListText）
const bind = (get: () => string[] | null | undefined, set: (v: string[]) => void) => useListText(get, set, { split: splitLines })
const trustedText = bind(
  () => settings.value?.trustedProxies,
  (v) => {
    if (settings.value) {
      settings.value.trustedProxies = v
    }
  },
)

const lanCidrsText = bind(
  () => settings.value?.lanCidrs,
  (v) => {
    if (settings.value) {
      settings.value.lanCidrs = v
    }
  },
)

const realIPFromText = bind(
  () => settings.value?.realIPFrom,
  (v) => {
    if (settings.value) {
      settings.value.realIPFrom = v
    }
  },
)
// 常见代理写入真实地址的请求头，也可输入自定义头名；选择顺序即查找顺序
const realIPHeaderOptions = ['CF-Connecting-IP', 'X-Forwarded-For', 'X-Real-IP', 'True-Client-IP']
const realIPHeaders = computed({
  get: () => settings.value?.realIPHeaders ?? [],
  set: (v: string[]) => {
    if (settings.value) {
      settings.value.realIPHeaders = v
    }
  },
})
// 常见代理写入访客源端口的请求头（如 nginx 的 proxy_set_header X-Real-Port $remote_port），也可输入自定义头名
const realPortHeaderOptions = ['X-Real-Port', 'X-Forwarded-For-Port', 'X-Client-Port']
const realPortHeader = computed({
  get: () => settings.value?.realPortHeader ?? '',
  set: (v: string | undefined) => {
    if (settings.value) {
      settings.value.realPortHeader = (v ?? '').trim()
    }
  },
})
// 常见业务链路、设备标识与边缘网关请求头，也可输入任意非凭据自定义头名
const logRequestHeaderOptions = ['X-Client-Id', 'X-Trace-Id', 'X-Request-Id', 'X-Tenant-Code', 'CF-RAY', 'Origin']
const logRequestHeaders = computed({
  get: () => settings.value?.logRequestHeaders ?? [],
  set: (v: string[]) => {
    if (settings.value) {
      settings.value.logRequestHeaders = v
    }
  },
})

// generateMarkerKey 在浏览器中生成 32 个字符的随机认证标记密钥，保存后生效；另一端填写同一个值
function generateMarkerKey() {
  if (!settings.value) {
    return
  }
  const b = new Uint8Array(24)
  crypto.getRandomValues(b)
  settings.value.authMarkerKey = btoa(String.fromCharCode(...b)).replace(/\+/g, '-').replace(/\//g, '_')
}

// copyMarkerKey 复制认证标记密钥，已保存的密钥先取回明文
async function copyMarkerKey() {
  let v = settings.value?.authMarkerKey
  try {
    if (v === SECRET_MASK) {
      v = await fetchSecret('/api/webservice/settings/secrets/marker', 'authMarkerKey')
    }
    if (v) {
      copyText(v)
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// open 读取最新设置后打开弹窗；读取失败时提示原因
async function open() {
  try {
    settings.value = await fetchWebSettings()
  } catch (e) {
    ElMessage.error((e as Error).message)
    return
  }
  settingsVisible.value = true
}

async function saveSettings() {
  const s = settings.value
  if (!s) {
    return
  }
  saving.value = true
  try {
    await api.put('/api/webservice/settings', settingsBody(s))
    settingsVisible.value = false
    ElMessage.success(t('common.saved'))
    emit('saved')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

// visible 供宿主在编辑期间暂停列表轮询
defineExpose({ open, visible: settingsVisible })
</script>

<style scoped>
/* 认证标记密钥：输入框占满剩余宽度，窄屏时按钮换到下一行 */
.marker-key {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  width: 100%;
}
.marker-key > .el-input {
  flex: 1 1 280px;
  min-width: 0;
}
.marker-key > .el-button {
  margin-left: 0;
}
.users-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
}
.users-link {
  color: var(--g-text-primary);
  text-decoration: none;
}
.users-link:hover {
  text-decoration: underline;
}
.w-full {
  width: 100%;
}
</style>

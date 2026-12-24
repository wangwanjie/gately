<template>
  <!-- 设置 › 账号与安全：安全评分、管理员账号、两步验证、退出所有设备、通行密钥、只读账号、登录保护、第三方登录 -->
  <div>
    <div id="sec-score">
      <SecurityCenter @go="(id: string) => emit('go', id)" />
    </div>

    <div class="grid-2">
      <div id="sec-account" class="g-card">
        <div class="g-card-head">
          <div class="g-card-title"><KeyRound :size="16" />{{ t('settings.admin.title') }}</div>
        </div>
        <div class="g-card-body">
          <el-form :model="account" label-width="100px" :label-position="labelPosition" class="narrow">
            <el-form-item :label="t('settings.currentPassword')" required>
              <el-input v-model="account.oldPassword" type="password" show-password autocomplete="current-password" />
            </el-form-item>
            <el-form-item :label="t('settings.admin.username')" required>
              <el-input v-model="account.username" autocomplete="username" />
            </el-form-item>
            <el-form-item :label="t('settings.admin.newPassword')" required>
              <el-input v-model="account.newPassword" type="password" show-password :placeholder="t('settings.admin.newPasswordPlaceholder')" autocomplete="new-password" />
              <PasswordStrength :password="account.newPassword" :username="account.username" />
            </el-form-item>
            <el-form-item :label="t('settings.admin.confirmPassword')" required>
              <el-input v-model="account.confirm" type="password" show-password autocomplete="new-password" />
            </el-form-item>
            <el-form-item label=" ">
              <el-button type="primary" :loading="accountSaving" @click="saveAccount">{{ t('settings.admin.submit') }}</el-button>
              <div class="form-help">{{ t('settings.admin.help') }}</div>
            </el-form-item>
          </el-form>
        </div>
      </div>

      <div class="stack">
        <div id="sec-twofactor" class="g-card">
          <div class="g-card-head">
            <div class="g-card-title"><Smartphone :size="16" />{{ t('settings.totp.title') }}</div>
            <StatusBadge :type="totp.enabled ? 'ok' : 'off'" :text="totp.enabled ? t('common.enabled') : t('settings.notEnabled')" />
          </div>
          <div class="g-card-body">
            <template v-if="totp.enabled">
              <p class="desc">{{ t('settings.totp.enabledDesc') }}</p>
              <el-button type="danger" plain :icon="ShieldOff" @click="openTOTP('disable')">{{ t('settings.totp.disable') }}</el-button>
            </template>
            <template v-else>
              <p class="desc">{{ t('settings.totp.introDesc') }}</p>
              <el-button type="primary" plain :icon="ShieldCheck" :loading="totp.preparing" @click="setupTOTP">{{ t('settings.totp.start') }}</el-button>
            </template>
          </div>
        </div>

        <!-- 退出所有设备：使全部管理界面会话失效，API 令牌不受影响 -->
        <div id="sec-sessions" class="g-card">
          <div class="g-card-head">
            <div class="g-card-title"><LogOut :size="16" />{{ t('settings.sessions.title') }}</div>
          </div>
          <div class="g-card-body">
            <p class="desc">{{ t('settings.sessions.desc') }}</p>
            <el-button type="danger" plain :icon="LogOut" :loading="sessionsRevoking" @click="revokeAllSessions">{{ t('settings.sessions.button') }}</el-button>
          </div>
        </div>
      </div>
    </div>

    <!-- 两步验证弹窗：启用时展示二维码，启用与关闭都需当前密码，验证码输满 6 位自动提交 -->
    <el-dialog
      v-model="totp.dialog"
      :title="totp.mode === 'enable' ? t('settings.totp.enableTitle') : t('settings.totp.disable')"
      width="440px"
      class="totp-dialog"
      align-center
      :close-on-click-modal="false"
      @opened="focusTOTP"
      @closed="cancelTOTP"
    >
      <template v-if="totp.mode === 'enable'">
        <p class="desc">{{ t('settings.totp.scanDesc') }}</p>
        <div class="qr-wrap">
          <img v-if="totp.qr" :src="totp.qr" class="qr" :alt="t('settings.totp.qrAlt')" />
          <div class="secret-box">
            <div class="meta">{{ t('settings.totp.manualHint') }}</div>
            <div ref="totpSecretEl" class="mono secret">{{ totp.secret }}</div>
            <el-button size="small" text :icon="Copy" @click="copyText(totp.secret, { el: totpSecretEl })">{{ t('settings.totp.copySecret') }}</el-button>
          </div>
        </div>
      </template>
      <p v-else class="desc">{{ t('settings.totp.disablePrompt') }}</p>
      <div class="totp-field">
        <div class="totp-label">{{ t('settings.currentPassword') }}</div>
        <el-input
          ref="totpPasswordInput"
          v-model="totp.password"
          type="password"
          show-password
          autocomplete="current-password"
          :disabled="totp.submitting"
          @keyup.enter="submitTOTP"
        />
      </div>
      <div class="totp-field">
        <div class="totp-label">{{ t('settings.totp.code') }}</div>
        <OtpInput ref="totpCodeInput" v-model="totp.code" :disabled="totp.submitting" :aria-label="t('settings.totp.code')" @complete="submitTOTP" />
      </div>
      <div class="totp-status">
        <template v-if="totp.submitting"><LoaderCircle :size="14" class="spin" />{{ t('settings.totp.verifying') }}</template>
        <template v-else>{{ t('settings.totp.autoHint') }}</template>
      </div>
    </el-dialog>

    <PasskeyManager @changed="loadSecurity" />

    <ReadonlyUsers />

    <div v-if="form" id="sec-loginprotect" class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><LockKeyhole :size="16" />{{ t('settings.loginProtect.title') }}</div>
      </div>
      <div class="g-card-body">
        <el-form :model="form" label-width="140px" :label-position="labelPosition">
          <el-form-item :label="t('settings.loginProtect.sessionHours')">
            <el-input-number v-model="form.sessionHours" :min="1" :max="8760" />
            <span class="help">{{ t('settings.loginProtect.sessionHoursHelp') }}</span>
          </el-form-item>
          <!-- 登录时勾选信任此设备后，在有效期内免两步验证码 -->
          <el-form-item :label="t('settings.loginProtect.totpTrustDays')">
            <el-input-number v-model="form.totpTrustDays" :min="0" :max="365" :precision="0" :value-on-clear="0" />
            <div class="form-help">{{ t('settings.loginProtect.totpTrustDaysHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('settings.loginProtect.maxFailures')">
            <el-input-number v-model="form.maxLoginFailures" :min="0" :max="100" />
            <span class="help">{{ t('settings.loginProtect.maxFailuresHelp') }}</span>
          </el-form-item>
          <el-form-item :label="t('settings.loginProtect.lockMinutes')">
            <el-input-number v-model="form.lockMinutes" :min="0" :max="10080" />
            <span class="help">{{ t('settings.loginProtect.lockMinutesHelp') }}</span>
          </el-form-item>
          <!-- 陌生来源全局失败预算：抵御靠大量不同地址分散尝试、绕过单 IP 限流的爆破 -->
          <el-form-item :label="t('security.limit.label')">
            <el-switch v-model="globalLimitOn" />
            <el-input-number v-if="globalLimitOn" v-model="globalLimitValue" :min="1" :max="10000" class="limit-num" />
            <div class="form-help">{{ t('security.limit.help') }}</div>
          </el-form-item>
        </el-form>
      </div>
    </div>

    <div v-if="form" id="sec-thirdlogin" class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><KeyRound :size="16" />{{ t('settings.thirdLogin.title') }}</div>
        <StatusBadge :type="login.enable ? 'ok' : 'off'" :text="login.enable ? t('common.enabled') : t('settings.notEnabled')" />
      </div>
      <div class="g-card-body">
        <p class="desc">{{ t('settings.thirdLogin.desc') }}</p>
        <el-form :model="login" label-width="140px" :label-position="labelPosition">
          <el-form-item :label="t('settings.thirdLogin.enable')"><el-switch v-model="login.enable" /></el-form-item>
          <el-form-item :label="t('settings.thirdLogin.callbackBase')">
            <el-input v-model="login.callbackBase" :placeholder="t('settings.thirdLogin.callbackBasePlaceholder')" />
            <i18n-t keypath="settings.thirdLogin.callbackHelp" tag="div" class="form-help">
              <template #url>
                <span class="mono">{{ (login.callbackBase || 'https://...').replace(/\/$/, '') }}/api/login/oauth/callback</span>
              </template>
            </i18n-t>
          </el-form-item>
          <el-form-item :label="t('settings.thirdLogin.providers')"><OAuthProviders v-model="login.providers" secrets-url="/api/system/settings/secrets" /></el-form-item>
          <el-form-item :label="t('settings.thirdLogin.allowed')">
            <el-input v-model="allowedText" type="textarea" :rows="4" class="mono" :placeholder="t('settings.thirdLogin.allowedPlaceholder')" />
            <div class="form-help">{{ t('settings.thirdLogin.allowedHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('settings.thirdLogin.skipTotp')">
            <el-switch v-model="login.skipTotp" />
            <span class="help">{{ t('settings.thirdLogin.skipTotpHelp') }}</span>
          </el-form-item>
        </el-form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'
import { ElMessage, ElMessageBox, type InputInstance } from 'element-plus'
import { Copy, KeyRound, LoaderCircle, LockKeyhole, LogOut, ShieldCheck, ShieldOff, Smartphone } from 'lucide-vue-next'
import { api } from '../../api'
import { useListText, splitLines } from '../../composables/useListText'
import { copyText } from '../../composables/useClipboard'
import { loadSecurity } from '../../composables/useSecurity'
import { useFormLayout } from '../../composables/useIsMobile'
import OtpInput from '../../components/OtpInput.vue'
import PasskeyManager from '../../components/PasskeyManager.vue'
import SecurityCenter from '../../components/SecurityCenter.vue'
import PasswordStrength from '../../components/PasswordStrength.vue'
import ReadonlyUsers from '../../components/ReadonlyUsers.vue'
import OAuthProviders from '../../components/OAuthProviders.vue'
import StatusBadge from '../../components/StatusBadge.vue'
import { useSettingsStore } from './settingsStore'

const emit = defineEmits<{ go: [id: string] }>()
const { t } = useI18n()
const router = useRouter()
const { labelPosition } = useFormLayout()
const { form, login } = useSettingsStore()

// 陌生来源失败预算：0 为默认值 20，负数为关闭
const globalLimitOn = computed({
  get: () => (form.value?.loginGlobalLimit ?? 0) >= 0,
  set: (v: boolean) => {
    if (form.value) {
      form.value.loginGlobalLimit = v ? 0 : -1
    }
  },
})
const globalLimitValue = computed({
  get: () => ((form.value?.loginGlobalLimit ?? 0) > 0 ? form.value!.loginGlobalLimit : 20),
  set: (v: number) => {
    if (form.value) {
      form.value.loginGlobalLimit = v === 20 ? 0 : v
    }
  },
})

// 允许的身份：输入框保留用户原始文本（含空行、行尾换行），只把解析后的列表写回表单（见 useListText）
const allowedText = useListText(
  () => login.value.allowed,
  (v) => {
    if (form.value) {
      form.value.thirdLogin.allowed = v
    }
  },
  { split: splitLines },
)

// ---------- 账号 ----------
const account = reactive({ oldPassword: '', username: '', newPassword: '', confirm: '' })
const accountSaving = ref(false)

async function saveAccount() {
  if (account.newPassword !== account.confirm) {
    ElMessage.error(t('settings.admin.mismatch'))
    return
  }
  accountSaving.value = true
  try {
    await api.put('/api/account', { oldPassword: account.oldPassword, username: account.username, newPassword: account.newPassword })
    ElMessage.success(t('settings.admin.changed'))
    router.replace({ name: 'login' })
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    accountSaving.value = false
  }
}

// ---------- 退出所有设备 ----------
const sessionsRevoking = ref(false)

async function revokeAllSessions() {
  try {
    await ElMessageBox.confirm(t('settings.sessions.confirm'), t('settings.sessions.button'), { type: 'warning' })
  } catch {
    return
  }
  sessionsRevoking.value = true
  try {
    await api.post('/api/account/sessions/revoke')
    ElMessage.success(t('settings.sessions.done'))
    router.replace({ name: 'login' })
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    sessionsRevoking.value = false
  }
}

// ---------- 两步验证 ----------
// TOTP 密钥所在节点，自动复制失败时选中它供手动复制
const totpSecretEl = ref<HTMLElement>()
const totp = reactive({
  enabled: false,
  secret: '',
  qr: '',
  code: '',
  password: '',
  // 弹窗状态：mode 区分启用与关闭
  dialog: false,
  mode: 'enable' as 'enable' | 'disable',
  preparing: false,
  submitting: false,
})
const totpPasswordInput = ref<InputInstance>()
const totpCodeInput = ref<InstanceType<typeof OtpInput>>()

async function loadTOTP() {
  const r = await api.get<{ enabled: boolean }>('/api/account/totp')
  totp.enabled = r.enabled
}

// 生成新密钥与二维码后弹出启用弹窗
async function setupTOTP() {
  totp.preparing = true
  try {
    const r = await api.post<{ secret: string; url: string }>('/api/account/totp/setup')
    totp.secret = r.secret
    totp.qr = await QRCode.toDataURL(r.url, { width: 180, margin: 1 })
    openTOTP('enable')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    totp.preparing = false
  }
}

function openTOTP(mode: 'enable' | 'disable') {
  totp.mode = mode
  totp.code = ''
  totp.password = ''
  totp.dialog = true
}

// 弹窗关闭后清空敏感输入与未确认的密钥
function cancelTOTP() {
  Object.assign(totp, { secret: '', qr: '', code: '', password: '', submitting: false })
}

// 先填密码再输验证码；密码为空时聚焦密码框
function focusTOTP() {
  if (!totp.password) {
    totpPasswordInput.value?.focus()
  } else {
    totpCodeInput.value?.focus()
  }
}

async function submitTOTP() {
  if (totp.submitting) {
    return
  }
  if (!totp.password) {
    ElMessage.warning(t('settings.totp.passwordRequired'))
    totpPasswordInput.value?.focus()
    return
  }
  if (totp.code.length < 6) {
    totpCodeInput.value?.focus()
    return
  }
  totp.submitting = true
  const enabling = totp.mode === 'enable'
  try {
    // 启用与关闭时后端都要求同时校验密码与当前验证码
    await api.post(enabling ? '/api/account/totp/enable' : '/api/account/totp/disable', { password: totp.password, code: totp.code })
    totp.enabled = enabling
    totp.dialog = false
    loadSecurity()
    ElMessage.success(t(enabling ? 'settings.totp.enabledMsg' : 'settings.totp.disabledMsg'))
  } catch (e) {
    ElMessage.error((e as Error).message)
    // 验证失败：抖动并清空验证码，方便重新输入
    totp.code = ''
    totpCodeInput.value?.shake()
    totp.submitting = false
    await nextTick()
    totpCodeInput.value?.focus()
  } finally {
    totp.submitting = false
  }
}

onMounted(async () => {
  loadTOTP()
  try {
    const s = await api.get<{ username: string }>('/api/session')
    account.username = s.username
  } catch {
    // 未登录时 api 已跳转
  }
})
</script>

<style scoped>
.narrow {
  max-width: 460px;
}
.qr-wrap {
  display: flex;
  gap: var(--g-space-6);
  align-items: center;
  flex-wrap: wrap;
  margin-bottom: var(--g-space-5);
}
.qr {
  display: block;
  border-radius: var(--g-radius-sm);
  border: 1px solid var(--g-border);
  background: #fff;
  padding: var(--g-space-2);
}
.totp-field {
  margin-top: var(--g-space-6);
}
.totp-label {
  margin-bottom: var(--g-space-3);
  font-size: var(--g-fs-md);
  font-weight: 500;
  color: var(--el-text-color-regular);
}
.totp-status {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--g-space-2);
  min-height: 20px;
  margin-top: var(--g-space-6);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-placeholder);
}
.totp-status .spin {
  animation: totp-spin 1s linear infinite;
}
@keyframes totp-spin {
  to {
    transform: rotate(360deg);
  }
}
.secret-box {
  min-width: 0;
  flex: 1;
}
.secret {
  font-size: var(--g-fs-md);
  word-break: break-all;
  margin: var(--g-space-1) 0;
}
.limit-num {
  margin-left: var(--g-space-5);
}
</style>

<template>
  <!-- 日志设置：日志级别、内存保留行数、日志落盘与访问日志归档；原在设置页「网络与运行」，移到日志页就近修改 -->
  <el-dialog v-model="visible" :title="t('logs.settings.title')" width="640px" :fullscreen="isMobile" append-to-body>
    <el-tabs v-model="tab" class="log-settings-tabs">
      <el-tab-pane :label="t('logx.storage.settingsTab')" name="settings" />
      <el-tab-pane :label="t('logx.storage.tab')" name="storage" />
    </el-tabs>
    <!-- 存储状态：实际落盘、生效级别、每模块占用、最早与最新记录、清理策略与写盘失败 -->
    <LogStoragePanel v-if="tab === 'storage'" />
    <el-form v-else-if="form" v-loading="loading" :model="form" label-width="140px" :label-position="labelPosition">
      <!-- 日志级别：空值为默认（环境变量 GATELY_LOG_LEVEL，未设置为 info），保存后立即生效 -->
      <el-form-item :label="t('settings.runtime.logLevel')">
        <el-select v-model="form.logLevel" class="w-280" :empty-values="[null, undefined]" data-testid="log-level">
          <el-option value="" :label="t('settings.runtime.logLevelDefault')" />
          <el-option value="debug" :label="t('settings.runtime.logLevelDebug')" />
          <el-option value="info" :label="t('settings.runtime.logLevelInfo')" />
          <el-option value="warn" :label="t('settings.runtime.logLevelWarn')" />
          <el-option value="error" :label="t('settings.runtime.logLevelError')" />
        </el-select>
        <div class="form-help">{{ t('settings.runtime.logLevelHelp') }}</div>
      </el-form-item>
      <el-form-item :label="t('settings.runtime.logLines')">
        <el-input-number v-model="form.logLines" :min="100" :max="20000" :step="500" />
        <div class="form-help">{{ t('settings.runtime.logLinesHelp') }}</div>
      </el-form-item>
      <!-- 界面上用「日志落盘」开关，配置中存的是关闭标志（默认落盘） -->
      <el-form-item :label="t('settings.runtime.logPersist')">
        <el-switch v-model="form.logPersist" />
        <div class="form-help">{{ t('settings.runtime.logPersistHelp') }}</div>
      </el-form-item>
      <template v-if="form.logPersist">
        <el-form-item :label="t('settings.runtime.logFileMB')">
          <el-input-number v-model="form.logFileMB" :min="0" :max="100" />
          <div class="form-help">{{ t('settings.runtime.logFileMBHelp') }}</div>
        </el-form-item>
        <!-- 访问日志（Web 服务）按天归档压缩，单独设置保留天数与总大小；0 表示默认值 -->
        <el-form-item :label="t('settings.runtime.accessLogDays')">
          <el-input-number v-model="form.accessLogDays" :min="0" :max="3650" />
          <div class="form-help">{{ t('settings.runtime.accessLogDaysHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('settings.runtime.accessLogMB')">
          <el-input-number v-model="form.accessLogMB" :min="0" :max="102400" :step="16" />
          <div class="form-help">{{ t('settings.runtime.accessLogMBHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('settings.runtime.logDir')">
          <el-input v-model="form.logDir" class="mono" clearable :placeholder="t('settings.runtime.logDirPlaceholder')" />
          <div class="form-help">{{ t('settings.runtime.logDirHelp') }}</div>
        </el-form-item>
      </template>
      <!-- 转发到 syslog 服务器：与落盘无关，存储空间小的设备可以只转发不写文件 -->
      <el-form-item :label="t('logx.syslog.enable')">
        <el-switch v-model="form.syslog.enabled" data-testid="syslog-enabled" />
        <div class="form-help">{{ t('logx.syslog.enableHelp') }}</div>
      </el-form-item>
      <template v-if="form.syslog.enabled">
        <el-form-item :label="t('logx.syslog.server')" required>
          <div class="server-row">
            <el-input v-model="form.syslog.server" class="mono" clearable placeholder="192.168.1.10:514" data-testid="syslog-server" />
            <el-button :loading="testing" :disabled="!form.syslog.server.trim()" data-testid="syslog-test" @click="testSyslog">{{ t('logx.syslog.test') }}</el-button>
          </div>
          <div class="form-help">{{ t('logx.syslog.serverHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('logx.syslog.protocol')">
          <el-radio-group v-model="form.syslog.protocol">
            <el-radio-button value="udp">UDP</el-radio-button>
            <el-radio-button value="tcp">TCP</el-radio-button>
          </el-radio-group>
          <div class="form-help">{{ t('logx.syslog.protocolHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('logx.syslog.format')">
          <el-select v-model="form.syslog.format" class="w-280">
            <el-option value="rfc5424" :label="t('logx.syslog.format5424')" />
            <el-option value="rfc3164" :label="t('logx.syslog.format3164')" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('logx.syslog.facility')">
          <el-select v-model="form.syslog.facility" class="w-280">
            <el-option v-for="f in FACILITIES" :key="f" :value="f" :label="f" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('logx.syslog.level')">
          <el-select v-model="form.syslog.level" class="w-280" :empty-values="[null, undefined]">
            <el-option value="" :label="t('logx.syslog.levelAll')" />
            <el-option value="info" :label="t('settings.runtime.logLevelInfo')" />
            <el-option value="warn" :label="t('settings.runtime.logLevelWarn')" />
            <el-option value="error" :label="t('settings.runtime.logLevelError')" />
          </el-select>
        </el-form-item>
      </template>
    </el-form>
    <div v-else v-loading="loading" class="placeholder" />
    <template #footer>
      <el-button @click="visible = false">{{ tab === 'storage' ? t('common.close') : t('common.cancel') }}</el-button>
      <el-button v-if="tab === 'settings'" type="primary" :loading="saving" :disabled="!form" @click="save">{{ t('common.save') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { api, errorText, type SyslogConfig, type SystemSettings } from '../api'
import { useFormLayout } from '../composables/useIsMobile'
import LogStoragePanel from './LogStoragePanel.vue'
import { patchSystemSettings } from '../systemSettings'

// 设置 / 存储状态 两个页签
const tab = ref<'settings' | 'storage'>('settings')

// LogForm 为对话框里编辑的日志相关字段；logLevel 由后端设置接口返回，SystemSettings 类型里没有单独声明
interface LogForm {
  logLevel: string
  logLines: number
  logPersist: boolean
  logFileMB: number
  accessLogDays: number
  accessLogMB: number
  logDir: string
  syslog: SyslogConfig
}

// 与后端 syslogfwd 的 facilities 一致
const FACILITIES = ['local0', 'local1', 'local2', 'local3', 'local4', 'local5', 'local6', 'local7', 'daemon', 'user']

const visible = defineModel<boolean>({ default: false })
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()
const form = ref<LogForm>()
const loading = ref(false)
const saving = ref(false)
const testing = ref(false)

// load 每次打开时读取最新的全局设置
async function load() {
  loading.value = true
  try {
    const s = await api.get<SystemSettings & { logLevel?: string }>('/api/system/settings')
    form.value = {
      logLevel: s.logLevel ?? '',
      logLines: s.logLines,
      logPersist: !s.disableLogPersist,
      logFileMB: s.logFileMB,
      accessLogDays: s.accessLogDays,
      accessLogMB: s.accessLogMB,
      logDir: s.logDir ?? '',
      syslog: { ...s.syslog },
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
    visible.value = false
  } finally {
    loading.value = false
  }
}

// 每次变为可见时读取；用 watch 而非对话框的 open 事件：从全局搜索带 ?settings=1 跳来时对话框一挂载就是打开状态，不会触发 open
watch(
  visible,
  (v) => {
    if (v) {
      void load()
    }
  },
  { immediate: true },
)

// testSyslog 按表单里（可以尚未保存）的设置发送一条测试日志
async function testSyslog() {
  const cfg = form.value?.syslog
  if (!cfg) {
    return
  }
  testing.value = true
  try {
    await api.post('/api/system/settings/syslog-test', cfg)
    ElMessage.success(t(cfg.protocol === 'udp' ? 'logx.syslog.testSentUdp' : 'logx.syslog.testSent'))
  } catch (e) {
    ElMessage.error(errorText(e))
  } finally {
    testing.value = false
  }
}

async function save() {
  const f = form.value
  if (!f) {
    return
  }
  saving.value = true
  try {
    const r = await patchSystemSettings({
      logLevel: f.logLevel,
      logLines: f.logLines,
      disableLogPersist: !f.logPersist,
      logFileMB: f.logFileMB,
      accessLogDays: f.accessLogDays,
      accessLogMB: f.accessLogMB,
      logDir: f.logDir.trim(),
      syslog: f.syslog,
    })
    ElMessage.success(r.restartRequired ? t('settings.save.savedNeedRestart') : t('settings.save.saved'))
    visible.value = false
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.server-row {
  display: flex;
  gap: var(--g-space-2);
  width: 100%;
}
.placeholder {
  min-height: 160px;
}
</style>

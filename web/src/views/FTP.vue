<template>
  <div>
    <PageHeader :title="t('ftp.title')" doc="modules/tools#ftp" :desc="t('ftp.desc')" :icon="HardDrive" />

    <ListSkeleton v-if="svc.loading.value" :rows="2" />
    <LoadError v-else-if="svc.loadError.value && !settings" :error="svc.loadError.value" @retry="svc.reload" />

    <template v-if="settings">
      <FileServiceCard :title="t('ftp.service')" :status="svc.status.value" :error="saved?.enable ? svc.error.value : ''" :address="address">
        <el-form label-width="100px" :label-position="labelPosition" :disabled="readonly" class="svc-form">
          <el-form-item :label="t('common.enable')"><el-switch v-model="settings.enable" /></el-form-item>
          <el-form-item :label="t('ftp.listenIp')"><el-input v-model="settings.listenIp" :placeholder="t('ftp.listenIpPlaceholder')" class="w-260" /></el-form-item>
          <el-form-item :label="t('ftp.port')"><el-input-number v-model="settings.port" :min="1" :max="65535" /></el-form-item>
          <el-form-item :label="t('ftp.encryption')">
            <el-select v-model="settings.tlsMode" class="w-260">
              <el-option :value="0" :label="t('ftp.tlsOptional')" />
              <el-option :value="1" :label="t('ftp.tlsExplicit')" />
              <el-option :value="2" :label="t('ftp.tlsImplicit')" />
            </el-select>
            <span class="help">{{ t('ftp.tlsHelp') }}</span>
          </el-form-item>
          <DiscoveryFields
            v-model:enabled="settings.mdns"
            v-model:name="settings.mdnsName"
            :help="settings.tlsMode === 2 ? t('ftp.mdnsImplicit') : t('ftp.mdnsHelp')"
          />
          <!-- 被动模式与超时等较少改动的选项收起 -->
          <AdvancedToggle v-model="advanced" :count="advCount" />
          <template v-if="advanced">
            <el-form-item :label="t('ftp.passivePorts')">
              <el-input-number v-model="settings.passiveStart" :min="0" :max="65535" :controls="false" class="w-110" />
              <span class="range-sep">—</span>
              <el-input-number v-model="settings.passiveEnd" :min="0" :max="65535" :controls="false" class="w-110" />
              <span class="help">{{ t('ftp.passiveHelp') }}</span>
            </el-form-item>
            <el-form-item :label="t('ftp.passiveIp')">
              <el-input v-model="settings.publicHost" :placeholder="t('ftp.passiveIpPlaceholder')" class="w-260" />
            </el-form-item>
            <el-form-item :label="t('ftp.idleTimeout')"><el-input-number v-model="settings.idleTimeout" :min="1" :max="86400" /><span class="help">{{ t('ftp.seconds') }}</span></el-form-item>
            <el-form-item :label="t('ftp.disableActive')"><el-switch v-model="settings.disableActiveMode" /><span class="help">{{ t('ftp.disableActiveHelp') }}</span></el-form-item>
          </template>
        </el-form>
      </FileServiceCard>

      <FileUsers v-model="settings.users" :readonly="readonly" secrets-url="/api/ftp/settings/secrets" log-module="ftp" />
      <SharedFileUsers
        v-if="shared.loaded.value"
        v-model:enabled="settings.sharedUsers"
        :readonly="readonly"
        :users="shared.savedUsers.value"
        :local-names="settings.users.map((u) => u.name)"
        :load-error="shared.loadError.value"
      />
      <SaveBar v-if="!readonly" :dirty="svc.dirty.value" :saving="svc.saving.value" @save="svc.save" @reset="svc.reset" />
    </template>

    <LogCard url="/api/ftp/logs" clearable />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { HardDrive } from 'lucide-vue-next'
import PageHeader from '../components/PageHeader.vue'
import LogCard from '../components/LogCard.vue'
import FileUsers from '../components/FileUsers.vue'
import SharedFileUsers from '../components/SharedFileUsers.vue'
import FileServiceCard from '../components/FileServiceCard.vue'
import AdvancedToggle from '../components/AdvancedToggle.vue'
import SaveBar from '../components/SaveBar.vue'
import ListSkeleton from '../components/ListSkeleton.vue'
import LoadError from '../components/LoadError.vue'
import { useFormLayout } from '../composables/useIsMobile'
import { isReadonly as readonly } from '../nav'
import { useFileService, type BaseFileSettings } from '../composables/useFileService'
import { serviceAddress } from '../fileService'
import DiscoveryFields from '../components/DiscoveryFields.vue'

interface Settings extends BaseFileSettings {
  passiveStart: number
  passiveEnd: number
  publicHost: string
  tlsMode: number
  mdns: boolean
  mdnsName: string
  idleTimeout: number
  connectionTimeout: number
  disableActiveMode: boolean
}

const { t } = useI18n()
const { labelPosition } = useFormLayout()
const advanced = ref(false)
// 已改动的高级选项数：被动端口范围、被动模式地址、禁用主动模式；已有改动时打开页面默认展开
function countAdvanced(s?: Settings): number {
  if (!s) {
    return 0
  }
  return [s.passiveStart > 0 || s.passiveEnd > 0, !!s.publicHost, s.disableActiveMode].filter(Boolean).length
}
const svc = useFileService<Settings>('ftp', (s) => {
  if (countAdvanced(s) > 0) {
    advanced.value = true
  }
})
const { shared, settings, saved } = svc
const advCount = computed(() => countAdvanced(settings.value))
// 客户端连接地址：按已保存且已启用的设置
const address = computed(() => (saved.value?.enable ? serviceAddress('ftp', saved.value, window.location.hostname) : ''))
</script>

<style scoped>
.svc-form {
  max-width: 560px;
}
.svc-form .el-form-item:last-child {
  margin-bottom: 0;
}
.w-260 {
  width: 260px;
}
.w-110 {
  width: 110px;
}
.range-sep {
  margin: 0 var(--g-space-3);
  color: var(--el-text-color-secondary);
}

@media (max-width: 767.98px) {
  .w-260 {
    width: 100%;
  }
}
</style>

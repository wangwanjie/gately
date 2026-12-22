<template>
  <div>
    <PageHeader :title="t('webdav.title')" doc="modules/tools#webdav" :desc="t('webdav.desc')" :icon="FolderSync" />

    <ListSkeleton v-if="svc.loading.value" :rows="2" />
    <LoadError v-else-if="svc.loadError.value && !settings" :error="svc.loadError.value" @retry="svc.reload" />

    <template v-if="settings">
      <FileServiceCard :title="t('webdav.service')" :status="svc.status.value" :error="saved?.enable ? svc.error.value : ''" :address="address">
        <el-form label-width="100px" :label-position="labelPosition" :disabled="readonly" class="svc-form">
          <el-form-item :label="t('common.enable')"><el-switch v-model="settings.enable" /></el-form-item>
          <el-form-item :label="t('webdav.listenIp')"><el-input v-model="settings.listenIp" :placeholder="t('webdav.listenIpPlaceholder')" class="w-260" /></el-form-item>
          <el-form-item :label="t('webdav.port')"><el-input-number v-model="settings.port" :min="1" :max="65535" /></el-form-item>
          <el-form-item label="HTTPS">
            <el-switch v-model="settings.tls" />
            <span class="help">{{ t('webdav.tlsHelp') }}</span>
          </el-form-item>
          <DiscoveryFields v-model:enabled="settings.mdns" v-model:name="settings.mdnsName" :help="t('webdav.mdnsHelp')" />
        </el-form>
      </FileServiceCard>

      <FileUsers v-model="settings.users" :readonly="readonly" secrets-url="/api/webdav/settings/secrets" log-module="webdav" />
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

    <LogCard url="/api/webdav/logs" clearable />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { FolderSync } from 'lucide-vue-next'
import PageHeader from '../components/PageHeader.vue'
import LogCard from '../components/LogCard.vue'
import FileUsers from '../components/FileUsers.vue'
import SharedFileUsers from '../components/SharedFileUsers.vue'
import FileServiceCard from '../components/FileServiceCard.vue'
import SaveBar from '../components/SaveBar.vue'
import ListSkeleton from '../components/ListSkeleton.vue'
import LoadError from '../components/LoadError.vue'
import { useFormLayout } from '../composables/useIsMobile'
import { isReadonly as readonly } from '../nav'
import { useFileService, type BaseFileSettings } from '../composables/useFileService'
import { serviceAddress } from '../fileService'
import DiscoveryFields from '../components/DiscoveryFields.vue'

interface Settings extends BaseFileSettings {
  tls: boolean
  mdns: boolean
  mdnsName: string
}

const { t } = useI18n()
const { labelPosition } = useFormLayout()
const svc = useFileService<Settings>('webdav')
const { shared, settings, saved } = svc
// 客户端连接地址：按已保存且已启用的设置
const address = computed(() => (saved.value?.enable ? serviceAddress('webdav', saved.value, window.location.hostname) : ''))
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
@media (max-width: 767.98px) {
  .w-260 {
    width: 100%;
  }
}
</style>

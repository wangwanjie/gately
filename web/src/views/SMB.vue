<template>
  <div>
    <PageHeader :title="t('smb.title')" doc="modules/tools#smb" :desc="t('smb.desc')" :icon="FolderTree" />

    <ListSkeleton v-if="svc.loading.value" :rows="2" />
    <LoadError v-else-if="svc.loadError.value && !settings" :error="svc.loadError.value" @retry="svc.reload" />

    <template v-if="settings">
      <FileServiceCard
        :title="t('smb.service')"
        :status="svc.status.value"
        :warning="supported ? '' : t('smb.unsupported')"
        :error="saved?.enable ? svc.error.value : ''"
      >
        <el-form label-width="110px" :label-position="labelPosition" :disabled="readonly" class="svc-form">
          <el-form-item :label="t('common.enable')"><el-switch v-model="settings.enable" :disabled="!supported" /></el-form-item>
          <el-form-item :label="t('smb.listenIp')"><el-input v-model="settings.listenIp" :placeholder="t('smb.listenIpPlaceholder')" class="w-260" /></el-form-item>
          <el-form-item :label="t('smb.port')">
            <el-input-number v-model="settings.port" :min="1" :max="65535" />
            <span class="help">{{ t('smb.portHelp') }}</span>
          </el-form-item>
          <el-form-item :label="t('smb.encryption')">
            <el-switch v-model="settings.requireEncryption" />
            <span class="help">{{ t('smb.encryptionHelp') }}</span>
          </el-form-item>
          <DiscoveryFields v-model:enabled="settings.mdns" v-model:name="settings.mdnsName" :help="t('smb.mdnsHelp')" />
        </el-form>
      </FileServiceCard>

      <FileUsers
        log-module="smb"
        v-model="settings.users"
        :readonly="readonly"
        :desc="t('smb.usersDesc')"
        mount-summary-key="smb.mountSummary"
        :mount-name-placeholder="t('smb.shareName')"
        secrets-url="/api/smb/settings/secrets"
      />

      <SharedFileUsers
        v-if="shared.loaded.value"
        v-model:enabled="settings.sharedUsers"
        :readonly="readonly"
        :users="shared.savedUsers.value"
        :local-names="settings.users.map((u) => u.name)"
        :issues="smbIssues"
        :load-error="shared.loadError.value"
        case-insensitive
      />

      <div v-if="savedShares.length" class="g-card">
        <div class="g-card-head">
          <div class="g-card-title"><Link2 :size="16" />{{ t('smb.connect') }} <span class="g-card-desc">{{ t('smb.connectDesc') }}</span></div>
        </div>
        <div class="g-card-body">
          <div class="c-head"><span>{{ t('smb.user') }}</span><span>{{ t('smb.shareName') }}</span><span>Windows</span><span>macOS / Linux</span></div>
          <div v-for="(s, i) in savedShares" :key="i" class="c-row">
            <span>{{ s.user }}</span>
            <span>{{ s.name }}<el-tag v-if="s.readOnly" size="small" type="info" class="ro-tag">{{ t('fileUsers.readOnly') }}</el-tag></span>
            <code v-if="savedPort === 445" class="mono">{{ uncPath(s.name) }}</code>
            <span v-else class="help-inline">{{ t('smb.windowsPortOnly') }}</span>
            <code class="mono">{{ smbURL(s.name) }}</code>
          </div>
        </div>
      </div>
      <SaveBar v-if="!readonly" :dirty="svc.dirty.value" :saving="svc.saving.value" @save="svc.save" @reset="svc.reset" />
    </template>

    <LogCard url="/api/smb/logs" clearable />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { FolderTree, Link2 } from 'lucide-vue-next'
import PageHeader from '../components/PageHeader.vue'
import LogCard from '../components/LogCard.vue'
import FileUsers, { type FileUser } from '../components/FileUsers.vue'
import SharedFileUsers from '../components/SharedFileUsers.vue'
import FileServiceCard from '../components/FileServiceCard.vue'
import SaveBar from '../components/SaveBar.vue'
import ListSkeleton from '../components/ListSkeleton.vue'
import LoadError from '../components/LoadError.vue'
import { useFormLayout } from '../composables/useIsMobile'
import { isReadonly as readonly } from '../nav'
import { useFileService, type BaseFileSettings } from '../composables/useFileService'
import DiscoveryFields from '../components/DiscoveryFields.vue'

interface Settings extends BaseFileSettings {
  requireEncryption: boolean
  mdns: boolean
  mdnsName: string
}

interface ShareRow {
  user: string
  name: string
  readOnly: boolean
}

const { t } = useI18n()
const { labelPosition } = useFormLayout()
const svc = useFileService<Settings>('smb')
const { shared, settings, saved, supported } = svc
// smbIssues 为已保存的共享用户中无法用于 SMB 的用户
const smbIssues = computed(() => shared.service('smb')?.issues ?? [])
// 以下都按已保存的设置计算，连接地址不随表单中未保存的修改变化
const savedPort = computed(() => saved.value?.port ?? 445)
// savedShares 为已保存配置中的全部共享，用于展示连接地址：开启共享用户时加入可用于 SMB 的共享用户
// （与后端 buildAccounts 一致，排除与本地用户同名或无法用于 SMB 的共享用户）
const savedShares = computed((): ShareRow[] => {
  const s = saved.value
  if (!s?.enable) {
    return []
  }
  // 停用的用户不能登录，不列出连接地址
  const localShares = sharesOf(s.users.filter((u) => !u.disabled))
  if (!s.sharedUsers) {
    return localShares
  }
  // 停用的本地用户仍占用用户名，同名的共享用户也不能登录
  const local = new Set(s.users.map((u) => u.name.toLowerCase()))
  const bad = new Set(smbIssues.value.map((i) => i.name))
  const usable = shared.savedUsers.value.filter((u) => !u.disabled && !local.has(u.name.toLowerCase()) && !bad.has(u.name))
  return [...localShares, ...sharesOf(usable)]
})

// hostName 为连接地址中的主机（IPv6 不带方括号）：监听具体地址时用已保存的该地址，
// 否则用当前访问管理界面的主机名。不读表单中未保存的监听地址，避免显示尚未生效的地址
function hostName(): string {
  const ip = saved.value?.listenIp ?? ''
  const h = ip && ip !== '0.0.0.0' && ip !== '::' ? ip : window.location.hostname
  return h.replace(/^\[|\]$/g, '')
}

// uncPath 为 Windows 资源管理器使用的 UNC 路径。UNC 不接受 IPv6 字面量，
// 需改写为 ipv6-literal.net 形式：冒号换成连字符，区域标识前的 % 换成 s
function uncPath(share: string): string {
  let h = hostName()
  if (h.includes(':')) {
    h = `${h.replace(/:/g, '-').replace(/%/g, 's')}.ipv6-literal.net`
  }
  return `\\\\${h}\\${share}`
}

// smbURL 为 macOS 访达与 Linux 使用的 smb:// 地址，共享名中的 # ? % 等字符会被转义，不会被误解析
function smbURL(share: string): string {
  const port = savedPort.value === 445 ? '' : `:${savedPort.value}`
  const h = hostName()
  // URL 中的 IPv6 需要方括号，区域标识的 % 需要转义为 %25
  const host = h.includes(':') ? `[${h.replace(/%/g, '%25')}]` : h
  // 只转义会破坏 URL 的字符（%、#、?、空白等），中文等非 ASCII 字符保持原样便于阅读，访达与各客户端都能识别
  const path = share.replace(/[%#?&\s]/g, (c) => encodeURIComponent(c))
  return `smb://${host}${port}/${path}`
}

// sharesOf 与后端 User.Shares 一致：单目录用户的共享名为用户名，多目录用户每个目录一个共享
function sharesOf(users: FileUser[]): ShareRow[] {
  const out: ShareRow[] = []
  for (const u of users) {
    if (u.mounts?.length) {
      for (const mt of u.mounts) {
        out.push({ user: u.name, name: mt.name, readOnly: mt.readOnly })
      }
    } else {
      out.push({ user: u.name, name: u.name, readOnly: u.readOnly })
    }
  }
  return out
}

</script>

<style scoped>
.svc-form {
  max-width: 640px;
}
.svc-form .el-form-item:last-child {
  margin-bottom: 0;
}
.w-260 {
  width: 260px;
}
.c-head,
.c-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) minmax(0, 2fr) minmax(0, 2fr);
  gap: var(--g-space-4);
  align-items: center;
}
.c-head {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  padding-bottom: var(--g-space-2);
}
.c-row {
  padding: var(--g-space-3) 0;
  border-top: 1px solid var(--g-border);
  font-size: var(--g-fs-md);
}
.c-row code {
  word-break: break-all;
  user-select: all;
}
.ro-tag {
  margin-left: var(--g-space-2);
}
.help-inline {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}

@media (max-width: 767.98px) {
  .w-260 {
    width: 100%;
  }
  .c-head {
    display: none;
  }
  .c-row {
    grid-template-columns: 1fr 1fr;
  }
  .c-row code,
  .c-row .help-inline {
    grid-column: 1 / -1;
  }
}
</style>

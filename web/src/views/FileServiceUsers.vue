<template>
  <div>
    <PageHeader :title="t('sharedFileUsers.page.title')" doc="modules/tools#shared-users" :desc="t('sharedFileUsers.page.desc')" :icon="UsersRound" />

    <ListSkeleton v-if="loading" :rows="2" />
    <LoadError v-else-if="loadFailed && !shared.loaded.value" :error="loadFailed" @retry="load" />

    <el-alert v-if="shared.loadError.value" type="error" :title="t('sharedFileUsers.loadError', { error: shared.loadError.value })" :closable="false" show-icon class="block-gap" />

    <div v-if="shared.loaded.value" class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><Server :size="16" />{{ t('sharedFileUsers.services.title') }} <span class="g-card-desc">{{ t('sharedFileUsers.services.desc') }}</span></div>
      </div>
      <div class="g-card-body">
        <div v-for="s in shared.services.value" :key="s.id" class="svc-row">
          <div class="svc-main">
            <router-link :to="'/' + s.id" class="svc-name">{{ serviceTitle(s.id) }}</router-link>
            <el-tag v-if="!s.enable" size="small" type="info">{{ t('sharedFileUsers.services.disabled') }}</el-tag>
            <el-tag v-if="s.sharedUsers" size="small" type="success">{{ t('sharedFileUsers.services.on') }}</el-tag>
            <el-tag v-else size="small" type="info">{{ t('sharedFileUsers.services.off') }}</el-tag>
          </div>
          <div v-if="shadowedOf(s).length || s.issues?.length" class="tags">
            <el-tag v-if="shadowedOf(s).length" size="small" type="warning">{{ t('sharedFileUsers.shadowed', { names: shadowedOf(s).join(', ') }) }}</el-tag>
            <el-tag v-for="is in s.issues ?? []" :key="is.name" size="small" type="warning">{{ issueText(t, is) }}</el-tag>
          </div>
        </div>
        <EmptyState v-if="!shared.services.value.length" size="sm" :icon="Server" :description="t('sharedFileUsers.services.none')" />
      </div>
    </div>

    <div v-if="shared.loaded.value" class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><KeyRound :size="16" />{{ t('sharedFileUsers.selfService.title') }}</div>
        <el-switch v-model="shared.selfService.value" :disabled="readonly" />
      </div>
      <div class="g-card-body">
        <div class="notice no-gap">{{ t('sharedFileUsers.selfService.help', { path: '/__gately_auth/password' }) }}</div>
      </div>
    </div>

    <FileUsers v-if="shared.loaded.value" :readonly="readonly" v-model="shared.users.value" :title="t('sharedFileUsers.title')" :desc="t('sharedFileUsers.usersDesc')" secrets-url="/api/fileusers/secrets">
      <template #notice>
        <div class="notice">{{ t('sharedFileUsers.help') }}</div>
      </template>
    </FileUsers>
    <SaveBar v-if="shared.loaded.value && !readonly" :dirty="dirty" :saving="saving" @save="save" @reset="reset" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { KeyRound, Server, UsersRound } from 'lucide-vue-next'
import PageHeader from '../components/PageHeader.vue'
import FileUsers from '../components/FileUsers.vue'
import SaveBar from '../components/SaveBar.vue'
import EmptyState from '../components/EmptyState.vue'
import ListSkeleton from '../components/ListSkeleton.vue'
import LoadError from '../components/LoadError.vue'
import { useLeaveGuard } from '../composables/useLeaveGuard'
import { issueText, shadowedNames, useSharedFileUsers, type FileService } from '../composables/useSharedFileUsers'
import { isReadonly as readonly, navByModule } from '../nav'

// 文件共享用户页面：WebDAV、FTP、SMB 共用的用户在这里统一维护，各服务是否允许共享用户登录在各服务页面设置
const { t } = useI18n()
const shared = useSharedFileUsers()
const saving = ref(false)
const loading = ref(true)
const loadFailed = ref('')
// 列表与开关有未保存修改（shared.dirty() 序列化整个列表，会跟踪到每个字段）
const dirty = computed(() => shared.loaded.value && shared.dirty())
useLeaveGuard(() => dirty.value)

async function load() {
  try {
    await shared.load()
    loadFailed.value = ''
  } catch (e) {
    loadFailed.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

// reset 撤销未保存的修改：重新读取已保存的列表
function reset() {
  void load()
}

function serviceTitle(id: string): string {
  const nav = navByModule(id)
  return nav ? t(nav.titleKey) : id
}

// shadowedOf 按表单中正在编辑的共享用户计算，在该服务中被同名本地用户遮蔽的用户
function shadowedOf(s: FileService): string[] {
  if (!s.sharedUsers) {
    return []
  }
  return shadowedNames(shared.users.value, s.localUsers, s.caseInsensitive)
}

async function save() {
  saving.value = true
  try {
    await shared.save()
    ElMessage.success(t('common.saved'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.block-gap {
  margin-bottom: var(--g-space-6);
}
.svc-row {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-2);
  padding: var(--g-space-4) 0;
  border-top: 1px solid var(--g-border);
}
.svc-row:first-child {
  border-top: none;
  padding-top: 0;
}
.svc-row:last-of-type {
  padding-bottom: 0;
}
.svc-main {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
}
.svc-name {
  font-size: var(--g-fs-base);
  font-weight: 500;
  color: var(--g-text-primary);
  text-decoration: none;
  margin-right: var(--g-space-1);
}
.svc-name:hover {
  text-decoration: underline;
}
.tags {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
}
.tags .el-tag {
  max-width: 100%;
  height: auto;
  white-space: normal;
  line-height: 1.5;
  padding: var(--g-space-0) var(--g-space-3);
}
.notice {
  font-size: var(--g-fs-sm);
  line-height: 1.6;
  color: var(--el-text-color-secondary);
  margin-bottom: var(--g-space-4);
}
.notice.no-gap {
  margin-bottom: 0;
}
</style>

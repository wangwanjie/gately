<template>
  <div class="g-card">
    <div class="g-card-head">
      <div class="g-card-title"><Users :size="16" />{{ t('sharedFileUsers.title') }} <span class="g-card-desc">{{ t('sharedFileUsers.cardDesc') }}</span></div>
      <div class="s-actions">
        <span class="switch-label">{{ t('sharedFileUsers.enable') }}</span>
        <el-switch v-model="enabled" :disabled="readonly" :aria-label="t('sharedFileUsers.enable')" />
      </div>
    </div>
    <div class="g-card-body">
      <div class="notice">
        <div v-if="loadError" class="tags">
          <el-tag size="small" type="danger">{{ t('sharedFileUsers.loadError', { error: loadError }) }}</el-tag>
        </div>
        <div v-if="users.length" class="summary">
          <span>{{ t('sharedFileUsers.count', { count: users.length }) }}</span>
          <!-- 每个共享用户一行：用户名、状态与备注，右侧列出访问路径及只读/读写权限，不必再去共享用户页面查看 -->
          <div class="s-list">
            <div v-for="u in users" :key="u.name" class="s-row" :class="{ 'is-off': u.disabled }">
              <div class="s-user">
                <el-tag size="small" :type="tagType(u.name)">{{ u.name }}</el-tag>
                <el-tag v-if="u.disabled" size="small" type="info" effect="plain">{{ t('common.disabled') }}</el-tag>
                <span v-if="u.remark" class="s-remark" :title="u.remark">{{ u.remark }}</span>
              </div>
              <div class="s-dirs">
                <div v-for="(d, j) in dirsOf(u)" :key="j" class="s-dir">
                  <span v-if="d.name" class="s-dir-name">{{ d.name }}</span>
                  <code class="mono s-path" :title="d.path">{{ d.path }}</code>
                  <el-tag size="small" :type="d.readOnly ? 'info' : 'success'" effect="plain" class="s-perm">{{ d.readOnly ? t('fileUsers.readOnly') : t('fileUsers.readWrite') }}</el-tag>
                </div>
              </div>
            </div>
          </div>
        </div>
        <div v-else>{{ t('sharedFileUsers.none') }}</div>
        <el-tag v-if="!enabled" size="small" type="info">{{ t('sharedFileUsers.off') }}</el-tag>
        <div v-if="enabled && shadowed.length" class="tags">
          <el-tag size="small" type="warning">{{ t('sharedFileUsers.shadowed', { names: shadowed.join(', ') }) }}</el-tag>
        </div>
        <div v-if="enabled && issues?.length" class="tags">
          <el-tag v-for="is in issues" :key="is.name" size="small" type="warning">{{ issueText(is) }}</el-tag>
        </div>
      </div>
      <router-link to="/fileusers" class="manage">
        <el-button size="small" :icon="Settings2">{{ t('sharedFileUsers.manage') }}</el-button>
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Settings2, Users } from 'lucide-vue-next'
import type { FileUser } from './FileUsers.vue'
import { issueText as formatIssue, shadowedNames, type SMBIssue } from '../composables/useSharedFileUsers'

// 服务页面上的共享用户摘要：共享用户在「文件共享用户」页面统一维护，这里只显示已保存的列表并提供本服务的开关
const props = defineProps<{
  // readonly 为只读账号：开关禁用
  readonly?: boolean
  // users 为已保存的共享用户
  users: FileUser[]
  // localNames 为本服务表单中的本地用户名，同名的共享用户只按本地用户校验
  localNames: string[]
  // caseInsensitive 为 true 时按不区分大小写比较用户名（SMB）
  caseInsensitive?: boolean
  // issues 为无法用于本服务的共享用户（已保存的内容），只有 SMB 页面传入
  issues?: SMBIssue[]
  // loadError 为服务端读取到的共享用户配置未通过校验的错误
  loadError?: string
}>()
const enabled = defineModel<boolean>('enabled', { required: true })
const { t } = useI18n()

const issueText = (is: SMBIssue) => formatIssue(t, is)

const shadowed = computed(() => shadowedNames(props.users, props.localNames, props.caseInsensitive))

// dirsOf 返回共享用户的访问路径：单目录用户只有一项，多目录用户每个目录一项并带显示名称
function dirsOf(u: FileUser): { name?: string; path: string; readOnly: boolean }[] {
  if (u.mounts?.length) {
    return u.mounts.map((mt) => ({ name: mt.name, path: mt.path, readOnly: mt.readOnly }))
  }
  return [{ path: u.root, readOnly: u.readOnly }]
}

// tagType 让开关打开时被本地用户遮蔽或无法使用的共享用户显示为警告色
function tagType(name: string): 'warning' | 'info' | 'primary' {
  // 已停用的共享用户不能登录，与开关关闭时一样显示为灰色
  if (!enabled.value || props.users.some((u) => u.name === name && u.disabled)) {
    return 'info'
  }
  if (shadowed.value.includes(name) || props.issues?.some((i) => i.name === name)) {
    return 'warning'
  }
  return 'primary'
}
</script>

<style scoped>
.s-actions {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
}
.switch-label {
  font-size: var(--g-fs-md);
  color: var(--el-text-color-regular);
}
.notice {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--g-space-2);
  font-size: var(--g-fs-md);
  line-height: 1.6;
  color: var(--el-text-color-secondary);
  margin-bottom: var(--g-space-5);
}
.summary {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-2);
  align-self: stretch;
}
.s-list {
  display: flex;
  flex-direction: column;
}
.s-row {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
  gap: var(--g-space-1) var(--g-space-6);
  padding: var(--g-space-2) 0;
  border-top: 1px solid var(--g-border);
}
.s-row:first-child {
  border-top: none;
}
.s-row.is-off {
  opacity: 0.6;
}
.s-user {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2);
  min-width: 0;
}
.s-remark {
  min-width: 0;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--el-text-color-secondary);
}
.s-dirs {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-1);
  min-width: 0;
}
.s-dir {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  min-width: 0;
}
.s-dir-name {
  flex-shrink: 0;
  max-width: 40%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--el-text-color-regular);
}
.s-path {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-regular);
}
.s-perm {
  flex-shrink: 0;
}
@media (max-width: 767.98px) {
  .s-row {
    grid-template-columns: minmax(0, 1fr);
  }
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
.manage {
  text-decoration: none;
}
</style>

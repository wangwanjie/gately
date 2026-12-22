<template>
  <!-- 常用查询：收藏的查询（按账户保存在本浏览器）、保存当前查询、复制只含安全字段的查询链接 -->
  <el-dropdown trigger="click" placement="bottom-end" @command="onCommand">
    <el-button :icon="Star" :aria-label="t('logx.query.title')" :title="t('logx.query.title')" data-test="log-queries">
      <span class="label">{{ t('logx.query.title') }}</span>
    </el-button>
    <template #dropdown>
      <el-dropdown-menu class="log-query-menu">
        <el-dropdown-item v-if="!saved.length" disabled>{{ t('logx.query.none') }}</el-dropdown-item>
        <el-dropdown-item v-for="q in saved" :key="q.id" :command="`apply:${q.id}`" :data-test="`log-saved-${q.name}`">
          <span class="name">{{ q.name }}</span>
          <span class="mod">{{ moduleLabel(q.module) }}</span>
        </el-dropdown-item>
        <el-dropdown-item command="save" :icon="Plus" divided data-test="log-query-save" :disabled="!user">{{ t('logx.query.save') }}</el-dropdown-item>
        <el-dropdown-item command="link" :icon="Link2" data-test="log-query-link">{{ t('logx.query.link') }}</el-dropdown-item>
        <el-dropdown-item v-if="saved.length" command="manage" :icon="Trash2">{{ t('logx.query.manage') }}</el-dropdown-item>
      </el-dropdown-menu>
    </template>
  </el-dropdown>

  <el-dialog v-model="saveOpen" :title="t('logx.query.save')" width="460px" append-to-body :fullscreen="isMobile" data-test="log-query-save-dialog">
    <el-form label-position="top" @submit.prevent="doSave">
      <el-form-item :label="t('logx.query.name')">
        <el-input v-model="name" maxlength="40" show-word-limit data-test="log-query-name" />
      </el-form-item>
      <el-checkbox v-model="full" data-test="log-query-full">{{ t('logx.query.full') }}</el-checkbox>
      <div class="form-help">{{ t('logx.query.fullTip') }}</div>
      <div class="preview">
        <div class="preview-title">{{ t('logx.query.willSave') }}</div>
        <div>{{ t('logx.detail.module') }}：{{ moduleLabel(module) }}</div>
        <div v-for="[k, v] in previewFields" :key="k" class="mono">{{ k }} = {{ v }}</div>
      </div>
    </el-form>
    <template #footer>
      <el-button @click="saveOpen = false">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :disabled="!name.trim()" data-test="log-query-save-ok" @click="doSave">{{ t('common.save') }}</el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="linkOpen" :title="t('logx.query.link')" width="520px" append-to-body :fullscreen="isMobile" data-test="log-query-link-dialog">
    <p class="form-help">{{ t('logx.query.linkTip') }}</p>
    <el-input ref="linkRef" :model-value="link" readonly data-test="log-query-link-url" />
    <div class="preview">
      <div class="preview-title">{{ t('logx.query.included') }}</div>
      <div v-for="[k, v] in linkFields" :key="k" class="mono">{{ k }} = {{ v }}</div>
    </div>
    <template #footer>
      <el-button @click="linkOpen = false">{{ t('common.close') }}</el-button>
      <el-button type="primary" :icon="Copy" @click="copyLink">{{ t('common.copy') }}</el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="manageOpen" :title="t('logx.query.manage')" width="460px" append-to-body :fullscreen="isMobile">
    <div v-for="q in saved" :key="q.id" class="mrow">
      <span class="name">{{ q.name }}</span>
      <span class="mod">{{ moduleLabel(q.module) }}{{ q.full ? ' · ' + t('logx.query.fullShort') : '' }}</span>
      <el-button size="small" text type="danger" :icon="Trash2" :aria-label="t('common.delete')" @click="remove(q.id)" />
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { Copy, Link2, Plus, Star, Trash2 } from 'lucide-vue-next'
import type { LogFilters } from '../logFilters'
import { addSaved, applySaved, loadSaved, pickFilters, shareQuery, storeSaved, type SavedQuery } from '../logQueries'
import { sessionUser } from '../nav'
import { copyText } from '../composables/useClipboard'
import { useIsMobile } from '../composables/useIsMobile'

const props = defineProps<{ module: string; moduleLabel: (id: string) => string; filters: LogFilters | null }>()
const emit = defineEmits<{ apply: [module: string, filters: Partial<LogFilters>] }>()
const { t } = useI18n()
const isMobile = useIsMobile()

function storage() {
  try {
    return window.localStorage
  } catch {
    return undefined
  }
}
const user = computed(() => sessionUser.value)
const saved = ref<SavedQuery[]>(loadSaved(storage(), user.value))
// 换了账户（退出后另一身份登录）时重新读取，只显示该账户的常用查询
watch(user, (u) => (saved.value = loadSaved(storage(), u)))

const saveOpen = ref(false)
const name = ref('')
const full = ref(false)
const previewFields = computed(() => (props.filters ? Object.entries(pickFilters(props.filters, full.value)) : []))

const linkOpen = ref(false)
const linkRef = ref()
const linkQuery = computed(() => shareQuery(props.module, props.filters ?? applySaved({})))
const linkFields = computed(() => Object.entries(linkQuery.value))
const link = computed(() => {
  const q = new URLSearchParams(linkQuery.value).toString()
  return `${location.origin}${location.pathname}#/logs/system${q ? '?' + q : ''}`
})
const manageOpen = ref(false)

function onCommand(cmd: string | number | object) {
  const c = String(cmd)
  if (c.startsWith('apply:')) {
    const q = saved.value.find((x) => x.id === c.slice(6))
    if (q) {
      emit('apply', q.module, applySaved(q.filters))
    }
  } else if (c === 'save') {
    name.value = ''
    full.value = false
    saveOpen.value = true
  } else if (c === 'link') {
    linkOpen.value = true
  } else if (c === 'manage') {
    manageOpen.value = true
  }
}

function doSave() {
  if (!name.value.trim() || !props.filters) {
    return
  }
  const q: SavedQuery = { id: `${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}`, name: name.value.trim(), module: props.module, filters: pickFilters(props.filters, full.value), full: full.value, created: Date.now() }
  const next = addSaved(saved.value, q)
  if (!storeSaved(storage(), user.value, next)) {
    ElMessage.warning(t('logx.query.saveFailed'))
    return
  }
  saved.value = next
  saveOpen.value = false
  ElMessage.success(t('logx.query.saved'))
}

function remove(id: string) {
  const next = saved.value.filter((x) => x.id !== id)
  storeSaved(storage(), user.value, next)
  saved.value = next
  if (!next.length) {
    manageOpen.value = false
  }
}

function copyLink() {
  void copyText(link.value, { el: linkRef.value?.$el?.querySelector('input') })
}
</script>

<style scoped>
.name {
  font-weight: 500;
}
.mod {
  margin-left: var(--g-space-3);
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
.preview {
  margin-top: var(--g-space-4);
  padding: var(--g-space-3) var(--g-space-4);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  font-size: var(--g-fs-sm);
  overflow-wrap: anywhere;
}
.preview-title {
  margin-bottom: var(--g-space-1);
  color: var(--el-text-color-secondary);
}
.mrow {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  padding: var(--g-space-2) 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
}
.mrow .mod {
  flex: 1;
}
@media (max-width: 767.98px) {
  .label {
    display: none;
  }
}
</style>

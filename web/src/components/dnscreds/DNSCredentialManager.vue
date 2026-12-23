<template>
  <el-dialog
    :model-value="modelValue"
    :title="t('dnsCreds.title')"
    width="680px"
    :fullscreen="isMobile"
    append-to-body
    @update:model-value="(v: boolean) => $emit('update:modelValue', v)"
    @open="load"
  >
    <div class="tip">{{ t('dnsCreds.tip') }}</div>
    <div v-loading="loading" class="list">
      <div v-for="(c, i) in list" :key="c.key" class="row" data-test="dnscred-row">
        <div class="info">
          <div class="name">
            {{ c.name }}
            <el-tag size="small" effect="plain">{{ providerTitle(c.provider) }}</el-tag>
          </div>
          <div class="meta">
            <span v-if="c.credentials.id" class="mono">{{ c.credentials.id }}</span>
            <span v-if="c.remark">{{ c.remark }}</span>
            <span v-if="c.users?.length" :title="usersText(c)">{{ t('dnsCreds.usedBy', { count: c.users.length }) }}</span>
            <span v-else>{{ t('dnsCreds.unused') }}</span>
          </div>
        </div>
        <div class="ops">
          <el-button text :icon="ChevronUp" :disabled="i === 0" :aria-label="t('dnsCreds.moveUp')" @click="move(i, -1)" />
          <el-button text :icon="ChevronDown" :disabled="i === list.length - 1" :aria-label="t('dnsCreds.moveDown')" @click="move(i, 1)" />
          <el-button text :icon="Pencil" :aria-label="t('common.edit')" :title="t('common.edit')" @click="edit(c)" />
          <el-button text :icon="CopyPlus" :aria-label="t('common.duplicate')" :title="t('common.duplicate')" @click="edit(c, true)" />
          <el-button text type="danger" :icon="Trash2" :aria-label="t('common.delete')" :title="t('common.delete')" @click="remove(c)" />
        </div>
      </div>
      <EmptyState v-if="!loading && !list.length" :description="t('dnsCreds.empty')" size="sm" />
    </div>
    <el-button :icon="Plus" @click="edit(null)">{{ t('dnsCreds.add') }}</el-button>
    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">{{ t('common.close') }}</el-button>
    </template>
  </el-dialog>

  <!-- 新增或编辑单份凭据；放在列表对话框之外，「存为常用凭据」可以不打开列表直接新增 -->
  <el-dialog
    v-model="editorVisible"
    :title="form.key ? t('dnsCreds.titleEdit') : t('dnsCreds.titleAdd')"
    width="560px"
    :fullscreen="isMobile"
    append-to-body
    :close-on-click-modal="false"
  >
    <CopyHint :from="copyFrom" secrets />
    <el-form :model="form" label-width="170px" :label-position="labelPosition">
      <el-form-item :label="t('dnsCreds.name')" required>
        <el-input v-model="form.name" :placeholder="t('dnsCreds.namePlaceholder')" maxlength="64" />
      </el-form-item>
      <el-form-item :label="t('dnsCreds.provider')">
        <el-select v-model="form.provider" filterable class="w-260" :disabled="inUse" @change="form.credentials.extra = {}">
          <el-option v-for="p in providers" :key="p.name" :label="p.title" :value="p.name" />
        </el-select>
        <el-link v-if="currentProvider?.docUrl" :href="currentProvider.docUrl" target="_blank" rel="noopener noreferrer" type="primary" class="doc">{{ t('ddns.getCredentials') }}</el-link>
        <div v-if="inUse" class="form-help">{{ t('dnsCreds.providerLocked') }}</div>
        <div v-else-if="currentProvider && !currentProvider.supportsAcme" class="form-help">{{ t('dnsCreds.noAcme') }}</div>
      </el-form-item>
      <el-form-item v-if="currentProvider?.idLabel" :label="currentProvider.idLabel">
        <el-input v-model="form.credentials.id" />
      </el-form-item>
      <el-form-item v-if="currentProvider?.secretLabel" :label="currentProvider.secretLabel" required>
        <SecretInput v-model="form.credentials.secret" :placeholder="t('ddns.secretPlaceholder')" :reveal="secretOf(secretKey && `${DNSCREDS_API}/${secretKey}/secrets`, 'secret')" />
      </el-form-item>
      <el-form-item v-for="f in currentProvider?.extra ?? []" :key="f.key" :label="f.label" :required="f.required">
        <!-- 空字符串是有效选项（如「不修改」），不能当作未选择；未设置时按空字符串显示 -->
        <el-select
          v-if="f.options?.length"
          :model-value="extra[f.key] ?? ''" class="w-260"
          :empty-values="[null, undefined]"
          @update:model-value="(v: string) => (extra[f.key] = v)"
        >
          <el-option v-for="o in f.options" :key="o.value" :label="o.label" :value="o.value" />
        </el-select>
        <el-input v-else v-model="extra[f.key]" :type="f.multiline ? 'textarea' : 'text'" :rows="3" :placeholder="f.placeholder" />
      </el-form-item>
      <el-form-item :label="t('dnsCreds.remark')"><el-input v-model="form.remark" maxlength="200" /></el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="editorVisible = false">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="saving" data-test="dnscred-save" @click="save">{{ t('common.save') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ChevronDown, ChevronUp, CopyPlus, Pencil, Plus, Trash2 } from 'lucide-vue-next'
import { api } from '../../api'
import { useFormLayout } from '../../composables/useIsMobile'
import SecretInput from '../SecretInput.vue'
import CopyHint from '../CopyHint.vue'
import EmptyState from '../EmptyState.vue'
import { secretOf } from '../../secrets'
import { createItem, uniqueName, type CopySource } from '../../copyDraft'
import type { ProviderMeta } from '../../ddns'
import { DNSCREDS_API, emptyDNSCredential, type DNSCredential } from '../../dnscreds'

defineProps<{ modelValue: boolean }>()
// changed 在凭据列表变化后发出，供编辑表单刷新下拉选项；created 在新增凭据后发出（含「存为常用凭据」）
const emit = defineEmits<{ 'update:modelValue': [v: boolean]; changed: [list: DNSCredential[]]; created: [c: DNSCredential] }>()

const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()
const list = ref<DNSCredential[]>([])
const providers = ref<ProviderMeta[]>([])
const loading = ref(false)
const editorVisible = ref(false)
const saving = ref(false)
const form = reactive<DNSCredential>(emptyDNSCredential())
// extra 是保存时写入 credentials.extra 的独立缓冲
const extra = ref<Record<string, string>>({})
const copyFrom = ref<CopySource | null>(null)
const secretKey = computed(() => form.key || copyFrom.value?.key)
const currentProvider = computed(() => providers.value.find((p) => p.name === form.provider))
// 被引用的凭据不能更换服务商（后端同样拒绝）
const inUse = computed(() => !!form.key && !!list.value.find((c) => c.key === form.key)?.users?.length)

function providerTitle(name: string) {
  return providers.value.find((p) => p.name === name)?.title ?? name
}

function usersText(c: DNSCredential) {
  return (c.users ?? []).map((u) => `${u.module === 'ssl' ? 'SSL' : 'DDNS'}: ${u.name || u.key}`).join('\n')
}

async function loadProviders() {
  if (!providers.value.length) {
    providers.value = (await api.get<ProviderMeta[]>('/api/dnscreds/providers')) ?? []
  }
}

async function load() {
  loading.value = true
  try {
    await loadProviders()
    list.value = (await api.get<DNSCredential[] | null>(DNSCREDS_API)) ?? []
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    loading.value = false
  }
}

function fill(c: Partial<DNSCredential>) {
  const base = emptyDNSCredential(providers.value[0]?.name ?? 'alidns')
  Object.assign(form, base, JSON.parse(JSON.stringify(c)))
  form.credentials = { id: form.credentials?.id ?? '', secret: form.credentials?.secret ?? '' }
  extra.value = { ...(c.credentials?.extra ?? {}) }
}

// edit 打开编辑框：copy 为 true 时以 c 为模板新建副本，密钥沿用模板
function edit(c: DNSCredential | null, copy = false) {
  fill(c ?? {})
  copyFrom.value = null
  if (c && copy) {
    copyFrom.value = { key: c.key, name: c.name }
    form.key = ''
    form.name = uniqueName(c.name, list.value.map((x) => x.name))
  }
  editorVisible.value = true
}

// openNew 以 prefill 预填打开新增框（「存为常用凭据」），不打开列表；保存后发出 created
async function openNew(prefill: Partial<DNSCredential>) {
  try {
    await loadProviders()
    if (!list.value.length) {
      list.value = (await api.get<DNSCredential[] | null>(DNSCREDS_API)) ?? []
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
    return
  }
  fill({ ...prefill, key: '' })
  copyFrom.value = null
  editorVisible.value = true
}

async function save() {
  if (!form.name.trim()) {
    ElMessage.warning(t('dnsCreds.needName'))
    return
  }
  saving.value = true
  try {
    const { key, users: _users, ...body } = form
    body.credentials = { ...body.credentials, extra: { ...extra.value } }
    let saved: DNSCredential
    if (key) {
      saved = await api.put<DNSCredential>(`${DNSCREDS_API}/${encodeURIComponent(key)}`, body)
    } else {
      saved = await createItem<DNSCredential>(DNSCREDS_API, body, copyFrom.value)
    }
    editorVisible.value = false
    ElMessage.success(t('common.saved'))
    list.value = (await api.get<DNSCredential[] | null>(DNSCREDS_API)) ?? []
    emit('changed', list.value)
    if (!key) {
      emit('created', saved)
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function remove(c: DNSCredential) {
  try {
    await ElMessageBox.confirm(t('dnsCreds.deleteConfirm', { name: c.name }), t('common.confirmDelete'), { type: 'warning' })
  } catch {
    return
  }
  try {
    // 仍被任务或证书引用时后端拒绝并列出引用方
    await api.del(`${DNSCREDS_API}/${encodeURIComponent(c.key)}`)
    await load()
    emit('changed', list.value)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// move 上移或下移一项并立即保存顺序，失败时重新加载
async function move(i: number, d: number) {
  const j = i + d
  const next = [...list.value]
  ;[next[i], next[j]] = [next[j], next[i]]
  list.value = next
  try {
    await api.put(`${DNSCREDS_API}-order`, { keys: next.map((c) => c.key) })
    emit('changed', list.value)
  } catch (e) {
    ElMessage.error((e as Error).message)
    await load()
  }
}

defineExpose({ openNew })
</script>

<style scoped>
.tip {
  font-size: var(--g-fs-md);
  color: var(--el-text-color-secondary);
  margin-bottom: var(--g-space-5);
}
.list {
  min-height: 60px;
  margin-bottom: var(--g-space-5);
}
.row {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  padding: var(--g-space-3) 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
}
.info {
  flex: 1;
  min-width: 0;
}
.name {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  font-weight: 500;
  word-break: break-all;
}
.meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-1) var(--g-space-5);
  margin-top: var(--g-space-0);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  word-break: break-all;
}
.ops {
  display: flex;
  flex-shrink: 0;
}
.ops .el-button + .el-button {
  margin-left: 0;
}
/* 手机上操作按钮另起一行，名称与服务商占满整行，避免名称被挤成一列 */
@media (max-width: 600px) {
  .row {
    flex-wrap: wrap;
    gap: var(--g-space-1);
  }
  .info {
    flex-basis: 100%;
  }
  .name {
    flex-wrap: wrap;
  }
  .ops {
    width: 100%;
    justify-content: flex-end;
  }
}
.doc {
  margin-left: var(--g-space-3);
}
.w-260 {
  width: 260px;
  max-width: 100%;
}
.form-help {
  width: 100%;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  line-height: 1.5;
}
</style>

<template>
  <div>
    <PageHeader :title="t('instances.title')" :desc="t('instances.desc')" :icon="Star">
      <el-button :icon="RefreshCw" :loading="loading" @click="load">{{ t('common.refresh') }}</el-button>
      <el-button v-if="!isReadonly" type="primary" :icon="Plus" :disabled="list.length >= MAX_INSTANCES" @click="openEditor()">{{ t('instances.add') }}</el-button>
    </PageHeader>

    <el-alert type="info" :closable="false" show-icon class="notice" :title="t('instances.notice')" />

    <div class="g-card">
      <div class="g-card-head">
        <el-input
          ref="searchRef"
          v-model="keyword"
          clearable
          :prefix-icon="Search"
          :placeholder="t('instances.search')"
          class="search"
          @keydown.enter.prevent="openActive"
          @keydown.down.prevent="moveActive(1)"
          @keydown.up.prevent="moveActive(-1)"
        />
        <span class="g-card-desc">{{ t('instances.count', { count: list.length, max: MAX_INSTANCES }) }}</span>
      </div>
      <div v-loading="loading && list.length > 0" class="g-card-body body">
        <LoadError v-if="loadError && !list.length" :error="loadError" @retry="load" />
        <!-- 首次加载显示骨架，之后刷新沿用加载遮罩 -->
        <ListSkeleton v-else-if="loading && !list.length" grid :rows="2" />
        <EmptyState v-else-if="!list.length" :icon="Server" :title="t('instances.empty')" />
        <EmptyState v-else-if="!filtered.length" size="sm" :icon="SearchX" :title="t('instances.noMatch')" />
        <section v-for="g in groups" :key="g.name" class="group">
          <h3 v-if="groups.length > 1 || g.name" class="group-name">{{ g.name || t('instances.ungrouped') }}<span class="meta">{{ g.items.length }}</span></h3>
          <div class="card-grid">
            <div v-for="i in g.items" :key="i.key" class="inst" :class="{ active: i.key === activeKey }" @mouseenter="activeKey = i.key">
              <div class="inst-head">
                <b class="alias">{{ i.alias }}</b>
              </div>
              <div class="url mono" :title="i.url">
                <span class="muted">{{ urlParts(i.url).prefix }}</span><strong>{{ urlParts(i.url).host }}</strong><span class="muted">{{ urlParts(i.url).rest }}</span>
              </div>
              <div v-if="i.note" class="note">{{ i.note }}</div>
              <div class="actions">
                <el-button type="primary" size="small" :icon="ExternalLink" @click="openInstance(i)">{{ t('instances.open') }}</el-button>
                <el-button size="small" :icon="Copy" @click="copyUrl(i)">{{ t('instances.copyUrl') }}</el-button>
                <template v-if="!isReadonly">
                  <el-button text size="small" :icon="Pencil" @click="openEditor(i)">{{ t('common.edit') }}</el-button>
                  <el-button text size="small" :icon="ArrowUp" :disabled="saving || !canMove(i, -1)" :aria-label="t('instances.moveUp')" :title="t('instances.moveUp')" @click="move(i, -1)" />
                  <el-button text size="small" :icon="ArrowDown" :disabled="saving || !canMove(i, 1)" :aria-label="t('instances.moveDown')" :title="t('instances.moveDown')" @click="move(i, 1)" />
                  <el-popconfirm :title="t('instances.confirmDelete', { name: i.alias })" @confirm="remove(i)">
                    <template #reference>
                      <el-button text size="small" type="danger" :icon="Trash2" :disabled="saving">{{ t('common.delete') }}</el-button>
                    </template>
                  </el-popconfirm>
                </template>
              </div>
            </div>
          </div>
        </section>
        <p v-if="keyword.trim() && filtered.length" class="form-help">{{ t('instances.keyboardHelp') }}</p>
      </div>
    </div>

    <el-dialog v-model="editorVisible" :title="editing.key && exists(editing.key) ? t('instances.edit') : t('instances.add')" width="520px" :fullscreen="isMobile">
      <el-form ref="formRef" :model="editing" :rules="rules" label-width="90px" :label-position="labelPosition" @submit.prevent="saveEditor">
        <el-alert v-if="saveError" type="error" :closable="false" show-icon class="save-error" :title="saveError" />
        <el-form-item :label="t('instances.alias')" prop="alias"><el-input v-model="editing.alias" :maxlength="MAX_ALIAS" /></el-form-item>
        <el-form-item :label="t('instances.url')" prop="url">
          <el-input v-model="editing.url" placeholder="https://gately.example.com:8443" />
          <div class="form-help">{{ t('instances.urlHelp') }}</div>
        </el-form-item>
        <GroupInput v-model="editing.group" :groups="groupNames" />
        <el-form-item :label="t('instances.note')"><el-input v-model="editing.note" maxlength="200" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editorVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="saveEditor">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { ArrowDown, ArrowUp, Copy, ExternalLink, Pencil, Plus, RefreshCw, Search, SearchX, Server, Star, Trash2 } from 'lucide-vue-next'
import { api, errorText } from '../api'
import { isReadonly } from '../nav'
import PageHeader from '../components/PageHeader.vue'
import LoadError from '../components/LoadError.vue'
import EmptyState from '../components/EmptyState.vue'
import ListSkeleton from '../components/ListSkeleton.vue'
import GroupInput from '../components/GroupInput.vue'
import { copyText } from '../composables/useClipboard'
import { useFormLayout } from '../composables/useIsMobile'
import { validateForm } from '../composables/useFormValidate'
import { MAX_ALIAS, MAX_INSTANCES, groupInstances, isDuplicate, matches, moveWithinGroup, newKey, urlParts, urlProblem, type Instance } from '../instances'

const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()
const list = ref<Instance[]>([])
const loading = ref(false)
const loadError = ref('')
const saving = ref(false)
const keyword = ref('')
const activeKey = ref('')
const searchRef = ref<{ focus: () => void }>()

const filtered = computed(() => list.value.filter((i) => matches(i, keyword.value)))
const groups = computed(() => groupInstances(filtered.value))
const groupNames = computed(() => [...new Set(list.value.map((i) => i.group).filter(Boolean))])
// 显示顺序（按分组排列后的平铺列表），键盘上下键与回车按这个顺序选择
const flat = computed(() => groups.value.flatMap((g) => g.items))

// 当前高亮的条目：未选择或已被过滤掉时取第一个匹配项
const active = computed(() => flat.value.find((i) => i.key === activeKey.value) ?? flat.value[0])

function moveActive(step: number) {
  if (!flat.value.length) {
    return
  }
  const at = flat.value.findIndex((i) => i.key === active.value?.key)
  const next = (at + step + flat.value.length) % flat.value.length
  activeKey.value = flat.value[next].key
  nextTick(() => document.querySelector('.inst.active')?.scrollIntoView({ block: 'nearest' }))
}

function openActive() {
  if (active.value) {
    openInstance(active.value)
  }
}

function openInstance(i: Instance) {
  window.open(i.url, '_blank', 'noopener,noreferrer')
}

function copyUrl(i: Instance) {
  copyText(i.url)
}

async function load() {
  loading.value = true
  try {
    const res = await api.get<{ instances: Instance[] }>('/api/instances')
    list.value = (res.instances ?? []).map((i) => ({ ...i, key: i.key || newKey(), group: i.group ?? '', note: i.note ?? '' }))
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  } finally {
    loading.value = false
  }
}

// persist 整表替换保存；成功后以服务端返回的内容为准重新加载，失败时抛出由调用方提示
async function persist(next: Instance[]) {
  saving.value = true
  try {
    await api.put('/api/instances', { instances: next })
    await load()
  } finally {
    saving.value = false
  }
}

function canMove(i: Instance, dir: -1 | 1): boolean {
  return moveWithinGroup(list.value, i.key, dir) !== list.value
}

async function move(i: Instance, dir: -1 | 1) {
  try {
    await persist(moveWithinGroup(list.value, i.key, dir))
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function remove(i: Instance) {
  try {
    await persist(list.value.filter((x) => x.key !== i.key))
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// ---- 编辑 ----
const editorVisible = ref(false)
const editing = ref<Instance>({ key: '', alias: '', url: '', group: '', note: '' })
const formRef = ref<FormInstance>()
const saveError = ref('')

function exists(key: string): boolean {
  return list.value.some((i) => i.key === key)
}

function openEditor(i?: Instance) {
  editing.value = i ? { ...i } : { key: newKey(), alias: '', url: '', group: '', note: '' }
  saveError.value = ''
  editorVisible.value = true
}

function urlMessage(code: string): string {
  switch (code) {
    case 'empty':
      return t('instances.errUrlEmpty')
    case 'credentials':
      return t('instances.errUrlCredentials')
    case 'query':
      return t('instances.errUrlQuery')
    default:
      return t('instances.errUrlFormat')
  }
}

const rules = computed<FormRules>(() => ({
  alias: [{ required: true, whitespace: true, message: t('instances.errAlias'), trigger: 'blur' }],
  url: [
    {
      validator: (_r, v: string, cb: (e?: Error) => void) => {
        const code = urlProblem(v ?? '')
        if (code) {
          cb(new Error(urlMessage(code)))
        } else if (isDuplicate(list.value, v, editing.value.key)) {
          cb(new Error(t('instances.errUrlDuplicate')))
        } else {
          cb()
        }
      },
      trigger: 'blur',
    },
  ],
}))

async function saveEditor() {
  if (!(await validateForm(formRef.value))) {
    return
  }
  const item: Instance = { ...editing.value, alias: editing.value.alias.trim(), url: editing.value.url.trim(), group: editing.value.group.trim(), note: editing.value.note.trim() }
  const next = exists(item.key) ? list.value.map((i) => (i.key === item.key ? item : i)) : [...list.value, item]
  saveError.value = ''
  try {
    await persist(next)
    editorVisible.value = false
  } catch (e) {
    // 保存失败时保留表单内容，原因显示在表单顶部（后端已翻译）
    saveError.value = (e as Error).message
  }
}

onMounted(async () => {
  await load()
  nextTick(() => searchRef.value?.focus())
})
</script>

<style scoped>
.notice {
  margin-bottom: var(--g-space-5);
}
.search {
  width: 360px;
  max-width: 100%;
}
.body {
  min-height: 120px;
}
.group + .group {
  margin-top: var(--g-space-6);
}
.group-name {
  display: flex;
  align-items: baseline;
  gap: var(--g-space-3);
  margin: 0 0 var(--g-space-3);
  font-size: var(--g-fs-md);
  font-weight: 600;
  color: var(--el-text-color-regular);
}
.inst {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-2);
  min-width: 0;
  padding: var(--g-space-5) var(--g-space-5);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius);
  background: var(--el-bg-color);
}
.inst.active {
  border-color: var(--el-color-primary);
}
.alias {
  font-size: var(--g-fs-base);
  word-break: break-all;
}
.url {
  font-size: var(--g-fs-sm);
  word-break: break-all;
}
.url strong {
  font-weight: 700;
  color: var(--el-text-color-primary);
}
.note {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  word-break: break-word;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-1) var(--g-space-2);
  margin-top: auto;
  padding-top: var(--g-space-2);
}
.actions .el-button + .el-button {
  margin-left: 0;
}
.save-error {
  margin-bottom: var(--g-space-5);
}
@media (max-width: 767.98px) {
  .search {
    width: 100%;
  }
  .actions .el-button {
    min-height: 32px;
  }
}
</style>

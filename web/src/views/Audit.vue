<template>
  <div>
    <PageHeader :title="t('audit.title')" doc="guide/audit" :desc="t('audit.desc')" :icon="ClipboardList">
      <el-button :icon="RefreshCw" :loading="loading" @click="load">{{ t('common.refresh') }}</el-button>
    </PageHeader>

    <div class="g-card">
      <!-- 手机上类别、模块、用户、结果与时间收进「筛选」按钮，关键词搜索始终可见 -->
      <FilterBar class="g-card-head filters g-sticky-bar g-sticky-desktop" :active="activeCount">
        <template #always>
          <el-input v-model="keyword" clearable :placeholder="t('audit.search')" :prefix-icon="Search" class="f-kw" @keyup.enter="reload" @clear="reload" />
        </template>
        <el-select v-model="category" clearable value-on-clear="" :placeholder="t('audit.category')" class="f-cat" @change="reload">
          <el-option v-for="c in categories" :key="c" :label="catLabel(c)" :value="c" />
        </el-select>
        <el-select v-model="moduleId" clearable filterable value-on-clear="" :placeholder="t('logx.audit.module')" class="f-cat" data-test="audit-module" @change="reload">
          <el-option v-for="m in modules" :key="m.value" :label="m.label" :value="m.value" />
        </el-select>
        <el-input v-model="actor" clearable :placeholder="t('logx.audit.actor')" class="f-cat" data-test="audit-actor" @keyup.enter="reload" @clear="reload" @change="reload" />
        <el-select v-model="result" clearable value-on-clear="" :placeholder="t('logx.audit.result')" class="f-cat" data-test="audit-result" @change="reload">
          <el-option :label="t('logx.audit.ok')" value="ok" />
          <el-option :label="t('logx.audit.fail')" value="fail" />
        </el-select>
        <el-select v-model="range" class="f-cat" :aria-label="t('logx.rangeLabel')" data-test="audit-range" @change="reload">
          <el-option v-for="r in ranges" :key="r" :label="t(`components.logViewer.range.${r}`)" :value="r" />
        </el-select>
        <template #extra>
          <span class="g-card-desc">{{ t('audit.total', { count: total }) }}</span>
        </template>
      </FilterBar>
      <div class="g-card-body table-body">
        <LoadError v-if="loadError && !entries.length" :error="loadError" @retry="load" />
        <EmptyState v-else-if="!loading && !entries.length" :title="t('audit.empty')" size="md" />
        <!-- 手机：摘要卡片，首屏直接读到操作人、操作内容、结果与时间；技术详情（方法与路径）放在卡片底部 -->
        <div v-else-if="isMobile" v-loading="loading" class="cards" data-test="audit-cards">
          <div v-for="(row, i) in entries" :key="i" class="card">
            <div class="card-top">
              <span class="who">{{ row.actor || '-' }}</span>
              <StatusBadge :type="auditOk(row) ? 'running' : 'error'" :text="auditOk(row) ? t('logx.audit.ok') : t('logx.audit.fail')" />
            </div>
            <div class="what">{{ summary(row) }}</div>
            <div v-if="row.detail" class="meta">{{ row.detail }}</div>
            <div class="meta">
              <span>{{ new Date(row.time).toLocaleString() }}</span>
              <span class="mono">{{ row.ip }}</span>
            </div>
            <div class="tech mono">{{ row.method }} {{ row.path }}<span v-if="row.status"> · {{ row.status }}</span></div>
          </div>
        </div>
        <el-table v-else v-loading="loading" :data="entries" :empty-text="t('audit.empty')" data-test="audit-table">
          <el-table-column :label="t('audit.time')" width="180">
            <template #default="{ row }">{{ new Date(row.time).toLocaleString() }}</template>
          </el-table-column>
          <el-table-column :label="t('audit.actor')" min-width="150">
            <template #default="{ row }">
              <div>{{ row.actor || '-' }}</div>
              <div class="meta mono">{{ row.ip }} <IpGeo v-if="row.ip" :ip="row.ip" /></div>
              <div v-if="row.via" class="meta mono">{{ t('audit.via', { ip: row.via }) }}</div>
            </template>
          </el-table-column>
          <el-table-column :label="t('audit.action')" min-width="320">
            <template #default="{ row }">
              <div class="what">
                <el-tag size="small" effect="light" :type="tagType(row.category)">{{ catLabel(row.category) }}</el-tag>
                <span>{{ summary(row) }}</span>
              </div>
              <div v-if="row.detail" class="meta">{{ row.detail }}</div>
              <div class="meta mono tech">{{ row.method }} {{ row.path }}</div>
            </template>
          </el-table-column>
          <!-- 结果列固定在右侧：成功与失败用文字与图标表达，不只靠颜色 -->
          <el-table-column :label="t('logx.audit.result')" width="110" align="center" fixed="right">
            <template #default="{ row }">
              <StatusBadge :type="auditOk(row) ? 'running' : 'error'" :text="auditOk(row) ? t('logx.audit.ok') : t('logx.audit.fail')" :title="row.status ? String(row.status) : undefined" />
            </template>
          </el-table-column>
        </el-table>
        <div class="pager">
          <el-pagination v-model:current-page="page" :page-size="pageSize" :total="total" :layout="isMobile ? 'prev, next' : 'prev, pager, next'" hide-on-single-page @current-change="load" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ClipboardList, RefreshCw, Search } from 'lucide-vue-next'
import PageHeader from '../components/PageHeader.vue'
import LoadError from '../components/LoadError.vue'
import FilterBar from '../components/FilterBar.vue'
import IpGeo from '../components/IpGeo.vue'
import EmptyState from '../components/EmptyState.vue'
import StatusBadge from '../components/StatusBadge.vue'
import { api, errorText } from '../api'
import { auditAction, auditObject, auditOk, auditVerb } from '../auditView'
import { navGroups, moduleEnabled } from '../nav'
import { useIsMobile } from '../composables/useIsMobile'

interface AuditEntry {
  time: string
  actor: string
  ip: string
  via?: string
  category: string
  module?: string
  method?: string
  path?: string
  status?: number
  detail?: string
}

const { t } = useI18n()
// 列表最近一次加载失败的原因，空为成功；接口出错时显示错误而不是空状态
const loadError = ref('')
const categories = ['login', 'change', 'access']
const category = ref('')
const keyword = ref('')
const entries = ref<AuditEntry[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 50
const loading = ref(false)
const isMobile = useIsMobile()
// 筛选：模块、操作者、结果与时间范围
const moduleId = ref('')
const actor = ref('')
const result = ref('')
const ranges = ['all', '1h', '24h', '7d'] as const
const range = ref<(typeof ranges)[number]>('all')
const RANGE_MS: Record<string, number> = { '1h': 3600e3, '24h': 24 * 3600e3, '7d': 7 * 24 * 3600e3 }
const activeCount = computed(() => [category.value, moduleId.value, actor.value.trim(), result.value, range.value !== 'all'].filter(Boolean).length)
const modules = computed(() => [
  ...navGroups.flatMap((g) => g.items.filter((i) => i.moduleId && moduleEnabled(i.moduleId)).map((i) => ({ value: i.moduleId as string, label: t(i.titleKey) }))),
])
function moduleName(id?: string): string {
  if (!id) {
    return t('logs.system')
  }
  return modules.value.find((m) => m.value === id)?.label ?? id
}
// summary 用「动作 + 模块 + 对象」概括一条记录，例如「修改 动态域名 · tasks/k1」；登录类只写结果
function summary(e: AuditEntry): string {
  const verb = auditVerb(e)
  if (verb === 'login' || verb === 'loginFailed') {
    return t(`logx.audit.verb.${verb}`)
  }
  const obj = auditObject(e)
  const what = t(`logx.audit.verb.${verb}`, { action: auditAction(e) })
  return `${what} ${moduleName(e.module)}${obj ? ' · ' + obj : ''}`
}

// 类别文案使用静态键，便于 check-i18n 识别
function catLabel(c: string): string {
  if (c === 'login') {
    return t('audit.categories.login')
  }
  if (c === 'access') {
    return t('audit.categories.access')
  }
  return t('audit.categories.change')
}

function tagType(c: string): 'info' | 'warning' | 'success' {
  return c === 'login' ? 'info' : c === 'access' ? 'warning' : 'success'
}

async function load() {
  loading.value = true
  try {
    const qs = new URLSearchParams({ limit: String(pageSize), offset: String((page.value - 1) * pageSize) })
    if (category.value) {
      qs.set('category', category.value)
    }
    if (keyword.value.trim()) {
      qs.set('q', keyword.value.trim())
    }
    if (moduleId.value) {
      qs.set('module', moduleId.value)
    }
    if (actor.value.trim()) {
      qs.set('actor', actor.value.trim())
    }
    if (result.value) {
      qs.set('result', result.value)
    }
    if (range.value !== 'all') {
      qs.set('from', String(Date.now() - RANGE_MS[range.value]))
    }
    const res = await api.get<{ entries: AuditEntry[]; total: number }>('/api/audit?' + qs.toString())
    entries.value = res.entries
    total.value = res.total
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  } finally {
    loading.value = false
  }
}

// 过滤条件变化后回到第一页
function reload() {
  page.value = 1
  load()
}

onMounted(load)
</script>

<style scoped>
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-4);
  align-items: center;
}
.f-cat {
  width: 150px;
}
.f-kw {
  width: 260px;
  max-width: 100%;
}
.meta {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.cards {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-3);
}
.card {
  padding: var(--g-space-4);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
}
.card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-3);
}
.who {
  font-weight: 600;
}
.what {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2);
  margin: var(--g-space-1) 0;
  overflow-wrap: anywhere;
}
.card .meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.tech {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-xs);
  color: var(--el-text-color-secondary);
  overflow-wrap: anywhere;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: var(--g-space-5);
}
</style>

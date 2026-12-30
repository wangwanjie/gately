<template>
  <div>
    <PageHeader :title="t('timeline.title')" :desc="t('timeline.desc')" :icon="GanttChart">
      <el-button :icon="RefreshCw" :loading="loading" @click="load">{{ t('common.refresh') }}</el-button>
    </PageHeader>

    <div class="g-card">
      <!-- 手机上筛选项收进「筛选」按钮，关键词搜索始终可见 -->
      <FilterBar class="g-card-head filters g-sticky-bar g-sticky-desktop" :active="activeFilters">
        <template #always>
          <el-input v-model="keyword" clearable :placeholder="t('timeline.keyword')" :prefix-icon="Search" class="f-kw" @keyup.enter="applyKeyword" @clear="applyKeyword" />
        </template>
        <el-select v-model="filters.module" clearable filterable :placeholder="t('timeline.module')" class="f-module" @change="onModuleChange">
          <el-option v-for="m in moduleOptions" :key="m.id" :label="m.label" :value="m.id" />
        </el-select>
        <el-select
          v-model="filters.object"
          clearable
          filterable
          :disabled="!filters.module && !filters.object"
          :loading="objectsLoading"
          :placeholder="filters.module ? t('timeline.object') : t('timeline.objectNeedModule')"
          class="f-object"
        >
          <el-option v-for="o in objectOptions" :key="o.id" :label="o.label" :value="o.id">
            <span class="opt-name">{{ o.label }}</span>
            <el-tag v-if="o.deleted" size="small" type="info" effect="plain" class="opt-tag">{{ t('timeline.deleted') }}</el-tag>
          </el-option>
        </el-select>
        <el-select v-model="filters.range" class="f-range" :aria-label="t('timeline.range')">
          <el-option v-for="r in rangeOptions" :key="r.value" :label="r.label" :value="r.value" />
        </el-select>
        <el-date-picker
          v-if="filters.range === 'custom'"
          v-model="customRange"
          type="datetimerange"
          :start-placeholder="t('timeline.rangeStart')"
          :end-placeholder="t('timeline.rangeEnd')"
          class="f-custom"
        />
        <el-select v-model="filters.kinds" multiple collapse-tags collapse-tags-tooltip clearable :placeholder="t('timeline.kinds')" class="f-kinds">
          <el-option v-for="k in kindOptions" :key="k.value" :label="k.label" :value="k.value" />
        </el-select>
        <el-select v-model="filters.level" class="f-level" :aria-label="t('timeline.level')">
          <el-option v-for="l in levelOptions" :key="l.value" :label="l.label" :value="l.value" />
        </el-select>
        <!-- 运行日志默认只取警告及以上，信息与调试级别需要显式选择 -->
        <el-select v-if="wantsLogs(filters)" v-model="filters.logLevel" class="f-level" :aria-label="t('logx.timeline.logLevel')" data-test="timeline-log-level">
          <el-option v-for="l in LOG_LEVELS" :key="l" :label="t(`logx.timeline.logLevels.${l}`)" :value="l" />
        </el-select>
      </FilterBar>
      <div class="g-card-body">
        <div class="tz-note">
          <Clock :size="13" aria-hidden="true" />
          <span>{{ t('timeline.tzNote', { tz: zoneLabel }) }}</span>
          <span v-if="entries.length" class="count">{{ t('timeline.count', { count: entries.length }) }}</span>
        </div>
        <el-alert v-if="truncated" type="warning" :closable="false" show-icon class="trunc" :title="t('timeline.truncated', { count: entries.length })" />
        <!-- 运行日志部分的取数范围：避免把「只取了警告以上」「某模块达到上限」的空结果误认为没有问题 -->
        <div v-if="logScope" class="log-scope" data-test="timeline-log-scope">
          <ScrollText :size="13" aria-hidden="true" />
          <span>{{ logScopeText }}</span>
          <el-button v-if="logScope.minLevel === 'warn'" size="small" link type="primary" @click="filters.logLevel = 'info'">{{ t('logx.timeline.includeInfo') }}</el-button>
        </div>

        <LoadError v-if="loadError && !entries.length" :error="loadError" @retry="load" />
        <!-- 首次加载显示骨架，已有结果时刷新沿用加载遮罩 -->
        <ListSkeleton v-else-if="loading && !entries.length" :rows="4" />
        <div v-else v-loading="loading" class="body">
          <EmptyState v-if="!entries.length" :icon="GanttChart" :title="t('timeline.empty')" />
          <section v-for="g in groups" :key="g.day" class="day">
            <h3 class="day-head">{{ formatDayHeader(g.day, locale) }}</h3>
            <ol class="rail">
              <li v-for="(e, i) in g.items" :key="g.day + i" class="item" :class="'tone-' + entryTone(e)">
                <span class="time mono">{{ partsOf(e).time }}</span>
                <span class="dot" aria-hidden="true"><component :is="kindIcon(e.kind)" :size="13" /></span>
                <div class="content">
                  <div class="line">
                    <button v-if="e.object" type="button" class="obj" :title="t('timeline.onlyThis')" @click="focusObject(e)">{{ displayName(e) }}</button>
                    <span v-else-if="e.module" class="obj-plain">{{ moduleLabel(e.module) }}</span>
                    <span v-if="e.object && !filters.module" class="mod">{{ moduleLabel(e.module) }}</span>
                    <el-tag size="small" effect="light" :type="kindTag(e)" class="kind-tag">{{ headline(e) }}</el-tag>
                    <el-tag v-if="e.kind === 'uptime' && e.data?.suppressed === '1'" size="small" type="info" effect="plain">{{ t('timeline.suppressed') }}</el-tag>
                    <el-tag v-if="e.kind === 'audit' && e.data?.status" size="small" effect="plain" :type="Number(e.data.status) >= 400 ? 'danger' : 'success'">{{ e.data.status }}</el-tag>
                    <el-tooltip v-if="e.kind === 'log' && e.nameMatched" :content="t('timeline.nameMatchedTip')" placement="top">
                      <el-tag size="small" type="warning" effect="plain">{{ t('timeline.nameMatched') }}</el-tag>
                    </el-tooltip>
                  </div>
                  <div v-if="e.kind === 'change' && (e.fields?.length || e.more)" class="fields">
                    <span v-for="f in e.fields" :key="f" class="field mono">{{ f }}</span>
                    <span v-if="e.more" class="field more">{{ t('timeline.moreFields', { count: e.more }) }}</span>
                  </div>
                  <div v-if="detail(e)" class="detail" :class="{ mono: e.kind === 'log' || e.kind === 'audit' }">{{ detail(e) }}</div>
                  <!-- 按绝对时间打开原始记录：该模块在这条记录前后 2 分钟的运行日志 -->
                  <el-button v-if="hasLogs(e.module) && (e.kind === 'log' || e.kind === 'change' || e.kind === 'event')" size="small" link type="primary" class="raw-link" data-test="timeline-raw" @click="openRaw(e)">{{ t('logx.timeline.raw') }}</el-button>
                  <el-button v-if="e.kind === 'change' && !isReadonly" size="small" link type="primary" class="raw-link" data-test="timeline-version" @click="openVersion(e)">{{ t('logx.timeline.version') }}</el-button>
                  <div v-if="e.source || e.actor || e.ip || e.dropped" class="meta">
                    <span v-if="e.source">{{ t('timeline.source', { source: e.source }) }}</span>
                    <span v-if="e.actor">{{ t('timeline.actor', { actor: e.actor }) }}</span>
                    <span v-if="e.ip" class="mono">{{ e.ip }}</span>
                    <span v-if="e.dropped">{{ t('timeline.dropped', { count: e.dropped }) }}</span>
                  </div>
                </div>
              </li>
            </ol>
          </section>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Bell, ClipboardList, Clock, GanttChart, HeartPulse, Pencil, RefreshCw, ScrollText, Search } from 'lucide-vue-next'
import PageHeader from '../components/PageHeader.vue'
import FilterBar from '../components/FilterBar.vue'
import EmptyState from '../components/EmptyState.vue'
import ListSkeleton from '../components/ListSkeleton.vue'
import LoadError from '../components/LoadError.vue'
import { api, errorText } from '../api'
import { openObjectLogs } from '../objectLogs'
import { isReadonly, moduleEnabled, navByModule, navItems } from '../nav'
import {
  KINDS,
  LOG_LEVELS,
  actionKey,
  buildApiQuery,
  entryTone,
  filtersFromRoute,
  filtersToRoute,
  formatDayHeader,
  groupByDay,
  isValidZone,
  objectDisplayName,
  wantsLogs,
  zoneParts,
  type RangeKey,
  type TimelineEntry,
  type TimelineFilters,
  type TimelineLogScope,
  type TimelineObject,
  type TimelineResult,
} from '../timeline'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()

const filters = ref<TimelineFilters>(filtersFromRoute(route.query))
// 关键词输入框单独保存，回车或清空时才写入筛选条件
const keyword = ref(filters.value.q)
// 已生效的筛选条件数（关键词单独显示，不计入），手机上显示在「筛选」按钮上
const activeFilters = computed(() => {
  const f = filters.value
  return [f.module, f.object, f.range !== '24h', f.kinds.length > 0, f.level !== 'info'].filter(Boolean).length
})
const entries = ref<TimelineEntry[]>([])
const timezone = ref('')
const offset = ref('')
const truncated = ref(false)
const logScope = ref<TimelineLogScope | null>(null)
// logScopeText 运行日志的取数范围说明
const logScopeText = computed(() => {
  const sc = logScope.value
  if (!sc) {
    return ''
  }
  const level = t(`logx.timeline.logLevels.${sc.minLevel === 'error' ? 'warn' : sc.minLevel}`)
  const base = t('logx.timeline.scope', { modules: sc.modules.length, level, n: sc.perModule, found: sc.found })
  return sc.capped ? `${base}${t('logx.timeline.capped')}` : base
})

// openVersion 到配置历史查看这次变更对应的版本（按时间定位最近的版本）
function openVersion(e: TimelineEntry) {
  const name = e.module === 'system' ? 'settings' : e.module
  void router.push({ name: 'history', query: { name, at: String(Date.parse(e.time)) } })
}

// hasLogs 判断时间线记录所属的模块有没有运行日志：系统、管理后台认证事件（记在系统日志里）与有导航入口的模块；
// 共享用户、备份等不是独立日志来源
function hasLogs(module: string): boolean {
  return module === 'system' || module === 'auth' || !!navByModule(module)?.moduleId
}

// openRaw 打开这条记录所属模块在其前后 2 分钟的原始运行日志（绝对时间，时区与本页一致）
function openRaw(e: TimelineEntry) {
  const at = Date.parse(e.time)
  const mod = e.module === 'system' || e.module === 'auth' ? '' : e.module
  openObjectLogs({
    module: mod,
    title: `${moduleLabel(e.module)} · ${partsOf(e).time}`,
    scope: {},
    filters: { range: 'custom', custom: [new Date(at - 120e3), new Date(at + 120e3)] },
  })
}
const loading = ref(false)
const loadError = ref('')
const objects = ref<TimelineObject[]>([])
const objectsLoading = ref(false)
let loadSeq = 0
let objectsSeq = 0

// 自定义时间范围：日期选择器使用 Date，筛选条件保存毫秒时间戳
const customRange = computed<[Date, Date] | null>({
  get: () => (filters.value.customFrom > 0 && filters.value.customTo > 0 ? ([new Date(filters.value.customFrom), new Date(filters.value.customTo)] as [Date, Date]) : null),
  set: (v) => {
    filters.value.customFrom = v ? v[0].getTime() : 0
    filters.value.customTo = v ? v[1].getTime() : 0
  },
})

const rangeOptions = computed(() => [
  { value: '1h' as RangeKey, label: t('timeline.range1h') },
  { value: '24h' as RangeKey, label: t('timeline.range24h') },
  { value: '7d' as RangeKey, label: t('timeline.range7d') },
  { value: '30d' as RangeKey, label: t('timeline.range30d') },
  { value: 'custom' as RangeKey, label: t('timeline.rangeCustom') },
])

// 类别文案使用静态键，便于 check-i18n 识别
function kindLabel(k: string): string {
  switch (k) {
    case 'change':
      return t('timeline.kind.change')
    case 'event':
      return t('timeline.kind.event')
    case 'audit':
      return t('timeline.kind.audit')
    case 'log':
      return t('timeline.kind.log')
    default:
      return t('timeline.kind.uptime')
  }
}

const kindOptions = computed(() => KINDS.map((k) => ({ value: k as string, label: kindLabel(k) })))

const levelOptions = computed(() => [
  { value: 'info', label: t('timeline.levelInfo') },
  { value: 'warn', label: t('timeline.levelWarn') },
  { value: 'error', label: t('timeline.levelError') },
])

// moduleLabel 返回模块的界面名称；system 对应全局设置，auth 为管理后台认证事件，fileusers 为文件服务共享用户，dnscreds 为 DDNS 与证书共用的 DNS 凭据，未知模块显示原 ID
function moduleLabel(id: string): string {
  if (id === 'system') {
    return t('timeline.moduleSystem')
  }
  if (id === 'auth') {
    return t('visitors.kindAdmin')
  }
  if (id === 'fileusers') {
    return t('nav.items.fileusers.title')
  }
  if (id === 'dnscreds') {
    return t('dnsCreds.title')
  }
  const item = navByModule(id)
  return item ? t(item.titleKey) : id
}

const moduleOptions = computed(() => {
  const ids: string[] = []
  for (const i of navItems) {
    if (i.moduleId && !ids.includes(i.moduleId) && moduleEnabled(i.moduleId)) {
      ids.push(i.moduleId)
    }
  }
  ids.push('system')
  // 地址里带来的模块不在列表中时也要能显示
  if (filters.value.module && !ids.includes(filters.value.module)) {
    ids.push(filters.value.module)
  }
  return ids.map((id) => ({ id, label: moduleLabel(id) }))
})

const objectOptions = computed(() => {
  const list = objects.value.map((o) => ({ id: o.id, label: objectDisplayName(o, o.duplicate), deleted: o.deleted }))
  // 地址里带来的对象不在列表中（列表尚未加载或对象已不存在）时仍显示其 ID
  if (filters.value.object && !list.some((o) => o.id === filters.value.object)) {
    list.unshift({ id: filters.value.object, label: filters.value.object, deleted: false })
  }
  return list
})

// 同名对象：对象列表标记的，加上当前条目里同名不同 ID 的
const duplicateIds = computed(() => {
  const ids = new Set(objects.value.filter((o) => o.duplicate).map((o) => o.id))
  const byName = new Map<string, Set<string>>()
  for (const e of entries.value) {
    if (e.object) {
      const key = e.object.module + '\u0000' + e.object.name
      const set = byName.get(key) ?? new Set<string>()
      set.add(e.object.id)
      byName.set(key, set)
    }
  }
  for (const set of byName.values()) {
    if (set.size > 1) {
      set.forEach((id) => ids.add(id))
    }
  }
  return ids
})

function displayName(e: TimelineEntry): string {
  return objectDisplayName(e.object, e.object ? duplicateIds.value.has(e.object.id) : false)
}

const zoneLabel = computed(() => {
  const off = offset.value ? `UTC${offset.value}` : ''
  if (isValidZone(timezone.value)) {
    return off ? `${timezone.value} (${off})` : timezone.value
  }
  return off || timezone.value || 'UTC'
})

const groups = computed(() => groupByDay(entries.value, timezone.value, offset.value))

function partsOf(e: TimelineEntry) {
  return zoneParts(e.time, timezone.value, offset.value)
}

function kindIcon(k: string) {
  switch (k) {
    case 'change':
      return Pencil
    case 'event':
      return Bell
    case 'audit':
      return ClipboardList
    case 'uptime':
      return HeartPulse
    default:
      return ScrollText
  }
}

function kindTag(e: TimelineEntry): 'success' | 'danger' | 'warning' | 'info' | 'primary' {
  switch (entryTone(e)) {
    case 'ok':
      return 'success'
    case 'error':
      return 'danger'
    case 'warn':
      return 'warning'
    case 'change':
      return 'primary'
    default:
      return 'info'
  }
}

// headline 为条目的动作文案：变更与可用性使用本地翻译，事件、审计、日志使用后端给出的标题
function headline(e: TimelineEntry): string {
  const key = actionKey(e.kind, e.action)
  if (key) {
    return t(key)
  }
  if (e.title) {
    return e.title
  }
  return e.kind === 'log' ? kindLabel('log') : e.action || kindLabel(e.kind)
}

// detail 为标题下方的说明行
function detail(e: TimelineEntry): string {
  if (e.kind === 'change' || e.kind === 'audit') {
    return e.kind === 'audit' ? (e.message ?? '') : ''
  }
  return e.message ?? ''
}

// 点击对象名称：只看这个对象
function focusObject(e: TimelineEntry) {
  if (!e.object) {
    return
  }
  filters.value.module = e.object.module || e.module
  filters.value.object = e.object.id
}

function onModuleChange() {
  // 换模块后原对象不再适用
  filters.value.object = ''
}

function applyKeyword() {
  filters.value.q = keyword.value.trim()
}

async function loadObjects() {
  const seq = ++objectsSeq
  if (!filters.value.module) {
    objects.value = []
    return
  }
  objectsLoading.value = true
  try {
    const list = await api.get<TimelineObject[]>('/api/logs/timeline/objects?module=' + encodeURIComponent(filters.value.module))
    if (seq === objectsSeq) {
      objects.value = list ?? []
    }
  } catch {
    if (seq === objectsSeq) {
      objects.value = []
    }
  } finally {
    if (seq === objectsSeq) {
      objectsLoading.value = false
    }
  }
}

async function load() {
  const seq = ++loadSeq
  loading.value = true
  try {
    const res = await api.get<TimelineResult>('/api/logs/timeline?' + buildApiQuery(filters.value, Date.now()))
    if (seq !== loadSeq) {
      return
    }
    entries.value = res.entries ?? []
    timezone.value = res.timezone
    offset.value = res.offset
    truncated.value = !!res.truncated
    logScope.value = res.logs ?? null
    loadError.value = ''
  } catch (e) {
    if (seq === loadSeq) {
      loadError.value = errorText(e)
    }
  } finally {
    if (seq === loadSeq) {
      loading.value = false
    }
  }
}

// 筛选条件变化：同步回页面地址并重新加载；自定义范围尚未选完时不请求
let timer: number | undefined
watch(
  filters,
  (f) => {
    router.replace({ query: filtersToRoute(f) })
    window.clearTimeout(timer)
    if (f.range === 'custom' && !(f.customFrom > 0 && f.customTo > 0)) {
      return
    }
    timer = window.setTimeout(load, 150)
  },
  { deep: true },
)
watch(() => filters.value.module, loadObjects)

onMounted(() => {
  loadObjects()
  load()
})
onBeforeUnmount(() => {
  window.clearTimeout(timer)
  loadSeq++
})

// 其他页面带着新的查询参数跳转到本页时（同一路由内）重新读取筛选条件
watch(
  () => route.fullPath,
  () => {
    if (route.name !== 'timeline') {
      return
    }
    const next = filtersFromRoute(route.query)
    if (JSON.stringify(filtersToRoute(next)) !== JSON.stringify(filtersToRoute(filters.value))) {
      filters.value = next
      keyword.value = next.q
    }
  },
)
</script>

<style scoped>
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-4);
  align-items: center;
  justify-content: flex-start;
}
.f-module {
  width: 160px;
}
.f-object {
  width: 240px;
}
.f-range {
  width: 130px;
}
.f-custom {
  width: 340px;
  max-width: 100%;
}
.f-kinds {
  width: 200px;
}
.log-scope {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2);
  margin-bottom: var(--g-space-4);
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
.raw-link {
  margin-top: var(--g-space-1);
}
.f-level {
  width: 120px;
}
.f-kw {
  width: 220px;
}
.opt-tag {
  margin-left: var(--g-space-3);
}
/* 操作审计的接口地址可能很长，手机上在标签内换行，不撑宽页面 */
.kind-tag {
  max-width: 100%;
  height: auto;
  min-height: 20px;
  white-space: normal;
}
.kind-tag :deep(.el-tag__content) {
  overflow-wrap: anywhere;
  line-height: var(--g-lh-tight);
}
.tz-note {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-2);
  margin-bottom: var(--g-space-5);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.tz-note .count {
  margin-left: auto;
}
.trunc {
  margin-bottom: var(--g-space-5);
}
.body {
  min-height: 120px;
}
.day + .day {
  margin-top: var(--g-space-7);
}
.day-head {
  margin: 0 0 var(--g-space-3);
  font-size: var(--g-fs-md);
  font-weight: 600;
  color: var(--el-text-color-regular);
}
.rail {
  list-style: none;
  margin: 0;
  padding: 0;
  position: relative;
}
/* 竖线贯穿圆点 */
.rail::before {
  content: '';
  position: absolute;
  left: 93px;
  top: 6px;
  bottom: 6px;
  width: 2px;
  background: var(--g-border);
}
.item {
  --c: var(--el-color-info);
  position: relative;
  display: grid;
  grid-template-columns: 72px 28px minmax(0, 1fr);
  column-gap: var(--g-space-3);
  padding: var(--g-space-2) 0;
}
.tone-error {
  --c: var(--el-color-danger);
}
.tone-warn {
  --c: var(--el-color-warning);
}
.tone-change {
  --c: var(--el-color-primary);
}
.tone-ok {
  --c: var(--el-color-success);
}
.time {
  padding-top: var(--g-space-0);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  text-align: right;
}
.dot {
  position: relative;
  z-index: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  margin-left: var(--g-space-0);
  border-radius: 50%;
  background: var(--el-bg-color);
  border: 2px solid var(--c);
  color: var(--c);
}
.content {
  min-width: 0;
  padding-top: 1px;
}
.line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2) var(--g-space-3);
  font-size: var(--g-fs-md);
}
.obj {
  padding: 0;
  border: none;
  background: none;
  font: inherit;
  font-weight: 600;
  color: var(--el-text-color-primary);
  cursor: pointer;
  text-align: left;
  word-break: break-all;
}
.obj:hover {
  color: var(--el-color-primary);
}
.obj-plain {
  font-weight: 600;
}
.mod {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.fields {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-1) var(--g-space-2);
  margin-top: var(--g-space-1);
}
.field {
  padding: 0 var(--g-space-2);
  border-radius: var(--g-radius-xs);
  font-size: var(--g-fs-sm);
  line-height: 20px;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
}
.field.more {
  color: var(--el-text-color-secondary);
}
.detail {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-md);
  line-height: 1.5;
  color: var(--el-text-color-regular);
  word-break: break-word;
  white-space: pre-wrap;
}
.detail.mono {
  font-size: var(--g-fs-sm);
}
.meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-0) var(--g-space-5);
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
@media (max-width: 767.98px) {
  .tz-note .count {
    margin-left: 0;
  }
  /* 手机上条目单列：时间放在圆点右侧上方，竖线贴左 */
  .rail::before {
    left: 11px;
  }
  .item {
    grid-template-columns: 28px minmax(0, 1fr);
    grid-template-areas:
      'dot time'
      'dot content';
    row-gap: var(--g-space-0);
  }
  .time {
    grid-area: time;
    text-align: left;
    padding-top: 0;
  }
  .dot {
    grid-area: dot;
    margin-left: 0;
  }
  .content {
    grid-area: content;
  }
}
</style>

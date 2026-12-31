<template>
  <div class="logs-page" :class="{ mobile: isMobile }">
    <!-- 手机上不显示页面说明，日志设置收进日志区的「更多」，把首屏留给日志正文 -->
    <PageHeader :title="t('logs.title')" :desc="isMobile ? undefined : t('logs.desc')" :icon="ScrollText">
      <!-- 日志级别、保留与归档设置，仅管理员可改 -->
      <el-button v-if="!isReadonly && !isMobile" :icon="Settings2" data-test="log-settings" @click="settingsVisible = true">{{ t('logs.settings.button') }}</el-button>
    </PageHeader>
    <!-- 模块选择：桌面为最近查看的快捷切换 + 可搜索的分组选择器，手机为可搜索的分组下拉；右侧是常用查询 -->
    <div class="sources-row">
      <LogSourcePicker v-if="!multi" v-model="source" :options="sources" :recent="recent" class="picker" />
      <!-- 跨模块：在同一时间轴上合并多个模块，留空表示全部有权限的模块 -->
      <el-select
        v-else
        v-model="multiModules"
        multiple
        collapse-tags
        collapse-tags-tooltip
        filterable
        clearable
        class="picker multi-select"
        :placeholder="t('logx.multi.all')"
        :aria-label="t('logx.multi.modules')"
        data-test="log-multi-modules"
      >
        <el-option v-for="o in sources" :key="o.value" :label="o.label" :value="o.value" />
      </el-select>
      <el-button :type="multi ? 'primary' : 'default'" :plain="multi" :icon="Layers" :aria-pressed="multi" :title="t('logx.multi.toggleTip')" data-test="log-multi-toggle" @click="multi = !multi">
        <span class="btn-label">{{ t('logx.multi.toggle') }}</span>
      </el-button>
      <el-button v-if="!multi" :type="showStats ? 'primary' : 'default'" :plain="showStats" :icon="ChartColumn" :aria-pressed="showStats" :title="t('logx.stats.tip')" data-test="log-stats-toggle" @click="showStats = !showStats">
        <span class="btn-label">{{ t('logx.stats.title') }}</span>
      </el-button>
      <LogQueryMenu v-if="!multi" :module="source" :module-label="labelOf" :filters="current" @apply="applyQuery" />
    </div>
    <el-alert v-if="notice" type="info" show-icon :closable="true" :title="notice" class="notice" data-test="log-carry-notice" @close="notice = ''" />
    <LogStatsPanel v-if="showStats && !multi" :url="url" :query="statsQuery" @apply="applyStats" />
    <div class="g-card logs-card">
      <div class="g-card-body">
        <!-- 每个模块一个查看器，最近查看的几个保留在内存里：切回来时保留原来的结果、展开项与滚动位置 -->
        <LogMultiViewer v-if="multi" :key="multiModules.join(',')" :modules="multiModules" :module-label="labelOf" @module="openModule" />
        <KeepAlive v-else :max="4">
          <LogViewer :key="url" :url="url" :clearable="source !== 'system'" :apply="apply" :extra-more="extraMore" fill @filters="(f: LogFilters) => (current = f)" />
        </KeepAlive>
      </div>
    </div>
    <LogSettingsDialog v-if="!isReadonly" v-model="settingsVisible" />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ChartColumn, Layers, ScrollText, Settings2 } from 'lucide-vue-next'
import { defineAsyncComponent } from 'vue'
import PageHeader from '../components/PageHeader.vue'
import LogViewer from '../components/LogViewer.vue'
import LogSourcePicker from '../components/LogSourcePicker.vue'
import LogQueryMenu from '../components/LogQueryMenu.vue'
import { loadRecent, pushRecent, resolveLogSource } from '../logSources'
import { FIELD_KEYS } from '../logRows'
import { carryFilters, filterQuery, kindsOf, type LogApply, type LogFilters, type LogMoreItem } from '../logFilters'
import { parseShared } from '../logQueries'
import LogSettingsDialog from '../components/LogSettingsDialog.vue'
// 异常概览与跨模块查看按需加载
const LogStatsPanel = defineAsyncComponent(() => import('../components/LogStatsPanel.vue'))
const LogMultiViewer = defineAsyncComponent(() => import('../components/LogMultiViewer.vue'))
import { isReadonly, moduleEnabled, navGroups } from '../nav'
import { useIsMobile } from '../composables/useIsMobile'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const isMobile = useIsMobile()

// 来源：系统日志 + 每个已开启模块的日志，按导航分组；导航项标题以键名给出，渲染时再翻译
const sources = computed(() => [
  { label: t('logs.system'), value: 'system', group: t('logx.source.general') },
  ...navGroups.flatMap((g) =>
    g.items.filter((i) => i.moduleId && moduleEnabled(i.moduleId)).map((i) => ({ label: t(i.titleKey), value: i.moduleId as string, group: g.titleKey ? t(g.titleKey) : '' })),
  ),
])
function labelOf(id: string): string {
  return sources.value.find((o) => o.value === id)?.label ?? id
}
function storage() {
  try {
    return window.localStorage
  } catch {
    return undefined
  }
}

// 链接里的模块当前不可用（被裁剪、停用或无权限）时回到系统日志并提示
const notice = ref('')
const wanted = route.query.source
const source = ref(resolveLogSource(wanted, sources.value))
if (typeof wanted === 'string' && wanted && wanted !== source.value) {
  notice.value = t('logx.source.unavailable', { module: wanted })
}
const url = computed(() => (source.value === 'system' ? '/api/logs' : `/api/${source.value}/logs`))
const recent = ref(loadRecent(storage(), sources.value.map((o) => o.value)))
recent.value = pushRecent(storage(), recent.value, source.value)

// 查询链接带的条件（只认级别、时间范围与状态码）作为首次打开的筛选条件
const shared = parseShared(route.query as Record<string, unknown>)
const apply = shallowRef<LogApply | undefined>(shared ? { token: 1, filters: shared, all: true } : undefined)
let applyToken = 1
// 当前查看器的筛选条件（切换模块时据此带上公共条件）
const current = ref<LogFilters | null>(null)

// 切换模块：保留时间、关键词、IP、级别等公共条件，新模块不支持的条件移除并提示
// 打开查询链接或常用查询时整体套用其中的条件，这次切换模块不再带上一个模块的条件
let skipCarry = false
watch(source, (next) => {
  recent.value = pushRecent(storage(), recent.value, next)
  if (skipCarry) {
    skipCarry = false
    return
  }
  if (!current.value) {
    return
  }
  const r = carryFilters(current.value, kindsOf(next === 'system' ? '' : next))
  apply.value = { token: ++applyToken, filters: r.filters, all: false }
  notice.value = r.dropped.length ? t('logx.source.dropped', { fields: r.dropped.map((k) => fieldName(k)).join(t('logx.listSep')) }) : ''
})

function fieldName(k: string): string {
  if (k === 'source') {
    return t('logx.detail.source')
  }
  // 附加请求头等自定义字段没有界面名称，显示字段名
  return FIELD_KEYS.includes(k) ? t(`logx.field.${k}`) : k
}

// 常用查询：切到保存的模块并整体替换筛选条件
function applyQuery(module: string, filters: Partial<LogFilters>) {
  const next = resolveLogSource(module, sources.value)
  if (next !== module) {
    notice.value = t('logx.source.unavailable', { module })
  }
  skipCarry = next !== source.value
  source.value = next
  apply.value = { token: ++applyToken, filters, all: true }
}

// 来源写入地址栏，刷新或分享链接时保持选择；查询链接的条件只在首次打开时使用，切换后从地址栏移除
watch(source, (v) => {
  if (String(route.query.source ?? 'system') !== v) {
    router.replace({ query: v === 'system' ? {} : { source: v } })
  }
})
// 地址栏的来源变了（浏览器前进后退、站内链接跳到另一个模块）时跟着切换；离开本页时不处理。
// 停留在本页时打开另一个查询链接（带级别、时间范围或状态码），同样套用其中的条件
watch(
  () => route.query,
  (q) => {
    if (route.name !== 'logs') {
      return
    }
    const next = resolveLogSource(q.source, sources.value)
    const sh = parseShared(q as Record<string, unknown>)
    if (next !== source.value) {
      skipCarry = !!sh
      source.value = next
    }
    if (sh) {
      apply.value = { token: ++applyToken, filters: sh, all: true }
      router.replace({ query: next === 'system' ? {} : { source: next } })
    }
  },
)
// 首次打开的查询链接条件已经套用，从地址栏移除，刷新时不会覆盖用户之后修改的条件
if (shared) {
  router.replace({ query: source.value === 'system' ? {} : { source: source.value } })
}

// 日志设置对话框；全局搜索带 ?settings=1 跳来时直接打开，打开后移除参数，刷新不会重复弹出
const settingsVisible = ref(route.query.settings === '1' && !isReadonly.value)
if (route.query.settings !== undefined) {
  const { settings: _s, ...rest } = route.query
  router.replace({ query: rest })
}
// 异常概览：统计当前模块符合当前条件的最近日志，点击来源、级别或高频错误回填筛选
const showStats = ref(false)
const statsQuery = computed(() => (current.value ? filterQuery(current.value, { kinds: kindsOf(source.value === 'system' ? '' : source.value), hide: { banned: false, admin: true } }) : ''))
function applyStats(f: Partial<LogFilters>) {
  if (!current.value) {
    return
  }
  apply.value = { token: ++applyToken, filters: { ...current.value, ...f }, all: true }
}

// 跨模块查看：选中的模块（空表示全部有权限的模块）
const multi = ref(false)
const multiModules = ref<string[]>([])
// 开启跨模块会卸载单模块查看器，关闭时重新挂载的查看器按 apply 初始化筛选：
// 开启时把 apply 换成当前条件，回来时还是离开前的条件，不会套回早先的查询链接或切换模块时带的条件
watch(multi, (on) => {
  if (on && current.value) {
    apply.value = { token: ++applyToken, filters: { ...current.value }, all: true }
  }
})
// openModule 点击跨模块结果里的模块标签：回到单模块查看该模块的完整记录
function openModule(id: string) {
  multi.value = false
  source.value = resolveLogSource(id, sources.value)
}

// 手机上日志设置放进日志区的「更多」
const extraMore = computed<LogMoreItem[]>(() => (isMobile.value && !isReadonly.value ? [{ key: 'settings', label: t('logs.settings.button'), icon: Settings2, run: () => (settingsVisible.value = true) }] : []))
</script>

<style scoped>
/* 页面恰好占满一屏，日志在日志区内部滚动。原先按桌面端写死日志区高度，
   移动端筛选栏折成多行后页面多出一截可滚动，滚到底时来源标签半截压在顶栏下面。
   顶部的默认密码、版本更新提醒占用的高度（--g-banners-h，由 Layout 写入）也要扣除。 */
.logs-page {
  display: flex;
  flex-direction: column;
  height: calc(100dvh - var(--g-header-h) - var(--g-content-py) - var(--g-banners-h, 0px));
  min-height: 420px;
}
.logs-card {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.logs-card > .g-card-body {
  flex: 1 1 auto;
  min-height: 0;
}
.sources-row {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  max-width: 100%;
  margin-bottom: var(--g-space-5);
}
.picker {
  flex: 1 1 auto;
  min-width: 0;
}
.multi-select {
  max-width: 520px;
}
.notice {
  flex-shrink: 0;
  margin-bottom: var(--g-space-4);
}
@media (max-width: 767.98px) {
  .g-card-body {
    padding: var(--g-space-3);
  }
  .sources-row {
    margin-bottom: var(--g-space-3);
  }
  /* 手机：页头只留标题，紧凑排列 */
  .mobile :deep(.page-head) {
    margin-bottom: var(--g-space-3);
  }
  .mobile :deep(.page-head-icon) {
    display: none;
  }
  .btn-label {
    display: none;
  }
}
</style>

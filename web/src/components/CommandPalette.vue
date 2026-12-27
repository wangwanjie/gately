<template>
  <!-- 全局搜索（命令面板）：Ctrl/⌘+K、侧边栏搜索框或手机顶栏图标打开；上下键选择，回车跳转 -->
  <el-dialog
    v-model="visible"
    class="cmd-palette"
    :fullscreen="isMobile"
    :show-close="false"
    :width="isMobile ? undefined : 'min(640px, calc(100vw - 32px))'"
    top="12vh"
    append-to-body
    :aria-label="t('palette.ariaLabel')"
    @open-auto-focus="focusInput"
    @opened="onOpened"
    @closed="onClosed"
  >
    <div class="cp-input-row">
      <Search :size="18" class="cp-icon" aria-hidden="true" />
      <input
        ref="inputEl"
        v-model="query"
        class="cp-input"
        type="text"
        role="combobox"
        aria-autocomplete="list"
        :aria-expanded="rows.length > 0"
        aria-controls="cp-list"
        :aria-activedescendant="active >= 0 ? `cp-opt-${active}` : undefined"
        :aria-label="t('palette.ariaLabel')"
        :placeholder="t('palette.placeholder')"
        autocomplete="off"
        spellcheck="false"
        @keydown="onKeydown"
      />
      <button v-if="isMobile" class="cp-close" type="button" @click="visible = false">{{ t('common.cancel') }}</button>
      <kbd v-else class="cp-kbd">Esc</kbd>
    </div>
    <div class="cp-tools">
      <button
        class="cp-mask-btn"
        type="button"
        :aria-pressed="maskOn"
        :title="t('ux3d.hideSensitiveHelp')"
        @mousedown.prevent
        @click="toggleMask"
      >
        <component :is="maskOn ? EyeOff : Eye" :size="14" aria-hidden="true" />
        <span>{{ t('ux3d.hideSensitive') }}</span>
      </button>
    </div>
    <div ref="listEl" class="cp-list">
      <ul id="cp-list" role="listbox" :aria-label="t('palette.ariaLabel')">
        <template v-for="(r, i) in rows" :key="r.key">
          <li v-if="i === 0 || rows[i - 1].group !== r.group" class="cp-kind" role="presentation">
            <span>{{ groupLabel(r) }}</span>
            <button v-if="r.group === 'recent'" class="cp-clear" type="button" @mousedown.prevent @click.stop="clearRecentList">{{ t('ux3d.clearRecent') }}</button>
          </li>
          <li
            :id="`cp-opt-${i}`"
            role="option"
            class="cp-item"
            :class="{ active: i === active }"
            :aria-selected="i === active"
            :data-kind="r.entry.kind"
            @mousemove="active = i"
            @click="go(r.entry)"
          >
            <component :is="iconOf(r.entry)" :size="16" class="cp-item-icon" aria-hidden="true" />
            <span class="cp-item-title" :title="r.entry.title">
              <template v-for="(p, pi) in highlightParts(r.entry.title, query)" :key="pi"><b v-if="p.hit" class="cp-hit">{{ p.text }}</b><template v-else>{{ p.text }}</template></template>
              <span v-if="dupIndex.get(r.key)" class="cp-dup">#{{ dupIndex.get(r.key) }}</span>
            </span>
            <span v-if="r.group === 'fav' || r.group === 'recent'" class="cp-badge">{{ kindLabel(r.entry.kind) }}</span>
            <span v-if="r.sub || r.reason" class="cp-item-sub" :title="r.sub">
              <template v-for="(p, pi) in highlightParts(r.sub, query)" :key="pi"><b v-if="p.hit" class="cp-hit">{{ p.text }}</b><template v-else>{{ p.text }}</template></template>
              <span v-if="r.reason" class="cp-reason">{{ r.sub ? ' · ' : '' }}{{ t('ux3d.matched', { text: r.reason }) }}</span>
            </span>
            <button
              class="cp-star"
              :class="{ on: isFav(r.entry.id) }"
              type="button"
              :tabindex="i === active ? 0 : -1"
              :aria-pressed="isFav(r.entry.id)"
              :aria-label="t(isFav(r.entry.id) ? 'ux3d.favRemove' : 'ux3d.favAdd', { title: r.entry.title })"
              @mousedown.prevent
              @click.stop="toggleFav(r.entry)"
            >
              <Star :size="16" aria-hidden="true" />
            </button>
          </li>
        </template>
      </ul>
      <div v-if="!rows.length" class="cp-empty">{{ loading ? t('palette.loading') : t('palette.empty') }}</div>
      <div v-else-if="loading" class="cp-loading">{{ t('palette.loading') }}</div>
    </div>
    <div v-if="!isMobile" class="cp-foot">
      <span><kbd>↑</kbd><kbd>↓</kbd>{{ t('palette.hintSelect') }}</span>
      <span><kbd>Enter</kbd>{{ t('palette.hintOpen') }}</span>
      <span><kbd>{{ isMac ? '⌘' : 'Ctrl' }}</kbd><kbd>D</kbd>{{ t('ux3d.favHint') }}</span>
      <span><kbd>Esc</kbd>{{ t('palette.hintClose') }}</span>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, type Component } from 'vue'
import { useRoute, useRouter, type RouteLocationNormalized } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowLeftRight, Eye, EyeOff, Globe, Search, Server, ShieldCheck, Settings, SlidersHorizontal, Star } from 'lucide-vue-next'
import { api } from '../api'
import { useIsMobile } from '../composables/useIsMobile'
import { isReadonly, itemEnabled, moduleEnabled, navByPath, navGroups, pathEnabled, type NavItem } from '../nav'
import { certEntries, ddnsEntries, forwardEntries, moveIndex, search, siteEntries, type EntryKind, type PaletteEntry } from '../palette'
import { bumpPageKey } from '../composables/usePalette'
import { confirmDiscardChanges } from '../composables/useLeaveGuard'
import { disambiguate, displaySub, highlightParts, matchedKeyword } from '../paletteView'
import {
  clearRecent,
  loadFavorites,
  loadMask,
  loadRecent,
  pushRecent,
  resolveFavorites,
  resolveRecent,
  saveFavorites,
  saveMask,
  saveRecent,
  toRecent,
  toggleFavorite,
  type KV,
  type RecentItem,
} from '../paletteStore'
import { featureTarget, pageKeywords, settingsFeatures, settingsTabs, type SettingsTab } from '../paletteFeatures'

const visible = defineModel<boolean>({ default: false })

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const isMobile = useIsMobile()
const query = ref('')
const active = ref(0)
const inputEl = ref<HTMLInputElement>()
const listEl = ref<HTMLElement>()

// ---------- 页面条目：侧边栏入口、汇总页标签、隐藏页面与设置页标签 ----------

// 设置页的标签与名称键名（只有管理员能进入设置页）
const settingsTabKeys: Record<SettingsTab, string> = {
  account: 'settings.tabs.account',
  access: 'settings.tabs.access',
  runtime: 'settings.tabs.runtime',
  modules: 'settings.tabs.modules',
  backup: 'settings.tabs.backup',
  api: 'settings.tabs.api',
}

// pageItemEntry 生成一个页面条目：副文字为所在分组，汇总页标签再加上汇总页名称
function pageItemEntry(groupKey: string, item: NavItem): PaletteEntry {
  const hub = item.hub && item.hub !== item.path ? navByPath(item.hub) : undefined
  const sub = [groupKey ? t(groupKey) : '', hub ? t(hub.titleKey) : ''].filter(Boolean).join(' · ')
  // 关键词带上路由路径（输入英文路径如 audit、webdav 也能找到）与该页功能的同义词（如搜「内网穿透」找到 frp）
  const keywords = `${item.path.replace(/[/-]/g, ' ')} ${pageKeywords[item.path] ?? ''}`.trim()
  return { id: 'page:' + item.path, kind: 'page', title: t(item.titleKey), sub, path: item.path, keywords }
}

const pageEntries = computed<PaletteEntry[]>(() => {
  const out: PaletteEntry[] = []
  for (const g of navGroups) {
    for (const item of g.items) {
      // 汇总页入口本身没有内容，搜索直接落到各标签
      if (item.hubRoot || !itemEnabled(item)) {
        continue
      }
      out.push(pageItemEntry(g.titleKey, item))
      if (item.path === '/settings') {
        for (const tab of settingsTabs) {
          out.push({ id: 'page:/settings?tab=' + tab, kind: 'page', title: t(settingsTabKeys[tab]), sub: t('nav.items.settings.title'), path: '/settings', query: { tab }, keywords: 'settings ' + tab })
        }
      }
    }
  }
  return out
})

// 全局设置的功能项：都是管理员设置，只有能进入设置页的管理员才有；定时备份依赖备份模块
const featureEntries = computed<PaletteEntry[]>(() => {
  const settings = navByPath('/settings')
  if (!settings || !itemEnabled(settings)) {
    return []
  }
  return settingsFeatures
    .filter((f) => f.anchor !== 'sec-backupschedule' || moduleEnabled('backup'))
    .map((f) => {
      const target = featureTarget(f)
      return {
        id: 'feature:' + f.anchor,
        kind: 'feature' as const,
        title: t(f.titleKey),
        // 副文字写明所在位置：设置 › 标签页，或其他页面的名称
        sub: f.path ? featureLocation(f.path) : `${t('nav.items.settings.title')} › ${t(settingsTabKeys[f.tab ?? 'account'])}`,
        path: target.path,
        query: target.query,
        keywords: f.keywords,
      }
    })
})

// featureLocation 为不在设置页的功能项所在页面：汇总页里的标签写成「汇总页 › 标签」
function featureLocation(path: string): string {
  const item = navByPath(path)
  if (!item) {
    return ''
  }
  const hub = item.hub && item.hub !== item.path ? navByPath(item.hub) : undefined
  return hub ? `${t(hub.titleKey)} › ${t(item.titleKey)}` : t(item.titleKey)
}

// ---------- 配置数据条目：打开面板时按需读取各模块的列表接口，缓存一分钟 ----------

interface Source {
  kind: EntryKind
  module: string
  url: string
  build: (data: any) => PaletteEntry[]
}

const sources: Source[] = [
  { kind: 'site', module: 'webservice', url: '/api/webservice/listeners', build: siteEntries },
  { kind: 'forward', module: 'portforward', url: '/api/portforward/rules', build: forwardEntries },
  { kind: 'ddns', module: 'ddns', url: '/api/ddns/tasks', build: ddnsEntries },
  { kind: 'cert', module: 'ssl', url: '/api/ssl/certs', build: certEntries },
]

const CACHE_MS = 60_000
const dataEntries = ref<PaletteEntry[]>([])
const loading = ref(false)
const dataLoaded = ref(false)
let loadedAt = 0
// 记录读取时的身份，换成只读账号或开关模块后重新读取
let loadedFor = ''

async function loadData() {
  const who = `${isReadonly.value}|${sources.map((s) => moduleEnabled(s.module)).join(',')}`
  if (loading.value || (Date.now() - loadedAt < CACHE_MS && loadedFor === who)) {
    return
  }
  loading.value = true
  // 只读取已开启模块的列表；读取失败（如没有权限）的类别直接略过，不打扰用户
  const results = await Promise.all(
    sources
      .filter((s) => moduleEnabled(s.module) && pathEnabled(pathOf(s.kind)))
      .map(async (s) => {
        try {
          return s.build(await api.get(s.url))
        } catch {
          return []
        }
      }),
  )
  dataEntries.value = results.flat()
  loadedAt = Date.now()
  dataLoaded.value = true
  loadedFor = who
  loading.value = false
}

// pathOf 返回各类数据所在的页面，用于判断当前身份能否进入
function pathOf(kind: EntryKind): string {
  return { page: '/overview', feature: '/settings', site: '/web', forward: '/portforward', ddns: '/ddns', cert: '/ssl' }[kind]
}

// ---------- 收藏、最近访问与隐私开关（按用户名分开保存） ----------

// 存储不可用（隐私模式等）时退化为空实现，只在本次会话生效
function safeStorage(): KV {
  try {
    return window.localStorage
  } catch {
    return { getItem: () => null, setItem: () => undefined, removeItem: () => undefined }
  }
}
const store = safeStorage()
const isMac = /Mac|iPhone|iPad/.test(navigator.platform || '')
// null 表示登录用户尚未取到：此时不记录；取不到用户名时用空串（共享键）
const user = ref<string | null>(null)
const favIds = ref<string[]>([])
const recents = ref<RecentItem[]>([])
const maskOn = ref(loadMask(store))
const favSet = computed(() => new Set(favIds.value))

function isFav(id: string): boolean {
  return favSet.value.has(id)
}

function toggleFav(e: PaletteEntry) {
  favIds.value = toggleFavorite(favIds.value, e.id)
  saveFavorites(store, user.value ?? '', favIds.value)
}

function toggleMask() {
  maskOn.value = !maskOn.value
  saveMask(store, maskOn.value)
}

function remember(e: Pick<PaletteEntry, 'id' | 'kind' | 'title' | 'sub' | 'path' | 'query'>) {
  if (user.value === null) {
    return
  }
  recents.value = pushRecent(recents.value, toRecent(e))
  saveRecent(store, user.value, recents.value)
}

function clearRecentList() {
  recents.value = []
  clearRecent(store, user.value ?? '')
}

// recordRoute 记录路由访问过的页面（只记侧边栏里的页面，设置页按标签分别记）
function recordRoute(to: RouteLocationNormalized) {
  const item = navByPath(to.path)
  if (!item || item.hubRoot) {
    return
  }
  const tab = typeof to.query.tab === 'string' && (settingsTabs as readonly string[]).includes(to.query.tab) ? (to.query.tab as SettingsTab) : ''
  if (to.path === '/settings' && tab) {
    remember({ id: 'page:/settings?tab=' + tab, kind: 'page', title: t(settingsTabKeys[tab]), sub: '', path: '/settings', query: { tab } })
    return
  }
  remember({ id: 'page:' + to.path, kind: 'page', title: t(item.titleKey), sub: '', path: to.path })
}

async function initUser() {
  let name = ''
  try {
    name = (await api.get<{ username?: string }>('/api/session')).username ?? ''
  } catch {
    // 取不到用户名时用共享键
  }
  user.value = name
  favIds.value = loadFavorites(store, name)
  recents.value = loadRecent(store, name)
  recordRoute(route)
}

// 退出登录或会话失效跳到登录页时清掉本用户的最近访问，不在共用浏览器里残留
const offAfterEach = router.afterEach((to) => {
  if (to.name === 'login') {
    if (user.value !== null) {
      clearRecent(store, user.value)
    }
    user.value = null
    recents.value = []
    favIds.value = []
    return
  }
  recordRoute(to)
})
onMounted(() => void initUser())
onBeforeUnmount(offAfterEach)

// ---------- 结果行 ----------

type RowGroup = EntryKind | 'fav' | 'recent'
interface Row {
  key: string
  group: RowGroup
  entry: PaletteEntry
  // 显示用副文字（已按隐私开关掩码）
  sub: string
  // 只靠隐藏关键词命中时的原因
  reason: string
}

const ownerLabel = (k: 'listener' | 'task') => t(k === 'listener' ? 'ux3d.ownerListener' : 'ux3d.ownerTask')
const allEntries = computed(() => [...pageEntries.value, ...featureEntries.value, ...dataEntries.value])
const dataReady = computed(() => dataLoaded.value && !loading.value)

// 空查询时先列收藏与最近访问，再列页面；有查询时按原逻辑搜索，收藏同分靠前
const rows = computed<Row[]>(() => {
  const q = query.value.trim()
  const make = (group: RowGroup, e: PaletteEntry): Row => {
    const sub = displaySub(e, ownerLabel, maskOn.value)
    return { key: `${group}:${e.id}`, group, entry: e, sub, reason: q ? matchedKeyword(e, q, sub) : '' }
  }
  if (q) {
    return search(allEntries.value, q, 8, favSet.value).map((e) => make(e.kind, e))
  }
  const out: Row[] = []
  resolveFavorites(favIds.value, allEntries.value).forEach((e) => out.push(make('fav', e)))
  resolveRecent(recents.value, allEntries.value, dataReady.value).forEach((e) => out.push(make('recent', e)))
  search(pageEntries.value, '', 50).forEach((e) => out.push(make(e.kind, e)))
  return out
})

// 标题与副文字都相同的同名对象加序号，避免看起来一模一样
const dupIndex = computed(() => {
  const m = new Map<string, number>()
  const groups = new Map<string, Row[]>()
  for (const r of rows.value) {
    groups.set(r.group, [...(groups.get(r.group) ?? []), r])
  }
  for (const list of groups.values()) {
    for (const [key, n] of disambiguate(list.map((r) => ({ id: r.key, kind: r.entry.kind, title: r.entry.title, sub: r.sub })))) {
      m.set(key, n)
    }
  }
  return m
})

function groupLabel(r: Row): string {
  if (r.group === 'fav') {
    return t('ux3d.favorites')
  }
  if (r.group === 'recent') {
    return t('ux3d.recent')
  }
  return kindLabel(r.group)
}

// 改了查询词时回到第一条；配置数据读取完成后列表变短时把选中项收回范围内
watch(query, () => {
  active.value = 0
})
watch(
  () => rows.value.length,
  (len) => {
    if (active.value >= len || active.value < 0) {
      active.value = len ? 0 : -1
    }
  },
)

const kindKeys: Record<EntryKind, string> = {
  page: 'palette.kinds.page',
  feature: 'palette.kinds.feature',
  site: 'palette.kinds.site',
  forward: 'palette.kinds.forward',
  ddns: 'palette.kinds.ddns',
  cert: 'palette.kinds.cert',
}

function kindLabel(kind: EntryKind): string {
  return t(kindKeys[kind])
}

const kindIcons: Record<EntryKind, Component> = { page: Settings, feature: SlidersHorizontal, site: Server, forward: ArrowLeftRight, ddns: Globe, cert: ShieldCheck }

// iconOf 页面条目用页面自己的图标，数据条目用所在模块的图标
function iconOf(e: PaletteEntry): Component {
  if (e.kind === 'page') {
    return navByPath(e.path)?.icon ?? kindIcons.page
  }
  return kindIcons[e.kind]
}

// ---------- 交互 ----------

function onKeydown(ev: KeyboardEvent) {
  // 输入法组字过程中的方向键与回车交给输入法
  if (ev.isComposing) {
    return
  }
  if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') {
    ev.preventDefault()
    active.value = moveIndex(active.value, ev.key === 'ArrowDown' ? 1 : -1, rows.value.length)
    nextTick(scrollActive)
  } else if (ev.key === 'Enter') {
    ev.preventDefault()
    const r = rows.value[active.value]
    if (r) {
      go(r.entry)
    }
  } else if ((ev.ctrlKey || ev.metaKey) && !ev.altKey && !ev.shiftKey && ev.key.toLowerCase() === 'd') {
    // Ctrl/⌘+D 收藏或取消收藏当前选中的条目（输入框保持焦点）
    ev.preventDefault()
    const r = rows.value[active.value]
    if (r) {
      toggleFav(r.entry)
    }
  }
}

// scrollActive 让键盘选中的条目保持在可视范围内
function scrollActive() {
  listEl.value?.querySelector('.cp-item.active')?.scrollIntoView({ block: 'nearest' })
}

async function go(e: PaletteEntry) {
  visible.value = false
  remember(e)
  const sameQuery = JSON.stringify(e.query ?? {}) === JSON.stringify(route.query)
  if (route.path === e.path && e.query && !sameQuery) {
    // 重新挂载不经过路由离开守卫，有未保存的修改（如设置页）时先询问，取消则留在原处
    if (!(await confirmDiscardChanges())) {
      return
    }
    // 已在目标页时页面不会重新挂载，部分页面只在挂载时读取参数（如 Web 服务页打开站点编辑框），这里让它重新挂载一次
    bumpPageKey()
  }
  await router.push({ path: e.path, query: e.query })
}

// focusInput 打开时把焦点放到输入框：对话框的焦点陷阱会在下一个微任务里把焦点移到对话框容器，这里排在它之后执行
function focusInput() {
  setTimeout(() => inputEl.value?.focus(), 0)
  void loadData()
}

// 关闭动画尚未结束就再次打开时对话框不会重新触发自动聚焦，这里按打开状态再补一次
watch(visible, (v) => {
  if (v) {
    focusInput()
  }
})

// 打开动画结束后再确认一次焦点（用户可能在动画期间点了别处）
function onOpened() {
  if (document.activeElement !== inputEl.value) {
    inputEl.value?.focus()
  }
}

function onClosed() {
  query.value = ''
}
</script>

<style scoped>
.cp-input-row {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  padding: 0 var(--g-space-5);
  height: 52px;
  border-bottom: 1px solid var(--g-border);
}
.cp-icon {
  color: var(--el-text-color-secondary);
  flex-shrink: 0;
}
.cp-input {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: none;
  outline: none;
  background: transparent;
  color: var(--el-text-color-primary);
  /* 16px 以上 iOS 聚焦时不会自动放大页面 */
  font-size: var(--g-fs-lg);
}
.cp-input::placeholder {
  color: var(--el-text-color-placeholder);
}
.cp-close {
  border: none;
  background: transparent;
  color: var(--g-text-primary);
  font-size: var(--g-fs-base);
  padding: var(--g-space-3) 0 var(--g-space-3) var(--g-space-3);
  cursor: pointer;
}
kbd {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  height: 20px;
  padding: 0 var(--g-space-1);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-xs);
  font-family: inherit;
  font-size: var(--g-fs-xs);
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-light);
}
.cp-list {
  max-height: min(420px, 60vh);
  overflow-y: auto;
  padding: var(--g-space-2);
}
.cp-list ul {
  list-style: none;
  margin: 0;
  padding: 0;
}
.cp-tools {
  display: flex;
  justify-content: flex-end;
  padding: var(--g-space-1) var(--g-space-4) 0;
}
.cp-mask-btn,
.cp-clear {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
  border: none;
  background: transparent;
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
  line-height: 1;
  padding: var(--g-space-2) var(--g-space-1);
  cursor: pointer;
  border-radius: var(--g-radius-xs);
}
.cp-mask-btn[aria-pressed='true'] {
  color: var(--g-accent-text, var(--el-color-primary));
  font-weight: 600;
}
.cp-mask-btn:hover,
.cp-clear:hover {
  color: var(--g-text-primary);
}
.cp-mask-btn:focus-visible,
.cp-clear:focus-visible,
.cp-star:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 1px;
}
.cp-kind {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--g-space-4) var(--g-space-4) var(--g-space-1);
  font-size: var(--g-fs-sm);
  font-weight: 600;
  color: var(--el-text-color-secondary);
}
.cp-item {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  min-height: 40px;
  padding: var(--g-space-2) var(--g-space-4);
  border-radius: var(--g-radius-sm);
  cursor: pointer;
  color: var(--el-text-color-regular);
}
.cp-item.active {
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
}
.cp-item-icon {
  flex-shrink: 0;
}
.cp-item-title {
  flex: 0 1 auto;
  font-size: var(--g-fs-base);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
}
.cp-item-sub {
  margin-left: auto;
  padding-left: var(--g-space-5);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
  flex-shrink: 1;
  max-width: 55%;
  text-align: right;
}
.cp-hit {
  font-weight: 700;
  color: var(--g-text-primary);
}
.cp-dup,
.cp-reason {
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
.cp-dup {
  margin-left: var(--g-space-1);
}
.cp-badge {
  flex-shrink: 0;
  margin-left: var(--g-space-1);
  padding: 1px var(--g-space-2);
  border-radius: var(--g-radius-xs);
  font-size: var(--g-fs-xs);
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-light);
}
.cp-star {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  margin-left: auto;
  margin-right: calc(-1 * var(--g-space-1));
  border: none;
  border-radius: var(--g-radius-xs);
  background: transparent;
  color: var(--el-text-color-placeholder);
  cursor: pointer;
  opacity: 0.55;
}
.cp-item-sub + .cp-star {
  margin-left: 0;
}
.cp-item:hover .cp-star,
.cp-item.active .cp-star,
.cp-star.on,
.cp-star:focus-visible {
  opacity: 1;
}
.cp-star.on {
  color: var(--el-color-warning);
}
.cp-star.on :deep(svg) {
  fill: currentColor;
}
.cp-star:hover {
  background: var(--el-fill-color);
}
.cp-empty,
.cp-loading {
  padding: var(--g-space-6) var(--g-space-4);
  text-align: center;
  font-size: var(--g-fs-md);
  color: var(--el-text-color-secondary);
}
.cp-loading {
  padding: var(--g-space-3) var(--g-space-4);
}
.cp-foot {
  display: flex;
  gap: var(--g-space-6);
  padding: var(--g-space-3) var(--g-space-5);
  border-top: 1px solid var(--g-border);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.cp-foot span {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
}
@media (max-width: 767.98px) {
  .cp-list {
    max-height: none;
  }
  .cp-item-sub {
    max-width: 40%;
  }
  .cp-item {
    min-height: 48px;
  }
  /* 手机上类别靠图标与分组标题辨认，省出宽度给标题 */
  .cp-badge {
    display: none;
  }
  .cp-star {
    width: 40px;
    height: 40px;
    opacity: 1;
  }
  .cp-mask-btn,
  .cp-clear {
    padding: var(--g-space-4) var(--g-space-2);
  }
}
</style>

<style>
/* 命令面板去掉对话框自带的标题区与内边距，输入框贴边 */
.el-dialog.cmd-palette {
  padding: 0;
  overflow: hidden;
}
.el-dialog.cmd-palette > .el-dialog__header {
  display: none;
}
.el-dialog.cmd-palette > .el-dialog__body {
  padding: 0;
  /* 由内部的结果列表自己滚动，不需要给弹窗内容区留滚动条位置 */
  margin-right: 0;
  scrollbar-gutter: auto;
}
.el-dialog.cmd-palette.is-fullscreen > .el-dialog__body {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.el-dialog.cmd-palette.is-fullscreen .cp-list {
  flex: 1;
  min-height: 0;
}
</style>

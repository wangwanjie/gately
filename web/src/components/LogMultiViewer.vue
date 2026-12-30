<template>
  <!-- 跨模块查看：同一时间轴合并多个模块的运行日志，每条显示所属模块；由后端逐模块鉴权、限制并发与扫描范围，
       分页按（时间、模块、模块内序号）稳定排序，实时追踪保存各模块独立游标；部分模块失败时标明缺失来源 -->
  <div class="log-viewer multi fill" data-test="log-multi">
    <div class="toolbar">
      <el-select v-if="!isMobile" v-model="filters.level" size="small" class="f-level" :aria-label="t('logx.levelLabel')">
        <el-option :label="t('components.logViewer.levelAll')" value="all" />
        <el-option :label="t('components.logViewer.levelInfo')" value="info" />
        <el-option :label="t('components.logViewer.levelWarn')" value="warn" />
        <el-option :label="t('components.logViewer.levelError')" value="error" />
      </el-select>
      <el-input v-model="filters.q" size="small" class="f-q" clearable :prefix-icon="Search" :placeholder="t('components.logViewer.keyword')" :aria-label="t('components.logViewer.keyword')" data-test="log-multi-keyword" />
      <el-input v-if="!isMobile" v-model="filters.ip" size="small" class="f-ip" clearable :placeholder="t('components.logViewer.ip')" :aria-label="t('logx.field.ip')" />
      <el-select v-model="filters.range" size="small" class="f-range" :aria-label="t('logx.rangeLabel')">
        <el-option v-for="r in ranges" :key="r" :label="t(`components.logViewer.range.${r}`)" :value="r" />
      </el-select>
      <el-tag v-if="filters.rid" closable size="small" @close="filters.rid = ''">{{ t('logx.object.ridChip', { rid: filters.rid }) }}</el-tag>
      <span class="actions">
        <!-- 跨模块导出：各模块合并后按时间排序，多一列模块 -->
        <el-dropdown trigger="click" @command="exportAll">
          <el-button size="small" text :icon="Download" :title="t('logx.multi.exportTip')" data-test="log-multi-export">{{ t('logx.export.download') }}</el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="txt">TXT</el-dropdown-item>
              <el-dropdown-item command="csv">CSV</el-dropdown-item>
              <el-dropdown-item command="jsonl">JSON Lines</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <button type="button" :class="['live', status]" :aria-pressed="paused" :title="paused ? t('logx.live.resumeTip') : t('logx.live.pauseTip')" @click="togglePause">
          <component :is="paused ? Play : Pause" :size="13" aria-hidden="true" />
          <span class="live-text">{{ statusText }}</span>
        </button>
      </span>
    </div>
    <el-alert v-if="missingText" type="warning" :closable="false" show-icon :title="missingText" class="tip" data-test="log-multi-missing" />
    <div v-if="failing" class="bar failing" role="status">
      <span>{{ t('logx.live.failed', { time: lastOkText, error: lastError }) }}</span>
      <el-button size="small" link type="primary" @click="poll">{{ t('common.retry') }}</el-button>
    </div>
    <div class="box-wrap">
      <div ref="box" class="box mono" @scroll.passive="onScroll">
        <div ref="inner">
          <div v-if="next" class="more">
            <el-button size="small" text :loading="loadingMore" data-test="log-multi-earlier" @click="loadEarlier">{{ t('components.logViewer.loadEarlier') }}</el-button>
          </div>
          <LogLines
            v-if="rows.length"
            :items="items"
            :density="view.density === 'raw' || view.density === 'requests' ? 'compact' : view.density"
            :wrap="true"
            :mobile="isMobile"
            :module-label="moduleLabel"
            @field="applyField"
            @open="openDetail"
            @copy="(r: Row) => copyText(entryLine(r, { module: moduleLabel(r.module ?? '') }))"
            @copy-group="(rs: Row[], whole: boolean) => copyText(groupText(rs, whole))"
          />
          <div v-else class="empty" data-test="log-multi-empty">
            {{ loaded ? (error || t('components.logViewer.noMatch')) : t('logx.empty.loading') }}
            <!-- 首屏加载失败后轮询不会再跑，给出重试入口重新加载 -->
            <el-button v-if="loaded && error" size="small" link type="primary" data-test="log-multi-retry" @click="reload">{{ t('common.retry') }}</el-button>
          </div>
        </div>
      </div>
    </div>
    <LogDetail :entry="detail" :mobile="isMobile" :module-label="detail ? moduleLabel(detail.module ?? '') : ''" :url="detailUrl" @close="detail = null" />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Download, Pause, Play, Search } from 'lucide-vue-next'
import LogLines from './LogLines.vue'
import LogDetail from './LogDetail.vue'
import { api, errorText, type LogEntry } from '../api'
import { usePolling } from '../composables/usePolling'
import { useIsMobile } from '../composables/useIsMobile'
import { copyText } from '../composables/useClipboard'
import { useSnugScroll } from '../composables/useSnugScroll'
import { RANGES, emptyFilters, filterQuery, type LogFilters } from '../logFilters'
import { advanceHeads, cursorParam, trimHead, withDisplaySeq, type DisplayMulti, type MultiResponse } from '../logMulti'
import { displayItems, formatTime, toRow, termsRegExp, highlightTerms, type Row } from '../logRows'
import { entryLine, groupText } from '../logCopy'
import { atBottom, loadView } from '../logView'

// modules 为要合并的模块 ID（空数组表示全部有权限的模块）；moduleLabel 把模块 ID 显示为名称；initial 为初始条件（如关联 ID）
const props = defineProps<{ modules: string[]; moduleLabel: (id: string) => string; initial?: Partial<LogFilters> }>()
const { t, locale } = useI18n()
const isMobile = useIsMobile()
const ranges = RANGES.filter((r) => r !== 'custom')

const PAGE = 200
const MAX = 2000
const filters = reactive<LogFilters>({ ...emptyFilters(), ...(props.initial ?? {}) })
const view = reactive(loadView(storage(), isMobile.value))
const rows = shallowRef<(Row & DisplayMulti)[]>([])
const next = ref('')
const heads = ref<Record<string, number>>({})
const missing = ref<MultiResponse['missing']>([])
const loaded = ref(false)
const loadingMore = ref(false)
const error = ref('')
const failing = ref(false)
const lastError = ref('')
const lastOk = ref(0)
const paused = ref(false)
const box = ref<HTMLElement>()
const inner = ref<HTMLElement>()
useSnugScroll(box, inner)
const away = ref(false)
const detail = shallowRef<(LogEntry & { module?: string }) | null>(null)
let seen = new Set<string>()
let top = 0
let bottom = 1
let gen = 0

function storage() {
  try {
    return window.localStorage
  } catch {
    return undefined
  }
}

const items = computed(() => displayItems(rows.value, { merge: view.merge, days: true }))
const status = computed(() => (failing.value ? 'error' : paused.value ? 'paused' : away.value ? 'browsing' : 'live'))
const statusText = computed(() => t(`logx.live.${status.value === 'error' ? 'error' : status.value}`))
const lastOkText = computed(() => (lastOk.value ? formatTime(new Date(lastOk.value).toISOString()) : '-'))
const detailUrl = computed(() => (detail.value?.module ? (detail.value.module === 'system' ? '/api/logs' : `/api/${detail.value.module}/logs`) : ''))
const missingText = computed(() => {
  const list = missing.value ?? []
  if (!list.length) {
    return ''
  }
  return t('logx.multi.missing', { list: list.map((m) => `${props.moduleLabel(m.module)}（${t(`logx.multi.reason.${m.reason}`)}）`).join(t('logx.listSep')) })
})

function query(): string {
  const mods = props.modules.length ? `&modules=${encodeURIComponent(props.modules.join(','))}` : ''
  return mods + filterQuery(filters, { kinds: {} })
}

function toRows(list: MultiResponse['entries'], dir: 1 | -1): (Row & DisplayMulti)[] {
  const start = dir === 1 ? bottom : top
  const r = withDisplaySeq(list, seen, start, dir)
  if (dir === 1) {
    bottom = r.end
  } else {
    top = r.end
  }
  const re = termsRegExp(highlightTerms(filters.q))
  return r.rows.map((e) => ({ ...toRow(e, re, { ms: view.ms }), module: e.module, origSeq: e.origSeq })) as (Row & DisplayMulti)[]
}

async function reload() {
  const my = ++gen
  loaded.value = false
  error.value = ''
  seen = new Set()
  top = 0
  bottom = 1
  rows.value = []
  next.value = ''
  try {
    const res = await api.get<MultiResponse>(`/api/logs/multi?limit=${PAGE}${query()}`)
    if (my !== gen) {
      return
    }
    rows.value = toRows(res.entries, 1)
    heads.value = advanceHeads({}, res.entries, res.heads)
    next.value = res.next ?? ''
    missing.value = res.missing ?? []
    markOk()
    await nextTick()
    scrollEnd()
  } catch (e) {
    if (my === gen) {
      error.value = errorText(e)
    }
  } finally {
    if (my === gen) {
      loaded.value = true
    }
  }
}

// poll 按各模块游标增量拉取新日志
async function poll() {
  if (!loaded.value || paused.value || error.value) {
    return
  }
  const my = gen
  try {
    const res = await api.get<MultiResponse>(`/api/logs/multi?since=${encodeURIComponent(cursorParam(heads.value))}${query()}`)
    if (my !== gen) {
      return
    }
    heads.value = advanceHeads(heads.value, res.entries, res.heads)
    missing.value = res.missing ?? []
    markOk()
    if (res.entries.length) {
      const fresh = toRows(res.entries, 1)
      const r = trimHead(rows.value.concat(fresh), MAX, seen)
      rows.value = r.rows
      // 裁过头部后原来的翻页游标早于被裁掉的那段，继续用它会跳过这段日志，改为从当前第一条往前翻
      if (r.trimmed) {
        next.value = 'trimmed'
      }
      await nextTick()
      if (!away.value) {
        scrollEnd()
      }
    }
  } catch (e) {
    // 条件已变化（新的首屏加载已开始）时，过期请求的失败不影响当前状态
    if (my !== gen) {
      return
    }
    failing.value = true
    lastError.value = errorText(e)
  }
}

async function loadEarlier() {
  if (!next.value || loadingMore.value) {
    return
  }
  loadingMore.value = true
  const my = gen
  try {
    // 列表头部被裁剪过时，按当前第一条的排序键继续往前翻
    const first = rows.value[0]
    const cursor = next.value === 'trimmed' && first ? `${Date.parse(first.time)}|${first.module}|${first.origSeq}` : next.value
    const res = await api.get<MultiResponse>(`/api/logs/multi?limit=${PAGE}&before=${encodeURIComponent(cursor)}${query()}`)
    if (my !== gen) {
      return
    }
    const el = box.value
    const oldH = el?.scrollHeight ?? 0
    const oldTop = el?.scrollTop ?? 0
    rows.value = toRows(res.entries, -1).concat(rows.value)
    next.value = res.next ?? ''
    await nextTick()
    if (el) {
      el.scrollTop = oldTop + el.scrollHeight - oldH
    }
  } catch (e) {
    lastError.value = errorText(e)
  } finally {
    loadingMore.value = false
  }
}

// exportAll 跨模块导出当前条件下的日志（服务端合并排序后流式下载）
async function exportAll(format: string | number | object) {
  try {
    await api.get('/api/logs/sources')
  } catch {
    return
  }
  const a = document.createElement('a')
  a.href = `/api/logs/multi/export?format=${String(format)}&lang=${encodeURIComponent(String(locale.value))}${query()}`
  a.rel = 'noopener'
  a.download = ''
  document.body.appendChild(a)
  a.click()
  a.remove()
}

function markOk() {
  failing.value = false
  lastError.value = ''
  lastOk.value = Date.now()
}

function scrollEnd() {
  const el = box.value
  if (el) {
    el.scrollTop = el.scrollHeight
  }
}

function onScroll() {
  const el = box.value
  if (el) {
    away.value = !atBottom(el)
  }
}

function togglePause() {
  paused.value = !paused.value
  if (!paused.value) {
    void poll()
  }
}

// applyField 点击模块标签只看这个模块之外的筛选在本视图内生效；IP 与关联 ID 直接作为条件
const emit = defineEmits<{ module: [id: string] }>()
function applyField(key: string, value: string) {
  if (key === 'module') {
    emit('module', value)
  } else if (key === 'ip') {
    filters.ip = value
  } else if (key === 'rid') {
    filters.rid = value
  } else if (key !== 'deny' && key !== 'admin') {
    filters.q = filters.q.trim() ? `${filters.q.trim()} ${value}` : value
  }
}

function openDetail(r: Row) {
  const m = r as Row & DisplayMulti
  detail.value = { ...m, seq: m.origSeq }
}

let debounce: number | undefined
watch(
  () => query(),
  () => {
    window.clearTimeout(debounce)
    debounce = window.setTimeout(reload, 350)
  },
)
onBeforeUnmount(() => window.clearTimeout(debounce))
const polling = usePolling(poll, 3000)
onMounted(async () => {
  await reload()
  polling.start()
})
</script>

<style scoped>
.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3) var(--g-space-5);
  align-items: center;
  margin-bottom: var(--g-space-4);
}
.f-level,
.f-range {
  width: 130px;
}
.f-q {
  width: 240px;
}
.f-ip {
  width: 220px;
}
.actions {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-2);
  margin-left: auto;
}
.live {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
  height: 24px;
  padding: 0 var(--g-space-3);
  border: 1px solid var(--el-border-color);
  border-radius: var(--g-radius-pill);
  background: transparent;
  color: var(--el-text-color-regular);
  font-size: var(--g-fs-xs);
  cursor: pointer;
}
.live.error {
  color: var(--g-text-danger);
}
.tip,
.bar {
  margin-bottom: var(--g-space-3);
}
.bar.failing {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  padding: var(--g-space-2) var(--g-space-4);
  border-radius: var(--g-radius-sm);
  background: var(--el-color-danger-light-9);
  color: var(--g-text-danger);
  font-size: var(--g-fs-sm);
}
.log-viewer.fill {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}
.box-wrap {
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  min-height: 160px;
}
.box {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
  background: var(--el-fill-color-lighter);
  border-radius: var(--g-radius-sm);
  border: 1px solid var(--g-border);
  padding: var(--g-space-3) var(--g-space-4);
  font-size: var(--g-fs-sm);
  line-height: 1.6;
}
.more {
  text-align: center;
  margin-bottom: var(--g-space-1);
}
.empty {
  color: var(--el-text-color-secondary);
}
@media (max-width: 767.98px) {
  .toolbar {
    gap: var(--g-space-2);
  }
  .f-q {
    flex: 1 1 9em;
    width: auto;
  }
  .f-range {
    width: 110px;
  }
  .live {
    height: 40px;
  }
  .live-text {
    display: none;
  }
  .box {
    padding: var(--g-space-2) var(--g-space-3);
    font-size: var(--g-fs-xs);
  }
}
</style>

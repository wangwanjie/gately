<template>
  <!-- 异常概览：按需统计符合当前条件的最近若干条日志，标明统计范围与是否截断；点击来源或高频错误回填筛选 -->
  <div class="stats" data-test="log-stats">
    <div v-if="loading" class="state">{{ t('logx.empty.loading') }}</div>
    <div v-else-if="error" class="state err">{{ error }} <el-button size="small" link type="primary" @click="load">{{ t('common.retry') }}</el-button></div>
    <template v-else-if="st">
      <div class="scope" data-test="log-stats-scope">
        {{ st.matched ? t('logx.stats.scope', { n: st.matched, from: fmt(st.from), to: fmt(st.to) }) : t('logx.stats.none') }}
        <span v-if="st.truncated" class="warn-text">{{ t('logx.stats.truncated', { max: st.max }) }}</span>
      </div>
      <div v-if="st.matched" class="grid">
        <div class="sec">
          <div class="sec-title">{{ t('logx.stats.levels') }}</div>
          <div class="levels">
            <button v-for="lv in levelOrder" :key="lv" type="button" :class="['lvl', lv]" :disabled="!st.levels[lv]" @click="emit('apply', { level: lv === 'debug' ? 'all' : lv })">
              {{ t(`logx.level.${lv}`) }} <b>{{ st.levels[lv] ?? 0 }}</b>
            </button>
          </div>
          <div class="sec-title">{{ t('logx.stats.timeline') }}</div>
          <div class="bars" role="img" :aria-label="t('logx.stats.timeline')">
            <div v-for="(b, i) in st.buckets" :key="i" class="bar" :title="`${fmt(b.start)} · ${b.total} / ${t('logx.level.warn')} ${b.warn} / ${t('logx.level.error')} ${b.error}`">
              <span class="seg total" :style="{ height: pct(b.total - b.warn - b.error) }" />
              <span class="seg warn" :style="{ height: pct(b.warn) }" />
              <span class="seg error" :style="{ height: pct(b.error) }" />
            </div>
          </div>
        </div>
        <div v-if="st.sources.length" class="sec">
          <div class="sec-title">{{ t('logx.stats.sources') }}</div>
          <button v-for="s in st.sources" :key="s.name" type="button" class="src" @click="emit('apply', { source: s.name })">
            <span class="name">{{ s.name }}</span><b>{{ s.count }}</b>
          </button>
        </div>
        <div v-if="st.top.length" class="sec wide">
          <div class="sec-title">{{ t('logx.stats.top') }}</div>
          <button v-for="(x, i) in st.top" :key="i" type="button" :class="['top', x.level]" :title="x.sample" @click="applyTop(x.pattern)">
            <b>×{{ x.count }}</b>
            <span class="msg">{{ x.sample }}</span>
          </button>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '../api'
import { keyPhrase } from '../logMulti'
import { formatTime } from '../logRows'
import type { LogFilters } from '../logFilters'

interface Stats {
  matched: number
  max: number
  truncated: boolean
  from?: string
  to?: string
  levels: Record<string, number>
  sources: { name: string; count: number }[]
  buckets: { start: string; total: number; warn: number; error: number }[]
  top: { pattern: string; sample: string; level: string; count: number; last: string; seq: number }[]
}

// url 为模块日志接口；query 为当前筛选条件的查询参数（以 & 开头）
const props = defineProps<{ url: string; query: string }>()
const emit = defineEmits<{ apply: [f: Partial<LogFilters>] }>()
const { t } = useI18n()
const levelOrder = ['error', 'warn', 'info', 'debug']
const st = ref<Stats | null>(null)
const loading = ref(false)
const error = ref('')
let gen = 0
let peak = 1

async function load() {
  const my = ++gen
  loading.value = true
  error.value = ''
  try {
    const res = await api.get<Stats>(`${props.url}/stats?max=20000${props.query}`)
    if (my !== gen) {
      return
    }
    peak = Math.max(1, ...res.buckets.map((b) => b.total))
    st.value = res
  } catch (e) {
    if (my === gen) {
      error.value = errorText(e)
    }
  } finally {
    if (my === gen) {
      loading.value = false
    }
  }
}

function pct(n: number): string {
  return `${Math.max(0, (n / peak) * 100)}%`
}
function fmt(iso?: string): string {
  return iso ? formatTime(iso, { date: true }) : '-'
}
function applyTop(pattern: string) {
  const k = keyPhrase(pattern)
  if (k) {
    emit('apply', { q: /\s/.test(k) ? `"${k}"` : k })
  }
}

// 只在条件变化时重新统计：概览是按需的，不随日志轮询刷新；输入关键词时等停顿后再统计，丢弃过期的结果
let debounce = 0
watch(
  () => props.url + props.query,
  () => {
    window.clearTimeout(debounce)
    gen++
    debounce = window.setTimeout(load, 600)
  },
)
onBeforeUnmount(() => window.clearTimeout(debounce))
onMounted(load)
</script>

<style scoped>
.stats {
  margin-bottom: var(--g-space-4);
  padding: var(--g-space-4);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  font-size: var(--g-fs-sm);
}
.state {
  color: var(--el-text-color-secondary);
}
.err {
  color: var(--g-text-danger);
}
.scope {
  margin-bottom: var(--g-space-3);
  color: var(--el-text-color-secondary);
}
.warn-text {
  margin-left: var(--g-space-2);
  color: var(--g-text-warning);
}
.grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: var(--g-space-5);
}
.sec.wide {
  grid-column: 1 / -1;
}
.sec-title {
  margin: var(--g-space-2) 0;
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-xs);
}
.levels {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
}
.lvl,
.src,
.top {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--g-radius-xs);
  background: var(--el-bg-color);
  color: var(--el-text-color-regular);
  font: inherit;
  cursor: pointer;
}
.lvl {
  padding: var(--g-space-1) var(--g-space-3);
}
.lvl:disabled {
  cursor: default;
  opacity: 0.6;
}
.lvl.error b,
.top.error b {
  color: var(--g-text-danger);
}
.lvl.warn b,
.top.warn b {
  color: var(--g-text-warning);
}
.bars {
  display: flex;
  align-items: flex-end;
  gap: var(--g-space-0);
  height: 56px;
}
.bar {
  flex: 1 1 0;
  display: flex;
  flex-direction: column-reverse;
  height: 100%;
  min-width: 0;
}
.seg {
  display: block;
  width: 100%;
}
.seg.total {
  background: var(--el-color-primary-light-5);
}
.seg.warn {
  background: var(--el-color-warning);
}
.seg.error {
  background: var(--el-color-danger);
}
.src,
.top {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  width: 100%;
  margin-bottom: var(--g-space-1);
  padding: var(--g-space-1) var(--g-space-3);
  text-align: left;
}
.src .name,
.top .msg {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.top .msg {
  font-family: var(--el-font-family-mono, monospace);
  font-size: var(--g-fs-xs);
}
@media (max-width: 767.98px) {
  .grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .lvl,
  .src,
  .top {
    min-height: 40px;
  }
}
</style>

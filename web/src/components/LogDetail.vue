<template>
  <!-- 单条日志详情：时间（本地时间与时区、UTC）、级别、来源、消息（JSON 可格式化查看）与全部可见字段，
       提供复制正文、完整记录、结构化 JSON 与单个字段；手机上全屏，关闭后回到原来的滚动位置 -->
  <el-drawer
    :model-value="!!entry"
    :size="mobile ? '100%' : '560px'"
    :with-header="true"
    :title="t('logx.detail.title')"
    append-to-body
    class="log-detail"
    data-test="log-detail"
    @update:model-value="(v: boolean) => !v && emit('close')"
  >
    <template v-if="entry">
      <div class="head">
        <span :class="['lvl', entry.level]">{{ levelText(entry.level) }}</span>
        <span class="time">{{ fullTime(entry.time) }}</span>
      </div>
      <div class="copy-row">
        <el-button size="small" :icon="Copy" data-test="log-copy-message" @click="copy(entry.message)">{{ t('logx.detail.copyMessage') }}</el-button>
        <el-button size="small" :icon="Copy" data-test="log-copy-line" @click="copy(entryLine(entry, { module: moduleLabel }))">{{ t('logx.detail.copyLine') }}</el-button>
        <el-button size="small" :icon="Braces" data-test="log-copy-json" @click="copy(entryJSON(entry, { module: moduleLabel }))">{{ t('logx.detail.copyJson') }}</el-button>
        <!-- 关联 ID：同一个 Web 请求在访问日志、WAF 与入侵防护中的记录，或同一次执行与它触发的通知 -->
        <el-button v-if="entry.fields?.rid" size="small" type="primary" plain :icon="Link2" data-test="log-related" @click="openRelated(entry.fields.rid)">{{ t('logx.detail.related') }}</el-button>
      </div>
      <div class="sec">
        <div class="sec-head">
          <span>{{ t('logx.detail.message') }}</span>
          <el-radio-group v-if="jsonValue !== undefined" v-model="msgView" size="small">
            <el-radio-button value="text">{{ t('logx.detail.text') }}</el-radio-button>
            <el-radio-button value="json">JSON</el-radio-button>
          </el-radio-group>
        </div>
        <pre ref="msgRef" class="msg mono">{{ msgView === 'json' && jsonValue !== undefined ? prettyJSON(jsonValue) : entry.message }}</pre>
      </div>
      <dl class="fields">
        <div class="frow">
          <dt>{{ t('logx.detail.time') }}</dt>
          <dd>
            <div>{{ fullTime(entry.time) }}</div>
            <div class="sub">UTC {{ utc }}</div>
          </dd>
          <span class="fact">
            <button type="button" class="mini" :title="t('logx.row.copy')" :aria-label="t('logx.row.copy')" @click="copy(entry.time)"><Copy :size="13" /></button>
          </span>
        </div>
        <div v-if="moduleLabel" class="frow">
          <dt>{{ t('logx.detail.module') }}</dt>
          <dd>{{ moduleLabel }}</dd>
          <span class="fact" />
        </div>
        <div v-if="entry.source" class="frow">
          <dt>{{ t('logx.detail.source') }}</dt>
          <dd class="mono">{{ entry.source }}</dd>
          <span class="fact">
            <button type="button" class="mini" :title="t('components.logViewer.filterBy')" :aria-label="t('components.logViewer.filterBy')" @click="emit('field', 'source', entry.source!)"><Filter :size="13" /></button>
            <button type="button" class="mini" :title="t('logx.row.copy')" :aria-label="t('logx.row.copy')" @click="copy(entry.source!)"><Copy :size="13" /></button>
          </span>
        </div>
        <div v-for="[k, v] in fields" :key="k" class="frow">
          <dt>{{ fieldLabel(k) }}</dt>
          <dd class="mono">{{ v }}</dd>
          <span class="fact">
            <button v-if="filterable(k)" type="button" class="mini" :title="t('components.logViewer.filterBy')" :aria-label="t('components.logViewer.filterBy')" @click="emit('field', k, v)"><Filter :size="13" /></button>
            <button type="button" class="mini" :title="t('logx.row.copy')" :aria-label="t('logx.row.copy')" @click="copy(v)"><Copy :size="13" /></button>
          </span>
        </div>
      </dl>
      <!-- 前后文：默认前后各 20 条，只保留对象范围（站点、监听器、来源），放宽关键词与级别以看到相关的 INFO；
           可切换为只看符合当前条件的记录，继续翻页；目标已被清理或轮转时提示 -->
      <div v-if="url" class="sec ctx" data-test="log-context">
        <div class="sec-head">
          <span>{{ t('logx.context.title') }}</span>
          <el-checkbox v-model="strict" size="small" data-test="log-context-strict">{{ t('logx.context.strict') }}</el-checkbox>
        </div>
        <el-alert v-if="ctx && !ctx.found" type="warning" :closable="false" show-icon :title="t('logx.context.gone')" class="ctx-alert" />
        <div v-if="ctxError" class="ctx-err">{{ ctxError }} <el-button size="small" link type="primary" @click="loadContext()">{{ t('common.retry') }}</el-button></div>
        <div v-if="ctx?.hasBefore" class="ctx-more">
          <el-button size="small" link type="primary" :loading="ctxLoading === 'before'" @click="loadContext('before')">{{ t('logx.context.earlier') }}</el-button>
        </div>
        <div v-if="ctxLoading === 'all'" class="ctx-state">{{ t('logx.empty.loading') }}</div>
        <button
          v-for="c in ctx?.entries ?? []"
          :key="c.seq"
          type="button"
          :class="['ctx-row', c.level, { target: c.seq === entry.seq }]"
          :title="fullTime(c.time)"
          @click="c.seq !== entry.seq && emit('navigate', c)"
        >
          <span class="ctx-time">{{ formatTime(c.time, { ms: true, date: true }) }}</span>
          <span class="ctx-lvl">{{ levelText(c.level) }}</span>
          <span class="ctx-msg">{{ c.source ? `[${c.source}] ` : '' }}{{ c.message }}</span>
        </button>
        <div v-if="ctx?.hasAfter" class="ctx-more">
          <el-button size="small" link type="primary" :loading="ctxLoading === 'after'" @click="loadContext('after')">{{ t('logx.context.later') }}</el-button>
        </div>
      </div>
      <slot name="extra" :entry="entry" />
    </template>
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Braces, Copy, Filter, Link2 } from 'lucide-vue-next'
import { openObjectLogs, relatedTarget } from '../objectLogs'
import { api, errorText, type LogEntry } from '../api'
import { copyText } from '../composables/useClipboard'
import { FIELD_KEYS, extractJSON, formatTime, fullTime } from '../logRows'
import { entryJSON, entryLine, orderedFields, prettyJSON } from '../logCopy'

// url 为日志接口地址（有值时显示前后文）；scope 为对象范围的查询参数，filter 为当前完整筛选条件的查询参数；raw 为原文模式
const props = defineProps<{ entry: LogEntry | null; mobile?: boolean; moduleLabel?: string; url?: string; scope?: string; filter?: string; raw?: boolean }>()
const emit = defineEmits<{ close: []; field: [key: string, value: string]; navigate: [entry: LogEntry] }>()
const { t } = useI18n()

const msgRef = ref<HTMLElement>()
const msgView = ref<'text' | 'json'>('text')
const jsonValue = computed(() => (props.entry ? extractJSON(props.entry.message) : undefined))
watch(
  () => props.entry?.seq,
  () => {
    msgView.value = 'text'
  },
)
const fields = computed(() => orderedFields(props.entry?.fields))

// ---- 前后文 ----
interface ContextResult {
  entries: LogEntry[]
  found: boolean
  hasBefore: boolean
  hasAfter: boolean
}
const CTX_LINES = 20
const strict = ref(false)
const ctx = shallowRef<ContextResult | null>(null)
const ctxLoading = ref<'' | 'all' | 'before' | 'after'>('')
const ctxError = ref('')
let ctxGen = 0

// loadContext 无参数时重新加载目标前后各 20 条；before/after 在当前结果的一端继续翻页
async function loadContext(dir?: 'before' | 'after') {
  const e = props.entry
  if (!props.url || !e) {
    return
  }
  const my = ++ctxGen
  const cur = ctx.value
  let seq = e.seq
  let nb = CTX_LINES
  let na = CTX_LINES
  if (dir && cur?.entries.length) {
    seq = dir === 'before' ? cur.entries[0].seq : cur.entries[cur.entries.length - 1].seq
    nb = dir === 'before' ? CTX_LINES : 0
    na = dir === 'after' ? CTX_LINES : 0
  }
  ctxLoading.value = dir ?? 'all'
  ctxError.value = ''
  try {
    const q = `${props.url}/context?seq=${seq}&before=${nb}&after=${na}${strict.value ? (props.filter ?? '') : (props.scope ?? '')}${props.raw ? '&raw=1' : ''}`
    const res = await api.get<ContextResult>(q)
    if (my !== ctxGen) {
      return
    }
    if (!dir || !cur) {
      ctx.value = res
    } else if (dir === 'before') {
      const more = res.entries.filter((x) => x.seq < cur.entries[0].seq)
      ctx.value = { ...cur, entries: more.concat(cur.entries), hasBefore: res.hasBefore }
    } else {
      const last = cur.entries[cur.entries.length - 1].seq
      const more = res.entries.filter((x) => x.seq > last)
      ctx.value = { ...cur, entries: cur.entries.concat(more), hasAfter: res.hasAfter }
    }
  } catch (err) {
    if (my === ctxGen) {
      ctxError.value = errorText(err)
    }
  } finally {
    if (my === ctxGen) {
      ctxLoading.value = ''
    }
  }
}
watch(
  () => [props.entry?.seq, strict.value],
  () => {
    ctx.value = null
    if (props.entry) {
      void loadContext()
    } else {
      ctxGen++
    }
  },
)
const utc = computed(() => (props.entry ? new Date(props.entry.time).toISOString() : ''))

function levelText(level: string) {
  return ['debug', 'info', 'warn', 'error'].includes(level) ? t(`logx.level.${level}`) : level.toUpperCase()
}
function fieldLabel(key: string) {
  return FIELD_KEYS.includes(key) ? t(`logx.field.${key}`) : key
}
function filterable(key: string) {
  return key !== 'deny' && key !== 'admin'
}
// openRelated 跨模块查看同一个关联 ID 的全部记录（在全局对象日志对话框里打开，关闭后回到这里）
function openRelated(rid: string) {
  emit('close')
  openObjectLogs(relatedTarget(rid))
}

function copy(text: string) {
  void copyText(text, { el: msgRef.value })
}
</script>

<style scoped>
.head {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  margin-bottom: var(--g-space-4);
}
.lvl {
  padding: 0 var(--g-space-3);
  border-radius: var(--g-radius-pill);
  background: var(--el-fill-color);
  font-size: var(--g-fs-sm);
  font-weight: 600;
}
.lvl.warn {
  color: var(--g-text-warning);
}
.lvl.error {
  color: var(--g-text-danger);
}
.time {
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
}
.copy-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
  margin-bottom: var(--g-space-5);
}
.copy-row .el-button + .el-button {
  margin-left: 0;
}
.sec-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--g-space-2);
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
.msg {
  margin: 0 0 var(--g-space-5);
  max-height: 50vh;
  overflow: auto;
  padding: var(--g-space-4);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  white-space: pre-wrap;
  word-break: break-word;
  overflow-wrap: anywhere;
  font-size: var(--g-fs-sm);
  line-height: var(--g-lh-base);
}
.fields {
  margin: 0;
}
.frow {
  display: grid;
  grid-template-columns: 7em minmax(0, 1fr) auto;
  gap: var(--g-space-3);
  align-items: start;
  padding: var(--g-space-2) 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
}
.frow dt {
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
.frow dd {
  margin: 0;
  overflow-wrap: anywhere;
  font-size: var(--g-fs-sm);
}
.sub {
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-xs);
}
.fact {
  display: inline-flex;
  gap: var(--g-space-0);
}
.mini {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 0;
  border-radius: var(--g-radius-xs);
  background: transparent;
  color: var(--el-text-color-secondary);
  cursor: pointer;
}
.mini:hover,
.mini:focus-visible {
  background: var(--el-fill-color);
  color: var(--g-text-primary);
}
.ctx {
  margin-top: var(--g-space-6);
}
.ctx-alert {
  margin-bottom: var(--g-space-3);
}
.ctx-err,
.ctx-state {
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
.ctx-more {
  text-align: center;
  margin: var(--g-space-1) 0;
}
.ctx-row {
  display: grid;
  grid-template-columns: auto auto minmax(0, 1fr);
  gap: var(--g-space-3);
  width: 100%;
  padding: var(--g-space-1) var(--g-space-2);
  border: 0;
  border-radius: var(--g-radius-xs);
  background: transparent;
  color: var(--el-text-color-regular);
  font: inherit;
  font-family: var(--el-font-family-mono, monospace);
  font-size: var(--g-fs-xs);
  text-align: left;
  cursor: pointer;
}
.ctx-row:hover,
.ctx-row:focus-visible {
  background: var(--g-hover-bg);
  outline: none;
}
.ctx-row.target {
  background: color-mix(in srgb, var(--el-color-warning) 18%, transparent);
  font-weight: 600;
  cursor: default;
}
.ctx-row.warn .ctx-lvl {
  color: var(--g-text-warning);
}
.ctx-row.error .ctx-lvl,
.ctx-row.error .ctx-msg {
  color: var(--g-text-danger);
}
.ctx-time {
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
}
.ctx-msg {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
@media (max-width: 767.98px) {
  .ctx-row {
    grid-template-columns: auto minmax(0, 1fr);
    align-items: center;
    min-height: 40px;
    padding: var(--g-space-2);
  }
  .ctx-lvl {
    display: none;
  }
  .mini {
    width: 40px;
    height: 40px;
  }
  .frow {
    grid-template-columns: 5.5em minmax(0, 1fr) auto;
  }
}
</style>

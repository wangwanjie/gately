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
      <slot name="extra" :entry="entry" />
    </template>
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Braces, Copy, Filter } from 'lucide-vue-next'
import type { LogEntry } from '../api'
import { copyText } from '../composables/useClipboard'
import { FIELD_KEYS, extractJSON, fullTime } from '../logRows'
import { entryJSON, entryLine, orderedFields, prettyJSON } from '../logCopy'

const props = defineProps<{ entry: LogEntry | null; mobile?: boolean; moduleLabel?: string }>()
const emit = defineEmits<{ close: []; field: [key: string, value: string] }>()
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
@media (max-width: 767.98px) {
  .mini {
    width: 40px;
    height: 40px;
  }
  .frow {
    grid-template-columns: 5.5em minmax(0, 1fr) auto;
  }
}
</style>

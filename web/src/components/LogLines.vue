<template>
  <!-- 日志行渲染：舒适（消息为主，元信息在上一行）、紧凑（时间/级别/来源对齐的单行）、原始文本三种模式。
       日志内容一律按文本渲染；行外的按日分隔、合并组、测试分隔线与缺口只属于显示层 -->
  <div :class="['log-lines', density, { nowrap: !wrap, mobile }]">
    <template v-for="it in items" :key="it.key">
      <div v-if="it.kind === 'day'" class="day" role="separator">
        <span>{{ it.day }}</span>
      </div>
      <div v-else-if="it.kind === 'marker'" class="marker" role="separator" data-test="log-marker">
        <span class="marker-label">{{ it.marker.label }}</span>
        <button type="button" class="mini" :title="t('logx.marker.rename')" :aria-label="t('logx.marker.rename')" @click="emit('marker-rename', it.marker.id)"><Pencil :size="12" /></button>
        <button type="button" class="mini" :title="t('logx.marker.remove')" :aria-label="t('logx.marker.remove')" @click="emit('marker-remove', it.marker.id)"><X :size="12" /></button>
      </div>
      <div v-else-if="it.kind === 'gap'" class="gap" data-test="log-gap">
        <span>{{ t('logx.gap.text') }}</span>
        <el-button size="small" link type="primary" :loading="gapLoading === it.gap.id" @click="emit('gap-load', it.gap)">{{ t('logx.gap.load') }}</el-button>
      </div>
      <div v-else-if="it.kind === 'group'" class="group" data-test="log-group">
        <template v-if="expandedGroup(it)">
          <button type="button" class="link" @click="emit('toggle-group', it.rows[0].seq)">{{ t('logx.group.collapse', { n: it.rows.length }) }}</button>
        </template>
        <template v-else>
          <span :class="['lvl-tag', it.rows[0].level]">
            <component :is="levelIcon(it.rows[0].level)" :size="12" aria-hidden="true" />{{ levelText(it.rows[0].level) }}
          </span>
          <span class="count">×{{ it.rows.length }}</span>
          <span class="time" :title="fullTime(it.rows[0].time) + ' – ' + fullTime(it.rows[it.rows.length - 1].time)">{{ rangeText(it.rows[0], it.rows[it.rows.length - 1]) }}</span>
          <span v-if="it.rows[0].source" class="src">[{{ it.rows[0].source }}]</span>
          <span class="msg-inline">{{ it.rows[0].message }}</span>
          <span class="group-actions">
            <button type="button" class="link" @click="emit('toggle-group', it.rows[0].seq)">{{ t('logx.group.expand') }}</button>
            <button type="button" class="link" @click="emit('copy-group', it.rows, false)">{{ t('logx.group.copyOne') }}</button>
            <button type="button" class="link" @click="emit('copy-group', it.rows, true)">{{ t('logx.group.copyAll') }}</button>
          </span>
        </template>
      </div>
      <!-- 请求表格（Web 访问日志）：时间、状态码、方法、域名与路径、耗时、后端、访客、拦截原因分列；
           没有状态码字段的运行记录（如后端错误）整行显示消息 -->
      <div
        v-else-if="density === 'requests' && it.row.fields?.status"
        :class="['line', 'req', it.row.level, statusClass(it.row.fields.status), { sel: selected?.has(it.row.seq) }]"
        :data-seq="it.row.seq"
        tabindex="0"
        @click="onRowClick(it.row, $event)"
        @keydown.enter.self="emit('open', it.row)"
      >
        <span class="time" :title="fullTime(it.row.time)">{{ it.row.timeText }}</span>
        <span class="st">{{ it.row.fields.status }}</span>
        <span class="mth">{{ it.row.fields.method }}</span>
        <span class="url" :title="(it.row.fields.host ?? '') + (it.row.fields.path ?? '')">{{ it.row.fields.host }}{{ it.row.fields.path }}</span>
        <span :class="['dur', { slow: Number(it.row.fields.dur) >= 1000 }]">{{ it.row.fields.dur ? `${it.row.fields.dur}ms` : '-' }}</span>
        <span class="up" :title="it.row.fields.upstream">{{ it.row.fields.upstream || '-' }}</span>
        <span class="who">
          <span class="field" role="button" @click.stop="emit('field', 'ip', it.row.fields.ip ?? '')">{{ it.row.fields.ip }}</span>
          <span v-if="it.row.fields.deny" class="field static deny">{{ fieldValue('deny', it.row.fields.deny) }}</span>
        </span>
        <span v-if="!mobile" class="acts">
          <button type="button" class="mini" :title="t('logx.row.detail')" :aria-label="t('logx.row.detail')" @click.stop="emit('open', it.row)"><PanelRightOpen :size="13" /></button>
        </span>
      </div>
      <!-- 原始文本：一行一条完整记录（时间含时区、级别、来源、消息与全部字段），可直接复制 -->
      <div v-else-if="density === 'raw'" :class="['line', 'raw', it.row.level, { sel: selected?.has(it.row.seq) }]" :data-seq="it.row.seq" @click="onRowClick(it.row, $event)">{{ rawLine(it.row) }}</div>
      <div
        v-else
        :class="['line', it.row.level, { sel: selected?.has(it.row.seq), target: target === it.row.seq }]"
        :data-seq="it.row.seq"
        tabindex="0"
        @click="onRowClick(it.row, $event)"
        @keydown.enter.self="emit('open', it.row)"
        @contextmenu="onContext(it.row, $event)"
        @touchstart.passive="onTouchStart(it.row, $event)"
        @touchmove.passive="cancelPress"
        @touchend="cancelPress"
      >
        <span class="meta">
          <span class="time" :title="fullTime(it.row.time)">{{ it.row.timeText }}</span>
          <span v-if="it.row.module && moduleLabel" class="mod" role="button" :title="t('components.logViewer.filterBy')" @click.stop="emit('field', 'module', it.row.module)">{{ moduleLabel(it.row.module) }}</span>
          <span :class="['lvl', it.row.level]"><component :is="levelIcon(it.row.level)" :size="12" aria-hidden="true" />{{ levelText(it.row.level) }}</span>
          <span v-if="it.row.source" class="src" role="button" :title="t('components.logViewer.filterBy')" @click.stop="emit('field', 'source', it.row.source)">[{{ it.row.source }}]</span>
        </span>
        <span :class="['msg', { clamp: it.row.long && !expanded.has(it.row.seq) }]">
          <template v-for="(p, i) in it.row.parts" :key="i">
            <mark v-if="p.hit">{{ p.text }}</mark>
            <template v-else>{{ p.text }}</template>
          </template>
        </span>
        <span v-if="hasTail(it.row)" class="tail">
          <!-- 消息里没有出现的字段以标签显示，点击即按该字段过滤 -->
          <span
            v-for="f in it.row.extra"
            :key="f.key"
            :class="['field', { static: !clickableField(f.key), bad: f.key === 'result' && f.value === 'fail' }]"
            :title="clickableField(f.key) ? t('components.logViewer.filterBy') : undefined"
            @click.stop="clickableField(f.key) && emit('field', f.key, f.value)"
          >
            {{ fieldLabel(f.key) }}={{ fieldValue(f.key, f.value) }}
          </span>
          <IpGeo v-if="it.row.fields?.ip" :ip="it.row.fields.ip" hide-lan class="geo" />
          <button v-if="it.row.long" type="button" class="link" @click.stop="toggleLong(it.row.seq)">{{ expanded.has(it.row.seq) ? t('logx.row.collapse') : t('logx.row.expand', { n: it.row.message.length }) }}</button>
          <span v-if="it.row.json" class="badge">JSON</span>
          <span v-if="it.row.stack" class="badge">{{ t('logx.row.stack') }}</span>
        </span>
        <!-- 行操作：桌面悬停或键盘聚焦时出现（舒适模式浮在行右上角），手机点按行打开详情 -->
        <span v-if="!mobile" class="acts">
          <button type="button" class="mini" :title="t('logx.row.copy')" :aria-label="t('logx.row.copy')" data-test="log-row-copy" @click.stop="emit('copy', it.row)"><Copy :size="13" /></button>
          <button type="button" class="mini" :title="t('logx.row.detail')" :aria-label="t('logx.row.detail')" data-test="log-row-detail" @click.stop="emit('open', it.row)"><PanelRightOpen :size="13" /></button>
        </span>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { Bug, CircleX, Copy, Info, PanelRightOpen, Pencil, TriangleAlert, X } from 'lucide-vue-next'
import IpGeo from './IpGeo.vue'
import { FIELD_KEYS, fullTime, rangeText, type DisplayItem, type Gap, type Row } from '../logRows'
import { entryLine } from '../logCopy'

const props = defineProps<{
  items: DisplayItem[]
  density: 'comfortable' | 'compact' | 'raw' | 'requests'
  wrap: boolean
  mobile?: boolean
  // 已展开的合并组（以组内第一条的序号为键）
  expandedGroups?: Set<number>
  // 正在补取的缺口
  gapLoading?: number
  // 多选中的行
  selected?: Set<number>
  // 需要突出显示的行（详情前后文定位的目标）
  target?: number
  // 跨模块查看时显示模块名称
  moduleLabel?: (id: string) => string
}>()
const emit = defineEmits<{
  field: [key: string, value: string]
  open: [row: Row]
  copy: [row: Row]
  'copy-group': [rows: Row[], whole: boolean]
  'toggle-group': [seq: number]
  'marker-rename': [id: number]
  'marker-remove': [id: number]
  'gap-load': [gap: Gap]
  // 多选：shift 为按住 Shift 连选，long 为手机长按进入多选
  select: [row: Row, mode: 'toggle' | 'range' | 'long']
}>()
const { t } = useI18n()

// 已展开的长行；只在本次视图有效
const expanded = reactive(new Set<number>())
function toggleLong(seq: number) {
  if (expanded.has(seq)) {
    expanded.delete(seq)
  } else {
    expanded.add(seq)
  }
}

function expandedGroup(it: DisplayItem): boolean {
  return it.kind === 'group' && it.key.endsWith('e')
}

const levelIcons = { debug: Bug, info: Info, warn: TriangleAlert, error: CircleX } as const
function levelIcon(level: string) {
  return levelIcons[level as keyof typeof levelIcons] ?? Info
}
function levelText(level: string) {
  return ['debug', 'info', 'warn', 'error'].includes(level) ? t(`logx.level.${level}`) : level.toUpperCase()
}

function fieldLabel(key: string) {
  return FIELD_KEYS.includes(key) ? t(`logx.field.${key}`) : key
}
// 拦截原因与后台用户只作提示：没有对应的过滤项，作为关键词也会误命中其他日志
function clickableField(key: string) {
  return key !== 'deny' && key !== 'admin' && key !== 'dur'
}
const denyReasons = ['ban', 'ip', 'country', 'asn', 'preFilter', 'rateLimit', 'waf']
// 阶段与结果（证书签发、部署等）有界面文案，其余字段原样显示
const stages = ['issue', 'save', 'deploy']
function fieldValue(key: string, value: string) {
  if (key === 'deny' && denyReasons.includes(value)) {
    return t(`logx.deny.${value}`)
  }
  if (key === 'stage' && stages.includes(value)) {
    return t(`logx.stage.${value}`)
  }
  if (key === 'result' && (value === 'ok' || value === 'fail' || value === 'canceled')) {
    return t(`logx.result.${value}`)
  }
  if (key === 'dur') {
    return `${value}ms`
  }
  return value
}

// hasTail 行尾是否有字段标签、地理位置、展开按钮或标记，没有时不渲染，舒适模式不留空行
function hasTail(r: Row): boolean {
  return r.extra.length > 0 || !!r.fields?.ip || r.long || r.json || r.stack
}

// statusClass 按状态码分类着色（文字同时显示状态码，不只靠颜色）
function statusClass(st: string): string {
  const n = Number(st)
  if (n >= 500) {
    return 's5'
  }
  if (n >= 400) {
    return 's4'
  }
  if (n >= 300) {
    return 's3'
  }
  return 's2'
}

function rawLine(r: Row): string {
  return entryLine(r)
}

// 行点击：按住 Shift 连选、Ctrl/Cmd 单选切换；已在多选模式时点按切换选择；
// 手机上点按打开详情；桌面上点击不打开详情（避免打断拖选文字），由行尾按钮或回车打开
function onRowClick(r: Row, e: MouseEvent) {
  if (e.shiftKey) {
    e.preventDefault()
    window.getSelection()?.removeAllRanges()
    emit('select', r, 'range')
    return
  }
  if (e.metaKey || e.ctrlKey || (props.selected && props.selected.size > 0)) {
    emit('select', r, 'toggle')
    return
  }
  if (props.mobile && !window.getSelection()?.toString()) {
    emit('open', r)
  }
}

// 手机长按 500ms 进入多选
let pressTimer = 0
let pressed = false
function onTouchStart(r: Row, _e: TouchEvent) {
  cancelPress()
  pressed = false
  pressTimer = window.setTimeout(() => {
    pressed = true
    emit('select', r, 'long')
  }, 500)
}
function cancelPress(e?: TouchEvent) {
  window.clearTimeout(pressTimer)
  if (pressed && e?.type === 'touchend') {
    // 长按已经进入多选，不再当作点按打开详情
    e.preventDefault()
    pressed = false
  }
}
// 长按时部分浏览器会弹出系统菜单，多选模式下阻止
function onContext(_r: Row, e: MouseEvent) {
  if (props.mobile) {
    e.preventDefault()
  }
}
</script>

<style scoped>
.log-lines {
  min-width: 0;
  /* 末项是合并的重复日志、标记等带外边距的行时，外边距要算进列表高度，否则 useSnugScroll 少算两像素，留下滚动条 */
  display: flow-root;
}
.line {
  position: relative;
  white-space: pre-wrap;
  word-break: break-word;
  overflow-wrap: anywhere;
  border-radius: var(--g-radius-xs);
  /* 滚动区域外的行跳过布局与绘制，日志多时首屏与滚动更流畅；auto 让浏览器记住已渲染行的真实高度 */
  content-visibility: auto;
  contain-intrinsic-size: auto 19px;
  outline: none;
}
.line:focus-visible {
  box-shadow: var(--g-focus-ring);
}
.line.sel {
  background: var(--el-color-primary-light-9);
}
.line.target {
  background: color-mix(in srgb, var(--el-color-warning) 18%, transparent);
}
@media (hover: hover) {
  .line:hover {
    background: var(--g-hover-bg);
  }
  .line.sel:hover {
    background: var(--el-color-primary-light-8);
  }
}
/* 紧凑：时间、级别、来源对齐在左侧，消息占剩余宽度，长消息在消息列内换行 */
.compact .line {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  column-gap: var(--g-space-3);
}
.compact .meta {
  display: inline-flex;
  gap: var(--g-space-3);
  align-items: baseline;
}
.compact .tail {
  grid-column: 2;
}
.compact .acts {
  position: absolute;
  top: 0;
  right: var(--g-space-1);
  background: var(--el-fill-color-lighter);
}
/* 舒适：上一行是时间、级别与来源，下面是消息，消息字号更大 */
.comfortable .line {
  display: block;
  padding: var(--g-space-2) var(--g-space-2);
  border-bottom: 1px solid var(--el-border-color-lighter);
  contain-intrinsic-size: auto 44px;
}
.comfortable .meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  align-items: center;
  font-size: var(--g-fs-xs);
}
.comfortable .msg {
  display: block;
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-md);
}
.comfortable .tail {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-1) var(--g-space-3);
  margin-top: var(--g-space-1);
}
.comfortable .acts {
  position: absolute;
  top: var(--g-space-1);
  right: var(--g-space-2);
}
/* 手机舒适模式：两行摘要，消息最多两行，点按打开详情看全文 */
.mobile.comfortable .msg {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
/* 请求表格：固定列宽，地址列占剩余宽度并省略，悬停看全文 */
.requests .line.req {
  display: grid;
  grid-template-columns: auto 3em 4.5em minmax(0, 1fr) 5.5em minmax(0, 10em) auto;
  column-gap: var(--g-space-3);
  align-items: baseline;
  white-space: nowrap;
}
.req .url,
.req .up {
  overflow: hidden;
  text-overflow: ellipsis;
}
.req .st {
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.req.s5 .st {
  color: var(--g-text-danger);
}
.req.s4 .st {
  color: var(--g-text-warning);
}
.req.s3 .st {
  color: var(--el-text-color-secondary);
}
.req.s2 .st {
  color: var(--g-text-success);
}
.req .dur {
  text-align: right;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-secondary);
}
.req .dur.slow {
  color: var(--g-text-warning);
  font-weight: 600;
}
.req .up {
  color: var(--el-text-color-secondary);
}
.req .who {
  display: inline-flex;
  gap: var(--g-space-1);
}
.req .who .field {
  margin-left: 0;
}
.req .deny {
  color: var(--g-text-danger);
}
.requests .acts {
  position: absolute;
  top: 0;
  right: var(--g-space-1);
  background: var(--el-fill-color-lighter);
}
.raw .line,
.line.raw {
  display: block;
}
.nowrap .line {
  white-space: pre;
  word-break: normal;
  overflow-wrap: normal;
}
.nowrap .log-lines,
.nowrap {
  width: max-content;
  min-width: 100%;
}
.msg.clamp {
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.time {
  white-space: nowrap;
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
}
.lvl,
.lvl-tag {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-0);
  min-width: 4.5em;
}
.lvl svg,
.lvl-tag svg {
  flex-shrink: 0;
}
.info .lvl,
.lvl-tag.info {
  color: var(--el-text-color-secondary);
}
.warn .lvl,
.lvl-tag.warn {
  color: var(--g-text-warning);
}
.error .lvl,
.lvl-tag.error,
.line.error .msg {
  color: var(--g-text-danger);
}
.line.debug {
  opacity: 0.75;
}
.mod {
  padding: 0 var(--g-space-1);
  border-radius: var(--g-radius-xs);
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
  font-size: var(--g-fs-xs);
  white-space: nowrap;
  cursor: pointer;
}
.src {
  color: var(--gately-accent);
  font-weight: 500;
  cursor: pointer;
}
.src:hover,
.field:not(.static):hover {
  text-decoration: underline;
}
.tail {
  margin-left: var(--g-space-2);
}
.field {
  margin-left: var(--g-space-2);
  padding: 0 var(--g-space-1);
  border-radius: var(--g-radius-xs);
  font-size: var(--g-fs-xs);
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color);
  cursor: pointer;
}
.comfortable .field,
.comfortable .geo {
  margin-left: 0;
}
.field.static {
  cursor: default;
}
.field.bad {
  color: var(--g-text-danger);
  background: var(--el-color-danger-light-9);
}
.geo {
  margin-left: var(--g-space-2);
}
.badge {
  margin-left: var(--g-space-2);
  padding: 0 var(--g-space-1);
  border: 1px solid var(--el-border-color);
  border-radius: var(--g-radius-xs);
  font-size: var(--g-fs-xs);
  color: var(--el-text-color-secondary);
}
mark {
  color: inherit;
  background: color-mix(in srgb, var(--el-color-warning) 35%, transparent);
  border-radius: var(--g-radius-xs);
}
.acts {
  display: inline-flex;
  gap: var(--g-space-0);
  margin-left: var(--g-space-2);
  vertical-align: middle;
  opacity: 0;
}
.line:hover .acts,
.line:focus-within .acts,
.line:focus .acts {
  opacity: 1;
}
.mobile .acts {
  display: none;
}
.mini {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 20px;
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
.link {
  padding: 0;
  margin-left: var(--g-space-2);
  border: 0;
  background: transparent;
  color: var(--g-text-primary);
  font: inherit;
  font-size: var(--g-fs-xs);
  cursor: pointer;
}
.link:hover {
  text-decoration: underline;
}
.day {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  margin: var(--g-space-3) 0;
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-xs);
}
.day::before,
.day::after,
.marker::before,
.marker::after {
  content: '';
  flex: 1;
  border-top: 1px dashed var(--el-border-color);
}
.marker {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  margin: var(--g-space-3) 0;
  color: var(--g-text-primary);
  font-size: var(--g-fs-xs);
}
.marker::before,
.marker::after {
  border-top: 2px dashed var(--el-color-primary-light-5);
}
.marker-label {
  font-weight: 600;
}
.gap {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--g-space-2);
  margin: var(--g-space-2) 0;
  padding: var(--g-space-1);
  border-radius: var(--g-radius-xs);
  background: var(--el-fill-color);
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-xs);
}
.group {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: var(--g-space-1) var(--g-space-3);
  padding: var(--g-space-1) var(--g-space-2);
  margin: var(--g-space-0) 0;
  border-left: 3px solid var(--el-color-primary-light-5);
  border-radius: var(--g-radius-xs);
  background: var(--el-fill-color-light);
}
.group .count {
  font-weight: 600;
  color: var(--g-text-primary);
}
.msg-inline {
  min-width: 0;
  flex: 1 1 12em;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.group-actions {
  display: inline-flex;
  flex-wrap: wrap;
}
@media (max-width: 767.98px) {
  /* 手机：请求表格折成两行，第一行时间、状态码、方法与耗时，第二行地址与访客 */
  .requests .line.req {
    grid-template-columns: auto auto auto 1fr;
    row-gap: var(--g-space-0);
    padding: var(--g-space-1) 0;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }
  .req .url {
    grid-column: 1 / -1;
    grid-row: 2;
  }
  .req .up {
    display: none;
  }
  .req .who {
    grid-column: 1 / -1;
    grid-row: 3;
  }
  .compact .line {
    display: block;
  }
  .compact .meta {
    display: flex;
  }
  .compact .tail {
    margin-left: 0;
  }
  .mini {
    width: 40px;
    height: 32px;
  }
}
</style>

<template>
  <!-- 第三方程序输出（容器、Compose 服务）的日志查看：保留最近行数、时间戳、复制与刷新，另外区分标准输出与标准错误、
       按服务筛选、容器退出时说明退出前的上下文；ANSI 只显示颜色与加粗，JSON 行可展开格式化，全部按文本渲染 -->
  <div class="proc-log" data-test="proc-log">
    <div class="bar">
      <el-select v-model="tail" class="b-tail" :aria-label="t('logx.proc.tail')" @change="load">
        <el-option v-for="n in [100, 300, 1000, 5000]" :key="n" :label="t('docker.container.logs.lastLines', { count: n })" :value="n" />
      </el-select>
      <el-select v-if="services" v-model="service" class="b-svc" clearable value-on-clear="" :placeholder="t('logx.proc.allServices')" :aria-label="t('logx.proc.service')" data-test="proc-service" @change="load">
        <el-option v-for="s in services" :key="s" :label="s" :value="s" />
      </el-select>
      <el-select v-model="stream" class="b-stream" :empty-values="[null, undefined]" :aria-label="t('logx.proc.stream')" data-test="proc-stream">
        <el-option :label="t('logx.proc.streamAll')" value="" />
        <el-option :label="t('logx.proc.stdout')" value="stdout" />
        <el-option :label="t('logx.proc.stderr')" value="stderr" />
      </el-select>
      <el-input v-model="keyword" :placeholder="t('docker.container.logs.filter')" clearable :prefix-icon="Search" class="b-search" :aria-label="t('docker.container.logs.filter')" />
      <el-checkbox v-model="timestamps">{{ t('docker.container.logs.timestamps') }}</el-checkbox>
      <el-checkbox v-model="wrap">{{ t('logx.view.wrap') }}</el-checkbox>
      <el-checkbox v-model="auto">{{ t('docker.container.logs.autoRefresh') }}</el-checkbox>
      <div class="b-ops">
        <el-button :icon="RefreshCw" :loading="loading" @click="load">{{ t('common.refresh') }}</el-button>
        <el-button :icon="ArrowDownToLine" @click="toBottom">{{ t('docker.container.logs.toBottom') }}</el-button>
        <el-button :icon="Copy" :disabled="!shown.length" @click="copy">{{ t('common.copy') }}</el-button>
        <el-button :icon="Download" :disabled="!shown.length" data-test="proc-download" @click="download">{{ t('logx.export.download') }}</el-button>
      </div>
    </div>
    <!-- 容器已退出：退出码、内存不足、重启次数与退出时间，下面就是退出前的最后几行 -->
    <el-alert v-if="exitNote" :type="state?.exitCode === 0 && !state?.oomKilled ? 'info' : 'warning'" :closable="false" show-icon :title="exitNote" class="tip" data-test="proc-exit" />
    <div v-if="error" class="err">{{ error }}</div>
    <div ref="box" :class="['box', 'mono', { nowrap: !wrap }]" data-test="proc-box">
      <div v-if="!shown.length" class="empty">{{ loading && !loaded ? t('logx.empty.loading') : t('docker.container.logs.noLogs') }}</div>
      <div v-for="(l, i) in shown" :key="i" :class="['pl', { err: l.stream === 'stderr' }]" :title="l.stream === 'stderr' ? t('logx.proc.stderr') : undefined">
        <span v-if="timestamps && l.time" class="pt" :title="l.time">{{ formatTime(l.time, { ms: true }) }}</span>
        <span v-if="l.service" class="ps">{{ l.service }}</span>
        <span v-if="l.stream === 'stderr'" class="pe">{{ t('logx.proc.stderrShort') }}</span>
        <span class="px">
          <span v-for="(sg, j) in l.segs" :key="j" :class="[sg.fg, { b: sg.bold }]">{{ sg.text }}</span>
        </span>
        <button v-if="l.json !== undefined" type="button" class="jb" :aria-expanded="open.has(l.key)" @click="toggle(l.key)">JSON</button>
        <pre v-if="l.json !== undefined && open.has(l.key)" class="pj">{{ prettyJSON(l.json) }}</pre>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowDownToLine, Copy, Download, RefreshCw, Search } from 'lucide-vue-next'
import { errorText } from '../api'
import { copyText } from '../composables/useClipboard'
import { usePolling } from '../composables/usePolling'
import { parseAnsi, stripAnsi, type AnsiSegment } from '../ansi'
import { extractJSON, formatTime } from '../logRows'
import { prettyJSON, exportFileName } from '../logCopy'
import type { ProcLine, ProcResult, ProcState } from '../procLog'

// fetch 按最近行数（与服务）读取日志；name 用于下载文件名
// active 为查看器当前可见（如抽屉里的日志标签），隐藏时暂停自动刷新，默认可见
const props = withDefaults(defineProps<{ fetch: (tail: number, service: string) => Promise<ProcResult>; name: string; active?: boolean }>(), { active: true })
const { t } = useI18n()

const tail = ref(300)
const service = ref('')
const services = ref<string[] | null>(null)
const stream = ref('')
const keyword = ref('')
const timestamps = ref(true)
const wrap = ref(true)
const auto = ref(false)
const loading = ref(false)
const loaded = ref(false)
const error = ref('')
const lines = ref<(ProcLine & { key: string; segs: AnsiSegment[]; plain: string; json: unknown })[]>([])
const state = ref<ProcState | null>(null)
const box = ref<HTMLElement>()
// 已展开 JSON 的行，按时间、输出流与原文记录：改筛选、自动刷新后仍展开同一行
const open = reactive(new Set<string>())
const { start: startPolling, stop: stopPolling } = usePolling(() => load(), 3000)

const shown = computed(() => {
  const k = keyword.value.trim().toLowerCase()
  return lines.value.filter((l) => (!stream.value || l.stream === stream.value) && (!k || l.plain.toLowerCase().includes(k) || (l.service ?? '').toLowerCase().includes(k)))
})

// exitNote 容器已退出时说明退出码、是否因内存不足被终止、重启次数与退出时间
const exitNote = computed(() => {
  const s = state.value
  if (!s || s.running || !s.finishedAt) {
    return ''
  }
  const parts = [t('logx.proc.exited', { time: formatTime(s.finishedAt, { date: true }), code: s.exitCode })]
  if (s.oomKilled) {
    parts.push(t('logx.proc.oom'))
  }
  if (s.restartCount > 0) {
    parts.push(t('logx.proc.restarts', { n: s.restartCount }))
  }
  if (s.error) {
    parts.push(s.error)
  }
  parts.push(t('logx.proc.lastLines', { n: lines.value.length }))
  return parts.join(t('logx.listSep'))
})

async function load() {
  loading.value = true
  try {
    const el = box.value
    // 停在底部时刷新后继续跟随
    const atBottom = !el || el.scrollHeight - el.scrollTop - el.clientHeight < 40
    const r = await props.fetch(tail.value, service.value)
    lines.value = (r.lines ?? []).map((l) => {
      const plain = stripAnsi(l.text)
      return { ...l, key: `${l.time}\u0000${l.stream}\u0000${l.service ?? ''}\u0000${l.text}`, segs: parseAnsi(l.text), plain, json: plain.includes('{') ? extractJSON(plain) : undefined }
    })
    state.value = r.state ?? null
    if (r.services) {
      services.value = r.services
    }
    // 只保留仍在本次结果里的展开行
    const keep = new Set(lines.value.map((l) => l.key))
    for (const k of [...open]) {
      if (!keep.has(k)) {
        open.delete(k)
      }
    }
    error.value = ''
    loaded.value = true
    if (atBottom) {
      await nextTick()
      toBottom()
    }
  } catch (e) {
    error.value = errorText(e)
    auto.value = false
  } finally {
    loading.value = false
  }
}

function toBottom() {
  box.value?.scrollTo({ top: box.value.scrollHeight })
}

function toggle(k: string) {
  if (open.has(k)) {
    open.delete(k)
  } else {
    open.add(k)
  }
}

// asText 当前显示的日志（已按输出流、服务与关键词筛选）的纯文本：去掉 ANSI，保留时间、服务与输出流
function asText(): string {
  return shown.value.map((l) => [l.time, l.service ? `[${l.service}]` : '', l.stream === 'stderr' ? 'stderr' : '', l.plain].filter(Boolean).join(' ')).join('\n')
}

function copy() {
  void copyText(asText(), { el: box.value })
}

function download() {
  const blob = new Blob([asText() + '\n'], { type: 'text/plain;charset=utf-8' })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = exportFileName(props.name, 'txt', false)
  document.body.appendChild(a)
  a.click()
  a.remove()
  window.setTimeout(() => URL.revokeObjectURL(a.href), 10000)
}

// 只在开启自动刷新且可见时轮询；回到前台立即刷新一次
watch(
  () => auto.value && props.active,
  (on, was) => {
    stopPolling()
    if (on) {
      if (was === false) {
        void load()
      }
      startPolling()
    }
  },
)

onMounted(load)
defineExpose({ load })
</script>

<style scoped>
.bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3) var(--g-space-5);
  margin-bottom: var(--g-space-4);
}
.b-tail,
.b-stream {
  width: 140px;
}
.b-svc {
  width: 180px;
}
.b-search {
  width: 180px;
}
.b-ops {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  margin-left: auto;
}
.b-ops .el-button + .el-button {
  margin-left: 0;
}
.tip {
  margin-bottom: var(--g-space-3);
}
.err {
  margin-bottom: var(--g-space-3);
  color: var(--g-text-danger);
  font-size: var(--g-fs-sm);
}
.box {
  height: 56vh;
  min-height: 240px;
  overflow: auto;
  padding: var(--g-space-4);
  font-size: var(--g-fs-sm);
  line-height: 1.5;
  background: var(--el-fill-color-lighter);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
}
.pl {
  white-space: pre-wrap;
  word-break: break-word;
  overflow-wrap: anywhere;
  padding-left: var(--g-space-2);
  border-left: 2px solid transparent;
  content-visibility: auto;
  contain-intrinsic-size: auto 19px;
}
.nowrap .pl {
  white-space: pre;
  word-break: normal;
  overflow-wrap: normal;
  width: max-content;
  min-width: 100%;
}
.pl.err {
  border-left-color: var(--el-color-danger);
  background: color-mix(in srgb, var(--el-color-danger) 6%, transparent);
}
.pt {
  margin-right: var(--g-space-3);
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
}
.ps {
  margin-right: var(--g-space-2);
  color: var(--gately-accent);
  font-weight: 500;
}
.pe {
  margin-right: var(--g-space-2);
  padding: 0 var(--g-space-1);
  border-radius: var(--g-radius-xs);
  background: var(--el-color-danger-light-9);
  color: var(--g-text-danger);
  font-size: var(--g-fs-xs);
}
.jb {
  margin-left: var(--g-space-2);
  padding: 0 var(--g-space-1);
  border: 1px solid var(--el-border-color);
  border-radius: var(--g-radius-xs);
  background: transparent;
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-xs);
  cursor: pointer;
}
.pj {
  margin: var(--g-space-1) 0 var(--g-space-2);
  padding: var(--g-space-2) var(--g-space-3);
  border-radius: var(--g-radius-xs);
  background: var(--el-fill-color);
  white-space: pre-wrap;
}
.empty {
  color: var(--el-text-color-secondary);
}
.b {
  font-weight: 700;
}
/* ANSI 颜色映射到主题色，暗色与各色系下保持可读 */
.ansi-red,
.ansi-bright-red {
  color: var(--g-text-danger);
}
.ansi-green,
.ansi-bright-green {
  color: var(--g-text-success);
}
.ansi-yellow,
.ansi-bright-yellow {
  color: var(--g-text-warning);
}
.ansi-blue,
.ansi-bright-blue,
.ansi-cyan,
.ansi-bright-cyan {
  color: var(--g-text-primary);
}
.ansi-magenta,
.ansi-bright-magenta {
  color: var(--g-chart-2, var(--g-text-primary));
}
.ansi-black,
.ansi-bright-black,
.ansi-white,
.ansi-bright-white {
  color: var(--el-text-color-secondary);
}
@media (max-width: 767.98px) {
  .b-tail,
  .b-stream,
  .b-svc,
  .b-search {
    flex: 1 1 120px;
    width: auto;
  }
  .b-ops {
    width: 100%;
    margin-left: 0;
  }
  .b-ops .el-button {
    flex: 1;
    min-height: 40px;
  }
  .box {
    height: calc(100dvh - 380px);
    padding: var(--g-space-2) var(--g-space-3);
    font-size: var(--g-fs-xs);
  }
}
</style>

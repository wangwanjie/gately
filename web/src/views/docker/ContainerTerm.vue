<template>
  <!-- 容器内终端：xterm + exec WebSocket。同一抽屉内切到日志、监控再回来仍是同一个 Shell：隐藏时只停止键盘转发，不断开连接。
       输入件与 Web 终端共用（字号偏好、按键栏、粘贴面板、修饰键序列），连接语义各自负责：容器终端保留 Shell/用户选项与断开 -->
  <div class="ct-term" :class="{ 'kb-open': kbLayout, 'is-full': fullscreen }" :style="kbStyle">
    <!-- 手机键盘弹出时收起 Shell 选项，只保留容器名与断开入口 -->
    <div v-if="kbLayout" class="kb-head">
      <span class="kb-name">{{ name }}</span>
      <StatusBadge v-bind="badge" />
      <el-button v-if="status === 'connected'" size="small" :icon="Unplug" @click="disconnect">{{ t('docker.container.term.disconnect') }}</el-button>
    </div>
    <div v-else class="opts">
      <el-select v-model="shell" allow-create filterable default-first-option class="o-shell" :disabled="live" :aria-label="t('dockerUx.term.shell')">
        <el-option label="/bin/sh" value="/bin/sh" />
        <el-option label="/bin/bash" value="/bin/bash" />
        <el-option label="/bin/ash" value="/bin/ash" />
      </el-select>
      <el-input v-model="user" :placeholder="t('docker.container.term.userPlaceholder')" class="o-user" :disabled="live" />
      <el-button v-if="status === 'connected'" :icon="Unplug" data-testid="term-disconnect" @click="disconnect">{{ t('docker.container.term.disconnect') }}</el-button>
      <el-button v-else type="primary" :icon="Plug" data-testid="term-connect" :loading="status === 'connecting'" :disabled="!canConnect(status)" @click="connect">{{ connectText }}</el-button>
      <StatusBadge v-bind="badge" class="o-state" data-testid="term-status" />
      <!-- 桌面：查找、字号与抽屉全屏 -->
      <div v-if="!isMobile" class="o-tools">
        <el-button text :icon="Search" :aria-label="t('dockerUx.term.find')" :title="t('dockerUx.term.find')" @click="toggleFind" />
        <el-button text :icon="AArrowDown" :aria-label="t('dockerUx.term.fontSmaller')" :title="t('dockerUx.term.fontSmaller')" @click="decFont" />
        <span class="o-font">{{ fontSize }}</span>
        <el-button text :icon="AArrowUp" :aria-label="t('dockerUx.term.fontLarger')" :title="t('dockerUx.term.fontLarger')" @click="incFont" />
        <el-button text :icon="ClipboardPaste" :aria-label="t('dockerUx.term.paste')" :title="t('dockerUx.term.paste')" :disabled="status !== 'connected'" @click="pasteFromClipboard" />
        <el-button text :icon="fullscreen ? Minimize2 : Maximize2" :aria-label="fullscreen ? t('dockerUx.term.exitFullscreen') : t('dockerUx.term.fullscreen')" :title="fullscreen ? t('dockerUx.term.exitFullscreen') : t('dockerUx.term.fullscreen')" @click="emit('fullscreen', !fullscreen)" />
      </div>
    </div>
    <!-- 查找：无结果在查找栏内提示，不逐字弹消息 -->
    <div v-if="findOpen" class="find">
      <el-input ref="findInput" v-model="findText" size="small" :placeholder="t('dockerUx.term.find')" class="find-input" @keydown.enter.exact.prevent="findNext" @keydown.shift.enter.prevent="findPrev" @keydown.esc.prevent="closeFind" />
      <el-button size="small" text :icon="ChevronUp" :aria-label="t('dockerUx.term.findPrev')" @click="findPrev" />
      <el-button size="small" text :icon="ChevronDown" :aria-label="t('dockerUx.term.findNext')" @click="findNext" />
      <span v-if="findMiss" class="find-miss" role="status">{{ t('dockerUx.term.findNone') }}</span>
      <el-button size="small" text :icon="X" :aria-label="t('common.close')" @click="closeFind" />
    </div>
    <!-- 连接失败（如容器里没有所选 Shell）时保留错误摘要，可改 Shell 或用户后手动重试 -->
    <div v-if="status === 'failed' && errorText" class="t-err" role="alert">{{ errorText }}</div>
    <div v-if="status === 'frozen'" class="t-err" role="alert">{{ frozenText }}</div>
    <div class="term-box" :style="{ background: bg }">
      <div ref="el" class="term-pane"></div>
    </div>
    <MobileKeybar
      v-if="isMobile"
      :ctrl="mods.ctrl"
      :alt="mods.alt"
      :keyboard-open="keyboardOpen"
      :shortcuts="false"
      @key="onKey"
      @text="(s: string) => sendInput(s)"
      @toggle-ctrl="mods.ctrl = !mods.ctrl"
      @toggle-alt="mods.alt = !mods.alt"
      @keyboard="toggleKeyboard"
      @paste="pasteFromClipboard"
    />
    <PasteSheet v-model="pasteSheet" :is-mobile="isMobile" :manual="pasteManual" @send="(text: string) => sendPaste(text)" />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessageBox } from 'element-plus'
import { AArrowDown, AArrowUp, ChevronDown, ChevronUp, ClipboardPaste, Maximize2, Minimize2, Plug, Search, Unplug, X } from 'lucide-vue-next'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { SearchAddon } from '@xterm/addon-search'
import '@xterm/xterm/css/xterm.css'
import StatusBadge from '../../components/StatusBadge.vue'
import { useIsMobile } from '../../composables/useIsMobile'
import MobileKeybar from '../../components/terminal/MobileKeybar.vue'
import PasteSheet from '../../components/terminal/PasteSheet.vue'
import { readClipboardText, sanitizePaste } from '../../components/terminal/clipboard'
import { attachAndroidImeFix } from '../../components/terminal/androidIme'
import { useTermPrefs } from '../../components/terminal/prefs'
import { keySequence, type KeyName } from '../../components/terminal/terminalKeys'
import { findTheme } from '../../components/terminal/themes'
import { useVisualViewport } from '../../components/terminal/useVisualViewport'
import { applyMods, pasteLines } from './termInput'
import { canConnect, closedAsFailure, createGeneration, errorSummary, isLive, nextStatus, type ExecEvent, type ExecStatus } from './execSession'

const { t } = useI18n()

// active 为终端标签当前可见；frozen 为容器已停止（stopped）或已消失（gone）时的冻结原因；
// name 为容器名（手机键盘弹出时的紧凑标题）；fullscreen 为详情抽屉当前是否全屏
const props = withDefaults(defineProps<{ containerId: string; active?: boolean; frozen?: '' | 'gone' | 'stopped'; name?: string; fullscreen?: boolean }>(), { active: true, frozen: '', name: '', fullscreen: false })
const emit = defineEmits<{ fullscreen: [v: boolean] }>()
const isMobile = useIsMobile()
// 配色与字号沿用终端页的偏好（默认跟随界面主题）
const { themeName, fontSize, incFont, decFont } = useTermPrefs()
const vv = useVisualViewport()
const termTheme = computed(() => findTheme(themeName.value).theme)
const bg = computed(() => termTheme.value.background ?? '#1d1f21')

const el = ref<HTMLElement>()
const shell = ref('/bin/sh')
const user = ref('')
const status = ref<ExecStatus>('idle')
const errorText = ref('')
// mods 为按键栏上的 Ctrl/Alt：只作用于当前终端的下一次输入，切页、失焦、断开时立即复位
const mods = reactive({ ctrl: false, alt: false })
const pasteSheet = ref(false)
const pasteManual = ref(false)
const findOpen = ref(false)
const findText = ref('')
const findMiss = ref(false)
const findInput = ref<{ focus: () => void }>()
// termFocused 为 xterm 输入框持有焦点；手机上据此与可视视口判断软键盘
const termFocused = ref(false)
const live = computed(() => isLive(status.value))
let term: Terminal | undefined
let ws: WebSocket | undefined
let observer: ResizeObserver | undefined
let fitTimer: number | undefined
const fit = new FitAddon()
const search = new SearchAddon()
// 实例代次：旧套接字的迟到回调核对代次后丢弃
const gen = createGeneration()

function dispatch(ev: ExecEvent) {
  status.value = nextStatus(status.value, ev)
}

const badge = computed<{ type: 'running' | 'off' | 'warn' | 'pending' | 'error' | 'info'; text: string }>(() => {
  switch (status.value) {
    case 'connecting':
      return { type: 'pending', text: t('dockerUx.term.connecting') }
    case 'connected':
      return { type: 'running', text: t('dockerUx.term.connected') }
    case 'failed':
      return { type: 'error', text: t('dockerUx.term.failed') }
    case 'frozen':
      return { type: 'warn', text: t('dockerUx.term.frozen') }
    case 'idle':
      return { type: 'off', text: t('dockerUx.term.idle') }
    default:
      return { type: 'off', text: t('dockerUx.term.closed') }
  }
})

// 用户主动断开后显示「新建终端」，意外断开或失败显示「重新连接」
const connectText = computed(() => {
  if (status.value === 'userClosed') {
    return t('dockerUx.term.newSession')
  }
  if (status.value === 'closed' || status.value === 'failed') {
    return t('dockerUx.term.reconnect')
  }
  return t('docker.container.term.connect')
})

const frozenText = computed(() => (props.frozen === 'gone' ? t('dockerUx.term.frozenGone') : t('dockerUx.term.frozenStopped')))

function send(msg: object) {
  if (ws?.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify(msg))
  }
}

// resetMods 复位修饰键
function resetMods() {
  mods.ctrl = false
  mods.alt = false
}

// sendInput 转发一次输入：隐藏或未连接时不转发；修饰键只作用于这一次的单个字符
function sendInput(d: string) {
  if (!props.active || status.value !== 'connected') {
    return
  }
  const r = applyMods(d, mods)
  if (r.reset) {
    resetMods()
  }
  send({ t: 'i', d: r.out })
}

// onKey 按键栏的功能键：按终端当前的光标模式与修饰键生成序列
function onKey(k: KeyName) {
  if (!term) {
    return
  }
  const seq = keySequence(k, { appCursor: !!term.modes.applicationCursorKeysMode, ctrl: mods.ctrl, alt: mods.alt })
  resetMods()
  if (props.active && status.value === 'connected') {
    send({ t: 'i', d: seq })
  }
  term.focus()
}

// keyboardOpen 不支持 visualViewport 时退化为按终端输入框焦点判断
const keyboardOpen = computed(() => (vv.supported ? vv.keyboardOpen.value : termFocused.value))
// kbLayout 手机软键盘弹出且终端持有焦点：终端区域跟随可视视口，收起 Shell 选项
const kbLayout = computed(() => isMobile.value && props.active && termFocused.value && keyboardOpen.value)
const kbStyle = computed(() => (kbLayout.value && vv.supported && vv.height.value > 0 ? { top: vv.top.value + 'px', height: vv.height.value + 'px' } : {}))

// toggleKeyboard 键盘已弹出则收起，否则呼出（需在点击手势中调用，iOS 才会弹键盘）
function toggleKeyboard() {
  if (keyboardOpen.value && termFocused.value) {
    ;(document.activeElement as HTMLElement | null)?.blur()
    return
  }
  ;(document.activeElement as HTMLElement | null)?.blur()
  term?.focus()
}

// pasteFromClipboard 工具栏或按键栏的粘贴：读到系统剪贴板就直接粘贴，读不到（HTTP、被拒绝）时打开手动粘贴面板
async function pasteFromClipboard() {
  if (status.value !== 'connected') {
    return
  }
  const target = gen.current()
  const text = await readClipboardText()
  // 读剪贴板期间连接已更换或断开：放弃，不向新连接发送
  if (!gen.isCurrent(target) || status.value !== 'connected') {
    return
  }
  if (text) {
    await sendPaste(text, target)
    return
  }
  pasteManual.value = text === null
  pasteSheet.value = true
}

// sendPaste 多行内容且远端没有开启括号粘贴时先确认（每一行都可能被当作命令执行）；确认时再次核对连接代次。
// 容器终端不记录粘贴内容
async function sendPaste(raw: string, target = gen.current()) {
  const text = sanitizePaste(raw)
  if (!text || !term) {
    return
  }
  const lines = pasteLines(text)
  if (lines > 1 && !term.modes.bracketedPasteMode) {
    try {
      await ElMessageBox.confirm(t('terminal.msg.multilineConfirm', { count: lines }), t('terminal.msg.multilineTitle'), { type: 'warning', confirmButtonText: t('terminal.msg.multilinePaste') })
    } catch {
      return
    }
  }
  if (!gen.isCurrent(target) || status.value !== 'connected' || !term) {
    return
  }
  pasteSheet.value = false
  resetMods()
  // term.paste 会按括号粘贴模式包裹，并经 onData 发出一次
  term.paste(text)
  term.focus()
}

function toggleFind() {
  findOpen.value = !findOpen.value
  findMiss.value = false
  if (findOpen.value) {
    nextTick(() => findInput.value?.focus())
  } else {
    closeFind()
  }
}

function closeFind() {
  findOpen.value = false
  findMiss.value = false
  search.clearDecorations()
  term?.clearSelection()
  term?.focus()
}

function findNext() {
  findMiss.value = !!findText.value && !search.findNext(findText.value, { incremental: false })
}

function findPrev() {
  findMiss.value = !!findText.value && !search.findPrevious(findText.value)
}

// doFit 按容器实际尺寸重排；隐藏（零尺寸）时跳过，回到前台再由 active 监听补一次
function doFit() {
  window.clearTimeout(fitTimer)
  fitTimer = window.setTimeout(() => {
    if (!props.active || !el.value || el.value.clientWidth === 0) {
      return
    }
    try {
      fit.fit()
    } catch {
      // 容器尚未可见时忽略
    }
  }, 60)
}

function disconnect() {
  resetMods()
  dispatch('userClose')
  const s = ws
  ws = undefined
  gen.invalidate()
  s?.close()
  term?.write(`\r\n\x1b[90m${t('docker.container.term.closed')}\x1b[0m\r\n`)
}

function connect() {
  if (!term || !canConnect(status.value)) {
    return
  }
  dispatch('connect')
  errorText.value = ''
  const g = gen.next()
  term.reset()
  // 每次连接都是一个新的 Shell：浏览器刷新、断开后重连都不会回到原来的会话
  term.write(`\x1b[90m${t('dockerUx.term.newSessionLine')}\x1b[0m\r\n`)
  doFit()
  const proto = location.protocol === 'https:' ? 'wss' : 'ws'
  const q = new URLSearchParams({ cmd: shell.value || '/bin/sh', cols: String(term.cols), rows: String(term.rows) })
  if (user.value.trim()) {
    q.set('user', user.value.trim())
  }
  const sock = new WebSocket(`${proto}://${location.host}/api/docker/containers/${props.containerId}/exec?${q.toString()}`)
  ws = sock
  sock.binaryType = 'arraybuffer'
  // 记录打开时间、是否收到服务端说明与开头一段输出，用于判断「连上后立即被关闭」的失败原因
  let openedAt = 0
  let notice = false
  let head = ''
  const decoder = new TextDecoder()
  sock.onopen = () => {
    if (!gen.isCurrent(g)) {
      return
    }
    openedAt = Date.now()
    dispatch('open')
    send({ t: 'r', c: term!.cols, r: term!.rows })
    if (props.active) {
      term?.focus()
    }
  }
  sock.onmessage = (ev) => {
    if (!gen.isCurrent(g)) {
      return
    }
    if (typeof ev.data === 'string') {
      try {
        const m = JSON.parse(ev.data)
        // 服务端的说明（如 exec 失败原因）同时记为错误摘要，连接失败时显示在终端上方
        notice = true
        errorText.value = String(m.d ?? '')
        term?.write(`\r\n\x1b[33m[Gately] ${m.d}\x1b[0m\r\n`)
      } catch {
        term?.write(ev.data)
      }
      return
    }
    const bytes = new Uint8Array(ev.data)
    if (head.length < 2048) {
      head += decoder.decode(bytes, { stream: true })
    }
    term?.write(bytes)
  }
  sock.onclose = () => {
    if (!gen.isCurrent(g)) {
      return
    }
    ws = undefined
    const was = status.value
    if (was === 'connected' && closedAsFailure(openedAt, Date.now(), notice)) {
      if (!errorText.value) {
        errorText.value = errorSummary(head) || t('docker.container.term.failed')
      }
      dispatch('fail')
      return
    }
    dispatch('close')
    if (was === 'connected') {
      term?.write(`\r\n\x1b[90m${t('docker.container.term.closed')}\x1b[0m\r\n`)
    }
  }
  sock.onerror = () => {
    if (!gen.isCurrent(g)) {
      return
    }
    if (status.value === 'connecting' && !errorText.value) {
      errorText.value = t('docker.container.term.failed')
    }
    term?.write(`\r\n\x1b[31m${t('docker.container.term.failed')}\x1b[0m\r\n`)
  }
}

// freeze 容器停止或更换后冻结输入，并关闭仍在的连接
function freeze() {
  if (status.value === 'idle' || status.value === 'userClosed' || status.value === 'frozen') {
    return
  }
  dispatch('freeze')
  const s = ws
  ws = undefined
  gen.invalidate()
  s?.close()
}

// 解除 Android 输入法去重监听
let detachAndroidIme: () => void = () => undefined

onMounted(() => {
  term = new Terminal({
    cursorBlink: true,
    fontSize: fontSize.value,
    fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace',
    theme: termTheme.value,
  })
  term.loadAddon(fit)
  term.loadAddon(search)
  term.open(el.value!)
  el.value!.addEventListener('focusin', onFocusIn)
  el.value!.addEventListener('focusout', onFocusOut)
  doFit()
  term.onData((d) => sendInput(d))
  // Android 输入法同一任务周期内的连续按键会被 xterm 重复发送，这里接管去重
  detachAndroidIme = attachAndroidImeFix(term)
  term.onResize(({ cols, rows }) => send({ t: 'r', c: cols, r: rows }))
  observer = new ResizeObserver(() => doFit())
  observer.observe(el.value!)
  window.addEventListener('orientationchange', doFit)
  // 首次明确进入终端标签时才挂载本组件，此时自动连接一次
  if (!props.frozen) {
    connect()
  }
})

// 失焦时复位修饰键，避免残留到下一次输入
function onFocusIn() {
  termFocused.value = true
}
function onFocusOut() {
  termFocused.value = false
  resetMods()
}

// 字号与 Web 终端共用偏好，变化后重排
watch(fontSize, (v) => {
  if (term) {
    term.options.fontSize = v
    doFit()
  }
})

// 全屏切换、键盘弹出收起后按新尺寸重排
watch([() => props.fullscreen, kbLayout], () => doFit())

// 隐藏时释放焦点、复位修饰键；回到前台按实际尺寸重排一次并聚焦
watch(
  () => props.active,
  (v) => {
    resetMods()
    if (v) {
      doFit()
      if (status.value === 'connected') {
        window.setTimeout(() => term?.focus(), 80)
      }
    } else {
      term?.blur()
    }
  },
)

watch(
  () => props.frozen,
  (v) => {
    if (v) {
      freeze()
    } else {
      // 容器恢复运行：解除冻结，显示「重新连接」，不自动连接
      dispatch('thaw')
    }
  },
  { immediate: true },
)

watch(termTheme, (th) => {
  if (term) {
    term.options.theme = th
  }
})

onBeforeUnmount(() => {
  el.value?.removeEventListener('focusin', onFocusIn)
  el.value?.removeEventListener('focusout', onFocusOut)
  window.removeEventListener('orientationchange', doFit)
  window.clearTimeout(fitTimer)
  observer?.disconnect()
  gen.invalidate()
  const s = ws
  ws = undefined
  s?.close()
  detachAndroidIme()
  term?.dispose()
  term = undefined
})

// status 供详情抽屉判断关闭前是否需要提示「将断开容器终端」；mods 供测试检查修饰键复位
defineExpose({ status, disconnect, mods })
</script>

<style scoped>
.ct-term {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-3);
  min-width: 0;
}
.opts {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.opts .el-button + .el-button {
  margin-left: 0;
}
.o-shell {
  width: 150px;
}
.o-user {
  width: 150px;
}
.o-state {
  align-self: center;
}
.o-tools {
  display: flex;
  align-items: center;
  gap: var(--g-space-1);
  margin-left: auto;
}
.o-tools .el-button + .el-button {
  margin-left: 0;
}
.o-font {
  min-width: 2em;
  text-align: center;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
}
.find {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
}
.find .el-button + .el-button {
  margin-left: 0;
}
.find-input {
  width: 220px;
}
.find-miss {
  font-size: var(--g-fs-sm);
  color: var(--el-color-warning);
}
.kb-head {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  min-width: 0;
}
.kb-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  font-weight: 600;
}
.t-err {
  font-size: var(--g-fs-sm);
  color: var(--el-color-danger);
  word-break: break-all;
}
.term-box {
  height: 56vh;
  min-height: 260px;
  border-radius: var(--g-radius-sm);
  overflow: hidden;
}
.term-pane {
  height: 100%;
  width: 100%;
  padding: var(--g-space-2);
  box-sizing: border-box;
}
/* 抽屉全屏：终端占满剩余高度 */
.is-full .term-box {
  height: calc(100dvh - 220px);
}
/* 手机软键盘弹出：终端区域固定在可视视口内，末行、光标与按键栏同时可见 */
.ct-term.kb-open {
  position: fixed;
  inset: 0;
  z-index: 3000;
  padding: var(--g-space-3) var(--g-space-3) 0;
  background: var(--el-bg-color);
  box-sizing: border-box;
}
.kb-open .term-box {
  flex: 1 1 auto;
  height: auto;
  min-height: 0;
}
@media (max-width: 767.98px) {
  .term-box {
    height: calc(100dvh - 330px);
    min-height: 200px;
  }
  .o-shell,
  .o-user {
    flex: 1 1 120px;
    width: auto;
  }
  .opts :deep(input) {
    font-size: var(--g-fs-lg);
  }
}
</style>

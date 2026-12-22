<template>
  <!-- 容器内终端：xterm + exec WebSocket，移动端提供特殊键工具栏。
       同一抽屉内切到日志、监控再回来仍是同一个 Shell：隐藏时只停止键盘转发，不断开连接 -->
  <div class="ct-term">
    <div class="opts">
      <el-select v-model="shell" allow-create filterable default-first-option class="o-shell" :disabled="live" :aria-label="t('dockerUx.term.shell')">
        <el-option label="/bin/sh" value="/bin/sh" />
        <el-option label="/bin/bash" value="/bin/bash" />
        <el-option label="/bin/ash" value="/bin/ash" />
      </el-select>
      <el-input v-model="user" :placeholder="t('docker.container.term.userPlaceholder')" class="o-user" :disabled="live" />
      <el-button v-if="status === 'connected'" :icon="Unplug" data-testid="term-disconnect" @click="disconnect">{{ t('docker.container.term.disconnect') }}</el-button>
      <el-button v-else type="primary" :icon="Plug" data-testid="term-connect" :loading="status === 'connecting'" :disabled="!canConnect(status)" @click="connect">{{ connectText }}</el-button>
      <StatusBadge v-bind="badge" class="o-state" data-testid="term-status" />
    </div>
    <!-- 连接失败（如容器里没有所选 Shell）时保留错误摘要，可改 Shell 或用户后手动重试 -->
    <div v-if="status === 'failed' && errorText" class="t-err" role="alert">{{ errorText }}</div>
    <div v-if="status === 'frozen'" class="t-err" role="alert">{{ frozenText }}</div>
    <div class="term-box" :style="{ background: bg }">
      <div ref="el" class="term-pane"></div>
    </div>
    <div v-if="isMobile" class="keys">
      <button v-for="k in keys" :key="k.label" type="button" class="key" :class="{ on: k.sticky && ctrl }" @pointerdown.prevent @click="press(k)">{{ k.label }}</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Plug, Unplug } from 'lucide-vue-next'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'
import StatusBadge from '../../components/StatusBadge.vue'
import { useIsMobile } from '../../composables/useIsMobile'
import { useTermPrefs } from '../../components/terminal/prefs'
import { findTheme } from '../../components/terminal/themes'
import { canConnect, closedAsFailure, createGeneration, errorSummary, isLive, nextStatus, type ExecEvent, type ExecStatus } from './execSession'

const { t } = useI18n()

// active 为终端标签当前可见；frozen 为容器已停止（stopped）或已消失（gone）时的冻结原因
const props = withDefaults(defineProps<{ containerId: string; active?: boolean; frozen?: '' | 'gone' | 'stopped' }>(), { active: true, frozen: '' })
const isMobile = useIsMobile()
// 配色沿用终端页的偏好（默认跟随界面主题）
const { themeName } = useTermPrefs()
const termTheme = computed(() => findTheme(themeName.value).theme)
const bg = computed(() => termTheme.value.background ?? '#1d1f21')

const el = ref<HTMLElement>()
const shell = ref('/bin/sh')
const user = ref('')
const status = ref<ExecStatus>('idle')
const errorText = ref('')
const ctrl = ref(false)
const live = computed(() => isLive(status.value))
let term: Terminal | undefined
let ws: WebSocket | undefined
let observer: ResizeObserver | undefined
let fitTimer: number | undefined
const fit = new FitAddon()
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

interface Key {
  label: string
  seq?: string
  sticky?: boolean
}

// 移动端软键盘缺少的常用按键
const keys: Key[] = [
  { label: 'Esc', seq: '\x1b' },
  { label: 'Tab', seq: '\t' },
  { label: 'Ctrl', sticky: true },
  { label: '↑', seq: '\x1b[A' },
  { label: '↓', seq: '\x1b[B' },
  { label: '←', seq: '\x1b[D' },
  { label: '→', seq: '\x1b[C' },
  { label: '|', seq: '|' },
  { label: '/', seq: '/' },
  { label: '-', seq: '-' },
  { label: '~', seq: '~' },
  { label: '.', seq: '.' },
  { label: 'Home', seq: '\x1b[H' },
  { label: 'End', seq: '\x1b[F' },
  { label: '^C', seq: '\x03' },
  { label: '^D', seq: '\x04' },
]

function send(msg: object) {
  if (ws?.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify(msg))
  }
}

function press(k: Key) {
  if (k.sticky) {
    ctrl.value = !ctrl.value
    term?.focus()
    return
  }
  if (k.seq) {
    sendInput(k.seq)
  }
  term?.focus()
}

// Ctrl 粘滞：下一次输入的单个字符转换为控制字符。隐藏或冻结时不转发任何输入
function sendInput(d: string) {
  if (!props.active || status.value !== 'connected') {
    return
  }
  if (ctrl.value && d.length === 1) {
    const c = d.toUpperCase().charCodeAt(0)
    ctrl.value = false
    if (c >= 64 && c <= 95) {
      send({ t: 'i', d: String.fromCharCode(c - 64) })
      return
    }
  }
  send({ t: 'i', d })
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

onMounted(() => {
  term = new Terminal({
    cursorBlink: true,
    fontSize: isMobile.value ? 12 : 13,
    fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace',
    theme: termTheme.value,
  })
  term.loadAddon(fit)
  term.open(el.value!)
  doFit()
  term.onData((d) => sendInput(d))
  term.onResize(({ cols, rows }) => send({ t: 'r', c: cols, r: rows }))
  observer = new ResizeObserver(() => doFit())
  observer.observe(el.value!)
  window.addEventListener('orientationchange', doFit)
  // 首次明确进入终端标签时才挂载本组件，此时自动连接一次
  if (!props.frozen) {
    connect()
  }
})

// 隐藏时释放焦点、清掉粘滞的 Ctrl；回到前台按实际尺寸重排一次并聚焦
watch(
  () => props.active,
  (v) => {
    ctrl.value = false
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
  window.removeEventListener('orientationchange', doFit)
  window.clearTimeout(fitTimer)
  observer?.disconnect()
  gen.invalidate()
  const s = ws
  ws = undefined
  s?.close()
  term?.dispose()
  term = undefined
})

// status 供详情抽屉判断关闭前是否需要提示「将断开容器终端」
defineExpose({ status, disconnect })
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
.keys {
  display: grid;
  grid-template-columns: repeat(8, minmax(0, 1fr));
  gap: var(--g-space-2);
  padding-bottom: env(safe-area-inset-bottom);
}
.key {
  min-height: 40px;
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  color: var(--el-text-color-primary);
  font-size: var(--g-fs-md);
  font-family: var(--g-mono);
  padding: 0;
  touch-action: manipulation;
}
.key:active {
  background: var(--el-fill-color);
}
.key.on {
  background: var(--el-color-primary);
  border-color: var(--el-color-primary);
  color: #fff;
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

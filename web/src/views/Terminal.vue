<template>
  <div ref="rootEl" class="terminal-root" :class="{ mobile: isMobile, 'side-collapsed': sideHidden }" :style="rootStyle">
    <PageHeader v-if="!inWorkspace" :title="t('terminal.page.title')" doc="modules/terminal" :desc="t('terminal.page.desc')" :icon="SquareTerminal">
      <!-- 手机上次要操作收进「更多」，页头只留「添加连接」，避免按钮折成两行 -->
      <MoreActions v-if="isMobile" :items="headMore" />
      <template v-else>
        <el-button :icon="ListTree" @click="sessionsVisible = true">{{ t('terminal.page.sessions') }}</el-button>
        <!-- 快捷命令与终端设置的修改是写操作，只读账号不显示入口 -->
        <el-button v-if="!readonly" :icon="Zap" @click="shortcutVisible = true">{{ t('terminal.page.shortcuts') }}</el-button>
        <el-button v-if="!readonly" :icon="SlidersHorizontal" @click="settingsVisible = true">{{ t('terminal.page.settings') }}</el-button>
      </template>
      <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openEditor(null)">{{ t('terminal.page.addConn') }}</el-button>
    </PageHeader>

    <!-- 零连接：单一欢迎区，主操作添加 SSH 连接，次入口为其他连接方式 -->
    <div v-if="zeroConns" class="welcome g-card">
      <SquareTerminal :size="40" :stroke-width="1.5" class="welcome-icon" />
      <div class="welcome-title">{{ t('terminal.welcome.title') }}</div>
      <div class="meta">{{ readonly ? t('terminal.welcome.readonly') : t('terminal.welcome.desc') }}</div>
      <div v-if="!readonly" class="welcome-ops">
        <el-button type="primary" :icon="Plus" @click="openNew('ssh')">{{ t('terminal.welcome.addSsh') }}</el-button>
        <el-dropdown trigger="click" @command="(type: ConnType) => openNew(type)">
          <el-button :icon="ChevronDown">{{ t('terminal.welcome.other') }}</el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="telnet">Telnet</el-dropdown-item>
              <el-dropdown-item command="local">{{ t('termConn.editor.localShell') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </div>

    <div class="terminal-page" v-show="!zeroConns && (!inWorkspace || !isMobile) && !sideHidden">
      <div class="side">
        <!-- 手机列表页：没有打开的标签时把可继续的会话放在列表上方 -->
        <ContinueSessions v-if="isMobile && !tabs.length && continueList.length" class="m-cont" :sessions="continueList" :conns="conns" @resume="attachSession" @create="connect" />
        <button v-if="isMobile && tabs.length" class="back-banner" @click="mobileView = 'term'">
          <SquareTerminal :size="18" />{{ t('terminal.page.backToTerminal', { count: tabs.length }) }}<ChevronRight :size="16" />
        </button>
        <ConnectionList
          ref="connList"
          :conns="conns"
          :loading="connsLoading"
          :error="connsError"
          :live-keys="liveKeys"
          :readonly="readonly"
          :is-mobile="isMobile"
          :open-counts="openCounts"
          :loading-key="editorLoading"
          :active-key="activeTab?.connKey"
          @connect="connect"
          @resume="resumeConn"
          @edit="openEditor"
          @copy="openCopy"
          @sftp="openSftp"
          @quick="openQuick"
          @reload="loadConns"
        />
      </div>
    </div>

    <div
      v-show="!zeroConns && (!isMobile || inWorkspace)"
      class="workspace g-card"
      :class="{ full: fullscreen && !isMobile, 'm-full': isMobile, empty: !tabs.length, 'no-keybar': !keybarShown }"
      :style="wsStyle"
      @focusin="onFocusChange"
      @focusout="onFocusChange"
    >
      <template v-if="tabs.length">
        <div class="ws-head">
          <el-button v-if="isMobile" class="back" text :icon="ArrowLeft" :aria-label="t('terminal.page.backToList')" @click="mobileView = 'list'" />
          <!-- 桌面：连接栏可收起，收起后这里是明显的展开入口 -->
          <el-tooltip v-else :content="sideCollapsed ? t('terminal.page.showConns') : t('terminal.page.hideConns')" placement="bottom">
            <el-button class="side-toggle" text :icon="sideCollapsed ? PanelLeftOpen : PanelLeftClose" :aria-label="sideCollapsed ? t('terminal.page.showConns') : t('terminal.page.hideConns')" :aria-expanded="!sideCollapsed" @click="toggleSide" />
          </el-tooltip>
          <!-- 手机：当前会话名与序号，点开可搜索的会话列表 -->
          <button v-if="isMobile && activeTab" class="cur-btn" :aria-label="t('terminal.switcher.openLabel', { title: activeTab.title, index: activeIndex, count: tabs.length })" @click="switcherVisible = true">
            <span class="dot" :class="activeTab.status" />
            <DistinctName class="cur-name" :name="activeTab.title" :others="tabTitles" />
            <span class="cur-idx">{{ activeIndex }}/{{ tabs.length }}</span>
            <ChevronDown :size="16" class="cur-caret" />
          </button>
          <TermTabs
            v-if="!isMobile"
            :tabs="tabs"
            :active="active"
            :conns="conns"
            :split-mode="splitMode"
            :split-ids="splitIds"
            :is-mobile="isMobile"
            @select="selectTab"
            @close="closeTab"
            @command="onTabCommand"
            @add="onAddTab"
            @add-list="mobileView = 'list'"
          />
          <TermToolbar
            v-if="isMobile"
            v-model:theme-name="themeName"
            :is-mobile="isMobile"
            :sftp-enabled="sftpEnabled"
            :font-size="fontSize"
            :shortcuts="shortcuts"
            :split-mode="splitMode"
            :fullscreen="fullscreen"
            :keybar-pinned="keybarPinned"
            @action="onAction"
            @shortcut="sendShortcut"
          />
        </div>
        <div v-if="!isMobile" class="ws-tools">
          <TermToolbar
            v-model:theme-name="themeName"
            :is-mobile="isMobile"
            :sftp-enabled="sftpEnabled"
            :font-size="fontSize"
            :shortcuts="shortcuts"
            :split-mode="splitMode"
            :fullscreen="fullscreen"
            @action="onAction"
            @shortcut="sendShortcut"
          />
        </div>

        <div class="panes" :class="[splitMode && !isMobile ? 'split split-' + splitDir : 'single']">
          <div
            v-for="pt in tabs"
            v-show="isShown(pt)"
            :key="pt.id"
            class="cell"
            :class="{ focus: splitMode && !isMobile && pt.id === active }"
            @pointerdown="active = pt.id"
            @focusin="onCellFocus(pt.id)"
          >
            <div v-if="splitMode && !isMobile" class="cell-head">
              <span class="dot" :class="pt.status" />
              <DistinctName class="ellipsis" :name="pt.title" :others="tabTitles" />
              <el-button v-if="splitIds.length > 1" text size="small" :icon="X" :aria-label="t('terminal.page.leaveSplit')" @click.stop="leaveSplit(pt.id)" />
            </div>
            <div class="cell-body">
              <TermPane
                :ref="(el) => setPane(pt.id, el)"
                :conn-key="pt.connKey"
                :session-id="pt.sessionId"
                :font-size="fontSize"
                :theme-name="themeName"
                :heartbeat="settings?.heartbeatInterval ?? 30"
                :ctrl="pt.id === active && mods.ctrl"
                :alt="pt.id === active && mods.alt"
                @session="(id: string) => onSession(pt, id)"
                @status="(s: PaneStatus) => (pt.status = s)"
                @update:ctrl="(v: boolean) => (mods.ctrl = v)"
                @update:alt="(v: boolean) => (mods.alt = v)"
                @zoom="setFont"
                @paste="pasteToTerminal"
              />
            </div>
          </div>

          <div v-if="searchVisible" class="search-bar">
            <el-input ref="searchInput" v-model="searchText" size="small" :placeholder="t('terminal.page.searchPlaceholder')" clearable @input="doSearch(true)" @keyup.enter.exact="doSearch(true)" @keyup.shift.enter="doSearch(false)" @keyup.esc="closeSearch" />
            <el-button class="sb" text :icon="ChevronUp" :aria-label="t('terminal.page.prev')" @click="doSearch(false)" />
            <el-button class="sb" text :icon="ChevronDown" :aria-label="t('terminal.page.next')" @click="doSearch(true)" />
            <el-button class="sb" text :icon="X" :aria-label="t('terminal.page.closeSearch')" @click="closeSearch" />
          </div>

          <!-- 按键栏隐藏时留一个悬浮按钮呼出软键盘，按键栏随键盘一起出现 -->
          <button
            v-if="isMobile && !keybarShown"
            class="kb-fab"
            :aria-label="t('terminal.keybar.showKeyboard')"
            @mousedown.prevent
            @click="showKeyboard"
          >
            <Keyboard :size="20" />
          </button>
        </div>

        <MobileKeybar
          v-if="isMobile && keybarShown"
          :ctrl="mods.ctrl"
          :alt="mods.alt"
          :keyboard-open="keyboardOpen"
          @key="(k: KeyName) => activePane()?.sendKey(k)"
          @text="(s: string) => activePane()?.sendText(s)"
          @toggle-ctrl="mods.ctrl = !mods.ctrl"
          @toggle-alt="mods.alt = !mods.alt"
          @shortcuts="shortcutSheet = true"
          @keyboard="toggleKeyboard"
          @paste="pasteToTerminal"
        />
      </template>
      <div v-else class="placeholder">
        <!-- 有存活会话时优先展示「继续会话」，「新建会话」始终可选 -->
        <ContinueSessions v-if="continueList.length" :sessions="continueList" :conns="conns" @resume="attachSession" @create="connect" />
        <template v-else>
          <SquareTerminal :size="40" :stroke-width="1.5" />
          <div v-if="!readonly">{{ t('terminal.page.emptyTitle') }}</div>
          <div class="meta">{{ readonly ? t('terminal.welcome.readonly') : t('terminal.page.emptyHint') }}</div>
        </template>
        <el-button v-if="!readonly && conns.length" :icon="Plus" @click="focusConnSearch">{{ t('terminal.cont.newSession') }}</el-button>
      </div>
    </div>

    <ConnectionEditor v-model="editorVisible" :conn="editingConn" :copy-from="copyConnFrom" :allow-local-shell="!!settings?.allowLocalShell" :groups="connGroups" @saved="loadConns" />
    <QuickAccessDialog v-model="quickVisible" :conn="quickConn" @saved="loadConns" />
    <SettingsDialog v-model="settingsVisible" @saved="onSettingsSaved" />
    <ShortcutManager v-model="shortcutVisible" :shortcuts="shortcuts" @saved="(l: Shortcut[]) => (shortcuts = l)" />
    <PasteSheet v-model="pasteSheet" :is-mobile="isMobile" :manual="pasteManual" @send="sendPaste" />
    <ShortcutSheet v-model="shortcutSheet" :shortcuts="shortcuts" @send="sendShortcut" @manage="manageFromSheet" />
    <SessionList
      v-model="sessionsVisible"
      :readonly="readonly"
      :open-ids="tabs.map((t) => t.sessionId).filter((s) => s)"
      @attach="attachSession"
      @killed="onSessionKilled"
      @remark="onRemarkChanged"
    />
    <TermSwitcher
      v-model="switcherVisible"
      :tabs="tabs"
      :active="active"
      :conns="conns"
      @select="onSwitch"
      @close="closeTab"
      @add="onSwitcherAdd"
      @manage="onSwitcherManage"
    />
    <!-- 文件管理首次打开时才加载（组件较大），之后保持挂载 -->
    <SftpPanel
      v-if="sftpUsed"
      v-model="sftpVisible"
      :conn="sftpConn"
      :queue="uploadQueue"
      :fill-key="activeTab?.status === 'connected' ? activeTab.connKey : ''"
      @quick="openQuick(sftpConn)"
      @quick-saved="loadConns"
      @fill="fillTerminal"
    />
    <!-- 文件管理收起后，进行中的上传在这里显示目标与进度，点开回到对应主机的文件管理 -->
    <button v-if="uploadChip && !sftpVisible" class="up-chip" :aria-label="uploadChip" :title="uploadChip" @click="reopenUpload">
      <Upload :size="16" /><span class="ellipsis">{{ uploadChip }}</span>
    </button>
    <SecurityGate />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, h, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { ElButton, ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { ArrowLeft, ChevronDown, ChevronRight, ChevronUp, Keyboard, ListTree, PanelLeftClose, PanelLeftOpen, Plus, SlidersHorizontal, SquareTerminal, Upload, X, Zap } from 'lucide-vue-next'
import { onBeforeRouteLeave } from 'vue-router'
import { ApiError, api } from '../api'
import PageHeader from '../components/PageHeader.vue'
import MoreActions, { type MoreItem } from '../components/MoreActions.vue'
import { useIsMobile } from '../composables/useIsMobile'
import ConnectionEditor from '../components/terminal/ConnectionEditor.vue'
import ConnectionList from '../components/terminal/ConnectionList.vue'
import MobileKeybar from '../components/terminal/MobileKeybar.vue'
import PasteSheet from '../components/terminal/PasteSheet.vue'
import QuickAccessDialog from '../components/terminal/QuickAccessDialog.vue'
import SecurityGate from '../components/terminal/SecurityGate.vue'
import SessionList from '../components/terminal/SessionList.vue'
import SettingsDialog from '../components/terminal/SettingsDialog.vue'
// 文件管理面板体积较大，首次打开时再加载
const SftpPanel = defineAsyncComponent(() => import('../components/terminal/SftpPanel.vue'))
import ShortcutManager from '../components/terminal/ShortcutManager.vue'
import ShortcutSheet from '../components/terminal/ShortcutSheet.vue'
import TermPane from '../components/terminal/TermPane.vue'
import TermTabs from '../components/terminal/TermTabs.vue'
import TermToolbar from '../components/terminal/TermToolbar.vue'
import TermSwitcher from '../components/terminal/TermSwitcher.vue'
import DistinctName from '../components/terminal/DistinctName.vue'
import { nextTitle, splitReplaceIndex } from '../components/terminal/termIdentity'
import ContinueSessions from '../components/terminal/ContinueSessions.vue'
import { closeOutcome, pickContinue, resumeTarget, sameTarget, shortcutPlan, type SendTarget } from '../components/terminal/termSessions'
import { isReadonly } from '../nav'
import { createUploadQueue, summarize } from '../components/terminal/uploadQueue'
import { uploadForm } from '../components/terminal/sftpApi'
import { copyText, readClipboardText, recordClip, sanitizePaste } from '../components/terminal/clipboard'
import { useTermPrefs } from '../components/terminal/prefs'
import type { KeyName } from '../components/terminal/terminalKeys'
import { emptyConn, normalizeConn, type Conn, type ConnType, type PaneStatus, type SessionInfo, type Shortcut, type SplitLayout, type SplitMode, type TermSettings, type TermTab } from '../components/terminal/types'
import { useVisualViewport } from '../components/terminal/useVisualViewport'
import { uniqueName, type CopySource } from '../copyDraft'
import '../components/terminal/terminal.css'

type PaneExpose = InstanceType<typeof TermPane>

const TABS_KEY = 'gately-term-tabs'
// 桌面连接栏是否收起（只是布局偏好）
const SIDE_KEY = 'gately-term-side-collapsed'
// 桌面端分屏最多同时显示的窗格数
const MAX_SPLIT = 4

const { t } = useI18n()
const isMobile = useIsMobile()
// 手机页头「更多」菜单：会话列表、快捷命令、终端设置
// 只读账号只能查看连接与会话列表：连接、附着、SFTP 与各项修改都是写操作，入口全部隐藏
const readonly = isReadonly
const headMore = computed<MoreItem[]>(() => [
  { key: 'sessions', label: t('terminal.page.sessions'), icon: ListTree, run: () => (sessionsVisible.value = true) },
  ...(readonly.value
    ? []
    : [
        { key: 'shortcuts', label: t('terminal.page.shortcuts'), icon: Zap, run: () => (shortcutVisible.value = true) },
        { key: 'settings', label: t('terminal.page.settings'), icon: SlidersHorizontal, run: () => (settingsVisible.value = true) },
      ]),
])
const vv = useVisualViewport()
const { fontSize, themeName, keybarPinned, setFont, incFont, decFont } = useTermPrefs()

const conns = ref<Conn[]>([])
// 已有的连接分组，供编辑连接时选择
const connGroups = computed(() => [...new Set(conns.value.map((c) => c.group ?? '').filter(Boolean))])
const settings = ref<TermSettings>()
const shortcuts = ref<Shortcut[]>([])
const tabs = ref<TermTab[]>([])
const active = ref('')
const mobileView = ref<'list' | 'term'>('list')
const fullscreen = ref(false)
const mods = reactive({ ctrl: false, alt: false })
let seq = 0

// 分屏状态（仅桌面端）
const splitMode = ref(false)
const splitDir = ref<SplitMode>('h')
const splitIds = ref<string[]>([])

const editorVisible = ref(false)
const editingConn = ref<Conn | null>(null)
// 复制连接时的模板，普通新增与编辑时为 null
const copyConnFrom = ref<CopySource | null>(null)
const quickVisible = ref(false)
const quickConn = ref<Conn | null>(null)
const settingsVisible = ref(false)
const shortcutVisible = ref(false)
const shortcutSheet = ref(false)
const pasteSheet = ref(false)
// 粘贴面板是否因读不到系统剪贴板而打开（显示手动粘贴提示并聚焦输入框）
const pasteManual = ref(false)
const sessionsVisible = ref(false)
const sftpVisible = ref(false)
// sftpUsed 为文件管理是否打开过：打开过才挂载面板，关闭后保持挂载以保留目录与选择
const sftpUsed = ref(false)
const sftpConn = ref<Conn | null>(null)

const switcherVisible = ref(false)
const searchVisible = ref(false)
const searchText = ref('')
const searchInput = ref<{ focus: () => void }>()

const panes = new Map<string, PaneExpose>()

const inWorkspace = computed(() => isMobile.value && mobileView.value === 'term' && tabs.value.length > 0)
const activeTab = computed(() => tabs.value.find((t) => t.id === active.value))
// activeIndex 为当前标签的序号（从 1 开始），手机头部显示「序号/总数」
const activeIndex = computed(() => tabs.value.findIndex((t) => t.id === active.value) + 1)
// tabTitles 为全部标签标题，同前缀标题截断时保留可区分的尾段
const tabTitles = computed(() => tabs.value.map((t) => t.title))

// ---- 桌面连接栏收起 ----
const sideCollapsed = ref(localStorage.getItem(SIDE_KEY) === '1')
// 只在桌面且有打开的标签时收起；没有标签时始终显示连接栏，避免找不到连接
const sideHidden = computed(() => sideCollapsed.value && !isMobile.value && tabs.value.length > 0)

function toggleSide() {
  sideCollapsed.value = !sideCollapsed.value
  try {
    localStorage.setItem(SIDE_KEY, sideCollapsed.value ? '1' : '0')
  } catch {
    // 存储不可用时只在本次生效
  }
  nextTick(() => activePane()?.refit())
}

// ---- 工作区高度：按页面实际剩余高度布局 ----
// 安全提醒、页头换行都会推低终端区，按根元素在文档中的实际位置计算，代替固定减去 130px
const rootEl = ref<HTMLElement>()
const rootHeight = ref(0)
let heightRo: ResizeObserver | undefined

function measureRoot() {
  const el = rootEl.value
  if (!el || isMobile.value) {
    return
  }
  const top = el.getBoundingClientRect().top + window.scrollY
  const pb = parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--g-content-pb')) || 0
  const h = Math.floor(window.innerHeight - top - pb)
  if (h !== rootHeight.value) {
    rootHeight.value = h
  }
}

const rootStyle = computed(() => (rootHeight.value > 0 && !isMobile.value ? { height: rootHeight.value + 'px' } : {}))

// 分屏聚焦跟随真实键盘焦点：用 Tab 或点击把焦点移到另一窗格时，高亮与工具栏动作都跟过去
function onCellFocus(id: string) {
  if (active.value !== id) {
    active.value = id
  }
}

// ---- 手机会话列表 ----
function onSwitch(id: string) {
  switcherVisible.value = false
  selectTab(id)
}

function onSwitcherAdd() {
  switcherVisible.value = false
  mobileView.value = 'list'
}

function onSwitcherManage() {
  switcherVisible.value = false
  sessionsVisible.value = true
}
const sftpEnabled = computed(() => !!activeTab.value && activeTab.value.type !== 'telnet')
const openCounts = computed(() => {
  const m: Record<string, number> = {}
  for (const t of tabs.value) {
    m[t.connKey] = (m[t.connKey] ?? 0) + 1
  }
  return m
})

// ---- 移动端按键栏：默认跟随软键盘显隐，可在「更多」菜单设为常驻 ----
// 终端输入框（xterm 的隐藏 textarea）是否持有焦点
const termFocused = ref(false)
// 不支持 visualViewport 时无法判断键盘，退化为按终端输入框焦点判断
const keyboardOpen = computed(() => (vv.supported ? vv.keyboardOpen.value : termFocused.value))
const keybarWanted = computed(() => keybarPinned.value || (termFocused.value && keyboardOpen.value))
const keybarShown = ref(keybarWanted.value)
let keybarTimer: ReturnType<typeof setTimeout> | undefined

// 键盘弹出/收起和焦点切换时会短暂抖动，稳定 150ms 后再切换，避免按键栏闪烁
watch(keybarWanted, (v) => {
  if (keybarTimer) {
    clearTimeout(keybarTimer)
  }
  keybarTimer = setTimeout(() => {
    keybarTimer = undefined
    keybarShown.value = v
  }, 150)
})

// focusin 看获得焦点的元素，focusout 看焦点将要去往的元素（relatedTarget，失焦到空白处时为 null）
function onFocusChange(e: FocusEvent) {
  const el = e.type === 'focusin' ? e.target : e.relatedTarget
  termFocused.value = el instanceof HTMLElement && el.classList.contains('xterm-helper-textarea')
}

// 呼出软键盘。Android 用返回键收起键盘后输入框仍持有焦点，再次 focus 不会弹出键盘，
// 所以先失焦再聚焦。需在点击等用户手势中调用，否则 iOS 不弹键盘。
function showKeyboard() {
  ;(document.activeElement as HTMLElement | null)?.blur()
  activePane()?.focus()
}

// 按键栏上的键盘按钮：键盘已弹出则收起，否则呼出键盘
function toggleKeyboard() {
  if (keyboardOpen.value && termFocused.value) {
    ;(document.activeElement as HTMLElement | null)?.blur()
  } else {
    showKeyboard()
  }
}

// 移动端终端区域跟随可视视口，软键盘弹出时自动缩小
const wsStyle = computed(() => {
  if (isMobile.value && vv.supported && vv.height.value > 0) {
    return { top: vv.top.value + 'px', height: vv.height.value + 'px' }
  }
  return {}
})

function setPane(id: string, el: unknown) {
  if (el) {
    panes.set(id, el as PaneExpose)
  } else {
    panes.delete(id)
  }
}

function activePane(): PaneExpose | undefined {
  return panes.get(active.value)
}

function isShown(t: TermTab): boolean {
  if (splitMode.value && !isMobile.value) {
    return splitIds.value.includes(t.id)
  }
  return t.id === active.value
}

// ---- 数据加载 ----
// connsLoading 为加载中，connsError 为最近一次加载失败的原因，connsLoaded 为至少成功加载过一次
const connsLoading = ref(false)
const connsError = ref('')
const connsLoaded = ref(false)
// 零连接：成功加载且列表为空时显示单一欢迎区（加载失败时由列表显示错误与重试）
const zeroConns = computed(() => connsLoaded.value && !connsError.value && !conns.value.length && !tabs.value.length)
const connList = ref<{ focusSearch: () => void }>()

async function loadConns() {
  connsLoading.value = true
  try {
    const list = await api.get<Partial<Conn>[] | null>('/api/webterminal/connections')
    conns.value = (list ?? []).map((c) => normalizeConn(c))
    connsError.value = ''
    connsLoaded.value = true
  } catch (e) {
    connsError.value = (e as Error).message
    // 已有列表时保留旧数据，只提示一次
    if (conns.value.length) {
      ElMessage.error(connsError.value)
    }
  } finally {
    connsLoading.value = false
  }
}

// ---- 存活会话：空工作区的「继续会话」与连接菜单的「回到已开」 ----
const liveSessions = ref<SessionInfo[]>([])
// liveSeq 丢弃迟到的旧响应
let liveSeq = 0
let liveTimer: ReturnType<typeof setTimeout> | undefined

async function loadLive() {
  if (readonly.value) {
    return
  }
  const seq = ++liveSeq
  try {
    const list = (await api.get<SessionInfo[] | null>('/api/webterminal/sessions')) ?? []
    if (seq === liveSeq) {
      liveSessions.value = list
    }
  } catch {
    // 读取失败时不显示继续入口，不影响新建
  }
}

const openSessionIds = computed(() => tabs.value.map((x) => x.sessionId).filter(Boolean))
const continueList = computed(() => (readonly.value ? [] : pickContinue(liveSessions.value, openSessionIds.value, 3)))
const liveKeys = computed(() => [...new Set(liveSessions.value.filter((s) => !openSessionIds.value.includes(s.id)).map((s) => s.connKey))])

// resumeConn 回到连接已打开的标签，没有时继续该连接最近活动的存活会话；都没有时按原习惯新建
async function resumeConn(c: Conn) {
  await loadLive()
  const target = resumeTarget(c.key, tabs.value, liveSessions.value, active.value)
  if (!target) {
    connect(c)
    return
  }
  if (target.kind === 'tab') {
    selectTab(target.id)
    mobileView.value = 'term'
  } else {
    attachSession(target.session)
  }
}

// focusConnSearch 空工作区的「新建会话」：把焦点移到连接搜索框，手机回到列表
function focusConnSearch() {
  mobileView.value = 'list'
  if (sideCollapsed.value) {
    toggleSide()
  }
  nextTick(() => connList.value?.focusSearch())
}

// openNew 欢迎区按连接类型新建连接
function openNew(type: ConnType) {
  copyConnFrom.value = null
  editingConn.value = { ...emptyConn(), type }
  editorVisible.value = true
}

// 标签全部关闭后刷新一次存活会话，空工作区才能列出刚断开但仍保留的会话
watch(
  () => tabs.value.length,
  (n, old) => {
    if (n === 0 && old > 0) {
      // 手机会话列表里关掉最后一个标签后收起列表，回到连接页
      switcherVisible.value = false
      // 稍等本页的连接真正断开，服务端的附着数才不会把自己算进去
      if (liveTimer) {
        clearTimeout(liveTimer)
      }
      liveTimer = setTimeout(() => {
        liveTimer = undefined
        loadLive()
      }, 800)
    }
  },
)

async function loadSettings() {
  try {
    const r = await api.get<{ settings: TermSettings }>('/api/webterminal/settings')
    settings.value = r.settings
  } catch {
    // 设置读取失败时使用默认心跳间隔
  }
}

async function loadShortcuts() {
  try {
    shortcuts.value = (await api.get<Shortcut[] | null>('/api/webterminal/globalshortcuts')) ?? []
  } catch {
    shortcuts.value = []
  }
}

function onSettingsSaved(s: TermSettings) {
  settings.value = s
}

// ---- 标签 ----
// uniqueTitle 按现存标题找可用序号：关掉中间的标签再开时补回空出的序号
function uniqueTitle(base: string): string {
  return nextTitle(base, tabs.value.map((t) => t.title))
}

function addTab(info: { connKey: string; connName: string; type: string; sessionId?: string; title?: string; remark?: string }): TermTab {
  const tab: TermTab = {
    id: `t${++seq}`,
    connKey: info.connKey,
    connName: info.connName,
    type: info.type,
    sessionId: info.sessionId ?? '',
    title: info.title || uniqueTitle(info.connName),
    remark: info.remark ?? '',
    status: 'connecting',
  }
  const prevActive = active.value
  tabs.value.push(tab)
  active.value = tab.id
  mobileView.value = 'term'
  if (splitMode.value && !isMobile.value) {
    if (splitIds.value.length < MAX_SPLIT) {
      splitIds.value.push(tab.id)
    } else {
      // 窗格已满时替换原先聚焦的窗格，并说明替换了哪个
      const i = splitReplaceIndex(splitIds.value, prevActive)
      const old = tabs.value.find((x) => x.id === splitIds.value[i])
      splitIds.value.splice(i, 1, tab.id)
      ElMessage.info(t('terminal.msg.splitReplaced', { max: MAX_SPLIT, title: old?.title ?? '' }))
    }
  }
  return tab
}

function connect(c: Conn) {
  if (readonly.value) {
    return
  }
  if (!c.enable) {
    ElMessage.warning(t('terminal.msg.connDisabled'))
    return
  }
  if (c.type === 'local' && settings.value && !settings.value.allowLocalShell) {
    ElMessage.warning(t('terminal.msg.needLocalShell'))
    return
  }
  addTab({ connKey: c.key, connName: c.name, type: c.type })
}

function onAddTab(connKey: string) {
  const c = conns.value.find((x) => x.key === connKey)
  if (c) {
    connect(c)
  }
}

function selectTab(id: string) {
  active.value = id
  if (splitMode.value && !isMobile.value && !splitIds.value.includes(id)) {
    joinSplit(id)
  }
  nextTick(() => panes.get(id)?.focus())
}

// removeTab 移除本地标签（不询问）；关闭按钮走 closeTab 先说明后果
function removeTab(id: string) {
  const i = tabs.value.findIndex((t) => t.id === id)
  if (i < 0) {
    return
  }
  tabs.value.splice(i, 1)
  splitIds.value = splitIds.value.filter((x) => x !== id)
  if (active.value === id) {
    active.value = tabs.value.length ? tabs.value[Math.max(0, i - 1)].id : ''
  }
  if (!tabs.value.length) {
    mobileView.value = 'list'
    fullscreen.value = false
    searchVisible.value = false
    if (splitMode.value) {
      exitSplit()
    }
  }
}

// closing 为正在处理关闭的标签，重复点击关闭时不弹出多个确认
const closing = new Set<string>()

// sessionOthers 查询除本页之外附着在会话上的客户端数；会话已不存在时返回 'gone'，查询失败返回 undefined
async function sessionOthers(tab: TermTab): Promise<number | 'gone' | undefined> {
  try {
    const info = await api.get<SessionInfo>(`/api/webterminal/sessions/${encodeURIComponent(tab.sessionId)}`)
    const mine = tab.status === 'connected' ? 1 : 0
    return Math.max(0, (info?.attached ?? 0) - mine)
  } catch (e) {
    if (e instanceof ApiError && e.status === 404) {
      return 'gone'
    }
    return undefined
  }
}

// closeTab 关闭标签前说明后果：会话按保留时间保留时关闭后提示可找回；保留时间为 0 且本页是最后一个客户端、
// 或读不到保留设置时先确认；会话已结束或还有其他客户端附着时直接关闭
async function closeTab(id: string) {
  const tab = tabs.value.find((x) => x.id === id)
  if (!tab || closing.has(id)) {
    return
  }
  closing.add(id)
  try {
    const keepAlive = settings.value?.sessionKeepAlive
    let others: number | undefined
    let status: string = tab.status
    if (tab.sessionId && tab.status !== 'ended') {
      const r = await sessionOthers(tab)
      if (r === 'gone') {
        status = 'ended'
      } else {
        others = r
      }
    }
    const outcome = closeOutcome({ status, sessionId: tab.sessionId, keepAlive, others })
    if (outcome === 'end' || outcome === 'unknown') {
      try {
        await ElMessageBox.confirm(
          outcome === 'end' ? t('terminal.close.endConfirm', { title: tab.title }) : t('terminal.close.unknownConfirm', { title: tab.title }),
          t('terminal.close.title'),
          { type: 'warning', confirmButtonText: t('terminal.close.confirm'), cancelButtonText: t('common.cancel') },
        )
      } catch {
        return
      }
    }
    // 等待查询或确认期间标签可能已被移除
    if (!tabs.value.some((x) => x.id === id)) {
      return
    }
    const snap = { ...tab }
    removeTab(id)
    if (outcome === 'kept') {
      notifyKept(snap, keepAlive ?? 0)
    }
  } finally {
    closing.delete(id)
  }
}

// notifyKept 关闭后提示会话仍在保留，附「找回」重新附着原会话（受空闲超时、服务重启与远端退出约束）
// keptMsg 为当前显示的保留提示；连续关闭多个标签时只保留最新一条，避免提示叠满屏幕
let keptMsg: { close: () => void } | undefined

function notifyKept(tab: TermTab, minutes: number) {
  keptMsg?.close()
  const msg = ElMessage({
    type: 'info',
    duration: 10000,
    showClose: true,
    // 手机上让出头部（返回、当前会话、文件、更多），提示显示在其下方
    offset: isMobile.value ? 64 : undefined,
    message: h('span', { class: 'term-kept-msg' }, [
      t('terminal.close.kept', { title: tab.title, minutes }),
      ' ',
      h(
        ElButton,
        {
          link: true,
          type: 'primary',
          size: 'small',
          onClick: () => {
            msg.close()
            recoverTab(tab)
          },
        },
        () => t('terminal.close.recover'),
      ),
    ]),
    onClose: () => {
      if (keptMsg === msg) {
        keptMsg = undefined
      }
    },
  })
  keptMsg = msg
}

// recoverTab 找回刚关闭的标签：会话仍在时按原标题附着，已被回收时说明原因
async function recoverTab(tab: TermTab) {
  const exist = tabs.value.find((x) => x.sessionId === tab.sessionId)
  if (exist) {
    selectTab(exist.id)
    mobileView.value = 'term'
    return
  }
  try {
    await api.get(`/api/webterminal/sessions/${encodeURIComponent(tab.sessionId)}`)
  } catch (e) {
    ElMessage.warning(e instanceof ApiError && e.status === 404 ? t('terminal.close.recoverGone') : (e as Error).message)
    loadLive()
    return
  }
  const title = tabs.value.some((x) => x.title === tab.title) ? undefined : tab.title
  addTab({ connKey: tab.connKey, connName: tab.connName, type: tab.type, sessionId: tab.sessionId, title, remark: tab.remark })
}

function onSession(t: TermTab, id: string) {
  t.sessionId = id
}

async function onTabCommand(id: string, cmd: string) {
  const tab = tabs.value.find((x) => x.id === id)
  if (!tab) {
    return
  }
  try {
    if (cmd === 'rename') {
      const { value } = await ElMessageBox.prompt(t('terminal.msg.renameLabel'), t('terminal.msg.renameTitle'), {
        inputValue: tab.title,
        inputValidator: (v) => !!v.trim() || t('terminal.msg.nameRequired'),
      })
      tab.title = value.trim()
    } else if (cmd === 'remark') {
      if (!tab.sessionId) {
        ElMessage.warning(t('terminal.msg.sessionNotReady'))
        return
      }
      const { value } = await ElMessageBox.prompt(t('terminal.msg.remarkPrompt'), t('terminal.msg.remarkTitle'), { inputValue: tab.remark })
      await api.put(`/api/webterminal/sessions/${encodeURIComponent(tab.sessionId)}/remark`, { remark: value ?? '' })
      tab.remark = value ?? ''
    } else if (cmd === 'duplicate') {
      onAddTab(tab.connKey)
    } else if (cmd === 'join') {
      joinSplit(id)
    } else if (cmd === 'leave') {
      leaveSplit(id)
    } else if (cmd === 'reconnect') {
      const p = panes.get(id)
      if (tab.status === 'ended') {
        p?.restart()
      } else {
        p?.reconnect()
      }
    } else if (cmd === 'kill') {
      // 结束会话影响所有附着的客户端；结束失败时保留标签并显示原因，404 时复查确已结束才收起
      await ElMessageBox.confirm(t('terminal.close.killConfirm', { title: tab.title }), t('terminal.msg.confirmTitle'), {
        type: 'warning',
        confirmButtonText: t('terminal.close.killButton'),
        cancelButtonText: t('common.cancel'),
      })
      if (tab.sessionId) {
        await killSession(tab.sessionId)
      }
      removeTab(id)
    }
  } catch (e) {
    if (e !== 'cancel' && e !== 'close') {
      ElMessage.error((e as Error).message)
    }
  }
}

// killSession 结束服务端会话。返回 404 时再查一次：确实已不存在才算成功，否则把原错误抛给调用方
async function killSession(sessionId: string) {
  try {
    await api.del(`/api/webterminal/sessions/${encodeURIComponent(sessionId)}`)
  } catch (e) {
    if (!(e instanceof ApiError && e.status === 404)) {
      throw e
    }
    const gone = await api.get(`/api/webterminal/sessions/${encodeURIComponent(sessionId)}`).then(
      () => false,
      (e2) => e2 instanceof ApiError && e2.status === 404,
    )
    if (!gone) {
      throw e
    }
  }
}

// ---- 会话列表 ----
function attachSession(s: SessionInfo) {
  if (readonly.value) {
    return
  }
  const exist = tabs.value.find((t) => t.sessionId === s.id)
  if (exist) {
    selectTab(exist.id)
    mobileView.value = 'term'
  } else {
    addTab({ connKey: s.connKey, connName: s.connName || s.connKey, type: s.type, sessionId: s.id, remark: s.remark })
  }
  sessionsVisible.value = false
}

function onSessionKilled(id: string) {
  liveSessions.value = liveSessions.value.filter((x) => x.id !== id)
  const t = tabs.value.find((x) => x.sessionId === id)
  if (t) {
    removeTab(t.id)
  }
}

function onRemarkChanged(id: string, remark: string) {
  const t = tabs.value.find((x) => x.sessionId === id)
  if (t) {
    t.remark = remark
  }
}

// ---- 连接管理 ----
// editorLoading 为正在取最新列表、准备打开编辑框的连接 key；期间该连接的操作按钮显示加载中，重复点击忽略
const editorLoading = ref('')

async function openEditor(c: Conn | null) {
  if (editorLoading.value) {
    return
  }
  copyConnFrom.value = null
  if (c) {
    // 连接后后端可能刚记录或补记了主机指纹与类型，打开前取一次最新列表，避免显示并回存旧值
    editorLoading.value = c.key
    try {
      await loadConns()
    } finally {
      editorLoading.value = ''
    }
    c = conns.value.find((x) => x.key === c!.key) ?? c
  }
  editingConn.value = c
  editorVisible.value = true
}

// openCopy 以 c 为模板新建连接：密码、私钥等保持占位符，保存时由后端沿用模板的值，明文不经过浏览器
function openCopy(c: Conn) {
  const draft = normalizeConn(JSON.parse(JSON.stringify(c)))
  draft.key = ''
  draft.name = uniqueName(c.name, conns.value.map((x) => x.name))
  copyConnFrom.value = { key: c.key, name: c.name }
  editingConn.value = draft
  editorVisible.value = true
}

function openQuick(c: Conn | null) {
  quickConn.value = c
  quickVisible.value = true
}

function openSftp(c: Conn) {
  if (c.type === 'telnet') {
    ElMessage.warning(t('terminal.msg.telnetNoSftp'))
    return
  }
  sftpConn.value = c
  sftpUsed.value = true
  sftpVisible.value = true
}

// ---- SFTP 上传队列（终端页内存）：收起文件管理、切换主机后仍按建批时的主机与目录继续 ----
const uploadQueue = createUploadQueue({
  wrap: (o) => reactive(o) as typeof o,
  upload: ({ connKey, dir, file }, onProgress, signal) => {
    const fd = new FormData()
    fd.append('path', dir)
    fd.append('files', file.file, file.file.name)
    if (file.rel !== file.file.name) {
      fd.append('relativePaths', file.rel)
    }
    return uploadForm(connKey, fd, onProgress, signal)
  },
  abortedMsg: () => t('sftp.queue.aborted'),
  stoppedMsg: () => t('sftp.queue.stopped'),
})

// uploadChip 为进行中的上传摘要，例如「上传到 网关-02 · 3/8」；没有进行中的上传时为空
const uploadChip = computed(() => {
  const b = uploadQueue.state.batches.find((x) => !summarize(x).finished)
  if (!b) {
    return ''
  }
  const sm = summarize(b)
  return t('sftp.queue.chip', { name: b.connName, done: sm.done, total: sm.total })
})

function reopenUpload() {
  const b = uploadQueue.state.batches.find((x) => !summarize(x).finished)
  const c = b && conns.value.find((x) => x.key === b.connKey)
  if (c) {
    openSftp(c)
  }
}

// fillTerminal 文件管理里「填入当前终端」：只填入同一主机的活动终端，不加回车
function fillTerminal(connKey: string, text: string) {
  const tab = activeTab.value
  const p = activePane()
  if (!tab || !p || tab.connKey !== connKey || tab.status !== 'connected') {
    ElMessage.warning(t('terminal.msg.targetChanged'))
    return
  }
  p.sendInput(text)
  sftpVisible.value = false
  nextTick(() => p.focus())
}

// 上传进行中离开页面会中断：先确认，确认后停止等待项并中止当前上传；刷新或关闭标签页时浏览器询问
onBeforeRouteLeave(async () => {
  if (!uploadQueue.active()) {
    return true
  }
  try {
    await ElMessageBox.confirm(t('sftp.queue.leaveConfirm'), t('sftp.queue.leaveTitle'), {
      type: 'warning',
      confirmButtonText: t('sftp.queue.leave'),
      cancelButtonText: t('common.cancel'),
      closeOnHashChange: false,
    })
  } catch {
    return false
  }
  uploadQueue.abortAll()
  return true
})

function onBeforeUnloadUpload(e: BeforeUnloadEvent) {
  if (uploadQueue.active()) {
    e.preventDefault()
  }
}

// 目录列表刷新后，同步面板使用的连接对象（快速访问目录可能已变更）
watch(conns, (list) => {
  if (sftpConn.value) {
    sftpConn.value = list.find((c) => c.key === sftpConn.value?.key) ?? sftpConn.value
  }
  if (quickConn.value) {
    quickConn.value = list.find((c) => c.key === quickConn.value?.key) ?? quickConn.value
  }
})

// ---- 工具栏动作 ----
async function onAction(name: string) {
  const p = activePane()
  switch (name) {
    case 'sftp': {
      const c = conns.value.find((x) => x.key === activeTab.value?.connKey)
      if (c) {
        openSftp(c)
      }
      break
    }
    case 'search':
      searchVisible.value = !searchVisible.value
      if (searchVisible.value) {
        nextTick(() => searchInput.value?.focus())
      } else {
        closeSearch()
      }
      break
    case 'copy': {
      // 移动端无法在终端上直接选择文字，进入选择模式并预先选中当前屏幕，可再拖动手柄调整
      if (isMobile.value) {
        p?.selectScreen()
        break
      }
      let text = p?.getSelection() ?? ''
      let tip = t('common.copied')
      if (!text) {
        text = p?.getScreenText() ?? ''
        tip = t('terminal.msg.copyScreen')
      }
      if (!text) {
        ElMessage.info(t('terminal.msg.copyEmpty'))
        break
      }
      if (await copyText(text)) {
        recordClip(text)
        ElMessage.success(tip)
      } else {
        ElMessage.error(t('terminal.msg.copyFailed'))
      }
      break
    }
    case 'paste':
      await pasteToTerminal()
      break
    case 'clips':
      openClips()
      break
    case 'font-inc':
      incFont()
      break
    case 'font-dec':
      decFont()
      break
    case 'clear':
      p?.clear()
      break
    case 'sessions':
      sessionsVisible.value = true
      break
    case 'fullscreen':
      fullscreen.value = !fullscreen.value
      nextTick(() => p?.refit())
      break
    case 'shortcuts-manage':
      shortcutVisible.value = true
      break
    case 'split-h':
      enterSplit('h')
      break
    case 'split-v':
      enterSplit('v')
      break
    case 'split-grid':
      enterSplit('grid')
      break
    case 'split-off':
      exitSplit()
      break
    case 'keybar-pin':
      keybarPinned.value = !keybarPinned.value
      break
  }
}

// ---- 发送目标核对：粘贴与快捷命令在确认或异步读取剪贴板之后才发送，发送前核对目标没变 ----
// pasteTarget 为本次粘贴开始时记录的目标（含打开粘贴面板时）
let pasteTarget: SendTarget | null = null

// currentTarget 记录当前活动标签与其附着代次
function currentTarget(): SendTarget | null {
  const p = activePane()
  return p && active.value ? { tabId: active.value, gen: p.connGen() } : null
}

// targetPane 返回仍然有效的目标窗格：活动标签、附着代次都没变且已连接；否则提示并返回 undefined
function targetPane(target: SendTarget | null): PaneExpose | undefined {
  const tab = target ? tabs.value.find((x) => x.id === target.tabId) : undefined
  const p = target ? panes.get(target.tabId) : undefined
  if (!tab || !p || !sameTarget(target, active.value, { gen: p.connGen(), status: tab.status })) {
    ElMessage.warning(t('terminal.msg.targetChanged'))
    return undefined
  }
  return p
}

// pasteToTerminal 读取系统剪贴板粘贴到终端；浏览器不允许读取（非 HTTPS 或被拒绝）或剪贴板为空时打开粘贴面板。
// 读取前记录目标，读到内容后核对目标，期间切换了标签或会话重连则中止
async function pasteToTerminal() {
  const target = currentTarget()
  if (!target) {
    return
  }
  pasteTarget = target
  const text = await readClipboardText()
  if (text) {
    // 从系统剪贴板直接读到的内容（可能是密码管理器里复制的密码）不写入复制记录
    await sendPaste(text, false)
    return
  }
  pasteManual.value = text === null
  pasteSheet.value = true
}

// sendPaste 把文本粘贴到记录的目标终端。多行内容且远端程序没有开启括号粘贴时，每一行都会被当作命令执行，
// 先确认一次（说明目标与行数），确认后再核对目标。record 为 false 时不写入复制记录（用于直接从系统剪贴板读到的内容）。
async function sendPaste(raw: string, record = true) {
  const target = pasteTarget ?? currentTarget()
  pasteTarget = null
  const text = sanitizePaste(raw)
  if (!text) {
    return
  }
  let p = targetPane(target)
  if (!p) {
    return
  }
  const title = tabs.value.find((x) => x.id === target?.tabId)?.title ?? ''
  // 末尾单个换行只是执行这一条命令，不算多行
  const body = text.replace(/\r?\n$/, '')
  if (/[\r\n]/.test(body) && !p.bracketedPaste()) {
    try {
      await ElMessageBox.confirm(
        t('terminal.msg.multilineTarget', { count: body.split(/\r\n|\r|\n/).length, title }),
        t('terminal.msg.multilineTitle'),
        { type: 'warning', confirmButtonText: t('terminal.msg.multilinePaste') },
      )
    } catch {
      return
    }
    p = targetPane(target)
    if (!p) {
      return
    }
  }
  if (record) {
    recordClip(text)
  }
  pasteSheet.value = false
  p.paste(text)
  p.focus()
}

// openClips 打开粘贴面板（复制记录），记录当时的目标
function openClips() {
  pasteTarget = currentTarget()
  pasteManual.value = false
  pasteSheet.value = true
}

// sendShortcut 发送快捷命令。多行命令的行间回车会逐行执行，先确认目标与行数；确认后再核对目标，
// 期间切换了标签或会话重连则中止，断线时不发送（也不会在重连后补发）
async function sendShortcut(s: Shortcut) {
  const target = currentTarget()
  if (!target) {
    ElMessage.warning(t('terminal.msg.openSessionFirst'))
    return
  }
  const plan = shortcutPlan(s.command, s.sendEnter)
  shortcutSheet.value = false
  if (plan.lines > 1) {
    const title = tabs.value.find((x) => x.id === target.tabId)?.title ?? ''
    try {
      await ElMessageBox.confirm(t('terminal.msg.shortcutMulti', { name: s.name, count: plan.lines, title }), t('terminal.msg.shortcutMultiTitle'), {
        type: 'warning',
        confirmButtonText: t('terminal.msg.shortcutSend'),
      })
    } catch {
      return
    }
  }
  const p = targetPane(target)
  if (!p) {
    return
  }
  p.sendInput(plan.text)
  p.focus()
}

function manageFromSheet() {
  shortcutSheet.value = false
  shortcutVisible.value = true
}

// ---- 搜索 ----
function doSearch(forward: boolean) {
  const p = activePane()
  if (!p || !searchText.value) {
    return
  }
  const found = forward ? p.findNext(searchText.value) : p.findPrev(searchText.value)
  if (!found) {
    ElMessage.info(t('terminal.msg.noMatch'))
  }
}

function closeSearch() {
  searchVisible.value = false
  activePane()?.clearSearch()
  activePane()?.focus()
}

// ---- 分屏 ----
function enterSplit(mode: SplitMode) {
  if (isMobile.value) {
    return
  }
  splitDir.value = mode
  if (!splitMode.value) {
    splitMode.value = true
    // 初始把已打开的标签（活动标签优先）放入分屏
    const ids = tabs.value.map((t) => t.id)
    const first = ids.includes(active.value) ? [active.value] : []
    splitIds.value = [...first, ...ids.filter((x) => x !== active.value)].slice(0, MAX_SPLIT)
    if (splitIds.value.length < 2) {
      ElMessage.info(t('terminal.msg.splitHint'))
    }
  }
}

function exitSplit() {
  // 清掉尚未写出的布局保存，避免退出分屏后旧布局又被写回
  if (layoutTimer) {
    clearTimeout(layoutTimer)
    layoutTimer = undefined
  }
  splitMode.value = false
  splitIds.value = []
  api.del('/api/webterminal/splitlayout').catch(() => undefined)
}

function joinSplit(id: string) {
  if (splitIds.value.includes(id)) {
    return
  }
  if (splitIds.value.length < MAX_SPLIT) {
    splitIds.value.push(id)
  } else {
    const i = splitReplaceIndex(splitIds.value, active.value)
    const old = tabs.value.find((x) => x.id === splitIds.value[i])
    ElMessage.info(t('terminal.msg.splitReplaced', { max: MAX_SPLIT, title: old?.title ?? '' }))
    splitIds.value.splice(i, 1, id)
  }
}

function leaveSplit(id: string) {
  if (splitIds.value.length <= 1) {
    return
  }
  splitIds.value = splitIds.value.filter((x) => x !== id)
  if (active.value === id) {
    active.value = splitIds.value[0]
  }
}

// 分屏布局变化时防抖保存到后端，用于刷新页面后恢复
let layoutTimer: ReturnType<typeof setTimeout> | undefined
let restoring = true

function buildLayout(): SplitLayout | null {
  const items = splitIds.value
    .map((id) => tabs.value.find((t) => t.id === id))
    .filter((t): t is TermTab => !!t && !!t.sessionId)
    .map((t) => ({ sessionId: t.sessionId, title: t.title }))
  if (!splitMode.value || !items.length) {
    return null
  }
  return { version: 1, mode: splitDir.value, items, active: activeTab.value?.sessionId ?? '' }
}

watch(
  () => JSON.stringify(buildLayout()),
  (json) => {
    if (restoring || isMobile.value || json === 'null') {
      return
    }
    if (layoutTimer) {
      clearTimeout(layoutTimer)
    }
    layoutTimer = setTimeout(() => {
      api.put('/api/webterminal/splitlayout', JSON.parse(json)).catch(() => undefined)
    }, 600)
  },
)

// 切到窄屏时不再分屏（不删除已保存的布局）
watch(isMobile, (m) => {
  if (m) {
    splitMode.value = false
  }
})

// ---- 标签持久化与恢复 ----
watch(
  () => tabs.value.map((t) => ({ connKey: t.connKey, connName: t.connName, type: t.type, sessionId: t.sessionId, title: t.title, remark: t.remark })),
  (list) => {
    if (restoring) {
      return
    }
    localStorage.setItem(TABS_KEY, JSON.stringify(list.filter((t) => t.sessionId)))
  },
  { deep: true },
)

// restoreTabs 页面刷新后，把仍存活的会话重新附着为标签，并恢复分屏布局。
async function restoreTabs() {
  // 只读账号不能附着会话
  if (readonly.value) {
    return
  }
  try {
    const saved = JSON.parse(localStorage.getItem(TABS_KEY) ?? '[]') as Pick<TermTab, 'connKey' | 'connName' | 'type' | 'sessionId' | 'title' | 'remark'>[]
    if (!saved.length) {
      return
    }
    const live = (await api.get<SessionInfo[] | null>('/api/webterminal/sessions')) ?? []
    const alive = new Set(live.map((s) => s.id))
    const restored: TermTab[] = []
    for (const s of saved) {
      if (s.sessionId && alive.has(s.sessionId)) {
        const info = live.find((x) => x.id === s.sessionId)
        restored.push(addTab({ ...s, remark: info?.remark ?? s.remark }))
      }
    }
    if (!restored.length) {
      return
    }
    // 窄屏恢复后停留在连接列表，由用户点击返回终端
    mobileView.value = isMobile.value ? 'list' : 'term'
    active.value = restored[0].id
    if (!isMobile.value) {
      const layout = await api.get<SplitLayout | null>('/api/webterminal/splitlayout').catch(() => null)
      if (layout && layout.items?.length) {
        const ids = layout.items.map((it) => restored.find((t) => t.sessionId === it.sessionId)?.id).filter((x): x is string => !!x)
        if (ids.length >= 2) {
          splitDir.value = layout.mode
          splitIds.value = ids.slice(0, MAX_SPLIT)
          splitMode.value = true
          const act = restored.find((t) => t.sessionId === layout.active)
          if (act) {
            active.value = act.id
          }
        }
      }
    }
  } catch {
    // 恢复失败不影响正常使用
  }
}

// 全屏时按 Esc 之外的方式退出；窗口尺寸变化后重新适配
function onResize() {
  activePane()?.refit()
}

onMounted(async () => {
  window.addEventListener('resize', onResize)
  window.addEventListener('resize', measureRoot)
  window.addEventListener('beforeunload', onBeforeUnloadUpload)
  // 页面上方的提醒出现或消失、页头折行都会改变文档高度，借此重新计算终端区高度
  heightRo = new ResizeObserver(() => measureRoot())
  heightRo.observe(document.body)
  measureRoot()
  await Promise.all([loadConns(), loadSettings(), loadShortcuts()])
  await restoreTabs()
  restoring = false
  if (!tabs.value.length) {
    loadLive()
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  window.removeEventListener('resize', measureRoot)
  window.removeEventListener('beforeunload', onBeforeUnloadUpload)
  uploadQueue.abortAll()
  heightRo?.disconnect()
  if (liveTimer) {
    clearTimeout(liveTimer)
  }
  if (layoutTimer) {
    clearTimeout(layoutTimer)
  }
  if (keybarTimer) {
    clearTimeout(keybarTimer)
  }
})
</script>

<style scoped>
.terminal-page {
  display: flex;
  gap: var(--g-space-5);
  align-items: flex-start;
}
.side {
  width: 100%;
}
.workspace {
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
  padding: var(--g-space-3);
  background: var(--el-bg-color);
}
.back-banner {
  width: 100%;
  min-height: 44px;
  margin-bottom: var(--g-space-4);
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  padding: 0 14px;
  border: 1px solid var(--el-color-primary-light-5);
  border-radius: var(--g-radius);
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
  font-size: var(--g-fs-base);
  cursor: pointer;
}
.back-banner svg:last-child {
  margin-left: auto;
}
.ws-head {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  min-width: 0;
}
.ws-tools {
  padding: var(--g-space-2) 0;
  min-width: 0;
}
.side-toggle {
  flex-shrink: 0;
  min-width: 32px;
  padding: var(--g-space-3);
}
/* 手机头部的当前会话按钮：名称占满剩余宽度，尾段与序号始终可见 */
.cur-btn {
  flex: 1;
  min-width: 0;
  min-height: 40px;
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-2);
  padding: 0 var(--g-space-3);
  border: 1px solid var(--el-color-primary-light-5);
  border-radius: var(--g-radius-sm);
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
  font-size: var(--g-fs-md);
  cursor: pointer;
}
.cur-name {
  flex: 0 1 auto;
}
.cur-idx {
  flex-shrink: 0;
  margin-left: auto;
  font-size: var(--g-fs-sm);
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-secondary);
}
.cur-caret {
  flex-shrink: 0;
}
.panes {
  position: relative;
  flex: 1;
  min-height: 0;
  margin-top: var(--g-space-2);
}
.panes.single .cell {
  position: absolute;
  inset: 0;
}
.panes.split {
  display: grid;
  gap: var(--g-space-2);
}
.panes.split-h {
  grid-auto-flow: column;
  grid-auto-columns: minmax(0, 1fr);
}
.panes.split-v {
  grid-auto-flow: row;
  grid-auto-rows: minmax(0, 1fr);
}
.panes.split-grid {
  grid-template-columns: repeat(2, minmax(0, 1fr));
  grid-auto-rows: minmax(0, 1fr);
}
.cell {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  border-radius: var(--g-radius-sm);
  overflow: hidden;
}
.split .cell {
  border: 1px solid var(--g-border);
}
.split .cell.focus {
  border-color: var(--el-color-primary);
}
.cell-head {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  height: 28px;
  padding: 0 var(--g-space-1) 0 var(--g-space-4);
  font-size: var(--g-fs-sm);
  background: var(--el-fill-color-light);
  flex-shrink: 0;
}
.cell-head .ellipsis {
  flex: 1;
}
.cell-body {
  flex: 1;
  min-height: 0;
}
.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
  background: var(--el-color-info);
}
.dot.connected {
  background: var(--el-color-success);
}
.dot.connecting,
.dot.reconnecting {
  background: var(--el-color-warning);
}
.dot.closed,
.dot.ended {
  background: var(--el-color-danger);
}
.search-bar {
  position: absolute;
  top: 6px;
  right: 18px;
  z-index: 6;
  display: flex;
  align-items: center;
  gap: var(--g-space-0);
  padding: var(--g-space-1) var(--g-space-2);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
  background: var(--el-bg-color-overlay);
  box-shadow: var(--el-box-shadow-light);
}
.search-bar .el-input {
  width: 180px;
}
.sb {
  padding: var(--g-space-2);
  min-width: 28px;
}
.up-chip {
  position: fixed;
  right: var(--g-space-6);
  bottom: calc(var(--g-space-6) + env(safe-area-inset-bottom));
  z-index: 1550;
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-2);
  max-width: min(360px, calc(100vw - 32px));
  min-height: 40px;
  padding: 0 var(--g-space-5);
  border: 1px solid var(--el-color-primary-light-5);
  border-radius: var(--g-radius-pill);
  background: var(--el-bg-color-overlay);
  color: var(--g-text-primary);
  font-size: var(--g-fs-md);
  box-shadow: var(--g-shadow-md);
  cursor: pointer;
}
.welcome {
  align-self: start;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--g-space-3);
  padding: var(--g-space-8) var(--g-space-6);
  text-align: center;
  color: var(--el-text-color-secondary);
}
.welcome-icon {
  color: var(--g-text-primary);
}
.welcome-title {
  font-size: var(--g-fs-lg);
  font-weight: 600;
  color: var(--el-text-color-primary);
}
.welcome-ops {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: var(--g-space-3);
  margin-top: var(--g-space-3);
}
.welcome-ops .el-button + .el-button {
  margin-left: 0;
}
.m-cont {
  margin-bottom: var(--g-space-4);
}
.placeholder {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--g-space-3);
  padding: var(--g-space-8);
  text-align: center;
  color: var(--el-text-color-secondary);
}

/* ---- 桌面端：左侧连接列表 + 右侧工作区 ---- */
@media (min-width: 768px) {
  .terminal-root {
    display: grid;
    grid-template-columns: 300px minmax(0, 1fr);
    grid-template-rows: auto 1fr;
    column-gap: var(--g-space-5);
    /* 实际高度由脚本按页面剩余空间计算；脚本生效前的兜底值 */
    height: calc(100dvh - 130px);
    min-height: 420px;
  }
  .terminal-root.side-collapsed {
    grid-template-columns: minmax(0, 1fr);
  }
  .terminal-root.side-collapsed .workspace {
    grid-column: 1 / -1;
  }
  .terminal-root > :first-child,
  .terminal-root > .welcome {
    grid-column: 1 / -1;
  }
  .terminal-page {
    min-height: 0;
    overflow: auto;
  }
  .side {
    width: 300px;
  }
  .workspace {
    min-height: 0;
  }
  .workspace.full {
    position: fixed;
    inset: 0;
    z-index: 1500;
    border-radius: 0;
    height: auto;
  }
}

/* ---- 移动端：终端占满可视区域 ---- */
@media (max-width: 767.98px) {
  .workspace.m-full {
    position: fixed;
    left: 0;
    right: 0;
    top: 0;
    height: 100dvh;
    z-index: 1500;
    margin: 0;
    padding: env(safe-area-inset-top) 0 0;
    border: none;
    border-radius: 0;
    overscroll-behavior: contain;
  }
  .workspace.empty {
    display: none;
  }
  .ws-head {
    padding: var(--g-space-1) var(--g-space-1) 0;
  }
  .panes {
    margin-top: var(--g-space-1);
  }
  .search-bar {
    right: 8px;
  }
  /* 按键栏隐藏时由工作区自己让出底部安全区 */
  .workspace.m-full.no-keybar {
    padding-bottom: env(safe-area-inset-bottom);
  }
  .kb-fab {
    position: absolute;
    right: 12px;
    bottom: 12px;
    z-index: 5;
    width: 44px;
    height: 44px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border: 1px solid var(--g-border);
    border-radius: 50%;
    background: var(--el-bg-color);
    color: var(--el-text-color-primary);
    opacity: 0.75;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
    cursor: pointer;
    -webkit-tap-highlight-color: transparent;
  }
  .kb-fab:active {
    opacity: 1;
  }
  .search-bar .el-input {
    width: 140px;
  }
  /* 手机上放在顶部，避开右下角的键盘按钮与底部按键栏 */
  .up-chip {
    top: calc(env(safe-area-inset-top) + 60px);
    right: var(--g-space-3);
    bottom: auto;
  }
  .sb {
    min-width: 40px;
    height: 40px;
  }
  .back {
    min-width: 40px;
    height: 40px;
    padding: 0;
  }
}
</style>

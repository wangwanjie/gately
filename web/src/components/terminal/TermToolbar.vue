<template>
  <!-- 桌面：按工具栏实际宽度收缩。文件、查找、粘贴、全屏与「更多」常驻；空间足够时再按优先级展开
       快捷命令、分屏、复制、字号、配色、清屏和会话，放不下的组收进「更多」，原有分组与顺序不变 -->
  <div ref="bar" class="toolbar">
    <template v-if="!isMobile">
      <span data-fixed class="g">
        <el-tooltip :content="t('terminal.toolbar.sftp')" placement="bottom"><el-button class="tb" text :icon="FolderOpen" :disabled="!sftpEnabled" :aria-label="t('terminal.toolbar.sftp')" @click="$emit('action', 'sftp')" /></el-tooltip>
        <el-tooltip :content="t('terminal.toolbar.search')" placement="bottom"><el-button class="tb" text :icon="Search" :aria-label="t('terminal.toolbar.search')" @click="$emit('action', 'search')" /></el-tooltip>
      </span>
      <span v-show="shown('copy')" data-g="copy" class="g">
        <el-tooltip :content="t('terminal.toolbar.copySelection')" placement="bottom"><el-button class="tb" text :icon="Copy" :aria-label="t('terminal.toolbar.copySelection')" @click="$emit('action', 'copy')" /></el-tooltip>
      </span>
      <span data-fixed class="g">
        <el-tooltip :content="t('terminal.toolbar.paste')" placement="bottom"><el-button class="tb" text :icon="ClipboardPaste" :aria-label="t('terminal.toolbar.paste')" @click="$emit('action', 'paste')" /></el-tooltip>
      </span>
      <span v-show="shown('font')" data-g="font" class="g">
        <span class="sep" />
        <el-tooltip :content="t('terminal.toolbar.fontDec')" placement="bottom"><el-button class="tb" text :icon="Minus" :aria-label="t('terminal.toolbar.fontDec')" @click="$emit('action', 'font-dec')" /></el-tooltip>
        <span class="font-size">{{ fontSize }}</span>
        <el-tooltip :content="t('terminal.toolbar.fontInc')" placement="bottom"><el-button class="tb" text :icon="Plus" :aria-label="t('terminal.toolbar.fontInc')" @click="$emit('action', 'font-inc')" /></el-tooltip>
      </span>
      <span v-show="shown('theme')" data-g="theme" class="g">
        <el-dropdown trigger="click" @command="(n: string) => $emit('update:themeName', n)">
          <el-button class="tb" text :icon="Palette" :title="t('terminal.toolbar.theme')" :aria-label="t('terminal.toolbar.theme')" />
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item v-for="th in termThemes" :key="th.name" :command="th.name" :class="{ 'is-current': th.name === themeName }">
                <span class="swatch" :style="{ background: th.theme.background, borderColor: th.theme.foreground }" />{{ themeLabel(th) }}
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </span>
      <span v-show="shown('shortcuts')" data-g="shortcuts" class="g">
        <span class="sep" />
        <el-dropdown trigger="click" @command="(s: Shortcut) => $emit('shortcut', s)">
          <el-button class="tb wide" text :icon="Zap">{{ t('terminal.toolbar.shortcuts') }}</el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item v-for="(s, i) in shortcuts" :key="i" :command="s">
                {{ s.name }}<span class="sc-cmd mono">{{ s.command }}</span><span class="sc-effect">{{ effectLabel(s) }}</span>
              </el-dropdown-item>
              <el-dropdown-item v-if="!shortcuts.length" disabled>{{ t('terminal.toolbar.noShortcuts') }}</el-dropdown-item>
              <el-dropdown-item divided :icon="Settings2" @click="$emit('action', 'shortcuts-manage')">{{ t('terminal.toolbar.manageShortcuts') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </span>
      <span v-show="shown('split')" data-g="split" class="g">
        <el-dropdown trigger="click" @command="(c: string) => $emit('action', c)">
          <el-button class="tb wide" text :icon="Columns2">{{ splitMode ? t('terminal.toolbar.splitting') : t('terminal.toolbar.split') }}</el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="split-h" :icon="Columns2">{{ t('terminal.toolbar.splitH') }}</el-dropdown-item>
              <el-dropdown-item command="split-v" :icon="Rows2">{{ t('terminal.toolbar.splitV') }}</el-dropdown-item>
              <el-dropdown-item command="split-grid" :icon="LayoutGrid">{{ t('terminal.toolbar.splitGrid') }}</el-dropdown-item>
              <el-dropdown-item command="split-off" :icon="Square" :disabled="!splitMode" divided>{{ t('terminal.toolbar.splitOff') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </span>
      <span class="grow" />
      <span v-show="shown('clear')" data-g="clear" class="g">
        <el-tooltip :content="t('terminal.toolbar.clear')" placement="bottom"><el-button class="tb" text :icon="Eraser" :aria-label="t('terminal.toolbar.clear')" @click="$emit('action', 'clear')" /></el-tooltip>
      </span>
      <span v-show="shown('sessions')" data-g="sessions" class="g">
        <el-tooltip :content="t('terminal.toolbar.sessions')" placement="bottom"><el-button class="tb" text :icon="ListTree" :aria-label="t('terminal.toolbar.sessions')" @click="$emit('action', 'sessions')" /></el-tooltip>
      </span>
      <!-- 收起的工具组：按原分组与顺序列出，菜单可用键盘上下选择 -->
      <span v-if="hiddenGroups.length" data-more class="g">
        <el-dropdown trigger="click" placement="bottom-end" @command="onMore">
          <el-button class="tb" text :icon="Ellipsis" :title="t('terminal.toolbar.moreTools')" :aria-label="t('terminal.toolbar.moreTools')" />
          <template #dropdown>
            <el-dropdown-menu class="tb-more">
              <template v-for="(g, gi) in hiddenGroups" :key="g">
                <el-dropdown-item v-if="g === 'copy'" command="copy" :icon="Copy" :divided="gi > 0">{{ t('terminal.toolbar.copySelection') }}</el-dropdown-item>
                <template v-else-if="g === 'font'">
                  <el-dropdown-item command="font-inc" :icon="Plus" :divided="gi > 0">{{ t('terminal.toolbar.fontIncWithSize', { size: fontSize }) }}</el-dropdown-item>
                  <el-dropdown-item command="font-dec" :icon="Minus">{{ t('terminal.toolbar.fontDec') }}</el-dropdown-item>
                </template>
                <template v-else-if="g === 'theme'">
                  <el-dropdown-item
                    v-for="(th, ti) in termThemes"
                    :key="th.name"
                    :command="'theme:' + th.name"
                    :divided="gi > 0 && ti === 0"
                    :class="{ 'is-current': th.name === themeName }"
                  >
                    <span class="swatch" :style="{ background: th.theme.background, borderColor: th.theme.foreground }" />{{ t('terminal.toolbar.themeItem', { name: themeLabel(th) }) }}
                  </el-dropdown-item>
                </template>
                <template v-else-if="g === 'shortcuts'">
                  <el-dropdown-item v-for="(sc, si) in shortcuts" :key="'sc' + si" :command="'sc:' + si" :icon="Zap" :divided="gi > 0 && si === 0">
                    {{ sc.name }}<span class="sc-cmd mono">{{ sc.command }}</span><span class="sc-effect">{{ effectLabel(sc) }}</span>
                  </el-dropdown-item>
                  <el-dropdown-item command="shortcuts-manage" :icon="Settings2" :divided="gi > 0 && !shortcuts.length">{{ t('terminal.toolbar.manageShortcuts') }}</el-dropdown-item>
                </template>
                <template v-else-if="g === 'split'">
                  <el-dropdown-item command="split-h" :icon="Columns2" :divided="gi > 0">{{ t('terminal.toolbar.splitH') }}</el-dropdown-item>
                  <el-dropdown-item command="split-v" :icon="Rows2">{{ t('terminal.toolbar.splitV') }}</el-dropdown-item>
                  <el-dropdown-item command="split-grid" :icon="LayoutGrid">{{ t('terminal.toolbar.splitGrid') }}</el-dropdown-item>
                  <el-dropdown-item command="split-off" :icon="Square" :disabled="!splitMode">{{ t('terminal.toolbar.splitOff') }}</el-dropdown-item>
                </template>
                <el-dropdown-item v-else-if="g === 'clear'" command="clear" :icon="Eraser" :divided="gi > 0">{{ t('terminal.toolbar.clear') }}</el-dropdown-item>
                <el-dropdown-item v-else-if="g === 'sessions'" command="sessions" :icon="ListTree" :divided="gi > 0">{{ t('terminal.toolbar.sessions') }}</el-dropdown-item>
              </template>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </span>
      <span data-fixed class="g">
        <el-tooltip :content="fullscreen ? t('terminal.toolbar.exitFullscreen') : t('terminal.toolbar.fullscreen')" placement="bottom">
          <el-button class="tb" text :icon="fullscreen ? Minimize2 : Maximize2" :aria-label="fullscreen ? t('terminal.toolbar.exitFullscreen') : t('terminal.toolbar.fullscreen')" @click="$emit('action', 'fullscreen')" />
        </el-tooltip>
      </span>
    </template>

    <!-- 手机：头部只留文件与更多，搜索终端内容放在更多的第一项 -->
    <template v-else>
      <el-button class="tb" text :icon="FolderOpen" :disabled="!sftpEnabled" :aria-label="t('terminal.toolbar.fileManage')" @click="$emit('action', 'sftp')" />
      <el-dropdown trigger="click" placement="bottom-end" @command="onMore">
        <el-button class="tb" text :icon="Ellipsis" :aria-label="t('common.more')" />
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item command="search" :icon="Search">{{ t('terminal.toolbar.searchContent') }}</el-dropdown-item>
            <el-dropdown-item command="copy" :icon="Copy">{{ t('terminal.toolbar.copyMobile') }}</el-dropdown-item>
            <el-dropdown-item command="paste" :icon="ClipboardPaste">{{ t('terminal.toolbar.paste') }}</el-dropdown-item>
            <el-dropdown-item command="clips" :icon="ClipboardList">{{ t('terminal.toolbar.clips') }}</el-dropdown-item>
            <el-dropdown-item command="font-inc" :icon="Plus">{{ t('terminal.toolbar.fontIncWithSize', { size: fontSize }) }}</el-dropdown-item>
            <el-dropdown-item command="font-dec" :icon="Minus">{{ t('terminal.toolbar.fontDec') }}</el-dropdown-item>
            <el-dropdown-item command="clear" :icon="Eraser">{{ t('terminal.toolbar.clear') }}</el-dropdown-item>
            <el-dropdown-item command="sessions" :icon="ListTree">{{ t('terminal.toolbar.sessions') }}</el-dropdown-item>
            <el-dropdown-item command="shortcuts-manage" :icon="Settings2">{{ t('terminal.toolbar.manageShortcuts') }}</el-dropdown-item>
            <el-dropdown-item command="keybar-pin" :icon="keybarPinned ? SquareCheck : Square">{{ t('terminal.toolbar.keybarPinned') }}</el-dropdown-item>
            <el-dropdown-item
              v-for="th in termThemes"
              :key="th.name"
              :command="'theme:' + th.name"
              :divided="th.name === termThemes[0].name"
              :class="{ 'is-current': th.name === themeName }"
            >
              <span class="swatch" :style="{ background: th.theme.background, borderColor: th.theme.foreground }" />{{ t('terminal.toolbar.themeItem', { name: themeLabel(th) }) }}
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  ClipboardList, ClipboardPaste, Columns2, Copy, Ellipsis, Eraser, FolderOpen, LayoutGrid, ListTree, Maximize2, Minimize2, Minus, Palette, Plus, Rows2, Search, Settings2, Square, SquareCheck, Zap,
} from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { termThemes, themeLabel } from './themes'
import { fitToolbar } from './termIdentity'
import { shortcutEffect } from './termSessions'
import type { Shortcut } from './types'

const { t, locale } = useI18n()

const props = defineProps<{
  isMobile: boolean
  sftpEnabled: boolean
  fontSize: number
  themeName: string
  shortcuts: Shortcut[]
  splitMode: boolean
  fullscreen: boolean
  keybarPinned?: boolean
}>()
const emit = defineEmits<{
  action: [name: string]
  'update:themeName': [name: string]
  shortcut: [s: Shortcut]
}>()

// 可选工具组按显示顺序列出；PRIORITY 为空间不足时的保留顺序
const GROUPS = ['copy', 'font', 'theme', 'shortcuts', 'split', 'clear', 'sessions'] as const
const PRIORITY = ['shortcuts', 'split', 'copy', 'font', 'theme', 'clear', 'sessions']
// 工具组之间的间距（--g-space-0）
const GAP = 2

const bar = ref<HTMLElement>()
// visible 为直接显示的工具组；初始全部显示以便量取宽度
const visible = ref<Set<string>>(new Set(GROUPS))
// widths 为各组最近一次显示时量到的宽度，隐藏后沿用
const widths = new Map<string, number>()
let moreWidth = 32
let frame = 0
let ro: ResizeObserver | undefined

const hiddenGroups = computed(() => GROUPS.filter((g) => !visible.value.has(g)))

function shown(g: string): boolean {
  return visible.value.has(g)
}

// measure 量取常驻按钮与各组宽度，按工具栏宽度重新分配
function measure() {
  const el = bar.value
  if (!el || props.isMobile) {
    return
  }
  let fixed = 0
  el.querySelectorAll<HTMLElement>('[data-fixed]').forEach((n) => {
    fixed += n.offsetWidth + GAP
  })
  el.querySelectorAll<HTMLElement>('[data-g]').forEach((n) => {
    if (n.offsetWidth > 0 && n.dataset.g) {
      widths.set(n.dataset.g, n.offsetWidth + GAP)
    }
  })
  const more = el.querySelector<HTMLElement>('[data-more]')
  if (more && more.offsetWidth > 0) {
    moreWidth = more.offsetWidth + GAP
  }
  const next = fitToolbar(el.clientWidth, fixed, moreWidth, GROUPS.map((key) => ({ key, width: widths.get(key) ?? 0 })), PRIORITY)
  const cur = visible.value
  if (next.size !== cur.size || [...next].some((k) => !cur.has(k))) {
    visible.value = next
  }
}

function schedule() {
  if (frame) {
    return
  }
  frame = requestAnimationFrame(() => {
    frame = 0
    measure()
  })
}

// remeasureAll 文案宽度变了（切换语言、分屏中/分屏、快捷命令标签）时先全部显示，量完再分配
async function remeasureAll() {
  widths.clear()
  visible.value = new Set(GROUPS)
  await nextTick()
  schedule()
}

onMounted(() => {
  if (bar.value) {
    ro = new ResizeObserver(schedule)
    ro.observe(bar.value)
  }
  schedule()
})
onBeforeUnmount(() => {
  ro?.disconnect()
  if (frame) {
    cancelAnimationFrame(frame)
  }
})
watch([locale, () => props.splitMode, () => props.isMobile], remeasureAll)
watch(() => props.fontSize, schedule)

// effectLabel 标明快捷命令的发送效果：填入、发送并回车，或多行逐行执行
function effectLabel(s: Shortcut): string {
  const e = shortcutEffect(s.command, s.sendEnter)
  return t(`terminal.sc.${e.kind}`, { count: e.lines })
}

function onMore(cmd: string) {
  if (cmd.startsWith('theme:')) {
    emit('update:themeName', cmd.slice(6))
    return
  }
  if (cmd.startsWith('sc:')) {
    const s = props.shortcuts[Number(cmd.slice(3))]
    if (s) {
      emit('shortcut', s)
    }
    return
  }
  emit('action', cmd)
}
</script>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  gap: var(--g-space-0);
  flex-shrink: 0;
  min-width: 0;
  overflow: hidden;
}
.g {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-0);
  flex-shrink: 0;
}
.g :deep(.el-button + .el-button) {
  margin-left: 0;
}
.toolbar :deep(.el-button + .el-button) {
  margin-left: 0;
}
.tb {
  padding: var(--g-space-3);
  min-width: 32px;
}
.tb.wide {
  padding: var(--g-space-3) var(--g-space-4);
}
.sep {
  width: 1px;
  height: 18px;
  margin: 0 var(--g-space-1);
  background: var(--g-border);
}
.grow {
  flex: 1;
}
.font-size {
  min-width: 22px;
  text-align: center;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.swatch {
  display: inline-block;
  width: 14px;
  height: 14px;
  margin-right: var(--g-space-3);
  border: 1px solid;
  border-radius: var(--g-radius-xs);
  vertical-align: -2px;
}
.sc-cmd {
  margin-left: var(--g-space-5);
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.sc-effect {
  margin-left: var(--g-space-4);
  font-size: var(--g-fs-xs);
  color: var(--el-text-color-secondary);
}
.is-current {
  color: var(--g-text-primary);
}
@media (max-width: 767.98px) {
  .tb {
    min-width: 40px;
    height: 40px;
    padding: 0;
  }
}
</style>

<template>
  <div
    ref="head"
    class="page-head"
    :class="{ 'is-sticky': sticky, 'is-stuck': sticky && stuck }"
    :style="layout ? { '--ph-offset': layout.offset + 'px' } : undefined"
  >
    <div ref="main" class="page-head-main">
      <div v-if="icon" class="page-head-icon">
        <component :is="icon" :size="20" :stroke-width="2" />
      </div>
      <div class="page-head-text">
        <div class="page-head-title">
          <h1>{{ title }}</h1>
          <!-- 本页对应的官网文档，按界面语言打开 -->
          <a v-if="doc" class="page-head-doc" :href="docHref" target="_blank" rel="noopener noreferrer" :title="t('common.docsTitle')">
            <BookOpen :size="14" aria-hidden="true" />{{ t('common.docs') }}
          </a>
        </div>
        <!-- 桌面端说明只占一行，超长时省略，完整内容在悬停提示里；手机上完整换行显示 -->
        <p v-if="desc" :title="isMobile ? undefined : desc">{{ desc }}</p>
      </div>
    </div>
    <div v-if="$slots.default" ref="actions" class="page-head-actions">
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useSlots, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { BookOpen } from 'lucide-vue-next'
import { useIsMobile } from '../composables/useIsMobile'
import { docsUrl } from '../docsUrl'
import { headLayout, headOwner, isStuck, type HeadLayout } from '../stickyHead'
import { applyCompact } from '../headCompact'

// doc 为官网文档路径（/docs/ 之后的部分，可带锚点，如 modules/web#proxy-options），为空时不显示文档链接
const props = defineProps<{ title: string; desc?: string; icon?: Component; doc?: string }>()
const { t, locale } = useI18n()
const docHref = computed(() => (props.doc ? docsUrl(locale.value, '/docs/' + props.doc) : ''))

// 页面头部吸顶（issue #64）：有操作栏的头部吸在顶栏下方，长列表滚动时操作栏始终可用。
// 只改 sticky 的 top，不改变头部在文档流里的高度，滚动时内容不会跳动。
const head = ref<HTMLElement>()
const main = ref<HTMLElement>()
const actions = ref<HTMLElement>()
const layout = ref<HeadLayout | null>(null)
// 是否已吸住，只用于显示底部分隔阴影
const stuck = ref(false)
const isMobile = useIsMobile()
const slots = useSlots()
// 只有带操作栏的头部才吸顶；标题本身已显示在顶栏面包屑里
const sticky = computed(() => !!slots.default)

let headerH = 56
let frame = 0
// 窗口尺寸变化后需要在下一帧重新量取
let dirty = false
let ro: ResizeObserver | undefined
// 紧凑模式（见 headCompact.ts）：头部宽度或操作区内容变化时重新判断，每帧最多一次
let compactRo: ResizeObserver | undefined
let compactMo: MutationObserver | undefined
let compactFrame = 0
let lastHeadWidth = -1
// me 标识写入者，卸载时只清理自己写的 --g-page-head-h
const me = Symbol('page-head')

const root = document.documentElement

// measure 重新量取头部尺寸；字号、语言、窗口宽度或按钮数量变化都会触发。
function measure() {
  const el = head.value
  if (!el || !main.value) {
    return
  }
  headerH = parseFloat(getComputedStyle(root).getPropertyValue('--g-header-h')) || 56
  // 用相对头部边框顶端的距离，不依赖 offsetParent，吸住与否都不影响差值
  const box = el.getBoundingClientRect()
  const m = main.value.getBoundingClientRect()
  layout.value = headLayout({
    headHeight: box.height,
    mainTop: m.top - box.top,
    mainHeight: m.height,
    actionsTop: actions.value ? actions.value.getBoundingClientRect().top - box.top : null,
  })
  // 吸住后露出的高度发布给页内工具栏（g-sticky-bar）、锚点留白等使用
  headOwner.current = me
  root.style.setProperty('--g-page-head-h', (layout.value?.visible ?? 0) + 'px')
  update()
}

// update 在每帧最多执行一次，只读取位置并切换吸住状态
function update() {
  frame = 0
  if (dirty) {
    dirty = false
    // measure 末尾会再次调用 update
    measure()
    return
  }
  const el = head.value
  const l = layout.value
  stuck.value = !!el && !!l && isStuck(el.getBoundingClientRect().top, headerH, l.offset)
}

function schedule() {
  if (!frame) {
    frame = requestAnimationFrame(update)
  }
}

// 窗口尺寸变化（旋转屏幕、浏览器工具栏伸缩）时重新量取；ResizeObserver 之外的兜底
function onResize() {
  dirty = true
  schedule()
}

// checkCompact 在下一帧判断操作区是否放得下一行；手机布局不使用紧凑模式
function checkCompact() {
  if (compactFrame) {
    return
  }
  compactFrame = requestAnimationFrame(() => {
    compactFrame = 0
    if (actions.value) {
      applyCompact(actions.value, !isMobile.value)
    }
  })
}

onMounted(() => {
  measure()
  if (actions.value && head.value) {
    // 只在头部宽度变化时重判：紧凑模式切换只改变操作区高度，不会反过来触发，避免来回切换
    compactRo = new ResizeObserver((entries) => {
      const w = Math.round(entries[0]?.contentRect.width ?? 0)
      if (w !== lastHeadWidth) {
        lastHeadWidth = w
        checkCompact()
      }
    })
    compactRo.observe(head.value)
    // 按钮增减、文字变化（切换语言、数据加载后出现批量与排序）时重判；不监听属性，补悬停提示不会触发自身
    compactMo = new MutationObserver(checkCompact)
    compactMo.observe(actions.value, { childList: true, subtree: true, characterData: true })
    checkCompact()
  }
  ro = new ResizeObserver(() => measure())
  if (head.value) {
    ro.observe(head.value)
  }
  if (actions.value) {
    ro.observe(actions.value)
  }
  window.addEventListener('scroll', schedule, { passive: true })
  window.addEventListener('resize', onResize, { passive: true })
})

// 断点切换时 --g-header-h 随之变化，需要重新量取
watch(isMobile, () => nextTick(() => {
  measure()
  checkCompact()
}))

onBeforeUnmount(() => {
  ro?.disconnect()
  compactRo?.disconnect()
  compactMo?.disconnect()
  if (compactFrame) {
    cancelAnimationFrame(compactFrame)
  }
  window.removeEventListener('scroll', schedule)
  window.removeEventListener('resize', onResize)
  if (frame) {
    cancelAnimationFrame(frame)
  }
  // 新页面的头部可能已经写入了自己的值，只有最后写入者仍是本组件时才清除
  if (headOwner.current === me) {
    headOwner.current = null
    root.style.removeProperty('--g-page-head-h')
  }
})
</script>

<style scoped>
.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-5) var(--g-space-6);
  flex-wrap: wrap;
  margin-bottom: var(--g-space-6);
}
/* 吸顶：向外扩到内容区左右边缘并铺上页面底色，列表滚到下面时被完整遮住。
   上下内边距与负外边距相互抵消，头部在文档流里的位置和高度与不吸顶时一致。 */
.page-head.is-sticky {
  position: sticky;
  top: calc(var(--g-header-h) - var(--ph-offset, 0px));
  z-index: 8;
  margin: -10px calc(-1 * var(--g-content-px)) 4px;
  padding: 10px var(--g-content-px) 12px;
  background: var(--el-bg-color-page);
  transition: box-shadow var(--g-dur) var(--g-ease);
}
.page-head.is-stuck {
  box-shadow:
    0 1px 0 var(--g-border),
    var(--g-shadow-md);
}
.page-head-main {
  display: flex;
  align-items: center;
  gap: var(--g-space-5);
  min-width: 0;
}
.page-head-icon {
  width: 40px;
  height: 40px;
  border-radius: var(--g-radius-sm);
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--g-text-primary);
  background: var(--el-color-primary-light-9);
  flex-shrink: 0;
}
.page-head-text {
  min-width: 0;
}
.page-head-title {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: var(--g-space-0) var(--g-space-4);
}
.page-head-doc {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-0);
  font-size: var(--g-fs-md);
  color: var(--g-text-primary);
  text-decoration: none;
  white-space: nowrap;
}
.page-head-doc:hover {
  text-decoration: underline;
}
.page-head-doc:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
  border-radius: var(--g-radius-xs);
}
/* 页面标题是每页唯一的 h1（读屏按标题层级导航），用页面标题字阶 */
h1 {
  margin: 0;
  font-size: var(--g-fs-xl);
  font-weight: 600;
  line-height: 1.3;
}
p {
  margin: var(--g-space-0) 0 0;
  font-size: var(--g-fs-md);
  color: var(--el-text-color-secondary);
  line-height: 1.5;
}
.page-head-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.page-head-actions :deep(.el-button + .el-button) {
  margin-left: 0;
}
/* 紧凑模式（headCompact.ts，操作区放不下一行时才启用）：次要按钮只留图标，文字视觉隐藏但读屏仍能读到，
   悬停提示由脚本补上；主按钮保留文字 */
.page-head-actions.is-compact :deep(.el-button:not(.el-button--primary):has(> .el-icon)) {
  padding-left: var(--g-space-3);
  padding-right: var(--g-space-3);
}
.page-head-actions.is-compact :deep(.el-button:not(.el-button--primary):has(> .el-icon) > span:not(.el-icon)) {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
  border: 0;
}
/* 桌面端标题区与操作区始终同一行（1366 以下宽度、德语/俄语/法语等长文案也不折成两行）：
   标题区可收缩，标题与说明各占一行并省略；操作按钮多时在操作区内部换行，靠右对齐 */
@media (min-width: 768px) {
  .page-head {
    flex-wrap: nowrap;
  }
  /* 标题区至少保留约 14 个字宽，其余空间都给操作区，按钮多时在操作区内换行 */
  .page-head-main {
    flex: 1 1 0;
    min-width: min(14em, 40%);
  }
  .page-head-text {
    flex: 1 1 auto;
  }
  .page-head-title {
    flex-wrap: nowrap;
    min-width: 0;
  }
  h1,
  p {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .page-head-actions {
    flex: 0 1 auto;
    justify-content: flex-end;
  }
}
@media (max-width: 767.98px) {
  .page-head {
    align-items: flex-start;
    flex-direction: column;
  }
  .page-head-icon {
    width: 36px;
    height: 36px;
  }
  .page-head-actions {
    width: 100%;
  }
  /* 操作区里的搜索框占满同一行剩余宽度：紧跟其后的按钮被推到最右，最右按钮与页面右边缘对齐；
     按钮多到一行放不下时，搜索框至少保留约 9 个字宽，其余按钮换到下一行。
     flex-basis 优先于各页给搜索框写的桌面宽度，手机上不用再单独覆盖 */
  .page-head-actions > :deep(.el-input) {
    flex: 1 1 9em;
    min-width: 0;
  }
}
@media (prefers-reduced-motion: reduce) {
  .page-head.is-sticky {
    transition: none;
  }
}
</style>

<template>
  <!-- 列表项卡片：桌面与移动端共用一套模板，字段区按宽度自动换列 -->
  <!-- clickable 时整张卡片可点击（空白处点击或键盘 Enter/空格触发 open 事件），悬停有底色与阴影反馈 -->
  <div
    class="entity"
    :class="{ 'is-off': off, 'is-compact': compact, 'is-dense': dense, 'is-clickable': clickable }"
    :tabindex="clickable ? 0 : undefined"
    :aria-label="clickable ? clickLabel : undefined"
    @click="onRootClick"
    @keydown.enter.space="onRootKey"
  >
    <div class="entity-head">
      <button
        v-if="collapsible"
        type="button"
        class="entity-toggle"
        :class="{ 'is-collapsed': collapsed }"
        :aria-expanded="!collapsed"
        :aria-label="collapsed ? t('common.expand') : t('common.collapse')"
        :title="collapsed ? t('common.expand') : t('common.collapse')"
        @click="emit('update:collapsed', !collapsed)"
      >
        <ChevronDown :size="16" />
      </button>
      <div v-if="$slots.lead" class="entity-lead"><slot name="lead" /></div>
      <div class="entity-titles">
        <div class="entity-title"><slot name="title" /></div>
        <div v-if="$slots.sub" class="entity-sub"><slot name="sub" /></div>
      </div>
      <div v-if="$slots.status" class="entity-status"><slot name="status" /></div>
    </div>
    <div v-if="$slots.default" class="entity-body"><slot /></div>
    <div v-if="$slots.extra && !(collapsible && collapsed)" class="entity-extra"><slot name="extra" /></div>
    <div v-if="$slots.actions || $slots.meta || (collapsible && collapsed && collapsedHint)" class="entity-foot">
      <div class="entity-meta">
        <!-- 收起后在底部提示被隐藏的条目数，点击即可展开 -->
        <span v-if="collapsible && collapsed && collapsedHint" class="entity-collapsed-hint" @click="emit('update:collapsed', false)">{{ collapsedHint }}</span>
        <slot name="meta" />
      </div>
      <div class="entity-actions"><slot name="actions" /></div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ChevronDown } from 'lucide-vue-next'

// off 为 true 时整体置灰，表示该项已停用；compact 为 true 时压缩成单行（仅桌面宽度生效）
// collapsible 为 true 时标题左侧显示展开/收起按钮，收起后隐藏 extra 区（组内列表），collapsedHint 为收起后底部的提示文字
// dense 为 true 时收紧卡片的内边距与字段间距，备注只占一行，同屏能看到更多条目（用于 DDNS、证书、端口转发等高频列表）
// clickable 为 true 时整张卡片可点击：点在空白处（非按钮、链接、输入、开关，且没有正在选中文字）或键盘聚焦后按 Enter/空格时触发 open；
// clickLabel 为可点击卡片的无障碍名称（如「编辑 xxx」）。原生 click 仍透传到根元素，旧用法不受影响
const props = defineProps<{
  off?: boolean
  compact?: boolean
  collapsible?: boolean
  collapsed?: boolean
  collapsedHint?: string
  dense?: boolean
  clickable?: boolean
  clickLabel?: string
}>()
const emit = defineEmits<{ 'update:collapsed': [value: boolean]; open: [e: MouseEvent | KeyboardEvent] }>()
const { t } = useI18n()

// isInteractive 判断点击是否落在卡片里的交互控件上，这些控件各自处理点击，不当作打开卡片
function isInteractive(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null
  return !!el?.closest?.('a, button, input, textarea, select, label, [role="button"], [role="switch"], [role="checkbox"], .el-switch, .el-checkbox, .el-dropdown, .el-select')
}

function onRootClick(e: MouseEvent) {
  if (!props.clickable) {
    return
  }
  if (isInteractive(e.target)) {
    return
  }
  // 拖选文字时不打开，方便复制卡片里的地址
  if (window.getSelection()?.toString()) {
    return
  }
  emit('open', e)
}

function onRootKey(e: KeyboardEvent) {
  // 只响应卡片本身获得焦点时的按键，卡片里的按钮、输入框按 Enter 不受影响
  if (!props.clickable || e.target !== e.currentTarget) {
    return
  }
  e.preventDefault()
  emit('open', e)
}
</script>

<style scoped>
.entity {
  background: var(--el-bg-color);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius);
  transition: border-color var(--g-dur-fast) var(--g-ease), box-shadow var(--g-dur-fast) var(--g-ease), background-color var(--g-dur-fast) var(--g-ease);
  min-width: 0;
  /* 网格中同一行的卡片等高：纵向排列，操作栏贴底，各卡片的按钮才能上下对齐 */
  display: flex;
  flex-direction: column;
}
/* 悬停效果只给有鼠标的设备：触屏上 :hover 会在点击后一直保留，点卡片里的按钮时整张卡片像在闪 */
@media (hover: hover) {
  .entity:hover {
    border-color: var(--el-border-color);
  }
  .entity.is-clickable:hover {
    box-shadow: var(--g-shadow-sm);
    background-image: linear-gradient(var(--g-hover-bg), var(--g-hover-bg));
  }
}
/* 可点击的卡片：手形指针、悬停浮起阴影与浅底色，键盘聚焦显示焦点环 */
.entity.is-clickable {
  cursor: pointer;
}
/* 按下反馈：只在按到卡片空白处时出现（按在卡片里的按钮、开关上时由 :has 排除），代替系统的整块点击高亮 */
.entity.is-clickable:active:not(:has(button:active, a:active, input:active, .el-switch:active, [role='button']:active)) {
  background-image: linear-gradient(var(--g-hover-bg), var(--g-hover-bg));
}
.entity.is-clickable:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
.entity-head {
  display: flex;
  align-items: center;
  gap: var(--g-space-5);
  padding: var(--g-space-5) var(--g-space-6) 0;
}
.entity-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  width: 24px;
  height: 24px;
  margin-right: calc(-1 * var(--g-space-1));
  padding: 0;
  border: none;
  border-radius: var(--g-radius-xs);
  background: transparent;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  transition: background-color var(--g-dur-fast) var(--g-ease), color var(--g-dur-fast) var(--g-ease);
}
.entity-toggle:hover {
  background: var(--el-fill-color-light);
  color: var(--el-text-color-primary);
}
.entity-toggle:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
.entity-toggle svg {
  transition: transform var(--g-dur) var(--g-ease);
}
.entity-toggle.is-collapsed svg {
  transform: rotate(-90deg);
}
.entity-collapsed-hint {
  cursor: pointer;
}
.entity-collapsed-hint:hover {
  color: var(--g-text-primary);
}
.entity-lead {
  display: flex;
  align-items: center;
  flex-shrink: 0;
}
.entity-titles {
  flex: 1;
  min-width: 0;
}
.entity-title {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-2) var(--g-space-3);
  font-weight: 600;
  font-size: var(--g-fs-base);
  line-height: 1.4;
  word-break: break-all;
}
.entity-sub {
  margin-top: var(--g-space-0);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  word-break: break-all;
}
.entity-status {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  max-width: 45%;
}
.entity-body {
  display: grid;
  /* 卡片只有 400px 左右宽时也排成两列，一行放得下的字段不换行 */
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 150px), 1fr));
  gap: var(--g-space-5) var(--g-space-6);
  padding: var(--g-space-5) var(--g-space-6);
}
.entity-extra {
  padding: 0 var(--g-space-6) var(--g-space-5);
}
.entity-head + .entity-extra {
  padding-top: var(--g-space-5);
}
.entity-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: var(--g-space-2) var(--g-space-5);
  padding: var(--g-space-1) var(--g-space-3) var(--g-space-1) var(--g-space-6);
  border-top: 1px solid var(--g-border);
  min-height: 36px;
}
.entity-foot {
  margin-top: auto;
}
/* 没有字段区与扩展区时，标题与操作栏之间保留间距 */
.entity-head:has(+ .entity-foot) {
  padding-bottom: var(--g-space-5);
}
.entity-meta {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-1) var(--g-space-5);
  min-width: 0;
}
.entity-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-0);
  margin-left: auto;
}
.entity-actions :deep(.el-button + .el-button) {
  margin-left: 0;
}

.is-off .entity-title {
  color: var(--el-text-color-secondary);
}
.is-off .entity-body,
.is-off .entity-extra {
  opacity: 0.6;
}
/* 密集模式：收紧内边距与间距，备注单行省略（完整内容在 title 中） */
.is-dense .entity-head {
  padding-top: var(--g-space-4);
}
.is-dense .entity-head:has(+ .entity-foot) {
  padding-bottom: var(--g-space-4);
}
.is-dense .entity-body {
  gap: var(--g-space-3) var(--g-space-6);
  padding: var(--g-space-4) var(--g-space-6);
}
.is-dense .entity-head + .entity-extra {
  padding-top: var(--g-space-4);
}
.is-dense .entity-extra {
  padding-bottom: var(--g-space-4);
}
.is-dense .entity-foot {
  min-height: 32px;
  padding-top: var(--g-space-0);
  padding-bottom: var(--g-space-0);
}
.is-dense :deep(.field-label) {
  margin-bottom: 1px;
}
.is-dense .entity-sub {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  word-break: normal;
}
@media (max-width: 767.98px) {
  .is-dense .entity-head {
    padding: var(--g-space-3) var(--g-space-5) 0;
  }
  .is-dense .entity-head:has(+ .entity-foot) {
    padding-bottom: var(--g-space-3);
  }
  .is-dense .entity-title {
    font-size: var(--g-fs-base);
  }
  .is-dense .entity-body {
    padding: var(--g-space-3) var(--g-space-5);
    gap: var(--g-space-2) var(--g-space-5);
  }
  .is-dense .entity-head + .entity-extra {
    padding-top: var(--g-space-3);
  }
  .is-dense .entity-extra {
    padding: 0 var(--g-space-5) var(--g-space-3);
  }
  .is-dense .entity-foot {
    padding: 0 var(--g-space-1) 0 var(--g-space-5);
  }
}
/* 紧凑视图：标题、状态、字段、操作排成一行，字段不显示标签，超长内容省略 */
@media (min-width: 768px) {
  .is-compact {
    display: flex;
    flex-direction: row;
    align-items: center;
    flex-wrap: wrap;
    column-gap: var(--g-space-5);
    padding: 0 var(--g-space-3) 0 var(--g-space-5);
    min-height: 40px;
  }
  .is-compact .entity-head {
    /* 名称、标签、状态同占一列，随卡片宽度加宽，避免名称被挤成省略号 */
    flex: 0 0 clamp(340px, 40%, 480px);
    min-width: 0;
    padding: 0;
    gap: var(--g-space-4);
  }
  .is-compact .entity-title {
    flex-wrap: nowrap;
    font-size: var(--g-fs-base);
  }
  .is-compact .entity-title :deep(> span:first-child) {
    min-width: 8em;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .is-compact .entity-title :deep(> *:not(:first-child)) {
    flex-shrink: 0;
    flex-wrap: nowrap;
    white-space: nowrap;
  }
  .is-compact .entity-sub {
    display: none;
  }
  .is-compact .entity-body {
    flex: 1 1 0;
    min-width: 0;
    display: flex;
    gap: var(--g-space-5);
    padding: 0;
  }
  .is-compact .entity-body :deep(.field) {
    flex: 1 1 0;
    min-width: 0;
  }
  .is-compact .entity-body :deep(.field.wide) {
    flex: 2 1 0;
  }
  .is-compact .entity-body :deep(.field-label) {
    display: none;
  }
  .is-compact .entity-body :deep(.field-value) {
    font-size: var(--g-fs-sm);
    line-height: 1.4;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  /* 字段内的多行内容（端口、更新状态、次要说明）并入同一行 */
  .is-compact .entity-body :deep(.field-value > div) {
    display: inline;
    margin: 0 0 0 var(--g-space-2);
  }
  .is-compact .entity-body :deep(.field-value > div:first-child) {
    margin-left: 0;
  }
  .is-compact .entity-extra {
    flex: 1 0 100%;
    order: 9;
    padding: 0 0 var(--g-space-2);
  }
  .is-compact .entity-head + .entity-extra {
    padding-top: 0;
  }
  .is-compact .entity-foot {
    margin-top: 0;
    flex: 0 0 auto;
    padding: 0;
    min-height: 0;
    border-top: none;
    flex-wrap: nowrap;
  }
  .is-compact .entity-head:has(+ .entity-foot) {
    padding-bottom: 0;
  }
  .is-compact .entity-meta {
    display: none;
  }

}
@media (max-width: 767.98px) {
  .entity-head {
    padding: var(--g-space-5) var(--g-space-5) 0;
    gap: var(--g-space-4);
    align-items: flex-start;
  }
  .entity-lead {
    padding-top: var(--g-space-0);
  }
  .entity-body {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    padding: var(--g-space-5);
    gap: var(--g-space-4) var(--g-space-5);
  }
  .entity-extra {
    padding: 0 var(--g-space-5) var(--g-space-5);
  }
  .entity-foot {
    padding: var(--g-space-2) var(--g-space-3) var(--g-space-2) var(--g-space-5);
  }
}
/* 手机上点击区域至少 40px（视觉大小不变，用内边距与负外边距扩大可点范围） */
@media (max-width: 767.98px) {
  .entity-toggle {
    width: 40px;
    height: 40px;
    margin: calc(-1 * var(--g-space-3)) calc(-1 * var(--g-space-3)) calc(-1 * var(--g-space-3)) calc(-1 * var(--g-space-4));
  }
}
</style>

<!-- 插槽里的开关不带本组件的 scoped 标记，这几条规则不能写在 scoped 样式里 -->
<style>
/* 操作栏以开关开头时，开关固定在左侧，按钮换行后与第一个按钮的左边对齐，而不是退回到开关下面 */
.entity-actions:has(> .el-switch:first-child) {
  position: relative;
  /* 开关宽度（约 40px）加左右留白 */
  padding-left: calc(40px + var(--g-space-5));
}
.entity-actions > .el-switch:first-child {
  position: absolute;
  left: 8px;
  top: 2px;
}
/* 紧凑视图单行排列，开关回到正常流 */
@media (min-width: 768px) {
  .is-compact .entity-actions:has(> .el-switch:first-child) {
    position: static;
    padding-left: 0;
  }
  .is-compact .entity-actions > .el-switch:first-child {
    position: static;
  }
}
</style>

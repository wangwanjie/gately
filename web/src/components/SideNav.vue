<template>
  <!-- 分组侧边导航：桌面侧栏与移动端抽屉共用 -->
  <nav class="side-nav" :class="{ collapsed }" :aria-label="t('sideNav.ariaLabel')">
    <div class="brand">
      <AppLogo :size="30" />
      <div v-if="!collapsed" class="brand-text">
        <div class="brand-name">Gately</div>
        <div class="brand-sub">{{ t('sideNav.brandSub') }}</div>
      </div>
    </div>
    <!-- 全局搜索入口：点击打开命令面板，快捷键 Ctrl/⌘+K -->
    <div class="search-row">
      <el-tooltip :content="searchLabel" placement="right" :disabled="!collapsed" :show-after="200">
        <button type="button" class="search-btn" :aria-label="searchLabel" aria-haspopup="dialog" data-test="nav-search" @click="$emit('search')">
          <Search :size="16" class="nav-icon" aria-hidden="true" />
          <template v-if="!collapsed">
            <span class="search-text">{{ t('palette.open') }}</span>
            <!-- 手机抽屉里没有实体键盘，不显示快捷键 -->
            <kbd v-if="!collapsible" class="search-kbd">{{ shortcut }}</kbd>
          </template>
        </button>
      </el-tooltip>
    </div>
    <div class="groups">
      <div v-for="g in visibleNavGroups" :key="g.titleKey" class="group">
        <!-- 手机抽屉里分组可折叠，默认只展开当前页面所在的分组 -->
        <button
          v-if="g.titleKey && !collapsed && collapsible"
          type="button"
          class="group-title group-toggle"
          :aria-expanded="isOpen(g.titleKey)"
          @click="toggleGroup(g.titleKey)"
        >
          <span>{{ t(g.titleKey) }}</span>
          <ChevronRight :size="14" class="group-chevron" :class="{ open: isOpen(g.titleKey) }" aria-hidden="true" />
        </button>
        <div v-else-if="g.titleKey && !collapsed" class="group-title">{{ t(g.titleKey) }}</div>
        <div v-else-if="g.titleKey" class="group-sep" />
        <template v-if="!collapsible || !g.titleKey || isOpen(g.titleKey)">
          <el-tooltip v-for="it in g.items" :key="it.path" :content="t(it.titleKey)" placement="right" :disabled="!collapsed" :show-after="200">
            <router-link :to="it.path" class="nav-item" :class="{ active: isActive(it.path) }" @click="$emit('navigate')">
              <component :is="it.icon" :size="18" :stroke-width="isActive(it.path) ? 2.2 : 1.9" class="nav-icon" />
              <span v-if="!collapsed" class="nav-text">{{ t(it.titleKey) }}</span>
            </router-link>
          </el-tooltip>
        </template>
      </div>
    </div>
    <AddFeaturesLink :collapsed="collapsed" @navigate="$emit('navigate')" />
  </nav>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ChevronRight, Search } from 'lucide-vue-next'
import AppLogo from './AppLogo.vue'
import AddFeaturesLink from './AddFeaturesLink.vue'
import { navByPath, navGroups, visibleNavGroups } from '../nav'

// collapsible 为分组是否可折叠（手机抽屉）
const props = defineProps<{ collapsed?: boolean; collapsible?: boolean }>()
defineEmits<{ navigate: []; search: [] }>()

const route = useRoute()
const { t } = useI18n()

// 快捷键提示按系统显示：macOS / iOS 为 ⌘K，其他为 Ctrl K
const shortcut = /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent) ? '⌘K' : 'Ctrl K'
const searchLabel = computed(() => `${t('palette.open')} (${shortcut})`)

function isActive(path: string) {
  return route.path === path || route.path.startsWith(path + '/')
}

// currentGroup 返回当前页面所在分组的键名（不在任何分组时为空串）
function currentGroup(): string {
  const item = navByPath(route.path)
  return navGroups.find((g) => item && g.items.includes(item))?.titleKey ?? ''
}

// 展开的分组：默认全部展开，用户可以手动收起；切换页面时保留手动收起的状态，只确保当前页面所在分组展开
const openGroups = ref(new Set<string>(navGroups.map((g) => g.titleKey).filter(Boolean)))
watch(
  () => route.path,
  () => {
    const cur = currentGroup()
    if (cur && !openGroups.value.has(cur)) {
      const next = new Set(openGroups.value)
      next.add(cur)
      openGroups.value = next
    }
  },
)

function isOpen(key: string) {
  return !props.collapsible || openGroups.value.has(key)
}

function toggleGroup(key: string) {
  const next = new Set(openGroups.value)
  if (next.has(key)) {
    next.delete(key)
  } else {
    next.add(key)
  }
  openGroups.value = next
}
</script>

<style scoped>
.side-nav {
  height: 100%;
  display: flex;
  flex-direction: column;
  background: var(--g-sidebar-bg);
}
.brand {
  height: 60px;
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  padding: 0 var(--g-space-6);
  flex-shrink: 0;
}
.collapsed .brand {
  justify-content: center;
  padding: 0;
}
.brand-name {
  font-weight: 700;
  font-size: var(--g-fs-lg);
  letter-spacing: 0.2px;
  line-height: 1.2;
}
.brand-sub {
  font-size: var(--g-fs-xs);
  color: var(--el-text-color-secondary);
}
.search-row {
  padding: var(--g-space-0) var(--g-space-4) var(--g-space-2);
  flex-shrink: 0;
}
.search-btn {
  width: 100%;
  height: 36px;
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  padding: 0 var(--g-space-3) 0 var(--g-space-4);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
  background: var(--el-bg-color);
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-md);
  cursor: pointer;
  transition: border-color var(--g-dur-fast) var(--g-ease), color var(--g-dur-fast) var(--g-ease);
}
.search-btn:hover {
  border-color: var(--el-color-primary-light-5);
  color: var(--el-text-color-regular);
}
.search-btn:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
.collapsed .search-btn {
  justify-content: center;
  padding: 0;
}
.search-text {
  flex: 1;
  min-width: 0;
  text-align: left;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.search-kbd {
  flex-shrink: 0;
  padding: 1px var(--g-space-1);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-xs);
  font-family: inherit;
  font-size: var(--g-fs-xs);
  background: var(--el-fill-color-light);
}
.groups {
  flex: 1;
  overflow-y: auto;
  /* 滚动条固定占用右侧内边距的位置，出现与否菜单项宽度不变、左右对称 */
  scrollbar-gutter: stable;
  padding: var(--g-space-1) calc(var(--g-space-4) - var(--g-scrollbar-size)) var(--g-space-6) var(--g-space-4);
}
.group-title {
  font-size: var(--g-fs-xs);
  font-weight: 600;
  /* 11px 的分组标题用次要文字色，占位符色在侧栏底色上只有约 2.3:1 */
  color: var(--el-text-color-secondary);
  letter-spacing: 0.5px;
  padding: var(--g-space-5) var(--g-space-4) var(--g-space-2);
}
.group-toggle {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border: none;
  background: transparent;
  font-family: inherit;
  text-align: left;
  cursor: pointer;
  /* 手指点击区域不小于 40px */
  min-height: 40px;
  padding-top: var(--g-space-3);
  padding-bottom: var(--g-space-3);
  margin-top: var(--g-space-1);
  border-radius: var(--g-radius-sm);
}
.group-toggle:hover {
  color: var(--el-text-color-regular);
}
.group-toggle:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
.group-chevron {
  transition: transform var(--g-dur) var(--g-ease);
}
.group-chevron.open {
  transform: rotate(90deg);
}
.group-sep {
  height: 1px;
  margin: var(--g-space-4) var(--g-space-3);
  background: var(--g-border);
}
.nav-item {
  position: relative;
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  height: 38px;
  padding: 0 var(--g-space-4);
  margin: var(--g-space-0) 0;
  border-radius: var(--g-radius-sm);
  color: var(--el-text-color-regular);
  text-decoration: none;
  font-size: var(--g-fs-base);
  transition:
    background-color var(--g-dur-fast) var(--g-ease),
    color var(--g-dur-fast) var(--g-ease);
}
.collapsed .nav-item {
  justify-content: center;
  padding: 0;
}
.nav-item:hover {
  background: var(--el-fill-color-light);
  color: var(--el-text-color-primary);
}
.nav-item:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
.nav-item.active {
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
  font-weight: 600;
}
/* 当前项左侧的主色指示条：底色之外再给一个不依赖颜色深浅的位置提示；折叠态同样显示。
   朋克主题有自己的内描边，那里隐藏指示条（见 style.css） */
.nav-item.active::before {
  content: '';
  position: absolute;
  left: 0;
  top: 25%;
  bottom: 25%;
  width: 3px;
  border-radius: var(--g-radius-pill);
  background: var(--el-color-primary);
}
.nav-icon {
  flex-shrink: 0;
}
/* 长文案语言（de/ru/fr）下名称超出侧栏宽度时省略，完整名称在悬停提示与页面标题里 */
.nav-text {
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>

<template>
  <!-- 汇总页外壳：顶部为标签栏，下方原样渲染各标签对应的原页面组件；只有一个可见标签时不显示标签栏 -->
  <div class="hub">
    <nav v-if="tabs.length > 1" ref="tabsEl" class="hub-tabs" :aria-label="title">
      <router-link
        v-for="it in tabs"
        :key="it.path"
        :to="it.path"
        class="hub-tab"
        :class="{ active: route.path === it.path }"
        :aria-current="route.path === it.path ? 'page' : undefined"
        :data-tab="it.path"
      >
        {{ t(it.tabKey ?? it.titleKey) }}
      </router-link>
    </nav>
    <router-view />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { hubTabItems, itemEnabled, navByPath } from '../nav'

const route = useRoute()
const { t } = useI18n()

// hub 为当前汇总页路径（路由 meta.hub），tabs 为其中可见的标签：已关闭模块与只读账号不能进入的标签隐藏
const hub = computed(() => (route.meta.hub as string | undefined) ?? '')
const tabs = computed(() => hubTabItems(hub.value).filter(itemEnabled))
// 标签栏的可访问名称用汇总页在侧边栏里的名称
const title = computed(() => {
  const item = navByPath(hub.value)
  return item ? t(item.titleKey) : ''
})

// 窄屏下标签栏横向滚动：进入或切换标签时把当前标签滚到可见处，直接打开靠后的标签（如 Web 服务的「认证用户」）时不会被截在屏幕外
const tabsEl = ref<HTMLElement | null>(null)
watch(
  () => [route.path, tabs.value.length],
  async () => {
    await nextTick()
    const bar = tabsEl.value
    const active = bar?.querySelector<HTMLElement>('.hub-tab.active')
    if (!bar || !active) {
      return
    }
    const left = active.offsetLeft - bar.offsetLeft
    const right = left + active.offsetWidth
    if (left < bar.scrollLeft) {
      bar.scrollLeft = left
    } else if (right > bar.scrollLeft + bar.clientWidth) {
      bar.scrollLeft = right - bar.clientWidth
    }
  },
  { immediate: true },
)
</script>

<style scoped>
.hub-tabs {
  display: flex;
  gap: var(--g-space-1);
  margin: calc(-1 * var(--g-space-1)) 0 14px;
  border-bottom: 1px solid var(--g-border);
  /* 标签较多或文字较长时在标签栏内部横向滚动，不撑宽页面 */
  overflow-x: auto;
  scrollbar-width: none;
}
.hub-tabs::-webkit-scrollbar {
  display: none;
}
.hub-tab {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  height: 40px;
  padding: 0 var(--g-space-5);
  margin-bottom: -1px;
  border-bottom: 2px solid transparent;
  color: var(--el-text-color-regular);
  text-decoration: none;
  font-size: var(--g-fs-base);
  white-space: nowrap;
  transition:
    color 0.15s,
    border-color 0.15s;
}
.hub-tab:hover {
  color: var(--g-text-primary);
}
.hub-tab.active {
  color: var(--g-text-primary);
  border-bottom-color: var(--el-color-primary);
  font-weight: 600;
}
.hub-tab:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
  border-radius: 6px 6px 0 0;
}
</style>

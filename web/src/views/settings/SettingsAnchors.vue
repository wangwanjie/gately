<template>
  <!-- 设置页的页内锚点导航：宽屏为左侧吸顶列表，窄屏为顶部横向滑动的胶囊条。
       点击滚动到对应卡片；当前可见的卡片高亮；有未保存修改的分区带圆点标记 -->
  <nav class="sa" :aria-label="label">
    <a
      v-for="it in items"
      :key="it.id"
      :href="`#${it.id}`"
      class="sa-item"
      :class="{ active: it.id === active }"
      :aria-current="it.id === active ? 'location' : undefined"
      @click.prevent="go(it.id)"
    >
      <component :is="it.icon" v-if="it.icon" :size="14" class="sa-icon" aria-hidden="true" />
      <span class="sa-text">{{ it.label }}</span>
      <span v-if="it.dirty" class="sa-dot" :title="dirtyLabel" :aria-label="dirtyLabel" />
    </a>
  </nav>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch, type Component } from 'vue'

export interface AnchorItem {
  id: string
  label: string
  icon?: Component
  dirty?: boolean
}

const props = defineProps<{ items: AnchorItem[]; label: string; dirtyLabel: string }>()
const active = ref('')

// 观察各卡片是否进入视口顶部区域，取最靠上的一个作为当前项
let io: IntersectionObserver | undefined
const visible = new Set<string>()

function observe() {
  io?.disconnect()
  visible.clear()
  if (typeof IntersectionObserver === 'undefined') {
    return
  }
  io = new IntersectionObserver(
    (entries) => {
      for (const e of entries) {
        if (e.isIntersecting) {
          visible.add(e.target.id)
        } else {
          visible.delete(e.target.id)
        }
      }
      const first = props.items.find((i) => visible.has(i.id))
      if (first) {
        active.value = first.id
      }
    },
    // 顶部留出吸顶头部，底部只看视口上方 60%，滚到卡片标题附近即切换
    { rootMargin: '-80px 0px -40% 0px' },
  )
  for (const it of props.items) {
    const el = document.getElementById(it.id)
    if (el) {
      io.observe(el)
    }
  }
}

// 卡片随设置数据加载才渲染（v-if），项目变化后重新观察
watch(
  () => props.items.map((i) => i.id).join(','),
  () => {
    nextTick(observe)
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  io?.disconnect()
})

function go(id: string) {
  const el = document.getElementById(id)
  if (!el) {
    return
  }
  active.value = id
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  el.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' })
}

// 供父组件在数据加载完成后手动刷新观察目标
defineExpose({ refresh: () => nextTick(observe) })
</script>

<style scoped>
.sa {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-0);
}
.sa-item {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  padding: var(--g-space-3) var(--g-space-4);
  border-radius: var(--g-radius-sm);
  font-size: var(--g-fs-md);
  line-height: var(--g-lh-tight);
  color: var(--el-text-color-regular);
  text-decoration: none;
  transition: background-color var(--g-dur-fast) var(--g-ease), color var(--g-dur-fast) var(--g-ease);
}
.sa-item:hover {
  background: var(--g-hover-bg);
  color: var(--el-text-color-primary);
}
.sa-item.active {
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
  font-weight: 600;
}
.sa-icon {
  flex: none;
}
.sa-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sa-dot {
  flex: none;
  width: 6px;
  height: 6px;
  margin-left: auto;
  border-radius: var(--g-radius-pill);
  background: var(--el-color-warning);
}
@media (max-width: 1199.98px) {
  .sa {
    flex-direction: row;
    gap: var(--g-space-2);
    overflow-x: auto;
    scrollbar-width: none;
    /* 横滑时两端不贴边 */
    padding-bottom: var(--g-space-1);
  }
  .sa::-webkit-scrollbar {
    display: none;
  }
  .sa-item {
    flex: none;
    padding: var(--g-space-2) var(--g-space-4);
    border: 1px solid var(--g-border);
    border-radius: var(--g-radius-pill);
    background: var(--el-bg-color);
    font-size: var(--g-fs-sm);
  }
  .sa-dot {
    margin-left: var(--g-space-1);
  }
}
</style>

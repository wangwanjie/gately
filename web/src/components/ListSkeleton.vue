<template>
  <!-- 列表首次加载的骨架占位：形状与 EntityCard 一致，加载完成后由真实列表替换。
       延迟 150ms 才显示，接口很快返回时不会闪一下；只用 CSS 动画，不占 JS 定时器 -->
  <div class="g-skel" :class="{ 'is-grid': grid }" role="status" :aria-label="t('common.loading')">
    <div v-for="i in rows" :key="i" class="g-skel-card">
      <div class="g-skel-head">
        <span class="g-skel-bar is-dot" />
        <span class="g-skel-bar is-title" />
        <span class="g-skel-bar is-badge" />
      </div>
      <div class="g-skel-body">
        <span class="g-skel-bar" />
        <span class="g-skel-bar is-short" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

// rows 为占位条数；grid 为 true 时按 .card-grid 的多列网格排列
withDefaults(defineProps<{ rows?: number; grid?: boolean }>(), { rows: 3, grid: false })
const { t } = useI18n()
</script>

<style scoped>
.g-skel {
  display: grid;
  grid-template-columns: 1fr;
  gap: var(--g-space-5);
  opacity: 0;
  animation: g-skel-in var(--g-dur) var(--g-ease) 150ms forwards;
}
.g-skel.is-grid {
  grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
}
.g-skel-card {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-5);
  padding: var(--g-space-5) var(--g-space-6);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius);
  background: var(--el-bg-color);
}
.g-skel-head,
.g-skel-body {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
}
.g-skel-body {
  flex-direction: column;
  align-items: stretch;
}
.g-skel-bar {
  display: block;
  height: 10px;
  border-radius: var(--g-radius-xs);
  background: linear-gradient(90deg, var(--el-fill-color) 25%, var(--el-fill-color-light) 50%, var(--el-fill-color) 75%);
  background-size: 200% 100%;
  animation: g-skel-shine 1.4s ease-in-out infinite;
}
.g-skel-bar.is-dot {
  width: 10px;
  flex: none;
  border-radius: var(--g-radius-pill);
}
.g-skel-bar.is-title {
  width: 34%;
  height: 12px;
}
.g-skel-bar.is-badge {
  width: 56px;
  margin-left: auto;
  border-radius: var(--g-radius-pill);
}
.g-skel-bar.is-short {
  width: 58%;
}
@keyframes g-skel-in {
  to {
    opacity: 1;
  }
}
@keyframes g-skel-shine {
  from {
    background-position: 100% 0;
  }
  to {
    background-position: -100% 0;
  }
}
@media (max-width: 767.98px) {
  .g-skel.is-grid {
    grid-template-columns: 1fr;
  }
  .g-skel-card {
    padding: var(--g-space-4) var(--g-space-5);
  }
}
</style>

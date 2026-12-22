<template>
  <!-- 统一空状态：线性图标 + 说明 + 可选的引导操作，代替各处尺寸不一的 el-empty 插画。
       size：sm 用于卡片内或表单里的小列表，md 为整页或整张卡片的空列表 -->
  <div class="g-empty" :class="`is-${size}`" role="status">
    <span class="g-empty-icon" aria-hidden="true">
      <component :is="icon || Inbox" :size="size === 'sm' ? 20 : 28" :stroke-width="1.6" />
    </span>
    <div v-if="title" class="g-empty-title">{{ title }}</div>
    <div v-if="description || $slots.default" class="g-empty-desc">
      <slot>{{ description }}</slot>
    </div>
    <div v-if="$slots.actions" class="g-empty-actions"><slot name="actions" /></div>
  </div>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import { Inbox } from 'lucide-vue-next'

// icon 传 lucide 图标组件（默认 Inbox）；title 为可选的一行标题，description 为说明文字
withDefaults(defineProps<{ icon?: Component; title?: string; description?: string; size?: 'sm' | 'md' }>(), {
  icon: undefined,
  title: '',
  description: '',
  size: 'md',
})
</script>

<style scoped>
.g-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--g-space-2);
  padding: var(--g-space-8) var(--g-space-6);
  text-align: center;
  color: var(--el-text-color-secondary);
}
.g-empty.is-sm {
  gap: var(--g-space-1);
  padding: var(--g-space-5) var(--g-space-4);
}
.g-empty-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 52px;
  height: 52px;
  margin-bottom: var(--g-space-1);
  border-radius: var(--g-radius-pill);
  background: var(--g-hover-bg);
  color: var(--g-text-primary, var(--el-color-primary));
}
.g-empty.is-sm .g-empty-icon {
  width: 36px;
  height: 36px;
  margin-bottom: 0;
}
.g-empty-title {
  font-size: var(--g-fs-base);
  font-weight: 600;
  color: var(--el-text-color-primary);
}
.g-empty-desc {
  max-width: 420px;
  font-size: var(--g-fs-md);
  line-height: var(--g-lh-base);
}
.g-empty.is-sm .g-empty-desc {
  font-size: var(--g-fs-sm);
}
.g-empty-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: var(--g-space-3);
  margin-top: var(--g-space-3);
}
</style>

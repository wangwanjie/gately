<template>
  <!-- 表单的「高级设置」开关：常用字段默认显示，其余字段收在开关后面，减少新用户一次看到的字段数。
       count 为已改动（非默认值）的高级字段数，收起时提示，避免以为没有设置；页面打开已有条目时若有改动应默认展开 -->
  <div class="adv-toggle" :class="{ 'is-open': open }">
    <button type="button" class="adv-btn" :aria-expanded="open" @click="open = !open">
      <ChevronRight :size="14" class="adv-icon" :class="{ 'is-open': open }" aria-hidden="true" />
      <span>{{ label || t('common.advancedSettings') }}</span>
      <span v-if="!open && count" class="adv-count">{{ t('common.advancedChanged', { count }) }}</span>
    </button>
    <span class="adv-line" aria-hidden="true" />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ChevronRight } from 'lucide-vue-next'

defineProps<{ label?: string; count?: number }>()
const open = defineModel<boolean>({ required: true })
const { t } = useI18n()
</script>

<style scoped>
.adv-toggle {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  margin: var(--g-space-1) 0 var(--g-space-5);
}
.adv-btn {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
  min-height: 32px;
  padding: 0 var(--g-space-1) 0 0;
  border: 0;
  background: none;
  font: inherit;
  font-size: var(--g-fs-md);
  font-weight: 500;
  color: var(--g-text-primary);
  cursor: pointer;
  white-space: nowrap;
}
.adv-btn:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
  border-radius: var(--g-radius-xs);
}
.adv-btn:hover {
  color: var(--g-text-primary-hover, var(--g-text-primary));
}
.adv-icon {
  transition: transform var(--g-dur) var(--g-ease);
}
.adv-icon.is-open {
  transform: rotate(90deg);
}
.adv-count {
  margin-left: var(--g-space-1);
  font-weight: 400;
  color: var(--el-text-color-secondary);
}
.adv-line {
  flex: 1;
  height: 1px;
  background: var(--el-border-color-lighter);
}
@media (max-width: 767.98px) {
  .adv-btn {
    min-height: 40px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .adv-icon {
    transition: none;
  }
}
</style>

<!-- 展开时紧跟在开关后面的字段区（页面里用 v-show/v-if 控制的兄弟元素）淡入下移；
     元素从 display:none 变为显示时动画会重新播放，因此不需要改调用方；减少动态效果时由全局规则关闭 -->
<style>
.adv-toggle.is-open + * {
  animation: g-adv-in var(--g-dur) var(--g-ease);
}
@keyframes g-adv-in {
  from {
    opacity: 0;
    transform: translateY(calc(-1 * var(--g-space-1)));
  }
  to {
    opacity: 1;
    transform: none;
  }
}
</style>

<template>
  <!-- 列表筛选栏：桌面端平铺全部筛选项；手机上收起成一个「筛选」按钮（带已生效的筛选数），点开后筛选项竖排占满宽度。
       always 插槽的内容（如关键词搜索）在手机上也始终显示在按钮旁，extra 插槽放计数等附加信息。
       根元素可以加 g-card-head、g-sticky-bar 等类，与原来的工具栏写法一致 -->
  <div class="filter-bar" :class="{ 'is-mobile': isMobile }">
    <div v-if="isMobile" class="fb-top">
      <div v-if="$slots.always" class="fb-always"><slot name="always" /></div>
      <el-button :icon="SlidersHorizontal" :aria-expanded="open" :aria-controls="panelId" data-test="filter-toggle" @click="open = !open">
        {{ t('common.filter') }}<span v-if="active" class="fb-count">{{ active }}</span>
      </el-button>
      <div v-if="$slots.extra" class="fb-extra"><slot name="extra" /></div>
    </div>
    <div v-show="!isMobile || open" :id="panelId" class="fb-items">
      <slot v-if="!isMobile" name="always" />
      <slot />
      <slot v-if="!isMobile" name="extra" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { SlidersHorizontal } from 'lucide-vue-next'
import { useIsMobile } from '../composables/useIsMobile'

// active 为当前已生效（非默认值）的筛选条件数，手机上显示在「筛选」按钮上，收起时也能知道列表被筛选过
defineProps<{ active?: number }>()
const { t } = useI18n()
const isMobile = useIsMobile()
const open = ref(false)
const panelId = `fb-${useId()}`
</script>

<style scoped>
.filter-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3) var(--g-space-4);
}
.fb-items {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3) var(--g-space-4);
  flex: 1 1 auto;
  min-width: 0;
}
.fb-top {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  width: 100%;
}
.fb-always {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
}
.fb-always :deep(> *) {
  width: 100% !important;
}
.fb-extra {
  flex-shrink: 0;
}
.fb-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 18px;
  margin-left: var(--g-space-2);
  padding: 0 var(--g-space-1);
  border-radius: var(--g-radius-pill);
  font-size: var(--g-fs-xs);
  font-weight: 600;
  line-height: 1;
  color: var(--g-on-primary);
  background: var(--el-color-primary);
}
/* 手机上展开后筛选项竖排，每项占满一行 */
.is-mobile .fb-items {
  flex-direction: column;
  align-items: stretch;
  width: 100%;
}
.is-mobile .fb-items > :deep(*) {
  width: 100% !important;
  max-width: none !important;
}
.is-mobile .fb-items:not([style*='none']) {
  animation: g-fb-in var(--g-dur) var(--g-ease);
}
@keyframes g-fb-in {
  from {
    opacity: 0;
    transform: translateY(calc(-1 * var(--g-space-1)));
  }
}
</style>

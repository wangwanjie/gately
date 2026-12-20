<template>
  <!-- 长文案默认只显示前几行并带完整内容的 title，点击（或键盘 Enter/空格）展开与收起，手机上也能读到全文 -->
  <span
    class="clamp-text"
    :class="{ 'is-open': open }"
    :style="{ '--clamp-lines': lines }"
    :title="text"
    role="button"
    tabindex="0"
    :aria-expanded="open"
    :aria-label="t('ux3c.clampToggle')"
    @click="open = !open"
    @keydown.enter.prevent="open = !open"
    @keydown.space.prevent="open = !open"
    ><slot>{{ text }}</slot></span
  >
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'

withDefaults(defineProps<{ text?: string; lines?: number }>(), { text: '', lines: 2 })
const { t } = useI18n()
const open = ref(false)
</script>

<style scoped>
.clamp-text {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: var(--clamp-lines);
  line-clamp: var(--clamp-lines);
  overflow: hidden;
  word-break: break-all;
  cursor: pointer;
}
.clamp-text.is-open {
  display: block;
  -webkit-line-clamp: unset;
  line-clamp: unset;
}
.clamp-text:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 2px;
  border-radius: 2px;
}
</style>

<template>
  <!--
    列表卡片标题里可点击的名称：点击或键盘 Enter/Space 打开对应的详情/编辑器。
    用 span 而不用 button：卡片紧凑视图对标题第一个 span 做单行省略，button 是原子行内盒，文字无法显示省略号。
  -->
  <span role="button" tabindex="0" class="name-link" :title="hint" :aria-label="hint ? `${text} - ${hint}` : undefined" @click="emit('open')" @keydown.enter.prevent="emit('open')" @keydown.space.prevent="emit('open')">{{ text }}</span>
</template>

<script setup lang="ts">
// text 为显示的名称，hint 为悬停提示（点击后做什么）
defineProps<{ text: string; hint?: string }>()
const emit = defineEmits<{ open: [] }>()
</script>

<style scoped>
.name-link {
  cursor: pointer;
  border-radius: var(--g-radius-xs);
  outline: none;
}
.name-link:hover {
  color: var(--g-text-primary);
  text-decoration: underline;
  text-underline-offset: 3px;
}
.name-link:focus-visible {
  color: var(--g-text-primary);
  /* 紧凑视图下外层裁剪溢出，阴影可能被切掉，下划线保证焦点仍可见 */
  text-decoration: underline;
  text-underline-offset: 3px;
  box-shadow: 0 0 0 2px var(--el-color-primary-light-5);
}
</style>

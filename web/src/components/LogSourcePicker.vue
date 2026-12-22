<template>
  <!-- 日志模块选择：桌面显示「系统」与最近查看的模块（快捷切换）以及按导航分组、可搜索的选择器；
       手机只显示可搜索的分组下拉。只列出可访问的模块 -->
  <div :class="['source-picker', { mobile: isMobile }]">
    <div v-if="!isMobile" class="quick" role="group" :aria-label="t('logx.source.recent')">
      <button
        v-for="o in quick"
        :key="o.value"
        type="button"
        :class="['chip', { active: o.value === modelValue }]"
        :aria-pressed="o.value === modelValue"
        :data-test="`log-quick-${o.value}`"
        @click="emit('update:modelValue', o.value)"
      >
        {{ o.label }}
      </button>
    </div>
    <el-select
      :model-value="modelValue"
      filterable
      :filter-method="onFilter"
      :placeholder="t('ux3c.logSourcePlaceholder')"
      :aria-label="t('ux3c.logSourceLabel')"
      :no-data-text="t('ux3c.logSourceEmpty')"
      class="source-select"
      popper-class="log-source-popper"
      data-test="log-source-select"
      @update:model-value="(v: string) => emit('update:modelValue', v)"
      @visible-change="(open: boolean) => !open && onFilter('')"
    >
      <template #prefix><Search :size="14" /></template>
      <el-option-group v-for="g in groups" :key="g.label" :label="g.label">
        <el-option v-for="o in g.options" :key="o.value" :label="o.label" :value="o.value" />
      </el-option-group>
    </el-select>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Search } from 'lucide-vue-next'
import { useIsMobile } from '../composables/useIsMobile'
import { groupLogSources, type LogSourceOption } from '../logSources'

// options 带 group（导航分组名称）；recent 为最近查看的模块 ID
const props = defineProps<{ modelValue: string; options: (LogSourceOption & { group?: string })[]; recent?: string[] }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const { t } = useI18n()
const isMobile = useIsMobile()

// 搜索关键词；关闭下拉后清空，下次打开仍显示全部来源
const keyword = ref('')
const groups = computed(() => groupLogSources(props.options, keyword.value))
function onFilter(v: string) {
  keyword.value = v
}
// 快捷切换：系统、最近查看的模块，以及当前模块（不在最近列表里时也显示，便于看出当前位置）
const quick = computed(() => {
  const ids = ['system', ...(props.recent ?? [])]
  if (!ids.includes(props.modelValue)) {
    ids.push(props.modelValue)
  }
  return ids.map((id) => props.options.find((o) => o.value === id)).filter((o): o is LogSourceOption => !!o)
})
</script>

<style scoped>
.source-picker {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2) var(--g-space-4);
}
.quick {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
}
.chip {
  height: 28px;
  padding: 0 var(--g-space-4);
  border: 1px solid var(--el-border-color);
  border-radius: var(--g-radius-pill);
  background: var(--el-bg-color);
  color: var(--el-text-color-regular);
  font-size: var(--g-fs-md);
  cursor: pointer;
  transition: background-color var(--g-dur-fast) var(--g-ease), border-color var(--g-dur-fast) var(--g-ease);
}
.chip:hover,
.chip:focus-visible {
  border-color: var(--el-color-primary-light-5);
  outline: none;
}
.chip.active {
  border-color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
  font-weight: 600;
}
.source-select {
  width: 220px;
}
.mobile .source-select {
  width: 100%;
}
</style>

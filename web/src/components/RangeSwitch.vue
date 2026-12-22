<template>
  <!-- 查看范围切换（时间范围、状态筛选等少量互斥选项）：桌面是一组分段按钮，
       手机上分段按钮会折行，改为一个下拉选择，宽度按最长选项自适应 -->
  <el-select
    v-if="isMobile"
    :model-value="modelValue"
    :size="size"
    class="range-switch-select"
    :aria-label="label"
    @update:model-value="onPick"
  >
    <el-option v-for="o in options" :key="String(o.value)" :value="o.value" :label="o.label" />
  </el-select>
  <el-radio-group v-else :model-value="modelValue" :size="size" class="range-switch" :aria-label="label" @update:model-value="onPick">
    <el-radio-button v-for="o in options" :key="String(o.value)" :value="o.value">{{ o.label }}</el-radio-button>
  </el-radio-group>
</template>

<script setup lang="ts">
import { useIsMobile } from '../composables/useIsMobile'

export interface RangeOption {
  value: string | number
  label: string
}

// options 为可选项；label 为整组的无障碍名称（如「时间范围」）；size 透传给 Element 控件
const props = defineProps<{ modelValue: string | number; options: RangeOption[]; label?: string; size?: 'small' | 'default' | 'large' }>()
// update:modelValue 用于 v-model，change 在用户选择后触发（与 el-radio-group 的 change 一致，可直接接原来的加载函数）
const emit = defineEmits<{ 'update:modelValue': [value: string | number]; change: [value: string | number] }>()
const isMobile = useIsMobile()

function onPick(v: string | number | boolean | undefined) {
  if (v === undefined || typeof v === 'boolean' || v === props.modelValue) {
    return
  }
  emit('update:modelValue', v)
  emit('change', v)
}
</script>

<style scoped>
.range-switch {
  flex-wrap: nowrap;
  flex-shrink: 0;
}
.range-switch-select {
  width: auto;
  min-width: 112px;
}
.range-switch-select :deep(.el-select__wrapper) {
  min-height: 32px;
}
</style>

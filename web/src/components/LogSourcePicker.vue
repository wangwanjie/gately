<template>
  <!-- 日志来源选择：桌面保持横向分段控件；手机上来源多时横向滚动难找，改为可搜索的下拉 -->
  <el-select
    v-if="isMobile"
    :model-value="modelValue"
    filterable
    :filter-method="onFilter"
    :placeholder="t('ux3c.logSourcePlaceholder')"
    :aria-label="t('ux3c.logSourceLabel')"
    :no-data-text="t('ux3c.logSourceEmpty')"
    class="source-select"
    data-test="log-source-select"
    @update:model-value="(v: string) => emit('update:modelValue', v)"
    @visible-change="(open: boolean) => !open && onFilter('')"
  >
    <el-option v-for="o in shown" :key="o.value" :label="o.label" :value="o.value" />
  </el-select>
  <el-segmented v-else :model-value="modelValue" :options="options" :aria-label="t('ux3c.logSourceLabel')" class="sources" @update:model-value="(v: string | number | boolean) => emit('update:modelValue', String(v))" />
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIsMobile } from '../composables/useIsMobile'
import { filterLogSources, type LogSourceOption } from '../logSources'

const props = defineProps<{ modelValue: string; options: LogSourceOption[] }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const { t } = useI18n()
const isMobile = useIsMobile()

// 搜索关键词；关闭下拉后清空，下次打开仍显示全部来源
const keyword = ref('')
const shown = computed(() => filterLogSources(props.options, keyword.value))
function onFilter(v: string) {
  keyword.value = v
}
</script>

<style scoped>
.sources {
  width: max-content;
}
.source-select {
  width: 100%;
}
</style>

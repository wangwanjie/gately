<template>
  <!-- 以现有站点为模板：沿用它的访问控制、WAF、超时、请求头等设置，只换域名与后端 -->
  <div v-if="options.length" class="site-template-picker" data-test="site-template-picker">
    <div class="label">{{ t('explain.template.label') }}</div>
    <el-select
      :model-value="selected"
      class="full"
      filterable
      clearable
      :empty-values="[null, undefined]"
      :placeholder="t('explain.template.placeholder')"
      @update:model-value="pick"
    >
      <el-option v-for="o in options" :key="o.id" :value="o.id" :label="o.label" />
    </el-select>
    <div class="help">{{ t('explain.template.help') }}</div>
    <el-alert v-if="modelValue && modelValue.omitted.length" type="info" :closable="false" show-icon class="omitted" :title="omittedText" data-test="template-omitted" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '../api'
import { moduleEnabled } from '../nav'
import { omittedLabel, templateId, templateLabel, type SiteTemplateView } from '../siteReuse'

const props = defineProps<{ modelValue: SiteTemplateView | null }>()
const emit = defineEmits<{ 'update:modelValue': [value: SiteTemplateView | null] }>()

const { t } = useI18n()
const list = ref<SiteTemplateView[]>([])

const options = computed(() => list.value.map((v) => ({ id: templateId(v), label: templateLabel(v) })))
const selected = computed(() => (props.modelValue ? templateId(props.modelValue) : ''))
const omittedText = computed(() => t('explain.template.omitted', { fields: (props.modelValue?.omitted ?? []).map((f) => t(`explain.template.field.${omittedLabel(f)}`)).join('、') }))

function pick(id: string | null) {
  emit('update:modelValue', list.value.find((v) => templateId(v) === id) ?? null)
}

onMounted(async () => {
  // 只读取，失败时不显示选择器，不影响快速建站
  if (!moduleEnabled('webservice')) {
    return
  }
  try {
    list.value = (await api.get<SiteTemplateView[] | null>('/api/webservice/site-templates')) ?? []
  } catch {
    list.value = []
  }
})
</script>

<style scoped>
.site-template-picker {
  margin-top: var(--g-space-5);
}
.label {
  margin-bottom: var(--g-space-2);
  font-size: var(--g-fs-md);
  font-weight: 600;
}
.full {
  width: 100%;
}
.help {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  line-height: 1.6;
}
.omitted {
  margin-top: var(--g-space-3);
}
</style>
